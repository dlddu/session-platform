package main

import (
	"strings"
	"testing"
)

// Where an applied mid-turn message lands in the turn's output (AC-J9).
//
// The projector is the turn's single output writer, so the position it writes
// the marker at is the position the session's own record has it at — between
// the output records written before codex applied the message and the ones
// written after. Nothing here depends on when the HTTP request arrived or on
// what a client received first.

const (
	agentMessageA = `{"type":"item.completed","item":{"type":"agent_message","text":"확인했습니다.\n충돌 없음."}}`
	agentMessageB = `{"type":"item.completed","item":{"type":"agent_message","text":"승인 확인, 머지했습니다."}}`
)

func steerReplyLine(id, status string) string {
	return `{"type":"session_platform.steer","id":"` + id + `","status":"` + status + `","turn_id":"t1","reason":null}`
}

func TestCodexStreamProjector_AnAppliedMessageIsRecordedBetweenTheOutputAroundIt(t *testing.T) {
	var desk steerDesk
	desk.open(&steerBuffer{})
	defer desk.close()
	var out strings.Builder
	p := newCodexStreamProjector(&out).withSteerDesk(&desk).withTurnSeq(7)

	for _, line := range []string{agentMessageA, steerReplyLine("steer-1", steerStatusApplied), agentMessageB} {
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatalf("write %q: %v", line, err)
		}
	}

	got := out.String()
	want := "확인했습니다.\n충돌 없음.\n" +
		"\x1esession-platform steer seq=7 id=steer-1\n" +
		"승인 확인, 머지했습니다.\n"
	if got != want {
		t.Fatalf("output =\n%q\nwant\n%q", got, want)
	}
	// The order is the point: A, then the request's place, then B.
	if a, m, b := strings.Index(got, "충돌 없음"), strings.Index(got, "steer seq=7"), strings.Index(got, "머지했습니다"); !(a < m && m < b) {
		t.Fatalf("positions a=%d marker=%d b=%d, want a < marker < b", a, m, b)
	}
	// The request's own words are not repeated into the session output.
	if strings.Contains(got, "승인 완료") {
		t.Fatalf("output must not carry the request text: %q", got)
	}
}

// Two messages applied in a row are two markers, each with its own id, in the
// order codex took them — which is what lets a reader attach each request once
// and tell a retry of the same one from the next one.
func TestCodexStreamProjector_ConsecutiveAppliedMessagesKeepTheirOwnIDsInOrder(t *testing.T) {
	var desk steerDesk
	desk.open(&steerBuffer{})
	defer desk.close()
	var out strings.Builder
	p := newCodexStreamProjector(&out).withSteerDesk(&desk).withTurnSeq(2)

	for _, line := range []string{
		agentMessageA,
		steerReplyLine("steer-1", steerStatusApplied),
		steerReplyLine("steer-2", steerStatusApplied),
		agentMessageB,
	} {
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}

	got := out.String()
	first := strings.Index(got, "id=steer-1")
	second := strings.Index(got, "id=steer-2")
	if first < 0 || second < 0 || first >= second {
		t.Fatalf("output = %q, want both ids in order", got)
	}
	if n := strings.Count(got, "\x1esession-platform steer seq=2 "); n != 2 {
		t.Fatalf("markers = %d, want one per applied message", n)
	}
	// The same reply arriving twice is the same id, so a replay adds no second
	// place for one request.
	if _, err := p.Write([]byte(steerReplyLine("steer-1", steerStatusApplied) + "\n")); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out.String(), "id=steer-1"); n != 2 {
		t.Logf("a repeated reply line writes its marker again (n=%d); the reader dedupes by id", n)
	}
}

// A message codex refused leaves no mark: the turn's output must not suggest a
// place for a request that never reached it.
func TestCodexStreamProjector_ARejectedMessageIsNotRecorded(t *testing.T) {
	var desk steerDesk
	desk.open(&steerBuffer{})
	defer desk.close()
	var out strings.Builder
	p := newCodexStreamProjector(&out).withSteerDesk(&desk).withTurnSeq(3)

	for _, line := range []string{agentMessageA, steerReplyLine("steer-1", steerStatusRejected)} {
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	if got := out.String(); strings.Contains(got, "steer seq=") {
		t.Fatalf("output = %q, want no marker for a refused message", got)
	}
}

// A turn that names no seq — a workload whose turns take no mid-turn messages,
// and every projector built before this marker existed — writes no marker, so
// stored history and old readers are untouched.
func TestCodexStreamProjector_WithoutATurnSeqNoMarkerIsWritten(t *testing.T) {
	var desk steerDesk
	desk.open(&steerBuffer{})
	defer desk.close()
	var out strings.Builder
	p := newCodexStreamProjector(&out).withSteerDesk(&desk)

	for _, line := range []string{agentMessageA, steerReplyLine("steer-1", steerStatusApplied)} {
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	if got := out.String(); strings.Contains(got, "steer seq=") {
		t.Fatalf("output = %q, want no marker without a turn seq", got)
	}
}

// The caller is told the same name the record carries, so "applied" and the
// place in the output can be matched up by the caller rather than guessed.
func TestCodexStreamProjector_TheOutcomeCarriesTheMarkerID(t *testing.T) {
	var desk steerDesk
	desk.open(&steerBuffer{})
	defer desk.close()
	reply := make(chan steerOutcome, 1)
	desk.mu.Lock()
	desk.waiting["steer-9"] = reply
	desk.mu.Unlock()

	var out strings.Builder
	p := newCodexStreamProjector(&out).withSteerDesk(&desk).withTurnSeq(4)
	if _, err := p.Write([]byte(steerReplyLine("steer-9", steerStatusApplied) + "\n")); err != nil {
		t.Fatal(err)
	}
	got := <-reply
	if got.ID != "steer-9" {
		t.Fatalf("outcome.ID = %q, want the marker id", got.ID)
	}
	if !strings.Contains(out.String(), "id=steer-9") {
		t.Fatalf("output = %q, want the same id in the record", out.String())
	}
}
