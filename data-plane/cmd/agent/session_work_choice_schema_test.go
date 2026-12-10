package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestAdvertisedDecisionChoices(t *testing.T) {
	for name, lane := range map[string]string{"single": "", "monitor": laneMonitor} {
		t.Run(name, func(t *testing.T) {
			db, _, _ := newLaneTestDB(t)
			caller := laneCaller(lane, "choice-writer")
			handler := managerWorkDBLaneHandler(db, caller)
			list := managerWorkDBCall(t, handler, "tools/list", map[string]any{})
			owners := map[string]string{"turn_append": "turn", "turn_patch": "turn", taskReviewOpenTool: "review"}
			var schema any
			for _, entry := range list.Result.(map[string]any)["tools"].([]any) {
				tool := entry.(map[string]any)
				name := tool["name"].(string)
				key, ok := owners[name]
				if !ok {
					continue
				}
				owner := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)[key].(map[string]any)
				choices := owner["properties"].(map[string]any)["choices"]
				if schema != nil && !reflect.DeepEqual(schema, choices) {
					t.Fatalf("%s advertises different choices", name)
				}
				schema = choices
				delete(owners, name)
			}
			if len(owners) != 0 {
				t.Fatalf("missing tools: %v", owners)
			}
			item := schema.(map[string]any)["items"].(map[string]any)
			action := item["properties"].(map[string]any)["action"].(map[string]any)
			if action["type"] != "string" || !reflect.DeepEqual(action["enum"], []any{"accept", "reject", "cancel", "correct"}) ||
				item["additionalProperties"] != false || !reflect.DeepEqual(item["required"], []any{"label", "request_text"}) {
				t.Fatalf("published choice: %v", item)
			}
			newWorkTask(t, db, "choices", "create", map[string]any{"status": "planned"})
			call := func(name string, args map[string]any) map[string]any {
				t.Helper()
				fillWorkCASArgs(t, db, name, args)
				got, rpcErr := laneTool(t, db, caller, name, args)
				if rpcErr != "" || got["error"] != nil {
					t.Fatalf("%s: %v %s", name, got, rpcErr)
				}
				return got
			}
			draft := map[string]any{"label": "Read the report", "request_text": "Explain the report"}
			correct := map[string]any{"label": "Correct the report", "request_text": "Revise section two", "action": "correct"}
			choices := []any{draft, correct}
			turn := call("turn_append", map[string]any{"task_id": "choices", "request_id": "offer", "turn": map[string]any{"question": "Which report action?", "choices": choices}})["turn"].(map[string]any)
			if !reflect.DeepEqual(turn["choices"], choices) {
				t.Fatalf("append: %v", turn)
			}
			choices = []any{correct, draft}
			patched := call("turn_patch", map[string]any{"task_id": "choices", "turn_id": turn["id"], "request_id": "revise", "turn": map[string]any{"choices": choices}})["turn"].(map[string]any)
			get := call("task_get", map[string]any{"id": "choices"})["latest_turn"].(map[string]any)
			page := call("turn_list", map[string]any{"task_id": "choices"})["turns"].([]any)
			for _, row := range []map[string]any{patched, get, page[0].(map[string]any)} {
				if !reflect.DeepEqual(row["choices"], choices) {
					t.Fatalf("readback: %v", row)
				}
			}
		})
	}
}

func TestChoiceWireDistinguishesOmission(t *testing.T) {
	for _, raw := range []string{`null`, `""`, `false`, `"complete"`} {
		if err := validateChoiceActions(json.RawMessage(`{"choices":[{"action":` + raw + `}]}`)); err == nil {
			t.Errorf("accepted action %s", raw)
		}
	}
}

func TestPublishCorrectionAfterCompletion(t *testing.T) {
	for _, when := range []string{"current", "amended-before-submit", "amended-after-submit"} {
		t.Run(when, func(t *testing.T) { exerciseCompletedCorrection(t, when) })
	}
}

func exerciseCompletedCorrection(t *testing.T, when string) {
	t.Helper()
	db, _ := newTestManagerWorkDB(t)
	const id = "finished-report"
	newWorkTask(t, db, id, "create", nil)
	answer := claimAndDispatch(t, db, id)
	mustWork(t, db, "task_put", terminalTaskPut(t, db, id, "start", workStatusRunning))
	get := func() map[string]any { return mustWork(t, db, "task_get", map[string]any{"id": id}) }
	result := int64(get()["latest_turn"].(map[string]any)["id"].(float64))
	draft := map[string]any{"label": "Explain report", "request_text": "Explain the report"}
	correction := map[string]any{"label": "Correct report", "request_text": "Correct the omitted section", "action": "correct"}
	patch := func(key string, choices ...any) map[string]any {
		return map[string]any{"task_id": id, "turn_id": result, "request_id": key, "turn": map[string]any{"question": "What does the report need?", "choices": choices}}
	}
	mustWork(t, db, "turn_patch", patch("draft", draft))
	closeCollected(t, db, id, result, answer)
	// The combined server advertises the verifier's book field. Exercise it
	// whenever published, including on a runner with both support changes.
	book := mustWork(t, db, taskBookGetTool, map[string]any{"task_id": id})
	record := map[string]any{"stage": "verification", "owner": "fixture", "sessions": book["sessions"], "details": map[string]any{"criteria_met": true, "remaining": []any{}}}
	for _, tool := range taskBookToolDefinitions() {
		if tool["name"] == taskBookPutTool {
			props := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)["record"].(map[string]any)["properties"].(map[string]any)
			if props["completion_check"] != nil {
				record["completion_check"] = map[string]any{"result_turn_id": result, "completion_criteria": get()["task"].(map[string]any)["completion_criteria"], "evidence": "Checked the completed report."}
			}
		}
	}
	mustWork(t, db, taskBookPutTool, map[string]any{"task_id": id, "request_id": "verify", "expected_book_version": book["book_version"], "record": record})
	mustWork(t, db, "task_put", terminalTaskPut(t, db, id, "finish", workStatusCompleted))
	before := get()
	wantWorkCode(t, db, "turn_patch", patch("overwrite", correction), "conflict")
	ambiguous := map[string]any{"label": "Correct", "request_text": draft["request_text"], "action": "correct"}
	wantWorkCode(t, db, "turn_patch", patch("same-text", draft, ambiguous), "invalid_argument")
	if !reflect.DeepEqual(before, get()) {
		t.Fatal("refused replacement changed the record")
	}
	mustWork(t, db, "turn_patch", patch("extend", draft, correction))
	if taskStatusOf(t, db, id) != workStatusCompleted {
		t.Fatal("publishing a correction changed status")
	}
	amend := func() {
		args := terminalTaskPut(t, db, id, "amend-title", workStatusCompleted)
		args["task"].(map[string]any)["title"] = "Updated report title"
		mustWork(t, db, "task_put", args)
	}
	submit := func() int {
		return submitRequest(t, workViewHandler(t, db), "pick", id, correction["request_text"].(string), &result)
	}
	if when == "amended-before-submit" {
		amend()
		before := get()
		if status := submit(); status != http.StatusConflict || !reflect.DeepEqual(before, get()) {
			t.Fatalf("stale submission: HTTP %d", status)
		}
		return
	}
	if status := submit(); status != http.StatusCreated {
		t.Fatalf("submit: %d", status)
	}
	if when == "amended-after-submit" {
		amend()
	}
	receipt := latestRequestTurn(t, db, id)
	tv, bv := taskGuardsOf(t, db, id)
	review := repoApproval()
	review["target"] = workResultTarget(id, result)
	open := map[string]any{"task_id": id, "turn_id": receipt, "expected_version": taskVersionOf(t, db, id), "expected_book_version": bv, "expected_turn_version": tv, "request_id": "revisit", "review": review}
	if when == "amended-after-submit" {
		before := get()
		wantWorkCode(t, db, taskReviewOpenTool, open, "stale_choice")
		if !reflect.DeepEqual(before, get()) {
			t.Fatal("stale receipt changed the task")
		}
		return
	}
	mustWork(t, db, taskReviewOpenTool, open)
	if taskStatusOf(t, db, id) != workStatusReview {
		t.Fatal("submitted correction did not reopen its completed result")
	}
}
