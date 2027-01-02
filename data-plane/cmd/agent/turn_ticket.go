// The receipt a queued prompt gets, and the answer that receipt resolves to
// (AC-N11).
//
// The parent lane of a manager hands the person's request straight to the
// monitor lane and must not then wait: its own turn is a person's turn, and a
// parent that blocked until the monitor answered would have stopped being a
// conversation. So the write returns at once with a receipt, the parent carries
// on, and later it asks what that receipt came to.
//
// Which makes the receipt the whole correctness problem. It is asked about
// after the fact, by a caller that has been doing something else, possibly
// about a turn that has already ended, possibly across a restart of the lane —
// and the one thing it must never do is answer with a *different* turn's words.
// Four ways that could happen, and what stops each:
//
//   - **A receipt that was never issued.** Receipts come from this counter and
//     nowhere else, so a number nobody was given is not in the table and
//     answers `absent`. A write that failed enqueues nothing and returns no
//     receipt at all, so there is no number to ask about.
//   - **Two requests at once.** The number is taken under the same lock that
//     appends to the queue, so two writes get two numbers and two entries. They
//     cannot collide even if the prompts are identical.
//   - **A turn that has already ended.** Each entry keeps the bounds of its own
//     output in the scrollback, written when that turn began and ended. The
//     scrollback is append-only within a run, so those bounds keep meaning the
//     same bytes however many turns follow.
//   - **A restart.** The receipt carries the run that issued it (agentEpoch,
//     below). A lane that restarted has a new epoch and an empty
//     table, and the counter starts again from 1 — so yesterday's receipt would
//     otherwise name today's first turn. Checking the epoch first turns that
//     into `unknown_run`, which is a different answer from `absent` because the
//     caller can act on it: the request was lost with the lane and asking again
//     is the caller's decision. Nothing here resends it.
//
// The table is bounded, because a lane runs turns for as long as the pod lives.
// When the oldest entries are dropped their receipts answer `expired` — again a
// named answer rather than a wrong one.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// agentTurnPath answers one receipt. It is a lane path (manager_lane.go)
	// and loopback-only, because the only caller is the sidecar beside it.
	agentTurnPath = "/turn"

	// agentTurnsPath answers this run's recent prompts without naming a
	// receipt, which is what a reader asking "what has this lane been doing"
	// needs: one call instead of one per receipt it would have to know about
	// first. It is a lane path and loopback-only for the same reason
	// agentTurnPath is — the caller is the sidecar beside it, assembling the
	// monitor lane's standing (session_work_monitor_view.go).
	agentTurnsPath = "/turns"

	// turnTicketsReported bounds one answer of that route. The table keeps
	// turnTicketsKept, which is far more than a reader shows; what is left out
	// is said rather than silently trimmed, because a bounded page that looks
	// complete is how "this is everything the lane did" becomes a false claim.
	turnTicketsReported = 20

	// turnTicketsKept bounds the table. A manager's parent asks about a
	// receipt within a turn or two of handing it over, so this is far more
	// history than the design uses; it exists so that a long-lived pod cannot
	// grow this map without end.
	turnTicketsKept = 256

	// The states a receipt resolves to. The first three are this run's own
	// progress; the last two are the honest refusals.
	turnTicketQueued  = "queued"
	turnTicketRunning = "running"
	turnTicketDone    = "done"
	// turnTicketAbsent is a receipt this run never issued.
	turnTicketAbsent = "absent"
	// turnTicketUnknownRun is a receipt from a previous run of this lane.
	turnTicketUnknownRun = "unknown_run"
	// turnTicketExpired is a receipt this run issued and has since dropped.
	turnTicketExpired = "expired"
)

// agentEpoch is this agent process's run. It changes when the process
// restarts, which empties every lane's queue and receipt book, so it is the
// first half of every receipt. The scheduler sidecar reads it from GET /queue
// for the same fact: a run it was waiting on is over.
var agentEpoch = strconv.FormatInt(time.Now().UnixNano(), 36)

// turnTicket is one queued prompt as the lane tracks it.
type turnTicket struct {
	n     uint64
	state string
	// seq is the turn number this prompt became, once it started. It is the
	// number in the scrollback's own markers (AC-E3), so a reader of the
	// conversation and a holder of a receipt are talking about the same turn.
	seq int
	// status is the turn's end status: ok, error, timeout or canceled.
	status      string
	finalAnswer string
	// costUSD is nil where the run did not say what it used.
	costUSD *float64
	reply   parentReplyContext
	// from and to bound this turn's answer in the scrollback. from is set when
	// the turn begins — just after its input marker, so the request is not in
	// its own answer — and to when it ends, before the end marker.
	from, to, pageEnd int
	queuedAt          string
	startedAt,
	endedAt string
	// public is what this turn did, in the few facts a reader outside the
	// session may see (turn_public_events.go). publishes says this turn's lane
	// was writing them down at all — without it an empty list would read as a
	// quiet turn rather than as a turn nobody recorded.
	public    turnPublicEventLog
	publishes bool
}

// turnTicketBook is a lane's receipts. It is in memory on purpose: a receipt is
// only meaningful for the run that issued it, because the answer it resolves to
// lives in that run's scrollback. Nothing here is a durable queue — a request
// lost with its lane stays lost and says so.
type turnTicketBook struct {
	mu     sync.Mutex
	next   uint64
	byNum  map[uint64]*turnTicket
	oldest uint64
}

func newTurnTicketBook() *turnTicketBook {
	return &turnTicketBook{byNum: map[uint64]*turnTicket{}}
}

// issue takes the next receipt. The caller holds the lane's queue lock, so the
// number and the queue entry are taken together.
func (b *turnTicketBook) issue(now string) uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	n := b.next
	b.byNum[n] = &turnTicket{n: n, state: turnTicketQueued, queuedAt: now}
	// Drop from the oldest end rather than at random, so what survives is the
	// recent history a caller could still be asking about.
	for uint64(len(b.byNum)) > turnTicketsKept {
		b.oldest++
		delete(b.byNum, b.oldest)
	}
	return n
}

func (b *turnTicketBook) withdraw(n uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.byNum, n)
}

func (b *turnTicketBook) begin(n uint64, seq, from int, now string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if t := b.byNum[n]; t != nil {
		t.state, t.seq, t.from, t.startedAt = turnTicketRunning, seq, from, now
	}
}

// turnFinalSource is a projector that knows the final answer of the turn it
// projected: the codex projector from its final_answer message, the Claude
// Code projector from the turn's last result record. replyKnown is false when
// the projector cannot name a single parent reply context for the turn.
type turnFinalSource interface {
	turnFinal() (answer string, reply parentReplyContext, replyKnown bool)
}

// turnCostSource is a projector that knows what the turn used. It is apart from
// turnFinalSource because a turn that failed or was cut short has no answer and
// has still used something.
type turnCostSource interface {
	turnCostUSD() *float64
}

// Publish the end marker and its outcome together. Otherwise a reader could
// advance its cursor past the marker just before the ticket becomes visible.
func (c *claudeWorkload) finishTicket(n uint64, seq int, status string, p turnFinalSource, costUSD *float64) {
	b := c.tickets
	b.mu.Lock()
	defer b.mu.Unlock()
	outputEnd := c.out.size()
	ended := c.timestamp()
	marker := claudeTurnMarker("end", seq, "status="+status, "at="+ended)
	c.appendTurnBlock(marker)
	pageEnd := c.out.size()
	t := b.byNum[n]
	if t == nil {
		return
	}
	t.state, t.to, t.pageEnd, t.status, t.endedAt, t.costUSD = turnTicketDone, outputEnd, pageEnd, status, ended, costUSD
	if status != "ok" || p == nil || !bytes.HasSuffix(c.out.slice(outputEnd, pageEnd), []byte(marker)) {
		return
	}
	answer, reply, replyKnown := p.turnFinal()
	if answer == "" {
		return
	}
	final := c.redactString(answer)
	if len(final) > workTurnTextMax {
		return
	}
	t.finalAnswer = final
	if replyKnown {
		t.reply = reply
	}
}

// A cursor-only MCP client can collect concurrent tickets in one read.
func (b *turnTicketBook) turnsInPage(offset, next int) []turnTicketAnswer {
	b.mu.Lock()
	defer b.mu.Unlock()
	var turns []turnTicketAnswer
	for n := b.oldest + 1; n <= b.next; n++ {
		t := b.byNum[n]
		if t == nil {
			continue
		}
		if t.state == turnTicketRunning && t.from <= next {
			turns = append(turns, turnTicketAnswer{Ticket: formatTurnTicket(n), Epoch: agentEpoch, Seq: t.seq, State: t.state})
			continue
		}
		if t.state != turnTicketDone || t.status != "ok" || t.finalAnswer == "" || t.pageEnd <= offset || t.pageEnd > next {
			continue
		}
		turns = append(turns, turnTicketAnswer{Ticket: formatTurnTicket(n), Epoch: agentEpoch, Seq: t.seq, State: t.state, Status: t.status, EndedAt: t.endedAt, FinalAnswer: t.finalAnswer, CostUSD: t.costUSD})
	}
	return turns
}

// laneTurnSummary is one prompt of this run of a lane as a reader outside the
// pod gets it: what became of it, not what it said.
//
// No output and no final answer. That is not an oversight and not a size
// limit — it is the same rule the work views keep: the record is the one copy.
// A turn's words live in the lane's own conversation, which is already readable
// from outside under its own lane parameter, and what the monitor decided lives
// in the work records it writes. A third copy here could disagree with either,
// and the question this shape answers is "what became of the request", which
// the state, the end status and the three timestamps answer completely.
type laneTurnSummary struct {
	Ticket string `json:"ticket"`
	State  string `json:"state"`
	// Seq is the turn in the conversation, so a reader of this summary and a
	// reader of the lane's scrollback are talking about the same turn. It is 0
	// before the turn started.
	Seq int `json:"seq"`
	// Status is the turn's end status — ok, error, timeout or canceled — and is
	// absent until the turn has ended. A turn that ended badly is a result, not
	// a missing one, which is why this is carried rather than folded into State.
	Status    string `json:"status,omitempty"`
	QueuedAt  string `json:"queued_at,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
}

// laneTurnPage is this run's recent prompts. The epoch travels with them
// because that is what makes them *this run's*: an answer without it could be
// read as the lane's history, and the lane has no history across a restart —
// the table is in memory and starts empty (turnTicketBook).
type laneTurnPage struct {
	Epoch string            `json:"epoch"`
	Turns []laneTurnSummary `json:"turns"`
	// Kept is how many prompts this run still holds, so a reader can tell a
	// page that is all of them from one that is a window onto more.
	Kept      int  `json:"kept"`
	Truncated bool `json:"truncated"`
}

// recent is this run's most recent prompts, newest first. Newest first because
// a reader asking what the lane is doing is asking about now, and the one entry
// that is certainly interesting — a turn still running — is the latest.
func (b *turnTicketBook) recent(limit int) laneTurnPage {
	b.mu.Lock()
	defer b.mu.Unlock()
	page := laneTurnPage{Epoch: agentEpoch, Turns: []laneTurnSummary{}}
	for n := b.oldest + 1; n <= b.next; n++ {
		if b.byNum[n] != nil {
			page.Kept++
		}
	}
	for n := b.next; n >= b.oldest+1; n-- {
		t := b.byNum[n]
		if t == nil {
			continue
		}
		if len(page.Turns) == limit {
			// More are held than this page carries. Said out loud for the reason
			// the handover sweep says what it left behind: a window that reads as
			// the whole is the one way a bound becomes a wrong answer.
			page.Truncated = true
			break
		}
		page.Turns = append(page.Turns, laneTurnSummary{
			Ticket: formatTurnTicket(n), State: t.state, Seq: t.seq, Status: t.status,
			QueuedAt: t.queuedAt, StartedAt: t.startedAt, EndedAt: t.endedAt,
		})
	}
	return page
}

func serveAgentTurns(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	if !fromLoopback(r) {
		http.Error(w, "a lane's receipts are only for the sidecar beside it", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(c.tickets.recent(turnTicketsReported))
}

// lookup resolves a receipt within this run. The bool reports whether there is
// an entry; the state carries why there is not.
func (b *turnTicketBook) lookup(n uint64) (turnTicket, string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if t := b.byNum[n]; t != nil {
		return *t, t.state
	}
	// A number this run has handed out but no longer keeps, versus one it never
	// handed out at all. Both refuse; they refuse differently because the
	// caller's next move differs.
	if n >= 1 && n <= b.next {
		return turnTicket{n: n}, turnTicketExpired
	}
	return turnTicket{n: n}, turnTicketAbsent
}

// formatTurnTicket is the receipt as its holder sees it: this run, and this
// prompt of it. The epoch is first so that an eye can tell two runs apart.
func formatTurnTicket(n uint64) string {
	return agentEpoch + "-" + strconv.FormatUint(n, 10)
}

// parseTurnTicket splits a receipt and reports whether it belongs to this run.
func parseTurnTicket(raw string) (n uint64, thisRun bool, err error) {
	epoch, number, ok := strings.Cut(strings.TrimSpace(raw), "-")
	if !ok || epoch == "" || number == "" {
		return 0, false, fmt.Errorf("a receipt is <run>-<number>, not %q", raw)
	}
	n, parseErr := strconv.ParseUint(number, 10, 64)
	if parseErr != nil || n == 0 {
		return 0, false, fmt.Errorf("a receipt is <run>-<number>, not %q", raw)
	}
	return n, epoch == agentEpoch, nil
}

// turnTicketAnswer is what a receipt resolves to.
type turnTicketAnswer struct {
	PendingApprovalIDs []string `json:"pending_approval_ids,omitempty"`
	TurnKey            string   `json:"turn_key,omitempty"`
	Ticket             string   `json:"ticket"`
	State              string   `json:"state"`
	Epoch              string   `json:"epoch"`
	// Seq is the turn in the conversation, 0 before it started.
	Seq int `json:"seq"`
	// Status is the turn's end status once it is done.
	Status string `json:"status,omitempty"`
	// Response is that turn's own output, and only that turn's: the bytes the
	// scrollback holds between this turn's output marker and its end marker.
	Response    string `json:"response,omitempty"`
	FinalAnswer string `json:"final_answer,omitempty"`
	// CostUSD is the turn's use at API prices, absent where the workload does
	// not report one.
	CostUSD   *float64 `json:"cost_usd,omitempty"`
	QueuedAt  string   `json:"queued_at,omitempty"`
	StartedAt string   `json:"started_at,omitempty"`
	EndedAt   string   `json:"ended_at,omitempty"`
	// Events is what this turn did, in the facts a reader outside the session
	// may see (turn_public_events.go). EventsCollected false is "this turn was
	// never recorded" — a previous run's receipt, or a turn from before this
	// code — and is a different answer from an empty list.
	Events          []turnPublicEvent `json:"events,omitempty"`
	EventsDropped   int               `json:"events_dropped,omitempty"`
	EventsCollected bool              `json:"events_collected,omitempty"`
}

// attachTurnProgress adds what that turn did, in the facts a reader outside the
// session may see (AC-N16). Only here: this is the read a person's screen makes
// about one named turn, where the sidecar's own /turn hop resolves receipts in
// bulk for the monitor view and has no reader for these.
func (c *claudeWorkload) attachTurnProgress(turn *turnTicketAnswer) {
	turn.Events, turn.EventsDropped, turn.EventsCollected = c.publicTurnEvents(turn.Ticket)
	if turn.State != turnTicketRunning {
		return
	}
	for _, call := range c.toolApprovals.pending(time.Now()) {
		if call.Turn == turn.Seq {
			turn.PendingApprovalIDs = append(turn.PendingApprovalIDs, call.ID)
		}
	}
}

// answerTurnTicket resolves a receipt against this lane.
func (c *claudeWorkload) answerTurnTicket(raw string) (turnTicketAnswer, error) {
	return c.ticketOutcome(raw, true)
}

func (c *claudeWorkload) ticketOutcome(raw string, includeOutput bool) (turnTicketAnswer, error) {
	n, thisRun, err := parseTurnTicket(raw)
	if err != nil {
		return turnTicketAnswer{}, err
	}
	answer := turnTicketAnswer{Ticket: raw, Epoch: agentEpoch}
	if !thisRun {
		// Checked before the table is consulted. The numbers restart with the
		// run, so a stale receipt's number is very likely in range — which is
		// exactly the mix-up this ordering prevents.
		answer.State = turnTicketUnknownRun
		return answer, nil
	}
	ticket, state := c.tickets.lookup(n)
	answer.State, answer.Seq, answer.Status = state, ticket.seq, ticket.status
	if state == turnTicketDone && ticket.status == "ok" {
		answer.FinalAnswer = ticket.finalAnswer
	}
	answer.CostUSD = ticket.costUSD
	answer.QueuedAt, answer.StartedAt, answer.EndedAt = ticket.queuedAt, ticket.startedAt, ticket.endedAt
	if !includeOutput {
		return answer, nil
	}
	switch state {
	case turnTicketRunning, turnTicketDone:
		to := ticket.to
		if state == turnTicketRunning {
			// Still going: everything written so far is this turn's, because
			// nothing else appends to the scrollback while a turn runs.
			to = c.out.size()
		}
		answer.Response = string(c.out.slice(ticket.from, to))
	}
	return answer, nil
}

// publicTurnEvents is one receipt's published list.
//
// It parses the receipt again rather than taking a number from the caller: the
// receipt names the run that issued it, and a number without that name would
// resolve against whichever turn of *this* run happens to hold it. A receipt
// from another run is not collected here — it is gone with its conversation,
// which is the same answer the rest of the ticket path gives.
func (c *claudeWorkload) publicTurnEvents(raw string) ([]turnPublicEvent, int, bool) {
	n, thisRun, err := parseTurnTicket(raw)
	if err != nil || !thisRun {
		return nil, 0, false
	}
	return c.tickets.publicEvents(n)
}

func serveAgentTurn(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	if !fromLoopback(r) {
		http.Error(w, "a lane's receipts are only for the sidecar beside it", http.StatusForbidden)
		return
	}
	if key := r.URL.Query().Get("assignment"); key != "" {
		receipt, ok := c.workerReceipts.lookup(key)
		if !ok {
			http.Error(w, "no receipt for this assignment", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(receipt)
		return
	}
	if r.URL.Query().Has(parentRepliesParam) {
		serveParentReplies(w, c, r.URL.Query().Get(parentRepliesParam))
		return
	}
	raw := r.URL.Query().Get("ticket")
	if r.URL.Query().Has("task_id") {
		ticket, err := directTicketQuery(r.URL.Query(), c.tickets)
		if err != nil || ticket == "" {
			http.Error(w, "parent reply unavailable", http.StatusNotFound)
			return
		}
		answer, err := c.ticketOutcome(ticket, false)
		if err != nil {
			http.Error(w, "invalid parent receipt", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(answer)
		return
	}
	if r.URL.Query().Get("state_only") == "1" {
		answer, err := c.ticketOutcome(raw, false)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"state": answer.State})
		return
	}
	answer, err := c.answerTurnTicket(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(answer)
}
