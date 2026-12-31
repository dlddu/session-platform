package main

import (
	"fmt"
	"net/http"
	"testing"
)

// What a terminal status has to stand on, and what it may not.
//
// This file exists because two things that looked like evidence were not.
//
// **Echoing the request was not reading the decision.** A completion had to
// name the person's latest request turn and quote its text verbatim. Both
// checks pass when the person *rejected* the result: the rejection is the
// latest turn, and its text is what the writer copies. So a writer that set
// `accepted: true` and pasted "이대로는 안 됩니다" completed the task — the
// server had read the bytes and learned nothing about the decision.
//
// **A dispatch row was not a dispatch.** A claim had to find a row in
// sp_work_turn_admin for the turn. A row exists the moment anybody records an
// *intention* to dispatch, in whatever state, so `running` stood on "somebody
// meant to hand this over".
//
// Both are fixed by asking for the structured fact instead of the prose around
// it: the decision the person picked, recorded when they picked it, and the
// dispatch state that says the work actually went out. The tests below are
// paired — every refusal has the legitimate path beside it, because a fence
// that also stops the normal case is not a fix.

// terminalFixture is a task that has been round the real loop: recorded,
// claimed, dispatched, answered, asked about. It stops at the point where the
// person has been asked something, with the review open, so each test can make
// them answer differently.
func terminalFixture(t *testing.T, s *managerWorkDB, h http.Handler, id string) (questionTurn int64) {
	t.Helper()
	// Built here rather than through the shared helper, because this file is
	// about what the evidence has to be: the task is recorded, the turn is
	// taken, the work is dispatched, and only then is it running.
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusPlanned})
	result := claimAndDispatch(t, s, id)
	mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": "run-" + id, "expected_version": taskVersionOf(t, s, id),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusRunning,
		},
	})
	// The turn the question goes on, and the answer the session gave before it.
	turn := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	questionTurn = int64(turn["id"].(float64))
	turnVersion, bookVersion := taskGuardsOf(t, s, id)
	open := map[string]any{
		"task_id": id, "request_id": "open-" + id, "turn_id": questionTurn,
		"expected_version": taskVersionOf(t, s, id), "expected_turn_version": turnVersion,
		"expected_book_version": bookVersion,
		"review": map[string]any{
			"target": workResultTarget(id, questionTurn), "scope": "이 작업의 최종 결과",
			"route":    "앱의 작업 상세에서 선택지를 고르거나 직접 써서 제출한다",
			"question": "정리한 결과를 이대로 받아들이시겠습니까?",
			"basis":    "세션이 결과를 돌려줬고 완료 기준은 전부 충족됐다",
			"choices": []any{
				map[string]any{"label": "이대로 좋습니다", "request_text": "이대로 마무리해 주세요",
					"action": workDecisionAccept},
				map[string]any{"label": "다시 해 주세요", "request_text": "이대로는 안 됩니다, 다시 해 주세요",
					"action": workDecisionReject},
				map[string]any{"label": "취소", "request_text": "이 결과의 작업을 취소합니다", "action": workDecisionCancel},
			},
		},
	}
	mustWork(t, s, taskReviewOpenTool, open)
	closeCollected(t, s, id, questionTurn, result)
	return questionTurn
}

// claimAndDispatch walks the real assignment: the instruction goes on a turn,
// somebody takes the turn (which mints the ownership token), and the work is
// handed out with an operation key and a target. Every one of those is a record
// the writer could not have produced on its own, which is the point.
func claimAndDispatch(t *testing.T, s *managerWorkDB, id string) map[string]any {
	t.Helper()
	turnVersion, _ := taskGuardsOf(t, s, id)
	turn := mustWork(t, s, "turn_append", map[string]any{
		"task_id": id, "request_id": "assign-" + id,
		"expected_version": taskVersionOf(t, s, id), "expected_turn_version": turnVersion,
		"turn": map[string]any{"instruction": "이 작업을 세션에 맡긴다"},
	})["turn"].(map[string]any)
	return collectAssignedTurn(t, s, id, int64(turn["id"].(float64)))
}

func collectAssignedTurn(t *testing.T, s *managerWorkDB, id string, turnID int64) map[string]any {
	t.Helper()
	tag := fmt.Sprintf("%s-%d", id, turnID)
	const instruction = "이 작업을 세션에 맡긴다"
	runner := newFakeClaudeRunner()
	runner.output = func(_ int, opts runnerOptions) {
		fmt.Fprintln(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"commentary","text":"collecting evidence"}}`)
		fmt.Fprintf(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":%q}}`+"\n", "actual result: "+tag+fixtureLines)
	}
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	cli.task = true
	worker, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
	s.monitorLane = newMonitorLaneClient(server.URL + "/write")
	turnVersion, _ := taskGuardsOf(t, s, id)
	taken := mustWork(t, s, "turn_patch", map[string]any{
		"task_id": id, "turn_id": turnID, "request_id": "take-" + tag,
		"expected_turn_version": turnVersion,
		"turn":                  map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": instruction},
	})
	token, ok := taken["claim_token"].(string)
	if !ok || token == "" {
		t.Fatalf("taking the turn issued no ownership token: %v", taken)
	}
	dispatch := func(state string) {
		mustWork(t, s, "turn_dispatch", map[string]any{"task_id": id, "turn_id": turnID, "request_id": tag + state,
			"claim_token": token, "operation_key": tag, "operation_target": s.monitorLane.writeURL, "dispatch_state": state})
	}
	dispatch(dispatchIntended)
	parent := laneCaller(laneParent, "parent-run")
	issued, refusal := laneTool(t, s, parent, laneAskTool, map[string]any{"task_id": id, "turn_id": turnID, "request_id": tag, "request": instruction})
	if refusal != "" || issued["ticket"] == nil {
		t.Fatalf("handover: %v %s", issued, refusal)
	}
	waitForIdleLane(t, worker)
	answer, refusal := laneTool(t, s, parent, laneAnswerTool, map[string]any{"ticket": issued["ticket"]})
	if refusal != "" || answer["state"] != turnTicketDone || answer["status"] != "ok" {
		t.Fatalf("answer: %v %s", answer, refusal)
	}
	// Reading the answer collected it: the receipt, the accepted seq and the
	// final are already on the turn. Saying again that the work went out is
	// answered with that record rather than refused.
	if answer["collected"] != collectedAnswered {
		t.Fatalf("lane_answer did not collect the answer onto its turn: %v", answer)
	}
	dispatch(dispatchDispatched)
	return answer
}

func closeCollected(t *testing.T, s *managerWorkDB, id string, turnID int64, answer map[string]any) {
	t.Helper()
	tag := fmt.Sprintf("%s-close-%d", id, turnID)
	book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": tag + "-book", "record": map[string]any{
		"details": book["details"], "owner": book["owner"], "stage": book["stage"], "sessions": []any{map[string]any{"id": s.monitorLane.writeURL, "seq": answer["seq"], "end_seq": answer["seq"]}}}})
	closed := mustWork(t, s, turnCollectTool, map[string]any{"task_id": id, "turn_id": turnID, "close": true})
	if closed["collected"] != collectedClosed {
		t.Fatalf("closing the collected turn: %v", closed)
	}
	collected := closed["turn"].(map[string]any)
	if collected["response"] != answer["final_answer"] || collected["ended_at"] != answer["ended_at"] || collected["session_seq"] != answer["seq"] {
		t.Fatalf("collected turn %v does not carry the worker's own answer %v", collected, answer)
	}
	again, refusal := laneTool(t, s, laneCaller(laneParent, "parent-run"), laneAnswerTool, map[string]any{"ticket": answer["ticket"]})
	if refusal != "" || again["final_answer"] != answer["final_answer"] {
		t.Fatalf("replaying a collected final: %v %s", again, refusal)
	}
}

func completeArgs(t *testing.T, s *managerWorkDB, id string, turnID int64, request string) map[string]any {
	t.Helper()
	_, bookVersion := taskGuardsOf(t, s, id)
	return map[string]any{
		"task_id": id, "request_id": "complete-" + id, "expected_version": taskVersionOf(t, s, id),
		"expected_book_version": bookVersion,
		"outcome": map[string]any{
			"accepted": true, "accepted_turn_id": turnID, "accepted_request": request,
			"evidence": "본인이 결과를 수락했다", "completion_criteria": "PR 이 머지되면 끝",
		},
	}
}

// TestFreeTextIsReceivedButIsNotADecision pins the third case: text that is
// byte-identical to the accepting choice, submitted as free input. It is a
// request, so it is received as `planned`; it is not a pick, so it settles
// nothing.
func TestFreeTextIsReceivedButIsNotADecision(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	h := workViewHandler(t, s)
	terminalFixture(t, s, h, "freetext")

	const sameWords = "이대로 마무리해 주세요"
	if code := submitReviewAnswer(t, h, "req-free", "freetext", sameWords, nil); code != http.StatusCreated {
		t.Fatalf("submitting free text = %d, want 201", code)
	}
	if got := taskStatusOf(t, s, "freetext"); got != workStatusPlanned {
		t.Fatalf("free text = %q, want %s", got, workStatusPlanned)
	}
	latest := latestRequestTurn(t, s, "freetext")
	answer, code := workCall(t, s, taskReviewCompleteTool,
		completeArgs(t, s, "freetext", latest, sameWords))
	if code != "conflict" {
		t.Fatalf("completing right after free text = %s %v, want conflict — their words are an "+
			"unanswered request and nobody has judged the result", code, answer)
	}
}

// latestRequestTurn reads the id of the person's newest submitted request the
// way the server does — by origin, not by guessing from the shape.
func latestRequestTurn(t *testing.T, s *managerWorkDB, id string) int64 {
	t.Helper()
	row := workRow(t, s,
		`SELECT t.id FROM sp_work_turns t JOIN sp_work_turn_origin o ON o.turn_id = t.id
		  WHERE t.task_id=? AND o.origin IN `+workPersonOriginsSQL+`
		  ORDER BY t.id DESC LIMIT 1`, id)
	if row == nil {
		t.Fatalf("no submitted request on %s", id)
	}
	return row["id"].(int64)
}
