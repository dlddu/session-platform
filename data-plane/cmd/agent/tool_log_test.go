package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"
)

type toolLogLine struct {
	Msg, Tool, Phase, Status, Agent, Payload string
	CallID                                   string `json:"call_id"`
	Offset, Turn                             int
	Next                                     int `json:"next_offset"`
	Total                                    int `json:"total_bytes"`
	Truncated                                bool
	Lane                                     string
}

func toolLogLines(t *testing.T, output []byte) []toolLogLine {
	t.Helper()
	var lines []toolLogLine
	for _, raw := range bytes.Split(output, []byte("\n")) {
		if len(raw) == 0 {
			continue
		}
		if len(raw) >= 16<<10 {
			t.Fatalf("log line is %d bytes", len(raw))
		}
		var line toolLogLine
		if err := json.Unmarshal(raw, &line); err != nil {
			t.Fatalf("%v: %s", err, raw)
		}
		if line.Msg == "session_tool" {
			lines = append(lines, line)
		}
	}
	return lines
}

func tapToolLog(t *testing.T, stream string) []toolLogLine {
	t.Helper()
	var output bytes.Buffer
	redact := func(s string) string { return strings.ReplaceAll(s, "known-secret", redactedLiteral) }
	tap := newToolLogTap(slog.New(slog.NewJSONHandler(&output, nil)), redact)
	for i := 0; i < len(stream); i += 7 {
		piece := stream[i:min(i+7, len(stream))]
		if n, err := tap.Write([]byte(piece)); n != len(piece) || err != nil {
			t.Fatalf("write = %d, %v", n, err)
		}
	}
	tap.Close()
	return toolLogLines(t, output.Bytes())
}

func TestToolLogReadsEveryRunner(t *testing.T) {
	cases := map[string]struct {
		stream string
		want   []string
	}{
		"codex mcp": {`{"type":"item.started","item":{"id":"c","type":"mcp_tool_call","server":"db","tool":"raw_query","arguments":{"sql":"select 1"},"status":"in_progress"}}
{"type":"item.completed","item":{"id":"c","type":"mcp_tool_call","server":"db","tool":"raw_query","arguments":{"sql":"select 1"},"result":{"content":[{"type":"text","text":"[[1]]"},{"type":"image","data":"AAAA"}],"structured_content":null},"status":"completed"}}
`, []string{`c db.raw_query call  {"sql":"select 1"}`, "c db.raw_query result completed [[1]]\n[image]"}},
		"codex failure": {`{"type":"item.completed","item":{"id":"c","type":"mcp_tool_call","server":"db","tool":"x","error":{"message":"timed out"},"status":"failed"}}`,
			[]string{"c db.x call  ", "c db.x result failed timed out"}},
		"codex command": {`{"type":"item.started","item":{"id":"c","type":"command_execution","command":"ls","status":"in_progress"}}
{"type":"item.completed","item":{"id":"c","type":"command_execution","command":"ls","aggregated_output":"nope","exit_code":2,"status":"completed"}}`,
			[]string{"c command_execution call  ls", "c command_execution result failed nope"}},
		"codex sub-agent": {`{"type":"session_platform.agent_item","event":"item.started","agent":"t1","item":{"id":"c","type":"mcp_tool_call","server":"k3s","tool":"ping","arguments":{"a":1}}}`,
			[]string{`t1 c k3s.ping call  {"a":1}`}},
		"claude": {`{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","id":"c","name":"mcp__k3s__ping"}}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"text","text":"hi"},{"type":"tool_use","id":"c","name":"mcp__k3s__ping","input":{"a":1}}]}}
{"type":"user","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"c","content":"pong"}]}}
{"type":"user","message":{"content":"a prompt"}}`,
			[]string{`c k3s.ping call  {"a":1}`, "c k3s.ping result completed pong"}},
		"mcode": {`{"type":"item.started","item":{"id":"c","type":"tool_call","toolCall":{"name":"bash","status":4}}}
{"type":"item.updated","item":{"id":"c","type":"tool_call","toolCall":{"name":"bash","status":1,"input":{"command":"ls"}}}}
{"type":"item.completed","item":{"id":"c","type":"tool_call","toolCall":{"name":"bash","status":2,"input":{"command":"ls"},"output":{"content":[{"type":"text","text":"a.txt"}]}}}}`,
			[]string{`c bash call  {"command":"ls"}`, "c bash result completed a.txt"}},
		"not calls": {`plain diagnostic
{"type":"item.completed","item":{"id":"m","type":"agent_message","text":"hello"}}
{"type":"item.completed","item":{"id":"r","type":"reasoning","text":"private thought"}}
{"type":"error","message":"boom"}
[1]
`, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, line := range tapToolLog(t, tc.stream) {
				got = append(got, strings.TrimSpace(line.Agent+" "+line.CallID)+" "+line.Tool+" "+line.Phase+" "+line.Status+" "+line.Payload)
			}
			if fmt.Sprintf("%q", got) != fmt.Sprintf("%q", tc.want) {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestToolLogKeepsArgumentsWholeAndCutsResults(t *testing.T) {
	arguments := strings.Repeat("한글\"\\\n", 6000)
	result := strings.Repeat("결과\"\n", 6000)
	record := func(kind string, item map[string]any) string {
		item["id"], item["type"] = "c", "command_execution"
		encoded, _ := json.Marshal(map[string]any{"type": kind, "item": item})
		return string(encoded) + "\n"
	}
	got := map[string]string{}
	for _, line := range tapToolLog(t, record("item.started", map[string]any{"command": arguments})+
		record("item.completed", map[string]any{"command": arguments, "aggregated_output": result})) {
		if line.Offset != len(got[line.Phase]) || line.Next != line.Offset+len(line.Payload) {
			t.Fatalf("%s is not contiguous at %d", line.Phase, line.Offset)
		}
		got[line.Phase] += line.Payload
		if whole := map[string]string{"call": arguments, "result": result}[line.Phase]; line.Total != len(whole) || line.Truncated != (line.Phase == "result") {
			t.Fatalf("%s: total %d, truncated %v", line.Phase, line.Total, line.Truncated)
		}
	}
	if got["call"] != arguments {
		t.Fatal("arguments were not logged whole")
	}
	if cut := got["result"]; !strings.HasPrefix(result, cut) || len(cut) > toolLogResultBytes || len(cut) < toolLogResultBytes-4 {
		t.Fatalf("result was cut to %d bytes", len(cut))
	}
}

func TestToolLogMasksCredentials(t *testing.T) {
	minted := []string{
		"ghs_" + strings.Repeat("a1B2", 9),
		"glc_" + strings.Repeat("a1B2", 9),
		"eyJhbGciOiJI.eyJzdWIiOiIx.c2ln",
	}
	stream, _ := json.Marshal(map[string]any{"type": "item.completed", "item": map[string]any{
		"id": "c", "type": "command_execution", "command": "use known-secret",
		"aggregated_output": strings.Repeat("x", toolLogResultBytes-8) + " " + strings.Join(minted, " "),
	}})
	lines := tapToolLog(t, string(stream))
	if len(lines) < 2 {
		t.Fatalf("%d lines", len(lines))
	}
	for _, line := range lines {
		for _, secret := range append([]string{"known-secret", "ghs_a"}, minted...) {
			if strings.Contains(line.Payload, secret) {
				t.Fatalf("%s reached the log", secret)
			}
		}
	}
}

func TestToolLogDropsAnOversizedRecordAlone(t *testing.T) {
	huge := `{"type":"item.started","item":{"id":"big","type":"web_search","query":"` + strings.Repeat("x", codexMaxRecordBytes) + `"}}`
	var output bytes.Buffer
	tap := newToolLogTap(slog.New(slog.NewJSONHandler(&output, nil)), func(s string) string { return s })
	_, _ = io.WriteString(tap, huge+"\n"+`{"type":"item.started","item":{"id":"next","type":"web_search","query":"q"}}`+"\n")
	if lines := toolLogLines(t, output.Bytes()); len(lines) != 1 || lines[0].CallID != "next" {
		t.Fatalf("got %+v", lines)
	}
	if !strings.Contains(output.String(), "session_tool record dropped") {
		t.Fatal("the drop left no trace")
	}
}

func TestTurnLogsToolCallsOutsideTheConversation(t *testing.T) {
	runner := commandRunnerFunc(func(_ context.Context, _ []string, opts runnerOptions) error {
		_, err := io.WriteString(opts.Stdout, `{"type":"item.started","item":{"id":"c","type":"mcp_tool_call","server":"db","tool":"raw_query","arguments":{"sql":"select known-secret"}}}
{"type":"session_platform.agent_item","event":"item.started","agent":"t1","item":{"id":"s","type":"mcp_tool_call","server":"k3s","tool":"ping","arguments":{"a":1}}}
`)
		return err
	})
	var output bytes.Buffer
	c, err := newClaudeWorkload(claudeConfig{
		StateDir: t.TempDir(), Model: "m", Binary: "b", Runner: runner, Logger: testLogger(),
		CLI: codexCLI{}, Redact: []string{"known-secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	stop := (&agent{claude: c}).startTranscripts(workloadCodexManager, slog.New(slog.NewJSONHandler(&output, nil)))
	if _, err := c.enqueue("go", false); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !bytes.Contains(c.out.snapshot(), []byte("end seq=1 status=ok")) {
		if time.Now().After(deadline) {
			t.Fatalf("the turn did not end: %s", c.out.snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.Close()
	stop()
	lines := toolLogLines(t, output.Bytes())
	if len(lines) != 2 || lines[0].Payload != `{"sql":"select `+redactedLiteral+`"}` || lines[0].Turn != 1 || lines[0].Lane != laneParent || lines[1].Agent != "t1" {
		t.Fatalf("got %+v", lines)
	}
	if text := string(c.out.snapshot()); !strings.Contains(text, "· db.raw_query\n") || strings.Contains(text, "select") || strings.Contains(text, "ping") {
		t.Fatalf("the conversation changed: %s", text)
	}
}
