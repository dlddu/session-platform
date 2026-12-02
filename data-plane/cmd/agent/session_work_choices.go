package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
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

// Extend the unconsumed offer on the completed result. Existing choices retain
// their indices and meanings. A subsequent submission still has to bind its
// own receipt to this ticket, criterion and selected choice.
func publishCompletedCorrection(ctx context.Context, tx *sql.Tx, task workTask, before, after workTurn) error {
	if slices.Equal(before.Choices, after.Choices) || !slices.ContainsFunc(after.Choices, func(c workChoice) bool { return c.Action == workDecisionCorrect }) {
		return nil
	}
	if after.Question == nil || strings.TrimSpace(*after.Question) == "" || len(after.Choices) <= len(before.Choices) ||
		!slices.Equal(before.Choices, after.Choices[:len(before.Choices)]) {
		return workFail("conflict", "append a correction to the existing choices on the completed result")
	}
	texts := make(map[string]bool, len(after.Choices))
	for _, c := range before.Choices {
		texts[c.RequestText] = true
	}
	for _, c := range after.Choices[len(before.Choices):] {
		if texts[c.RequestText] {
			return workFail("invalid_argument", "new choices on the completed result need distinct request_text")
		}
		texts[c.RequestText] = true
		if c.Action != "" && c.Action != workDecisionCorrect {
			return workFail("conflict", "a new terminal choice on a completed result must request correction")
		}
	}
	if err := requireObservedEnd(ctx, tx, task.ID, after.ID); err != nil {
		return err
	}
	update, err := tx.ExecContext(ctx, `UPDATE sp_work_result_offer SET choices=?
	WHERE task_id=? AND result_turn_id=? AND choices=? AND criteria IS ?
	AND result_ticket=(SELECT ticket FROM sp_work_observed_turn WHERE task_id=? AND turn_id=?)
	AND EXISTS(SELECT 1 FROM sp_work_completed_result WHERE task_id=? AND result_turn_id=? AND task_version=?)
	AND NOT EXISTS(SELECT 1 FROM sp_work_turns WHERE task_id=? AND id>?)
	AND NOT EXISTS(SELECT 1 FROM sp_work_request_decision WHERE choice_turn_id=?)`,
		encodeWorkChoices(after.Choices), task.ID, after.ID, encodeWorkChoices(before.Choices), task.CompletionCriteria,
		task.ID, after.ID, task.ID, after.ID, task.Version, task.ID, after.ID, after.ID)
	if err != nil {
		return err
	}
	count, err := update.RowsAffected()
	if err == nil && count != 1 {
		return workFail("conflict", "publish the correction on the current, unconsumed completed result at its recorded version")
	}
	return err
}

// A correction draft and the receipt made from it both refer to the version
// that produced the completed result. A fresh CAS on the subsequent review
// write alone cannot tell whether the person's choice was about that version.
func checkCompletedChoiceVersion(ctx context.Context, tx *sql.Tx, task workTask, result int64) error {
	var current bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_completed_result
		WHERE task_id=? AND result_turn_id=? AND task_version=?)`, task.ID, result, task.Version).Scan(&current)
	if err == nil && !current {
		return workFail("stale_choice", "the correction is for a different completed result or task version")
	}
	return err
}
