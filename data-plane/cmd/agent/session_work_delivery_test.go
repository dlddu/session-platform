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
