//go:build e2e

// 검증 시나리오: agent-auth-pool.md#시나리오 13
package e2e_test

import (
	"context"
	"net/http"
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

func checkResultDecisions(t *testing.T, ctx context.Context, cs kubernetes.Interface, cfg *rest.Config, pod, url, sessionID string) {
	t.Helper()
	call := func(name string, args map[string]any) map[string]any {
		return laneCall(t, ctx, cs, cfg, pod, url, name, args)
	}
	for _, path := range []string{"reject", "free-text", "actionless", "accept"} {
		id := "e2e-result-" + path
		get := func() map[string]any { return call("task_get", map[string]any{"id": id}) }
		const criteria = "observe the staged rollout request on the monitor lane"
		call("task_put", map[string]any{
			"id": id, "request_id": id + "-create", "expected_version": 0,
			"task": map[string]any{"session_id": sessionID, "title": "handover report", "description": criteria, "completion_criteria": criteria, "status": "planned"},
		})
		record := get()
		question := call("turn_append", map[string]any{
			"task_id": id, "request_id": id + "-report", "expected_version": record["task"].(map[string]any)["version"], "expected_turn_version": record["turn_version"],
			"turn": map[string]any{"explanation": "The monitor lane received: " + lanePairRequest},
		})["turn"].(map[string]any)["id"]
		record = get()
		const accept = "I accept this handover report."
		const reject = "Please investigate the handover further."
		const note = "Please keep the handover report."
		call("task_review_open", map[string]any{
			"task_id": id, "request_id": id + "-open", "turn_id": question, "expected_version": record["task"].(map[string]any)["version"],
			"expected_turn_version": record["turn_version"], "expected_book_version": record["book_version"],
			"review": map[string]any{"target": "handover report", "scope": criteria, "basis": "The monitor lane shows the submitted request.",
				"route": "Submit your answer on the task detail page.", "question": "Do you accept the handover report?",
				"choices": []map[string]string{{"label": "Accept report", "request_text": accept, "action": "accept"}, {"label": "Investigate further", "request_text": reject, "action": "reject"}, {"label": "Keep report", "request_text": note}}},
		})
		record = get()
		if record["task"].(map[string]any)["status"] != "review" {
			t.Fatalf("%s: result was not offered for review", path)
		}
		call("turn_patch", map[string]any{
			"task_id": id, "turn_id": question, "request_id": id + "-end-report", "expected_version": record["task"].(map[string]any)["version"],
			"expected_turn_version": record["turn_version"], "turn": map[string]any{"ended_at": time.Now().UTC().Format(time.RFC3339Nano)},
		})
		request := map[string]any{"id": id + "-reply", "text": accept, "author": "e2e-user"}
		if path != "free-text" {
			request["choice_turn_id"] = question
		}
		if path == "reject" {
			request["text"] = reject
		} else if path == "actionless" {
			request["text"] = note
		}
		response, raw := doAs(t, "", http.MethodPost, "/api/v1/sessions/"+sessionID+"/work/tasks/"+id+"/requests", request)
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("%s: submit = %d: %s", path, response.StatusCode, raw)
		}
		record = get()
		task := record["task"].(map[string]any)
		reply := record["latest_turn"].(map[string]any)
		if task["status"] != "planned" || reply["request"] != request["text"] || reply["id"] == question {
			t.Fatalf("%s: submission did not create a planned receipt: %v", path, record)
		}
		response, raw = doAs(t, "", http.MethodPost, "/api/v1/sessions/"+sessionID+"/work/tasks/"+id+"/requests", request)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s: replay = %d: %s", path, response.StatusCode, raw)
		}
		replayed := get()
		if replayed["latest_turn"].(map[string]any)["id"] != reply["id"] || replayed["task"].(map[string]any)["version"] != task["version"] || replayed["turn_version"] != record["turn_version"] {
			t.Fatalf("%s: replay changed the receipt: %v", path, replayed)
		}
		call("turn_patch", map[string]any{
			"task_id": id, "turn_id": reply["id"], "request_id": id + "-close", "expected_version": task["version"], "expected_turn_version": record["turn_version"],
			"turn": map[string]any{"ended_at": time.Now().UTC().Format(time.RFC3339Nano)},
		})
		record = get()
		complete := map[string]any{
			"task_id": id, "request_id": id + "-complete", "expected_version": task["version"], "expected_book_version": record["book_version"],
			"outcome": map[string]any{"accepted": true, "accepted_turn_id": reply["id"], "accepted_request": request["text"], "evidence": "Reply to the handover report", "completion_criteria": criteria},
		}
		if path == "accept" {
			call("task_review_complete", complete)
			if status := get()["task"].(map[string]any)["status"]; status != "completed" {
				t.Fatalf("accepted report status = %v", status)
			}
		} else {
			reason := "no decision"
			if path == "reject" {
				reason = "reject"
			}
			requireTransitionConflict(t, ctx, cs, cfg, pod, url, "task_review_complete", complete, reason)
			after := get()["task"].(map[string]any)
			if after["status"] != "planned" || after["version"] != task["version"] {
				t.Fatalf("%s: refusal changed task: %v", path, after)
			}
		}
	}
}
