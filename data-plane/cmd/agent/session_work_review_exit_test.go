package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// `review` is a status only the person it waits on leaves, and the thing that
// leaves it is their request. These drive the ordinary writer the session
// actually calls (`task_put` over the work tool surface) and the request route
// the control plane actually posts to, because the rule is about what those two
// entry points may do — not about an internal helper.
//
// The submission side of the same rule is already fixed by the receipt's own
// tests in session_work_request_receipt_test.go (one turn, `planned`, one
// version, replay, stale pick, rollback, the race). These add the half that was
// missing: nothing else may write that exit, and nothing else may write over
// the question either.

// reviewTask makes a task that is waiting on a person, and answers the version
// a writer has to hold.
func reviewTask(t *testing.T, s *sessionDB, id string) int64 {
	t.Helper()
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workRequestReviewStatus})
	_, version := taskStatusAndVersion(t, s, id)
	return version
}

// putTaskStatus calls the ordinary writer the way the session does, with the
// task's other fields left as they were.
func putTaskStatus(t *testing.T, s *sessionDB, id, requestID, status string, version int64) (map[string]any, string) {
	t.Helper()
	return workCall(t, s, "task_put", map[string]any{
		"id": id, "request_id": requestID, "expected_version": version, "task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": status,
		},
	})
}

// Every status this writer could put over an open question is refused, and the
// row is left exactly as it was.
func TestAReviewTaskIsNotWrittenOutOfReviewByTheOrdinaryWriter(t *testing.T) {
	s, _ := newTestSessionDB(t)
	for i, status := range []string{"running", "completed", "planned", "unknown", "blocked"} {
		id := "task-to-" + status
		version := reviewTask(t, s, id)
		turns := taskTurnCount(t, s, id)

		answer, code := putTaskStatus(t, s, id, "w"+status, status, version)
		if code != "conflict" {
			t.Fatalf("[%d] task_put %s over review = %q %v, want conflict", i, status, code, answer["error"])
		}
		// The refusal says what the one way out is, so a writer that meant to
		// record a person's answer learns where that answer has to come from.
		if message, _ := answer["error"].(string); !strings.Contains(message, "sending a request") ||
			!strings.Contains(message, workRequestReceiptStatus) {
			t.Fatalf("[%s] the refusal does not name the one exit: %v", status, answer["error"])
		}
		if got, nowVersion := taskStatusAndVersion(t, s, id); got != workRequestReviewStatus || nowVersion != version {
			t.Fatalf("[%s] the refused write moved the task: %q/%d", status, got, nowVersion)
		}
		if taskTurnCount(t, s, id) != turns {
			t.Fatalf("[%s] the refused write touched the turns", status)
		}
	}
}

// Correcting a task while its question stays open is bookkeeping about the
// question, not an answer to it — so it is allowed, and it is the thing the
// refusal above points a writer at.
func TestAReviewTaskIsCorrectedWhileTheQuestionStaysOpen(t *testing.T) {
	s, _ := newTestSessionDB(t)
	version := reviewTask(t, s, "task-a")

	answer := mustWork(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "fix-1", "expected_version": version, "task": map[string]any{
			"session_id": "worker-2", "title": "제목을 고친다", "description": "왜 멈춰 있는지 더 적는다",
			"completion_criteria": "승인 뒤 머지되면 끝", "status": workRequestReviewStatus,
		},
	})
	task := answer["task"].(map[string]any)
	if task["status"] != workRequestReviewStatus || task["title"] != "제목을 고친다" {
		t.Fatalf("the correction did not land: %v", task)
	}
	status, moved := taskStatusAndVersion(t, s, "task-a")
	if status != workRequestReviewStatus || moved != version+1 {
		t.Fatalf("status/version = %q/%d, want %s/%d", status, moved, workRequestReviewStatus, version+1)
	}
	// A second correction still works: the fence is about the status, not about
	// how many times the task has been written.
	if _, code := putTaskStatus(t, s, "task-a", "fix-2", workRequestReviewStatus, moved); code != "" {
		t.Fatalf("a second correction = %q", code)
	}
}

// Nothing about the other starting statuses changes — including putting a
// `completed` task back to review because somebody established the decision was
// never made.
func TestTheStatusMovesThatDoNotLeaveReviewAreUntouched(t *testing.T) {
	s, _ := newTestSessionDB(t)
	for i, move := range []struct{ from, to string }{
		{"planned", "running"},
		{"running", "completed"},
		{"completed", "planned"},
		{"unknown", "running"},
		{"blocked", "running"},
		// The correction the contract keeps: a result nobody decided on goes
		// back to the person.
		{"completed", workRequestReviewStatus},
		{"running", workRequestReviewStatus},
	} {
		id := "task-" + move.from + "-" + move.to
		newWorkTask(t, s, id, "seed"+id, map[string]any{"status": move.from})
		_, version := taskStatusAndVersion(t, s, id)
		if _, code := putTaskStatus(t, s, id, "move"+id, move.to, version); code != "" {
			t.Fatalf("[%d] %s -> %s was refused: %q", i, move.from, move.to, code)
		}
		if got, moved := taskStatusAndVersion(t, s, id); got != move.to || moved != version+1 {
			t.Fatalf("[%s -> %s] landed on %q/%d", move.from, move.to, got, moved)
		}
	}
}

// A task does not exist yet, so there is no question open on it: creating one
// at any status, review included, is not this rule's business.
func TestCreatingATaskIsNotFencedAtAnyStatus(t *testing.T) {
	s, _ := newTestSessionDB(t)
	for _, status := range []string{workRequestReviewStatus, "planned", "running", "completed", "unknown"} {
		created := newWorkTask(t, s, "new-"+status, "c-"+status, map[string]any{"status": status})
		if created["status"] != status || created["version"].(float64) != 1 {
			t.Fatalf("creating at %s = %v", status, created)
		}
	}
}

// What the session records *beside* an open question does not move the status,
// and none of it becomes grounds for the ordinary writer to leave review: a
// turn of its own, an explanation of a result, an approval scope recorded in
// the parent's own bookkeeping. These are the facts the contract names as not
// being the person's request.
func TestWhatIsRecordedBesideTheQuestionIsNotAnAnswerToIt(t *testing.T) {
	s, _ := newTestSessionDB(t)
	version := reviewTask(t, s, "task-a")
	_, turnVersion := turnCursor(t, s, "task-a")

	// The session writes the result and the question it is asking back.
	appended := mustWork(t, s, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "t1", "expected_version": version,
		"expected_turn_version": turnVersion,
		"turn": map[string]any{
			"question":    "승인할까요?",
			"explanation": "권한이 없어 더 나아가지 못했습니다",
			"choices": []map[string]any{
				{"label": "승인", "request_text": "승인했어요"},
			},
		},
	})
	turnID := int64(appended["turn"].(map[string]any)["id"].(float64))
	// An approval granted somewhere else, recorded as the parent's own note.
	book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": "task-a"})
	mustWork(t, s, taskBookPutTool, map[string]any{
		"task_id": "task-a", "request_id": "b1",
		"expected_book_version": book["book_version"],
		"record": map[string]any{
			"details": map[string]any{"approval": "사람이 다른 곳에서 승인했다고 적어 둔 것"},
		},
	})
	// And the session's own account of the outcome on that turn.
	version, turnVersion = turnCursor(t, s, "task-a")
	mustWork(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "request_id": "p1", "expected_version": version,
		"expected_turn_version": turnVersion, "turn_id": turnID,
		"turn": map[string]any{"explanation": "결과를 사람이 받아들였다고 적어 둔 것"},
	})

	// None of that moved the status.
	status, nowVersion := taskStatusAndVersion(t, s, "task-a")
	if status != workRequestReviewStatus {
		t.Fatalf("recording beside the question moved the status to %q", status)
	}
	// And none of it lets the ordinary writer leave review.
	for _, status := range []string{"running", "completed"} {
		if _, code := putTaskStatus(t, s, "task-a", "after-"+status, status, nowVersion); code != "conflict" {
			t.Fatalf("an approval recorded elsewhere opened the exit to %s: %q", status, code)
		}
	}
	if got, _ := taskStatusAndVersion(t, s, "task-a"); got != workRequestReviewStatus {
		t.Fatalf("status = %q after the refusals", got)
	}
}

// The one exit, over the route the control plane posts to, and the ordinary
// flow that follows it. A pick and free text take the same path.
func TestTheRequestIsTheOneExitAndTheFlowAfterItIsOrdinary(t *testing.T) {
	for _, shape := range []string{"pick", "free text"} {
		s, _ := newTestSessionDB(t)
		h := workViewHandler(t, s)
		version := reviewTask(t, s, "task-a")
		_, turnVersion := turnCursor(t, s, "task-a")
		offered := mustWork(t, s, "turn_append", map[string]any{
			"task_id": "task-a", "request_id": "t1", "expected_version": version,
			"expected_turn_version": turnVersion,
			"turn": map[string]any{"question": "승인할까요?", "choices": []map[string]any{
				{"label": "승인", "request_text": "승인했어요"},
			}},
		})
		offeredTurn := int64(offered["turn"].(map[string]any)["id"].(float64))
		_, version = taskStatusAndVersion(t, s, "task-a")

		body := `{"id":"app-1","task_id":"task-a","text":"승인했어요","author":"user-7"`
		if shape == "pick" {
			body += `,"choice_turn_id":` + itoa(offeredTurn)
		} else {
			body = `{"id":"app-1","task_id":"task-a","text":"제 말로 쓸게요","author":"user-7"`
		}
		body += "}"

		req := httptest.NewRequest(http.MethodPost, sessionDBWorkRequestsPath, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:54321"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("[%s] the submission answered %d: %s", shape, rec.Code, rec.Body.String())
		}

		status, received := taskStatusAndVersion(t, s, "task-a")
		if status != workRequestReceiptStatus || received != version+1 {
			t.Fatalf("[%s] status/version = %q/%d, want %s/%d",
				shape, status, received, workRequestReceiptStatus, version+1)
		}
		if got := taskTurnCount(t, s, "task-a"); got != 2 {
			t.Fatalf("[%s] turns = %d, want the question and the one request", shape, got)
		}

		// After the receipt the writer is ordinary again: the monitor reads what
		// came back and moves the task on the evidence it finds.
		if _, code := putTaskStatus(t, s, "task-a", "take", "running", received); code != "" {
			t.Fatalf("[%s] planned -> running after the receipt = %q", shape, code)
		}
		_, running := taskStatusAndVersion(t, s, "task-a")
		if _, code := putTaskStatus(t, s, "task-a", "done", "completed", running); code != "" {
			t.Fatalf("[%s] running -> completed after the receipt = %q", shape, code)
		}
	}
}

// A stale version and a fenced exit arrive together: the version is what the
// caller is told, because it has not read the task this answer is about.
func TestAStaleWriterIsToldAboutTheVersionRatherThanTheFence(t *testing.T) {
	s, _ := newTestSessionDB(t)
	version := reviewTask(t, s, "task-a")

	answer, code := putTaskStatus(t, s, "task-a", "stale", "running", version-1)
	if code != "conflict" {
		t.Fatalf("a stale version = %q", code)
	}
	if message, _ := answer["error"].(string); !strings.Contains(message, "expected_version") {
		t.Fatalf("the refusal is not about the version: %v", answer["error"])
	}
	if got, nowVersion := taskStatusAndVersion(t, s, "task-a"); got != workRequestReviewStatus || nowVersion != version {
		t.Fatalf("the stale write moved the task: %q/%d", got, nowVersion)
	}
}

// Two writers racing to leave review: the fence is on the row, so neither wins,
// and the second is not admitted by the first having been refused.
func TestTwoWritersRacingOutOfReviewBothLose(t *testing.T) {
	s, _ := newTestSessionDB(t)
	version := reviewTask(t, s, "task-a")

	for _, attempt := range []struct{ id, status string }{{"a", "running"}, {"b", "completed"}} {
		if _, code := putTaskStatus(t, s, "task-a", attempt.id, attempt.status, version); code != "conflict" {
			t.Fatalf("writer %s = %q, want conflict", attempt.id, code)
		}
	}
	if got, nowVersion := taskStatusAndVersion(t, s, "task-a"); got != workRequestReviewStatus || nowVersion != version {
		t.Fatalf("status/version = %q/%d after both refusals", got, nowVersion)
	}
	// The request still gets through afterwards — a refused write reserves
	// nothing.
	if _, _, err := storeWorkRequest(t, s, "app-1", "task-a", "승인했어요", nil); err != nil {
		t.Fatalf("the request after two refusals: %v", err)
	}
	if got, moved := taskStatusAndVersion(t, s, "task-a"); got != workRequestReceiptStatus || moved != version+1 {
		t.Fatalf("the receipt after two refusals = %q/%d", got, moved)
	}
}

// itoa keeps the request body readable without pulling strconv into a test that
// needs one number.
func itoa(value int64) string {
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	if digits == "" {
		return "0"
	}
	return digits
}
