// Mid-turn steering for the Codex workloads (docs/prd/codex-workload.md
// AC-J9). A message the platform writes while a turn runs goes into that
// turn, not into the queue behind it: the control plane posts it here, the
// agent hands it to the runner on the runner's stdin, and the runner calls
// the app server's turn/steer. The runner answers on its stdout with a line
// the stream projector routes back to the waiting request, so the caller
// learns whether codex applied the message to the turn that was named
// (applied) or refused it (rejected) — never just "accepted" with nothing
// behind it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// steerPath is the control plane's route on the pod IP.
	steerPath = "/steer"
	// codexSteerType is the runner's reply line type, which the projector
	// takes out of the session output and hands to the desk.
	codexSteerType = "session_platform.steer"

	steerStatusApplied  = "applied"
	steerStatusRejected = "rejected"

	maxSteerBodyBytes = 64 << 10
	// A steered message is a chat turn's worth of text, not a prompt: the
	// 1 MiB prompt bound belongs to write.
	maxSteerTextRunes = 8000
	// steerReplyTimeout bounds the wait for the runner's answer. The runner
	// answers as soon as the app server does, so this only covers a runner
	// that died between the write and the reply.
	steerReplyTimeout = 30 * time.Second
	// maxSteerRepliesKept bounds one turn's remembered deliveries. A resend
	// follows its original within a call or two, so this is far more than the
	// design uses; it exists so that a long turn steered many times cannot
	// grow this map without end.
	maxSteerRepliesKept = 64
)

var (
	errSteerNoTurn      = errors.New("no turn is running; a steered message belongs to the running turn")
	errSteerUnsupported = errors.New("this workload does not take mid-turn messages")
	errSteerInvalid     = errors.New("invalid steered message")
	errSteerRunnerGone  = errors.New("the runner stopped before it answered")
)

// steerable is an agentCLI whose turns take mid-turn messages (the Codex
// workloads, whose runner speaks turn/steer).
type steerable interface {
	takesSteering() bool
}

var _ steerable = codexCLI{}

func (codexCLI) takesSteering() bool { return true }

// steerOutcome is what one steered message did.
//
// ID is the platform's name for this message, and it is the same name the
// applied marker carries in the turn's output (steerAppliedMarker). That is
// what lets the caller find the place its own request was given: it asked, it
// was told applied together with this id, and the id is in the record it reads
// back — so one request is attached once, and a retry or a replay of the same
// one is recognisable rather than counted again.
type steerOutcome struct {
	Status string `json:"status"`
	ID     string `json:"id,omitempty"`
	TurnID string `json:"turn_id,omitempty"`
	Reason string `json:"reason,omitempty"`
	// The receipt this delivery was for, when it named one (steer_target.go).
	// It is the delivery's own account of where it went; the target's state
	// travels separately, because a message that landed says nothing about
	// whether the turn it landed in has ended.
	Ticket string `json:"ticket,omitempty"`
	Epoch  string `json:"epoch,omitempty"`
	Seq    int    `json:"seq,omitempty"`
	// Replayed marks an identical message for the same receipt answered from
	// the first delivery's outcome instead of reaching the turn twice.
	Replayed bool `json:"replayed,omitempty"`
}

func (o steerOutcome) applied() bool { return o.Status == steerStatusApplied }

// steerDesk holds the running turn's steering channel: the runner's stdin
// while a turn is up, and the replies the projector routes back. It is
// turn-scoped on purpose — a message cannot be steered into a turn that is
// not running, and nothing outlives the turn it was meant for.
type steerDesk struct {
	mu      sync.Mutex
	in      io.Writer
	waiting map[string]chan steerOutcome
	seq     uint64
	// ticket is the receipt of the turn this desk is open for, 0 for a turn
	// that has none to be named by. A targeted write is checked against it
	// under this lock, which is what makes "the turn I resolved" and "the turn
	// I wrote to" the same turn (steer_target.go).
	ticket uint64
	// applied remembers, for this turn only, what each targeted message that
	// landed came to, so a resend replays it rather than delivering twice. It
	// goes with the turn: a message is only ever for the turn that is running.
	applied map[string]steerOutcome
	// writeMu keeps each steer line whole: an OS pipe interleaves concurrent
	// writes larger than PIPE_BUF, and one line can be up to 8000 runes.
	writeMu sync.Mutex
}

// open hands the desk the running turn's runner stdin.
func (d *steerDesk) open(in io.Writer) { d.openFor(in, 0) }

// openFor opens the desk for the turn a receipt names, so a targeted message
// can be refused here rather than written into whatever turn came next.
func (d *steerDesk) openFor(in io.Writer, ticket uint64) {
	d.mu.Lock()
	d.in = in
	d.waiting = map[string]chan steerOutcome{}
	d.applied = map[string]steerOutcome{}
	d.ticket = ticket
	d.mu.Unlock()
}

// openPipe opens the desk on a fresh pipe and returns the runner's stdin and
// the turn-end close. The stdin is an *os.File on purpose: os/exec copies any
// other Stdin through a goroutine that Cmd.Wait awaits even past WaitDelay, and
// that goroutine only stops when the write end closes — which the worker does
// after Run returns, so Run would never return (2026-11-18, seq=377 hang).
func (d *steerDesk) openPipe(ticket uint64) (*os.File, func(), error) {
	stdin, in, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	d.openFor(in, ticket)
	return stdin, func() {
		d.close()
		_ = in.Close()
		_ = stdin.Close()
	}, nil
}

// close ends the turn's steering. Whoever still waits is answered rejected
// rather than left on a runner that is gone.
func (d *steerDesk) close() {
	d.mu.Lock()
	waiting := d.waiting
	d.in, d.waiting, d.applied, d.ticket = nil, nil, nil, 0
	d.mu.Unlock()
	for _, reply := range waiting {
		select {
		case reply <- steerOutcome{Status: steerStatusRejected, Reason: errSteerRunnerGone.Error()}:
		default:
		}
	}
}

// resolve routes the runner's reply to the request that is waiting for it.
// A reply for an id nobody waits on is dropped: the waiter gave up, or the
// line is a duplicate.
func (d *steerDesk) resolve(id string, outcome steerOutcome) {
	d.mu.Lock()
	reply := d.waiting[id]
	delete(d.waiting, id)
	d.mu.Unlock()
	if reply == nil {
		return
	}
	select {
	case reply <- outcome:
	default:
	}
}

// steer hands text to the running turn and waits for the runner's verdict.
func (d *steerDesk) steer(ctx context.Context, text string) (steerOutcome, error) {
	return d.steerTo(ctx, text, 0)
}

// steerTo is steer for a named turn: want is the receipt the message is for,
// or 0 for AC-J9's untargeted message, which goes to whatever turn is up.
func (d *steerDesk) steerTo(ctx context.Context, text string, want uint64) (steerOutcome, error) {
	if text == "" || utf8.RuneCountInString(text) > maxSteerTextRunes {
		return steerOutcome{}, fmt.Errorf("%w: text must be 1..%d characters", errSteerInvalid, maxSteerTextRunes)
	}
	reply := make(chan steerOutcome, 1)
	d.mu.Lock()
	if d.in == nil {
		d.mu.Unlock()
		return steerOutcome{}, errSteerNoTurn
	}
	// The check and the write are under one lock on purpose: a turn that ends
	// here must not be able to hand this line to its successor.
	if want != 0 && d.ticket != want {
		d.mu.Unlock()
		return steerOutcome{}, errSteerTargetMoved
	}
	if want != 0 {
		if prior, ok := d.applied[text]; ok {
			d.mu.Unlock()
			prior.Replayed = true
			return prior, nil
		}
	}
	d.seq++
	id := fmt.Sprintf("steer-%d", d.seq)
	d.waiting[id] = reply
	in := d.in
	d.mu.Unlock()

	line, err := json.Marshal(map[string]string{"type": "steer", "id": id, "text": text})
	if err != nil {
		d.forget(id)
		return steerOutcome{}, err
	}
	d.writeMu.Lock()
	_, err = in.Write(append(line, '\n'))
	d.writeMu.Unlock()
	if err != nil {
		d.forget(id)
		return steerOutcome{}, fmt.Errorf("%w: %v", errSteerRunnerGone, err)
	}

	timeout := time.NewTimer(steerReplyTimeout)
	defer timeout.Stop()
	select {
	case outcome := <-reply:
		// Only a delivery that landed is remembered. A rejection is worth
		// retrying — replaying it would turn one lost race into a permanent one.
		if want != 0 && outcome.applied() {
			d.remember(want, text, outcome)
		}
		return outcome, nil
	case <-ctx.Done():
		d.forget(id)
		return steerOutcome{}, ctx.Err()
	case <-timeout.C:
		d.forget(id)
		return steerOutcome{}, errSteerRunnerGone
	}
}

func (d *steerDesk) forget(id string) {
	d.mu.Lock()
	delete(d.waiting, id)
	d.mu.Unlock()
}

// remember keeps one landed delivery for the turn it landed in. The turn check
// is taken again because the turn can have ended while the runner answered —
// and a turn that is gone must not leave its deliveries behind for the next one
// to replay.
func (d *steerDesk) remember(ticket uint64, text string, outcome steerOutcome) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.applied == nil || d.ticket != ticket || len(d.applied) >= maxSteerRepliesKept {
		return
	}
	d.applied[text] = outcome
}

// steerReply is the runner's stdout line for one steered message.
type steerReply struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	TurnID string `json:"turn_id"`
	Reason string `json:"reason"`
}

// routeSteerReply hands one runner reply line to the desk that waits for it.
func routeSteerReply(desk *steerDesk, line []byte) {
	if desk == nil {
		return
	}
	var reply steerReply
	if json.Unmarshal(line, &reply) == nil && reply.ID != "" {
		// ID travels with the outcome: it is the same name the applied marker
		// carries in the turn's output, so the caller told "applied" can find
		// the place its own request was given (AC-J9).
		desk.resolve(reply.ID, steerOutcome{
			Status: reply.Status, ID: reply.ID, TurnID: reply.TurnID, Reason: reply.Reason,
		})
	}
}
