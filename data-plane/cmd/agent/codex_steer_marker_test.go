package main

import (
	"strings"
	"testing"
)

// Where an applied mid-turn message lands in the turn's output (AC-J9), checked
// through the pipeline the pod actually runs: projector -> UTF-8 normaliser ->
// output sink -> scrollback. An earlier version of these tests wrote straight
// into a buffer and so proved nothing about the sink, which strips the marker
// sentinel from model output and meters model output against the invocation's
// quota. Every assertion here reads the scrollback.

const (
	agentMessageA = `{"type":"item.completed","item":{"type":"agent_message","text":"확인했습니다.\n충돌 없음."}}`
	agentMessageB = `{"type":"item.completed","item":{"type":"agent_message","text":"승인 확인, 머지했습니다."}}`
)

func steerReplyLine(id, status string) string {
	return `{"type":"session_platform.steer","id":"` + id + `","status":"` + status + `","turn_id":"t1","reason":null}`
}

// realPipeline wires the stages exactly as runWorker does.
func realPipeline(t *testing.T, seq int, redact []string, runLimit int) (*codexStreamProjector, *scrollback, func()) {
	t.Helper()
	out := &scrollback{}
	sink := newClaudeOutputSink(out, redact, runLimit, 1<<20, nil)
	norm := newUTF8NormalizingWriter(sink)
	desk := &steerDesk{}
	desk.open(&steerBuffer{})
	p := newCodexStreamProjector(norm).withSteerDesk(desk)
	p.recordTurnSeq(seq)
	return p, out, func() {
		desk.close()
		_ = p.Close()
		_ = norm.Close()
		_ = sink.Close()
	}
}

func feed(t *testing.T, p *codexStreamProjector, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatalf("write %q: %v", line, err)
		}
	}
}

func recorded(out *scrollback) string {
	body, _ := out.Since(0)
	return string(body)
}

// The marker reaches the scrollback with its sentinel, between the output
// records written before and after it.
func TestCodexStreamProjector_AnAppliedMessageIsRecordedBetweenTheOutputAroundIt(t *testing.T) {
	p, out, done := realPipeline(t, 7, nil, 0)
	defer done()
	feed(t, p, agentMessageA, steerReplyLine("steer-1", steerStatusApplied), agentMessageB)
	done()

	got := recorded(out)
	want := "확인했습니다.\n충돌 없음.\n" +
		"\x1esession-platform steer seq=7 id=steer-1\n" +
		"승인 확인, 머지했습니다.\n"
	if got != want {
		t.Fatalf("scrollback =\n%q\nwant\n%q", got, want)
	}
	// The sentinel is what makes it a marker rather than a sentence in the
	// answer. This is the assertion the buffer-only test could not make.
	if !strings.Contains(got, "\x1esession-platform steer ") {
		t.Fatalf("the marker lost its sentinel on the way to the scrollback: %q", got)
	}
	if a, m, b := strings.Index(got, "충돌 없음"), strings.Index(got, "steer seq=7"), strings.Index(got, "머지했습니다"); !(a < m && m < b) {
		t.Fatalf("positions a=%d marker=%d b=%d, want a < marker < b", a, m, b)
	}
}

// A marker is not the answer's own output, so it does not spend the
// invocation's byte budget and cannot be the thing that truncates an answer
// (AC-E3).
func TestCodexStreamProjector_AMarkerDoesNotSpendTheOutputQuota(t *testing.T) {
	const body = "열두글자짜리본문"
	// A limit that exactly fits the body: if the marker were metered, the body
	// would be cut short and the limit marker would appear.
	limit := len(body) + 1
	p, out, done := realPipeline(t, 5, nil, limit)
	defer done()
	feed(t, p,
		steerReplyLine("steer-1", steerStatusApplied),
		`{"type":"item.completed","item":{"type":"agent_message","text":"`+body+`"}}`,
	)
	done()

	got := recorded(out)
	if !strings.Contains(got, body) {
		t.Fatalf("scrollback = %q, want the whole body kept (quota %d)", got, limit)
	}
	if strings.Contains(got, claudeRunOutputLimitMarker) {
		t.Fatalf("scrollback = %q, want no truncation: the marker must not be metered", got)
	}
}

// A secret whose characters fall on both sides of the marker is still masked:
// the marker goes through the redactor, so the stream it sees is continuous and
// the halves are not two harmless-looking pieces.
func TestCodexStreamProjector_ASecretSpanningTheMarkerIsStillMasked(t *testing.T) {
	const secret = "sk-live-ABCDEF123456"
	p, out, done := realPipeline(t, 9, []string{secret}, 0)
	defer done()
	// The first record ends mid-secret; the marker falls in the gap; the rest
	// of the secret arrives after it.
	feed(t, p,
		`{"type":"item.completed","item":{"type":"agent_message","text":"키는 sk-live-ABC"}}`,
		steerReplyLine("steer-1", steerStatusApplied),
		`{"type":"item.completed","item":{"type":"agent_message","text":"DEF123456 입니다"}}`,
	)
	done()

	got := recorded(out)
	if strings.Contains(got, secret) {
		t.Fatalf("the secret was recorded in plaintext across the marker: %q", got)
	}
	// Each half on its own must not be left readable either.
	if strings.Contains(got, "sk-live-ABCDEF") {
		t.Fatalf("a readable run of the secret survived: %q", got)
	}
}

// Two messages applied in a row are two markers with their own ids, in the
// order codex took them — what lets a reader attach each request once.
func TestCodexStreamProjector_ConsecutiveAppliedMessagesKeepTheirOwnIDsInOrder(t *testing.T) {
	p, out, done := realPipeline(t, 2, nil, 0)
	defer done()
	feed(t, p, agentMessageA,
		steerReplyLine("steer-1", steerStatusApplied),
		steerReplyLine("steer-2", steerStatusApplied),
		agentMessageB)
	done()

	got := recorded(out)
	first, second := strings.Index(got, "id=steer-1"), strings.Index(got, "id=steer-2")
	if first < 0 || second < 0 || first >= second {
		t.Fatalf("scrollback = %q, want both ids in order", got)
	}
	if n := strings.Count(got, "\x1esession-platform steer seq=2 "); n != 2 {
		t.Fatalf("markers = %d, want one per applied message", n)
	}
}

// A message codex refused leaves no mark.
func TestCodexStreamProjector_ARejectedMessageIsNotRecorded(t *testing.T) {
	p, out, done := realPipeline(t, 3, nil, 0)
	defer done()
	feed(t, p, agentMessageA, steerReplyLine("steer-1", steerStatusRejected))
	done()
	if got := recorded(out); strings.Contains(got, "steer seq=") {
		t.Fatalf("scrollback = %q, want no marker for a refused message", got)
	}
}

// A turn that names no seq — a workload whose turns take no mid-turn messages,
// and every pipeline built before this marker existed — records nothing, so
// stored history and old readers are untouched.
func TestCodexStreamProjector_WithoutATurnSeqNoMarkerIsWritten(t *testing.T) {
	out := &scrollback{}
	sink := newClaudeOutputSink(out, nil, 0, 1<<20, nil)
	norm := newUTF8NormalizingWriter(sink)
	desk := &steerDesk{}
	desk.open(&steerBuffer{})
	defer desk.close()
	p := newCodexStreamProjector(norm).withSteerDesk(desk)
	feed(t, p, agentMessageA, steerReplyLine("steer-1", steerStatusApplied))
	_ = p.Close()
	_ = norm.Close()
	_ = sink.Close()
	if got := recorded(out); strings.Contains(got, "steer seq=") {
		t.Fatalf("scrollback = %q, want no marker without a turn seq", got)
	}
}

// The caller is told the same name the record carries, so "applied" and the
// place in the output can be matched up rather than guessed.
func TestCodexStreamProjector_TheOutcomeCarriesTheMarkerID(t *testing.T) {
	out := &scrollback{}
	sink := newClaudeOutputSink(out, nil, 0, 1<<20, nil)
	norm := newUTF8NormalizingWriter(sink)
	desk := &steerDesk{}
	desk.open(&steerBuffer{})
	defer desk.close()
	reply := make(chan steerOutcome, 1)
	desk.mu.Lock()
	desk.waiting["steer-9"] = reply
	desk.mu.Unlock()

	p := newCodexStreamProjector(norm).withSteerDesk(desk)
	p.recordTurnSeq(4)
	feed(t, p, steerReplyLine("steer-9", steerStatusApplied))
	_ = p.Close()
	_ = norm.Close()
	_ = sink.Close()

	if got := <-reply; got.ID != "steer-9" {
		t.Fatalf("outcome.ID = %q, want the marker id", got.ID)
	}
	if got := recorded(out); !strings.Contains(got, "id=steer-9") {
		t.Fatalf("scrollback = %q, want the same id in the record", got)
	}
}
