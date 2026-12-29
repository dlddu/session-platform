package main

import (
	"strings"
	"testing"
)

// collectedWork is a task with one collected, closed result, and the turn it is
// on. startAndCollectFixtureWork builds the same slot but answers nothing, so
// this one returns the turn the verdict is recorded against.
func collectedWork(t *testing.T, s *managerWorkDB, id, key string) int64 {
	t.Helper()
	newWorkTask(t, s, id, key, nil)
	turn, result := takeWorkTurn(t, s, id, key+"-initial")
	putWorkTaskStatus(t, s, id, key+"-start", workStatusRunning)
	answerWorkTurn(t, s, id, key+"-initial", turn, result)
	return turn
}

// workTaskCriteriaOf is the task's own completion criteria, which a verdict has
// to quote verbatim.
func workTaskCriteriaOf(t *testing.T, s *managerWorkDB, id string) string {
	t.Helper()
	task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	criteria, _ := task["completion_criteria"].(string)
	if criteria == "" {
		t.Fatalf("the fixture task records no completion criteria: %v", task)
	}
	return criteria
}

// workTaskFieldsOf is the task as task_put wants it, at one status.
func workTaskFieldsOf(t *testing.T, s *managerWorkDB, id, status string) map[string]any {
	t.Helper()
	task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	return map[string]any{
		"session_id": task["session_id"], "title": task["title"],
		"description": task["description"], "completion_criteria": task["completion_criteria"],
		"status": status,
	}
}

// reviewOpenOf is the decision this task is waiting on, read from the relation
// the decisions live in.
func reviewOpenOf(t *testing.T, s *managerWorkDB, id string) (map[string]any, bool, error) {
	t.Helper()
	open, waiting := reviewDetailsOf(t, s, id)[workReviewKey].(map[string]any)
	return open, waiting, nil
}

// turnVersionOfTask is the turn lane's counter, which turn_append must hold.
func turnVersionOfTask(t *testing.T, s *managerWorkDB, id string) int64 {
	t.Helper()
	turnVersion, _ := taskGuardsOf(t, s, id)
	return int64(turnVersion)
}

// verdictArgs is one call to the dedicated verdict tool, with the CAS value read
// the way a caller without the retired tool reads it.
func verdictArgs(t *testing.T, s *managerWorkDB, id, requestID string, turnID int64, criteria, evidence string) map[string]any {
	t.Helper()
	return map[string]any{
		"task_id": id, "request_id": requestID,
		"expected_book_version": bookVersionFromTaskGet(t, s, id),
		"task_version":          taskVersionOf(t, s, id), "turn_version": turnVersionOfTask(t, s, id), "checks": fixtureChecks(turnID), "result_turn_id": turnID,
		"completion_criteria": criteria, "evidence": evidence,
	}
}

// bookVersionFromTaskGet is the whole of requirement "the newest CAS value must
// be knowable without the retired tool": task_get answers it beside the task.
func bookVersionFromTaskGet(t *testing.T, s *managerWorkDB, id string) int64 {
	t.Helper()
	answer := mustWork(t, s, "task_get", map[string]any{"id": id})
	version, ok := answer["book_version"].(float64)
	if !ok {
		t.Fatalf("task_get did not answer book_version: %v", answer)
	}
	return int64(version)
}

// The verdict is its own call: it records against a collected, closed result,
// under the task's own counter, and it is what lets the task complete.
func TestTheVerdictToolRecordsAndCompletesWithoutTheGenericWriter(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "task-v"
	turn := collectedWork(t, s, id, "c1")
	criteria := workTaskCriteriaOf(t, s, id)

	before := bookVersionFromTaskGet(t, s, id)
	recorded := mustWork(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "verdict-1", turn, criteria, "수거된 결과가 완료 기준을 만족한다"))
	if recorded["task_id"] != id {
		t.Fatalf("verdict answer = %v", recorded)
	}
	// The counter moved, and it is the one the next writer must hold.
	after := bookVersionFromTaskGet(t, s, id)
	if after != before+1 {
		t.Fatalf("book_version %d → %d, want one step", before, after)
	}
	if got := recorded["book_version"].(float64); int64(got) != after {
		t.Fatalf("the answer's book_version %v is not the one task_get now reports (%d)", got, after)
	}
	if row := workRow(t, s,
		"SELECT count(*) AS n FROM sp_work_completion_verdict WHERE task_id=? AND result_turn_id=?",
		id, turn); row["n"].(int64) != 1 {
		t.Fatalf("the verdict was not recorded: %v", row)
	}
	// And the task completes on it, with no bookkeeping write anywhere.
	done := mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": "done-1", "expected_version": taskVersionOf(t, s, id),
		"task": workTaskFieldsOf(t, s, id, workStatusCompleted),
	})
	if done["task"].(map[string]any)["status"] != workStatusCompleted {
		t.Fatalf("completion = %v", done["task"])
	}
}

// Completing without a verdict is still refused, and the refusal names the call
// that records one rather than the retired record.
func TestCompletingWithoutAVerdictNamesTheVerdictTool(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "task-bare"
	collectedWork(t, s, id, "c1")
	decoded, code := workCall(t, s, "task_put", map[string]any{
		"id": id, "request_id": "done-1", "expected_version": taskVersionOf(t, s, id),
		"task": workTaskFieldsOf(t, s, id, workStatusCompleted),
	})
	if code == "" {
		t.Fatalf("a task completed with no verdict on record: %v", decoded)
	}
	message := decoded["error"].(string)
	if !strings.Contains(message, taskCompletionVerdictTool) {
		t.Fatalf("the refusal does not name the verdict call: %s", message)
	}
	if strings.Contains(message, "record.completion_verdict") {
		t.Fatalf("the refusal still sends writers to the retired record: %s", message)
	}
}

// What the verdict has to be sure of, each refused on its own: a result that was
// never collected, criteria that are not the task's, and a person's request
// still waiting for an answer.
func TestTheVerdictRefusesWhatItCannotJudge(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "task-checks"
	turn := collectedWork(t, s, id, "c1")
	criteria := workTaskCriteriaOf(t, s, id)

	// A turn whose result nobody collected.
	if _, code := workCall(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "uncollected-1", turn+50, criteria, "근거")); code == "" {
		t.Fatal("a verdict landed on a result nobody collected")
	}
	// Criteria that are not the task's, verbatim.
	if _, code := workCall(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "wrong-criteria-1", turn, criteria+" (고쳐 씀)", "근거")); code != "conflict" {
		t.Fatalf("a verdict quoting different criteria = %q, want conflict", code)
	}
	// Empty evidence is not a judgement.
	args := verdictArgs(t, s, id, "no-evidence-1", turn, criteria, "")
	if _, code := workCall(t, s, taskCompletionVerdictTool, args); code != "invalid_argument" {
		t.Fatalf("a verdict with no evidence = %q, want invalid_argument", code)
	}
	// A person's request stored after the result is still unanswered: what
	// makes it theirs is the origin, and what makes it unanswered is that it
	// came after the result being judged.
	later := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "later-1",
		"expected_version": taskVersionOf(t, s, id), "expected_turn_version": turnVersionOfTask(t, s, id),
		"turn": map[string]any{"request": "하나만 더 봐 주세요"}})["turn"].(map[string]any)
	workExec(t, s, "INSERT OR REPLACE INTO sp_work_turn_origin(turn_id,origin,source_id,author) VALUES (?,?,?,?)",
		int64(later["id"].(float64)), workTurnOriginUserRequest, "later-1", "silas")
	if _, code := workCall(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "unanswered-1", turn, criteria, "근거")); code != "conflict" {
		t.Fatalf("a verdict over an unanswered request = %q, want conflict", code)
	}
	// None of those left a verdict behind: a refused call is atomic.
	if row := workRow(t, s, "SELECT count(*) AS n FROM sp_work_completion_verdict WHERE task_id=?", id); row["n"].(int64) != 0 {
		t.Fatalf("a refused verdict was recorded anyway: %v", row)
	}
}

// The CAS and the request key, which are what keep two monitors from recording
// two different verdicts and a retry from recording a second one.
func TestTheVerdictHoldsItsCounterAndReplaysItsKey(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "task-cas"
	turn := collectedWork(t, s, id, "c1")
	criteria := workTaskCriteriaOf(t, s, id)
	stale := bookVersionFromTaskGet(t, s, id)

	first := verdictArgs(t, s, id, "verdict-1", turn, criteria, "첫 판정")
	committed := mustWork(t, s, taskCompletionVerdictTool, first)

	// The same request, argument for argument, replays the stored answer and
	// changes nothing.
	replayed := mustWork(t, s, taskCompletionVerdictTool, first)
	if replayed["book_version"] != committed["book_version"] {
		t.Fatalf("the replay answered differently: %v vs %v", replayed, committed)
	}
	if now := bookVersionFromTaskGet(t, s, id); now != int64(committed["book_version"].(float64)) {
		t.Fatalf("the replay moved the counter to %d", now)
	}

	// The same key with different arguments is not that request.
	altered := verdictArgs(t, s, id, "verdict-1", turn, criteria, "다른 근거")
	altered["expected_book_version"] = first["expected_book_version"]
	if _, code := workCall(t, s, taskCompletionVerdictTool, altered); code == "" {
		t.Fatal("the same request_id with different arguments succeeded as a new write")
	}

	// A second monitor holding the counter from before the first write is told
	// to read again rather than overwriting the verdict.
	second := verdictArgs(t, s, id, "verdict-2", turn, criteria, "두 번째 판정")
	second["expected_book_version"] = stale
	if _, code := workCall(t, s, taskCompletionVerdictTool, second); code != "conflict" {
		t.Fatalf("a stale expected_book_version = %q, want conflict", code)
	}
	if row := workRow(t, s, "SELECT evidence AS e FROM sp_work_completion_verdict WHERE task_id=?", id); row["e"] != "첫 판정" {
		t.Fatalf("a refused verdict overwrote the recorded one: %v", row)
	}
}

// The verdict call never answers a person's open question for them, and never
// touches the question or the choices they were shown.
func TestTheVerdictLeavesAnOpenReviewExactlyAsItIs(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "task-open"
	turn := collectedWork(t, s, id, "c1")
	criteria := workTaskCriteriaOf(t, s, id)
	openOneReview(t, s, id, "ask", repoApproval())

	open, waiting, _ := reviewOpenOf(t, s, id)
	if !waiting {
		t.Fatal("the fixture did not leave a decision open")
	}
	// Recording a verdict while they are waiting is allowed — it is a judgement
	// about the result, not an answer to them — but it must change nothing
	// about the question.
	workCall(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "verdict-1", turn, criteria, "결과는 기준을 만족한다"))
	still, stillWaiting, _ := reviewOpenOf(t, s, id)
	if !stillWaiting {
		t.Fatal("the verdict closed the person's open decision")
	}
	if still["question"] != open["question"] || still["target"] != open["target"] {
		t.Fatalf("the verdict rewrote the open decision: %v → %v", open, still)
	}
	if got := taskStatusOf(t, s, id); got != workStatusReview {
		t.Fatalf("the verdict moved the task to %q", got)
	}
}
