//go:build e2e

package e2e_test

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// resultLanes drives one task through the monitor and parent lanes the way the
// monitor's model would: write the task, hand the assignment to a worker
// through the parent, collect what came back, close the turn and record the
// monitor's completion verdict.
type resultLanes struct {
	t               *testing.T
	monitor, parent func(string, map[string]any) map[string]any
	target, session string
}

const reportCriteria = "the worker reports the exact monitor instruction"

func (h resultLanes) task(id string) map[string]any {
	return h.monitor("task_get", map[string]any{"id": id})
}

func (h resultLanes) putArgs(id, key, status string, version any) map[string]any {
	return map[string]any{"id": id, "request_id": key, "expected_version": version, "task": map[string]any{"session_id": h.session, "title": "handover report", "description": "verify monitor delivery", "delivery": map[string]any{"kinds": []string{"document"}}, "completion_criteria": reportCriteria, "status": status}}
}

func (h resultLanes) write(id, key, name string, fields map[string]any) map[string]any {
	state := h.task(id)
	fields["task_id"], fields["request_id"], fields["expected_version"] = id, key, state["task"].(map[string]any)["version"]
	switch name {
	case "turn_append", "turn_dispatch", "turn_patch":
		fields["expected_turn_version"] = state["turn_version"]
	case "task_review_open":
		fields["expected_turn_version"], fields["expected_book_version"] = state["turn_version"], state["book_version"]
	case "task_review_resume":
		fields["expected_book_version"] = state["book_version"]
	}
	return h.monitor(name, fields)
}

type resultAssignment struct {
	id, key, prompt string
	turn, token     any
}

func (h resultLanes) intend(id string, turn any, prompt string) resultAssignment {
	h.t.Helper()
	if turn == nil {
		turn = h.write(id, id+"-append", "turn_append", map[string]any{"turn": map[string]any{"instruction": prompt}})["turn"].(map[string]any)["id"]
	}
	key := fmt.Sprintf("%s-turn-%.0f", id, turn)
	claim := h.write(id, key+"-take", "turn_patch", map[string]any{"turn_id": turn, "turn": map[string]any{"instruction": prompt, "started_at": time.Now().UTC().Format(time.RFC3339Nano)}})
	a := resultAssignment{id, key, prompt, turn, claim["claim_token"]}
	h.dispatch(a, "intended")
	return a
}

func (h resultLanes) dispatch(a resultAssignment, state string) {
	h.write(a.id, a.key+"-"+state, "turn_dispatch", map[string]any{"turn_id": a.turn, "claim_token": a.token, "operation_key": a.key, "operation_target": h.target, "dispatch_state": state})
}

func (h resultLanes) ask(a resultAssignment) map[string]any {
	return h.parent("lane_ask", map[string]any{"task_id": a.id, "turn_id": a.turn, "request_id": a.key, "request": a.prompt})
}

func (h resultLanes) collect(ctx context.Context, a resultAssignment, issued map[string]any) map[string]any {
	h.t.Helper()
	ticket, ok := issued["ticket"].(string)
	seq, _ := issued["accepted_seq"].(float64)
	if !ok || ticket == "" || seq < 1 {
		h.t.Fatalf("invalid accepted ticket: %v", issued)
	}
	for {
		answer := h.parent("lane_answer", map[string]any{"ticket": ticket})
		switch answer["state"] {
		case "queued", "running":
			select {
			case <-ctx.Done():
				h.t.Fatalf("waiting for %s: %v", ticket, answer)
			case <-time.After(time.Second):
			}
		case "done":
			if answer["ticket"] != ticket || answer["seq"] != seq || answer["status"] != "ok" || answer["final_answer"] != "Observed monitor instruction: "+a.prompt+"\npublished_document | report | returned instruction\nread_document | report | verified instruction" {
				h.t.Fatalf("wrong final for %v: %v", issued, answer)
			}
			end, _ := answer["ended_at"].(string)
			if _, err := time.Parse(time.RFC3339Nano, end); err != nil {
				h.t.Fatalf("ticket end: %v", answer)
			}
			// Reading the answer collected it onto the turn: the receipt, the
			// accepted seq and the final. Saying again that the work went out
			// restates that record.
			if answer["collected"] != "answered" {
				h.t.Fatalf("lane_answer did not collect %s onto its turn: %v", ticket, answer)
			}
			h.dispatch(a, "dispatched")
			h.t.Logf("task=%s turn=%v ticket=%s seq=%.0f ended_at=%s", a.id, a.turn, ticket, seq, end)
			return answer
		default:
			h.t.Fatalf("ticket no longer resolvable: %v", answer)
		}
	}
}

func (h resultLanes) close(a resultAssignment, answer map[string]any) {
	// The session cursor this used to append is one of the facts the retirement
	// drops: the worker's seq and end are on the dispatch record, which is what
	// every reader asks.
	//
	// The platform closes the turn with the worker's own end; nothing is typed.
	collected := h.monitor("turn_collect", map[string]any{"task_id": a.id, "turn_id": a.turn, "close": true})
	closed := collected["turn"].(map[string]any)
	if collected["collected"] != "closed" || closed["session_seq"] != answer["seq"] || closed["response"] != answer["final_answer"] || closed["ended_at"] != answer["ended_at"] {
		h.t.Fatalf("collected result differs from the worker's own: %v / %v", collected, answer)
	}
}

func (h resultLanes) verify(a resultAssignment, final map[string]any) {
	h.t.Helper()
	state := h.task(a.id)
	criteria := state["task"].(map[string]any)["completion_criteria"]
	if criteria != reportCriteria || final["final_answer"] != "Observed monitor instruction: "+a.prompt+"\npublished_document | report | returned instruction\nread_document | report | verified instruction" {
		h.t.Fatalf("result for %v did not meet %v: %v", a.turn, criteria, final)
	}
	// The verdict is its own call now, and the counter it swaps on is answered
	// beside the task — no retired read is needed to learn it.
	h.monitor("task_completion_verdict_put", map[string]any{
		"task_id": a.id, "request_id": a.key + "-verify",
		"expected_book_version": state["book_version"],
		"task_version":          state["task"].(map[string]any)["version"], "turn_version": state["turn_version"], "checks": []map[string]any{{"item": "published_document", "state": "met", "turn_id": a.turn, "reference": "report", "observation": "returned instruction"}, {"item": "read_document", "state": "met", "turn_id": a.turn, "reference": "report", "observation": "verified instruction"}}, "result_turn_id": a.turn, "completion_criteria": criteria,
		"evidence": fmt.Sprintf("Ticket %s returned the exact assigned instruction: %s", final["ticket"], a.prompt),
	})
}
