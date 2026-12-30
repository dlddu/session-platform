package main

import (
	"net/http"
	"strings"
	"testing"
)

// The cutover is over, and so is everything the fence it used to put around the
// ledger. The ledger tools are not in this image at all (AC-N10), and the
// parent's own bookkeeping lane was retired after them: the table it lived in
// is out of the live schema, so a slot that never carried it has none, and the
// two calls that read and wrote it are not on the surface any more.
//
// What is left of it is the answer a parent still calling one gets. A removed
// name is answered with the call that does the job, and the retired bookkeeping
// lane is answered with where each fact went — so the parent is left able to
// work rather than blocked in front of a tool that no longer exists.
//
// This is the table in docs/work-records-parent-handover.md §4 ("막히는 것과
// 막히지 않는 것"): every name that table lists is refused, every refusal
// names the calls that do the job now, and every one of those calls is one
// this image really offers. The document pointed at a verification that was
// deleted with the migration it belonged to (#260), so the pointer resolved to
// nothing; this answers under the same name, for the generation that is here
// now.
func TestWorkCutoverLeavesTheParentAbleToWork(t *testing.T) {
	s, h := newTestManagerWorkDB(t)
	live := map[string]bool{}
	for _, name := range managerWorkDBToolNames(t, h) {
		live[name] = true
	}

	// The table's rows, in the order the table lists them. The names a row
	// groups together share one answer, and the answer is only worth
	// anything if the calls it names are ones this image really offers.
	table := []struct {
		names   []string
		answers []string
	}{
		{[]string{"ledger_get", "ledger_list"}, []string{"task_get", "task_list", "turn_list"}},
		{[]string{"ledger_events_list"}, []string{"turn_list"}},
		{[]string{"ledger_put", "ledger_delete"}, []string{"task_put", "task_delete"}},
		{[]string{"ledger_choices_put", "ledger_choices_clear"}, []string{"turn_patch"}},
		{[]string{"ledger_requests_list"}, []string{"turn_list"}},
		{[]string{"ledger_requests_claim", "ledger_requests_ack"}, []string{"turn_patch"}},
		{[]string{"ledger_requests_dispatch"}, []string{"turn_dispatch"}},
		{[]string{"monitor_get", "monitor_list", "monitor_put", "monitor_delete"}, []string{"task_list", "turn_list"}},
	}
	for _, row := range table {
		for _, name := range row.names {
			t.Run(name, func(t *testing.T) {
				if live[name] {
					t.Fatalf("%s is on the surface, want it gone", name)
				}
				message := refusalMessage(t, h, name)
				// The refusal is not the generic "unknown tool": it says
				// which call does the job, and that is what leaves the
				// parent able to work.
				if strings.Contains(message, "unknown tool") {
					t.Fatalf("%s = %q, want the real answer rather than \"unknown tool\"", name, message)
				}
				if want := workRemovedToolSuccessor(name); !strings.Contains(message, want) {
					t.Fatalf("%s = %q, want it to carry %q", name, message, want)
				}
				for _, answer := range row.answers {
					if !strings.Contains(message, answer) {
						t.Fatalf("%s = %q, want it to name %s", name, message, answer)
					}
					if !live[answer] {
						t.Fatalf("%s points at %s, which this image does not offer", name, answer)
					}
				}
			})
		}
	}

	// The cutover generation's own names for the parent's bookkeeping. They
	// are retired too, and their answer points at the pair that is retired
	// after them — which is the next block, not a call to pick up.
	for _, row := range []struct {
		retired string
		answers []string
	}{
		{workLegacyGetTool, []string{taskBookGetTool}},
		{workLegacyPutTool, []string{taskBookPutTool}},
	} {
		t.Run(row.retired, func(t *testing.T) {
			if live[row.retired] {
				t.Fatalf("%s is on the surface, want it gone", row.retired)
			}
			message := refusalMessage(t, h, row.retired)
			if strings.Contains(message, "unknown tool") {
				t.Fatalf("%s = %q, want the real answer rather than \"unknown tool\"", row.retired, message)
			}
			for _, answer := range row.answers {
				if !strings.Contains(message, answer) {
					t.Fatalf("%s = %q, want it to name %s", row.retired, message, answer)
				}
			}
		})
	}

	// The parent's own bookkeeping lane, on a slot whose bookkeeping has been
	// retired: the pair is not on the surface, and calling it is refused by
	// name — the refusal says where each fact it used to carry went, because
	// "no" without "there instead" leaves a parent guessing.
	t.Run(taskBookGetTool, func(t *testing.T) {
		if live[taskBookGetTool] {
			t.Fatalf("%s is on the surface of a retired slot, want it gone", taskBookGetTool)
		}
		decoded, code := workCall(t, s, taskBookGetTool, map[string]any{"task_id": "task-none"})
		if code != "not_found" {
			t.Fatalf("%s = %q %v, want not_found", taskBookGetTool, code, decoded)
		}
		message, _ := decoded["error"].(string)
		for _, answer := range []string{"task_get", taskCompletionVerdictTool, directGetTool} {
			if !strings.Contains(message, answer) {
				t.Fatalf("%s = %q, want it to name %s", taskBookGetTool, message, answer)
			}
		}
	})
	t.Run(taskBookPutTool, func(t *testing.T) {
		if live[taskBookPutTool] {
			t.Fatalf("%s is on the surface of a retired slot, want it gone", taskBookPutTool)
		}
		decoded, code := workCall(t, s, taskBookPutTool, map[string]any{
			"task_id": "task-none", "request_id": "cutover-1",
			"expected_book_version": 1,
			"record": map[string]any{
				"stage": "running", "owner": "silas",
				"sessions": []any{}, "details": map[string]any{},
			},
		})
		if code != "conflict" {
			t.Fatalf("%s = %q %v, want conflict", taskBookPutTool, code, decoded)
		}
		message, _ := decoded["error"].(string)
		for _, answer := range []string{taskCompletionVerdictTool, taskReviewOpenTool, "task_put"} {
			if !strings.Contains(message, answer) {
				t.Fatalf("%s = %q, want it to name %s", taskBookPutTool, message, answer)
			}
		}
	})
}

// refusalMessage calls one name and returns the answer a caller would read.
// The call is refused, so there is nothing else to return.
func refusalMessage(t *testing.T, h http.Handler, name string) string {
	t.Helper()
	resp := managerWorkDBCall(t, h, "tools/call", map[string]any{
		"name": name, "arguments": map[string]any{},
	})
	if resp.Error == nil {
		t.Fatalf("%s = %+v, want a refusal", name, resp.Result)
	}
	return resp.Error.Message
}
