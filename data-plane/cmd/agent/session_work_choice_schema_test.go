package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAdvertisedDecisionChoices(t *testing.T) {
	for _, lane := range []string{"", laneMonitor} {
		t.Run(lane, func(t *testing.T) {
			db, _, _ := newLaneTestDB(t)
			caller := laneCaller(lane, "choice-writer")
			handler := sessionDBLaneHandler(db, caller)
			list := sessionDBCall(t, handler, "tools/list", map[string]any{})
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
