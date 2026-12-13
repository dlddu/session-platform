// Where the monitor lane stands, as a reader outside the session gets it
// (AC-N16).
//
// The pair already does the work: a person's answer is handed to the monitor
// lane the moment it lands (session_work_relay_wake.go), the lane runs it in its
// own conversation, and what lasts is written to the work records. What nobody
// outside the pod could see was the middle of that — whether the lane is working
// right now, what is still owed to it, and what became of one request. The work
// views answer about *tasks*; none of them is about the lane, so an operator's
// only recourse was reading the monitor's transcript and inferring.
//
// So this is one read that answers those three questions and says, for each
// answer, how far it can be trusted. Four distinctions are the whole point of
// the shape, and each is a thing that was previously indistinguishable:
//
//   - **Not paired, versus nothing waiting.** A manager running a single lane
//     has no monitor to be behind; it answers `paired: false` and no queue at
//     all, rather than an empty queue that reads as "the monitor is caught up".
//   - **Idle, versus not observed.** Whether the lane is working is the lane's
//     own answer, and if it does not give one this says so (`observed: false`
//     with the reason). A zero value here would paint an unreachable lane as a
//     resting one — the exact failure an operator opens this to catch.
//   - **Waiting, versus lost with a restart.** A handover the lane took is
//     recorded with the receipt it issued, and a receipt names the run that
//     issued it. When the lane's run has changed, that prompt went with the
//     conversation: it is reported as lost rather than in flight, which is the
//     truth and is also what the next request's sweep will act on.
//   - **What survives a restart, versus what does not.** The queue is rows on
//     the slot's database and comes back. The recent activity is the lane's own
//     in-memory receipts and does not — the lane starts with an empty table and
//     a new run id by design (manager_lane.go). The two travel in separate
//     fields, each saying which it is, because a reader that mixed them would
//     report a restart as work that vanished.
//
// What this is not: it starts nothing, cancels nothing and re-sends nothing. It
// does not even nudge the sweep — every hop it makes is a GET, and the one
// durable table it touches it only reads. Steering a request that is already
// running, and assigning work, are other people's routes; a view that could do
// either would be a second way to do a thing that must happen once.
package main

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
)

const (
	// managerWorkDBWorkMonitorPath is this view's path on the sidecar. Keep in sync
	// with data-plane/cmd/agent (agentWorkMonitorPath derivation) and
	// control-plane/internal/adapter/agent (WorkMonitor).
	managerWorkDBWorkMonitorPath = "/manager-work-db/work/monitor"

	// monitorQueueReported bounds the handover rows one answer carries. A
	// person's requests arrive a human round trip apart and a row leaves as soon
	// as its turn is taken, so a queue near this bound means the lane has been
	// unreachable for a long time — which is precisely what the operator needs
	// to see, so the bound is said rather than hiding the tail.
	monitorQueueReported = 50

	// monitorTicketResolveMax bounds the per-receipt hops one answer makes. A
	// row the lane has taken is deleted the moment its turn starts, so in
	// ordinary running there are none to resolve and almost never more than one
	// or two. The bound exists so that a pathological backlog cannot turn one
	// read into fifty loopback calls; rows past it keep the state the database
	// holds and say the lane was not asked about them.
	monitorTicketResolveMax = 8

	// The outcome of one handover as this view reports it. The first three are
	// the lane's own progress on the prompt, and they are the lane's words
	// (turn_ticket.go) rather than a second vocabulary that could drift.
	monitorOutcomeWaiting = "waiting"
	// monitorOutcomeLost is a prompt that went with a previous run of the lane.
	// The row is still owed and the next request's sweep carries it again; what
	// is lost is the queued prompt, not the request.
	monitorOutcomeLost = "lost_with_lane_restart"
	// monitorOutcomeUnobserved is a row this read could not ask the lane about
	// — the lane did not answer, or the bound above was reached. It is not a
	// state of the handover; it is the absence of an observation, and conflating
	// the two is how a view starts lying.
	monitorOutcomeUnobserved = "unobserved"
)

// monitorLaneStanding is the lane's own answer about itself.
type monitorLaneStanding struct {
	// Observed is whether the lane answered at all. Everything below it is
	// meaningless when this is false, which is why they are omitted rather than
	// zeroed.
	Observed bool `json:"observed"`
	// Unobserved is why there is no answer, in the lane's own words where it
	// gave them. Present only when Observed is false.
	Unobserved string `json:"unobserved,omitempty"`
	// Epoch is the run of the lane this answer is about. A reader that kept the
	// previous one can tell the lane restarted between two reads — which is the
	// only way to learn that from outside, because the lane's conversation and
	// its receipts both start again and neither says it used to be otherwise.
	Epoch string `json:"epoch,omitempty"`
	// Working is a lane that would not start a new prompt immediately: it is
	// running a turn, has one queued, or is held by a checkpoint, a restore or a
	// plugin refresh. It is the negation of the lane's own idle, so the two
	// cannot disagree.
	Working bool `json:"working,omitempty"`
	// Finished is how many turns this run of the lane has completed. It resets
	// with the run, like Epoch, and it is here because it is the cheapest
	// evidence that a lane which looks idle has in fact been doing things.
	Finished uint64 `json:"finished,omitempty"`
}

// monitorHandoverView is one request still owed to the monitor lane.
//
// It names the task and the turn and nothing of the person's words: the words
// are the turn's, and this view's reader can read that turn through the work
// views it already has. A second copy here could disagree with the record.
type monitorHandoverView struct {
	TurnID int64  `json:"turn_id"`
	TaskID string `json:"task_id"`
	// SourceID is the app's own request id, so a reader can line this row up
	// with the request a person sent rather than only with the turn it became.
	SourceID string `json:"source_id,omitempty"`
	// State is the row as the database holds it — pending, delivering or
	// delivered. It is durable and it is what the sweep acts on.
	State string `json:"state"`
	// Outcome is what the lane says became of it, which is a different question
	// from State: a row can be `delivered` in the database and lost in the lane.
	Outcome string `json:"outcome"`
	// Seq is the turn number the prompt became in the lane's conversation, once
	// it started. 0 means it has not started, which for a delivered row means it
	// is still queued behind something.
	Seq int `json:"seq,omitempty"`
	// Attempts is how many hops this handover has taken, so a first delivery is
	// distinguishable from a re-delivery after a lost acknowledgement.
	Attempts   int64  `json:"attempts"`
	RecordedAt string `json:"recorded_at,omitempty"`
}

// monitorQueueView is what is still owed to the lane. It is the durable half of
// this answer: these rows are on the slot's database, so they are here again
// after a restart of either the sidecar or the lane.
type monitorQueueView struct {
	Durable   bool                  `json:"durable"`
	Handovers []monitorHandoverView `json:"handovers"`
	// Waiting, InFlight and Lost are the three counts an operator reads first,
	// and they are deliberately not derivable from a single status: a row the
	// lane holds and a row whose lane is gone are both `delivered` in the
	// database.
	Waiting   int  `json:"waiting"`
	InFlight  int  `json:"in_flight"`
	Lost      int  `json:"lost"`
	Total     int  `json:"total"`
	Truncated bool `json:"truncated"`
}

// monitorActivityView is what this run of the lane has been doing. It is the
// volatile half: the lane keeps its receipts in memory, so a restart empties
// this and Scope says so rather than letting an empty list read as a quiet
// monitor.
type monitorActivityView struct {
	// Scope is always "this_lane_run". It is a constant in the answer rather
	// than a sentence in a document because the one thing a reader must not do
	// is take this list for the monitor's history.
	Scope    string `json:"scope"`
	Observed bool   `json:"observed"`
	// Unobserved is why there is no list. Present only when Observed is false,
	// and distinct from an empty list for the usual reason.
	Unobserved string            `json:"unobserved,omitempty"`
	Turns      []laneTurnSummary `json:"turns"`
	Kept       int               `json:"kept,omitempty"`
	Truncated  bool              `json:"truncated,omitempty"`
}

// monitorLaneView is the whole answer.
type monitorLaneView struct {
	// Paired is whether this session runs a monitor lane at all. False is not a
	// degraded pair: it is a manager with one conversation, which is every
	// session created before the pair and every workload that is not a manager.
	// Everything below is absent for one, rather than empty.
	Paired   bool                 `json:"paired"`
	Lane     *monitorLaneStanding `json:"lane,omitempty"`
	Queue    *monitorQueueView    `json:"queue,omitempty"`
	Activity *monitorActivityView `json:"activity,omitempty"`
}

// monitorActivityScope is Scope's one value. Named so that the app and the
// tests cannot disagree with this file about the spelling.
const monitorActivityScope = "this_lane_run"

// serveWorkMonitor answers where the monitor lane stands.
func (s *managerWorkDB) serveWorkMonitor(w http.ResponseWriter, r *http.Request) {
	if !workViewPreamble(w, r, "the monitor lane view") {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), managerWorkDBCallTimeout)
	defer cancel()
	result, err := s.workMonitorView(ctx)
	writeWorkView(w, s, "monitor lane view", result, err)
}

// workMonitorView assembles the answer: the durable rows first, then the lane's
// own account of itself, then one resolution per row the lane took.
//
// The database is read in a transaction of its own, which is closed before any
// hop is made. Holding the slot's single connection across a loopback call would
// stop every other reader of this database for its duration — the same reason
// the handover sweep does its hops outside its transactions.
func (s *managerWorkDB) workMonitorView(ctx context.Context) (monitorLaneView, error) {
	if !s.wakesMonitorLane() {
		return monitorLaneView{Paired: false}, nil
	}
	db, err := s.handle(ctx)
	if err != nil {
		return monitorLaneView{}, err
	}
	var rows []workWakeIntent
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		var readErr error
		rows, readErr = monitorHandovers(ctx, tx, monitorQueueReported+1)
		return readErr
	}); err != nil {
		return monitorLaneView{}, err
	}
	view := monitorLaneView{Paired: true}
	queue := monitorQueueView{Durable: true, Handovers: []monitorHandoverView{}}
	if len(rows) > monitorQueueReported {
		queue.Truncated = true
		rows = rows[:monitorQueueReported]
	}

	standing := monitorLaneStanding{}
	state, laneErr := s.monitorLane.standing(ctx)
	if laneErr != nil {
		// The reason is carried, not swallowed: an operator looking at a stalled
		// monitor needs to know whether the lane is busy or unreachable, and
		// those read identically without it.
		standing.Unobserved = laneErr.Error()
		s.logger.Info("the monitor lane's standing could not be read", "err", laneErr)
	} else {
		standing.Observed = true
		standing.Epoch = state.Epoch
		standing.Working = !state.Idle
		standing.Finished = state.Finished
	}
	view.Lane = &standing

	resolved := 0
	for _, row := range rows {
		entry := monitorHandoverView{
			TurnID: row.TurnID, TaskID: row.TaskID, SourceID: row.SourceID,
			State: row.State, Attempts: row.Attempts, RecordedAt: row.RecordedAt,
		}
		switch {
		case row.State != workWakeDelivered || row.Ticket == "":
			// Nothing has taken it, or a hop is in flight that has not come back
			// with a receipt. Either way the lane has not got it, which is one
			// answer and the database alone is enough to give it.
			entry.Outcome = monitorOutcomeWaiting
			queue.Waiting++
		case !standing.Observed:
			entry.Outcome = monitorOutcomeUnobserved
		case !ticketBelongsToRun(row.Ticket, standing.Epoch):
			// The run that took this prompt is gone, so the prompt is. This is
			// decided here, from the receipt and the run the lane just named,
			// without asking the lane: the comparison is the whole evidence, and
			// a hop could only confirm it.
			entry.Outcome = monitorOutcomeLost
			queue.Lost++
		case resolved == monitorTicketResolveMax:
			entry.Outcome = monitorOutcomeUnobserved
		default:
			resolved++
			answer, askErr := s.monitorLane.answer(ctx, row.Ticket)
			if askErr != nil {
				entry.Outcome = monitorOutcomeUnobserved
				s.logger.Info("a monitor handover's receipt could not be resolved",
					"turn", row.TurnID, "err", askErr)
				break
			}
			laneState, _ := answer["state"].(string)
			if laneState == "" {
				entry.Outcome = monitorOutcomeUnobserved
				break
			}
			entry.Outcome = laneState
			if seq, ok := answer["seq"].(float64); ok {
				entry.Seq = int(seq)
			}
			switch laneState {
			case turnTicketUnknownRun:
				// The lane's own verdict, and it agrees with the epoch
				// comparison above. Reported under this view's own name so a
				// reader has one word for "gone with the lane" however it was
				// established.
				entry.Outcome = monitorOutcomeLost
				queue.Lost++
			case turnTicketQueued, turnTicketRunning:
				queue.InFlight++
			default:
				// done, absent or expired. The prompt reached a run that is
				// still there, so the row is not lost; it is waiting for the
				// sweep to notice its turn has been taken, or for the monitor's
				// own round.
				queue.InFlight++
			}
		}
		queue.Handovers = append(queue.Handovers, entry)
	}
	queue.Total = len(queue.Handovers)
	view.Queue = &queue

	activity := monitorActivityView{Scope: monitorActivityScope, Turns: []laneTurnSummary{}}
	if !standing.Observed {
		// Not asked at all. The lane that would not say whether it is working
		// will not list what it did either, and a second failed hop would only
		// restate the first.
		activity.Unobserved = standing.Unobserved
	} else if page, turnsErr := s.monitorLane.recentTurns(ctx); turnsErr != nil {
		activity.Unobserved = turnsErr.Error()
		s.logger.Info("the monitor lane's recent turns could not be read", "err", turnsErr)
	} else {
		activity.Observed = true
		activity.Turns = page.Turns
		activity.Kept = page.Kept
		activity.Truncated = page.Truncated
	}
	view.Activity = &activity
	return view, nil
}

// ticketBelongsToRun reports whether a receipt was issued by the run the lane
// is in now.
//
// It compares against the run the lane just named, not against this process's
// own agentEpoch. The sidecar and the lane are two processes with two epochs, so
// parseTurnTicket's "this run" — which is about the caller — would call every
// receipt stale and report a working monitor as a lost one.
func ticketBelongsToRun(ticket, epoch string) bool {
	if strings.TrimSpace(epoch) == "" {
		return false
	}
	issuedBy, _, ok := strings.Cut(strings.TrimSpace(ticket), "-")
	return ok && issuedBy == epoch
}

// monitorHandovers is every handover row this slot holds, oldest turn first —
// which is the order they are owed in.
//
// Unlike openWakeIntents it excludes nothing and filters on no claim lease: a
// row whose claim is live is exactly the one an operator asking "what is being
// delivered right now" wants to see, and a view that hid it would make a
// momentary in-flight hop look like an empty queue.
func monitorHandovers(ctx context.Context, tx *sql.Tx, limit int) ([]workWakeIntent, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT turn_id,task_id,source_id,state,attempts,ticket,recorded_at,claimed_at
		   FROM sp_work_review_answer_wake ORDER BY turn_id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []workWakeIntent{}
	for rows.Next() {
		var intent workWakeIntent
		if err := rows.Scan(&intent.TurnID, &intent.TaskID, &intent.SourceID, &intent.State,
			&intent.Attempts, &intent.Ticket, &intent.RecordedAt, &intent.ClaimedAt); err != nil {
			return nil, err
		}
		out = append(out, intent)
	}
	return out, rows.Err()
}
