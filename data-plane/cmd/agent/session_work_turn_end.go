// Telling the monitor lane that a worker's turn it dispatched has ended
// (AC-N27). The result loop (session_work_send.go) already learns of the end,
// and nothing said so: the next step waited for the monitor's standing round.
//
// Nothing about this is stored. What is owed is an open turn whose worker has
// ended, read off the records each pass, so a notice that was lost or a restart
// is made good from there. What is kept in memory is only what this process was
// told. A restart can repeat one notice per open turn; the prompt says what to
// do with a turn that is already settled.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// turnEndWindow bounds what a restart picks up again. An older open turn is the
// standing round's.
const turnEndWindow = 24 * time.Hour

// How a worker's turn ended, beyond the worker's own status words (ok, error,
// canceled, timeout).
const (
	turnEndEmpty   = "empty"
	turnEndUnknown = "unknown"
	turnEndLost    = "lost"
)

// turnEnds is touched by the result loop only.
type turnEnds struct {
	// gone is the receipts the worker no longer answers for. The records have
	// no place for that, so it is only here.
	gone map[int64]goneTurn
	told map[int64]*toldTurnEnd
}

type goneTurn struct{ ticket, outcome string }

type toldTurnEnd struct {
	// of is the ticket and the kind of end this is about. A turn sent again
	// under a new ticket, or one that came back and ended, is told again.
	of string
	// receipt is the lane's ticket for the prompt, until its turn is over.
	receipt string
	read    bool
}

func (e *turnEnds) lost(sent sentTurn, outcome string) {
	if e.gone == nil {
		e.gone = map[int64]goneTurn{}
	}
	e.gone[sent.TurnID] = goneTurn{sent.Ticket, outcome}
}

// turnGone reads the answers that say no result will come.
func turnGone(state string) (string, bool) {
	switch state {
	case turnKeyNotStarted:
		return turnKeyNotStarted, true
	case turnTicketAbsent, turnTicketUnknownRun, turnTicketExpired:
		return turnEndLost, true
	}
	return "", false
}

type endedTurn struct {
	sentTurn
	ended, answered bool
	// monitors says the task is the monitor's to move now: not in review, not
	// finished, and not held by the parent.
	monitors bool
}

const endedTurnQuery = `SELECT t.task_id,t.id,coalesce(t.instruction,''),coalesce(c.claim_token,''),a.operation_key,a.operation_target,
 coalesce(a.turn_key,''),a.ticket,t.session_seq,a.worker_ended_at IS NOT NULL,t.response IS NOT NULL,
 k.status IN ('planned','running') AND NOT EXISTS (SELECT 1 FROM sp_work_direct d WHERE d.task_id=t.task_id AND d.state='` + directStateHeld + `')
 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id JOIN sp_work_turn_admin a ON a.turn_id=t.id
 LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
 WHERE t.ended_at IS NULL AND a.ticket IS NOT NULL AND t.session_seq IS NOT NULL AND a.operation_target!=?
 AND julianday(coalesce(a.worker_ended_at,a.dispatched_at))>=julianday(?)`

func scanEndedTurn(row interface{ Scan(...any) error }) (endedTurn, error) {
	var one endedTurn
	err := row.Scan(&one.TaskID, &one.TurnID, &one.Instruction, &one.ClaimToken, &one.OperationKey, &one.OperationTarget,
		&one.Key, &one.Ticket, &one.Seq, &one.ended, &one.answered, &one.monitors)
	one.SessionID = workerOf(one.OperationTarget)
	return one, err
}

// tellTurnEnds is one pass over the open turns whose worker has ended. A lane
// that is busy keeps the prompt in its own queue.
func (s *managerWorkDB) tellTurnEnds(ctx context.Context, db *sql.DB, now time.Time) error {
	if !s.hasMonitorLane() {
		return nil
	}
	if ready, err := monitorTurnTablesReady(ctx, db); err != nil || !ready {
		return err
	}
	since := workNow(now.Add(-turnEndWindow))
	open, err := s.endedTurns(ctx, db, since)
	if err != nil {
		return err
	}
	waiting := make(map[int64]bool, len(open))
	for _, turn := range open {
		waiting[turn.TurnID] = true
		s.tellTurnEnd(ctx, db, turn, since)
	}
	for id := range s.turnEnds.told {
		if !waiting[id] {
			delete(s.turnEnds.told, id)
		}
	}
	for id := range s.turnEnds.gone {
		if !waiting[id] {
			delete(s.turnEnds.gone, id)
		}
	}
	return nil
}

func (s *managerWorkDB) endedTurns(ctx context.Context, db *sql.DB, since string) ([]endedTurn, error) {
	rows, err := db.QueryContext(ctx, endedTurnQuery+" ORDER BY t.id", s.monitorLane.writeURL, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var open []endedTurn
	for rows.Next() {
		one, err := scanEndedTurn(rows)
		if err != nil {
			return nil, err
		}
		open = append(open, one)
	}
	return open, rows.Err()
}

func (s *managerWorkDB) tellTurnEnd(ctx context.Context, db *sql.DB, turn endedTurn, since string) {
	of, outcome := turn.Ticket+" ended", ""
	if !turn.ended {
		gone, ok := s.turnEnds.gone[turn.TurnID]
		if !ok || gone.ticket != turn.Ticket {
			return
		}
		of, outcome = turn.Ticket+" "+gone.outcome, gone.outcome
	}
	if s.turnEnds.told == nil {
		s.turnEnds.told = map[int64]*toldTurnEnd{}
	}
	one := s.turnEnds.told[turn.TurnID]
	if one == nil || one.of != of {
		one = &toldTurnEnd{of: of}
		s.turnEnds.told[turn.TurnID] = one
	}
	if one.receipt != "" {
		state, err := s.monitorLane.answer(ctx, one.receipt)
		if err != nil {
			return
		}
		switch state["state"] {
		case turnTicketDone, turnTicketExpired:
			one.receipt, one.read = "", true
		case turnTicketUnknownRun, turnTicketAbsent:
			one.receipt = ""
		default:
			return
		}
	}
	// No schedule is how a monitor the person stopped looks, and a wake would
	// start it again. The notice stays owed until monitoring is back on.
	if one.read || !turn.monitors || s.monitorOn == nil || !s.monitorOn() {
		return
	}
	if outcome == "" {
		outcome = s.turnEndOutcome(ctx, turn)
	}
	// The pass read the records before its network calls.
	still, err := scanEndedTurn(db.QueryRowContext(ctx, endedTurnQuery+" AND t.id=?", s.monitorLane.writeURL, since, turn.TurnID))
	if err != nil || still != turn {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			s.logger.Warn("read a turn again before its end notice", "turn", turn.TurnID, "err", err)
		}
		return
	}
	receipt, err := s.monitorLane.ask(ctx, turnEndPrompt(turn.sentTurn, outcome))
	if err != nil {
		s.logger.Info("the monitor lane did not take a turn end notice; it is sent again",
			"task", turn.TaskID, "turn", turn.TurnID, "err", err)
		return
	}
	one.receipt = receipt
	s.logger.Info("told the monitor lane that a worker's turn ended",
		"task", turn.TaskID, "turn", turn.TurnID, "worker", turn.SessionID, "ticket", turn.Ticket, "seq", turn.Seq,
		"outcome", outcome, "receipt", receipt)
}

// turnEndOutcome asks the worker how a turn that left no answer ended, because
// the records keep only when.
func (s *managerWorkDB) turnEndOutcome(ctx context.Context, turn endedTurn) string {
	if turn.answered {
		return "ok"
	}
	answer, err := s.readWorkerTurn(ctx, turn.sentTurn)
	switch {
	case err != nil || answer.State != turnTicketDone || answer.Status == "":
		return turnEndUnknown
	case answer.Status == "ok":
		return turnEndEmpty
	}
	return answer.Status
}

// readWorkerTurn asks by the key when the turn has one, and by the worker's
// ticket when it went out with session_write.
func (s *managerWorkDB) readWorkerTurn(ctx context.Context, sent sentTurn) (turnTicketAnswer, error) {
	if sent.Key != "" {
		return s.readSentTurn(ctx, sent)
	}
	return readDirectTicket(ctx, s.workerEndpoint, directReceipt{Worker: sent.SessionID, Ticket: sent.Ticket, Seq: sent.Seq})
}

// monitorTurnTablesReady leaves a slot nobody has called yet for its first
// caller to open, like openSentTurns.
func monitorTurnTablesReady(ctx context.Context, db *sql.DB) (bool, error) {
	var ready bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pragma_table_info('sp_work_turn_admin') WHERE name='turn_key')
	 AND (SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('sp_work_direct','sp_work_turn_claim'))=2`).Scan(&ready)
	return ready, err
}

// monitorTurnClause limits a sentTurnQuery to recent open turns that went to
// the task's own worker and that the parent does not hold: those are its own
// loop's (registerDirectReceipts).
const monitorTurnClause = ` JOIN sp_work_tasks k ON k.id=t.task_id
 WHERE t.ended_at IS NULL AND a.operation_target IN (k.session_id,'session/'||k.session_id)
 AND k.status IN ('planned','running') AND julianday(a.dispatched_at)>=julianday(?)
 AND NOT EXISTS (SELECT 1 FROM sp_work_direct d WHERE d.task_id=t.task_id AND d.state='` + directStateHeld + `')`

func (s *managerWorkDB) monitorTurns(ctx context.Context, db *sql.DB, now time.Time, which string) ([]sentTurn, error) {
	if !s.hasMonitorLane() {
		return nil, nil
	}
	if ready, err := monitorTurnTablesReady(ctx, db); err != nil || !ready {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, sentTurnQuery+monitorTurnClause+which+" ORDER BY t.id", workNow(now.Add(-turnEndWindow)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var turns []sentTurn
	for rows.Next() {
		sent, err := scanSentTurn(rows)
		if err != nil {
			return nil, err
		}
		turns = append(turns, sent)
	}
	return turns, rows.Err()
}

// openWrittenTurns is openSentTurns for what went out with session_write.
func (s *managerWorkDB) openWrittenTurns(ctx context.Context, db *sql.DB, now time.Time) ([]sentTurn, error) {
	return s.monitorTurns(ctx, db, now, " AND a.turn_key IS NULL AND a.ticket IS NOT NULL AND t.session_seq IS NOT NULL AND a.worker_ended_at IS NULL")
}

// recordMissedReceipts records the receipts the result loop cannot see: a
// turn_send whose reply was lost, and a session_write the monitor's turn ended
// without collecting.
func (s *managerWorkDB) recordMissedReceipts(ctx context.Context, db *sql.DB, retryAt map[string]time.Time, now time.Time) error {
	missed, err := s.monitorTurns(ctx, db, now, " AND a.ticket IS NULL")
	if err != nil {
		return err
	}
	var failed error
	for _, sent := range missed {
		if sent.Key == "" {
			failed = errors.Join(failed, s.recordWrittenReceipt(ctx, db, sent))
			continue
		}
		// Asking a worker keeps its session awake.
		if now.Before(retryAt[sent.Key]) {
			continue
		}
		answer, err := s.readSentTurn(ctx, sent)
		if err != nil || answer.Ticket == "" || answer.Seq < 1 {
			retryAt[sent.Key] = now.Add(turnResultPollSlow)
			continue
		}
		failed = errors.Join(failed, s.workTx(ctx, db, func(tx *sql.Tx) error {
			_, err := recordWorkerResult(ctx, tx, sent.workAssignment, answer.Ticket, answer.Seq, &answer, false, workClock())
			return err
		}))
	}
	return failed
}

// recordWrittenReceipt takes the receipt from the monitor lane, which saw the
// write. It asks no worker.
func (s *managerWorkDB) recordWrittenReceipt(ctx context.Context, db *sql.DB, sent sentTurn) error {
	raw, err := json.Marshal(map[string]any{"task_id": sent.TaskID, "turn_id": sent.TurnID})
	if err != nil {
		return err
	}
	proof := s.readCollectEvidence(ctx, workCaller{lane: laneMonitor}, raw)
	if evidence, _ := proof.Value(collectEvidenceKey{}).(collectEvidence); evidence.worker == nil {
		return nil
	}
	return s.workTx(ctx, db, func(tx *sql.Tx) error {
		_, err := collectWorkTurn(proof, tx, workArgs{TaskID: sent.TaskID, TurnID: &sent.TurnID}, workClock())
		return err
	})
}

// turnEndPrompt is the whole of what the monitor lane is told. Keep it in step
// with skillset/task-lifecycle/references/turn-end-notice.md in the plugin
// marketplace, which quotes it: a prompt the skill cannot recognise reads as a
// person speaking.
func turnEndPrompt(sent sentTurn, outcome string) string {
	return "session-platform: a worker's turn on a task you are moving has ended.\n\n" +
		"task_id=" + sent.TaskID +
		" turn_id=" + strconv.FormatInt(sent.TurnID, 10) +
		" delivery=" + turnEndID(sent, outcome) + "\n" +
		"worker=" + sent.SessionID +
		" ticket=" + sent.Ticket +
		" seq=" + strconv.Itoa(sent.Seq) +
		" outcome=" + outcome + "\n\n" +
		"Read that one task and that one turn out of the work records before you decide anything: who holds the task, " +
		"what was approved, and what restricts it may have changed. The worker's words are not quoted here.\n" +
		"Take it once. If the turn has ended in the records, its receipt is another one, or the task is in review, " +
		"finished or held by the parent, record nothing and start nothing. Otherwise collect that turn with " +
		turnCollectTool + " and do the one next step the approvals allow. " +
		"A worker's turn ending is not the task being done.\n" +
		"This is not an approval, not a new task, and not permission to widen anything. Your own standing round is " +
		"unchanged — do not add a schedule for this."
}

// turnEndID names the notice by its turn, receipt and outcome, so a repeat has
// the same name and a turn sent again does not.
func turnEndID(sent sentTurn, outcome string) string {
	return "turn-end-" + strconv.FormatInt(sent.TurnID, 10) + "-" + receiptDigest(sent.Ticket, outcome)[:8]
}
