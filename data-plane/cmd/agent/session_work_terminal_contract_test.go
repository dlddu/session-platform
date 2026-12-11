package main

import (
	"net/http"
	"reflect"
	"testing"
)

func terminalTaskPut(t *testing.T, s *managerWorkDB, id, key, status string) map[string]any {
	t.Helper()
	return map[string]any{"id": id, "request_id": key, "expected_version": taskVersionOf(t, s, id), "task": map[string]any{
		"session_id": "worker-1", "title": "result", "description": "report", "completion_criteria": "PR 이 머지되면 끝", "status": status}}
}

func TestTerminalCancelAndMetadataAmend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "cancel-result"
	question := terminalFixture(t, s, workViewHandler(t, s), id)
	if status := submitRequest(t, workViewHandler(t, s), "cancel-receipt", id, "이 결과의 작업을 취소합니다", &question); status != http.StatusCreated {
		t.Fatal(status)
	}
	receipt := latestRequestTurn(t, s, id)
	result := collectAssignedTurn(t, s, id, receipt)
	_, book := taskGuardsOf(t, s, id)
	mustWork(t, s, taskReviewResumeTool, map[string]any{"task_id": id, "expected_version": taskVersionOf(t, s, id), "expected_book_version": book, "request_id": "cancel-taken", "outcome": map[string]any{"evidence": "cancel choice received", "remaining": "stop the work"}})
	closeCollected(t, s, id, receipt, result)
	wantWorkCode(t, s, taskReviewCompleteTool, completeArgs(t, s, id, receipt, "이 결과의 작업을 취소합니다"), "conflict")
	bookWithDetails(t, s, id, "stop", map[string]any{"cancelled": true})
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "cancel", workStatusCancelled))
	update := terminalTaskPut(t, s, id, "retitle", workStatusCancelled)
	update["task"].(map[string]any)["title"] = "stopped report"
	task := mustWork(t, s, "task_put", update)["task"].(map[string]any)
	if task["status"] != workStatusCancelled || task["title"] != "stopped report" {
		t.Fatal(task)
	}
	// Cancelled is as final as completed: the person's request is refused.
	if status := submitRequest(t, workViewHandler(t, s), "after-cancel", id, "다시 해 주세요", nil); status != http.StatusConflict {
		t.Fatalf("a request on a cancelled task = %d, want 409", status)
	}
}

// A completed result offers no correction: no turn write may put a question or
// choices beside it, no request is stored on it, and review is not reopened.
func TestTerminalCompletedResultIsNotReopened(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "correct-result"
	newWorkTask(t, s, id, "create", nil)
	answer := claimAndDispatch(t, s, id)
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	record := mustWork(t, s, "task_get", map[string]any{"id": id})
	result := int64(record["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, result, answer)
	mustWork(t, s, taskBookPutTool, resultCheckArgs(t, s, id, result, "verify-report"))
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted))
	wantWorkCode(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": result, "request_id": "offer-correction", "turn": map[string]any{
		"question": "Does this report need correction?", "choices": []any{map[string]any{"label": "Correct report", "request_text": "Correct the report"}}}}, "invalid_argument")
	if status := submitRequest(t, workViewHandler(t, s), "correct-receipt", id, "Correct the report", &result); status != http.StatusConflict {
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
	if got := submitRequest(t, h, "pick", id, "Proceed", &turn); got != http.StatusConflict {
		t.Fatalf("ambiguous pick returned %d", got)
	}
	if !reflect.DeepEqual(before, get()) {
		t.Fatal("ambiguous submission changed the task or turns")
	}
	if got := submitRequest(t, h, "pick", id, "Proceed", nil); got != http.StatusCreated {
		t.Fatalf("free text with rolled-back request ID returned %d", got)
	}
}

func TestUnappliedReviewReopensOnlyItsSubmittedSubject(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "pending-access"
	newWorkTask(t, s, id, "seed", nil)
	claimAndDispatch(t, s, id)
	turn := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"]
	open := func(key string, offered any, review map[string]any) map[string]any {
		tv, bv := taskGuardsOf(t, s, id)
		return map[string]any{"task_id": id, "turn_id": offered, "request_id": key, "expected_version": taskVersionOf(t, s, id), "expected_turn_version": tv, "expected_book_version": bv, "review": review}
	}
	review := repoApproval()
	wantWorkCode(t, s, taskReviewOpenTool, open("fresh", turn, review), "conflict")
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	mustWork(t, s, taskReviewOpenTool, open("ask", turn, review))
	if got := submitRequest(t, workViewHandler(t, s), "access-request", id, "I requested access", nil); got != http.StatusCreated {
		t.Fatal(got)
	}
	receipt := latestRequestTurn(t, s, id)
	different := repoApproval()
	different["target"] = "another repository"
	wantWorkCode(t, s, taskReviewOpenTool, open("different", receipt, different), "conflict")
	if taskStatusOf(t, s, id) != workStatusPlanned {
		t.Fatal("refusal changed receipt status")
	}
	mustWork(t, s, taskReviewOpenTool, open("reopen", receipt, review))
	if taskStatusOf(t, s, id) != workStatusReview {
		t.Fatal("submitted pending permission did not reopen")
	}
}

func TestSubmittedAcceptanceCannotCloseALaterResult(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "later-result"
	const words = "이대로 마무리해 주세요"
	h := workViewHandler(t, s)
	offered := terminalFixture(t, s, h, id)
	if got := submitRequest(t, h, "accept-first", id, words, &offered); got != http.StatusCreated {
		t.Fatal(got)
	}
	receipt := latestRequestTurn(t, s, id)
	answer := collectAssignedTurn(t, s, id, receipt)
	_, book := taskGuardsOf(t, s, id)
	mustWork(t, s, taskReviewResumeTool, map[string]any{"task_id": id, "expected_version": taskVersionOf(t, s, id), "expected_book_version": book, "request_id": "resume", "outcome": map[string]any{"evidence": "worker took acceptance", "remaining": "compare the reports"}})
	closeCollected(t, s, id, receipt, answer)
	next := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "new-assignment", "turn": map[string]any{"instruction": "compare the updated report"}})["turn"].(map[string]any)
	newer := int64(next["id"].(float64))
	closeCollected(t, s, id, newer, collectAssignedTurn(t, s, id, newer))
	get := func() map[string]any { return mustWork(t, s, "task_get", map[string]any{"id": id}) }
	before := get()
	wantWorkCode(t, s, taskReviewCompleteTool, completeArgs(t, s, id, receipt, words), "conflict")
	if !reflect.DeepEqual(before, get()) {
		t.Fatal("completion aimed at a different result changed the task")
	}
}

func TestAnotherTurnsExplanationCannotFinishCollectedWork(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "separate-explanation"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	worker := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "start", workStatusRunning))
	mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "note", "turn": map[string]any{"explanation": "The parent explained progress.", "ended_at": "2026-11-30T00:01:00Z"}})
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "uncollected", workStatusCompleted), "conflict")
	if taskStatusOf(t, s, id) != workStatusRunning {
		t.Fatal("unrelated note finished the assignment")
	}
	closeCollected(t, s, id, int64(worker["id"].(float64)), answer)
	mustWork(t, s, taskBookPutTool, resultCheckArgs(t, s, id, int64(worker["id"].(float64)), "verify-result"))
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "collected", workStatusCompleted))
}
