package main

import (
	"context"
	"database/sql"
	"strings"
)

// The criterion belongs to the assignment the platform observed. A later edit
// of the task cannot change the question that result was collected to answer.
const workCompletionDDL = `
CREATE TABLE IF NOT EXISTS sp_work_result_check (
 turn_id INTEGER PRIMARY KEY REFERENCES sp_work_observed_turn(turn_id) ON DELETE CASCADE,
 task_id TEXT NOT NULL, ticket TEXT NOT NULL, criteria TEXT, evidence TEXT
);
CREATE TABLE IF NOT EXISTS sp_work_check_source (
 result_turn_id INTEGER PRIMARY KEY REFERENCES sp_work_result_check(turn_id) ON DELETE CASCADE,
 source_turn_id INTEGER NOT NULL, source_ticket TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sp_work_result_check_task ON sp_work_result_check(task_id,turn_id);
CREATE TRIGGER IF NOT EXISTS sp_work_capture_result_criteria AFTER INSERT ON sp_work_observed_turn
BEGIN
 INSERT INTO sp_work_result_check(turn_id,task_id,ticket,criteria)
 SELECT NEW.turn_id,NEW.task_id,NEW.ticket,completion_criteria FROM sp_work_tasks WHERE id=NEW.task_id;
END;`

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
			_, err := tx.ExecContext(ctx, "UPDATE sp_work_result_check SET evidence=NULL WHERE task_id=? AND evidence IS NOT NULL", a.TaskID)
			return err
		}
		return nil
	}
	if check.ResultTurnID < 1 || strings.TrimSpace(check.Criteria) == "" || strings.TrimSpace(check.Evidence) == "" || len(check.Evidence) > workReviewTextMax || !noRemainingWork(a.Legacy.Details) {
		return workFail("conflict", "record the result turn, original criterion, verification evidence, criteria_met=true and remaining=[]")
	}
	if err := requireObservedEnd(ctx, tx, a.TaskID, check.ResultTurnID); err != nil {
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
	// An offered v4 result already has its original criterion and ticket on
	// record. Use that basis if its observation predates the capture trigger.
	if _, err = tx.ExecContext(ctx, `INSERT INTO sp_work_result_check(turn_id,task_id,ticket,criteria)
 SELECT result_turn_id,task_id,result_ticket,criteria FROM sp_work_result_offer
 WHERE result_turn_id=? AND task_id=? ON CONFLICT(turn_id) DO NOTHING`, check.ResultTurnID, a.TaskID); err != nil {
		return err
	}
	changes, err := tx.ExecContext(ctx, `UPDATE sp_work_result_check SET evidence=? WHERE task_id=? AND turn_id=? AND criteria=?
 AND criteria=(SELECT completion_criteria FROM sp_work_tasks WHERE id=?) AND ticket=(SELECT ticket FROM sp_work_observed_turn WHERE turn_id=?)`,
		check.Evidence, a.TaskID, check.ResultTurnID, check.Criteria, a.TaskID, check.ResultTurnID)
	if err != nil {
		return err
	}
	n, err := changes.RowsAffected()
	if err == nil && n != 1 {
		return workFail("conflict", "verification must match the criterion recorded when this result was observed")
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_check_source(result_turn_id,source_turn_id,source_ticket)
 SELECT ?,turn_id,ticket FROM sp_work_observed_turn WHERE task_id=? AND turn_id=?
 ON CONFLICT(result_turn_id) DO UPDATE SET source_turn_id=excluded.source_turn_id,source_ticket=excluded.source_ticket`, check.ResultTurnID, a.TaskID, latest)
	return err
}

func requireCompletionCheck(ctx context.Context, tx *sql.Tx, id string, result int64) error {
	details, err := readReviewDetails(ctx, tx, id)
	if err != nil {
		return err
	}
	if !noRemainingWork(details) {
		return workFail("conflict", "the ledger needs criteria_met=true and an empty remaining array")
	}
	source, err := currentResultTurn(ctx, tx, id, 0)
	if err != nil {
		return err
	}
	var checked, pending bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_result_check c JOIN sp_work_observed_turn o
 ON o.turn_id=c.turn_id AND o.task_id=c.task_id AND o.ticket=c.ticket JOIN sp_work_tasks k ON k.id=c.task_id
 JOIN sp_work_check_source w ON w.result_turn_id=c.turn_id
 JOIN sp_work_observed_turn src ON src.task_id=c.task_id AND src.turn_id=w.source_turn_id AND src.ticket=w.source_ticket
 WHERE w.source_turn_id=? AND c.task_id=? AND c.turn_id=? AND c.criteria=k.completion_criteria AND c.evidence IS NOT NULL),
 EXISTS(SELECT 1 FROM sp_work_turns WHERE task_id=? AND ended_at IS NULL AND
 (request IS NOT NULL OR question IS NOT NULL OR instruction IS NOT NULL))`, source, id, result, id).Scan(&checked, &pending)
	if err != nil {
		return err
	}
	if pending {
		return workFail("conflict", "a request, assignment or question is still open")
	}
	if !checked {
		return workFail("conflict", "record a completion_check on this verified result before completing")
	}
	return nil
}
