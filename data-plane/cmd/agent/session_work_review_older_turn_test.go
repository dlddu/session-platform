package main

import (
	"net/http"
	"testing"
)

// reviewOnOlderTurn builds the slot an image without the latest-turn check left
// behind: the open review's question is on an earlier turn, and the answers to
// the reviews before it and an ended result turn come after that turn.
func reviewOnOlderTurn(t *testing.T, s *managerWorkDB, id string) (asked, latest int64) {
	t.Helper()
	newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
	opened := openOneReview(t, s, id, "ask", repoApproval())
	asked = int64(opened["review"].(map[string]any)["turn_id"].(float64))
	workExec(t, s, "UPDATE sp_work_tasks SET status=? WHERE id=?", workStatusRunning, id)
	workExec(t, s, "INSERT INTO sp_work_turns(task_id,request,requested_at) VALUES(?,?,?)",
		id, "앞선 검토에 보낸 답", "2026-01-01T00:00:00Z")
	workExec(t, s, "INSERT INTO sp_work_turn_origin(turn_id,origin,source_id,author) SELECT max(id),?,?,? FROM sp_work_turns WHERE task_id=?",
		workTurnOriginReviewAnswer, "earlier-answer", "user", id)
	workExec(t, s, "INSERT INTO sp_work_turns(task_id,instruction,response,requested_at,started_at,ended_at) VALUES(?,?,?,?,?,?)",
		id, "실패한 잡 재시도", "다시 실패했습니다", "2026-01-01T00:01:00Z", "2026-01-01T00:01:00Z", "2026-01-01T00:02:00Z")
	workExec(t, s, "UPDATE sp_work_tasks SET status=? WHERE id=?", workStatusReview, id)
	latest = workRow(t, s, "SELECT max(id) AS n FROM sp_work_turns WHERE task_id=?", id)["n"].(int64)
	return asked, latest
}

func TestReviewQuestionOnAnOlderTurnIsShownAndAnswerable(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	h := workViewHandler(t, s)
	const id = "older-turn"
	asked, latest := reviewOnOlderTurn(t, s, id)

	shown := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	if int64(shown["id"].(float64)) != asked || shown["question"] != repoApproval()["question"] || len(shown["choices"].([]any)) != 2 {
		t.Fatalf("the open review is on turn %d (latest %d), the task shows %v", asked, latest, shown)
	}
	text := repoApproval()["choices"].([]any)[1].(map[string]any)["request_text"].(string)
	if got := submitReviewAnswer(t, h, "stale", id, text, &latest); got != http.StatusConflict {
		t.Fatalf("a pick naming the turn that asked nothing = %d, want 409", got)
	}
	if got := submitReviewAnswer(t, h, "pick", id, text, &asked); got != http.StatusCreated {
		t.Fatalf("a pick from the shown choices = %d, want 201", got)
	}
	if got := taskStatusOf(t, s, id); got != workStatusPlanned {
		t.Fatalf("an answered review leaves the task %q", got)
	}
}

// A task put back to review without a question still carries its answered review
// as the open subject. Offering that question again would ask for a decision
// the person already made.
func TestAnAnsweredReviewIsNotOfferedAgain(t *testing.T) {
	for _, pick := range []bool{true, false} {
		s, _ := newTestManagerWorkDB(t)
		h := workViewHandler(t, s)
		const id = "bare-review"
		newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
		asked := int64(openOneReview(t, s, id, "ask", repoApproval())["review"].(map[string]any)["turn_id"].(float64))
		text, chosen := "근거를 더 보여 주세요", (*int64)(nil)
		if pick {
			text, chosen = repoApproval()["choices"].([]any)[0].(map[string]any)["request_text"].(string), &asked
		}
		if got := submitReviewAnswer(t, h, "answer", id, text, chosen); got != http.StatusCreated {
			t.Fatalf("pick=%v answer = %d", pick, got)
		}
		workExec(t, s, "UPDATE sp_work_tasks SET status=? WHERE id=?", workStatusReview, id)
		shown := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
		if shown["question"] != nil || len(shown["choices"].([]any)) != 0 {
			t.Fatalf("pick=%v an answered question is offered again: %v", pick, shown)
		}
	}
}

func TestReviewOpensOnlyOnTheLatestTurn(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "latest-only"
	newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
	add := func(tag string) float64 {
		return mustWork(t, s, "turn_append", map[string]any{
			"task_id": id, "request_id": tag, "turn": map[string]any{"instruction": tag},
		})["turn"].(map[string]any)["id"].(float64)
	}
	older, newer := add("first"), add("second")
	open := func(tag string, turn float64) string {
		turnVersion, bookVersion := taskGuardsOf(t, s, id)
		_, code := workCall(t, s, taskReviewOpenTool, map[string]any{
			"task_id": id, "request_id": tag, "turn_id": turn,
			"expected_version": taskVersionOf(t, s, id), "expected_turn_version": turnVersion,
			"expected_book_version": bookVersion, "review": repoApproval(),
		})
		return code
	}
	if code := open("on-older", older); code != "conflict" || taskStatusOf(t, s, id) != workStatusRunning {
		t.Fatalf("a review on an older turn = %q, task %q", code, taskStatusOf(t, s, id))
	}
	if code := open("on-latest", newer); code != "" || taskStatusOf(t, s, id) != workStatusReview {
		t.Fatalf("a review on the latest turn = %q, task %q", code, taskStatusOf(t, s, id))
	}
}
