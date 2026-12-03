// Which running request a mid-turn message is for (AC-J9, 「대상을 지목한
// 중간 전달」).
//
// AC-J9's steering names a session and nothing else, which is enough when the
// caller is the person whose turn is running: there is one turn, and it is
// theirs. A parent chat is not in that position. It hands requests to sessions
// and keeps a receipt for each (turn_ticket.go), it has more than one in flight
// at a time, and by the time it decides one of them should wind down it cannot
// know whether that request's turn is still the one running. Steering by
// session alone would then land the message in whatever turn happens to be up —
// a *different* request's — and report it applied.
//
// So a steer may name the receipt it is for, and this is what that costs:
//
//   - **The receipt is resolved before anything is written.** A receipt whose
//     turn is not running produces a named refusal — queued, done, expired,
//     absent, or unknown_run for a receipt from an earlier run of the lane —
//     and the runner is never called. Each is a different answer because the
//     caller's next move differs, exactly as it does for lane_answer.
//   - **The write is bound to that turn, not to "the turn".** Resolving says
//     the named turn was running a moment ago; it does not keep it running.
//     The desk therefore carries the receipt of the turn it is open for and
//     refuses a write whose target has moved on, under the same lock the write
//     takes. Without that, a turn ending between the check and the write is the
//     original bug with extra steps.
//   - **Delivery is not an ending.** `applied` means the running turn was given
//     the message. Whether it then stops is the turn's own business and shows up
//     as that turn's end status, which is why the answer carries the target's
//     state separately from the delivery's. Nothing here cancels a turn, kills a
//     session or drops a queued request.
//
// What a duplicate does: an identical message for the same receipt, delivered
// again, replays the first delivery's outcome rather than reaching the turn
// twice. A parent whose answer was lost resends — this is the reply it gets,
// and it is the same bargain lane_ask strikes with request_id.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

var (
	// errSteerTicketInvalid is a receipt this cannot be about. Malformed input
	// rather than a refusal, so it answers 400 and not 409.
	errSteerTicketInvalid = errors.New("invalid receipt")
	// errSteerTargetNotRunning is a receipt that resolved to something other
	// than the turn that is up. The target's own state carries which.
	errSteerTargetNotRunning = errors.New("the request named is not the turn that is running")
	// errSteerTargetMoved is the race the desk closes: the named turn was
	// running when the receipt resolved and is not by the time of the write.
	errSteerTargetMoved = errors.New("the request named stopped being the running turn before the message went out")
)

// steerTarget is the request a targeted steer names, as this run resolves it.
// It travels back with the outcome so a caller is told what its receipt meant
// here rather than having to ask again — and so that a delivery it reports can
// never be read as the turn having ended.
type steerTarget struct {
	// Ticket is the receipt as it was given, Epoch this run of the lane.
	Ticket string `json:"ticket,omitempty"`
	Epoch  string `json:"epoch,omitempty"`
	// Seq is the turn the receipt became, 0 before it started.
	Seq int `json:"seq,omitempty"`
	// State is the receipt's state in this run's book: running, queued, done,
	// absent, expired or unknown_run.
	State string `json:"state,omitempty"`
	// EndStatus is the target turn's own end status once it is done — ok,
	// error, timeout or canceled. It is the only place an ending appears, and a
	// delivered message never fills it in.
	EndStatus string `json:"end_status,omitempty"`
}

// resolveSteerTarget reads a receipt against this lane's book and reports the
// turn number a write may be bound to. A zero number with a nil error cannot
// happen: either the receipt names the running turn, or the error says why not.
func (c *claudeWorkload) resolveSteerTarget(raw string, wantSeq int) (steerTarget, uint64, error) {
	n, thisRun, err := parseTurnTicket(raw)
	if err != nil {
		return steerTarget{}, 0, fmt.Errorf("%w: %v", errSteerTicketInvalid, err)
	}
	target := steerTarget{Ticket: raw, Epoch: agentEpoch}
	if !thisRun {
		// Checked before the book, for the reason ticketOutcome checks it
		// first: the numbers restart with the run, so a receipt the parent kept
		// across a restart is very likely in range here.
		target.State = turnTicketUnknownRun
		return target, 0, fmt.Errorf("%w: %s", errSteerTargetNotRunning,
			"that request was lost with the run of the lane that took it, and this run ("+agentEpoch+") never had it — whether to ask again is yours to decide")
	}
	ticket, state := c.tickets.lookup(n)
	target.Seq, target.State = ticket.seq, state
	if state == turnTicketDone {
		target.EndStatus = ticket.status
	}
	if state != turnTicketRunning {
		return target, 0, fmt.Errorf("%w: %s", errSteerTargetNotRunning, steerTargetRefusal(target))
	}
	// A caller that kept the turn number as well as the receipt is held to it.
	// Two numbers that disagree mean the caller is thinking of a different turn
	// than the one it named, and guessing which it meant is how a message ends
	// up somewhere nobody asked for.
	if wantSeq != 0 && wantSeq != ticket.seq {
		return target, 0, fmt.Errorf("%w: that receipt is turn %d of this run, not turn %d",
			errSteerTargetNotRunning, ticket.seq, wantSeq)
	}
	return target, n, nil
}

// steerTargetRefusal is why a resolved receipt is not steerable, in the terms
// the caller can act in.
func steerTargetRefusal(target steerTarget) string {
	switch target.State {
	case turnTicketQueued:
		return "that request is still queued behind the turn that is running, so it has no execution to steer yet"
	case turnTicketDone:
		return "that request's turn already ended (" + target.EndStatus + "), so there is nothing running to take the message"
	case turnTicketExpired:
		return "that receipt was issued too long ago to still be held by this run"
	case turnTicketAbsent:
		return "this run never issued that receipt"
	default:
		return "that receipt does not name the turn that is running"
	}
}

// steerAnswer is what the agent answers a steer with, and it is two things
// rather than one: what the *delivery* did, and where the *request* it named
// stands. Keeping them apart is the point — a caller that conveyed an intent to
// a running turn has not thereby ended it, and only the target's own state and
// end status can say whether it ended.
type steerAnswer struct {
	steerOutcome
	// Target is present exactly when the request named one.
	Target *steerTarget `json:"target,omitempty"`
}

// writeSteerRefusal answers a steer that reached no turn. It is a 409 with a
// body rather than a bare line so that the named state travels with the
// refusal; a caller reading only `status` sees the rejection it always saw.
func writeSteerRefusal(w http.ResponseWriter, reason string, target steerTarget) {
	answer := steerAnswer{steerOutcome: steerOutcome{Status: steerStatusRejected, Reason: reason}}
	if target.Ticket != "" {
		answer.Ticket, answer.Epoch, answer.Seq = target.Ticket, target.Epoch, target.Seq
		answer.Target = &target
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(answer)
}

// steerTargeted delivers one message to the turn a receipt names. The resolve
// and the write are two steps on purpose — the first produces the named
// refusals a caller acts on, the second is bound to the turn the first found,
// so the gap between them cannot become a message in the wrong turn.
func (c *claudeWorkload) steerTargeted(ctx context.Context, text, rawTicket string, wantSeq int) (steerOutcome, steerTarget, error) {
	if rawTicket == "" {
		outcome, err := c.steer.steerTo(ctx, text, 0)
		return outcome, steerTarget{Epoch: agentEpoch}, err
	}
	target, n, err := c.resolveSteerTarget(rawTicket, wantSeq)
	if err != nil {
		return steerOutcome{}, target, err
	}
	outcome, err := c.steer.steerTo(ctx, text, n)
	if errors.Is(err, errSteerTargetMoved) || errors.Is(err, errSteerNoTurn) {
		// The turn the receipt named was running when it resolved and is not
		// any more — it moved on, or it was the last one and the desk has
		// closed. Report where the receipt stands *now*: "it was running when I
		// looked" is not an answer anybody can use, and a target still called
		// running is the stale reading this whole path exists to prevent.
		moved, _, _ := c.resolveSteerTarget(rawTicket, 0)
		return steerOutcome{}, moved, err
	}
	if outcome.Status != "" {
		outcome.Ticket, outcome.Epoch, outcome.Seq = target.Ticket, target.Epoch, target.Seq
	}
	return outcome, target, err
}

// steerTicketAndSeq reads the target a request named. An absent ticket is an
// untargeted steer — AC-J9's original shape, which stays exactly as it was.
func steerTicketAndSeq(ticket string, seq int) (string, int, error) {
	if ticket == "" {
		if seq != 0 {
			return "", 0, fmt.Errorf("%w: seq names a turn of a receipt, so it needs the ticket it belongs to", errSteerTicketInvalid)
		}
		return "", 0, nil
	}
	if seq < 0 {
		return "", 0, fmt.Errorf("%w: seq must be a turn number, not %s", errSteerTicketInvalid, strconv.Itoa(seq))
	}
	return ticket, seq, nil
}
