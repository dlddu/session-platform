package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const workObservationDDL = `
CREATE TABLE IF NOT EXISTS sp_work_observed_turn (
  turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, session_id TEXT,
  instruction TEXT, claim_token TEXT, operation_key TEXT, operation_target TEXT,
  ticket TEXT NOT NULL, session_seq INTEGER, final_text TEXT, ended_at TEXT,
  UNIQUE(operation_target,ticket)
);
CREATE TABLE IF NOT EXISTS sp_work_completed_result (
  task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, task_version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_decided_result (
  receipt_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, result_turn_id INTEGER NOT NULL,
  result_ticket TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_direct_receipt ON sp_work_observed_turn(ticket)
 WHERE operation_target IS NULL;
CREATE TABLE IF NOT EXISTS sp_work_decided_basis (
 receipt_id INTEGER PRIMARY KEY, request_text TEXT NOT NULL, criteria TEXT
);
CREATE TABLE IF NOT EXISTS sp_work_result_offer (
 result_turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, result_ticket TEXT NOT NULL,
 choices TEXT NOT NULL, criteria TEXT
);`

type workAssignment struct {
	TaskID, SessionID, Instruction, ClaimToken, OperationKey, OperationTarget string
	TurnID, Version                                                           int64
}

func workResultTarget(taskID string, turnID int64) string {
	return fmt.Sprintf("%s/turn/%d", taskID, turnID)
}

func checkObservedPatch(ctx context.Context, tx *sql.Tx, a workArgs) error {
	if a.Turn.cleared("ended_at") || a.Turn.cleared("started_at") {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_result_check SET evidence=NULL WHERE task_id=? AND turn_id=?", a.TaskID, *a.TurnID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sp_work_decided_basis WHERE receipt_id IN
 (SELECT receipt_id FROM sp_work_decided_result WHERE task_id=? AND (receipt_id=? OR result_turn_id=?))`, a.TaskID, *a.TurnID, *a.TurnID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sp_work_decided_result WHERE task_id=? AND (receipt_id=? OR result_turn_id=?)`, a.TaskID, *a.TurnID, *a.TurnID); err != nil {
			return err
		}
	}
	if !a.Turn.named("session_seq") && a.Turn.Response == nil && a.Turn.EndedAt == nil {
		return nil
	}
	var seq sql.NullInt64
	var final, end sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT session_seq,final_text,ended_at FROM sp_work_observed_turn WHERE task_id=? AND turn_id=?`, a.TaskID, *a.TurnID).Scan(&seq, &final, &end)
	if errors.Is(err, sql.ErrNoRows) {
		if a.Turn.EndedAt != nil {
			var worker bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=? AND dispatch_state='dispatched')`, *a.TurnID).Scan(&worker); err != nil {
				return err
			}
			if worker {
				return workFail("conflict", "no observed worker final and end for this dispatched turn")
			}
		}
		return nil
	}
	if err != nil {
		return err
	}
	if a.Turn.named("session_seq") && (a.Turn.SessionSeq == nil || !seq.Valid || *a.Turn.SessionSeq != seq.Int64) {
		return workFail("conflict", "session_seq does not match the observed ticket")
	}
	if a.Turn.Response != nil && (!final.Valid || *a.Turn.Response != final.String) {
		return workFail("conflict", "response is not the worker's final_answer")
	}
	if a.Turn.EndedAt != nil {
		if err := requireObservedEnd(ctx, tx, a.TaskID, *a.TurnID); err != nil {
			return err
		}
		turn, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
		if err != nil {
			return err
		}
		for _, choice := range turn.Choices {
			if choice.Action == workDecisionAccept || choice.Action == workDecisionCancel || choice.Action == workDecisionCorrect {
				return rememberResultOffer(ctx, tx, a.TaskID, *a.TurnID)
			}
		}
	}
	return nil
}

func requireNoOutstandingAssignment(ctx context.Context, tx *sql.Tx, taskID string) error {
	var outstanding bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
	WHERE t.task_id=? AND t.ended_at IS NULL)`, taskID).Scan(&outstanding)
	if err == nil && outstanding {
		return workFail("conflict", "a dispatched assignment still lacks its end")
	}
	return err
}

func observeDirectWorkAnswer(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, answer turnTicketAnswer) error {
	if answer.Ticket == "" || answer.State != turnTicketDone || answer.Status != "ok" || answer.EndedAt == "" || strings.TrimSpace(answer.Response) == "" {
		return workFail("conflict", "no final answer on the parent's observed ticket")
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO sp_work_observed_turn(turn_id,task_id,session_id,ticket,final_text,ended_at)
	SELECT t.id,t.task_id,k.session_id,?,?,? FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
	WHERE t.task_id=? AND t.id=? AND t.session_seq IS NULL AND t.response IS NULL
	AND NOT EXISTS(SELECT 1 FROM sp_work_turn_admin a WHERE a.turn_id=t.id)
	ON CONFLICT(turn_id) DO UPDATE SET ticket=excluded.ticket WHERE sp_work_observed_turn.operation_target IS NULL
	AND sp_work_observed_turn.ticket=excluded.ticket AND sp_work_observed_turn.final_text=excluded.final_text AND sp_work_observed_turn.ended_at=excluded.ended_at`,
		answer.Ticket, answer.Response, answer.EndedAt, taskID, turnID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return workFail("conflict", "the direct answer belongs to another turn")
	}
	return err
}

func observeWorkIntake(ctx context.Context, tx *sql.Tx, assignment workAssignment, answer turnTicketAnswer) error {
	if answer.Seq < 1 || answer.Ticket == "" || (answer.State != turnTicketRunning && answer.State != turnTicketDone) {
		return workFail("conflict", "the worker has not taken this ticket")
	}
	var final, end any
	if answer.State == turnTicketDone && answer.Status == "ok" && strings.TrimSpace(answer.Response) != "" && answer.EndedAt != "" {
		final, end = answer.Response, answer.EndedAt
		var replay bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_observed_turn
        WHERE task_id=? AND turn_id=? AND coalesce(session_id,'')=? AND claim_token=? AND operation_key=?
        AND operation_target=? AND instruction=? AND ticket=? AND session_seq=? AND final_text=? AND ended_at=?)`,
			assignment.TaskID, assignment.TurnID, assignment.SessionID, assignment.ClaimToken, assignment.OperationKey, assignment.OperationTarget,
			assignment.Instruction, answer.Ticket, answer.Seq, final, end).Scan(&replay)
		if err != nil || replay {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO sp_work_observed_turn
		(turn_id,task_id,session_id,instruction,claim_token,operation_key,operation_target,ticket,session_seq,final_text,ended_at)
		SELECT t.id,t.task_id,k.session_id,t.instruction,c.claim_token,a.operation_key,a.operation_target,?,?,?,?
		FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
		JOIN sp_work_turn_claim c ON c.turn_id=t.id JOIN sp_work_turn_admin a ON a.turn_id=t.id
		WHERE t.id=? AND t.task_id=? AND coalesce(k.session_id,'')=? AND t.instruction=?
		AND c.claim_token=? AND a.operation_key=? AND a.operation_target=? AND t.ended_at IS NULL
		AND (k.version=? OR EXISTS(SELECT 1 FROM sp_work_observed_turn WHERE turn_id=t.id AND ticket=?))
		ON CONFLICT(turn_id) DO UPDATE SET final_text=excluded.final_text, ended_at=excluded.ended_at
		WHERE sp_work_observed_turn.ticket=excluded.ticket AND sp_work_observed_turn.session_seq=excluded.session_seq
		AND sp_work_observed_turn.operation_key=excluded.operation_key AND sp_work_observed_turn.operation_target=excluded.operation_target
		AND sp_work_observed_turn.claim_token=excluded.claim_token AND sp_work_observed_turn.instruction=excluded.instruction
		AND (sp_work_observed_turn.ended_at IS NULL OR
		(sp_work_observed_turn.ended_at=excluded.ended_at AND sp_work_observed_turn.final_text=excluded.final_text))`,
		answer.Ticket, answer.Seq, final, end, assignment.TurnID, assignment.TaskID, assignment.SessionID, assignment.Instruction,
		assignment.ClaimToken, assignment.OperationKey, assignment.OperationTarget, assignment.Version, answer.Ticket)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count != 1 {
		return workFail("conflict", "the collected ticket does not belong to the current assignment")
	}
	return err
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

const currentWorkObservation = ` FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
	JOIN sp_work_observed_turn o ON o.turn_id=t.id AND o.task_id=t.task_id AND o.session_id IS k.session_id
	LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
	WHERE t.task_id=? AND t.id=? AND
	((o.operation_target IS NOT NULL AND a.dispatch_state='dispatched' AND a.operation_target=o.operation_target
	AND a.operation_key=o.operation_key AND c.claim_token=o.claim_token AND o.instruction=t.instruction
	AND o.session_seq=t.session_seq AND t.session_seq>0)
	OR (o.operation_target IS NULL AND a.turn_id IS NULL AND o.session_seq IS NULL AND t.session_seq IS NULL))`

func requireObservedEnd(ctx context.Context, tx *sql.Tx, taskID string, turnID int64) error {
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return err
	}
	proof := observedWorkAnswer{taskID: taskID, turnID: turnID}
	err = tx.QueryRowContext(ctx, "SELECT coalesce(o.operation_target,''),coalesce(o.session_seq,0),o.final_text"+currentWorkObservation+
		" AND o.ended_at=t.ended_at AND o.final_text IS NOT NULL", taskID, turnID).Scan(&proof.workerTarget, &proof.finalSeq, &proof.text)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	proof.endSeq = proof.finalSeq
	proof.parentAuthored = proof.workerTarget == ""
	if err != nil || !matchesObservedWorkAnswer(turn, proof.workerTarget, proof) {
		return workFail("conflict", "the observed final and end do not match this result turn")
	}
	return nil
}

func bindSubmittedResult(ctx context.Context, tx *sql.Tx, taskID string, receipt, offered int64, words string) error {
	turn, err := loadWorkTurn(ctx, tx, taskID, offered)
	if err != nil {
		return err
	}
	count := 0
	for _, choice := range turn.Choices {
		if choice.RequestText == words {
			count++
		}
	}
	if count != 1 {
		return workFail("stale_choice", "the submitted text must identify exactly one offered choice")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_decided_result(receipt_id,task_id,result_turn_id,result_ticket)
		SELECT ?,t.task_id,t.id,o.ticket`+currentWorkObservation+`
		AND t.ended_at=o.ended_at AND length(trim(o.final_text))>0
		AND ((o.operation_target IS NOT NULL AND t.response=o.final_text) OR
		(o.operation_target IS NULL AND t.response IS NULL AND t.explanation=o.final_text))
		AND EXISTS(SELECT 1 FROM sp_work_result_offer f WHERE f.result_turn_id=t.id AND f.task_id=t.task_id
		AND f.result_ticket=o.ticket AND f.choices=t.choices AND f.criteria IS k.completion_criteria)
		AND EXISTS(SELECT 1 FROM sp_work_request_decision d WHERE d.turn_id=? AND d.choice_turn_id=t.id)`,
		receipt, taskID, offered, receipt)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_decided_basis(receipt_id,request_text,criteria)
	SELECT d.receipt_id,?,k.completion_criteria FROM sp_work_decided_result d JOIN sp_work_tasks k ON k.id=d.task_id WHERE d.receipt_id=?`, words, receipt)
	return err
}

func rememberResultOffer(ctx context.Context, tx *sql.Tx, taskID string, result int64) error {
	written, err := tx.ExecContext(ctx, `INSERT INTO sp_work_result_offer(result_turn_id,task_id,result_ticket,choices,criteria)
	SELECT t.id,t.task_id,o.ticket,t.choices,k.completion_criteria`+currentWorkObservation+`
	AND o.ended_at IS NOT NULL AND length(trim(o.final_text))>0 AND
	((o.operation_target IS NOT NULL AND o.final_text=t.response) OR
	(o.operation_target IS NULL AND t.response IS NULL AND o.final_text=t.explanation))
	ON CONFLICT(result_turn_id) DO UPDATE SET result_ticket=excluded.result_ticket
	WHERE sp_work_result_offer.result_ticket=excluded.result_ticket AND sp_work_result_offer.choices=excluded.choices
	AND sp_work_result_offer.criteria IS excluded.criteria`, taskID, result)
	if err != nil {
		return err
	}
	count, err := written.RowsAffected()
	if err == nil && count != 1 {
		return workFail("conflict", "offer the verified final on its own result turn before asking for a terminal decision")
	}
	return err
}

func currentResultTurn(ctx context.Context, tx *sql.Tx, taskID string, except int64) (int64, error) {
	var result int64
	err := tx.QueryRowContext(ctx, `SELECT t.id FROM sp_work_turns t WHERE t.task_id=? AND t.id<>?
		AND (EXISTS(SELECT 1 FROM sp_work_turn_admin a WHERE a.turn_id=t.id)
		OR EXISTS(SELECT 1 FROM sp_work_observed_turn o WHERE o.turn_id=t.id))
		ORDER BY t.id DESC LIMIT 1`, taskID, except).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, workFail("conflict", "this task has no observed result")
	}
	if err != nil {
		return 0, err
	}
	return result, requireObservedEnd(ctx, tx, taskID, result)
}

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
	var bound int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sp_work_decided_result d JOIN sp_work_observed_turn o
	ON d.result_turn_id=o.turn_id AND d.result_ticket=o.ticket
	JOIN sp_work_decided_basis b ON b.receipt_id=d.receipt_id
	JOIN sp_work_turns t ON t.id=d.receipt_id AND t.request=b.request_text
	JOIN sp_work_tasks k ON k.id=d.task_id AND k.completion_criteria IS b.criteria
	WHERE d.receipt_id=? AND d.task_id=? AND d.result_turn_id=?`,
		receipt, taskID, result).Scan(&bound); err != nil {
		return 0, err
	}
	if bound != 1 {
		return 0, workFail("conflict", "no verified result was bound when the request was received")
	}
	if action == workDecisionCorrect {
		var matches int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sp_work_completed_result WHERE task_id=? AND result_turn_id=?`, taskID, result).Scan(&matches); err != nil {
			return 0, err
		}
		if matches != 1 {
			return 0, workFail("conflict", "the correction is not about the completed result")
		}
	}
	return result, nil
}

func rememberCompletedResult(ctx context.Context, tx *sql.Tx, taskID string, result, version int64) error {
	if err := requireCompletionCheck(ctx, tx, taskID, result); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO sp_work_completed_result(task_id,result_turn_id,task_version) VALUES(?,?,?)
	ON CONFLICT(task_id) DO UPDATE SET result_turn_id=excluded.result_turn_id,task_version=excluded.task_version`, taskID, result, version)
	return err
}
