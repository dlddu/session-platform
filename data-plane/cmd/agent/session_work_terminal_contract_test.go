package main

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func terminalTaskPut(t *testing.T, s *managerWorkDB, id, key, status string) map[string]any {
	t.Helper()
	return map[string]any{"id": id, "request_id": key, "expected_version": taskVersionOf(t, s, id), "task": map[string]any{
		"session_id": "worker-1", "title": "result", "description": "report", "completion_criteria": "PR 이 머지되면 끝", "status": status}}
}

func TestTerminalCancelAndMetadataAmend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "cancel-result"
	question := terminalFixture(t, s, workViewHandler(t, s), id)
	if status := submitReviewAnswer(t, workViewHandler(t, s), "cancel-receipt", id, "이 결과의 작업을 취소합니다", &question); status != http.StatusCreated {
		t.Fatal(status)
	}
	receipt := latestRequestTurn(t, s, id)
	result := collectAssignedTurn(t, s, id, receipt)
	_, book := taskGuardsOf(t, s, id)
	mustWork(t, s, taskReviewResumeTool, map[string]any{"task_id": id, "expected_version": taskVersionOf(t, s, id), "expected_book_version": book, "request_id": "cancel-taken", "outcome": map[string]any{"evidence": "cancel choice received", "remaining": "stop the work"}})
	closeCollected(t, s, id, receipt, result)
	bookWithDetails(t, s, id, "stop", map[string]any{"cancelled": true})
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "cancel", workStatusCancelled))
	update := terminalTaskPut(t, s, id, "retitle", workStatusCancelled)
	update["task"].(map[string]any)["title"] = "stopped report"
	task := mustWork(t, s, "task_put", update)["task"].(map[string]any)
	if task["status"] != workStatusCancelled || task["title"] != "stopped report" {
		t.Fatal(task)
	}
	// Cancelled is as final as completed: the person's request is refused.
	if status := submitReviewAnswer(t, workViewHandler(t, s), "after-cancel", id, "다시 해 주세요", nil); status != http.StatusConflict {
		t.Fatalf("a request on a cancelled task = %d, want 409", status)
	}
}

// A completed result offers no correction: no turn write may put a question or
// choices beside it, no request is stored on it, and review is not reopened.
func TestTerminalCompletedResultIsNotReopened(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "correct-result"
	newWorkTask(t, s, id, "create", nil)
	answer := claimAndDispatch(t, s, id)
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	record := mustWork(t, s, "task_get", map[string]any{"id": id})
	result := int64(record["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, result, answer)
	mustWork(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, result, "verify-report"))
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted))
	wantWorkCode(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": result, "request_id": "offer-correction", "turn": map[string]any{
		"question": "Does this report need correction?", "choices": []any{map[string]any{"label": "Correct report", "request_text": "Correct the report"}}}}, "invalid_argument")
	if status := submitReviewAnswer(t, workViewHandler(t, s), "correct-receipt", id, "Correct the report", &result); status != http.StatusConflict {
		t.Fatal(status)
	}
	turnGuard, bookGuard := taskGuardsOf(t, s, id)
	review := repoApproval()
	review["target"] = workResultTarget(id, result)
	wantWorkCode(t, s, taskReviewOpenTool, map[string]any{"task_id": id, "turn_id": result, "expected_version": taskVersionOf(t, s, id),
		"expected_book_version": bookGuard, "expected_turn_version": turnGuard, "request_id": "reopen", "review": review}, "conflict")
	if taskStatusOf(t, s, id) != workStatusCompleted {
		t.Fatal("a completed task was reopened")
	}
}

func TestAmbiguousTerminalChoiceRollsBackSubmission(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "ambiguous"
	newWorkTask(t, s, id, "seed", nil)
	// No writer here can put a question on a planned task any more; an older
	// image could, and its two choices could share one sentence. The row is
	// written the way that image left it, and a pick from it is still refused.
	workExec(t, s, `INSERT INTO sp_work_turns (task_id,question,choices,artifacts,requested_at) VALUES (?,?,?,'[]','2026-11-01T00:00:00Z')`,
		id, "Proceed?", `[{"label":"Accept","request_text":"Proceed","action":"accept"},{"label":"Reject","request_text":"Proceed","action":"reject"}]`)
	get := func() map[string]any { return mustWork(t, s, "task_get", map[string]any{"id": id}) }
	before := get()
	turn := int64(before["latest_turn"].(map[string]any)["id"].(float64))
	h := workViewHandler(t, s)
	if got := submitReviewAnswer(t, h, "pick", id, "Proceed", &turn); got != http.StatusConflict {
		t.Fatalf("ambiguous pick returned %d", got)
	}
	if !reflect.DeepEqual(before, get()) {
		t.Fatal("ambiguous submission changed the task or turns")
	}
	// Free text under the same id is not a replay of the refused pick — nothing
	// of it was kept — and is refused on its own terms: the task is planned and
	// waits on nobody's answer.
	res := postReviewAnswer(t, h, "pick", id, "Proceed", nil)
	if res.Code != http.StatusConflict || !strings.Contains(res.Body.String(), "not_in_review") {
		t.Fatalf("free text with rolled-back request ID returned %d %s", res.Code, res.Body.String())
	}
	if !reflect.DeepEqual(before, get()) {
		t.Fatal("the refused free text changed the task or turns")
	}
}
