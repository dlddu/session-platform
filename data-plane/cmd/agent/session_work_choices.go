package main

import (
	"encoding/json"
	"fmt"
)

func workChoicesSchema() map[string]any {
	return map[string]any{
		"type": "array", "maxItems": workChoiceMax,
		"items": map[string]any{
			"type": "object", "additionalProperties": false, "required": []string{"label", "request_text"},
			"properties": map[string]any{
				"label":        map[string]any{"type": "string", "description": fmt.Sprintf("Button text (up to %d bytes).", workChoiceLabelMax)},
				"request_text": map[string]any{"type": "string", "description": fmt.Sprintf("Draft placed in the request box (up to %d bytes).", workChoiceTextMax)},
				"action":       map[string]any{"type": "string", "enum": workDecisions, "description": "Optional decision recorded when this choice is submitted. Omit for a draft without a terminal decision."},
			},
		},
	}
}

// Check presence on the input wire: an omitted action is a valid legacy draft,
// while null and the empty string are not members of the published enum.
func validateChoiceActions(raw json.RawMessage) error {
	var input struct {
		Choices []struct{ Action json.RawMessage }
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return err
	}
	for _, choice := range input.Choices {
		if choice.Action == nil {
			continue
		}
		var action string
		if json.Unmarshal(choice.Action, &action) != nil || !containsString(workDecisions, action) {
			return workFail("invalid_argument", "unsupported choice action")
		}
	}
	return nil
}

// workChoicesSchemaDescribed is the same array with a note on where it may be
// written. Turn writes carry it only to clear; task_review_open is the writer.
func workChoicesSchemaDescribed(note string) map[string]any {
	schema := workChoicesSchema()
	schema["description"] = note
	return schema
}
