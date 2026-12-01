package main

import "testing"

func resultCheckArgs(t *testing.T, s *sessionDB, id string, turn int64, key string) map[string]any {
	t.Helper()
	book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
	task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	details := book["details"].(map[string]any)
	details["criteria_met"], details["remaining"] = true, []any{}
	return map[string]any{"task_id": id, "expected_book_version": book["book_version"], "request_id": key,
		"record": map[string]any{"stage": book["stage"], "owner": book["owner"], "sessions": book["sessions"], "details": details,
			"completion_check": map[string]any{"result_turn_id": turn, "completion_criteria": task["completion_criteria"], "evidence": "Compared the collected result to the recorded criterion."}}}
}

func TestCompletionCheckRequiresASeparateResultJudgement(t *testing.T) {
	s, _ := newTestSessionDB(t)
	const id = "verified-result"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	turn := int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, turn, answer)
	finish := terminalTaskPut(t, s, id, "finish", workStatusCompleted)
	wantWorkCode(t, s, "task_put", finish, "conflict")
	check := resultCheckArgs(t, s, id, turn, "verify")
	record := check["record"].(map[string]any)
	finish["record"] = record
	wantWorkCode(t, s, "task_put", finish, "invalid_argument")
	delete(finish, "record")
	details := record["details"].(map[string]any)
	details["remaining"] = []any{"verify diff"}
	wantWorkCode(t, s, taskBookPutTool, check, "conflict")
	details["remaining"] = []any{}
	mustWork(t, s, taskBookPutTool, check)
	bookWithDetails(t, s, id, "followup", map[string]any{"criteria_met": true, "remaining": []any{"verify diff"}})
	wantWorkCode(t, s, "task_put", finish, "conflict")
	bookWithDetails(t, s, id, "cleared", map[string]any{"criteria_met": true, "remaining": []any{}})
	wantWorkCode(t, s, "task_put", finish, "conflict")
	mustWork(t, s, taskBookPutTool, resultCheckArgs(t, s, id, turn, "verify-again"))
	mustWork(t, s, "task_put", finish)
	mustWork(t, s, "task_put", finish)
}

func TestReviewChoiceTextMustIdentifyOneOfferedAction(t *testing.T) {
	s, _ := newTestSessionDB(t)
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
