package main

import (
	"encoding/json"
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
			var items any
			for _, entry := range list.Result.(map[string]any)["tools"].([]any) {
				tool := entry.(map[string]any)
				name := tool["name"].(string)
				key, ok := owners[name]
				if !ok {
					continue
				}
				owner := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)[key].(map[string]any)
				choices := owner["properties"].(map[string]any)["choices"].(map[string]any)
				if items != nil && !reflect.DeepEqual(items, choices["items"]) {
					t.Fatalf("%s advertises different choices", name)
				}
				items = choices["items"]
				delete(owners, name)
			}
			if len(owners) != 0 {
				t.Fatalf("missing tools: %v", owners)
			}
			item := items.(map[string]any)
			action := item["properties"].(map[string]any)["action"].(map[string]any)
			if action["type"] != "string" || !reflect.DeepEqual(action["enum"], []any{"accept", "reject", "cancel"}) ||
				item["additionalProperties"] != false || !reflect.DeepEqual(item["required"], []any{"label", "request_text"}) {
				t.Fatalf("published choice: %v", item)
			}
			// 어느 주체가 이 배열을 쓰는지(turn 쓰기는 지우기만)의 정본은 workChoicesSchemaDescribed다.
			newWorkTask(t, db, "choices", "create", map[string]any{"status": "planned"})
			args := map[string]any{"task_id": "choices", "request_id": "offer", "turn": map[string]any{"question": "Which report action?",
				"choices": []any{map[string]any{"label": "Read the report", "request_text": "Explain the report"}}}}
			fillWorkCASArgs(t, db, "turn_append", args)
			got, rpcErr := laneTool(t, db, caller, "turn_append", args)
			if rpcErr != "" || got["code"] != "invalid_argument" {
				t.Fatalf("turn_append with a question = %v %s, want invalid_argument", got, rpcErr)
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
