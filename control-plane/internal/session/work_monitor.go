// Where the monitor lane stands, as it leaves the control plane (AC-N16).
//
// The work records answer about tasks. None of them is about the lane that
// writes them, so a person whose request went to a monitor could see the task
// sitting in review and not whether anything was looking at it. This is the one
// read that answers that, and the whole point of the shape is four distinctions
// a simpler one would collapse:
//
//   - not paired, versus a monitor with nothing waiting;
//   - idle, versus not observed;
//   - waiting on the lane, versus lost when the lane restarted;
//   - what survives a restart, versus what does not.
//
// Each is a thing that reads identically without the distinction, and in every
// case the wrong reading is the reassuring one — which is why the fields are
// pointers and booleans that say "no answer" rather than zero values that would
// paint an unreachable lane as a resting one.
//
// Keep in step with the slot's own shape
// (data-plane/cmd/agent/session_work_monitor_view.go).
package session

// WorkMonitorView is the whole answer.
//
// Paired false is not a degraded pair: it is a session running one
// conversation, which is every session created before the pair. Everything
// else is then absent rather than empty, because an empty queue would read as
// a monitor that is caught up.
type WorkMonitorView struct {
	Paired   bool                 `json:"paired"`
	Lane     *WorkMonitorLane     `json:"lane,omitempty"`
	Queue    *WorkMonitorQueue    `json:"queue,omitempty"`
	Activity *WorkMonitorActivity `json:"activity,omitempty"`
}

// WorkMonitorLane is the lane's own answer about itself. Observed false means
// the lane did not give one, and Unobserved carries why: a reader that showed
// the zero value instead would report an unreachable monitor as a resting one,
// which is the exact failure this view exists to catch.
type WorkMonitorLane struct {
	Observed   bool   `json:"observed"`
	Unobserved string `json:"unobserved,omitempty"`
	// Epoch is the run of the lane this answer is about. Two reads that name
	// different runs are the only way to learn from outside that the lane
	// restarted — its conversation and its receipts both start again, and
	// neither says it used to be otherwise.
	Epoch string `json:"epoch,omitempty"`
	// Working is a lane that would not start a new prompt immediately: running
	// a turn, holding one queued, or held by a checkpoint or a restore.
	Working bool `json:"working,omitempty"`
	// Finished is how many turns this run has completed. It resets with the
	// run, like Epoch.
	Finished uint64 `json:"finished,omitempty"`
}

// WorkMonitorQueue is what is still owed to the lane — the durable half of the
// answer, since these rows are on the slot's volume and come back after a
// restart of either the lane or the sidecar.
type WorkMonitorQueue struct {
	Durable   bool                  `json:"durable"`
	Handovers []WorkMonitorHandover `json:"handovers"`
	// The three counts a reader shows first. They are deliberately not
	// derivable from one status: a row the lane is holding and a row whose lane
	// is gone are both `delivered` in the database.
	Waiting   int  `json:"waiting"`
	InFlight  int  `json:"in_flight"`
	Lost      int  `json:"lost"`
	Total     int  `json:"total"`
	Truncated bool `json:"truncated"`
}

// WorkMonitorHandover is one request still owed to the lane.
//
// It names the task and the turn and none of the person's words: the words are
// the turn's, and a reader of this has the work views to read that turn with. A
// second copy here could disagree with the record.
type WorkMonitorHandover struct {
	TurnID int64  `json:"turn_id"`
	TaskID string `json:"task_id"`
	// SourceID is the caller's own request id, so a row lines up with the
	// request a person sent rather than only with the turn it became.
	SourceID string `json:"source_id,omitempty"`
	// State is the row as the database holds it, and is what the handover sweep
	// acts on. Outcome is what the lane says became of it — a different
	// question, and the reason both are carried.
	State   string `json:"state"`
	Outcome string `json:"outcome"`
	// Seq is the turn the prompt became in the lane's conversation once it
	// started; 0 is "not started", which for a delivered row means it is queued
	// behind something.
	Seq int `json:"seq,omitempty"`
	// Attempts distinguishes a first delivery from a re-delivery after a lost
	// acknowledgement.
	Attempts   int64  `json:"attempts"`
	RecordedAt string `json:"recorded_at,omitempty"`
}

// WorkMonitorActivity is what this run of the lane has been doing — the
// volatile half. The lane keeps its receipts in memory, so a restart empties
// this, and Scope says so rather than letting an empty list read as a quiet
// monitor.
type WorkMonitorActivity struct {
	// Scope is always WorkMonitorActivityScope. It travels in the answer rather
	// than living in a document because the one thing a reader must not do is
	// take this list for the monitor's history.
	Scope      string            `json:"scope"`
	Observed   bool              `json:"observed"`
	Unobserved string            `json:"unobserved,omitempty"`
	Turns      []WorkMonitorTurn `json:"turns"`
	Kept       int               `json:"kept,omitempty"`
	Truncated  bool              `json:"truncated,omitempty"`
}

// WorkMonitorTurn is one prompt of this run of the lane: what became of it, not
// what it said.
//
// There is no output and no final answer here, and that is the same rule the
// work views keep rather than a size limit — the record is the one copy. What
// the monitor decided lives in the work records it wrote, and the turn's own
// words are in its conversation; a third copy could disagree with either.
type WorkMonitorTurn struct {
	Ticket string `json:"ticket"`
	State  string `json:"state"`
	// Seq is the turn in the lane's conversation, so a reader of this and a
	// reader of that conversation are talking about the same turn.
	Seq int `json:"seq,omitempty"`
	// Status is the turn's end status and is absent until it has ended. A turn
	// that ended badly is a result, not a missing one, which is why it is here
	// rather than folded into State.
	Status    string `json:"status,omitempty"`
	QueuedAt  string `json:"queued_at,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
	EndedAt   string `json:"ended_at,omitempty"`
}

// WorkMonitorActivityScope is Scope's one value — the lane's current run and
// nothing before it.
const WorkMonitorActivityScope = "this_lane_run"

// The outcomes one handover is reported in. The first group is the lane's own
// vocabulary for a prompt it holds (queued, running, done and the rest), which
// is carried through as the lane said it rather than translated into a second
// set of words that could drift.
//
// Keep in step with data-plane/cmd/agent/session_work_monitor_view.go.
const (
	// WorkMonitorOutcomeWaiting is a row nothing has taken yet.
	WorkMonitorOutcomeWaiting = "waiting"
	// WorkMonitorOutcomeLost is a prompt that went with a previous run of the
	// lane. The row is still owed and the next sweep carries it again: what is
	// lost is the queued prompt, not the request.
	WorkMonitorOutcomeLost = "lost_with_lane_restart"
	// WorkMonitorOutcomeUnobserved is a row the read could not ask the lane
	// about. It is not a state of the handover — it is the absence of an
	// observation, and conflating the two is how a view starts lying.
	WorkMonitorOutcomeUnobserved = "unobserved"
)
