package main

import (
	"strings"
	"testing"
)

// The cutover is over, and so is the fence it used to put around the ledger:
// the ledger tools it fenced are not in this image at all (AC-N10). What is left
// of it is the answer a parent still calling one gets — a refusal that names the
// call that does the job, so the parent is left able to work rather than blocked
// in front of a tool that no longer exists.
//
// This is the table in docs/work-records-parent-handover.md §4 ("막히는 것과
// 막히지 않는 것"): every name that table lists is answered with its successor,
// and every successor is a call this image really offers. The fence's own test
// (the same name, in the migration file) was deleted with the migration it
// belonged to (#260), so the document pointed at a verification that was no
// longer there; this one answers for the generation that is here now, under the
// same name, so the document's pointer resolves again.
func TestWorkCutoverLeavesTheParentAbleToWork(t *testing.T) {
	_, h := newTestManagerWorkDB(t)
	live := map[string]bool{}
	for _, name := range managerWorkDBToolNames(t, h) {
		live[name] = true
	}
	// The table's rows: the retired name, and the call that does the job now.
	cases := []struct{ retired, successor string }{
		{"ledger_get", "task_get"},
		{"ledger_list", "task_list"},
		{"ledger_events_list", "turn_list"},
		{"ledger_put", "task_put"},
		{"ledger_choices_put", "turn_patch"},
		{"ledger_choices_clear", "turn_patch"},
		{"ledger_requests_list", "turn_list"},
		{"ledger_requests_claim", "turn_patch"},
		{"ledger_requests_dispatch", "turn_dispatch"},
		{"ledger_requests_ack", "turn_patch"},
		{workLegacyGetTool, taskBookGetTool},
		{workLegacyPutTool, taskBookPutTool},
	}
	for _, tc := range cases {
		resp := managerWorkDBCall(t, h, "tools/call", map[string]any{
			"name": tc.retired, "arguments": map[string]any{},
		})
		if resp.Error == nil {
			t.Fatalf("%s = %+v, want a refusal", tc.retired, resp.Result)
		}
		// The refusal is not the generic "unknown tool": it says which call
		// does the job, and that is what leaves the parent able to work.
		if strings.Contains(resp.Error.Message, "unknown tool") {
			t.Fatalf("%s = %q, want the real answer rather than \"unknown tool\"", tc.retired, resp.Error.Message)
		}
		if !strings.Contains(resp.Error.Message, workRemovedToolSuccessor(tc.retired)) {
			t.Fatalf("%s = %q, want it to carry %q", tc.retired, resp.Error.Message, workRemovedToolSuccessor(tc.retired))
		}
		if !strings.Contains(resp.Error.Message, tc.successor) {
			t.Fatalf("%s = %q, want it to name the call that does the job (%s)", tc.retired, resp.Error.Message, tc.successor)
		}
		if !live[tc.successor] {
			t.Fatalf("%s points at %s, which this image does not offer", tc.retired, tc.successor)
		}
	}
}
