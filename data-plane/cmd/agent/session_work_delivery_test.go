package main

import "testing"

func TestDeliveryNoCompletedInsert(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	wantWorkCode(t, s, "task_put", map[string]any{"id": "skip", "request_id": "skip", "expected_version": 0, "task": map[string]any{"session_id": nil, "title": "deploy", "description": "service", "completion_criteria": "CI", "status": "completed"}}, "conflict")
}

func TestDeliveryCriteriaAloneCannotCertify(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	turn := collectedWork(t, s, "production", "register")
	args := verdictArgs(t, s, "production", "judge", turn, workTaskCriteriaOf(t, s, "production"), "CI passed")
	delete(args, "checks")
	wantWorkCode(t, s, taskCompletionVerdictTool, args, "invalid_argument")
	args["checks"] = []deliveryCheck{}
	wantWorkCode(t, s, taskCompletionVerdictTool, args, "conflict")
}

const fixtureLines = "\npublished_document | report.md | published revision 4\nread_document | report.md | retrieved revision 4"

func fixtureDelivery() deliveryPlan { return deliveryPlan{Kinds: []string{"document"}} }
func fixtureChecks(turn int64) []deliveryCheck {
	return []deliveryCheck{{"published_document", "met", turn, "report.md", "published revision 4"}, {"read_document", "met", turn, "report.md", "retrieved revision 4"}}
}

func TestDeliveryMixedAndStale(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "mixed"
	turn := collectedWork(t, s, id, "create")
	args := resultVerdictArgs(t, s, id, turn, "judge")
	for _, checks := range [][]deliveryCheck{
		fixtureChecks(turn)[:1],
		{fixtureChecks(turn)[0], fixtureChecks(turn)[0]},
		{fixtureChecks(turn)[0], {"read_document", "met", turn, "report.md", " "}},
		{fixtureChecks(turn)[0], {"read_document", "met", turn, "report.md", "CI passed"}},
		{fixtureChecks(turn)[0], {"read_document", "excluded", turn, "user_request", "PR까지만"}},
		{fixtureChecks(turn)[0], {"read_document", "not_applicable", 0, "delivery.kinds", "document"}},
	} {
		args["checks"] = checks
		wantWorkCode(t, s, taskCompletionVerdictTool, args, "conflict")
	}
	args["checks"] = fixtureChecks(turn)
	mustWork(t, s, taskCompletionVerdictTool, args)
	change := terminalTaskPut(t, s, id, "extend", workStatusRunning)
	task := change["task"].(map[string]any)
	task["delivery"] = deliveryPlan{Kinds: []string{"service"}}
	wantWorkCode(t, s, "task_put", change, "conflict")
	task["delivery"] = deliveryPlan{Kinds: []string{"document", "service", "skill", "defect"}, Targets: []string{"parent", "monitor"}}
	mustWork(t, s, "task_put", change)
	got := mustWork(t, s, "task_get", map[string]any{"id": id})["delivery"].(map[string]any)
	if len(got["required"].([]any)) != 12 {
		t.Fatal(got)
	}
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "finish", workStatusCompleted), "conflict")
	wantWorkCode(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, turn, "again"), "conflict")
}

const deliveryObservations = "\nruntime_revision | prod/api | running revision 42\nproduction_behavior | prod/api | read returned 200\nresult | report.md | cause verified\nartifact | https://github.com/example/project/pull/1 | head 42 reviewed"

func TestDeliveryRegistrationOnBothLanes(t *testing.T) {
	for _, direct := range []bool{false, true} {
		s, parent, _ := newLaneTestDB(t)
		task := map[string]any{"session_id": nil, "title": "fix", "description": "fix both clients", "completion_criteria": "verify both", "status": "planned"}
		name := "task_put"
		args := map[string]any{"id": "issue", "request_id": "register", "expected_version": 0}
		if direct {
			name = directClaimTool
			args = claimArgs("issue", "register", "selected", 0)
		}
		args["task"] = task
		for _, plan := range []any{nil, deliveryPlan{Kinds: []string{"skill"}}, deliveryPlan{Kinds: []string{"invalid"}}} {
			task["delivery"] = plan
			if _, code := directWork(t, s, parent, name, args); code != "invalid_argument" {
				t.Fatalf("%s invalid plan: %s", name, code)
			}
		}
		task["delivery"] = deliveryPlan{Kinds: []string{"app", "skill"}, Targets: []string{"parent", "monitor"}}
		mustDirectWork(t, s, parent, name, args)
		mustDirectWork(t, s, parent, name, args)
		got := mustDirectWork(t, s, parent, "task_get", map[string]any{"id": "issue"})["delivery"].(map[string]any)
		if len(got["required"].([]any)) != 7 || got["original_request"] != "fix both clients" {
			t.Fatal(got)
		}
	}
}

func TestDeliveryUnmetLegacyAndCrossTask(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "legacy"
	turn := collectedWork(t, s, id, "start")
	other := collectedWork(t, s, "elsewhere", "other")
	args := resultVerdictArgs(t, s, id, turn, "judge")
	mustWork(t, s, taskCompletionVerdictTool, args)
	workExec(t, s, "DROP TABLE sp_work_delivery")
	workExec(t, s, "UPDATE sp_work_meta SET version=13")
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted), "conflict")
	update := terminalTaskPut(t, s, id, "upgrade", workStatusRunning)
	update["task"].(map[string]any)["delivery"] = deliveryPlan{Kinds: []string{"platform"}}
	mustWork(t, s, "task_put", update)
	args = resultVerdictArgs(t, s, id, turn, "missing")
	checks := []deliveryCheck{{"runtime_revision", "met", turn, "prod/api", "running revision 42"}, {"production_behavior", "unmet", 0, "", "awaiting observation"}}
	args["checks"] = checks
	mustWork(t, s, taskCompletionVerdictTool, args)
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted), "conflict")
	args = resultVerdictArgs(t, s, id, turn, "final")
	checks[1] = deliveryCheck{"production_behavior", "met", other, "prod/api", "read returned 200"}
	args["checks"] = checks
	wantWorkCode(t, s, taskCompletionVerdictTool, args, "conflict")
	checks[1].TurnID = turn
	args["checks"] = append(checks, deliveryCheck{"released_build", "not_applicable", 0, "delivery.kinds", "platform"})
	mustWork(t, s, taskCompletionVerdictTool, args)
	changed := terminalTaskPut(t, s, id, "reassign", workStatusCompleted)
	changed["task"].(map[string]any)["session_id"] = "another"
	wantWorkCode(t, s, "task_put", changed, "conflict")
	mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted))
}

func TestDeliveryAuthorityComesFromSubmission(t *testing.T) {
	for _, kind := range []string{"service", "investigation"} {
		s, _ := newTestManagerWorkDB(t)
		const id = "decision"
		newWorkTask(t, s, id, "seed", map[string]any{"delivery": deliveryPlan{Kinds: []string{kind}}, "status": workStatusRunning})
		offered, _ := openCollectedResultReview(t, s, id, "review")
		var receipt int64
		var checks []deliveryCheck
		if kind == "service" {
			if submitReviewAnswer(t, workViewHandler(t, s), "limit", id, "PR까지만", nil) != 201 {
				t.Fatal("limit not submitted")
			}
			receipt = int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
			checks = []deliveryCheck{{"runtime_revision", "excluded", receipt, "user_request", "PR까지만"}, {"production_behavior", "excluded", receipt, "user_request", "PR까지만"}, {"artifact", "met", offered, "https://github.com/example/project/pull/1", "head 42 reviewed"}}
		} else {
			receipt = submitResultChoice(t, s, id, "accept", offered).ID
			checks = []deliveryCheck{{"result", "met", offered, "report.md", "cause verified"}, {"acceptance", "met", receipt, "user_request", acceptResultText}}
		}
		_, answer := resumeOneReview(t, s, id, "confirm", "read receipt", "verify original result")
		answerWorkTurn(t, s, id, "confirm", receipt, answer)
		args := resultVerdictArgs(t, s, id, offered, "judge")
		args["checks"] = checks
		mustWork(t, s, taskCompletionVerdictTool, args)
		mustWork(t, s, "task_put", terminalTaskPut(t, s, id, "done", workStatusCompleted))
	}
}

func TestDeliveryRejectsStaleSnapshotAndVerdict(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "versions"
	turn := collectedWork(t, s, id, "start")
	args := resultVerdictArgs(t, s, id, turn, "check")
	putWorkTaskStatus(t, s, id, "change", workStatusRunning)
	wantWorkCode(t, s, taskCompletionVerdictTool, args, "conflict")
	args = resultVerdictArgs(t, s, id, turn, "fresh")
	mustWork(t, s, taskCompletionVerdictTool, args)
	putWorkTaskStatus(t, s, id, "change-again", workStatusRunning)
	mustWork(t, s, taskCompletionVerdictTool, args)
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "finish", workStatusCompleted), "conflict")
}
