// Sending one turn's instruction to its worker session, and reading back what
// came of it, under one key made from the turn (docs/test/manager-work-system.md
// AC-N18). The key is on the dispatch record before the write leaves and in the
// worker's state tree before the prompt runs, so a lost reply is answered by
// the same call again and a restart on either side loses neither end.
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

const (
	turnSendTool = "turn_send"

	workerWriteCall    = 15 * time.Second
	turnResultPoll     = 15 * time.Second
	turnResultPollSlow = 5 * time.Minute

	// What turn_collect settles on a sent turn that has no answer to write.
	collectedFailed      = "failed"
	collectedLost        = "lost"
	collectedUndelivered = "undelivered"
)

var (
	errWorkerKeepsNoKeys = errors.New("the worker's image keeps no turn keys")
	errWorkerRefused     = errors.New("the session call was refused")
)

func turnSendDefinition() map[string]any {
	return map[string]any{
		"name": turnSendTool,
		"description": "Sends a turn's instruction to its worker session and records the receipt, in one call. " +
			"Record turn_dispatch with dispatch_state=intended and the task's session as operation_target first, then call this instead of session_write: " +
			"the platform sends the instruction exactly as the turn holds it, and writes the worker's ticket, accepted session_seq and dispatched on the turn. " +
			"After a timeout or any error, call it again with the same arguments — the worker runs a turn it already has only once, and answers with the first receipt (replayed). " +
			"An archived worker session is refused without anything being sent: session_restore it, then call this again. " +
			"If the turn should not go out any more, do not send it: " + turnCollectTool + " with close=true ends a turn the worker has no record of. " +
			"When the worker's turn ends the platform writes its result on the turn by itself; " + turnCollectTool + " with close=true then ends the turn. " +
			"Do not also session_write the instruction.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": map[string]any{"type": "string"}, "turn_id": map[string]any{"type": "integer", "minimum": 1},
			"claim_token": map[string]any{"type": "string"},
			"tool_approvals": map[string]any{"type": "boolean",
				"description": "true sends the turn the way session_write does with toolApprovals: each tool call the policy allows waits for the person's decision. Say it again when calling again."},
		}, "required": []string{"task_id", "turn_id", "claim_token"}, "additionalProperties": false},
	}
}

// turnKeyFor names one assignment: the turn, and the action it was dispatched
// as. Handing the turn out again under another operation_key is another run.
func turnKeyFor(a workAssignment) string {
	return fmt.Sprintf("turn-%d-%s", a.TurnID, receiptDigest(a.TaskID, a.OperationKey, a.OperationTarget, a.Instruction)[:12])
}

func workerOf(target string) string { return strings.TrimPrefix(target, "session/") }

// sentTurn is a dispatch record that went out, or is about to, under a key.
type sentTurn struct {
	workAssignment
	Key    string
	Ticket string
	Seq    int
	// AskTools is this call's own wish, not the record's.
	AskTools bool
}

type sendEvidenceKey struct{}

type sendEvidence struct {
	sent     sentTurn
	answer   *turnTicketAnswer
	replayed bool
	reason   string
}

func sendRefusal(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, sendEvidenceKey{}, sendEvidence{reason: reason})
}

// sendTurn puts the key on the record, then writes to the worker. It runs
// ahead of the call's own transaction because that holds the slot's only
// connection, and the write is a network call.
func (s *managerWorkDB) sendTurn(ctx context.Context, caller workCaller, a workArgs) (context.Context, error) {
	if s.workerEndpoint == "" {
		return sendRefusal(ctx, "this sidecar has no route to worker sessions, so nothing can be sent from here"), nil
	}
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	var sent sentTurn
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		if err := checkDirectWrite(ctx, tx, caller, turnSendTool, a); err != nil {
			return err
		}
		sent, err = prepareSend(ctx, tx, a)
		return err
	})
	if err != nil {
		return nil, err
	}
	sent.AskTools = a.ToolApprovals
	if sent.Ticket != "" {
		answer, err := s.readSentTurn(ctx, sent)
		if err != nil || answer.State != turnKeyNotStarted {
			// The receipt stands whatever the worker says now; what became of
			// the turn is turn_collect's to settle.
			return context.WithValue(ctx, sendEvidenceKey{}, sendEvidence{sent: sent, replayed: true}), nil
		}
	}
	return s.writeTurn(ctx, sent), nil
}

func prepareSend(ctx context.Context, tx *sql.Tx, a workArgs) (sentTurn, error) {
	var (
		session, instruction, token, opKey, target, state, key, ticket, ended sql.NullString
		seq                                                                   sql.NullInt64
	)
	err := tx.QueryRowContext(ctx, `SELECT k.session_id,t.instruction,c.claim_token,a.operation_key,a.operation_target,a.dispatch_state,a.turn_key,a.ticket,t.ended_at,t.session_seq
	 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
	 LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
	 WHERE t.task_id=? AND t.id=?`, a.TaskID, *a.TurnID).
		Scan(&session, &instruction, &token, &opKey, &target, &state, &key, &ticket, &ended, &seq)
	if errors.Is(err, sql.ErrNoRows) {
		return sentTurn{}, workFail("not_found", "no such turn on this task")
	}
	if err != nil {
		return sentTurn{}, err
	}
	conflict := func(why string) (sentTurn, error) { return sentTurn{}, workFail("conflict", why) }
	switch {
	case !opKey.Valid:
		return conflict("nothing is recorded to send: record turn_dispatch with dispatch_state=intended for this turn first")
	case !token.Valid || token.String != a.ClaimToken:
		return conflict("claim_token does not hold this turn; the parent that took it holds it")
	case strings.TrimSpace(instruction.String) == "":
		return conflict("this turn has no instruction to send")
	case !session.Valid || workerOf(target.String) != session.String:
		return conflict("this turn is dispatched to " + target.String + ", which is not the task's session — only a worker session can be sent to")
	}
	sent := sentTurn{workAssignment: workAssignment{TaskID: a.TaskID, TurnID: *a.TurnID, SessionID: session.String, Instruction: instruction.String,
		ClaimToken: token.String, OperationKey: opKey.String, OperationTarget: target.String}, Ticket: ticket.String, Seq: int(seq.Int64)}
	sent.Key = turnKeyFor(sent.workAssignment)
	switch {
	case key.Valid && key.String != sent.Key:
		return conflict("the instruction changed after it was sent; establish what the worker did with the first one before dispatching again")
	case key.Valid && ticket.Valid:
		return sent, nil
	case ended.Valid:
		return conflict("this turn ended at " + ended.String + "; it cannot send anything further")
	case ticket.Valid || (state.String == workDispatchStateDispatched && !key.Valid):
		return conflict("this turn already went out with session_write; sending it again would run it twice")
	}
	_, err = tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET turn_key=? WHERE turn_id=?", sent.Key, sent.TurnID)
	return sent, err
}

// writeTurn writes the instruction under its key. When the reply is lost or
// refused, the worker is asked what it has under the key before the caller is
// told anything.
func (s *managerWorkDB) writeTurn(ctx context.Context, sent sentTurn) context.Context {
	var page workerToolPage
	args := map[string]any{"id": sent.SessionID, "payload": sent.Instruction, turnKeyParam: sent.Key}
	if sent.AskTools {
		args["toolApprovals"] = true
	}
	writeErr := callWorkerTool(ctx, s.workerEndpoint, workerWriteCall, "session_write", args, &page)
	if writeErr == nil && page.Session.ID == sent.SessionID && page.Ticket != "" && page.AcceptedSeq > 0 {
		sent.Ticket, sent.Seq = page.Ticket, page.AcceptedSeq
		if page.TurnKey != sent.Key {
			// An image without keys took it as a plain write. It has to be
			// collected the way one is.
			sent.Key = ""
		}
		return context.WithValue(ctx, sendEvidenceKey{}, sendEvidence{sent: sent, replayed: page.Replayed})
	}
	if writeErr == nil {
		writeErr = errors.New("the worker's reply is not a receipt for this turn")
	}
	answer, err := s.readSentTurn(ctx, sent)
	switch {
	case errors.Is(err, errWorkerKeepsNoKeys):
		return sendRefusal(ctx, writeErr.Error()+". This worker's image keeps no turn keys, so whether it took the turn is unknown and sending again could run it twice: "+
			"read its output with session_read first")
	case err != nil:
		return sendRefusal(ctx, writeErr.Error()+". Call "+turnSendTool+" again with the same arguments: a turn the worker already has runs only once")
	case answer.State == turnTicketAbsent || answer.State == turnKeyNotStarted:
		return sendRefusal(ctx, writeErr.Error()+". The worker has not taken the turn; call "+turnSendTool+" again with the same arguments")
	}
	sent.Ticket, sent.Seq = answer.Ticket, answer.Seq
	return context.WithValue(ctx, sendEvidenceKey{}, sendEvidence{sent: sent, replayed: true})
}

// recordSentTurn is turn_send inside the transaction: the receipt goes on the
// dispatch record the write was made for.
func recordSentTurn(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	evidence, ok := ctx.Value(sendEvidenceKey{}).(sendEvidence)
	if !ok {
		return nil, workFail("conflict", "nothing was sent for this turn")
	}
	if evidence.reason != "" {
		return nil, workFail("conflict", evidence.reason)
	}
	sent := evidence.sent
	var key, ticket sql.NullString
	if err := tx.QueryRowContext(ctx, "SELECT turn_key,ticket FROM sp_work_turn_admin WHERE turn_id=?", sent.TurnID).Scan(&key, &ticket); err != nil {
		return nil, err
	}
	if sent.Key != "" && key.String != sent.Key {
		return nil, workFail("conflict", "the turn was dispatched again while it was being sent; read the turn again")
	}
	if ticket.Valid && ticket.String == sent.Ticket {
		result, err := finishCollection(ctx, tx, sent.TaskID, sent.TurnID, false, collectedAccepted, sent.Ticket, now)
		return describeSend(result, sent, true), err
	}
	// A key the worker dropped before running comes back with a new ticket, and
	// an image without keys leaves the key naming nothing.
	if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET turn_key=?,ticket=NULL WHERE turn_id=?", nullableText(sent.Key), sent.TurnID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET session_seq=NULL WHERE id=?", sent.TurnID); err != nil {
		return nil, err
	}
	result, err := recordWorkerResult(ctx, tx, sent.workAssignment, sent.Ticket, sent.Seq, nil, false, now)
	return describeSend(result, sent, evidence.replayed), err
}

func describeSend(result any, sent sentTurn, replayed bool) any {
	if fields, ok := result.(map[string]any); ok {
		fields["turn_key"], fields["replayed"] = nullableText(sent.Key), replayed
	}
	return result
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// readSentTurn asks the worker what became of the turn sent under its key.
func (s *managerWorkDB) readSentTurn(ctx context.Context, sent sentTurn) (turnTicketAnswer, error) {
	var page workerToolPage
	err := callWorkerTool(ctx, s.workerEndpoint, agentLoopbackCall, "session_read",
		map[string]any{"id": sent.SessionID, turnKeyParam: sent.Key, "offset": requestSafeInt}, &page)
	switch {
	case err != nil:
		return turnTicketAnswer{}, err
	case page.Session.ID != sent.SessionID:
		return turnTicketAnswer{}, errors.New("the read answered for another session")
	case page.Turn == nil:
		return turnTicketAnswer{}, errWorkerKeepsNoKeys
	case page.Turn.TurnKey != sent.Key:
		return turnTicketAnswer{}, errors.New("the read answered for another turn key")
	}
	return *page.Turn, nil
}

// callWorkerTool runs one session tool of the K3s MCP through this sidecar's
// own proxy and decodes its result.
func callWorkerTool(ctx context.Context, endpoint string, limit time.Duration, name string, args map[string]any, out any) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered HTTP %d", name, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = lastSSEData(raw)
	}
	var rpc struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	if err := json.Unmarshal(raw, &rpc); err != nil {
		return err
	}
	if rpc.Error != nil {
		return errors.New(name + " failed: " + rpc.Error.Message)
	}
	var refusal struct {
		IsError bool
		Content []struct{ Text string }
	}
	if json.Unmarshal(rpc.Result, &refusal) == nil && refusal.IsError {
		text := ""
		if len(refusal.Content) > 0 {
			text = ": " + strings.TrimSpace(refusal.Content[0].Text)
		}
		return fmt.Errorf("%w%s", errWorkerRefused, text)
	}
	if !decodeToolResult(codexStreamItem{Status: json.RawMessage(`"completed"`), Result: rpc.Result}, out) {
		return fmt.Errorf("%s answered with no readable result", name)
	}
	return nil
}

// sentEvidence is readCollectEvidence for a turn turn_send sent: the key finds
// the turn in the worker whichever lane asks and whatever restarted since.
func (s *managerWorkDB) sentEvidence(ctx context.Context, sent sentTurn) context.Context {
	if s.workerEndpoint == "" {
		return collectRefusal(ctx, "this sidecar has no route to worker sessions, so nothing can be collected here")
	}
	answer, err := s.readSentTurn(ctx, sent)
	if sent.Ticket == "" {
		return unconfirmedEvidence(ctx, sent, answer, err)
	}
	switch {
	case err != nil:
		return collectRefusal(ctx, "the worker could not be asked about this turn: "+err.Error())
	case answer.State == turnKeyNotStarted:
		return collectRefusal(ctx, "the worker restarted before it ran this turn, so nothing ran — call "+turnSendTool+" again with the same arguments")
	case answer.State == turnTicketAbsent:
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{lost: &sent})
	case answer.Ticket != sent.Ticket:
		return collectRefusal(ctx, "the worker holds this turn under receipt "+answer.Ticket+", not "+sent.Ticket)
	}
	proof := collectedRemote{sent.workAssignment, remoteReceipt{Target: sent.SessionID, Ticket: sent.Ticket, AcceptedSeq: sent.Seq, Turn: &answer}}
	return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{worker: &proof})
}

// unconfirmedEvidence settles a sent turn that has no receipt. Only the worker
// saying it has no such turn, or never ran it, makes it undelivered: a write
// whose reply was lost looks the same from the dispatch record.
func unconfirmedEvidence(ctx context.Context, sent sentTurn, answer turnTicketAnswer, err error) context.Context {
	switch {
	case err != nil:
		return collectRefusal(ctx, "the worker has not confirmed this turn, and it could not be asked whether it has it: "+err.Error())
	case answer.State == turnTicketAbsent || answer.State == turnKeyNotStarted:
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{undelivered: &sent})
	}
	return collectRefusal(ctx, "the worker has this turn but its receipt is not recorded — call "+turnSendTool+
		" again with the same arguments: it runs only once and answers with the first receipt")
}

// closeUndeliveredTurn ends a turn the worker never took. Without it the only
// way to close one was to send it, and an instruction whose work another turn
// has since done would then be done twice.
func closeUndeliveredTurn(ctx context.Context, tx *sql.Tx, sent sentTurn, close bool, now time.Time) (any, error) {
	if !close {
		return nil, workFail("conflict", "the worker has no record of running this turn — call "+turnSendTool+" again with the same arguments to send it, "+
			"or, if it should not go out any more, end it with close=true; its response stays empty")
	}
	turn, err := loadWorkTurn(ctx, tx, sent.TaskID, sent.TurnID)
	if err != nil {
		return nil, err
	}
	if turn.Request != nil && (turn.Explanation == nil || strings.TrimSpace(*turn.Explanation) == "") {
		return nil, workFail("conflict", "this turn carries a request, and closing it undelivered leaves it unanswered — "+
			"write in explanation with turn_patch why it was not sent and which turn did the work, then close it")
	}
	done, err := tx.ExecContext(ctx, `UPDATE sp_work_turns SET ended_at=? WHERE id=? AND ended_at IS NULL
	 AND EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=sp_work_turns.id AND turn_key=? AND coalesce(ticket,'')='')`,
		workNow(now), sent.TurnID, sent.Key)
	if err != nil {
		return nil, err
	}
	changed, err := done.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed == 0 && turn.EndedAt == nil {
		return nil, workFail("conflict", "the turn was sent or dispatched again while the worker was being asked; read the turn again")
	}
	return finishCollection(ctx, tx, sent.TaskID, sent.TurnID, changed > 0, collectedUndelivered, "", now)
}

// closeLostTurn answers a collection on a turn the worker no longer has: its
// session came back from a state older than the write. The run may have acted
// outside before it was lost, so it is never sent again from here.
func closeLostTurn(ctx context.Context, tx *sql.Tx, sent sentTurn, close bool, now time.Time) (any, error) {
	if !close {
		return nil, workFail("conflict", "the worker session came back from a state older than this turn, so its result is lost and what it did outside may stand — "+
			"check that, then end the turn with close=true; its response stays empty")
	}
	done, err := tx.ExecContext(ctx, `UPDATE sp_work_turns SET ended_at=? WHERE id=? AND ended_at IS NULL
	 AND EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=sp_work_turns.id AND turn_key=?)`, workNow(now), sent.TurnID, sent.Key)
	if err != nil {
		return nil, err
	}
	changed, err := done.RowsAffected()
	if err != nil {
		return nil, err
	}
	return finishCollection(ctx, tx, sent.TaskID, sent.TurnID, changed > 0, collectedLost, sent.Ticket, now)
}

func (s *managerWorkDB) runTurnResults(ctx context.Context) {
	ticker := time.NewTicker(turnResultPoll)
	defer ticker.Stop()
	retryAt := map[string]time.Time{}
	for {
		if err := s.recordTurnResults(ctx, retryAt, time.Now()); err != nil {
			s.logger.Warn("record worker results", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// recordTurnResults writes the result of every sent turn whose worker has
// ended. The turn stays open for turn_collect to close. A worker that cannot
// answer — an archived session is refused, not restored — is asked less often.
func (s *managerWorkDB) recordTurnResults(ctx context.Context, retryAt map[string]time.Time, now time.Time) error {
	if _, err := os.Stat(s.path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	db, err := s.handle(ctx)
	if err != nil {
		return err
	}
	failed := s.recordMissedReceipts(ctx, db, retryAt, now)
	open, err := openSentTurns(ctx, db)
	if err != nil {
		return errors.Join(failed, err)
	}
	written, err := s.openWrittenTurns(ctx, db, now)
	if err != nil {
		return errors.Join(failed, err)
	}
	open = append(open, written...)
	for _, sent := range open {
		// A turn sent again has a new ticket and is not held to the old wait.
		waits := sent.Key + "\x00" + sent.SessionID + "\x00" + sent.Ticket
		if now.Before(retryAt[waits]) {
			continue
		}
		answer, err := s.readWorkerTurn(ctx, sent)
		outcome, gone := turnGone(answer.State)
		if err == nil && gone {
			s.turnEnds.lost(sent, outcome)
		}
		if err != nil || gone || answer.Ticket != sent.Ticket {
			retryAt[waits] = now.Add(turnResultPollSlow)
			continue
		}
		if answer.State != turnTicketDone {
			continue
		}
		failed = errors.Join(failed, s.workTx(ctx, db, func(tx *sql.Tx) error {
			_, err := recordWorkerResult(ctx, tx, sent.workAssignment, sent.Ticket, sent.Seq, &answer, false, workClock())
			return err
		}))
	}
	return errors.Join(failed, s.tellTurnEnds(ctx, db, now))
}

// openSentTurns reads without the schema gate's migration, so a slot nobody
// has called yet is left for its first caller to open.
func openSentTurns(ctx context.Context, db *sql.DB) ([]sentTurn, error) {
	var ready bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_table_info('sp_work_turn_admin') WHERE name='turn_key')").Scan(&ready); err != nil || !ready {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, sentTurnQuery+` WHERE a.turn_key IS NOT NULL AND a.ticket IS NOT NULL AND t.session_seq IS NOT NULL
	 AND a.worker_ended_at IS NULL AND t.ended_at IS NULL ORDER BY t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var open []sentTurn
	for rows.Next() {
		sent, err := scanSentTurn(rows)
		if err != nil {
			return nil, err
		}
		open = append(open, sent)
	}
	return open, rows.Err()
}

const sentTurnQuery = `SELECT t.task_id,t.id,coalesce(t.instruction,''),coalesce(c.claim_token,''),a.operation_key,a.operation_target,
 coalesce(a.turn_key,''),coalesce(a.ticket,''),coalesce(t.session_seq,0)
 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id`

func scanSentTurn(row interface{ Scan(...any) error }) (sentTurn, error) {
	var sent sentTurn
	err := row.Scan(&sent.TaskID, &sent.TurnID, &sent.Instruction, &sent.ClaimToken, &sent.OperationKey, &sent.OperationTarget, &sent.Key, &sent.Ticket, &sent.Seq)
	sent.SessionID = workerOf(sent.OperationTarget)
	return sent, err
}

// addWorkTurnKeyColumn gives an older slot's dispatch records the column the
// turn's key is kept in. An image without it names its columns, so it goes on
// serving the slot.
func addWorkTurnKeyColumn(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_turn_admin")
	if err != nil || !present {
		return err
	}
	var has bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pragma_table_info('sp_work_turn_admin') WHERE name='turn_key')").Scan(&has); err != nil || has {
		return err
	}
	_, err = tx.ExecContext(ctx, "ALTER TABLE sp_work_turn_admin ADD COLUMN turn_key TEXT")
	return err
}
