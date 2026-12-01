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
