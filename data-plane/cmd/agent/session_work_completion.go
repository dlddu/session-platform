package main

import (
	"context"
	"database/sql"
	"strings"
)

// The verifier's latest judgement on a task, one row per task: which collected
// result it read, the task's completion criteria it quoted, and what it
// checked. The criteria are compared with the task's own when the check is
// written; nothing keeps an older copy of them.
const workCompletionCheckDDL = `
CREATE TABLE IF NOT EXISTS sp_work_completion_check (
 task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, criteria TEXT NOT NULL, evidence TEXT NOT NULL
);`

// This optional part of a book write is the verifier's judgement after reading
// a particular collected result. It does not grant permission to close a review.
type workCompletionCheck struct {
	ResultTurnID int64  `json:"result_turn_id"`
	Criteria     string `json:"completion_criteria"`
	Evidence     string `json:"evidence"`
}

func noRemainingWork(details map[string]any) bool {
	met, _ := details["criteria_met"].(bool)
	remaining, ok := details["remaining"].([]any)
	return met && ok && len(remaining) == 0
}

func recordCompletionCheck(ctx context.Context, tx *sql.Tx, a workArgs) error {
	check := a.Legacy.CompletionCheck
	if check == nil {
		if !noRemainingWork(a.Legacy.Details) {
			_, err := tx.ExecContext(ctx, "DELETE FROM sp_work_completion_check WHERE task_id=?", a.TaskID)
			return err
		}
		return nil
	}
	if check.ResultTurnID < 1 || strings.TrimSpace(check.Criteria) == "" || strings.TrimSpace(check.Evidence) == "" || len(check.Evidence) > workReviewTextMax || !noRemainingWork(a.Legacy.Details) {
		return workFail("conflict", "record the result turn, the task's completion criteria, verification evidence, criteria_met=true and remaining=[]")
	}
	if err := requireCollectedResult(ctx, tx, a.TaskID, check.ResultTurnID, true); err != nil {
		return err
	}
	latest, err := currentResultTurn(ctx, tx, a.TaskID, 0)
	if err != nil {
		return err
	}
	receipt, _, found, err := latestRequestTurnOf(ctx, tx, a.TaskID)
	if err != nil {
		return err
	}
	if found && receipt > latest {
		return workFail("conflict", "finish the latest submitted request before verifying")
	}
	if latest != check.ResultTurnID {
		accepted, err := terminalDecisionResult(ctx, tx, a.TaskID, workDecisionAccept)
		if err != nil {
			return err
		}
		if accepted != check.ResultTurnID {
			return workFail("conflict", "verification is for a different result")
		}
	}
	var criteria sql.NullString
	if err := tx.QueryRowContext(ctx, "SELECT completion_criteria FROM sp_work_tasks WHERE id=?", a.TaskID).Scan(&criteria); err != nil {
		return err
	}
	if !criteria.Valid || criteria.String != check.Criteria {
		return workFail("conflict", "completion_criteria must quote this task's completion criteria verbatim — read the task again")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_completion_check(task_id,result_turn_id,criteria,evidence) VALUES (?,?,?,?)
	 ON CONFLICT(task_id) DO UPDATE SET result_turn_id=excluded.result_turn_id,criteria=excluded.criteria,evidence=excluded.evidence`,
		a.TaskID, check.ResultTurnID, check.Criteria, check.Evidence)
	return err
}
