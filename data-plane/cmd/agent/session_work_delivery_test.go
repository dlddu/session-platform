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
