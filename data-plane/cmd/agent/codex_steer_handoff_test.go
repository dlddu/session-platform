package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The producer half of the cross-repo connection check.
//
// This runs the real production path — the codex stream projector, the UTF-8
// normaliser, the output sink and the scrollback, plus claudeTurnMarker for the
// turn frame — over an A / applied-steer / B script, and writes what the
// session's output actually became to an artifact directory. Pocket Aide's own
// test then reads those exact bytes through its own real receive-and-store
// path, so neither side is asserting against a transcript a test wrote by hand.
//
// Set STEER_HANDOFF_DIR to produce the artifact; without it the test still
// exercises the pipeline and checks the bytes, it just keeps them in memory.
func TestSteerHandoff_ProduceRealTranscript(t *testing.T) {
	const (
		seq      = 1
		prompt   = "머지해줘"
		answerA  = "확인했습니다. 충돌 없음."
		answerB  = "승인 확인, 머지했습니다."
		steerID1 = "steer-1"
		steerID2 = "steer-2"
		answerC  = "배포까지 끝났습니다."
	)

	out := &scrollback{}
	sink := newClaudeOutputSink(out, nil, 0, 1<<20, nil)
	norm := newUTF8NormalizingWriter(sink)
	desk := &steerDesk{}
	desk.open(&steerBuffer{})
	defer desk.close()
	p := newCodexStreamProjector(norm).withSteerDesk(desk)
	p.recordTurnSeq(seq)

	// The turn frame is the workload's; beginTurn writes input+output together.
	out.Append([]byte(claudeTurnMarker("input", seq, "at=x") + prompt + "\n" + claudeTurnMarker("output", seq)))

	write := func(line string) {
		t.Helper()
		if _, err := p.Write([]byte(line + "\n")); err != nil {
			t.Fatalf("projector write: %v", err)
		}
	}
	msg := func(text string) string {
		raw, _ := json.Marshal(map[string]any{
			"type": "item.completed",
			"item": map[string]any{"type": "agent_message", "text": text},
		})
		return string(raw)
	}
	reply := func(id string) string {
		raw, _ := json.Marshal(map[string]any{
			"type": "session_platform.steer", "id": id, "status": steerStatusApplied, "turn_id": "t1",
		})
		return string(raw)
	}

	// A, then an applied request, then B, then a second applied request, then C.
	write(msg(answerA))
	write(reply(steerID1))
	write(msg(answerB))
	write(reply(steerID2))
	write(msg(answerC))
	if err := p.Close(); err != nil {
		t.Fatalf("projector close: %v", err)
	}
	if err := norm.Close(); err != nil {
		t.Fatalf("normaliser close: %v", err)
	}
	if err := sink.Close(); err != nil {
		t.Fatalf("sink close: %v", err)
	}
	out.Append([]byte(claudeTurnMarker("end", seq, "status=ok", "at=x")))

	body, next := out.Since(0)
	produced := string(body)

	// What the handoff depends on, asserted here so a change on this side is
	// caught before the other side reads it.
	for _, want := range []string{
		claudeTurnMarkerLead + "input seq=1 ",
		claudeTurnMarkerLead + "output seq=1",
		claudeTurnMarkerLead + "steer seq=1 id=" + steerID1,
		claudeTurnMarkerLead + "steer seq=1 id=" + steerID2,
		claudeTurnMarkerLead + "end seq=1 status=ok ",
		answerA, answerB, answerC,
	} {
		if !strings.Contains(produced, want) {
			t.Fatalf("produced transcript lacks %q:\n%q", want, produced)
		}
	}
	if next != len(body) {
		t.Fatalf("cursor = %d, want the produced length %d", next, len(body))
	}

	dir := os.Getenv("STEER_HANDOFF_DIR")
	if dir == "" {
		t.Logf("no STEER_HANDOFF_DIR; produced %d bytes, cursor %d", len(body), next)
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("make artifact dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "transcript.bin"), body, 0o644); err != nil {
		t.Fatalf("write transcript: %v", err)
	}
	sum := sha256.Sum256(body)
	meta, _ := json.MarshalIndent(map[string]any{
		"producer":    "session-platform data-plane/cmd/agent real pipeline",
		"seq":         seq,
		"prompt":      prompt,
		"applied_ids": []string{steerID1, steerID2},
		"bytes":       len(body),
		"next_offset": next,
		"sha256":      hex.EncodeToString(sum[:]),
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), append(meta, '\n'), 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	t.Logf("handoff: %d bytes, cursor %d, sha256 %s, ids %v",
		len(body), next, hex.EncodeToString(sum[:]), []string{steerID1, steerID2})
}
