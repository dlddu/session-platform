//go:build e2e

// 검증 시나리오: manager-work-system.md#시나리오 13
package e2e_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func requireTransitionConflict(t *testing.T, ctx context.Context, cs kubernetes.Interface, cfg *rest.Config, pod, url, name string, args map[string]any, reason string) {
	t.Helper()
	payload, refusal := laneMCP(t, ctx, cs, cfg, pod, url, "tools/call", map[string]any{"name": name, "arguments": args})
	if payload["code"] != "conflict" || !strings.Contains(refusal, reason) {
		t.Fatalf("%s: want conflict about %q, got %v: %s", name, reason, payload["code"], refusal)
	}
}

type resultLanes struct {
	t               *testing.T
	monitor, parent func(string, map[string]any) map[string]any
	refuse          func(string, map[string]any, string)
	target, session string
}

const reportCriteria = "the worker reports the exact monitor instruction"

func (h resultLanes) task(id string) map[string]any {
	return h.monitor("task_get", map[string]any{"id": id})
}

func (h resultLanes) putArgs(id, key, status string, version any) map[string]any {
	return map[string]any{"id": id, "request_id": key, "expected_version": version, "task": map[string]any{"session_id": h.session, "title": "handover report", "description": "verify monitor delivery", "completion_criteria": reportCriteria, "status": status}}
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
			if answer["ticket"] != ticket || answer["seq"] != seq || answer["status"] != "ok" || answer["final_answer"] != "Observed monitor instruction: "+a.prompt {
				h.t.Fatalf("wrong final for %v: %v", issued, answer)
			}
			end, _ := answer["ended_at"].(string)
			if _, err := time.Parse(time.RFC3339Nano, end); err != nil {
				h.t.Fatalf("ticket end: %v", answer)
			}
			h.write(a.id, a.key+"-seq", "turn_patch", map[string]any{"turn_id": a.turn, "turn": map[string]any{"session_seq": seq}})
			h.dispatch(a, "dispatched")
			h.t.Logf("task=%s turn=%v ticket=%s seq=%.0f ended_at=%s", a.id, a.turn, ticket, seq, end)
			return answer
		default:
			h.t.Fatalf("ticket no longer resolvable: %v", answer)
		}
	}
}

func (h resultLanes) close(a resultAssignment, answer map[string]any) {
	book := h.monitor("task_book_get", map[string]any{"task_id": a.id})
	sessions := []any{}
	for _, v := range book["sessions"].([]any) {
		if v.(map[string]any)["id"] != h.target {
			sessions = append(sessions, v)
		}
	}
	sessions = append(sessions, map[string]any{"id": h.target, "seq": answer["seq"], "end_seq": answer["seq"]})
	h.monitor("task_book_put", map[string]any{"task_id": a.id, "request_id": a.key + "-cursor", "expected_book_version": book["book_version"], "record": map[string]any{"owner": book["owner"], "stage": book["stage"], "details": book["details"], "sessions": sessions}})
	closed := h.write(a.id, a.key+"-end", "turn_patch", map[string]any{"turn_id": a.turn, "turn": map[string]any{"ended_at": answer["ended_at"], "response": answer["final_answer"]}})["turn"].(map[string]any)
	if closed["session_seq"] != answer["seq"] || closed["response"] != answer["final_answer"] || closed["ended_at"] != answer["ended_at"] {
		h.t.Fatalf("collected result mutated: %v / %v", closed, answer)
	}
}

func (h resultLanes) verify(a resultAssignment, final map[string]any) {
	h.t.Helper()
	state := h.task(a.id)
	criteria := state["task"].(map[string]any)["completion_criteria"]
	if criteria != reportCriteria || final["final_answer"] != "Observed monitor instruction: "+a.prompt {
		h.t.Fatalf("result for %v did not meet %v: %v", a.turn, criteria, final)
	}
	book := h.monitor("task_book_get", map[string]any{"task_id": a.id})
	details := book["details"].(map[string]any)
	details["criteria_met"], details["remaining"] = true, []string{}
	h.monitor("task_book_put", map[string]any{"task_id": a.id, "request_id": a.key + "-verify", "expected_book_version": book["book_version"],
		"record": map[string]any{"stage": book["stage"], "owner": book["owner"], "sessions": book["sessions"], "details": details,
			"completion_check": map[string]any{"result_turn_id": a.turn, "completion_criteria": criteria, "evidence": fmt.Sprintf("Ticket %s returned the exact assigned instruction: %s", final["ticket"], a.prompt)}}})
}

func checkResultDecisions(t *testing.T, ctx context.Context, h resultLanes) {
	t.Helper()
	for _, path := range []string{"reject", "free-text", "actionless", "accept"} {
		id := "e2e-result-" + path
		h.monitor("task_put", h.putArgs(id, id+"-create", "planned", 0))
		assignment := h.intend(id, nil, "Verify the handover report for "+id)
		final := h.collect(ctx, assignment, h.ask(assignment))
		h.monitor("task_put", h.putArgs(id, id+"-run", "running", h.task(id)["task"].(map[string]any)["version"]))
		question := assignment.turn
		h.write(id, id+"-show", "turn_patch", map[string]any{"turn_id": question, "turn": map[string]any{"response": final["final_answer"]}})
		const accept = "I accept this handover report."
		const reject = "Please investigate the handover further."
		const note = "Please keep the handover report."
		h.write(id, id+"-review", "task_review_open", map[string]any{"turn_id": question,
			"review": map[string]any{"target": fmt.Sprintf("%s/turn/%.0f", id, question), "scope": reportCriteria, "basis": final["final_answer"],
				"route": "Submit your answer on the task detail page.", "question": "Do you accept the handover report?",
				"choices": []map[string]string{{"label": "Accept report", "request_text": accept, "action": "accept"}, {"label": "Investigate further", "request_text": reject, "action": "reject"}, {"label": "Keep report", "request_text": note}}},
		})
		if h.task(id)["task"].(map[string]any)["status"] != "review" {
			t.Fatalf("%s: result was not offered for review", path)
		}
		h.close(assignment, final)
		before := h.task(id)
		request := map[string]any{"id": id + "-reply", "text": accept, "author": "e2e-user"}
		if path != "free-text" {
			request["choice_turn_id"] = question
		}
		if path == "reject" {
			request["text"] = reject
		} else if path == "actionless" {
			request["text"] = note
		}
		response, raw := doAs(t, "", http.MethodPost, "/api/v1/sessions/"+h.session+"/work/tasks/"+id+"/requests", request)
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("%s: submit = %d: %s", path, response.StatusCode, raw)
		}
		record := h.task(id)
		task := record["task"].(map[string]any)
		reply := record["latest_turn"].(map[string]any)
		if task["status"] != "planned" || reply["request"] != request["text"] || reply["id"] == question || record["turns_total"].(float64) != before["turns_total"].(float64)+1 || task["version"].(float64) != before["task"].(map[string]any)["version"].(float64)+1 {
			t.Fatalf("%s: submission did not create a planned receipt: %v", path, record)
		}
		response, raw = doAs(t, "", http.MethodPost, "/api/v1/sessions/"+h.session+"/work/tasks/"+id+"/requests", request)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s: replay = %d: %s", path, response.StatusCode, raw)
		}
		replayed := h.task(id)
		if replayed["latest_turn"].(map[string]any)["id"] != reply["id"] || replayed["task"].(map[string]any)["version"] != task["version"] || replayed["turn_version"] != record["turn_version"] || replayed["turns_total"] != record["turns_total"] {
			t.Fatalf("%s: replay changed the receipt: %v", path, replayed)
		}
		complete := func(key string) map[string]any {
			state := h.task(id)
			return map[string]any{"task_id": id, "request_id": id + key, "expected_version": state["task"].(map[string]any)["version"], "expected_book_version": state["book_version"],
				"outcome": map[string]any{"accepted": true, "accepted_turn_id": reply["id"], "accepted_request": request["text"], "evidence": final["final_answer"], "completion_criteria": reportCriteria}}
		}
		reason := "no decision"
		switch path {
		case "reject":
			reason = "reject"
		case "accept":
			reason = "no ended_at"
		}
		h.refuse("task_review_complete", complete("-early"), reason)
		if !reflect.DeepEqual(replayed, h.task(id)) {
			t.Fatalf("%s: premature completion changed receipt", path)
		}
		follow := h.intend(id, reply["id"], "Verify the submitted request: "+request["text"].(string))
		verified := h.collect(ctx, follow, h.ask(follow))
		resumed := h.write(id, id+"-taken", "task_review_resume", map[string]any{"outcome": map[string]any{"remaining": "record the verified follow-up", "evidence": verified["final_answer"]}})
		if resumed["task"].(map[string]any)["status"] != "running" {
			t.Fatalf("intake: %v", resumed)
		}
		h.close(follow, verified)
		if path == "accept" {
			h.refuse("task_review_complete", complete("-unchecked"), "criteria_met")
			h.verify(assignment, final)
			h.monitor("task_review_complete", complete("-complete"))
			if h.task(id)["task"].(map[string]any)["status"] != "completed" {
				t.Fatal("accepted report did not complete")
			}
		} else {
			beforeRefusal := h.task(id)
			h.refuse("task_review_complete", complete("-declined"), reason)
			if !reflect.DeepEqual(h.task(id), beforeRefusal) {
				t.Fatalf("%s: refusal changed the collected follow-up", path)
			}
		}
	}
}
