package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// workAssignment is one dispatched turn as the platform reads it: which task
// and turn, the claim that holds it, the instruction that went out, and the
// key and target it went out under. A worker's receipt is indexed by exactly
// these, so a receipt is never read for work it was not given.
type workAssignment struct {
	TaskID, SessionID, Instruction, ClaimToken, OperationKey, OperationTarget string
	TurnID, Version                                                           int64
}

func workResultTarget(taskID string, turnID int64) string {
	return fmt.Sprintf("%s/turn/%d", taskID, turnID)
}

func (s *managerWorkDB) captureLaneAssignment(ctx context.Context, taskID string, turnID int64, key, prompt string) (*workAssignment, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	var assignment workAssignment
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT t.task_id,t.id,k.version,coalesce(k.session_id,''),t.instruction,c.claim_token,a.operation_key,a.operation_target
		FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id JOIN sp_work_turn_claim c ON c.turn_id=t.id
		JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE t.task_id=? AND t.id=? AND t.ended_at IS NULL
		AND t.id=(SELECT max(id) FROM sp_work_turns WHERE task_id=t.task_id)
		AND t.instruction=? AND a.operation_key=? AND a.operation_target=? AND a.dispatch_state='intended'`,
			taskID, turnID, prompt, key, s.monitorLane.writeURL).Scan(&assignment.TaskID, &assignment.TurnID, &assignment.Version,
			&assignment.SessionID, &assignment.Instruction, &assignment.ClaimToken, &assignment.OperationKey, &assignment.OperationTarget)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("conflict", "no current intended assignment matches this handover")
	}
	return &assignment, err
}

// currentResultTurn is the task's latest result turn other than except: the
// newest turn that was dispatched to a worker, or a request the parent closed
// with its own reply. It has to be collected to count.
func currentResultTurn(ctx context.Context, tx *sql.Tx, taskID string, except int64) (int64, error) {
	var result int64
	err := tx.QueryRowContext(ctx, `SELECT t.id FROM sp_work_turns t WHERE t.task_id=? AND t.id<>?
		AND (EXISTS(SELECT 1 FROM sp_work_turn_admin a WHERE a.turn_id=t.id)
		OR (t.request IS NOT NULL AND t.ended_at IS NOT NULL AND t.explanation IS NOT NULL
		AND t.session_seq IS NULL AND t.response IS NULL))
		ORDER BY t.id DESC LIMIT 1`, taskID, except).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, workFail("conflict", "this task has no collected result")
	}
	if err != nil {
		return 0, err
	}
	return result, requireCollectedResult(ctx, tx, taskID, result, true)
}

// terminalDecisionResult is the result turn the person's latest request
// decided on with action, read from the decision recorded when they picked it.
func terminalDecisionResult(ctx context.Context, tx *sql.Tx, taskID, action string) (int64, error) {
	receipt, _, found, err := latestRequestTurnOf(ctx, tx, taskID)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, workFail("conflict", "no submitted terminal decision")
	}
	decision, found, err := decisionOfTurn(ctx, tx, receipt)
	if err != nil {
		return 0, err
	}
	if !found || decision.Action != action {
		return 0, workFail("conflict", "the latest request does not carry the required "+action+" decision")
	}
	result, err := currentResultTurn(ctx, tx, taskID, receipt)
	if err != nil {
		return 0, err
	}
	if decision.ChoiceTurnID != result || result >= receipt || (decision.Target != "" && decision.Target != workResultTarget(taskID, result)) {
		return 0, workFail("conflict", "the submitted choice is not about this task's latest result")
	}
	return result, nil
}
