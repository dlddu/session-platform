package main

import (
	"fmt"
	"net/http"
	"strings"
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
	wantWorkCode(t, s, taskReviewOpenTool, open, "conflict")
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": questionTurn, "request_id": "show-" + id, "turn": map[string]any{"response": result["final_answer"]}})
	turnVersion, bookVersion = taskGuardsOf(t, s, id)
	open["expected_turn_version"], open["expected_book_version"] = turnVersion, bookVersion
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
		fmt.Fprintf(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":%q}}`+"\n", "actual result: "+tag)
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
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turnID, "request_id": tag + "-seq", "turn": map[string]any{"session_seq": answer["seq"]}})
	dispatch(dispatchDispatched)
	return answer
}

func closeCollected(t *testing.T, s *managerWorkDB, id string, turnID int64, answer map[string]any) {
	t.Helper()
	tag := fmt.Sprintf("%s-close-%d", id, turnID)
	book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": tag + "-book", "record": map[string]any{
		"details": book["details"], "owner": book["owner"], "stage": book["stage"], "sessions": []any{map[string]any{"id": s.monitorLane.writeURL, "seq": answer["seq"], "end_seq": answer["seq"]}}}})
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turnID, "request_id": tag, "turn": map[string]any{"response": answer["final_answer"], "ended_at": answer["ended_at"]}})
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

// TestACompletionReadsTheDecisionRatherThanTheWords is the first half: the
// person rejected, the writer copies the rejection and claims acceptance.
func TestACompletionReadsTheDecisionRatherThanTheWords(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	h := workViewHandler(t, s)
	question := terminalFixture(t, s, h, "rejected")

	// Picked, not typed: they took the choice the monitor offered as the
	// rejection. That is the hard case — the decision is recorded, the turn is
	// the latest, and the text is there to quote.
	const rejection = "이대로는 안 됩니다, 다시 해 주세요"
	if code := submitRequest(t, h, "req-reject", "rejected", rejection, &question); code != http.StatusCreated {
		t.Fatalf("submitting the rejection = %d, want 201", code)
	}
	if got := taskStatusOf(t, s, "rejected"); got != workStatusPlanned {
		t.Fatalf("after the submission = %q, want %s — a submission is received, not acted on",
			got, workStatusPlanned)
	}
	before := taskVersionOf(t, s, "rejected")
	beforeTurns := mustWork(t, s, "task_get", map[string]any{"id": "rejected"})["turns_total"]

	latest := latestRequestTurn(t, s, "rejected")
	answer, code := workCall(t, s, taskReviewCompleteTool,
		completeArgs(t, s, "rejected", latest, rejection))
	if code != "conflict" {
		t.Fatalf("completing on a rejection = %s %v, want conflict — the id matched and the "+
			"text was quoted, and neither of those is the decision", code, answer)
	}
	if reason := answer["error"].(string); !strings.Contains(reason, workDecisionReject) {
		t.Errorf("the refusal does not say which decision they made: %q", reason)
	}
	// Nothing moved: not the status, not the version, not the turns.
	if taskStatusOf(t, s, "rejected") != workStatusPlanned ||
		taskVersionOf(t, s, "rejected") != before {
		t.Fatalf("the refused completion moved the task: %v v%v",
			taskStatusOf(t, s, "rejected"), taskVersionOf(t, s, "rejected"))
	}
	if mustWork(t, s, "task_get", map[string]any{"id": "rejected"})["turns_total"] != beforeTurns {
		t.Fatalf("the refused completion changed the turns")
	}
}

// TestACompletionFollowsTheAcceptanceTheyPicked is the other half: the same
// shape, the other choice, and it has to work.
func TestACompletionFollowsTheAcceptanceTheyPicked(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	h := workViewHandler(t, s)
	question := terminalFixture(t, s, h, "accepted")
	mustWork(t, s, taskBookPutTool, resultCheckArgs(t, s, "accepted", question, "check-before-acceptance"))

	const acceptance = "이대로 마무리해 주세요"
	if code := submitRequest(t, h, "req-accept", "accepted", acceptance, &question); code != http.StatusCreated {
		t.Fatalf("submitting the pick = %d, want 201", code)
	}
	latest := latestRequestTurn(t, s, "accepted")
	// The request turn has to be closed first — a completion over an unanswered
	// request claims work nobody did.
	before := taskVersionOf(t, s, "accepted")
	wantWorkCode(t, s, taskReviewCompleteTool, completeArgs(t, s, "accepted", latest, acceptance), "conflict")
	if taskVersionOf(t, s, "accepted") != before || taskStatusOf(t, s, "accepted") != workStatusPlanned {
		t.Fatal("closing a receipt without taking the work moved the task")
	}
	answer := collectAssignedTurn(t, s, "accepted", latest)
	_, bookVersion := taskGuardsOf(t, s, "accepted")
	mustWork(t, s, taskReviewResumeTool, map[string]any{"task_id": "accepted", "request_id": "handle-accept", "expected_version": before, "expected_book_version": bookVersion,
		"outcome": map[string]any{"evidence": "the submitted decision was received by the worker", "remaining": "verify the returned result"}})
	closeCollected(t, s, "accepted", latest, answer)
	wantWorkCode(t, s, taskReviewCompleteTool, completeArgs(t, s, "accepted", latest, acceptance), "conflict")
	mustWork(t, s, taskBookPutTool, resultCheckArgs(t, s, "accepted", question, "verify-accepted"))
	args := completeArgs(t, s, "accepted", latest, acceptance)
	mustWork(t, s, taskReviewCompleteTool, args)
	version := taskVersionOf(t, s, "accepted")
	mustWork(t, s, taskReviewCompleteTool, args)
	if taskStatusOf(t, s, "accepted") != workStatusCompleted || taskVersionOf(t, s, "accepted") != version {
		t.Fatal("terminal replay changed the result")
	}
}

// TestFreeTextIsReceivedButIsNotADecision pins the third case: text that is
// byte-identical to the accepting choice, submitted as free input. It is a
// request, so it is received as `planned`; it is not a pick, so it settles
// nothing.
func TestFreeTextIsReceivedButIsNotADecision(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	h := workViewHandler(t, s)
	terminalFixture(t, s, h, "freetext")

	const sameWords = "이대로 마무리해 주세요"
	if code := submitRequest(t, h, "req-free", "freetext", sameWords, nil); code != http.StatusCreated {
		t.Fatalf("submitting free text = %d, want 201", code)
	}
	if got := taskStatusOf(t, s, "freetext"); got != workStatusPlanned {
		t.Fatalf("free text = %q, want %s", got, workStatusPlanned)
	}
	latest := latestRequestTurn(t, s, "freetext")
	answer, code := workCall(t, s, taskReviewCompleteTool,
		completeArgs(t, s, "freetext", latest, sameWords))
	if code != "conflict" {
		t.Fatalf("completing on free text = %s %v, want conflict — the same words typed by hand "+
			"are a request, not a choice they were offered and took", code, answer)
	}
}

// TestAClaimNeedsTheWorkToHaveGoneOut is the dispatch half. An intention to
// dispatch is a row; a dispatch is a state.
func TestAClaimNeedsTheWorkToHaveGoneOut(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "intended", "seed-intended", map[string]any{"status": workStatusPlanned})
	turnVersion, _ := taskGuardsOf(t, s, "intended")
	turn := mustWork(t, s, "turn_append", map[string]any{
		"task_id": "intended", "request_id": "turn-intended",
		"expected_version": taskVersionOf(t, s, "intended"), "expected_turn_version": turnVersion,
		"turn": map[string]any{"instruction": "이 작업을 세션에 맡긴다"},
	})["turn"].(map[string]any)
	turnVersion, _ = taskGuardsOf(t, s, "intended")
	mustWork(t, s, "turn_patch", map[string]any{
		"task_id": "intended", "turn_id": turn["id"], "request_id": "take-intended",
		"expected_turn_version": turnVersion,
		"turn":                  map[string]any{"started_at": "2026-11-30T00:00:00Z"},
	})
	// An intention, not a dispatch: the row exists and its state says the work
	// has not gone anywhere.
	workExec(t, s,
		`INSERT INTO sp_work_turn_admin (turn_id,operation_key,operation_target,dispatch_state,dispatched_at)
		 VALUES (?,?,?,?,?)`,
		turn["id"], "op-intended", "session-a", "intended", "2026-11-30T00:00:00Z")

	before := taskVersionOf(t, s, "intended")
	answer, code := workCall(t, s, "task_put", map[string]any{
		"id": "intended", "request_id": "run-intended", "expected_version": before,
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusRunning,
		},
	})
	if code != "conflict" {
		t.Fatalf("claiming on an intended dispatch = %s %v, want conflict", code, answer)
	}
	if taskStatusOf(t, s, "intended") != workStatusPlanned ||
		taskVersionOf(t, s, "intended") != before {
		t.Fatalf("the refused claim moved the task")
	}

	// The same turn, actually dispatched, is a claim.
	workExec(t, s,
		"UPDATE sp_work_turn_admin SET dispatch_state=? WHERE turn_id=?",
		workDispatchStateDispatched, turn["id"])
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "intended", "request_id": "run-intended-2", "expected_version": before,
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusRunning,
		},
	}, "conflict")
	if taskVersionOf(t, s, "intended") != before || taskStatusOf(t, s, "intended") != workStatusPlanned {
		t.Fatal("a dispatched record without an intake advanced the task")
	}
}

// latestRequestTurn reads the id of the person's newest submitted request the
// way the server does — by origin, not by guessing from the shape.
func latestRequestTurn(t *testing.T, s *managerWorkDB, id string) int64 {
	t.Helper()
	row := workRow(t, s,
		`SELECT t.id FROM sp_work_turns t JOIN sp_work_turn_origin o ON o.turn_id = t.id
		  WHERE t.task_id=? AND o.origin IN ('app_request','user_request')
		  ORDER BY t.id DESC LIMIT 1`, id)
	if row == nil {
		t.Fatalf("no submitted request on %s", id)
	}
	return row["id"].(int64)
}
