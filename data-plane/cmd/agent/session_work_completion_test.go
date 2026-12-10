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
	book := call(taskBookGetTool, map[string]any{"task_id": id})
	details := book["details"].(map[string]any)
	if remaining, exists := details["remaining"]; exists {
		steps, ok := remaining.([]any)
		if !ok || len(steps) != 0 {
			t.Fatalf("outstanding ledger work: %v", remaining)
		}
	}
	details["criteria_met"], details["remaining"] = true, []any{}
	evidence := fmt.Sprintf("Turn %d ticket %s reported %s. All assignments and requests closed.", resultID, answer.Ticket, observation)
	call(taskBookPutTool, map[string]any{
		"task_id": id, "request_id": key, "expected_book_version": book["book_version"],
		"record": map[string]any{
			"stage": book["stage"], "owner": book["owner"], "sessions": book["sessions"], "details": details,
			"completion_check": map[string]any{
				"result_turn_id": resultID, "completion_criteria": criterion, "evidence": evidence,
			},
		},
	})
}

func verifyWorkResult(t *testing.T, s *managerWorkDB, id, key string, turn int64, answer turnTicketAnswer) {
	t.Helper()
	recordFixtureCompletion(t, func(name string, args map[string]any) map[string]any { return mustWork(t, s, name, args) }, id, key, turn, answer)
}

func resultCheckArgs(t *testing.T, s *managerWorkDB, id string, turn int64, key string) map[string]any {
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
	s, _ := newTestManagerWorkDB(t)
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
