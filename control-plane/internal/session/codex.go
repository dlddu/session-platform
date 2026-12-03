package session

const (
	// WorkloadTypeCodexManager selects the Codex SDK manager workload
	// (docs/prd/codex-workload.md, AC-J1~J8): a long-lived single session that
	// signs in to ChatGPT itself and whose tool surface is narrowed to
	// conversation, platform plugin skills and the K3s MCP.
	WorkloadTypeCodexManager WorkloadType = "codex-manager"
	// WorkloadTypeCodexTask selects the Codex SDK task workload
	// (docs/prd/codex-task-workload.md, AC-M1~M4): claude-code's tool surface,
	// with the ChatGPT login held by an auth pool slot rather than the session.
	WorkloadTypeCodexTask WorkloadType = "codex-task"

	// legacyWorkloadTypeCodexChat is codex-manager's name between the
	// 2026-11-07 codex split and the 2026-11-17 rename. Unlike the older
	// "codex", it stays accepted on every input path — create requests, tenant
	// grants and stored records — because the callers and the deployed tenant
	// set still name it (AC-J1).
	legacyWorkloadTypeCodexChat WorkloadType = "codex-chat"
	// legacyWorkloadTypeCodex is the name before the 2026-11-07 split. Only
	// session records written before it still carry the name; they are read as
	// codex-manager and the next write stores the new name (AC-J1).
	legacyWorkloadTypeCodex WorkloadType = "codex"
)

// IsCodex reports whether a session of this type runs the Codex SDK runner and
// its loopback K3s MCP sidecar, which is what the plugin refresh needs (AC-J7).
func (w WorkloadType) IsCodex() bool {
	return w == WorkloadTypeCodexManager || w == WorkloadTypeCodexTask
}

// SteerRequest is one mid-turn message and, optionally, the request it is for
// (AC-J9). A caller with one request in flight needs only the text: there is
// one running turn and it is theirs. A caller holding several receipts at once
// — a parent chat conveying an intent to one of the requests it set going —
// names the receipt, and the agent then refuses rather than reaching a
// different request's turn.
type SteerRequest struct {
	Text string
	// Ticket is the receipt the session's write returned for that request.
	Ticket string
	// Seq is that receipt's turn number, when the caller kept it. Zero asks the
	// agent not to check it.
	Seq int
	// Lane is which conversation of a manager pod the receipt belongs to
	// (AC-N11), with the same vocabulary and the same default as the read's:
	// empty is the person's chat, so every client that predates the pair keeps
	// working byte for byte.
	//
	// It travels beside the ticket rather than being derived from it because a
	// receipt is **a lane's** (turn_ticket.go): each lane issues its own
	// numbers, so the same receipt string can name a turn in either one, and a
	// lane guessed wrong would reach the other lane's request. Naming it is
	// what makes "this request and no other" true across lanes.
	Lane Lane
}

// Targeted reports whether this message names a request rather than whichever
// turn happens to be running.
func (r SteerRequest) Targeted() bool { return r.Ticket != "" }

// Steered is what one mid-turn message did (AC-J9). Applied means codex put
// it into the turn that was running; anything else is a rejection with the
// reason the runner reported, so a caller can tell "the turn took it" from
// "it never reached the turn" and queue it behind the turn instead.
//
// A targeted message answers with Target as well, and the two say different
// things: Status is what became of the *delivery*, Target is where the
// *request* stands. Conveying an intent to a running turn is not that turn
// ending, so nothing but Target.EndStatus ever reports an ending.
type Steered struct {
	Status string `json:"status"`
	// ID is the platform's name for this message, carried straight through
	// from the pod. The same name is in the turn's output on the applied
	// marker, so a caller told "applied" can find the place its request was
	// given and attach it there once (AC-J9).
	ID     string `json:"id,omitempty"`
	TurnID string `json:"turnId,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Ticket, when the message named one, is the receipt this answer is about.
	Ticket string `json:"ticket,omitempty"`
	// Replayed marks an identical message for the same receipt answered from
	// the first delivery rather than delivered to the turn a second time.
	Replayed bool         `json:"replayed,omitempty"`
	Target   *SteerTarget `json:"target,omitempty"`
}

// SteerTarget is where the request a message named stands, as the session's
// own run resolves its receipt (AC-J9, AC-N11's receipts).
type SteerTarget struct {
	Ticket string `json:"ticket,omitempty"`
	// Epoch is the run of the session's lane that answered. A receipt from an
	// earlier run resolves to unknown_run rather than to this run's turn of
	// the same number.
	Epoch string `json:"epoch,omitempty"`
	Seq   int    `json:"seq,omitempty"`
	// State is one of running, queued, done, absent, expired, unknown_run.
	State string `json:"state,omitempty"`
	// EndStatus is the target turn's own end status once it is done.
	EndStatus string `json:"endStatus,omitempty"`
}

// SteerStatusApplied is the one status that means the running turn has it.
const SteerStatusApplied = "applied"

// Applied reports whether the running turn took the message.
func (s Steered) Applied() bool { return s.Status == SteerStatusApplied }

// SteerableWorkload reports whether this type's turns take mid-turn messages
// (AC-J9) — the Codex workloads, whose runner speaks the app server's
// turn/steer. claude-code's mid-turn surface is its own (AC-E2 questions and
// tool approvals), not free text.
func SteerableWorkload(t WorkloadType) bool {
	switch t {
	case WorkloadTypeCodexManager, WorkloadTypeCodexTask, legacyWorkloadTypeCodex:
		return true
	default:
		return false
	}
}
