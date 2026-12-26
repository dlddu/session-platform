// Collecting a result: the platform writes what came back on the turn.
//
// A turn's response is the worker's final answer verbatim, and the explanation
// on a request turn the parent answered itself is the parent's own reply
// verbatim. Neither is a summary, so neither is the model's to type. The sidecar
// already reads both from the agent that saw them — the worker's write receipt
// and its final from the lane that dispatched it, the parent's reply from the
// parent's own turn book — so it writes them onto the turn itself, with the
// accepted session_seq and the end time.
//
// This replaced an arrangement in which the model copied those values into
// turn_patch and the sidecar compared them with a separate record of what it
// had read (the "observed turn"). Two writers for one fact needed that second
// record and a comparison on every write; one writer needs neither. What is
// kept beside the turn is the worker's receipt on its dispatch record: which
// ticket the answer came from, and when the worker's turn ended — so a turn
// whose answer is in but which is still open (a question about the result is
// pending on it) can be closed with that end after the lane that read it has
// restarted.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const turnCollectTool = "turn_collect"

// What a collection settled on a turn: the worker took the assignment (its
// receipt and accepted session_seq are on the turn), the result is on it
// (response, or the parent's explanation), or the turn is closed with the
// result's own end as well.
const (
	collectedAccepted = "accepted"
	collectedAnswered = "answered"
	collectedClosed   = "closed"
)

func turnCollectDefinition() map[string]any {
	return map[string]any{
		"name": turnCollectTool,
		"description": "Writes what came back for one turn, from the platform's own reading of it — you do not pass the values. " +
			"For a dispatched turn (a worker session, or the monitor lane after " + laneAnswerTool + ") it records the worker's receipt and accepted session_seq, " +
			"and once the worker's turn has ended, its final answer verbatim as response. For a request turn the parent answered itself (" + parentReplyTool + ") " +
			"it writes the parent's reply verbatim as explanation and closes the request with that reply's end. " +
			"A request the parent answered without binding it is closed afterwards on evidence you name: reply_ticket is the parent's own ended reply (a refusal here lists the ones that worked on this task), " +
			"written verbatim the same way; carried_by_turn_id is a later turn of this task whose instruction named this request and whose result is collected and closed — " +
			"the request then ends with that turn's end, its explanation kept, and collected is handed_over. Read the evidence first: name only what actually answered this request. " +
			"On a dispatched turn close=true also ends the turn, with the worker's own end; without it the turn stays open, " +
			"so more can still be recorded on it, such as a review question about this result. " +
			"A turn " + turnSendTool + " could not deliver — the worker has no record of it — is ended by close=true as undelivered, with response empty; write its explanation first. " +
			"Calling it again is safe: what is already there is reported and not rewritten. collected is accepted (receipt only), answered (the result is on the turn), closed, failed (the worker ended without an answer), lost (the worker no longer has the turn) or undelivered (it never took it). " +
			"session_seq, response and ended_at on a dispatched turn, and ended_at on a request turn, are written only here — turn_patch refuses them.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": map[string]any{"type": "string"}, "turn_id": map[string]any{"type": "integer", "minimum": 1},
			"close":              map[string]any{"type": "boolean", "description": "Ends a dispatched turn with the worker's own end. A request the parent answered is closed by the collection itself."},
			"reply_ticket":       map[string]any{"type": "string", "minLength": 1, "description": "The ticket of the ended parent reply that answered this request."},
			"carried_by_turn_id": map[string]any{"type": "integer", "minimum": 1, "description": "The later turn of this task that carried this request and whose result is collected and closed."},
		}, "required": []string{"task_id", "turn_id"}, "additionalProperties": false},
	}
}

// collectEvidence is what the sidecar read before the transaction: exactly one
// of worker or parent, or the reason it could read neither. The reading is a
// network call, so it happens before the transaction that holds the slot's
// only connection (as every other read of an agent does), and the transaction
// re-checks the assignment it was read for.
type collectEvidence struct {
	worker *collectedRemote
	parent *turnTicketAnswer
	named  bool
	// stored is a dispatched turn whose answer and the worker's end are both
	// already recorded: there is nothing left to read, only to close.
	stored      bool
	lost        *sentTurn
	undelivered *sentTurn
	carriedBy   int64
	reason      string
}

type collectEvidenceKey struct{}

func collectRefusal(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{reason: reason})
}

// readCollectEvidence finds out what kind of turn this is and reads its result
// from whichever agent holds it. Every failure carries its reason, so a caller
// that is refused learns why rather than meeting a bare conflict later.
func (s *managerWorkDB) readCollectEvidence(ctx context.Context, caller workCaller, raw json.RawMessage) context.Context {
	var args struct {
		TaskID  string `json:"task_id"`
		TurnID  int64  `json:"turn_id"`
		Reply   string `json:"reply_ticket"`
		Carrier int64  `json:"carried_by_turn_id"`
	}
	if json.Unmarshal(raw, &args) != nil || !workID.MatchString(args.TaskID) || args.TurnID < 1 {
		return ctx
	}
	noAgent := "this sidecar has no agent to read results from, so nothing can be collected here"
	db, err := s.handle(ctx)
	if err != nil {
		return collectRefusal(ctx, "the work database could not be opened: "+err.Error())
	}
	var (
		a                     workAssignment
		target, sessionID     sql.NullString
		request, ticket       sql.NullString
		requestedAt           string
		ended, response       sql.NullString
		seq                   sql.NullInt64
		taskVersion           int64
		assigned, unbound     bool
		directHistory         bool
		sent                  *sentTurn
		sourceLane, sourceKey sql.NullString
	)
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `SELECT k.version,k.session_id,t.request,t.instruction,a.operation_target,a.operation_key,
		 c.claim_token,a.turn_id IS NOT NULL,a.ticket,a.worker_ended_at,t.response,t.session_seq,t.requested_at
		 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id
		 LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
		 WHERE t.task_id=? AND t.id=?`, args.TaskID, args.TurnID)
		var instruction, key, token sql.NullString
		if err := row.Scan(&taskVersion, &sessionID, &request, &instruction, &target, &key, &token, &assigned, &ticket, &ended, &response, &seq, &requestedAt); err != nil {
			return err
		}
		a = workAssignment{TaskID: args.TaskID, TurnID: args.TurnID, Version: taskVersion, SessionID: sessionID.String,
			Instruction: instruction.String, ClaimToken: token.String, OperationKey: key.String, OperationTarget: target.String}
		unbound = !token.Valid || !instruction.Valid
		if assigned {
			read, err := scanSentTurn(tx.QueryRowContext(ctx, sentTurnQuery+" WHERE t.id=?", a.TurnID))
			if err != nil {
				return err
			}
			if read.Key != "" {
				sent = &read
			}
		}
		if s.directEndpoint != "" && assigned {
			hold, err := directOf(ctx, tx, args.TaskID)
			if err != nil {
				return err
			}
			directHistory = hold != nil
			if directHistory && !ticket.Valid {
				err = tx.QueryRowContext(ctx, "SELECT lane,lookup_key FROM sp_work_direct_source WHERE turn_id=? AND binding=?", a.TurnID, sourceBinding(a)).Scan(&sourceLane, &sourceKey)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
			}
		}
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		return collectRefusal(ctx, "no such turn on this task")
	}
	if err != nil {
		return collectRefusal(ctx, "the turn could not be read: "+err.Error())
	}
	named := args.Reply != "" || args.Carrier != 0
	switch {
	case named && (assigned || !request.Valid):
		return collectRefusal(ctx, "reply_ticket and carried_by_turn_id close a request nobody was handed; this turn is not one")
	case args.Carrier != 0:
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{carriedBy: args.Carrier})
	case assigned && ticket.Valid && ended.Valid && response.Valid:
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{stored: true})
	case sent != nil:
		return s.sentEvidence(ctx, *sent)
	case assigned && s.monitorLane != nil && target.String == s.monitorLane.writeURL:
		if unbound || !ticket.Valid || ticket.String == "" {
			return collectRefusal(ctx, "this turn was handed to the monitor lane and no receipt is recorded on it yet — "+
				laneAnswerTool+" on the ticket "+laneAskTool+" returned records it")
		}
		answer, err := s.monitorLane.answer(ctx, ticket.String)
		if err != nil {
			return collectRefusal(ctx, "the monitor lane could not answer ticket "+ticket.String+": "+err.Error())
		}
		var read turnTicketAnswer
		body, err := json.Marshal(answer)
		if err == nil {
			err = json.Unmarshal(body, &read)
		}
		if err != nil || read.Ticket != ticket.String || read.Seq < 1 {
			return collectRefusal(ctx, "the monitor lane's answer for ticket "+ticket.String+" is not a receipt for this turn")
		}
		proof := collectedRemote{a, remoteReceipt{Target: target.String, Ticket: read.Ticket, AcceptedSeq: read.Seq, Turn: &read}}
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{worker: &proof})
	case assigned:
		if s.parentAgent == nil {
			return collectRefusal(ctx, noAgent)
		}
		if unbound {
			return collectRefusal(ctx, "this turn has no live claim or instruction, so there is no assignment to read a receipt for")
		}
		if !sessionID.Valid || (target.String != sessionID.String && target.String != "session/"+sessionID.String) {
			return collectRefusal(ctx, "this turn was dispatched to "+target.String+", which is not the task's session — "+
				"only a worker session's receipt can be collected")
		}
		if directHistory && ticket.Valid && seq.Valid {
			// A saved acceptance survives claim-token rotation and lane handoff.
			r := remoteReceipt{Target: a.SessionID, Ticket: ticket.String, AcceptedSeq: int(seq.Int64)}
			answer, err := readDirectTicket(ctx, s.directEndpoint, directReceipt{Worker: r.Target, Ticket: r.Ticket, Seq: r.AcceptedSeq})
			if err != nil {
				return collectRefusal(ctx, "worker ticket unavailable: "+err.Error())
			}
			if answer.Seq == r.AcceptedSeq {
				r.Turn = &answer
			}
			proof := collectedRemote{a, r}
			return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{worker: &proof})
		}
		lane, key := caller.lane, assignmentKey(a)
		if sourceKey.Valid {
			lane, key = sourceLane.String, sourceKey.String
		}
		proof, reason := s.readWorkerReceipt(ctx, lane, key, a)
		if reason != "" {
			return collectRefusal(ctx, reason)
		}
		if directHistory && proof.receipt.Turn == nil {
			// A worker can finish between admission and registration. Return
			// that result now, retaining acceptance even if the read fails.
			r := proof.receipt
			if answer, err := readDirectTicket(ctx, s.directEndpoint, directReceipt{Worker: r.Target, Ticket: r.Ticket, Seq: r.AcceptedSeq}); err == nil && answer.Seq == r.AcceptedSeq {
				proof.receipt.Turn = &answer
			}
		}
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{worker: &proof})
	case request.Valid:
		if s.parentAgent == nil {
			return collectRefusal(ctx, noAgent)
		}
		open := openRequest{TaskID: args.TaskID, TurnID: args.TurnID, RequestedAt: requestedAt}
		if args.Reply != "" {
			return context.WithValue(ctx, collectEvidenceKey{}, s.namedReplyEvidence(ctx, open, args.Reply))
		}
		answer, reason := s.readParentReply(ctx, args.TaskID, args.TurnID, taskVersion)
		if reason != "" {
			return collectRefusal(ctx, reason+s.offerParentReplies(ctx, open))
		}
		return context.WithValue(ctx, collectEvidenceKey{}, collectEvidence{parent: &answer})
	}
	return collectRefusal(ctx, "this turn has nothing to collect: nobody was handed it and it is not a request")
}

// readWorkerReceipt asks the lane that dispatched the assignment for the
// worker's write receipt, and with it the worker's turn once the lane has read
// it. The receipt is indexed by the assignment, so a receipt for another
// claim, key, target or instruction is never returned for this one.
func (s *managerWorkDB) readWorkerReceipt(ctx context.Context, lane, key string, a workAssignment) (collectedRemote, string) {
	endpoint := s.parentAgent.laneBase(lane) + agentTurnPath + "?assignment=" + url.QueryEscape(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return collectedRemote{}, err.Error()
	}
	resp, err := s.parentAgent.client.Do(req)
	if err != nil {
		return collectedRemote{}, "the lane holding this assignment's receipt could not be reached: " + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return collectedRemote{}, "no worker receipt for this assignment yet — the worker has not taken it, or the lane that dispatched it " +
			"has restarted since and no longer holds the receipt"
	}
	var r remoteReceipt
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, workTurnTextMax*8)).Decode(&r) != nil {
		return collectedRemote{}, fmt.Sprintf("the lane answered %d for this assignment's receipt", resp.StatusCode)
	}
	if r.Target != a.SessionID || r.Ticket == "" || r.AcceptedSeq <= 0 {
		return collectedRemote{}, "the receipt the lane holds is not a worker's acceptance of this assignment"
	}
	return collectedRemote{a, r}, ""
}

// readParentReply asks the parent's agent for the reply it bound to this
// request (task_direct_reply_context) at the task's current version.
func (s *managerWorkDB) readParentReply(ctx context.Context, taskID string, turnID, version int64) (turnTicketAnswer, string) {
	q := url.Values{"task_id": {taskID}, "turn_id": {strconv.FormatInt(turnID, 10)}, "task_version": {strconv.FormatInt(version, 10)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.parentAgent.base+agentTurnPath+"?"+q.Encode(), nil)
	if err != nil {
		return turnTicketAnswer{}, err.Error()
	}
	resp, err := s.parentAgent.client.Do(req)
	if err != nil {
		return turnTicketAnswer{}, "the parent's agent could not be reached: " + err.Error()
	}
	defer resp.Body.Close()
	var answer turnTicketAnswer
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, workTurnTextMax*8)).Decode(&answer) != nil {
		return turnTicketAnswer{}, "no parent reply is bound to this request at the task's current version — read " + parentReplyTool +
			" in the utterance that answers it, and collect after that utterance has ended"
	}
	if answer.Ticket == "" || answer.State != turnTicketDone || answer.Status != "ok" || answer.EndedAt == "" || strings.TrimSpace(answer.FinalAnswer) == "" {
		return turnTicketAnswer{}, "the parent's reply to this request has not ended with a final answer yet"
	}
	return answer, ""
}

// collectWorkTurn is turn_collect inside the transaction.
func collectWorkTurn(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	evidence, ok := ctx.Value(collectEvidenceKey{}).(collectEvidence)
	if !ok {
		return nil, workFail("conflict", "nothing was read for this turn, so nothing can be collected")
	}
	if evidence.reason != "" {
		return nil, workFail("conflict", evidence.reason)
	}
	if evidence.stored {
		return closeStoredResult(ctx, tx, a.TaskID, *a.TurnID, a.closes(), now)
	}
	if evidence.lost != nil {
		return closeLostTurn(ctx, tx, *evidence.lost, a.closes(), now)
	}
	if evidence.undelivered != nil {
		return closeUndeliveredTurn(ctx, tx, *evidence.undelivered, a.closes(), now)
	}
	if evidence.worker != nil {
		var final *turnTicketAnswer
		if t := evidence.worker.receipt.Turn; t != nil {
			if t.Ticket != evidence.worker.receipt.Ticket || t.Seq != evidence.worker.receipt.AcceptedSeq {
				return nil, workFail("conflict", "the worker's turn does not match its own receipt")
			}
			final = t
		}
		return recordWorkerResult(ctx, tx, evidence.worker.assignment, evidence.worker.receipt.Ticket,
			evidence.worker.receipt.AcceptedSeq, final, a.closes(), now)
	}
	if evidence.carriedBy != 0 {
		return closeCarriedRequest(ctx, tx, a.TaskID, *a.TurnID, evidence.carriedBy, now)
	}
	if evidence.named {
		return recordNamedReply(ctx, tx, a.TaskID, *a.TurnID, *evidence.parent, now)
	}
	return recordParentReply(ctx, tx, a.TaskID, *a.TurnID, *evidence.parent, now)
}

// workerFinal is the worker's final answer and end, when its turn ended well.
// Anything else — still running, failed, or empty — is not a result to write.
func workerFinal(t *turnTicketAnswer) (string, string, bool) {
	if t == nil || t.State != turnTicketDone || t.Status != "ok" || t.EndedAt == "" {
		return "", "", false
	}
	final := t.FinalAnswer
	if final == "" {
		final = t.Response
	}
	if strings.TrimSpace(final) == "" {
		return "", "", false
	}
	return final, t.EndedAt, true
}

// workerFailed is the end of a worker's turn that left no answer: it ended in
// error, was canceled, or ended with nothing to say. The end is a fact to keep
// and a turn to close; there is no response to write.
func workerFailed(t *turnTicketAnswer) (string, bool) {
	if t == nil || t.State != turnTicketDone || t.EndedAt == "" {
		return "", false
	}
	_, _, answered := workerFinal(t)
	return t.EndedAt, !answered
}

// recordWorkerResult writes a worker's receipt, accepted seq and — when its
// turn has ended — its final onto the turn the assignment is for, and with
// close the end as well. The assignment is read again here, inside the
// transaction, so a receipt read for a claim, key, target or instruction that
// has since changed is refused rather than written onto different work.
func recordWorkerResult(ctx context.Context, tx *sql.Tx, a workAssignment, ticket string, seq int, final *turnTicketAnswer, close bool, now time.Time) (any, error) {
	var (
		instruction, token, key, target sql.NullString
		recorded                        sql.NullString
		state                           string
	)
	err := tx.QueryRowContext(ctx, `SELECT t.instruction,c.claim_token,a.operation_key,a.operation_target,a.ticket,a.dispatch_state
	 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
	 WHERE t.task_id=? AND t.id=?`, a.TaskID, a.TurnID).Scan(&instruction, &token, &key, &target, &recorded, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("conflict", "this turn has no dispatch record any more")
	}
	if err != nil {
		return nil, err
	}
	if instruction.String != a.Instruction || token.String != a.ClaimToken || key.String != a.OperationKey || target.String != a.OperationTarget {
		return nil, workFail("conflict", "the assignment changed after its receipt was read — the turn was handed back, re-dispatched "+
			"or re-instructed; read the turn again and collect for the assignment it has now")
	}
	if recorded.Valid && recorded.String != "" && recorded.String != ticket {
		return nil, workFail("conflict", "this turn already records worker receipt "+recorded.String+
			"; a second receipt for the same assignment is not written over it")
	}
	turn, err := loadWorkTurn(ctx, tx, a.TaskID, a.TurnID)
	if err != nil {
		return nil, err
	}
	if turn.SessionSeq != nil && *turn.SessionSeq != int64(seq) {
		return nil, workFail("conflict", fmt.Sprintf("this turn records session_seq %d, and the worker's receipt says %d", *turn.SessionSeq, seq))
	}
	text, end, done := workerFinal(final)
	failedEnd, failed := workerFailed(final)
	closedFailed := failed && turn.Response == nil && (turn.EndedAt == nil || *turn.EndedAt == failedEnd)
	if (turn.Response != nil || turn.EndedAt != nil) && !done && !closedFailed {
		return nil, workFail("conflict", "this turn already carries a result, and the worker's receipt carries no final to match it against")
	}
	if done && ((turn.Response != nil && *turn.Response != text) || (turn.EndedAt != nil && *turn.EndedAt != end)) {
		return nil, workFail("conflict", "this turn already records a different response or end than the worker's own final; "+
			"it is not rewritten")
	}
	if failed {
		end = failedEnd
	}
	if close && !done && !failed {
		return nil, workFail("conflict", "the worker has not finished this assignment, so there is no end to close the turn with — "+
			"collect again once it has")
	}
	changed := false
	if !recorded.Valid || recorded.String == "" || state != workDispatchStateDispatched {
		// A worker's receipt is proof the work went out, so it settles the
		// dispatch state as well: nothing can be accepted that was not sent.
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET ticket=?,dispatch_state=? WHERE turn_id=?",
			ticket, workDispatchStateDispatched, a.TurnID); err != nil {
			return nil, err
		}
		changed = true
	}
	if turn.SessionSeq == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET session_seq=? WHERE task_id=? AND id=?", seq, a.TaskID, a.TurnID); err != nil {
			return nil, err
		}
		changed = true
	}
	if done && turn.Response == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET response=? WHERE task_id=? AND id=?", text, a.TaskID, a.TurnID); err != nil {
			return nil, err
		}
		changed = true
	}
	if done || failed {
		// The worker's end is kept with its receipt, so the turn can be closed
		// with it later without reading the lane again.
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET worker_ended_at=? WHERE turn_id=? AND worker_ended_at IS NULL",
			end, a.TurnID); err != nil {
			return nil, err
		}
	}
	if close && turn.EndedAt == nil {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET ended_at=? WHERE task_id=? AND id=?", end, a.TaskID, a.TurnID); err != nil {
			return nil, err
		}
		changed = true
	}
	collected := collectedAccepted
	switch {
	case done && (close || turn.EndedAt != nil):
		collected = collectedClosed
	case done:
		collected = collectedAnswered
	case failed:
		collected = collectedFailed
	}
	result, err := finishCollection(ctx, tx, a.TaskID, a.TurnID, changed, collected, ticket, now)
	if fields, ok := result.(map[string]any); ok && failed {
		fields["worker_status"], fields["worker_ended_at"] = final.Status, end
	}
	return result, err
}

// recordParentReply closes a request with the reply the parent gave to it,
// verbatim, and that reply's end. Nothing else is recorded about the reply, so
// it is written and closed at once rather than left to a second read.
func recordParentReply(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, answer turnTicketAnswer, now time.Time) (any, error) {
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return nil, err
	}
	var assigned bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=?)", turnID).Scan(&assigned); err != nil {
		return nil, err
	}
	if assigned || turn.Request == nil || turn.SessionSeq != nil || turn.Response != nil {
		return nil, workFail("conflict", "only a request turn nobody was handed is answered with the parent's own reply")
	}
	if turn.EndedAt != nil {
		if turn.Explanation != nil && *turn.Explanation == answer.FinalAnswer && *turn.EndedAt == answer.EndedAt {
			return finishCollection(ctx, tx, taskID, turnID, false, collectedClosed, answer.Ticket, now)
		}
		return nil, workFail("conflict", "this request was already closed with something other than this reply; "+
			"clear ended_at with turn_patch to reopen it first")
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET explanation=?,ended_at=? WHERE task_id=? AND id=?",
		answer.FinalAnswer, answer.EndedAt, taskID, turnID); err != nil {
		return nil, err
	}
	return finishCollection(ctx, tx, taskID, turnID, true, collectedClosed, answer.Ticket, now)
}

// closeStoredResult answers a collection on a dispatched turn whose answer and
// worker end are already recorded, and with close ends the turn with that end.
func closeStoredResult(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, close bool, now time.Time) (any, error) {
	var ticket, end string
	err := tx.QueryRowContext(ctx, `SELECT a.ticket,a.worker_ended_at FROM sp_work_turn_admin a JOIN sp_work_turns t ON t.id=a.turn_id
	 WHERE t.task_id=? AND t.id=? AND a.ticket IS NOT NULL AND a.worker_ended_at IS NOT NULL AND t.response IS NOT NULL`,
		taskID, turnID).Scan(&ticket, &end)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("conflict", "this turn's collected result changed while it was being read; collect again")
	}
	if err != nil {
		return nil, err
	}
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return nil, err
	}
	if turn.EndedAt != nil {
		if *turn.EndedAt != end {
			return nil, workFail("conflict", "this turn ended at "+*turn.EndedAt+", not at the worker's end "+end)
		}
		return finishCollection(ctx, tx, taskID, turnID, false, collectedClosed, ticket, now)
	}
	if !close {
		return finishCollection(ctx, tx, taskID, turnID, false, collectedAnswered, ticket, now)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET ended_at=? WHERE task_id=? AND id=?", end, taskID, turnID); err != nil {
		return nil, err
	}
	return finishCollection(ctx, tx, taskID, turnID, true, collectedClosed, ticket, now)
}

// finishCollection moves the turn lane's counter when the turn changed — a
// reader holding the old value has to see that it did — and answers with the
// turn as it now stands.
func finishCollection(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, changed bool, collected, ticket string, now time.Time) (any, error) {
	turnVersion, _, err := workGuards(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	if changed {
		if turnVersion, err = swapWorkGuard(ctx, tx, taskID, workGuardTurn, turnVersion); err != nil {
			return nil, err
		}
		if err := touchWorkTask(ctx, tx, taskID, now); err != nil {
			return nil, err
		}
	}
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"turn": turn, "turn_version": turnVersion, "collected": collected, "ticket": ticket}, nil
}

// refuseUncollectedFields keeps the fields turn_collect owns out of a plain
// turn write, and names the call that does the job instead.
func refuseUncollectedFields(ctx context.Context, tx *sql.Tx, current workTurn, input *workTurnInput) error {
	var assigned bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=?)", current.ID).Scan(&assigned); err != nil {
		return err
	}
	refuse := func(field, why string) error {
		return workFail("invalid_argument", field+" is not written with turn_patch: "+why+" — call "+turnCollectTool+" on this turn")
	}
	if input.named("response") && (assigned || !input.cleared("response")) {
		return refuse("response", "it is the worker's final answer verbatim, and the platform writes it from the worker's own turn")
	}
	if assigned && input.named("session_seq") {
		return refuse("session_seq", "it is the number the worker accepted this assignment under, read from its receipt")
	}
	if assigned && input.named("ended_at") {
		return refuse("ended_at", "a dispatched turn ends when the worker's turn ends, and the platform reads that end")
	}
	if !assigned && current.Request != nil && input.named("ended_at") && !input.cleared("ended_at") {
		return refuse("ended_at", "a request is closed with the parent's own reply to it, which the platform reads and writes as explanation")
	}
	return nil
}

// requireCollectedResult is what a result turn has to be before anyone may
// stand on it: a dispatched turn with the worker's receipt, accepted seq and
// final on it, or a request the parent answered itself and closed with that
// reply. closed also asks for the dispatched turn to be ended — what a
// judgement or a decision stands on, as opposed to a question still being
// asked about the result on its own turn.
func requireCollectedResult(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, closed bool) error {
	turn, err := loadWorkTurn(ctx, tx, taskID, turnID)
	if err != nil {
		return err
	}
	var ticket sql.NullString
	err = tx.QueryRowContext(ctx, "SELECT ticket FROM sp_work_turn_admin WHERE turn_id=?", turnID).Scan(&ticket)
	assigned := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	nonEmpty := func(s *string) bool { return s != nil && strings.TrimSpace(*s) != "" }
	collected := false
	if assigned {
		collected = strings.TrimSpace(ticket.String) != "" && turn.SessionSeq != nil && *turn.SessionSeq > 0 &&
			nonEmpty(turn.Response) && (!closed || nonEmpty(turn.EndedAt))
	} else {
		collected = turn.Request != nil && turn.SessionSeq == nil && turn.Response == nil && nonEmpty(turn.Explanation) && nonEmpty(turn.EndedAt)
		if collected {
			carrier, err := carrierOf(ctx, tx, turn)
			if err != nil {
				return err
			}
			if carrier != 0 {
				return workFail("conflict", fmt.Sprintf("turn %d was handed over and carries no result of its own — judge turn %d, which carried it", turnID, carrier))
			}
		}
	}
	if !collected {
		return workFail("conflict", fmt.Sprintf("turn %d has no collected result — collect it with %s first", turnID, turnCollectTool))
	}
	return nil
}

// addWorkReceiptColumn gives an older slot's dispatch records the column the
// worker's receipt is kept in. CREATE TABLE IF NOT EXISTS leaves an existing
// table as it is, so the column is added before workSchemaLive builds the
// index that reads it.
func addWorkReceiptColumn(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_turn_admin")
	if err != nil || !present {
		return err
	}
	for _, column := range []string{"ticket", "worker_ended_at"} {
		var has int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('sp_work_turn_admin') WHERE name=?", column).Scan(&has); err != nil {
			return err
		}
		if has != 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, "ALTER TABLE sp_work_turn_admin ADD COLUMN "+column+" TEXT"); err != nil {
			return err
		}
	}
	return nil
}

// upgradeToCollected is the step past the observed shape, in the caller's
// transaction: a crash leaves the observed shape or the collected one, never
// half of each. It lands on workSchemaVersionAnswerNotice rather than stopping
// at workSchemaVersionCollected, because the verdicts it carries over go
// straight into the table under its current name.
func upgradeToCollected(ctx context.Context, tx *sql.Tx) error {
	if err := addWorkReceiptColumn(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
		return err
	}
	if err := collapseWorkObservation(ctx, tx); err != nil {
		return err
	}
	if err := carryReviewSubjects(ctx, tx); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE sp_work_meta SET version=?", workSchemaVersionNoMonitorRow)
	return err
}

// upgradeToVerdict is the step from workSchemaVersionCollected: the table
// that held the verdict as a completion check takes its name, ahead of
// workSchemaLive so that statement does not create an empty one beside it. A
// slot holding both was written by something this schema did not write, and
// that is a refusal rather than a guess about which rows win.
func upgradeToVerdict(ctx context.Context, tx *sql.Tx) error {
	oldPresent, err := workTableExists(ctx, tx, "sp_work_completion_check")
	if err != nil {
		return err
	}
	if oldPresent {
		newPresent, err := workTableExists(ctx, tx, "sp_work_completion_verdict")
		if err != nil {
			return err
		}
		if newPresent {
			return workFail("schema_version", "both sp_work_completion_check and sp_work_completion_verdict exist; nothing was read or changed")
		}
		if _, err := tx.ExecContext(ctx, "ALTER TABLE sp_work_completion_check RENAME TO sp_work_completion_verdict"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
		return err
	}
	if err := carryReviewSubjects(ctx, tx); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE sp_work_meta SET version=?", workSchemaVersionNoMonitorRow)
	return err
}

// collapseWorkObservation carries what the observed rows held that is still a
// fact onto the records that keep it now, then drops them.
//
//   - A worker's receipt goes onto the dispatch record it was taken under, and
//     settles that record as dispatched.
//   - A worker's end goes beside its receipt, and its accepted seq and final,
//     observed for the assignment the turn still has but not yet written on
//     the turn, are written on it — which is what turn_collect would do; the
//     receipts it would read them from are gone with the pod the image change
//     restarted. Open turns stay open.
//   - Each task's latest judgement with evidence is kept as its completion
//     verdict.
//
// What is not carried over is a copy: the criteria captured beside each
// observation, the offered result and the decided basis. Nothing reads them.
func collapseWorkObservation(ctx context.Context, tx *sql.Tx) error {
	observed, err := workTableExists(ctx, tx, "sp_work_observed_turn")
	if err != nil {
		return err
	}
	if observed {
		if _, err := tx.ExecContext(ctx, `UPDATE sp_work_turn_admin SET ticket=(SELECT o.ticket FROM sp_work_observed_turn o
		 WHERE o.turn_id=sp_work_turn_admin.turn_id AND o.operation_key=sp_work_turn_admin.operation_key
		 AND o.operation_target=sp_work_turn_admin.operation_target AND length(trim(o.ticket))>0)
		 WHERE ticket IS NULL`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sp_work_turn_admin SET worker_ended_at=(SELECT o.ended_at FROM sp_work_observed_turn o
		 WHERE o.turn_id=sp_work_turn_admin.turn_id AND o.ticket=sp_work_turn_admin.ticket
		 AND length(trim(coalesce(o.final_text,'')))>0 AND length(trim(coalesce(o.ended_at,'')))>0)
		 WHERE worker_ended_at IS NULL AND ticket IS NOT NULL`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE sp_work_turn_admin SET dispatch_state=? WHERE ticket IS NOT NULL AND dispatch_state<>?`,
			workDispatchStateDispatched, workDispatchStateDispatched); err != nil {
			return err
		}
		if err := carryObservedResults(ctx, tx); err != nil {
			return err
		}
		checks, err := workTableExists(ctx, tx, "sp_work_result_check")
		if err != nil {
			return err
		}
		if checks {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_completion_verdict(task_id,result_turn_id,criteria,evidence)
			 SELECT r.task_id,r.turn_id,r.criteria,r.evidence FROM sp_work_result_check r
			 WHERE r.evidence IS NOT NULL AND r.criteria IS NOT NULL
			 AND r.turn_id=(SELECT max(x.turn_id) FROM sp_work_result_check x WHERE x.task_id=r.task_id AND x.evidence IS NOT NULL)
			 ON CONFLICT(task_id) DO NOTHING`); err != nil {
				return err
			}
		}
	}
	for _, statement := range workObservationDrops {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func carryObservedResults(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT t.task_id,t.id,o.session_seq,coalesce(o.final_text,''),coalesce(o.ended_at,''),
	 t.session_seq IS NULL,t.response IS NULL
	 FROM sp_work_turns t JOIN sp_work_observed_turn o ON o.turn_id=t.id AND o.task_id=t.task_id
	 JOIN sp_work_turn_admin a ON a.turn_id=t.id LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
	 WHERE o.operation_target IS NOT NULL AND a.operation_key=o.operation_key AND a.operation_target=o.operation_target
	 AND c.claim_token IS o.claim_token AND t.instruction IS o.instruction AND o.session_seq>0
	 AND (t.session_seq IS NULL OR t.session_seq=o.session_seq) AND t.ended_at IS NULL
	 ORDER BY t.id`)
	if err != nil {
		return err
	}
	type carried struct {
		task                        string
		turn, seq                   int64
		final, end                  string
		seqMissing, responseMissing bool
	}
	var pending []carried
	for rows.Next() {
		var c carried
		if err := rows.Scan(&c.task, &c.turn, &c.seq, &c.final, &c.end, &c.seqMissing, &c.responseMissing); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, c)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	moved := map[string]bool{}
	for _, c := range pending {
		if c.seqMissing {
			if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET session_seq=? WHERE id=?", c.seq, c.turn); err != nil {
				return err
			}
			moved[c.task] = true
		}
		// The final goes on the turn; the turn stays open, as the monitor left
		// it, and closes with the worker's end now kept on the dispatch record.
		if strings.TrimSpace(c.final) != "" && strings.TrimSpace(c.end) != "" && c.responseMissing {
			if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET response=? WHERE id=?", c.final, c.turn); err != nil {
				return err
			}
			moved[c.task] = true
		}
	}
	// A reader holding a task's turn counter from before the step has to see
	// that its turns moved.
	for task := range moved {
		turnVersion, _, err := workGuards(ctx, tx, task)
		if err != nil {
			return err
		}
		if _, err := swapWorkGuard(ctx, tx, task, workGuardTurn, turnVersion); err != nil {
			return err
		}
	}
	return nil
}
