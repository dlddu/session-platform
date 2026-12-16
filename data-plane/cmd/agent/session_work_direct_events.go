// A collected acceptance is the subscription. Only the platform reads the
// matching remote ticket while the parent conversation is between turns.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const directEventDDL = `
CREATE TABLE IF NOT EXISTS sp_work_direct_source (
 turn_id INTEGER PRIMARY KEY, binding TEXT NOT NULL, lane TEXT NOT NULL, lookup_key TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_direct_event (
 task_id TEXT NOT NULL, generation INTEGER NOT NULL, turn_id INTEGER NOT NULL,
 result_turn INTEGER NOT NULL, user_turn INTEGER NOT NULL,
 kind TEXT NOT NULL, detail TEXT NOT NULL, delivery TEXT NOT NULL DEFAULT '', settled INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(task_id,generation,turn_id,kind,detail)
);`

type directReceipt struct {
	Task       string `json:"task_id"`
	Generation int64  `json:"generation"`
	Turn       int64  `json:"turn_id"`
	Worker     string `json:"worker"`
	Ticket     string `json:"ticket"`
	Seq        int    `json:"seq"`
}

const directReceiptQuery = `SELECT d.task_id,d.generation,t.id,k.session_id,a.ticket,t.session_seq
 FROM sp_work_direct d JOIN sp_work_tasks k ON k.id=d.task_id
 JOIN sp_work_turns t ON t.task_id=d.task_id JOIN sp_work_turn_admin a ON a.turn_id=t.id
 WHERE d.state='held' AND k.status IN ('planned','running','review') AND t.ended_at IS NULL
 AND a.operation_target IN (k.session_id,'session/'||k.session_id) AND a.ticket IS NOT NULL AND t.session_seq>0
 AND NOT EXISTS (SELECT 1 FROM sp_work_direct_event e WHERE e.task_id=d.task_id AND e.generation=d.generation AND e.turn_id=t.id AND e.kind='worker_end')`

func directReceipts(ctx context.Context, tx *sql.Tx) ([]directReceipt, error) {
	rows, err := tx.QueryContext(ctx, directReceiptQuery+" ORDER BY t.id")
	if err != nil {
		return nil, err
	}
	return scanDirectReceipts(rows)
}
func scanDirectReceipts(rows *sql.Rows) ([]directReceipt, error) {
	defer rows.Close()
	waits := []directReceipt{}
	for rows.Next() {
		var w directReceipt
		if err := rows.Scan(&w.Task, &w.Generation, &w.Turn, &w.Worker, &w.Ticket, &w.Seq); err != nil {
			return nil, err
		}
		waits = append(waits, w)
	}
	return waits, rows.Err()
}

var errDirectReceiptUnavailable = errors.New("session gateway cannot provide this worker ticket")

func readDirectTicket(ctx context.Context, endpoint string, w directReceipt) (turnTicketAnswer, error) {
	ctx, cancel := context.WithTimeout(ctx, agentLoopbackCall)
	defer cancel()
	// A ticket-only read needs no scrollback. The agent clamps this offset
	// to its actual end and still returns the named turn.
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "session_read", "arguments": map[string]any{"id": w.Worker, "ticket": w.Ticket, "offset": requestSafeInt}}})
	if err != nil {
		return turnTicketAnswer{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return turnTicketAnswer{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return turnTicketAnswer{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return turnTicketAnswer{}, fmt.Errorf("worker read HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return turnTicketAnswer{}, err
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = lastSSEData(raw)
	}
	var rpc struct{ Result json.RawMessage }
	var page workerToolPage
	if err := json.Unmarshal(raw, &rpc); err != nil {
		return turnTicketAnswer{}, err
	}
	var status struct{ IsError bool }
	if json.Unmarshal(rpc.Result, &status) == nil && status.IsError {
		return turnTicketAnswer{}, errDirectReceiptUnavailable
	}
	if !decodeToolResult(codexStreamItem{Status: json.RawMessage(`"completed"`), Result: rpc.Result}, &page) || page.Session.ID != w.Worker || page.Turn == nil || page.Turn.Ticket != w.Ticket {
		return turnTicketAnswer{}, errors.New("worker read did not return the named receipt")
	}
	return *page.Turn, nil
}

func insertDirectEvent(ctx context.Context, tx *sql.Tx, task string, generation, turn int64, kind, detail string) error {
	resultTurn := turn
	userTurn, _, _, err := latestRequestTurnOf(ctx, tx, task)
	if err != nil {
		return err
	}
	switch kind {
	case "review_answer":
		userTurn = turn
		err = tx.QueryRowContext(ctx, "SELECT coalesce(max(turn_id),0) FROM sp_work_review_subject WHERE task_id=? AND closed_at IS NULL", task).Scan(&resultTurn)
	case "review_reply_collected":
		userTurn = turn
		err = tx.QueryRowContext(ctx, "SELECT result_turn FROM sp_work_direct_event WHERE task_id=? AND generation=? AND turn_id=? AND kind='review_answer'", task, generation, turn).Scan(&resultTurn)
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO sp_work_direct_event(task_id,generation,turn_id,kind,detail,result_turn,user_turn) VALUES(?,?,?,?,?,?,?)`, task, generation, turn, kind, detail, resultTurn, userTurn)
	return err
}

func observeDirect(ctx context.Context, tx *sql.Tx, w directReceipt, answer turnTicketAnswer) error {
	if answer.Ticket != w.Ticket {
		return nil
	}
	// Re-read after the remote call. Release/reclaim, a new worker, a closed
	// turn, or an earlier terminal observation invalidates this observation.
	var current directReceipt
	err := tx.QueryRowContext(ctx, directReceiptQuery+" AND t.id=?", w.Turn).Scan(&current.Task, &current.Generation, &current.Turn, &current.Worker, &current.Ticket, &current.Seq)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if current != w {
		return nil
	}
	switch answer.State {
	case "gateway_refused":
		return insertDirectEvent(ctx, tx, w.Task, w.Generation, w.Turn, "receipt_unavailable", "session_read refused")
	case turnTicketUnknownRun, turnTicketExpired, turnTicketAbsent:
		return insertDirectEvent(ctx, tx, w.Task, w.Generation, w.Turn, "worker_end", answer.State)
	case turnTicketRunning:
		if answer.Seq != w.Seq {
			return nil
		}
		pending, err := json.Marshal(answer.PendingApprovalIDs)
		if err != nil {
			return err
		}
		if len(answer.PendingApprovalIDs) == 0 {
			pending = []byte("[]")
		}
		// Steering may outlast an approval. Drop its undelivered notice when
		// the worker no longer reports that call on this ticket.
		if _, err := tx.ExecContext(ctx, `UPDATE sp_work_direct_event SET settled=1
          WHERE task_id=? AND generation=? AND turn_id=? AND kind='approval' AND settled=0 AND delivery=''
          AND detail NOT IN (SELECT value FROM json_each(?))`, w.Task, w.Generation, w.Turn, string(pending)); err != nil {
			return err
		}
		for _, id := range answer.PendingApprovalIDs {
			if id != "" {
				if err := insertDirectEvent(ctx, tx, w.Task, w.Generation, w.Turn, "approval", id); err != nil {
					return err
				}
			}
		}
	case turnTicketDone:
		if answer.Seq != w.Seq || answer.EndedAt == "" {
			return nil
		}
		if _, _, ok := workerFinal(&answer); ok {
			var a workAssignment
			a.TaskID, a.TurnID = w.Task, w.Turn
			err := tx.QueryRowContext(ctx, `SELECT t.instruction,c.claim_token,a.operation_key,a.operation_target FROM sp_work_turns t JOIN sp_work_turn_claim c ON c.turn_id=t.id JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE t.id=?`, w.Turn).Scan(&a.Instruction, &a.ClaimToken, &a.OperationKey, &a.OperationTarget)
			if err != nil {
				return err
			}
			if _, err := recordWorkerResult(ctx, tx, a, w.Ticket, w.Seq, &answer, false, workClock()); err != nil {
				return err
			}
		}
		return insertDirectEvent(ctx, tx, w.Task, w.Generation, w.Turn, "worker_end", answer.Status)
	}
	return nil
}

func (s *managerWorkDB) directCycle(ctx context.Context, endpoint string) error {
	// A dormant watcher must not create a slot DB or migrate unrelated records.
	if _, err := os.Stat(s.path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	db, err := s.handle(ctx)
	if err != nil {
		return err
	}
	var present bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='sp_work_direct')").Scan(&present); err != nil || !present {
		return err
	}
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_direct WHERE state='held')").Scan(&present); err != nil || !present {
		return err
	}
	if err := s.registerDirectReceipts(ctx, db); err != nil {
		return err
	}
	var waits []directReceipt
	if err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, directReceiptQuery+" AND a.worker_ended_at IS NOT NULL AND t.response IS NOT NULL")
		if err != nil {
			return err
		}
		saved, err := scanDirectReceipts(rows)
		if err != nil {
			return err
		}
		for _, w := range saved {
			if err := insertDirectEvent(ctx, tx, w.Task, w.Generation, w.Turn, "worker_end", "ok"); err != nil {
				return err
			}
		}
		waits, err = directReceipts(ctx, tx)
		return err
	}); err != nil {
		return err
	}
	for _, w := range waits {
		answer, err := readDirectTicket(ctx, endpoint, w)
		if err != nil {
			if errors.Is(err, errDirectReceiptUnavailable) {
				if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
					return observeDirect(ctx, tx, w, turnTicketAnswer{Ticket: w.Ticket, State: "gateway_refused"})
				}); err != nil {
					return err
				}
			} else {
				s.logger.Warn("direct worker receipt unavailable", "task", w.Task, "turn", w.Turn, "err", err)
			}
			continue
		}
		if err = s.workTx(ctx, db, func(tx *sql.Tx) error { return observeDirect(ctx, tx, w, answer) }); err != nil {
			return err
		}
	}
	settleErr := s.settleDirect(ctx, db)
	return errors.Join(settleErr, s.deliverDirect(ctx, db))
}

func (s *managerWorkDB) deliverDirect(ctx context.Context, db *sql.DB) error {
	// Serialize dispatch with handoff. A lost HTTP response repeats the same
	// event key at the receiving queue, which returns its original receipt.
	return s.workTx(ctx, db, func(tx *sql.Tx) error {
		var task, kind, detail, selection, worker, ticket string
		var generation, turn, seq, resultTurn, userTurn int64
		err := tx.QueryRowContext(ctx, `SELECT e.task_id,e.generation,e.turn_id,e.kind,e.detail,d.selection_id,
 e.result_turn,e.user_turn,coalesce(a.operation_target,''),coalesce(a.ticket,''),coalesce(result.session_seq,0)
 FROM sp_work_direct_event e JOIN sp_work_direct d USING(task_id,generation) JOIN sp_work_tasks k ON k.id=e.task_id
 JOIN sp_work_turns t ON t.id=e.turn_id LEFT JOIN sp_work_turns result ON result.id=e.result_turn LEFT JOIN sp_work_turn_admin a ON a.turn_id=result.id
 WHERE d.state='held' AND k.status IN ('planned','running','review') AND e.delivery='' AND e.settled=0 AND (t.ended_at IS NULL OR e.kind='review_reply_collected')
 AND (e.kind!='approval' OR NOT EXISTS (SELECT 1 FROM sp_work_direct_event z WHERE z.task_id=e.task_id AND z.turn_id=e.turn_id AND z.generation=e.generation AND z.kind='worker_end'))
 ORDER BY e.rowid LIMIT 1`).Scan(&task, &generation, &turn, &kind, &detail, &selection, &resultTurn, &userTurn, &worker, &ticket, &seq)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		key := receiptDigest(task, generation, turn, kind, detail)
		prompt := fmt.Sprintf("session-platform direct event %s: task_id=%s selection_id=%s generation=%d turn_id=%d result_turn_id=%d submitted_turn_id=%d worker=%q ticket=%q seq=%d kind=%s detail=%q. Re-read the selection, task, turn and latest user input. Continue only if still held and this event still applies. Preserve existing dispatch and human approval.", key, task, selection, generation, turn, resultTurn, userTurn, strings.TrimPrefix(worker, "session/"), ticket, seq, kind, detail)
		receipt, err := s.parentAgent.writeDirect(ctx, key, prompt)
		if errors.Is(err, errDirectParentBusy) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE sp_work_direct_event SET delivery=? WHERE task_id=? AND generation=? AND turn_id=? AND kind=? AND detail=?`, receipt, task, generation, turn, kind, detail)
		return err
	})
}

func (s *managerWorkDB) runDirectEvents(ctx context.Context, endpoint string) {
	timer := time.NewTicker(5 * time.Second)
	defer timer.Stop()
	for {
		if err := s.directCycle(ctx, endpoint); err != nil {
			s.logger.Warn("direct worker reconciliation", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-s.directChanged:
		}
	}
}

// A queue receipt acknowledges admission. Keep it outstanding until the
// receiving runner ends, so a restored manager can recover a lost queue.
func (s *managerWorkDB) settleDirect(ctx context.Context, db *sql.DB) error {
	var id, turn, version, generation int64
	var receipt, kind, task string
	err := db.QueryRowContext(ctx, `SELECT e.rowid,e.delivery,e.kind,e.task_id,e.generation,e.turn_id,k.version
 FROM sp_work_direct_event e JOIN sp_work_direct d USING(task_id,generation) JOIN sp_work_tasks k ON k.id=e.task_id
 WHERE d.state='held' AND e.delivery!='' AND e.settled=0 ORDER BY e.rowid LIMIT 1`).Scan(&id, &receipt, &kind, &task, &generation, &turn, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	state, err := s.parentAgent.turnState(ctx, laneParent, receipt)
	if err != nil {
		return err
	}
	if state == turnTicketRunning || state == turnTicketQueued {
		return nil
	}
	if state != turnTicketDone {
		_, err = db.ExecContext(ctx, "UPDATE sp_work_direct_event SET delivery='' WHERE rowid=? AND delivery=?", id, receipt)
		return err
	}
	var reply turnTicketAnswer
	if kind == "review_answer" {
		reply, _ = s.readParentReply(ctx, task, turn, version)
	}
	return s.workTx(ctx, db, func(tx *sql.Tx) error {
		hold, err := directOf(ctx, tx, task)
		if err != nil {
			return err
		}
		if hold == nil || hold.State != directStateHeld || hold.Generation != generation {
			return nil
		}
		if reply.Ticket == receipt {
			current, _, err := workTaskVersionOf(ctx, tx, task)
			if err != nil {
				return err
			}
			if current == version {
				if _, err := recordParentReply(ctx, tx, task, turn, reply, workClock()); err != nil {
					return err
				}
				if err := insertDirectEvent(ctx, tx, task, generation, turn, "review_reply_collected", receipt); err != nil {
					return err
				}
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE sp_work_direct_event SET settled=1 WHERE rowid=? AND delivery=?", id, receipt)
		return err
	})
}

// The runner indexes an acceptance under the token it observed at dispatch.
// Keep that read-only lookup when a claim rotates or moves to another lane.
func sourceBinding(a workAssignment) string {
	return receiptDigest(a.TaskID, a.TurnID, a.OperationKey, a.OperationTarget, a.Instruction)
}
func rememberDirectSources(ctx context.Context, tx *sql.Tx, task, lane string) error {
	rows, err := tx.QueryContext(ctx, `SELECT t.id,t.instruction,c.claim_token,a.operation_key,a.operation_target
 FROM sp_work_turns t JOIN sp_work_turn_claim c ON c.turn_id=t.id JOIN sp_work_turn_admin a ON a.turn_id=t.id
 WHERE t.task_id=? AND t.ended_at IS NULL AND t.instruction IS NOT NULL AND a.ticket IS NULL`, task)
	if err != nil {
		return err
	}
	var sources []workAssignment
	for rows.Next() {
		a := workAssignment{TaskID: task}
		if err := rows.Scan(&a.TurnID, &a.Instruction, &a.ClaimToken, &a.OperationKey, &a.OperationTarget); err != nil {
			rows.Close()
			return err
		}
		sources = append(sources, a)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, a := range sources {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_direct_source(turn_id,binding,lane,lookup_key) VALUES(?,?,?,?)
  ON CONFLICT(turn_id) DO UPDATE SET binding=excluded.binding,lane=excluded.lane,lookup_key=excluded.lookup_key
  WHERE sp_work_direct_source.binding!=excluded.binding`, a.TurnID, sourceBinding(a), lane, assignmentKey(a)); err != nil {
			return err
		}
	}
	return nil
}

// session_write may have returned before its result reached the runner's
// receipt index. Reconcile the recorded intent without sending a second write.
func (s *managerWorkDB) registerDirectReceipts(ctx context.Context, db *sql.DB) error {
	var pending []directReceipt
	err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT d.task_id,d.generation,t.id,k.session_id
  FROM sp_work_direct d JOIN sp_work_tasks k ON k.id=d.task_id JOIN sp_work_turns t ON t.task_id=d.task_id
  JOIN sp_work_turn_admin a ON a.turn_id=t.id JOIN sp_work_turn_claim c ON c.turn_id=t.id
  WHERE d.state='held' AND k.status IN ('planned','running','review') AND t.ended_at IS NULL AND a.ticket IS NULL
  AND a.operation_target IN (k.session_id,'session/'||k.session_id)`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var w directReceipt
			if err := rows.Scan(&w.Task, &w.Generation, &w.Turn, &w.Worker); err != nil {
				return err
			}
			pending = append(pending, w)
		}
		return rows.Err()
	})
	if err != nil {
		return err
	}
	for _, w := range pending {
		raw, err := json.Marshal(map[string]any{"task_id": w.Task, "turn_id": w.Turn})
		if err != nil {
			return err
		}
		proofCtx := s.readCollectEvidence(ctx, workCaller{lane: laneParent}, raw)
		evidence, _ := proofCtx.Value(collectEvidenceKey{}).(collectEvidence)
		if evidence.worker == nil {
			continue
		}
		err = s.workTx(ctx, db, func(tx *sql.Tx) error {
			hold, err := heldDirect(ctx, tx)
			if err != nil {
				return err
			}
			if hold == nil || hold.TaskID != w.Task || hold.Generation != w.Generation {
				return nil
			}
			_, err = collectWorkTurn(proofCtx, tx, workArgs{TaskID: w.Task, TurnID: &w.Turn}, workClock())
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}
