package session

import (
	"context"
	"fmt"
	"io"
	"regexp"
)

type CreateRequest struct {
	Name string
	// WorkloadType selects the data plane workload (AC-E1). Empty means
	// unspecified and creates a shell session; an unknown value is rejected
	// with ErrInvalidInput (the API maps that to 400).
	WorkloadType WorkloadType
	// Model selects the Claude Code model for this session (AC-E6). Empty means
	// PlatformDefaultModel for claude-code and is invalid when supplied for a
	// shell session. It is immutable after creation.
	Model string
	// Plugins selects the marketplace plugins (AC-L1). nil means the workload
	// type's platform default; a non-nil list replaces it and is validated by
	// NormalizePlugins. It is immutable after creation.
	Plugins []string
	// ReasoningEffort is the session's reasoning effort (AC-E8). Empty leaves
	// it unset; NormalizeReasoningEffort decides which types take one.
	ReasoningEffort string
	// MemoryMultiplier is the memory tier (MemoryMultipliers); 0 means 1. It
	// applies regardless of workload type and changes afterwards only through
	// a restore from snapshot (RestoreOptions).
	MemoryMultiplier int
	// Role starts a role session (AC-R1); TakesRole decides which types may.
	Role bool
	// Tenant names the owning tenant (AC-K2). The API fills it from the
	// caller; the manager stores it verbatim.
	Tenant string
}

// WorkloadPodTarget identifies one incarnation of a workload pod.
type WorkloadPodTarget struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	UID       string `json:"uid"`
	Node      string `json:"node"`
}

// RestoreOptions changes what a restore from snapshot brings back. A nil
// field keeps the value the session already holds.
type RestoreOptions struct {
	// MemoryMultiplier sets the memory tier of the pod the snapshot is
	// restored into and keeps it for later restores. A session that already
	// holds a pod cannot change it: asking for another tier there is
	// ErrInvalidState, asking for the tier it has is a no-op.
	MemoryMultiplier *int
}

// ReadResult is the state-branched result of a Read (AC-C2).
type ReadResult struct {
	Session *Session
	// Path records which state branch served the read (e.g. "active",
	// "idle->active->read", "snapshot->restore->read").
	Path string
	// Payload is workload output accumulated after the requested offset
	// (stdout/stderr merged, order preserved — AC-D3/AC-E3).
	Payload string
	// NextOffset is the cursor to pass as offset on the next Read to receive
	// only new output; offset 0 replays the full history (AC-D3/AC-E3).
	NextOffset int64
	Turn       *TicketTurn
	Turns      []TicketTurn
}

// WriteResult is the state-branched result of a Write (AC-C3).
type WriteResult struct {
	Session *Session
	Path    string
	TurnAcceptance
}

type OutputPage struct {
	Payload    string       `json:"payload"`
	NextOffset int64        `json:"nextOffset"`
	Turn       *TicketTurn  `json:"turn,omitempty"`
	Turns      []TicketTurn `json:"turns,omitempty"`
}

type TurnAcceptance struct {
	Ticket      string `json:"ticket,omitempty"`
	AcceptedSeq int    `json:"accepted_seq,omitempty"`
	// TurnKey is echoed by an agent that kept the key. A write that asked for
	// one and reads none back went to an agent that would queue a resend again.
	TurnKey  string `json:"turn_key,omitempty"`
	Replayed bool   `json:"replayed,omitempty"`
}

// TurnRef names the one turn a read is about, by the receipt its write returned
// or by the key its write carried. The zero value names none.
type TurnRef struct {
	Ticket string
	Key    string
}

var turnKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// CheckTurnKey refuses a key the agent would refuse, before a pod is woken.
func CheckTurnKey(key string) error {
	if key != "" && !turnKeyPattern.MatchString(key) {
		return fmt.Errorf("%w: turnKey must be 1..128 letters, digits, _ or -", ErrInvalidInput)
	}
	return nil
}

type TicketTurn struct {
	PendingApprovalIDs []string `json:"pending_approval_ids,omitempty"`
	TurnKey            string   `json:"turn_key,omitempty"`
	Ticket             string   `json:"ticket"`
	Epoch              string   `json:"epoch"`
	Seq                int      `json:"seq"`
	State              string   `json:"state"`
	Status             string   `json:"status,omitempty"`
	EndedAt            string   `json:"ended_at,omitempty"`
	FinalAnswer        string   `json:"final_answer,omitempty"`
	CostUSD            *float64 `json:"cost_usd,omitempty"`
	// Events is what that turn did, in the few facts a reader outside the
	// session may see (AC-N16): the assistant's own sentences and the display
	// names of the tools it called. It carries no reasoning, no tool arguments
	// or results and no failure text — the pod decides that, and this is a
	// relay (data-plane/cmd/agent/turn_public_events.go).
	//
	// EventsCollected false is "that turn was never recorded" — a receipt from
	// a previous run of the lane, or a turn from before the pod published any
	// of this. It is a different answer from an empty list, and a reader that
	// collapsed the two would report an unrecorded turn as a quiet one.
	Events          []TurnPublicEvent `json:"events,omitempty"`
	EventsDropped   int               `json:"events_dropped,omitempty"`
	EventsCollected bool              `json:"events_collected,omitempty"`
}

// TurnPublicEvent is one of those facts: either a sentence the assistant wrote
// into its own conversation, or a tool call's display name and whether it
// started or failed.
//
// Keep in step with data-plane/cmd/agent/turn_public_events.go — the pod is
// where the classification happens, and widening it here would be widening a
// decision this layer does not make.
type TurnPublicEvent struct {
	// Kind is TurnPublicEventMessage or TurnPublicEventTool.
	Kind string `json:"kind"`
	Text string `json:"text,omitempty"`
	// Truncated says the pod's list cut Text. The lane's own conversation has
	// it whole.
	Truncated bool `json:"truncated,omitempty"`
	// Tool is `<server>.<tool>`, the name the lane's conversation already
	// shows — so the permission that let the lane call it is the permission
	// that lets a reader see the name.
	Tool   string `json:"tool,omitempty"`
	Status string `json:"status,omitempty"`
	At     string `json:"at,omitempty"`
}

// The two kinds and the two tool statuses, named so that a reader and the pod
// cannot disagree about the spelling.
const (
	TurnPublicEventMessage = "message"
	TurnPublicEventTool    = "tool"
	TurnPublicToolStarted  = "started"
	TurnPublicToolFailed   = "failed"
)

// GitHubCredentialsRequest is what to ask the session's K3s MCP for (AC-E10):
// the arguments of its github_app_installation_token tool, passed on as given.
type GitHubCredentialsRequest struct {
	Repositories []string          `json:"repositories,omitempty"`
	Permissions  map[string]string `json:"permissions,omitempty"`
}

// GitHubCredentials is what the session's pod installed: the issued token's
// metadata as the K3s MCP reported it and the files it wrote. Never the token.
type GitHubCredentials struct {
	ExpiresAt           string   `json:"expiresAt,omitempty"`
	RepositorySelection string   `json:"repositorySelection,omitempty"`
	Permissions         string   `json:"permissions,omitempty"`
	Files               []string `json:"files"`
}

// GitHubCredentialsResult is the state-branched result of an install.
type GitHubCredentialsResult struct {
	Session     *Session
	Path        string
	Credentials GitHubCredentials
}

// PluginChanges is what a plugin refresh did inside the session (AC-J7):
// State is "ready", or "unconfigured" when the session has no marketplace;
// the lists name managed skill directories.
type PluginChanges struct {
	State    string   `json:"state"`
	Revision string   `json:"revision,omitempty"`
	Added    []string `json:"added"`
	Updated  []string `json:"updated"`
	Removed  []string `json:"removed"`
	// Lanes is each conversation of the session's pod the refresh installed
	// into, present only for a pod that runs more than one (AC-N11). The pod
	// clones the marketplace once and installs it into every lane, so this is
	// where a lane that did not take it becomes visible; the fields above stay
	// the asking lane's own. Empty means the pod has one conversation and the
	// fields above are the whole answer.
	Lanes []PluginLaneChanges `json:"lanes,omitempty"`
}

// PluginLaneChanges is one lane's share of one refresh. The control plane
// passes it through without interpreting it: which lanes a pod runs is the
// pod's own answer (AC-N11), and a lane's state here is what that lane's
// installed files actually became — "skipped" and "failed" are as real an
// outcome as "ready", and a reader that collapsed them into the session's
// overall state would lose the only signal that two lanes disagree.
type PluginLaneChanges struct {
	Role     string   `json:"role"`
	State    string   `json:"state"`
	Revision string   `json:"revision,omitempty"`
	Added    []string `json:"added"`
	Updated  []string `json:"updated"`
	Removed  []string `json:"removed"`
	Error    string   `json:"error,omitempty"`
}

// PluginRefreshResult is the state-branched result of RefreshPlugins.
type PluginRefreshResult struct {
	Session *Session
	Path    string
	Changes PluginChanges
}

// Manager is the primary port the API depends on. It owns session lifecycle
// and orchestration, delegating to the adapter ports.
//
// AC mapping:
//   - Create    → AC-A1, AC-A2 (provision one dedicated pod, go active),
//     AC-E1 (workload type selection: default shell, immutable afterwards).
//   - Get/List  → V5 (single source of truth for session state).
//   - Read      → AC-C2 plus the workload output cursor (AC-D3/AC-E3).
//   - Stream    → passive, cursor-resumable live workload output. It never
//     restores a snapshot or refreshes idle activity by itself.
//   - Write     → AC-C3 plus shell stdin or queued agent prompt (AC-D2/AC-E2).
//   - Switch    → AC-C4 (free switching; restore snapshot, no-op if active).
//   - Snapshot  → AC-B1 (workload archive + reclaim on idle).
//   - Restore   → AC-B2 (restore the workload into a new pod).
//   - Terminate → AC-A3 (reclaim resources).
//   - Recover   → AC-B4 (put a deleted session back from its last archive).
//   - RefreshPlugins → AC-J7 (fetch a codex-manager or codex-task session's plugin skills again,
//     between turns, keeping its conversation).
//   - Questions/AnswerQuestion → AC-E2 (a claude-code turn's AskUserQuestion,
//     answered by a person while the turn waits).
type Manager interface {
	Create(ctx context.Context, req CreateRequest) (*Session, error)
	Get(ctx context.Context, id string) (*Session, error)
	List(ctx context.Context) ([]*Session, error)
	Read(ctx context.Context, id string, offset int64) (*ReadResult, error)
	Stream(ctx context.Context, id string, offset int64) (io.ReadCloser, error)
	// ReadLane and StreamLane are Read and Stream on one conversation of a
	// manager pod (AC-N11). The parent lane is the session's own output, so
	// they answer exactly as Read and Stream do for it; another lane needs the
	// pod to be running that lane.
	ReadLane(ctx context.Context, id string, lane Lane, offset int64) (*ReadResult, error)
	StreamLane(ctx context.Context, id string, lane Lane, offset int64) (io.ReadCloser, error)
	// SessionLanes reports the conversations this session's pod runs and the
	// pod each runs in — the one answer that says the pair is in one pod. It is
	// passive like the work reads: it starts no turn and restores no snapshot.
	SessionLanes(ctx context.Context, id string) (LanePage, error)
	Write(ctx context.Context, id, payload string) (*WriteResult, error)
	// WriteTurn is Write with what the caller chose for the one turn the
	// write queues (AC-E2).
	WriteTurn(ctx context.Context, id, payload string, opts WriteOptions) (*WriteResult, error)
	Switch(ctx context.Context, id string, opts RestoreOptions) (*Session, error)
	Snapshot(ctx context.Context, id string) (*Session, error)
	ReclaimMonitorWorkloadPod(ctx context.Context, owner, ownerPod, worker, tenant string, target WorkloadPodTarget) (string, error)
	Restore(ctx context.Context, id string) (*Session, error)
	Terminate(ctx context.Context, id string) error
	RefreshPlugins(ctx context.Context, id string) (*PluginRefreshResult, error)
	// Questions lists what a claude-code session's running turn asked a
	// person; AnswerQuestion answers one (AC-E2).
	Questions(ctx context.Context, id string) ([]PendingQuestion, error)
	AnswerQuestion(ctx context.Context, id, questionID string, answers map[string]string) error
	// Steer hands a message to a codex session's running turn instead of the
	// queue behind it (AC-J9). The answer says whether that turn took it.
	Steer(ctx context.Context, id string, req SteerRequest) (Steered, error)
	// ToolApprovals lists the tool calls a claude-code session's running turn
	// put to its owner; DecideToolApproval relays one decision (AC-E2).
	ToolApprovals(ctx context.Context, id string) (ToolApprovalPage, error)
	DecideToolApproval(ctx context.Context, id, approvalID string, decision ToolApprovalDecision) error
	// WorkTasks and WorkTurns read the agreed work records — the task row and
	// the turn row — read only and without waking the session (AC-N9). A
	// task's turns are its history: there is no separate history read, because
	// a past management event was never a turn (AC-N10).
	WorkTasks(ctx context.Context, id string, limit int, afterID, status, sessionID string) (WorkTaskPage, error)
	WorkTurns(ctx context.Context, id, taskID string, cursor WorkTurnCursor, limit int, openOnly bool) (WorkTurnPage, error)
	// CreateReviewAnswer stores one person's request as the next turn of a
	// task. It writes no task field and starts no turn of the session's own:
	// the parent finds it when it next reads the task's open turns (AC-N10).
	CreateReviewAnswer(ctx context.Context, id string, in ReviewAnswerInput) (ReviewAnswerStored, error)
	// WorkMonitor reads where the session's monitor lane stands — whether it is
	// working, what is still owed to it, and what became of each request
	// (AC-N16). It is about the lane rather than the records, and it is the
	// same kind of read: nothing is started, cancelled or re-sent.
	WorkMonitor(ctx context.Context, id string) (WorkMonitorView, error)
	// Recover calls admit with the recovered record before anything is
	// written, so the caller decides who may see it (AC-K2).
	Recover(ctx context.Context, id string, opts RestoreOptions, admit func(*Session) error) (*Session, error)
}
