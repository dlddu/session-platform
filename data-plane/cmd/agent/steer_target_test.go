package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// A parent chat holds a receipt per request it set going and has several in
// flight at once. Every test here is one question: can a message meant for one
// of them ever be reported as delivered to a turn that is not that one.

// The reproduction the feature exists for. Conveying "wind this down" as an
// ordinary request puts it at the tail of the same FIFO the running request is
// at the head of, so it is not read until that request is over — which is
// precisely when it has stopped meaning anything. The targeted message takes
// the steering path instead and reaches the running turn while it runs, and the
// queued request is left exactly where it was.
func TestANormalRequestWaitsForTheRunningTurnWhileASteerReachesIt(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)

	running := mustEnqueue(t, c, "look into the flaky test")
	runner.awaitTurn(t)

	// The stop conveyed the ordinary way: accepted, numbered, and stuck.
	queued, err := c.enqueueWithReceipt("stop looking into the flaky test", false)
	if err != nil {
		t.Fatalf("enqueue the second request: %v", err)
	}
	if state := ticketState(t, c, queued.Ticket); state != turnTicketQueued {
		t.Fatalf("the second request = %q, want %q", state, turnTicketQueued)
	}
	// Still queued a moment later: the worker is serial, so nothing about this
	// request can be acted on until the running one ends. This is the delay.
	time.Sleep(200 * time.Millisecond)
	if state := ticketState(t, c, queued.Ticket); state != turnTicketQueued {
		t.Fatalf("the second request became %q while the first still runs", state)
	}
	if got := runner.delivered(0); len(got) != 0 {
		t.Fatalf("the running turn was given %q by a queued request", got)
	}

	// The same words on the steering path, named at the running receipt.
	outcome, target, err := c.steerTargeted(context.Background(), "stop looking into the flaky test", running, 0)
	if err != nil {
		t.Fatalf("targeted steer: %v", err)
	}
	if !outcome.applied() {
		t.Fatalf("outcome = %+v, want applied", outcome)
	}
	if got := runner.awaitDelivered(t, 0, 1); len(got) != 1 || got[0] != "stop looking into the flaky test" {
		t.Fatalf("the running turn was given %q, want the message once", got)
	}
	// Delivered is not ended: the target is still running, and this answer says
	// so rather than reporting a stop the turn has not made.
	if target.State != turnTicketRunning || target.EndStatus != "" {
		t.Fatalf("target = %+v, want the running turn with no ending", target)
	}
	if outcome.Ticket != running || outcome.Seq != 1 {
		t.Fatalf("outcome = %+v, want it to name receipt %q turn 1", outcome, running)
	}

	// And the waiting request is still waiting — not cancelled, not dropped,
	// not reordered. It runs when its turn comes.
	if state := ticketState(t, c, queued.Ticket); state != turnTicketQueued {
		t.Fatalf("the queued request = %q after the steer, want it untouched", state)
	}
	runner.releaseTurn()
	runner.awaitTurn(t)
	if state := ticketState(t, c, queued.Ticket); state != turnTicketRunning {
		t.Fatalf("the queued request = %q once the first turn ended, want %q", state, turnTicketRunning)
	}
	runner.releaseTurn()
}

// Two targets, each running a request of the same parent. The message named at
// one must reach that one and leave the other's turn alone — the isolation is
// what makes "stop this one" different from "stop everything".
func TestOnlyTheTargetNamedIsSteeredAndTheOtherKeepsRunning(t *testing.T) {
	firstRunner, secondRunner := newSteerEchoRunner(), newSteerEchoRunner()
	first, _ := newSteerTestLane(t, firstRunner)
	second, _ := newSteerTestLane(t, secondRunner)

	firstTicket := mustEnqueue(t, first, "the request to wind down")
	secondTicket := mustEnqueue(t, second, "the request to leave alone")
	firstRunner.awaitTurn(t)
	secondRunner.awaitTurn(t)

	outcome, _, err := first.steerTargeted(context.Background(), "wind down", firstTicket, 0)
	if err != nil || !outcome.applied() {
		t.Fatalf("steer the first target = %+v, %v; want applied", outcome, err)
	}
	if got := firstRunner.awaitDelivered(t, 0, 1); len(got) != 1 {
		t.Fatalf("the first target was given %q, want the message once", got)
	}
	if got := secondRunner.delivered(0); len(got) != 0 {
		t.Fatalf("the second target was given %q by a message for the first", got)
	}
	// The other request is untouched: still this run's running turn, still with
	// no ending of its own.
	other, err := second.answerTurnTicket(secondTicket)
	if err != nil {
		t.Fatal(err)
	}
	if other.State != turnTicketRunning {
		t.Fatalf("the second request = %q, want %q", other.State, turnTicketRunning)
	}

	// The wrong-owner case: a receipt the target never issued must not steer
	// its turn. Across pods that is the epoch doing the work — a receipt names
	// the run that issued it, and two pods are two runs. It is spelt with a
	// foreign epoch here rather than with the other lane's receipt because
	// agentEpoch is one process's (scheduler_agent.go): two lanes in one test
	// binary are one run, so the other lane's receipt would be refused for the
	// wrong reason, or not at all.
	crossed, target, err := second.steerTargeted(context.Background(), "wind down", "someotherpod-1", 0)
	if !errors.Is(err, errSteerTargetNotRunning) {
		t.Fatalf("a receipt of another run = %+v, %v; want a refusal", crossed, err)
	}
	if target.State != turnTicketUnknownRun {
		t.Fatalf("target = %+v, want %q", target, turnTicketUnknownRun)
	}
	if got := secondRunner.delivered(0); len(got) != 0 {
		t.Fatalf("a refused message still reached the runner: %q", got)
	}
	// And each target's own receipt still resolves against its own book, which
	// is what makes the refusal above about the run and not about the number.
	if answer, err := first.answerTurnTicket(firstTicket); err != nil || answer.State != turnTicketRunning {
		t.Fatalf("the first target's own receipt = %+v, %v", answer, err)
	}
	firstRunner.releaseTurn()
	secondRunner.releaseTurn()
}

// Every receipt that is not the running turn gets its own answer, and the
// runner is never called for any of them. The states differ because what the
// caller does next differs — the same bargain lane_answer strikes.
func TestAReceiptThatIsNotTheRunningTurnIsRefusedByName(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)

	done := mustEnqueue(t, c, "the request that finishes")
	runner.awaitTurn(t)
	runner.releaseTurn()
	waitForIdleLane(t, c)

	running := mustEnqueue(t, c, "the request that is running")
	queued := mustEnqueue(t, c, "the request behind it")
	runner.awaitTurn(t)

	n, _, err := parseTurnTicket(running)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, ticket, wantState string
	}{
		{"a turn that already ended", done, turnTicketDone},
		{"a request still in the queue", queued, turnTicketQueued},
		{"a receipt this run never issued", formatTurnTicket(n + 5), turnTicketAbsent},
		{"a receipt from an earlier run", "someearlierrun-2", turnTicketUnknownRun},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, target, err := c.steerTargeted(context.Background(), "wind down", tc.ticket, 0)
			if !errors.Is(err, errSteerTargetNotRunning) {
				t.Fatalf("steer %s = %v, want a refusal", tc.name, err)
			}
			if target.State != tc.wantState {
				t.Fatalf("state = %q, want %q", target.State, tc.wantState)
			}
			if target.State == turnTicketDone && target.EndStatus == "" {
				t.Fatal("a turn reported done must say how it ended")
			}
			if got := runner.delivered(1); len(got) != 0 {
				t.Fatalf("a refused message reached the runner: %q", got)
			}
		})
	}

	// A receipt that names a turn, with a turn number that disagrees, is a
	// caller thinking of something else. Guessing which it meant is how a
	// message lands where nobody asked for it.
	if _, target, err := c.steerTargeted(context.Background(), "wind down", running, 99); !errors.Is(err, errSteerTargetNotRunning) {
		t.Fatalf("a mismatched seq = %v, %+v; want a refusal", err, target)
	}
	if got := runner.delivered(1); len(got) != 0 {
		t.Fatalf("a seq mismatch still reached the runner: %q", got)
	}
	// The same receipt with its own number goes through, which is what makes
	// the refusal above about the number and not about the receipt.
	if outcome, _, err := c.steerTargeted(context.Background(), "wind down", running, 2); err != nil || !outcome.applied() {
		t.Fatalf("the receipt with its own seq = %+v, %v; want applied", outcome, err)
	}
	runner.releaseTurn()
}

// A receipt that cannot be read at all is malformed input, not a refusal: it
// answers 400 rather than telling the caller about a turn.
func TestAMalformedReceiptIsRejectedAsInput(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)
	mustEnqueue(t, c, "the running request")
	runner.awaitTurn(t)

	for _, raw := range []string{"1", "-1", agentEpoch + "-", agentEpoch + "-0", agentEpoch + "-x"} {
		if _, _, err := c.steerTargeted(context.Background(), "wind down", raw, 0); !errors.Is(err, errSteerTicketInvalid) {
			t.Errorf("the receipt %q = %v, want errSteerTicketInvalid", raw, err)
		}
	}
	// seq without the receipt it belongs to names nothing.
	if _, _, err := steerTicketAndSeq("", 3); !errors.Is(err, errSteerTicketInvalid) {
		t.Errorf("seq without a ticket = %v, want errSteerTicketInvalid", err)
	}
	if got := runner.delivered(0); len(got) != 0 {
		t.Fatalf("malformed input reached the runner: %q", got)
	}
	runner.releaseTurn()
}

// A parent whose answer was lost resends. The resend must not reach the turn a
// second time: it replays the first delivery, and it cannot become a request of
// its own — steering is not a write, so no receipt and no turn comes of it.
func TestAResentMessageReplaysRatherThanDeliveringTwice(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)
	running := mustEnqueue(t, c, "the running request")
	runner.awaitTurn(t)

	first, _, err := c.steerTargeted(context.Background(), "wind down", running, 0)
	if err != nil || !first.applied() {
		t.Fatalf("first delivery = %+v, %v", first, err)
	}
	again, _, err := c.steerTargeted(context.Background(), "wind down", running, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !again.applied() || !again.Replayed {
		t.Fatalf("the resend = %+v, want the first delivery replayed", again)
	}
	if again.TurnID != first.TurnID {
		t.Fatalf("the resend named turn %q, the first %q", again.TurnID, first.TurnID)
	}
	if got := runner.awaitDelivered(t, 0, 1); len(got) != 1 {
		t.Fatalf("the turn was given %q, want the message exactly once", got)
	}
	// Different words for the same receipt are a different message, not a
	// duplicate — the replay must not swallow a second intent.
	if other, _, err := c.steerTargeted(context.Background(), "and write up what you found", running, 0); err != nil || other.Replayed {
		t.Fatalf("a different message = %+v, %v; want a delivery of its own", other, err)
	}
	if got := runner.awaitDelivered(t, 0, 2); len(got) != 2 {
		t.Fatalf("the turn was given %q, want both messages", got)
	}
	// None of it queued anything: the lane still has one turn and nothing behind
	// it, so no amount of steering can become a request the parent did not make.
	c.mu.Lock()
	turns, waiting := c.turns, c.queue.Len()
	c.mu.Unlock()
	if turns != 1 || waiting != 0 {
		t.Fatalf("after four steers the lane has %d turns and %d queued, want 1 and 0", turns, waiting)
	}
	runner.releaseTurn()
}

// The gap between resolving a receipt and writing the line is where the
// original bug lived: the named turn ends, the next one starts, and the message
// lands in a request nobody aimed it at. The desk carries the turn's receipt
// and refuses under the same lock the write takes.
func TestTheWriteIsBoundToTheTurnTheReceiptNamed(t *testing.T) {
	var desk steerDesk
	out := &steerBuffer{}
	desk.openFor(out, 7)

	if _, err := desk.steerTo(context.Background(), "for turn 7", 9); !errors.Is(err, errSteerTargetMoved) {
		t.Fatalf("a message for another turn = %v, want errSteerTargetMoved", err)
	}
	if line, ok := out.takeLine(); ok {
		t.Fatalf("a refused message was written to the runner: %q", line)
	}
	// The turn rolling over is the same refusal, not a delivery to the new one.
	desk.openFor(out, 8)
	if _, err := desk.steerTo(context.Background(), "for turn 7", 7); !errors.Is(err, errSteerTargetMoved) {
		t.Fatalf("after the turn rolled over = %v, want errSteerTargetMoved", err)
	}
	if line, ok := out.takeLine(); ok {
		t.Fatalf("the next turn was given the previous turn's message: %q", line)
	}
	// A turn's remembered deliveries go with it: the new turn must not replay
	// the old one's.
	desk.mu.Lock()
	kept := len(desk.applied)
	desk.mu.Unlock()
	if kept != 0 {
		t.Fatalf("the new turn inherited %d deliveries", kept)
	}
	desk.close()
	if _, err := desk.steerTo(context.Background(), "after the turn", 8); !errors.Is(err, errSteerNoTurn) {
		t.Fatalf("after the turn closed = %v, want errSteerNoTurn", err)
	}
}

// The receipt resolved as running and the turn ended before the line went out.
// The refusal has to report where the receipt stands *now* — a target still
// called running would be the stale reading this path exists to prevent.
func TestARefusalAfterTheTurnEndedReportsTheTargetAsItNowStands(t *testing.T) {
	runner := newSteerEchoRunner()
	c, _ := newSteerTestLane(t, runner)
	running := mustEnqueue(t, c, "the request that ends under us")
	runner.awaitTurn(t)

	// Resolve while it runs, so the gap this guards is the one under test.
	if _, n, err := c.resolveSteerTarget(running, 0); err != nil || n == 0 {
		t.Fatalf("resolve while running = %d, %v", n, err)
	}
	runner.releaseTurn()
	waitForIdleLane(t, c)

	_, target, err := c.steerTargeted(context.Background(), "wind down", running, 0)
	if err == nil {
		t.Fatal("a steer into a turn that has ended was not refused")
	}
	if target.State != turnTicketDone {
		t.Fatalf("target = %+v, want %q once the turn has ended", target, turnTicketDone)
	}
	if target.EndStatus == "" {
		t.Fatalf("target = %+v, want the turn's own end status", target)
	}
}

// The agent's own route: the receipt travels in the body, the refusal comes
// back as a 409 carrying the target's state, and a delivery is a 200 that
// reports where the request stands without claiming it ended.
func TestTheSteerRouteAnswersTheTargetsState(t *testing.T) {
	runner := newSteerEchoRunner()
	c, srv := newSteerTestLane(t, runner)
	running := mustEnqueue(t, c, "the running request")
	queued := mustEnqueue(t, c, "the request behind it")
	runner.awaitTurn(t)

	status, answer := postSteer(t, srv.URL, map[string]any{"text": "wind down", "ticket": running})
	if status != http.StatusOK || answer.Status != steerStatusApplied {
		t.Fatalf("a targeted steer = %d %+v, want 200 applied", status, answer)
	}
	if answer.Target == nil || answer.Target.State != turnTicketRunning || answer.Target.Epoch != agentEpoch {
		t.Fatalf("target = %+v, want this run's running turn", answer.Target)
	}
	if answer.Target.EndStatus != "" {
		t.Fatalf("a delivery reported an ending: %+v", answer.Target)
	}

	status, answer = postSteer(t, srv.URL, map[string]any{"text": "wind down", "ticket": queued})
	if status != http.StatusConflict || answer.Status != steerStatusRejected {
		t.Fatalf("a queued target = %d %+v, want 409 rejected", status, answer)
	}
	if answer.Target == nil || answer.Target.State != turnTicketQueued {
		t.Fatalf("target = %+v, want %q", answer.Target, turnTicketQueued)
	}
	if answer.Reason == "" {
		t.Fatal("a refusal must carry its reason")
	}

	if status, _ = postSteer(t, srv.URL, map[string]any{"text": "wind down", "ticket": "nonsense"}); status != http.StatusBadRequest {
		t.Fatalf("a malformed receipt = %d, want 400", status)
	}
	if status, _ = postSteer(t, srv.URL, map[string]any{"text": "wind down", "seq": 1}); status != http.StatusBadRequest {
		t.Fatalf("seq without a ticket = %d, want 400", status)
	}
	// An untargeted steer keeps AC-J9's original shape exactly: it goes to the
	// turn that is up, and answers without a target.
	status, answer = postSteer(t, srv.URL, map[string]any{"text": "no ticket at all"})
	if status != http.StatusOK || answer.Status != steerStatusApplied || answer.Target != nil {
		t.Fatalf("an untargeted steer = %d %+v, want 200 applied with no target", status, answer)
	}
	runner.releaseTurn()
}

// ---- helpers ----

// newSteerTestLane is a codex lane — the workload type whose turns take
// mid-turn messages — with a runner that answers steering.
func newSteerTestLane(t *testing.T, runner *steerEchoRunner) (*claudeWorkload, *httptest.Server) {
	t.Helper()
	c, srv := newCodexTestServer(t, runner, platformDefaultModel, false,
		filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))
	t.Cleanup(runner.stop)
	return c, srv
}

func mustEnqueue(t *testing.T, c *claudeWorkload, prompt string) string {
	t.Helper()
	ticket, err := c.enqueue(prompt, false)
	if err != nil {
		t.Fatalf("enqueue %q: %v", prompt, err)
	}
	return ticket
}

func ticketState(t *testing.T, c *claudeWorkload, ticket string) string {
	t.Helper()
	answer, err := c.answerTurnTicket(ticket)
	if err != nil {
		t.Fatalf("resolve %q: %v", ticket, err)
	}
	return answer.State
}

func postSteer(t *testing.T, base string, body map[string]any) (int, steerAnswer) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(base+steerPath, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("post steer: %v", err)
	}
	defer resp.Body.Close()
	var answer steerAnswer
	_ = json.NewDecoder(resp.Body).Decode(&answer)
	return resp.StatusCode, answer
}

// steerEchoRunner stands in for the codex runner's half of AC-J9: it reads one
// JSON line per steered message from its stdin and writes the matching reply to
// its stdout, where the projector takes it out of the session output and hands
// it to the desk. Each turn waits to be released, so a test can hold a request
// at the head of the queue for as long as it needs one running.
type steerEchoRunner struct {
	started chan int
	release chan struct{}
	done    chan struct{}

	mu      sync.Mutex
	turns   int
	gotPer  map[int][]string
	stopped bool
}

func newSteerEchoRunner() *steerEchoRunner {
	return &steerEchoRunner{
		started: make(chan int, 16),
		release: make(chan struct{}, 16),
		done:    make(chan struct{}),
		gotPer:  map[int][]string{},
	}
}

func (r *steerEchoRunner) Run(ctx context.Context, _ []string, opts runnerOptions) error {
	r.mu.Lock()
	index := r.turns
	r.turns++
	r.mu.Unlock()
	r.started <- index

	// ended is this turn's own, not the runner's: a turn that is over must stop
	// replying, and the turns after it must not be silenced by it.
	ended := make(chan struct{})
	go func() {
		if opts.Stdin == nil {
			return
		}
		scanner := bufio.NewScanner(opts.Stdin)
		for scanner.Scan() {
			message := parseSteerRequestLine(scanner.Bytes())
			if message.ID == "" {
				continue
			}
			r.mu.Lock()
			r.gotPer[index] = append(r.gotPer[index], message.Text)
			r.mu.Unlock()
			select {
			case <-ended:
				// The worker tears this turn's sinks down once Run returns; a
				// reply written after that would go into a closed output.
				return
			default:
			}
			// The runner's reply, as lib.mjs writes it.
			_, _ = fmt.Fprintf(opts.Stdout,
				`{"type":%q,"id":%q,"status":%q,"turn_id":"turn-%d","reason":null}`+"\n",
				codexSteerType, message.ID, steerStatusApplied, index+1)
		}
	}()

	defer close(ended)
	select {
	case <-r.release:
	case <-r.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

// awaitTurn waits for the next turn's invocation to be up and reading.
func (r *steerEchoRunner) awaitTurn(t *testing.T) int {
	t.Helper()
	select {
	case index := <-r.started:
		// The desk is open before Run is called; a short settle keeps a first
		// write from racing the reader's first Scan.
		time.Sleep(20 * time.Millisecond)
		return index
	case <-time.After(5 * time.Second):
		t.Fatal("no turn started")
		return -1
	}
}

func (r *steerEchoRunner) releaseTurn() { r.release <- struct{}{} }

func (r *steerEchoRunner) stop() {
	r.mu.Lock()
	already := r.stopped
	r.stopped = true
	r.mu.Unlock()
	if !already {
		close(r.done)
	}
}

// delivered is what the turn at this index has been given so far, in order.
func (r *steerEchoRunner) delivered(index int) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.gotPer[index]...)
}

// awaitDelivered waits until the turn at this index has been given want
// messages, then returns them. A delivery is a round trip through a pipe and a
// projector, so the assertion that it happened has to be allowed to wait.
func (r *steerEchoRunner) awaitDelivered(t *testing.T, index, want int) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		got := r.delivered(index)
		if len(got) >= want {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("turn %d was given %q, want %d message(s)", index, got, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type steerRequestLine struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Type string `json:"type"`
}

func parseSteerRequestLine(raw []byte) steerRequestLine {
	var line steerRequestLine
	if json.Unmarshal(raw, &line) != nil || line.Type != "steer" || strings.TrimSpace(line.Text) == "" {
		return steerRequestLine{}
	}
	return line
}
