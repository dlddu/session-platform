// Where the monitor lane stands, as it leaves the control plane (AC-N16).
//
// The work records answer about tasks. None of them is about the lane that
// writes them, so a person whose answer went to a monitor could see the task
// and not whether anything was looking at it. This read answers that, and the
// shape keeps three distinctions a simpler one would collapse:
//
//   - not paired, versus a resting monitor;
//   - idle, versus not observed;
//   - this run's activity, versus the monitor's history.
//
// In each the wrong reading is the reassuring one, which is why the fields are
// pointers and booleans that say "no answer" rather than zero values that would
// paint an unreachable lane as a resting one. There is no queue of owed
// notices: a review answer notice is one hop the slot does not record.
//
// Keep in step with the slot's own shape
// (data-plane/cmd/agent/session_work_monitor_view.go).
package session

// WorkMonitorView is the whole answer.
//
// Paired false is not a degraded pair: it is a session running one
// conversation, which is every session created before the pair. Everything
// else is then absent rather than empty.
type WorkMonitorView struct {
	Paired   bool                 `json:"paired"`
	Lane     *WorkMonitorLane     `json:"lane,omitempty"`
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
