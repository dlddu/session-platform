package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func parentUtterance(t *testing.T, s *managerWorkDB, parent workCaller, state, reply string, calls ...map[string]any) string {
	t.Helper()
	runner := newFakeClaudeRunner()
	runner.output = func(_ int, opts runnerOptions) {
		enc := json.NewEncoder(opts.Stdout)
		for _, call := range calls {
			name := call["tool"].(string)
			args := call["arguments"].(map[string]any)
			result := managerWorkDBCall(t, managerWorkDBLaneHandler(s, parent), "tools/call", map[string]any{"name": name, "arguments": args}).Result
			_ = enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"type": "mcp_tool_call", "server": codexManagerWorkDBServerName,
				"tool": name, "arguments": args, "status": "completed", "result": result}})
		}
		_ = enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"type": "agent_message", "phase": "final_answer", "text": reply}})
	}
	agent, server := newCodexTestServer(t, runner, platformDefaultModel, false, state, newCodexTestCLI(t, codexSidecar{}, nil))
	s.parentAgent, _ = newAgentLoopbackClient(server.URL, false)
	queued, err := agent.enqueueWithReceipt("a person's words", false)
	if err != nil {
		t.Fatal(err)
	}
	waitForIdleLane(t, agent)
	return queued.Ticket
}

func restartParent(t *testing.T, s *managerWorkDB, state string) {
	t.Helper()
	_, server := newCodexTestServer(t, newFakeClaudeRunner(), platformDefaultModel, false, state, newCodexTestCLI(t, codexSidecar{}, nil))
	s.parentAgent, _ = newAgentLoopbackClient(server.URL, false)
}

func openRequestOn(t *testing.T, s *managerWorkDB, id, text string) int64 {
	t.Helper()
	if code := storeLegacyAppRequest(t, s, "request-"+id, id, text); code != http.StatusCreated {
		t.Fatalf("submit: %d", code)
	}
	return latestRequestTurn(t, s, id)
}

func collectAs(t *testing.T, s *managerWorkDB, caller workCaller, args map[string]any, code, says string) map[string]any {
	t.Helper()
	got, rpcErr := laneTool(t, s, caller, turnCollectTool, args)
	gotCode, _ := got["code"].(string)
	message, _ := got["error"].(string)
	if rpcErr != "" || gotCode != code || !strings.Contains(message, says) {
		t.Fatalf("turn_collect %v = %v %s, want %q saying %q", args, got, rpcErr, code, says)
	}
	return got
}

func TestAReplyTheParentNeverBoundIsCollectedAfterARestart(t *testing.T) {
	s, parent, monitor := newLaneTestDB(t)
	const id = "unbound"
	newWorkTask(t, s, id, "seed", nil)
	newWorkTask(t, s, "other", "seed-other", nil)
	turn := openRequestOn(t, s, id, "Judge the 210 questions again.")
	state := t.TempDir()
	reply := "All 210 questions are judged; 181 stay in review."
	ticket := parentUtterance(t, s, parent, state, reply, map[string]any{"tool": "task_get", "arguments": map[string]any{"id": id}})
	restartParent(t, s, state)

	refused := collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": turn}, "conflict", ticket)
	if !strings.Contains(refused["error"].(string), "210 questions") {
		t.Fatalf("the offer does not say what the reply was: %v", refused)
	}
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": turn, "reply_ticket": "gone-1"}, "conflict", "no kept parent reply")
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": turn, "reply_ticket": ticket, "carried_by_turn_id": 9}, "invalid_argument", "one piece of evidence")
	otherTurn := openRequestOn(t, s, "other", "Unrelated.")
	collectAs(t, s, monitor, map[string]any{"task_id": "other", "turn_id": otherTurn, "reply_ticket": ticket}, "conflict", "no kept parent reply")

	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turn, "request_id": "notes", "turn": map[string]any{"explanation": "The monitor's own notes."}})
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": turn, "reply_ticket": ticket}, "conflict", "already carries an explanation")
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turn, "request_id": "clear", "turn": map[string]any{"explanation": nil}})

	for range 2 {
		got := collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": turn, "reply_ticket": ticket}, "", "")
		closed := got["turn"].(map[string]any)
		if got["collected"] != collectedClosed || closed["explanation"] != reply || closed["ended_at"] == nil || closed["response"] != nil || closed["session_seq"] != nil {
			t.Fatalf("collected reply: %v", got)
		}
	}
}

func TestABoundReplySurvivesATaskVersionThatMoved(t *testing.T) {
	s, parent, monitor := newLaneTestDB(t)
	const id = "moved"
	newWorkTask(t, s, id, "seed", nil)
	older := openRequestOn(t, s, id, "Explain the comparison.")
	appended := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "newer", "turn": map[string]any{"request": "And the second one."}})
	newer := int64(appended["turn"].(map[string]any)["id"].(float64))
	ticket := parentUtterance(t, s, parent, t.TempDir(), "It uses Monday's release.",
		map[string]any{"tool": parentReplyTool, "arguments": map[string]any{"task_id": id, "turn_id": older}})
	putWorkTaskStatus(t, s, id, "reword", workStatusPlanned)

	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": older}, "conflict", ticket)
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": newer, "reply_ticket": ticket}, "conflict", "answered a different one")
	if got := collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": older, "reply_ticket": ticket}, "", ""); got["collected"] != collectedClosed {
		t.Fatalf("bound reply: %v", got)
	}
}

func TestAReplyFromBeforeTheRequestIsNotItsAnswer(t *testing.T) {
	q := openRequest{TaskID: "task", TurnID: 7, RequestedAt: "2026-12-25T00:38:05Z"}
	for name, test := range map[string]struct {
		reply parentReplyRecord
		want  bool
	}{
		"before":          {parentReplyRecord{EndedAt: "2026-12-25T00:38:04Z"}, false},
		"after":           {parentReplyRecord{EndedAt: "2026-12-25T00:40:00Z"}, true},
		"bound here":      {parentReplyRecord{EndedAt: "2026-12-25T00:40:00Z", BoundTask: "task", BoundTurn: 7}, true},
		"bound elsewhere": {parentReplyRecord{EndedAt: "2026-12-25T00:40:00Z", BoundTask: "task", BoundTurn: 8}, false},
		"no end":          {parentReplyRecord{}, false},
	} {
		if got := q.couldAnswer(test.reply); got != test.want {
			t.Errorf("%s = %v, want %v", name, got, test.want)
		}
	}
}

func TestARequestIsClosedByTheLaterTurnThatCarriedIt(t *testing.T) {
	s, _, monitor := newLaneTestDB(t)
	const id = "carried"
	newWorkTask(t, s, id, "seed", nil)
	request := openRequestOn(t, s, id, "Judge the 210 questions again and hand the result over.")
	const notes = "The parent's judgement was taken over here; the rest went out as the next turn."
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": request, "request_id": "notes", "turn": map[string]any{"explanation": notes}})
	carry := func(tag, instruction string) (int64, fixtureWorkerAnswer) {
		turn := int64(mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": tag,
			"turn": map[string]any{"instruction": instruction}})["turn"].(map[string]any)["id"].(float64))
		return turn, takeTaskTurn(t, s, id, "key-"+tag, turn, instruction)
	}
	n := strconv.FormatInt(request, 10)
	unrelated, unrelatedAnswer := carry("unrelated", "Check PR #"+n+" only.")
	unrelatedAnswer.close()
	carrier, answer := carry("carrier", "턴 "+n+"의 부모 결과를 인수하세요.")

	args := map[string]any{"task_id": id, "turn_id": request, "carried_by_turn_id": unrelated}
	collectAs(t, s, monitor, args, "conflict", "does not name turn")
	args["carried_by_turn_id"] = carrier
	collectAs(t, s, monitor, args, "conflict", "collected and closed result")
	answer.close()
	for range 2 {
		got := collectAs(t, s, monitor, args, "", "")
		turn := got["turn"].(map[string]any)
		if got["collected"] != collectedHandedOver || got["carried_by_turn_id"] != float64(carrier) || turn["explanation"] != notes || turn["ended_at"] != answer.EndedAt || turn["response"] != nil {
			t.Fatalf("carried request: %v", got)
		}
	}
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": carrier, "carried_by_turn_id": carrier}, "conflict", "nobody was handed")

	wantWorkCode(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, request, "handed-over"), "conflict")
	mustWork(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, carrier, "judge-carrier"))
}

func TestACarriedRequestSaysWhatBecameOfIt(t *testing.T) {
	s, _, monitor := newLaneTestDB(t)
	const id = "silent"
	newWorkTask(t, s, id, "seed", nil)
	request := openRequestOn(t, s, id, "Do it.")
	instruction := "Carry request " + strconv.FormatInt(request, 10) + "."
	turn := int64(mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "carrier",
		"turn": map[string]any{"instruction": instruction}})["turn"].(map[string]any)["id"].(float64))
	takeTaskTurn(t, s, id, "key", turn, instruction).close()
	collectAs(t, s, monitor, map[string]any{"task_id": id, "turn_id": request, "carried_by_turn_id": turn}, "conflict", "write in explanation")
}

func TestNamesTurnReadsWholeNumbers(t *testing.T) {
	for text, want := range map[string]bool{
		"1066 부모 결과를 인수하고": true, "턴1066의 후속": true, "(1066)": true, "turn 1066.": true,
		"PR #1066": false, "11066": false, "10660": false, "a1066b": false, "": false,
	} {
		if got := namesTurn(text, 1066); got != want {
			t.Errorf("namesTurn(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestKeptRepliesDropTheOldestFirst(t *testing.T) {
	dir := t.TempDir()
	for n := 1; n <= parentRepliesKept+2; n++ {
		if err := os.WriteFile(filepath.Join(dir, "zz-"+strconv.Itoa(n)+".json"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "100-1.json"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := pruneParentReplies(dir); err != nil {
		t.Fatal(err)
	}
	names, err := parentReplyFiles(dir)
	if err != nil || len(names) != parentRepliesKept || names[0] != "100-1.json" || names[len(names)-1] != "zz-4.json" {
		t.Fatalf("kept %d replies, %v, first %s last %s", len(names), err, names[0], names[len(names)-1])
	}
}
