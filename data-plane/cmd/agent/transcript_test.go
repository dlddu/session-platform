package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestTranscriptMatchesReadByLane(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	a := &agent{claude: &claudeWorkload{now: time.Now, scrollbackLimit: 1 << 20, redact: []string{"private-value"}}, monitor: &claudeWorkload{}}
	a.claude.out.restore([]byte("기존 대화\n"))
	a.claude.beginTurn(1, "입력 private-value\n둘째 줄")
	stop := a.startTranscripts(workloadCodexManager, logger)
	a.monitor.out.Append([]byte(strings.Repeat("한글\n\t\x00<", 5000)))
	a.claude.out.Append([]byte("  응답\n\n끝"))
	a.claude.endTurn(1, "ok")
	stop()
	if strings.Contains(output.String(), "private-value") {
		t.Fatal("redaction bypassed")
	}
	got := map[string]string{}
	for _, line := range bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n")) {
		if len(line) >= 16<<10 {
			t.Fatalf("oversized record: %d", len(line))
		}
		var record struct {
			Msg, Workload, Run, Lane, Payload string
			Offset                            int
			Next                              int `json:"next_offset"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal(err)
		}
		if record.Msg != "session_transcript" || record.Workload != workloadCodexManager || record.Run != agentEpoch {
			t.Fatal("missing transcript metadata")
		}
		if record.Offset != len(got[record.Lane]) || record.Next != record.Offset+len(record.Payload) {
			t.Fatal("non-contiguous transcript")
		}
		got[record.Lane] += record.Payload
	}
	if len(got) != 2 || got["parent"] != string(a.claude.out.snapshot()) || got["monitor"] != string(a.monitor.out.snapshot()) {
		t.Fatal("transcript did not match both read buffers")
	}
}

type transcriptWriter chan string

func (w transcriptWriter) Write(p []byte) (int, error) {
	w <- string(p)
	return len(p), nil
}

func TestTranscriptLiveAndDrain(t *testing.T) {
	output := make(transcriptWriter, 4)
	a := &agent{claude: &claudeWorkload{}}
	stop := a.startTranscripts(workloadClaudeCode, slog.New(slog.NewJSONHandler(output, nil)))
	a.claude.out.Append([]byte("first"))
	select {
	case line := <-output:
		if !strings.Contains(line, `"lane":"main"`) || !strings.Contains(line, `"payload":"first"`) {
			t.Error("missing live message")
		}
	case <-time.After(4 * time.Second):
		t.Error("no live output")
	}
	a.claude.out.Append([]byte("last"))
	stop()
	if len(output) != 1 || !strings.Contains(<-output, `"payload":"last"`) {
		t.Fatal("missing or repeated output on termination")
	}
}

func TestTranscriptExcludesShell(t *testing.T) {
	var output bytes.Buffer
	a := &agent{sh: &shellProc{out: &scrollback{}}}
	a.sh.out.Append([]byte("terminal"))
	a.startTranscripts(workloadShell, slog.New(slog.NewJSONHandler(&output, nil)))()
	if output.Len() != 0 {
		t.Fatal("unexpected PTY logging")
	}
}
