package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const testMonitorToken = "sk-ant-oat01-monitor-test"

func monitorPodEnv(t *testing.T) managerLane {
	t.Helper()
	for _, name := range codexCredentialEnv {
		t.Setenv(name, "")
	}
	t.Setenv("DATA_PLANE_AGENT_ADDR", "127.0.0.1:8090")
	t.Setenv(k3sMCPProxyURLEnv, "http://127.0.0.1:8093")
	t.Setenv(managerWorkDBMCPURLEnv, "http://127.0.0.1:8093/manager-work-db/mcp")
	t.Setenv(schedulerMCPURLEnv, "http://127.0.0.1:8093/scheduler/mcp")
	t.Setenv(codexModelEnv, "gpt-6")
	t.Setenv(codexReasoningEffortEnv, "xhigh")
	t.Setenv(managerMonitorRunnerEnv, managerMonitorRunnerClaude)
	t.Setenv(managerMonitorClaudeModelEnv, "claude-opus-5-5")
	t.Setenv(managerMonitorClaudeEffortEnv, "high")
	t.Setenv("MONITOR_LANE_PROOF_FILE", filepath.Join(t.TempDir(), "proof"))
	return managerLane{role: laneMonitor, incarnation: "m1", stateDir: filepath.Join(t.TempDir(), "state-monitor")}
}

// AC-N11: the monitor lane's surface is the Codex monitor's — the same servers
// at the same lane addresses — and it never resumes, whatever the worker asks.
func TestClaudeMonitorTurnIsTheLanesOwn(t *testing.T) {
	home := t.TempDir()
	cli := &claudeMonitorCLI{codexCLI: codexCLI{
		lane: laneMonitor, laneIncarnation: "m1", effort: "high", agentBinary: "/agent", k3sProxyURL: "http://127.0.0.1:8093",
		managerWorkDBURL: "http://127.0.0.1:8093/manager-work-db/mcp/lane/monitor/m1",
		schedulerURL:     "http://127.0.0.1:8093/scheduler/mcp/monitor/m1",
		platformToolsURL: "http://127.0.0.1:8093/platform-tools/mcp",
		agentURL:         "http://127.0.0.1:8090/monitor", logger: testLogger(),
		probeSidecar: func(string) (codexSidecar, error) {
			return codexSidecar{configured: true, plugins: monitoringSeed("rules\n", ""), revision: "r1"}, nil
		},
	}}
	if err := cli.ensureHome(home, toolSurface{}); err != nil {
		t.Fatal(err)
	}
	got := cli.argv("claude-runner", "claude-opus-5-5", "--resume", true)
	want := []string{
		"claude-runner", "--mode", "monitor", "--model", "claude-opus-5-5", "--effort", "high",
		// The lane's own K3s MCP address, like the database's and the
		// scheduler's: the approval-gated tools are off this lane's surface
		// whichever runner it is (k3s_mcp_lane.go, AC-J6 monitor exception).
		"--k3s-mcp-url", "http://127.0.0.1:8093/mcp/lane/monitor/m1",
		"--db-mcp-url", "http://127.0.0.1:8093/manager-work-db/mcp/lane/monitor/m1",
		"--scheduler-mcp-url", "http://127.0.0.1:8093/scheduler/mcp/monitor/m1",
		"--platform-mcp-url", "http://127.0.0.1:8093/platform-tools/mcp",
		"--skills-agent", "/agent", "--skills-agent-url", "http://127.0.0.1:8090/monitor",
		"--", "--resume",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q\nwant   %q", got, want)
	}

	// The skills keep the names the Codex lane has them under, where Claude
	// Code looks for them; no Codex config is written for this lane.
	entries, err := os.ReadDir(filepath.Join(home, ".claude", "skills"))
	if err != nil || len(entries) == 0 || !strings.Contains(entries[0].Name(), codexSkillNameSeparator) {
		t.Fatalf("installed skills = %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(home, codexConfigDirName)); !os.IsNotExist(err) {
		t.Fatalf("the Claude lane has a Codex home: %v", err)
	}

	// A sidecar with no token leaves the lane without the K3s MCP and without a
	// refresh, as it does the Codex lane.
	cli.probeSidecar = func(string) (codexSidecar, error) { return codexSidecar{}, nil }
	if err := cli.ensureHome(home, toolSurface{}); err != nil {
		t.Fatal(err)
	}
	if bare := cli.argv("r", "m", "p", false); slices.Contains(bare, "--k3s-mcp-url") || slices.Contains(bare, "--skills-agent-url") {
		t.Fatalf("argv without a sidecar token = %q", bare)
	}
}

// Constraint C3's exception is the monitor lane's process alone: the token is
// gone from the environment every other runner inherits, and it is redacted.
func TestManagerMonitorTokenReachesOnlyTheMonitorsRunner(t *testing.T) {
	t.Setenv(managerMonitorClaudeTokenEnv, testMonitorToken)
	token := takeManagerMonitorClaudeToken()
	if token != testMonitorToken {
		t.Fatalf("token = %q", token)
	}
	for _, entry := range environmentWithHome("/h") {
		if strings.Contains(entry, testMonitorToken) {
			t.Fatalf("another lane's runner would inherit %s", entry)
		}
	}

	lane := monitorPodEnv(t)
	t.Setenv(managerMonitorCodexEffortEnv, "invalid")
	t.Setenv(managerMonitorCodexModelEnv, "gpt-6.3-astra")
	t.Setenv(managerMonitorClaudeModelEnv, "claude-opus-5-6")
	t.Setenv(managerMonitorClaudeEffortEnv, "medium")
	cfg, err := claudeMonitorConfigFromEnv(workloadCodexManager, testLogger(), token, lane)
	if err != nil {
		t.Fatal(err)
	}
	// Restore mode: a boot would wait out codexSidecarWait for the absent proxy.
	cfg.RestoreMode = true
	w, err := newClaudeWorkload(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if !slices.Contains(w.runEnv, claudeOAuthTokenEnv+"="+testMonitorToken) {
		t.Fatal("the monitor's runner has no token to sign in with")
	}
	if !slices.ContainsFunc(w.runEnv, func(e string) bool { return strings.HasPrefix(e, monitorProofEnv+"=") }) {
		t.Fatal("the monitor's runner has no lane proof")
	}
	if got := w.redactString("x " + testMonitorToken); strings.Contains(got, testMonitorToken) {
		t.Fatalf("the token is not redacted: %q", got)
	}
	if w.authSlot != nil {
		t.Fatal("the Claude lane copies the Codex login")
	}
	if w.binary != defaultClaudeMonitorRunnerBinary {
		t.Fatalf("runner = %q, want %q", w.binary, defaultClaudeMonitorRunnerBinary)
	}
	if got := w.cli.(*claudeMonitorCLI).effort; got != "medium" {
		t.Fatalf("Claude monitor effort = %q, want medium", got)
	}
	if w.model != "claude-opus-5-6" || w.cli.workloadName() != workloadCodexManager {
		t.Fatalf("model %q, workload %q", w.model, w.cli.workloadName())
	}
}

func TestCodexManagerLaneModelAndEffort(t *testing.T) {
	for _, tc := range []struct {
		name, role, model, effort, wantModel, wantEffort string
	}{
		{"chat", laneParent, "other", "medium", "gpt-6.3-astra", "high"},
		{"monitor", laneMonitor, "gpt-6.3-astra", "medium", "gpt-6.3-astra", "medium"},
		{"inherit both", laneMonitor, "", "", "gpt-6.3-astra", "high"},
		{"model only", laneMonitor, "other", "", "other", "high"},
		{"effort only", laneMonitor, "", "medium", "gpt-6.3-astra", "medium"},
		{"invalid monitor effort", laneMonitor, "", "max", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lane := monitorPodEnv(t)
			lane.role = tc.role
			t.Setenv(authSlotDirEnv, t.TempDir())
			t.Setenv(managerMonitorRunnerEnv, managerMonitorRunnerCodex)
			t.Setenv(codexModelEnv, "gpt-6.3-astra")
			t.Setenv(codexReasoningEffortEnv, "high")
			t.Setenv(managerMonitorCodexModelEnv, tc.model)
			t.Setenv(managerMonitorCodexEffortEnv, tc.effort)
			w, err := newCodexWorkloadFromEnv(workloadCodexManager, testLogger(), true, lane)
			if w != nil {
				defer w.Close()
			}
			if tc.wantModel == "" {
				if err == nil || !strings.Contains(err.Error(), managerMonitorCodexEffortEnv) {
					t.Fatalf("expected monitor effort error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := w.cli.argv("runner", w.model, "prompt", false)
			want := []string{"runner", "--model", tc.wantModel, "--effort", tc.wantEffort, "--", "prompt"}
			if !slices.Equal(got, want) {
				t.Fatalf("argv = %q, want %q", got, want)
			}
		})
	}
}

func TestManagerMonitorRunnerRefusesWhatItCannotRun(t *testing.T) {
	for _, tc := range []struct{ name, env, value, token, want string }{
		{"unknown runner", managerMonitorRunnerEnv, "claud", testMonitorToken, managerMonitorRunnerEnv},
		{"no token", managerMonitorRunnerEnv, "claude", "", managerMonitorClaudeTokenEnv},
		{"token with a newline", managerMonitorRunnerEnv, "claude", "a\nb", "whitespace"},
		{"codex's effort", managerMonitorClaudeEffortEnv, "minimal", testMonitorToken, managerMonitorClaudeEffortEnv},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lane := monitorPodEnv(t)
			t.Setenv(tc.env, tc.value)
			w, err := newManagerMonitorFromEnv(workloadCodexManager, testLogger(), tc.token, lane)
			if err == nil {
				w.Close()
				t.Fatal("started")
			}
			if !strings.Contains(err.Error(), tc.want) || (tc.token != "" && strings.Contains(err.Error(), tc.token)) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// The lines below are what Claude Code 2.1.345 prints through the Agent SDK,
// trimmed: a K3s session page arrives as a labelled text part, and
// tool_use_result holds it whole when the model was shown a shortened one.
func claudeToolUse(id, name string, input map[string]any) string {
	line, _ := json.Marshal(map[string]any{"type": "assistant", "parent_tool_use_id": nil, "message": map[string]any{
		"content": []any{map[string]any{"type": "tool_use", "id": id, "name": name, "input": input}}}})
	return string(line) + "\n"
}

func claudeToolReply(id, uri string, body map[string]any, shortened bool) string {
	text, _ := json.Marshal(body)
	label := string(text)
	if uri != "" {
		label = "[Resource from k3s at " + uri + "] " + label
	}
	whole := []any{map[string]any{"type": "text", "text": label}}
	var shown any = whole
	if shortened {
		shown = "<persisted-output>\nOutput too large"
	}
	line, _ := json.Marshal(map[string]any{"type": "user", "parent_tool_use_id": nil, "tool_use_result": whole, "message": map[string]any{
		"content": []any{map[string]any{"type": "tool_result", "tool_use_id": id, "content": shown}}}})
	return string(line) + "\n"
}

// AC-N18: the platform collects a worker's result by the receipt the monitor's
// own write left. A Claude monitor has to leave the same one.
func TestClaudeMonitorLeavesTheWorkerReceipt(t *testing.T) {
	const target, ticket, payload = "worker-one", "e1.2", "Compare release dates."
	assignment := workAssignment{TaskID: "t", TurnID: 3, ClaimToken: "c", OperationKey: "compare", OperationTarget: target, Instruction: payload}
	dispatch := map[string]any{"task_id": "t", "turn_id": 3, "claim_token": "c", "dispatch_state": dispatchIntended, "operation_key": "compare", "operation_target": target}
	done := map[string]any{"ticket": ticket, "seq": 2, "state": turnTicketDone, "status": "ok", "ended_at": "2026-12-17T00:00:09Z", "final_answer": "Monday."}

	var index workerReceiptIndex
	var out bytes.Buffer
	p := newClaudeMonitorProjector(&out)
	p.recordTo(&index, nil, nil)
	stream := claudeToolUse("a", "mcp__db__turn_dispatch", dispatch) +
		claudeToolReply("a", "", map[string]any{"turn_id": 3, "operation_key": "compare", "operation_target": target, "dispatch_state": dispatchIntended}, false) +
		claudeToolUse("b", "mcp__k3s__session_write", map[string]any{"id": target, "payload": payload}) +
		claudeToolReply("b", "urn:session:"+target, map[string]any{"session": map[string]any{"id": target}, "ticket": ticket, "accepted_seq": 2}, false) +
		claudeToolUse("c", "mcp__k3s__session_read", map[string]any{"id": target}) +
		claudeToolReply("c", "urn:session:"+target, map[string]any{"session": map[string]any{"id": target}, "turns": []any{done}}, true)
	if _, err := p.Write([]byte(stream)); err != nil {
		t.Fatal(err)
	}
	receipt, ok := index.lookup(assignmentKey(assignment))
	if !ok || receipt.Ticket != ticket || receipt.AcceptedSeq != 2 || receipt.Target != target {
		t.Fatalf("receipt = %+v, %v", receipt, ok)
	}
	if receipt.Turn == nil || receipt.Turn.FinalAnswer != "Monday." {
		t.Fatalf("the worker's final did not reach the receipt: %+v", receipt.Turn)
	}
	if got, want := out.String(), "· db.turn_dispatch\n· k3s.session_write\n· k3s.session_read\n"; got != want {
		t.Fatalf("conversation = %q, want %q", got, want)
	}

	// A write the gateway refused leaves none.
	index = workerReceiptIndex{}
	p = newClaudeMonitorProjector(&out)
	p.recordTo(&index, nil, nil)
	refused := strings.Replace(claudeToolReply("b", "", map[string]any{}, false), `"type":"tool_result"`, `"is_error":true,"type":"tool_result"`, 1)
	stream = claudeToolUse("a", "mcp__db__turn_dispatch", dispatch) +
		claudeToolReply("a", "", map[string]any{"turn_id": 3, "operation_key": "compare", "operation_target": target, "dispatch_state": dispatchIntended}, false) +
		claudeToolUse("b", "mcp__k3s__session_write", map[string]any{"id": target, "payload": payload}) + refused
	if _, err := p.Write([]byte(stream)); err != nil {
		t.Fatal(err)
	}
	if got, ok := index.lookup(assignmentKey(assignment)); ok {
		t.Fatalf("a refused write left %+v", got)
	}
}

// AC-N16: the same two kinds of event as a Codex turn, and none of a call's
// arguments, results or failure text.
func TestClaudeMonitorPublishesWordsAndToolNamesOnly(t *testing.T) {
	book := newTurnTicketBook()
	n := book.issue("2026-12-17T00:00:00Z")
	book.markPublishing(n)
	var desk steerDesk
	var out bytes.Buffer
	p := newClaudeMonitorProjector(&out)
	p.recordTo(nil, book.eventSink(n), func() string { return "2026-12-17T00:00:01Z" })
	p.hearSteerReplies(&desk)
	desk.openFor(&bytes.Buffer{}, 0)
	reply := make(chan steerOutcome, 1)
	desk.waiting["steer-1"] = reply

	stream := `{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Looking."}}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"thinking","thinking":"secret thoughts"}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"text","text":"Looking."}]}}
` + claudeToolUse("a", "mcp__k3s__pod_list", map[string]any{"ns": "prod-secrets"}) +
		`{"type":"stream_event","event":{"type":"message_stop"}}
{"type":"session_platform.steer","id":"steer-1","status":"applied"}
{"type":"user","parent_tool_use_id":null,"tool_use_result":"Error: no access to prod-secrets","message":{"content":[{"type":"tool_result","tool_use_id":"a","is_error":true,"content":"no access to prod-secrets"}]}}
` + claudeToolUse("b", "Skill", map[string]any{"skill": "codex-session--task-lifecycle"}) +
		`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Done."}}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"text","text":"Done."}]}}
{"type":"result","subtype":"success","is_error":false,"result":"Done."}
`
	if _, err := p.Write([]byte(stream)); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "Looking.\n· k3s.pod_list\nerror: k3s.pod_list: no access to prod-secrets\n· Skill\nDone.\n"; got != want {
		t.Fatalf("conversation = %q, want %q", got, want)
	}
	if final, _, _ := p.turnFinal(); final != "Done." {
		t.Fatalf("final = %q", final)
	}
	select {
	case outcome := <-reply:
		if !outcome.applied() {
			t.Fatalf("steer outcome = %+v", outcome)
		}
	default:
		t.Fatal("the steering reply reached nobody")
	}
	events, _, collected := book.publicEvents(n)
	var got []string
	for _, e := range events {
		got = append(got, e.Kind+":"+e.Text+e.Tool+":"+e.Status)
	}
	want := []string{
		turnPublicEventMessage + ":Looking.:",
		turnPublicEventTool + ":k3s.pod_list:" + turnPublicToolStarted,
		turnPublicEventTool + ":k3s.pod_list:" + turnPublicToolFailed,
		turnPublicEventTool + ":Skill:" + turnPublicToolStarted,
		turnPublicEventMessage + ":Done.:",
	}
	if !collected || !reflect.DeepEqual(got, want) {
		t.Fatalf("published = %q\nwant        %q", got, want)
	}
}

// AC-J7: one clone reaches both lanes, each in the directory its CLI reads.
func TestPluginRefreshReachesAClaudeMonitor(t *testing.T) {
	home := t.TempDir()
	cli := &claudeMonitorCLI{codexCLI: codexCLI{logger: testLogger()}}
	result, err := cli.installPluginSeed(home, pluginSeed{configured: true, sidecar: codexSidecar{plugins: monitoringSeed("rules v2\n", ""), revision: "r2"}})
	if err != nil || result.Revision != "r2" || len(result.Added) == 0 {
		t.Fatalf("refresh = %+v, %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", result.Added[0], "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(codexSkillsDir(home)); !os.IsNotExist(err) {
		t.Fatalf("the refresh wrote Codex's skills directory too: %v", err)
	}
}
