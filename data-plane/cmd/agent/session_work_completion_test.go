package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func mergedPRObservation(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("testdata/merged-pr-290.json")
	if err != nil {
		t.Fatal(err)
	}
	var pr struct {
		URL    string    `json:"html_url"`
		Merged bool      `json:"merged"`
		At     time.Time `json:"merged_at"`
		SHA    string    `json:"merge_commit_sha"`
	}
	if err := json.Unmarshal(data, &pr); err != nil {
		t.Fatal(err)
	}
	if !pr.Merged || pr.At.IsZero() || len(pr.SHA) != 40 || pr.URL != "https://github.com/dlddu/session-platform/pull/290" {
		t.Fatalf("invalid archived PR: %+v", pr)
	}
	return fmt.Sprintf("%s merged at %s, commit %s", pr.URL, pr.At.Format(time.RFC3339), pr.SHA)
}

func recordFixtureCompletion(t *testing.T, call func(string, map[string]any) map[string]any, id, key string, resultID int64, answer turnTicketAnswer) {
	t.Helper()
	task := call("task_get", map[string]any{"id": id})["task"].(map[string]any)
	criterion := task["completion_criteria"]
	observation := mergedPRObservation(t)
	if (criterion != "PR 이 머지되면 끝" && criterion != "decided") || answer.Ticket == "" || answer.EndedAt == "" || !strings.Contains(answer.FinalAnswer, observation) {
		t.Fatalf("criterion %v not established by ticket %+v", criterion, answer)
	}
	page := call("turn_list", map[string]any{"task_id": id})
	found := false
	for _, row := range page["turns"].([]any) {
		turn := row.(map[string]any)
		if turn["ended_at"] == nil && (turn["request"] != nil || turn["question"] != nil || turn["instruction"] != nil) {
			t.Fatalf("unfinished turn: %v", turn)
		}
		if turn["id"] == float64(resultID) {
			found = turn["ended_at"] == answer.EndedAt && (turn["response"] == answer.FinalAnswer || turn["explanation"] == answer.FinalAnswer)
		}
	}
	if !found || page["next_cursor"] != nil {
		t.Fatalf("cannot verify collected result %s/%d from %v", id, resultID, page)
	}
	// The counter the verdict swaps on is answered beside the task, so this
	// fixture needs no retired call to record one.
	snapshot := call("task_get", map[string]any{"id": id})
	bookVersion := snapshot["book_version"]
	evidence := fmt.Sprintf("Turn %d ticket %s reported %s. All assignments and requests closed.", resultID, answer.Ticket, observation)
	call(taskCompletionVerdictTool, map[string]any{
		"task_id": id, "request_id": key, "expected_book_version": bookVersion,
		"task_version": task["version"], "turn_version": snapshot["turn_version"], "checks": fixtureChecks(resultID), "result_turn_id": resultID, "completion_criteria": criterion, "evidence": evidence,
	})
}

func verifyWorkResult(t *testing.T, s *managerWorkDB, id, key string, turn int64, answer turnTicketAnswer) {
	t.Helper()
	recordFixtureCompletion(t, func(name string, args map[string]any) map[string]any { return mustWork(t, s, name, args) }, id, key, turn, answer)
}

// legacyVerdictRecordArgs is the verdict as the generic bookkeeping write
// carried it. It is kept for the checks that are about that write's own shape —
// the retired completion_check alias and the refusal to accept a record on
// task_put — and for nothing else.
func legacyVerdictRecordArgs(t *testing.T, s *managerWorkDB, id string, turn int64, key string) map[string]any {
	t.Helper()
	book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
	task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	details := book["details"].(map[string]any)
	details["criteria_met"], details["remaining"] = true, []any{}
	return map[string]any{"task_id": id, "expected_book_version": book["book_version"], "request_id": key,
		"record": map[string]any{"stage": book["stage"], "owner": book["owner"], "sessions": book["sessions"], "details": details,
			"completion_verdict": map[string]any{"task_version": task["version"], "turn_version": turnVersionOfTask(t, s, id), "checks": fixtureChecks(turn), "result_turn_id": turn, "completion_criteria": task["completion_criteria"], "evidence": "Compared the collected result to the recorded criterion."}}}
}

func resultVerdictArgs(t *testing.T, s *managerWorkDB, id string, turn int64, key string) map[string]any {
	t.Helper()
	answer := mustWork(t, s, "task_get", map[string]any{"id": id})
	task := answer["task"].(map[string]any)
	return map[string]any{"task_id": id, "request_id": key,
		"expected_book_version": answer["book_version"],
		"task_version":          task["version"], "turn_version": answer["turn_version"], "checks": fixtureChecks(turn), "result_turn_id": turn, "completion_criteria": task["completion_criteria"],
		"evidence": "Compared the collected result to the recorded criterion."}
}

// A completion verdict is the monitor's judgement on one collected result,
// written with task_book_put and validated there, and completing a task
// requires it (AC-N19): task_put cannot write completed without one, nor with
// one that quotes criteria the write is replacing.
func TestCompletionNeedsTheMonitorsVerdict(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "verified-result"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	turn := int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, turn, answer)
	verdict := legacyVerdictRecordArgs(t, s, id, turn, "verify")
	record := verdict["record"].(map[string]any)
	finish := terminalTaskPut(t, s, id, "finish", workStatusCompleted)
	finish["record"] = record
	wantWorkCode(t, s, "task_put", finish, "invalid_argument")
	delete(finish, "record")
	if refused, code := workCall(t, s, "task_put", finish); code != "conflict" || !strings.Contains(refused["error"].(string), "completion verdict") {
		t.Fatalf("completing with no verdict = %q %v", code, refused)
	}
	details := record["details"].(map[string]any)
	details["remaining"] = []any{"verify diff"}
	wantWorkCode(t, s, taskBookPutTool, verdict, "conflict")
	details["remaining"] = []any{}
	mustWork(t, s, taskBookPutTool, verdict)
	reworded := terminalTaskPut(t, s, id, "finish-reworded", workStatusCompleted)
	reworded["task"].(map[string]any)["completion_criteria"] = "PR 이 머지되고 배포되면 끝"
	wantWorkCode(t, s, "task_put", reworded, "conflict")
	mustWork(t, s, "task_put", finish)
	if got := storedStatusOf(t, s, id); got != workStatusCompleted {
		t.Fatalf("status = %q, want completed", got)
	}
	// Correcting a completed task's title is not a second way in.
	retitle := terminalTaskPut(t, s, id, "retitle", workStatusCompleted)
	retitle["task"].(map[string]any)["title"] = "다시 쓴 제목"
	mustWork(t, s, "task_put", retitle)
}

// A monitor still running the skill that names the verdict completion_check
// is read the same way; sending both names with different values is refused.
func TestACompletionCheckIsReadAsTheVerdict(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "old-name"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	turn := int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, turn, answer)
	verdict := legacyVerdictRecordArgs(t, s, id, turn, "both")
	record := verdict["record"].(map[string]any)
	other := map[string]any{}
	for k, v := range record["completion_verdict"].(map[string]any) {
		other[k] = v
	}
	other["evidence"] = "something else"
	record["completion_check"] = other
	wantWorkCode(t, s, taskBookPutTool, verdict, "invalid_argument")
	old := legacyVerdictRecordArgs(t, s, id, turn, "old")
	oldRecord := old["record"].(map[string]any)
	oldRecord["completion_check"] = oldRecord["completion_verdict"]
	delete(oldRecord, "completion_verdict")
	mustWork(t, s, taskBookPutTool, old)
	got := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
	if kept, _ := got["completion_verdict"].(map[string]any); kept == nil || kept["result_turn_id"] != float64(turn) {
		t.Fatalf("verdict sent under the old name: %v", got)
	}
	if _, named := got["completion_check"]; named {
		t.Fatalf("the old name is still answered: %v", got)
	}
}

func TestReviewChoiceTextMustIdentifyOneOfferedAction(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "duplicate-offer"
	newWorkTask(t, s, id, "new", nil)
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "draft", "turn": map[string]any{"instruction": "Review the report"}})["turn"].(map[string]any)
	ask := repoApproval()
	ask["choices"] = []any{map[string]any{"label": "Accept", "action": workDecisionAccept, "request_text": "Confirm"}, map[string]any{"label": "Reject", "action": workDecisionReject, "request_text": "Confirm"}}
	tv, bv := taskGuardsOf(t, s, id)
	wantWorkCode(t, s, taskReviewOpenTool, map[string]any{"task_id": id, "turn_id": turn["id"], "expected_version": taskVersionOf(t, s, id), "expected_turn_version": tv, "expected_book_version": bv, "request_id": "offer", "review": ask}, "invalid_argument")
	if turnVersion, bookVersion := taskGuardsOf(t, s, id); turnVersion != tv || bookVersion != bv {
		t.Fatal("malformed offer changed the task's guards")
	}
}
