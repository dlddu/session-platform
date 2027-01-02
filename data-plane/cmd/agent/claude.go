package main

import (
	"bytes"
	"container/list"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// Keep the replaceable state tree below the Kubernetes volume mount. Linux
	// refuses to rename an active mount point (EBUSY), while archive restore
	// atomically swaps this directory with a staged sibling.
	defaultClaudeStateDir = "/session/state"
	// defaultClaudeRunnerBinary is what each claude-code turn runs (AC-E2);
	// claudeRunnerBinaryEnv overrides it. The runner finds the Claude Code CLI
	// it drives through CLAUDE_CODE_BIN, default `claude` on PATH.
	defaultClaudeRunnerBinary = "/usr/local/bin/claude-runner"
	claudeRunnerBinaryEnv     = "CLAUDE_RUNNER_BIN"
	platformDefaultModel      = "platform-default"

	claudeRuntimeStateFile = ".session-platform-claude.json"
	claudeSettingsDir      = ".claude"
	claudeSettingsFile     = "settings.json"
	// claudePluginMarketplace is the marketplace every managed plugin comes
	// from; the agent stages the sidecar's seed under this name
	// (stageClaudeMarketplace).
	claudePluginMarketplace = "dlddu-plugins"
	// claudePluginsEnv is a session's own plugin selection (AC-L1), bare
	// names, comma-separated. Unset means no plugins.
	// Keep in sync with control-plane/internal/adapter/k8s
	// (ClaudeCodePluginsEnvVar).
	claudePluginsEnv     = "CLAUDE_CODE_PLUGINS"
	maxClaudePromptBytes = 1 << 20
	// claudeToolApprovalsParam is the /write query parameter that asks for
	// every tool call of this turn to wait for the session owner's decision
	// (AC-E2); the body stays the raw prompt. Keep in sync with
	// control-plane/internal/adapter/agent (ToolApprovalsParam).
	claudeToolApprovalsParam   = "toolApprovals"
	maxClaudeQueuedPrompts     = 64
	maxClaudeQueuedBytes       = 8 << 20
	maxClaudeRunOutputBytes    = 16 << 20
	maxClaudeArchiveBytes      = int64(4 << 30)
	maxClaudeScrollbackBytes   = int64(256 << 20)
	maxClaudeArchiveEntries    = 200_000
	maxClaudeArchivePathBytes  = 4 << 10
	redactedLiteral            = "[REDACTED]"
	claudeCheckpointIDHeader   = "X-Session-Checkpoint-ID"
	claudeRunOutputLimitMarker = "\n[session-platform: invocation output truncated at 16 MiB]\n"
	claudeOutputLimitMarker    = "\n[session-platform: session output limit reached; further prompts are disabled]\n"
	claudeTurnMarkerLead       = "\x1esession-platform "
	claudeTurnSentinel         = '\x1e'

	claudeProcessGroupDrainTimeout      = 5 * time.Second
	defaultClaudeCheckpointDrainTimeout = 5 * time.Minute

	// claudeRunTimeoutEnv is the optional wall-clock cap on one invocation
	// (AC-E2). It has no default: a turn the pod did not cap runs until its
	// own work, the user's interruption or shutdown ends it. A deployment
	// that wants a cap sets this to a positive Go duration.
	claudeRunTimeoutEnv = "CLAUDE_CODE_RUN_TIMEOUT"
)

var (
	claudeManagedTools = []string{"Read", "Write", "Edit", "Glob", "Grep", "Bash"}
	claudeModelPattern = regexp.MustCompile(`^(~[A-Za-z0-9][A-Za-z0-9._:/-]{0,126}|[A-Za-z0-9][A-Za-z0-9._:/-]{0,127})$`)
)

var (
	errClaudeAwaitingRestore = errors.New("claude workload is awaiting restore")
	errClaudeAdmissionClosed = errors.New("claude workload is checkpointing; writes are closed")
	errClaudeQueueFull       = errors.New("claude prompt queue is full")
	errClaudeOutputFull      = errors.New("claude session output limit is reached")
	errClaudeAlreadyReady    = errors.New("claude workload is already restored")
	errClaudeStopping        = errors.New("claude workload is stopping")
	errClaudeCheckpointBusy  = errors.New("claude checkpoint archive is still streaming")
	errClaudeCheckpointID    = errors.New("no matching claude checkpoint")
)

// commandRunner is the process-execution seam for the Claude CLI.
type commandRunner interface {
	Run(ctx context.Context, argv []string, opts runnerOptions) error
}

type runnerOptions struct {
	Dir    string
	Env    []string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

type execCommandRunner struct{}

func (execCommandRunner) Run(ctx context.Context, argv []string, opts runnerOptions) error {
	if len(argv) == 0 || strings.TrimSpace(argv[0]) == "" {
		return errors.New("runner needs an executable")
	}
	// Kept for the agent itself: a tool that outlives its invocation's reaper
	// reparents here rather than leaking out of the pod's process tree, and
	// reclaimClaudeSession below can then wait on it.
	if err := prepareClaudeProcessIsolation(); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate the agent binary for the claude reaper: %w", err)
	}
	// The CLI runs under this invocation's own reaper (claude_reaper_linux.go),
	// never directly: a manager pod's two lanes run concurrently on this one
	// runner, and only a per-invocation subreaper can tell one invocation's
	// detached tools from the other's.
	reaperArgv := claudeReaperArgv(self, argv)
	cmd := exec.CommandContext(ctx, reaperArgv[0], reaperArgv[1:]...)
	cmd.Dir = opts.Dir
	cmd.Env = opts.Env
	cmd.Stdin = opts.Stdin
	cmd.Stdout = opts.Stdout
	cmd.Stderr = opts.Stderr
	// Its own session, whose id is the reaper's pid. That id is this
	// invocation's alone, so the cleanup after Wait reaches this invocation's
	// leftovers and no sibling lane's running CLI.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = claudeProcessGroupDrainTimeout
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		// SIGTERM to the reaper, not SIGKILL to the group: the reaper has to
		// outlive the cancel long enough to kill and wait on this
		// invocation's tools. WaitDelay above is the backstop if it does not,
		// and reclaimClaudeSession below cleans up after that backstop.
		err := syscall.Kill(cmd.Process.Pid, syscall.SIGTERM)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
	err = cmd.Run()
	if cmd.Process != nil {
		if cleanupErr := reclaimClaudeSession(cmd.Process.Pid); cleanupErr != nil {
			err = errors.Join(err, cleanupErr)
		}
	}
	return err
}

type claudeConfig struct {
	StateDir        string
	Model           string
	Binary          string
	RestoreMode     bool
	Runner          commandRunner
	Logger          *slog.Logger
	Redact          []string
	RunTimeout      time.Duration
	RunOutputLimit  int
	ScrollbackLimit int
	// Tools is written into the session HOME on boot.
	Tools toolSurface
	CLI   agentCLI
	// AuthSlot, when set, is the pool slot whose login this session's CLI
	// uses (docs/prd/agent-auth-pool.md, AC-N4).
	AuthSlot *authSlot
	// RunEnv is added to every runner invocation's environment, after the
	// pod's: what one workload (one lane) needs and its sibling must not
	// share, such as codex's telemetry identity.
	RunEnv []string
	// Role is a role session's role source (AC-R1), nil for any other session.
	Role *roleInstructions
	// ScrollbackFile, when set, is where the scrollback is mirrored on the
	// pod's own disk so a container restart resumes it
	// (scrollback_mirror.go). Empty keeps it in memory only.
	ScrollbackFile string
}

// toolSurface is what the platform lets a session's agent reach beyond its own
// filesystem tools. Exactly one form is sanctioned per workload type: the
// Claude CLI (claude-code) takes marketplace plugins (AC-E6), and a type behind
// the approval gate takes its session MCP (docs/prd/approval-gate.md AC-F6) —
// today only minimax-code, which installs it itself (minimax_tools.go).
type toolSurface struct {
	// Plugins are the managed marketplace plugins to enable, as
	// "<name>@dlddu-plugins" (AC-E6; the session's own selection, AC-L1).
	Plugins []string
	// SessionMCP, when set, is the URL of this session's MCP server.
	SessionMCP string
	// SharedDir, when set, is the shared volume this session's MCP writes large
	// approved responses into (AC-F5). The runner carries it through the archive.
	SharedDir string
}

// sessionMCPEndpoint is the URL a client has to POST to, which is not the
// address the control plane injects.
//
// Getting this wrong is silent rather than loud: the pinned CLI answers a 404
// at the MCP endpoint by reporting a server with no tools, not an address it
// could not reach, so the session runs on and the model never reaches the gate.
func (t toolSurface) sessionMCPEndpoint() string {
	if t.SessionMCP == "" {
		return ""
	}
	return t.SessionMCP + sessionMCPPath
}

type claudeRuntimeState struct {
	Version int  `json:"version"`
	HasRun  bool `json:"hasRun"`
}

type promptJob struct {
	prompt string
	// toolApprovals is the write's ask for every tool call of this turn that
	// the platform policy allows to wait for the session owner's decision
	// (AC-E2). The policy's denials stay denials: they are never put to a
	// person.
	toolApprovals bool
	// ticket is the receipt this prompt's write returned, so the turn it
	// becomes can be reported back to whoever queued it (turn_ticket.go).
	ticket  uint64
	turnKey string
	// attachments are the image files this turn shows the model, already
	// validated and resolved to paths by the write that named them
	// (codex_attachments.go). They belong to this turn alone: the runner is
	// handed these paths and the model is given no tool to name another.
	attachments []resolvedAttachment
}

// claudeWorkload owns one session's one-shot Claude invocations. A single
// worker drains the bounded in-memory queue, so two processes never overlap.
type claudeWorkload struct {
	stateDir string
	workDir  string
	homeDir  string
	model    string
	binary   string
	runner   commandRunner
	logger   *slog.Logger
	// toolLog is where this lane's tool calls are logged; nil logs none.
	toolLog *slog.Logger
	redact  []string
	tools   toolSurface
	cli     agentCLI
	out     scrollback
	// scrollbackFile is claudeConfig.ScrollbackFile.
	scrollbackFile string
	// tickets is the receipt book for prompts queued on this lane
	// (turn_ticket.go). It is per-run, like the scrollback the answers live in.
	workerReceipts   workerReceiptIndex
	directDeliveries map[string]queuedTurnReceipt
	directOrder      []string
	tickets          *turnTicketBook
	turnKeys         *turnKeyBook
	authSlot         *authSlot

	// laneRole and peer are this workload's place in a manager pod's pair
	// (manager_lane.go): which lane this is, and the other lane of the same
	// pod. Both are empty or nil on every workload that runs one conversation,
	// which is every type but a paired codex-manager.
	//
	// They exist for the one thing that is neither the pod's nor a lane's
	// alone: the plugin skills. A refresh is one clone of the marketplace, but
	// each lane installs it into its own HOME, so the lane that was asked has
	// to be able to reach the lane that was not. They are wired after both
	// lanes are built (pairManagerLanes) because neither exists when the other
	// is constructed.
	laneRole       string
	personMessages personMessageLog
	peer           *claudeWorkload
	incarnation    string
	peerHeld       bool

	// approvals is what AC-F3's idle exception is decided from.
	approvals approvalWaits
	// questions are the running turn's AskUserQuestion calls waiting on a
	// person (AC-E2).
	questions questionDesk
	// toolApprovals are the running turn's tool calls waiting on the session
	// owner's decision (AC-E2, claude_approvals.go) — not the approval gate's
	// waits above.
	toolApprovals toolApprovalDesk
	// steer carries messages into the running turn on the runner's stdin
	// (AC-J9, codex_steer.go). Open only while a turn runs.
	steer steerDesk

	mu                      sync.Mutex
	cond                    *sync.Cond
	queue                   *list.List
	queuedBytes             int
	ready                   bool
	accepting               bool
	checkpointing           bool
	checkpointReady         bool
	checkpointID            string
	lastAbortedCheckpointID string
	restoring               bool
	// refreshing holds the worker between turns while AC-J7's plugin refresh
	// rewrites the session's skills. It also excludes a refresh this lane did
	// not ask for — the pod's other lane installing a seed into this lane's
	// HOME — so one lane's files are never being written by two syncs at once.
	refreshing bool
	// turnRefreshed is set once the running turn asked for its one refresh
	// (AC-J7); turnRefreshNotice is the transcript line that refresh left,
	// written after the turn's end marker rather than inside its output.
	turnRefreshed     bool
	turnRefreshNotice string
	finished          uint64
	active            bool
	hasRun            bool
	turns             int
	stopping          bool
	runTimeout        time.Duration
	runOutputLimit    int
	scrollbackLimit   int
	runEnv            []string
	// role is nil unless this is a role session (AC-R1).
	role *roleInstructions

	now        func() time.Time
	ctx        context.Context
	cancel     context.CancelFunc
	workerDone chan struct{}
}

func newClaudeWorkload(cfg claudeConfig) (*claudeWorkload, error) {
	stateDir := strings.TrimSpace(cfg.StateDir)
	if stateDir == "" {
		stateDir = defaultClaudeStateDir
	}
	abs, err := filepath.Abs(stateDir)
	if err != nil {
		return nil, fmt.Errorf("resolve claude state dir: %w", err)
	}
	stateDir = filepath.Clean(abs)
	if stateDir == string(filepath.Separator) {
		return nil, errors.New("claude state dir must not be the filesystem root")
	}
	model := cfg.Model
	if model == "" {
		model = platformDefaultModel
	}
	if model != strings.TrimSpace(model) || !claudeModelPattern.MatchString(model) {
		return nil, errors.New("claude model must match the platform model identifier pattern")
	}
	binary := strings.TrimSpace(cfg.Binary)
	if binary == "" {
		binary = defaultClaudeRunnerBinary
	}
	runner := cfg.Runner
	if runner == nil {
		runner = execCommandRunner{}
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	// A zero or negative RunTimeout means no wall-clock cap, not "use a
	// platform-picked one": the turn ends when its work, the user or
	// shutdown ends it.
	runTimeout := cfg.RunTimeout
	if runTimeout < 0 {
		runTimeout = 0
	}
	runOutputLimit := cfg.RunOutputLimit
	if runOutputLimit <= 0 {
		runOutputLimit = maxClaudeRunOutputBytes
	}
	scrollbackLimit := cfg.ScrollbackLimit
	if scrollbackLimit <= 0 {
		scrollbackLimit = int(maxClaudeScrollbackBytes)
	}
	if scrollbackLimit < len(claudeOutputLimitMarker) {
		return nil, errors.New("claude scrollback limit cannot hold its terminal marker")
	}
	if int64(scrollbackLimit) > maxClaudeScrollbackBytes {
		return nil, errors.New("claude scrollback limit exceeds archive maximum")
	}
	cli := cfg.CLI
	if cli == nil {
		cli = claudeCLI{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &claudeWorkload{
		stateDir:        stateDir,
		workDir:         filepath.Join(stateDir, "workspace"),
		homeDir:         filepath.Join(stateDir, "home"),
		model:           model,
		binary:          binary,
		runner:          runner,
		logger:          logger,
		redact:          normaliseRedactionLiterals(cfg.Redact),
		tools:           cfg.Tools,
		cli:             cli,
		authSlot:        cfg.AuthSlot,
		runTimeout:      runTimeout,
		runOutputLimit:  runOutputLimit,
		scrollbackLimit: scrollbackLimit,
		scrollbackFile:  cfg.ScrollbackFile,
		runEnv:          slices.Clone(cfg.RunEnv),
		role:            cfg.Role,
		queue:           list.New(),
		tickets:         newTurnTicketBook(),
		turnKeys:        &turnKeyBook{dir: filepath.Join(stateDir, turnKeyDir)},
		now:             time.Now,
		ctx:             ctx,
		cancel:          cancel,
		workerDone:      make(chan struct{}),
	}
	c.cond = sync.NewCond(&c.mu)

	if cfg.RestoreMode && !awaitsRestore(cfg.RestoreMode, stateDir) {
		logger.Info("restore already applied before this container restart; starting from the restored state", "state_dir", stateDir)
	}
	if !awaitsRestore(cfg.RestoreMode, stateDir) {
		if err := c.ensureStateDirs(); err != nil {
			cancel()
			return nil, err
		}
		hasRun, err := loadClaudeRuntimeState(c.stateDir)
		if err != nil {
			cancel()
			return nil, err
		}
		c.hasRun = hasRun
		c.resumeScrollback()
		c.settleTurnKeys(c.out.snapshot())
		c.ready = true
		c.accepting = true
	}
	go c.runWorker()
	return c, nil
}

func (c *claudeWorkload) ensureStateDirs() error {
	for _, dir := range []string{c.stateDir, c.workDir, c.homeDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create claude state directory %s: %w", dir, err)
		}
	}
	return c.cli.ensureHome(c.homeDir, c.tools)
}

func (c *claudeWorkload) Close() {
	c.mu.Lock()
	if c.stopping {
		c.mu.Unlock()
		<-c.workerDone
		return
	}
	c.stopping = true
	c.accepting = false
	c.cancel()
	c.cond.Broadcast()
	c.mu.Unlock()
	<-c.workerDone
}

// enqueue takes one prompt and returns the receipt for the turn it will become
// (turn_ticket.go). A refusal returns no receipt: there is no turn to ask about,
// and a number handed out for a prompt that was never queued is exactly the
// dangling receipt the ticket book must not have.
func (c *claudeWorkload) enqueue(prompt string, toolApprovals bool) (string, error) {
	receipt, err := c.enqueueWithReceipt(prompt, toolApprovals)
	return receipt.Ticket, err
}

type queuedTurnReceipt struct {
	Status      string `json:"status"`
	Ticket      string `json:"ticket"`
	AcceptedSeq int    `json:"accepted_seq"`
	TurnKey     string `json:"turn_key,omitempty"`
	Replayed    bool   `json:"replayed,omitempty"`
}

func (c *claudeWorkload) enqueueWithReceipt(prompt string, toolApprovals bool) (queuedTurnReceipt, error) {
	return c.enqueueEvent(prompt, toolApprovals, "", "")
}
func (c *claudeWorkload) enqueueEvent(prompt string, toolApprovals bool, key, turnKey string, attachments ...resolvedAttachment) (queuedTurnReceipt, error) {
	if toolApprovals && !c.relaysToolApprovals() {
		return queuedTurnReceipt{}, errToolApprovalsUnsupported
	}
	if len(attachments) > 0 && !c.takesAttachments() {
		return queuedTurnReceipt{}, errAttachmentsUnsupported
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if turnKey != "" && c.ready {
		record, ok, err := c.turnKeys.load(turnKey)
		switch {
		case err != nil:
			return queuedTurnReceipt{}, errors.Join(errTurnKeyStorage, err)
		case ok && record.PromptSHA256 != turnDigest(prompt, attachments):
			return queuedTurnReceipt{}, errTurnKeyReused
		case ok && record.State != turnKeyNotStarted:
			return queuedTurnReceipt{Status: record.State, Ticket: record.Ticket, AcceptedSeq: record.Seq, TurnKey: turnKey, Replayed: true}, nil
		}
	}
	if receipt, ok := c.directDeliveries[key]; key != "" && ok {
		return receipt, nil
	}
	// User input already in the queue can stop or transfer the task.
	// Re-evaluate the hold after that input has run.
	if key != "" && (c.active || c.queue.Len() > 0) {
		return queuedTurnReceipt{}, errDirectParentBusy
	}
	switch {
	case c.stopping:
		return queuedTurnReceipt{}, errClaudeStopping
	case !c.ready:
		return queuedTurnReceipt{}, errClaudeAwaitingRestore
	case !c.accepting:
		return queuedTurnReceipt{}, errClaudeAdmissionClosed
	case c.out.claudeFullAt(c.scrollbackLimit, claudeOutputLimitMarker):
		return queuedTurnReceipt{}, errClaudeOutputFull
	case c.queue.Len() >= maxClaudeQueuedPrompts || c.queuedBytes+len(prompt) > maxClaudeQueuedBytes:
		return queuedTurnReceipt{}, errClaudeQueueFull
	}
	// Taken under the same lock as the queue append, so two writes at once get
	// two receipts and two entries however alike their prompts are.
	queuedAt := c.timestamp()
	ticket := c.tickets.issue(queuedAt)
	receipt := queuedTurnReceipt{Status: "queued", Ticket: formatTurnTicket(ticket), AcceptedSeq: c.turns + c.queue.Len() + 1, TurnKey: turnKey}
	if turnKey != "" {
		// Kept before the prompt is queued: a turn that ran without its record
		// would run again on the caller's resend.
		if err := c.turnKeys.save(turnKeyRecord{Key: turnKey, PromptSHA256: turnDigest(prompt, attachments), Ticket: receipt.Ticket,
			Seq: receipt.AcceptedSeq, State: turnTicketQueued, QueuedAt: queuedAt}); err != nil {
			c.tickets.withdraw(ticket)
			return queuedTurnReceipt{}, errors.Join(errTurnKeyStorage, err)
		}
	}
	c.queue.PushBack(promptJob{prompt: prompt, toolApprovals: toolApprovals, ticket: ticket, turnKey: turnKey, attachments: attachments})
	c.queuedBytes += len(prompt)
	c.cond.Signal()
	if key != "" {
		if c.directDeliveries == nil {
			c.directDeliveries = make(map[string]queuedTurnReceipt)
		}
		if len(c.directOrder) == turnTicketsKept {
			delete(c.directDeliveries, c.directOrder[0])
			c.directOrder = c.directOrder[1:]
		}
		c.directDeliveries[key] = receipt
		c.directOrder = append(c.directOrder, key)
	}
	return receipt, nil
}

// appendPlatformNotice writes one platform-generated in-band marker into the
// same append-only record the agent's own output goes to (AC-F3's approval
// markers today), through the same bounded append as agent output (AC-E3).
//
// It deliberately does not consume the per-invocation output quota: that quota
// is defined over assistant text and diagnostic stderr, and a platform notice
// is neither. It also does not pass through the invocation's redaction sink,
// because a notice is assembled here from a tool name and an external
// identifier and never carries provider or gateway material (AC-F6).
func (c *claudeWorkload) appendPlatformNotice(text string) {
	if c.out.appendClaudeBoundedAt(withoutTurnSentinel([]byte(text)), c.scrollbackLimit, claudeOutputLimitMarker) {
		c.logger.Warn("claude session output limit reached; rejecting new prompts")
	}
}

// Marker grammar and quota exemption: docs/prd/claude-code-workload.md AC-E3.
func (c *claudeWorkload) beginTurn(seq int, prompt string) {
	body := strings.TrimRight(strings.ToValidUTF8(prompt, "\uFFFD"), "\r\n") + "\n"
	redactor := newStreamingRedactor(c.redact)
	redacted := append(redactor.Push(withoutTurnSentinel([]byte(body))), redactor.Finish()...)
	block := claudeTurnMarker("input", seq, "at="+c.timestamp()) + string(redacted) + claudeTurnMarker("output", seq)
	c.appendTurnBlock(block)
}

func (c *claudeWorkload) endTurn(seq int, status string) {
	c.appendTurnBlock(claudeTurnMarker("end", seq, "status="+status, "at="+c.timestamp()))
}

func (c *claudeWorkload) appendTurnBlock(block string) {
	if !c.out.endsWithNewline() {
		block = "\n" + block
	}
	if c.out.appendClaudeBoundedAt([]byte(block), c.scrollbackLimit, claudeOutputLimitMarker) {
		c.logger.Warn("claude session output limit reached; rejecting new prompts")
	}
}

func (c *claudeWorkload) timestamp() string {
	return c.now().UTC().Format(time.RFC3339)
}

// resumeScrollback takes up the scrollback a previous container of this pod
// left in its mirror (scrollback_mirror.go), as a restore takes up the one in
// an archive: same bytes, so every cursor already issued still names them;
// turn numbers carrying on from the last one, so a new turn does not reuse a
// number the scrollback already has; and a turn the old container died in
// closed as canceled, since nothing is running it any more. A mirror that
// cannot be used is dropped and the scrollback starts empty, as it did before
// there was a mirror.
func (c *claudeWorkload) resumeScrollback() {
	if c.scrollbackFile == "" {
		return
	}
	kept, err := readScrollbackMirror(c.scrollbackFile, c.scrollbackLimit)
	if err != nil {
		c.logger.Warn("scrollback mirror unusable; starting with an empty scrollback", "path", c.scrollbackFile, "err", err)
		kept = nil
	}
	if len(kept) > 0 {
		c.out.restore(kept)
		c.turns = bytes.Count(kept, []byte(claudeTurnMarkerLead+"input "))
		c.logger.Info("scrollback kept across a container restart", "bytes", len(kept), "turns", c.turns)
	}
	c.mirrorScrollback(err == nil && len(kept) > 0)
	if seq, open := openTurnSeq(kept); open {
		c.logger.Warn("the previous container ended inside a turn; closing it as canceled", "seq", seq)
		c.endTurn(seq, "canceled")
	}
}

// mirrorScrollback starts keeping the scrollback in its mirror. resumed says
// the mirror already holds it (resumeScrollback just read it from there).
func (c *claudeWorkload) mirrorScrollback(resumed bool) {
	if c.scrollbackFile == "" {
		return
	}
	err := c.out.mirrorTo(c.scrollbackFile, resumed, func(err error) {
		c.logger.Warn("scrollback mirror stopped; a container restart will start an empty scrollback", "path", c.scrollbackFile, "err", err)
	})
	if err != nil {
		c.logger.Warn("scrollback mirror not kept; a container restart will start an empty scrollback", "path", c.scrollbackFile, "err", err)
	}
}

// openTurnSeq reports the last turn of a restored scrollback when it has no end
// marker: the pod that wrote the archive went away mid-turn without closing it
// (docs/prd/claude-code-workload.md AC-E3).
func openTurnSeq(scrollback []byte) (int, bool) {
	lead := []byte(claudeTurnMarkerLead + "input seq=")
	i := bytes.LastIndex(scrollback, lead)
	if i < 0 {
		return 0, false
	}
	digits := scrollback[i+len(lead):]
	n := bytes.IndexAny(digits, " \n")
	if n <= 0 {
		return 0, false
	}
	seq, err := strconv.Atoi(string(digits[:n]))
	if err != nil {
		return 0, false
	}
	end := []byte(claudeTurnMarkerLead + "end seq=" + strconv.Itoa(seq) + " ")
	return seq, !bytes.Contains(scrollback[i:], end)
}

func claudeTurnMarker(kind string, seq int, fields ...string) string {
	return claudeTurnMarkerLead + kind + " seq=" + strconv.Itoa(seq) + strings.Join(append([]string{""}, fields...), " ") + "\n"
}

func withoutTurnSentinel(p []byte) []byte {
	if bytes.IndexByte(p, claudeTurnSentinel) < 0 {
		return p
	}
	return bytes.ReplaceAll(p, []byte{claudeTurnSentinel}, nil)
}

func claudeTurnStatus(err error, timedOut bool) string {
	switch {
	case err == nil || errors.Is(err, exec.ErrWaitDelay):
		return "ok"
	case timedOut:
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "error"
	}
}

func (c *claudeWorkload) runWorker() {
	defer close(c.workerDone)
	for {
		c.mu.Lock()
		for !c.stopping && (!c.ready || c.refreshing || c.queue.Len() == 0) {
			c.cond.Wait()
		}
		if c.stopping {
			c.mu.Unlock()
			return
		}
		elem := c.queue.Front()
		job := elem.Value.(promptJob)
		c.queue.Remove(elem)
		c.queuedBytes -= len(job.prompt)
		resume := c.hasRun
		c.active = true
		c.turnRefreshed = false
		c.turnRefreshNotice = ""
		c.turns++
		seq := c.turns
		toolLog := c.toolLog
		c.mu.Unlock()

		prompt := c.openTurn(seq, job.prompt)
		// Recorded after the input marker and the request are in the buffer, so
		// this turn's answer starts where its own output starts and the request
		// is not quoted back inside it (turn_ticket.go).
		c.tickets.begin(job.ticket, seq, c.out.size(), c.timestamp())
		c.beginTurnKey(job.turnKey, seq)
		output := newClaudeOutputSink(
			&c.out,
			c.redact,
			c.runOutputLimit,
			c.scrollbackLimit,
			func() { c.logger.Warn("claude session output limit reached; rejecting new prompts") },
		)
		stdoutUTF8 := newUTF8NormalizingWriter(output)
		stdout := c.cli.newProjector(stdoutUTF8)
		if recorder, ok := stdout.(turnRecorder); ok {
			// This turn's published events (AC-N16). The sink is bound to the
			// receipt the turn was issued, so a turn's events can only ever
			// land on that turn; marking the ticket is what makes an empty list
			// mean "this turn showed nothing" rather than "nobody recorded it".
			recorder.recordTo(&c.workerReceipts, c.tickets.eventSink(job.ticket), c.timestamp)
			c.tickets.markPublishing(job.ticket)
		}
		stderr := newUTF8NormalizingWriter(output)
		// A workload whose turns take mid-turn messages (AC-J9) gets a pipe
		// on the runner's stdin for as long as the turn runs. The desk holds
		// the write end; closing it at the turn's end is what tells the
		// runner's reader that no more messages are coming.
		var steerIn io.Reader
		closeSteer := func() {}
		if steerer, ok := c.cli.(steerable); ok && steerer.takesSteering() {
			// The desk is opened for this turn's receipt, so a message that
			// names a request can be refused once that request's turn is over
			// rather than written into the next one (steer_target.go).
			stdin, closePipe, err := c.steer.openPipe(job.ticket)
			if err != nil {
				c.logger.Error("open the steering pipe; this turn takes no mid-turn messages", "err", c.redactString(err.Error()))
			} else {
				steerIn = stdin
				if recorder, ok := stdout.(turnRecorder); ok {
					recorder.hearSteerReplies(&c.steer)
				}
				closeSteer = closePipe
			}
		}
		// Only a pod that configured a cap gives the turn a deadline. Without
		// one the turn's context carries cancellation alone — from the
		// workload's own shutdown or from whoever interrupts it — so a healthy
		// turn is never cut off on a clock it did not ask for.
		var (
			runCtx    context.Context
			cancelRun context.CancelFunc
		)
		if c.runTimeout > 0 {
			runCtx, cancelRun = context.WithTimeout(c.ctx, c.runTimeout)
		} else {
			runCtx, cancelRun = context.WithCancel(c.ctx)
		}
		var runnerOut io.Writer = stdout
		closeToolLog := func() {}
		if toolLog != nil {
			tap := newToolLogTap(toolLog.With("turn", seq), c.redactString)
			runnerOut, closeToolLog = io.MultiWriter(stdout, tap), tap.Close
		}
		stopSlotWatch := c.watchAuthSlot()
		argv := c.argv(prompt, resume, job.toolApprovals, job.attachments...)
		// A role session's turn never runs without its role (AC-R1): when the
		// role cannot be read the runner is not started at all.
		roleFile, err := c.role.path(runCtx)
		if err != nil {
			fmt.Fprintf(stderr, "session-platform: the turn did not start because this role session's role could not be read: %s\n", c.redactString(err.Error()))
		} else {
			if roleFile != "" {
				argv = withRoleFile(argv, roleFile)
			}
			err = c.runner.Run(runCtx, argv, runnerOptions{
				Dir:    c.workDir,
				Env:    append(environmentWithHome(c.homeDir), c.runEnv...),
				Stdin:  steerIn,
				Stdout: runnerOut,
				Stderr: stderr,
			})
		}
		closeToolLog()
		timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
		// The runner has exited: nothing can be steered into this turn any
		// more, and whoever still waits is told so.
		closeSteer()
		cancelRun()
		stopSlotWatch()
		c.pushAuthSlot()
		// Flush projector/newline, per-fd UTF-8 tails, redaction tail and the
		// invocation-limit tail before active becomes false. A checkpoint waiting
		// on c.active therefore archives every byte produced by the drained run.
		err = errors.Join(err, stdout.Close())
		err = errors.Join(err, stdoutUTF8.Close())
		err = errors.Join(err, stderr.Close())
		err = errors.Join(err, output.Close())
		turnStatus := claudeTurnStatus(err, timedOut)
		// Either projector knows its turn's final answer; a turn whose output
		// was cut has none the scrollback can stand behind.
		var final turnFinalSource
		if source, ok := stdout.(turnFinalSource); ok && !output.truncated && !output.sessionFull {
			final = source
		}
		var cost *float64
		if source, ok := stdout.(turnCostSource); ok {
			cost = source.turnCostUSD()
		}
		c.finishTicket(job.ticket, seq, turnStatus, final, cost)
		c.finishTurnKey(job.turnKey, job.ticket, turnStatus)
		c.keepParentReply(job.ticket, final)
		c.dropTurnQuestions(seq)
		c.dropTurnToolApprovals(seq)
		c.mu.Lock()
		refreshNotice := c.turnRefreshNotice
		c.turnRefreshNotice = ""
		c.mu.Unlock()
		if refreshNotice != "" {
			c.appendPlatformNotice(refreshNotice)
		}

		// Resume state follows AC-E4. Persist before reporting idle, so a
		// checkpoint cannot archive a stale flag.
		succeeded := err == nil || errors.Is(err, exec.ErrWaitDelay)
		nextHasRun := resume || succeeded
		persistErr := persistClaudeRuntimeState(c.stateDir, nextHasRun)
		c.mu.Lock()
		c.hasRun = nextHasRun
		c.active = false
		c.finished++
		c.cond.Broadcast()
		c.mu.Unlock()

		if err != nil && !errors.Is(err, context.Canceled) {
			c.logger.Warn("claude invocation failed", "err", c.redactString(err.Error()))
		}
		if persistErr != nil {
			c.logger.Error("persist claude runtime state", "err", c.redactString(persistErr.Error()))
		}
	}
}

// openTurn writes the turn's input record and gives the CLI the slot's login
// before the turn runs its prompt.
func (c *claudeWorkload) openTurn(seq int, prompt string) string {
	c.beginTurn(seq, prompt)
	c.pullAuthSlot()
	return prompt
}

// pullAuthSlot gives the CLI the slot's login before it runs (AC-N4). A
// failed copy is logged rather than failing the turn: the CLI then reports
// for itself that it is not signed in.
func (c *claudeWorkload) pullAuthSlot() {
	if c.authSlot == nil {
		return
	}
	if err := c.authSlot.pull(c.homeDir); err != nil {
		c.logger.Error("copy the auth slot login into HOME", "err", c.redactString(err.Error()))
	}
}

func (c *claudeWorkload) pushAuthSlot() {
	if c.authSlot == nil {
		return
	}
	if err := c.authSlot.push(c.homeDir); err != nil {
		c.logger.Error("copy the login back to the auth slot", "err", c.redactString(err.Error()))
	}
}

func (c *claudeWorkload) watchAuthSlot() func() {
	if c.authSlot == nil {
		return func() {}
	}
	return c.authSlot.watch(c.homeDir)
}

// archiveExclusions is what the session archive leaves out of the state tree.
func (c *claudeWorkload) archiveExclusions() []string {
	if c.authSlot == nil {
		return nil
	}
	return []string{c.authSlot.archiveExclusion()}
}

// refreshPlugins is AC-J7: fetch the platform plugins again without leaving
// the conversation. It runs only between turns — never under a running one,
// never with one queued, never during a checkpoint — and holds the worker
// while it rewrites the skills, so a prompt that arrives meanwhile waits.
func (c *claudeWorkload) refreshPlugins() (pluginRefresh, error) {
	refresher, ok := c.cli.(pluginRefresher)
	if !ok {
		return pluginRefresh{}, errPluginRefreshUnsupported
	}
	c.mu.Lock()
	switch {
	case c.stopping:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeStopping
	case !c.ready:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeAwaitingRestore
	case !c.accepting || c.checkpointing:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeAdmissionClosed
	case c.refreshing:
		c.mu.Unlock()
		return pluginRefresh{}, errPluginRefreshRunning
	case c.active || c.queue.Len() != 0:
		c.mu.Unlock()
		return pluginRefresh{}, errPluginRefreshBusy
	}
	c.refreshing = true
	c.mu.Unlock()

	result, peer, err := c.installPodSeed(refresher)

	c.mu.Lock()
	c.refreshing = false
	c.cond.Broadcast()
	c.mu.Unlock()
	if err != nil {
		c.logger.Warn("plugin refresh failed", "err", c.redactString(err.Error()))
		return pluginRefresh{}, err
	}
	c.appendPlatformNotice(pluginRefreshNotice(result, peer))
	return result, nil
}

// installPodSeed is the whole of a refresh after the asking lane's gate has
// let it through: one clone of the marketplace, installed into this lane's HOME
// and into the HOME of the pod's other lane if it has one.
//
// Why one fetch and two installs rather than a refresh per lane: the lanes are
// refreshed so they can be relied on to be reading the same rules, and two
// clones are two revisions the moment the marketplace is pushed to between
// them. One clone cannot disagree with itself.
//
// The caller holds this lane's refreshing flag; the peer's is taken inside
// installPeerSeed. The peer is never required to be idle — a monitor lane's
// round can run far longer than any refresh, and a refresh that waited for it
// would be a refresh that never reached the lane most in need of it.
func (c *claudeWorkload) installPodSeed(refresher pluginRefresher) (pluginRefresh, *laneRefresh, error) {
	seed, err := refresher.fetchPluginSeed()
	if err != nil {
		return pluginRefresh{}, nil, err
	}
	result, err := refresher.installPluginSeed(c.homeDir, seed)
	if err != nil {
		return pluginRefresh{}, nil, err
	}
	peer := c.peer
	if peer == nil {
		return result, nil, nil
	}
	// The asking lane's own entry comes first, so the list reads in the order
	// the installs happened.
	mine := laneRefresh{
		Role: c.laneRole, State: result.State, Revision: result.Revision,
		Added: result.Added, Updated: result.Updated, Removed: result.Removed,
	}
	theirs := peer.installPeerSeed(seed)
	result.Lanes = []laneRefresh{mine, theirs}
	return result, &theirs, nil
}

// installPeerSeed installs a seed the pod's other lane fetched into this lane's
// HOME, and reports what this lane's files became. It never returns an error:
// a peer lane that could not take the seed is a fact about that lane rather
// than a failure of the refresh the other lane asked for, and reporting it as
// one would make a pair with a frozen monitor unable to refresh its parent at
// all. The caller carries it in the result instead, which is the only place
// either lane's real state can be read.
func (c *claudeWorkload) installPeerSeed(seed pluginSeed) laneRefresh {
	lane := laneRefresh{Role: c.laneRole, Added: []string{}, Updated: []string{}, Removed: []string{}}
	refresher, ok := c.cli.(pluginRefresher)
	if !ok {
		lane.State, lane.Error = laneRefreshSkipped, errPluginRefreshUnsupported.Error()
		return lane
	}
	c.mu.Lock()
	var refusal error
	switch {
	case c.stopping:
		refusal = errClaudeStopping
	case !c.ready:
		// A lane awaiting its restore has no HOME to install into yet; the
		// restore seeds it from the marketplace itself (ensureHome).
		refusal = errClaudeAwaitingRestore
	case c.checkpointing:
		refusal = errClaudeAdmissionClosed
	case c.refreshing:
		refusal = errPluginRefreshRunning
	}
	if refusal != nil {
		c.mu.Unlock()
		lane.State, lane.Error = laneRefreshSkipped, c.redactString(refusal.Error())
		c.logger.Info("a lane did not take the pod's plugin refresh", "lane", c.laneRole, "reason", lane.Error)
		return lane
	}
	c.refreshing = true
	c.mu.Unlock()

	result, err := refresher.installPluginSeed(c.homeDir, seed)

	c.mu.Lock()
	c.refreshing = false
	c.cond.Broadcast()
	c.mu.Unlock()
	if err != nil {
		lane.State, lane.Error = laneRefreshFailed, c.redactString(err.Error())
		c.logger.Warn("a lane's plugin install failed", "lane", c.laneRole, "err", lane.Error)
		return lane
	}
	lane.State, lane.Revision = result.State, result.Revision
	lane.Added, lane.Updated, lane.Removed = result.Added, result.Updated, result.Removed
	c.noteRefresh(pluginRefreshNotice(result, nil))
	return lane
}

// noteRefresh puts a refresh's transcript line where this lane's reader will
// see it. A lane between turns gets it straight away; a lane with a turn
// running gets it after that turn's end marker, because a platform line written
// into the middle of a turn's output reads as part of the model's own answer.
// It is added to any line already waiting rather than replacing it: both are
// things that happened to this lane's files.
func (c *claudeWorkload) noteRefresh(notice string) {
	c.mu.Lock()
	if c.active {
		c.turnRefreshNotice += notice
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	c.appendPlatformNotice(notice)
}

// refreshPluginsInTurn is AC-J7: the running turn's own `refresh_skills` call.
// The turn is the caller, so it is the one thing that may be running; it is
// refused while a freeze waits on the turn, under another refresh, and after
// the turn's first attempt, so a model cannot loop the marketplace clone.
func (c *claudeWorkload) refreshPluginsInTurn() (pluginRefresh, error) {
	refresher, ok := c.cli.(pluginRefresher)
	if !ok {
		return pluginRefresh{}, errPluginRefreshUnsupported
	}
	c.mu.Lock()
	switch {
	case c.stopping:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeStopping
	case !c.ready:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeAwaitingRestore
	case !c.active:
		c.mu.Unlock()
		return pluginRefresh{}, errPluginRefreshNoTurn
	case c.checkpointing:
		c.mu.Unlock()
		return pluginRefresh{}, errClaudeAdmissionClosed
	case c.refreshing:
		c.mu.Unlock()
		return pluginRefresh{}, errPluginRefreshRunning
	case c.turnRefreshed:
		c.mu.Unlock()
		return pluginRefresh{}, errPluginRefreshTurnLimit
	}
	c.refreshing = true
	c.turnRefreshed = true
	seq := c.turns
	c.mu.Unlock()

	result, peer, err := c.installPodSeed(refresher)

	c.mu.Lock()
	c.refreshing = false
	// A turn that ended while its refresh ran (a timeout) is no longer there to
	// carry the line, and never saw the result, so the note stays pending.
	sameTurn := c.active && c.turns == seq
	if err == nil && sameTurn {
		c.turnRefreshNotice += pluginRefreshNotice(result, peer)
	}
	c.cond.Broadcast()
	c.mu.Unlock()
	if err != nil {
		c.logger.Warn("in-turn plugin refresh failed", "err", c.redactString(err.Error()))
		return pluginRefresh{}, err
	}
	if !sameTurn {
		c.appendPlatformNotice(pluginRefreshNotice(result, peer))
	}
	return result, nil
}

// pluginRefreshStatus maps a refresh error to the agent route's status.
func pluginRefreshStatus(err error) int {
	switch {
	case errors.Is(err, errPluginRefreshUnsupported):
		return http.StatusNotFound
	case errors.Is(err, errClaudeAwaitingRestore), errors.Is(err, errClaudeStopping):
		return http.StatusServiceUnavailable
	case errors.Is(err, errClaudeAdmissionClosed), errors.Is(err, errPluginRefreshBusy),
		errors.Is(err, errPluginRefreshRunning), errors.Is(err, errPluginRefreshNoTurn):
		return http.StatusConflict
	case errors.Is(err, errPluginRefreshTurnLimit):
		return http.StatusTooManyRequests
	case errors.Is(err, errPluginRefreshFailed):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

// fromLoopback reports whether a request came from inside the pod. The control
// plane and the kubelet reach the agent on the pod IP; only a process sharing
// the pod's network namespace — the skills MCP codex spawns — reaches loopback.
func fromLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// claudeToolApprovalsChosen reads whether a write asked for the owner's
// decision on this turn's tool calls. It is a flag: only "true" asks for it,
// and any other spelling is a mistake rather than a turn that quietly runs
// without it.
func claudeToolApprovalsChosen(query url.Values) (bool, error) {
	switch raw := query.Get(claudeToolApprovalsParam); raw {
	case "":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("%s takes true or nothing", claudeToolApprovalsParam)
	}
}

// argv builds the turn's invocation. enqueue has already refused a turn whose
// CLI cannot relay approvals.
func (c *claudeWorkload) argv(prompt string, resume bool, toolApprovals bool, attachments ...resolvedAttachment) []string {
	if relay, ok := c.cli.(toolApprovalRelay); ok && toolApprovals {
		return relay.argvWithToolApprovals(c.binary, c.model, prompt, resume)
	}
	if len(attachments) > 0 {
		if taker, ok := c.cli.(attachmentCLI); ok {
			return taker.argvWithAttachments(c.binary, c.model, prompt, resume, attachments)
		}
	}
	return c.cli.argv(c.binary, c.model, prompt, resume)
}

// attachmentCLI is a CLI whose turns can show the model an image the write
// named (AC-J5). A workload that does not implement it refuses attachments at
// the write rather than dropping them, so an accepted attachment is never one
// the model will not see.
type attachmentCLI interface {
	argvWithAttachments(binary, model, prompt string, resume bool, attachments []resolvedAttachment) []string
}

// takesAttachments reports whether this workload's turns carry attachments.
func (c *claudeWorkload) takesAttachments() bool {
	_, ok := c.cli.(attachmentCLI)
	return ok
}

// attachmentStore is where this session's attachments live. It is derived from
// the state directory rather than stored, so a restore that replaces the tree
// is picked up without re-wiring.
func (c *claudeWorkload) attachmentStore() attachmentStore {
	return newAttachmentStore(c.stateDir)
}

// claudeRunnerArgv builds one claude-runner invocation (AC-E2). effort is
// AC-E8's session effort, empty for the CLI default. --resume follows AC-E4:
// only after the first successful run; the runner then resumes the session id
// it recorded. Permission mode (always auto), partial messages and the system
// prompt are the runner's, not flags here, so no argv can change them.
//
// questionsURL is this agent on loopback; with it the runner relays the
// model's AskUserQuestion to a person instead of denying it. approvalsURL is
// the same agent, and only the write that chose it gets one: with it every
// tool call the runner's policy allows waits for the session owner's decision.
//
// githubAgent is the agent binary the runner registers as the GitHub
// credentials MCP (AC-E9). That server reaches GitHub tokens only through the
// K3s MCP sidecar, so it rides on k3sMCPURL and is left out without one.
func claudeRunnerArgv(binary, model, effort, k3sMCPURL, githubAgent, questionsURL, approvalsURL, prompt string, resume bool) []string {
	argv := []string{binary}
	if model != "" && model != platformDefaultModel {
		argv = append(argv, "--model", model)
	}
	if effort != "" {
		argv = append(argv, "--effort", effort)
	}
	if k3sMCPURL != "" {
		argv = append(argv, "--k3s-mcp-url", k3sMCPURL)
		if githubAgent != "" {
			argv = append(argv, "--github-credentials-agent", githubAgent)
		}
	}
	if questionsURL != "" {
		argv = append(argv, "--questions-url", questionsURL)
	}
	if approvalsURL != "" {
		argv = append(argv, "--approvals-url", approvalsURL)
	}
	if resume {
		argv = append(argv, "--resume")
	}
	// The option delimiter prevents a prompt beginning with "--" from changing
	// any platform-controlled flag.
	return append(argv, "--", prompt)
}

// beginCheckpoint atomically closes admission and drains all accepted work.
func (c *claudeWorkload) beginCheckpoint(ctx context.Context, requestedID string) ([]byte, string, error) {
	checkpointID, err := claudeCheckpointID(requestedID)
	if err != nil {
		return nil, "", err
	}
	c.mu.Lock()
	stopWake := context.AfterFunc(ctx, func() {
		c.mu.Lock()
		c.cond.Broadcast()
		c.mu.Unlock()
	})
	defer stopWake()
	switch {
	case c.stopping:
		c.mu.Unlock()
		return nil, "", errClaudeStopping
	case !c.ready:
		c.mu.Unlock()
		return nil, "", errClaudeAwaitingRestore
	case !c.accepting || c.checkpointing:
		c.mu.Unlock()
		return nil, "", errClaudeAdmissionClosed
	}
	if ctx.Value(idlePairKey{}) == true {
		if c.laneRole != laneParent || c.peer == nil || c.active || c.refreshing || c.queue.Len() != 0 || !c.peer.mu.TryLock() {
			c.mu.Unlock()
			return nil, "", errClaudeAdmissionClosed
		}
		m := c.peer
		if !m.ready || !m.accepting || m.stopping || m.active || m.refreshing || m.queue.Len() != 0 || m.checkpointing || m.restoring {
			m.mu.Unlock()
			c.mu.Unlock()
			return nil, "", errClaudeAdmissionClosed
		}
		m.accepting = false
		c.peerHeld = true
		m.mu.Unlock()
	}
	c.accepting = false
	c.checkpointing = true
	c.checkpointReady = false
	c.checkpointID = checkpointID
	// A turn waiting on a person would hold the checkpoint for the runner's
	// whole wait; its questions close and the turn goes on without them.
	c.closeQuestionsForCheckpoint()
	c.closeToolApprovalsForCheckpoint()
	for !c.stopping && ctx.Err() == nil && (c.active || c.refreshing || c.queue.Len() != 0) {
		c.cond.Wait()
	}
	if c.stopping {
		c.checkpointing = false
		c.checkpointReady = false
		c.checkpointID = ""
		c.mu.Unlock()
		return nil, "", errClaudeStopping
	}
	if err := ctx.Err(); err != nil {
		c.reopenCheckpointLocked()
		c.mu.Unlock()
		return nil, "", err
	}
	hasRun := c.hasRun
	c.mu.Unlock()
	if err := persistClaudeRuntimeState(c.stateDir, hasRun); err != nil {
		c.abortCheckpoint()
		return nil, "", err
	}
	if err := c.cli.validateState(c.stateDir); err != nil {
		c.abortCheckpoint()
		return nil, "", fmt.Errorf("validate live claude state: %w", err)
	}
	return c.out.snapshot(), checkpointID, nil
}

// autoArchiveTo writes the session's archive for AC-B5 while its pod is being
// removed: the running turn is stopped rather than waited for, prompts not yet
// started are dropped, and the workload accepts nothing afterwards.
func (c *claudeWorkload) autoArchiveTo(ctx context.Context, w io.Writer) (bool, error) {
	c.mu.Lock()
	if c.stopping || !c.ready || c.restoring {
		c.mu.Unlock()
		return true, nil
	}
	c.accepting = false
	dropped := c.queue.Len()
	c.queue.Init()
	c.queuedBytes = 0
	c.closeQuestionsForCheckpoint()
	c.closeToolApprovalsForCheckpoint()
	c.mu.Unlock()
	c.cancel()
	if dropped > 0 {
		c.appendPlatformNotice(fmt.Sprintf("\n[session-platform: the session's pod is being removed — %d queued prompt(s) were not run]\n", dropped))
	}

	settle, cancelSettle := context.WithTimeout(ctx, autoArchiveSettleWait)
	defer cancelSettle()
	c.mu.Lock()
	stopWake := context.AfterFunc(settle, func() {
		c.mu.Lock()
		c.cond.Broadcast()
		c.mu.Unlock()
	})
	for settle.Err() == nil && (c.active || c.refreshing) {
		c.cond.Wait()
	}
	settled := !c.active && !c.refreshing
	hasRun := c.hasRun
	c.mu.Unlock()
	stopWake()
	if settled {
		if err := persistClaudeRuntimeState(c.stateDir, hasRun); err != nil {
			return false, err
		}
	} else {
		c.logger.Warn("the running turn did not stop in time; archiving its state as it is")
	}
	if err := c.cli.validateState(c.stateDir); err != nil {
		return false, fmt.Errorf("validate live state: %w", err)
	}
	return false, writeStateArchiveExcluding(w, c.stateDir, c.tools.SharedDir, c.out.snapshot(), c.archiveExclusions())
}

func claudeCheckpointID(requested string) (string, error) {
	if requested == "" {
		return newClaudeCheckpointID()
	}
	if len(requested) != 32 {
		return "", errClaudeCheckpointID
	}
	decoded, err := hex.DecodeString(requested)
	if err != nil || hex.EncodeToString(decoded) != requested {
		return "", errClaudeCheckpointID
	}
	return requested, nil
}

func newClaudeCheckpointID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate claude checkpoint id: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}

func (c *claudeWorkload) abortCheckpoint() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.checkpointing {
		return
	}
	c.lastAbortedCheckpointID = c.checkpointID
	c.reopenCheckpointLocked()
}

func (c *claudeWorkload) reopenCheckpointLocked() {
	if c.peerHeld {
		c.peer.mu.Lock()
		c.peer.accepting = c.peer.ready && !c.peer.stopping
		c.peer.cond.Broadcast()
		c.peer.mu.Unlock()
		c.peerHeld = false
	}
	c.checkpointing = false
	c.checkpointReady = false
	c.checkpointID = ""
	if c.ready && !c.stopping {
		c.accepting = true
		c.cond.Broadcast()
	}
}

// completeCheckpointStream leaves admission closed until the control plane
// either durably stores the archive and stops the pod, or explicitly aborts.
func (c *claudeWorkload) completeCheckpointStream() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.checkpointing {
		c.checkpointReady = true
		c.accepting = false
	}
}

// abortCompletedCheckpoint is the second phase used when durable storage or
// pod reclamation fails after the response body was consumed. It is idempotent.
func (c *claudeWorkload) abortCompletedCheckpoint(checkpointID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.stopping:
		return errClaudeStopping
	case !c.ready:
		return errClaudeAwaitingRestore
	case checkpointID == "":
		return errClaudeCheckpointID
	case !c.checkpointing:
		// The durable prepare record is written before the request. If the
		// control plane exits before this agent sees it, abort is already done.
		c.lastAbortedCheckpointID = checkpointID
		return nil
	case checkpointID != c.checkpointID:
		return errClaudeCheckpointID
	case !c.checkpointReady:
		return errClaudeCheckpointBusy
	default:
		c.lastAbortedCheckpointID = checkpointID
		c.reopenCheckpointLocked()
	}
	return nil
}

func (c *claudeWorkload) restore(r io.Reader) error {
	c.mu.Lock()
	switch {
	case c.stopping:
		c.mu.Unlock()
		return errClaudeStopping
	case c.ready, c.restoring:
		c.mu.Unlock()
		return errClaudeAlreadyReady
	}
	c.restoring = true
	c.mu.Unlock()

	scrollbackBytes, err := restoreStateArchive(r, c.stateDir, c.tools.SharedDir, c.cli.validateState)
	if err != nil {
		c.finishFailedRestore()
		return err
	}
	if err := c.ensureStateDirs(); err != nil {
		c.finishFailedRestore()
		return err
	}
	hasRun, err := loadRequiredClaudeRuntimeState(c.stateDir)
	if err != nil {
		c.finishFailedRestore()
		return err
	}

	if err := markRestored(c.stateDir); err != nil {
		c.logger.Warn("restore marker not written; a container restart would wait for an archive again", "err", err)
	}
	// The restored state is another run of the session: its turn count starts
	// again from the archive, so a decision taken on what the pre-restore run
	// put up must not land on this one (AC-E2, 「턴 중 도구 승인」).
	c.toolApprovals.rotateEpoch()
	c.out.restore(scrollbackBytes)
	c.mirrorScrollback(false)
	if seq, open := openTurnSeq(scrollbackBytes); open {
		c.logger.Warn("the archive ends inside a turn; closing it as canceled", "seq", seq)
		c.endTurn(seq, "canceled")
	}
	c.settleTurnKeys(scrollbackBytes)
	c.mu.Lock()
	c.turns = bytes.Count(scrollbackBytes, []byte(claudeTurnMarkerLead+"input "))
	c.hasRun = hasRun
	c.ready = true
	c.accepting = true
	c.restoring = false
	c.cond.Broadcast()
	c.mu.Unlock()
	return nil
}

func (c *claudeWorkload) finishFailedRestore() {
	c.mu.Lock()
	c.restoring = false
	c.mu.Unlock()
}

func (c *claudeWorkload) isReady() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ready && !c.stopping
}

func (c *claudeWorkload) redactBytes(p []byte) []byte {
	out := append([]byte(nil), p...)
	for _, literal := range c.redact {
		out = bytes.ReplaceAll(out, []byte(literal), []byte(redactedLiteral))
	}
	return out
}

func (c *claudeWorkload) redactString(s string) string {
	return string(c.redactBytes([]byte(s)))
}

func normaliseRedactionLiterals(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, literal := range in {
		if literal == "" {
			continue
		}
		if _, ok := seen[literal]; ok {
			continue
		}
		seen[literal] = struct{}{}
		out = append(out, literal)
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

func credentialLiteralsFromEnv() []string {
	return normaliseRedactionLiterals([]string{
		os.Getenv("ANTHROPIC_AUTH_TOKEN"),
		os.Getenv("ANTHROPIC_API_KEY"),
		os.Getenv("CLAUDE_CODE_OAUTH_TOKEN"),
		os.Getenv("K3S_MCP_TOKEN"),
	})
}

func environmentWithHome(home string) []string {
	current := os.Environ()
	out := make([]string, 0, len(current)+1)
	for _, item := range current {
		if strings.HasPrefix(item, "HOME=") {
			continue
		}
		out = append(out, item)
	}
	return append(out, "HOME="+home)
}

func persistClaudeRuntimeState(stateDir string, hasRun bool) error {
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create claude state dir: %w", err)
	}
	f, err := os.CreateTemp(stateDir, ".runtime-state-*")
	if err != nil {
		return fmt.Errorf("create claude runtime state: %w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := json.NewEncoder(f).Encode(claudeRuntimeState{Version: 1, HasRun: hasRun}); err != nil {
		f.Close()
		return fmt.Errorf("encode claude runtime state: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("sync claude runtime state: %w", err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(stateDir, claudeRuntimeStateFile)); err != nil {
		return fmt.Errorf("install claude runtime state: %w", err)
	}
	return nil
}

func loadClaudeRuntimeState(stateDir string) (bool, error) {
	f, err := os.Open(filepath.Join(stateDir, claudeRuntimeStateFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open claude runtime state: %w", err)
	}
	return decodeClaudeRuntimeState(f)
}

func loadRequiredClaudeRuntimeState(stateDir string) (bool, error) {
	f, err := os.Open(filepath.Join(stateDir, claudeRuntimeStateFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, errors.New("claude archive is missing runtime state")
	}
	if err != nil {
		return false, fmt.Errorf("open claude runtime state: %w", err)
	}
	return decodeClaudeRuntimeState(f)
}

func decodeClaudeRuntimeState(f *os.File) (bool, error) {
	defer f.Close()
	var state struct {
		Version int   `json:"version"`
		HasRun  *bool `json:"hasRun"`
	}
	decoder := json.NewDecoder(f)
	if err := decoder.Decode(&state); err != nil {
		return false, fmt.Errorf("decode claude runtime state: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return false, errors.New("claude runtime state has trailing JSON")
		}
		return false, fmt.Errorf("decode claude runtime state trailer: %w", err)
	}
	if state.Version != 1 {
		return false, fmt.Errorf("unsupported claude runtime state version %d", state.Version)
	}
	if state.HasRun == nil {
		return false, errors.New("claude runtime state is missing hasRun")
	}
	return *state.HasRun, nil
}

type claudeManagedSettings struct {
	Permissions struct {
		Allow []string `json:"allow"`
	} `json:"permissions"`
	EnabledPlugins map[string]bool `json:"enabledPlugins"`
	// MCPServers is never written. The key stays declared so a settings file
	// that carries it is refused by name (loadClaudeManagedSettings) rather than
	// as an unknown field.
	MCPServers map[string]json.RawMessage `json:"mcpServers,omitempty"`
}

// managedSettingsFor renders the settings a workload type must run with.
func managedSettingsFor(tools toolSurface) claudeManagedSettings {
	settings := claudeManagedSettings{}
	settings.Permissions.Allow = append([]string(nil), claudeManagedTools...)
	settings.EnabledPlugins = map[string]bool{}
	for _, plugin := range tools.Plugins {
		settings.EnabledPlugins[plugin] = true
	}
	return settings
}

// ensureClaudeManagedSettings installs this pod's tool surface into the session
// HOME, or normalises the one an archive brought back: which plugins a session
// runs is the pod's to say (claudePluginsFromEnv), never the archive's.
func ensureClaudeManagedSettings(homeDir string, tools toolSurface) error {
	settingsDir := filepath.Join(homeDir, claudeSettingsDir)
	if err := os.MkdirAll(settingsDir, 0o700); err != nil {
		return fmt.Errorf("create claude settings directory: %w", err)
	}
	settingsPath := filepath.Join(settingsDir, claudeSettingsFile)
	want := managedSettingsFor(tools)
	if _, err := os.Lstat(settingsPath); err == nil {
		settings, err := loadClaudeManagedSettings(homeDir)
		if err != nil {
			return err
		}
		if managedSettingsMatch(settings, want) {
			return nil
		}
		// Keep whatever permissions the archive carried — they are the session's
		// — and re-assert only the platform-managed parts. Snapshots produced
		// before the managed plugin (or before this type existed) land here too.
		settings.EnabledPlugins = want.EnabledPlugins
		for _, allow := range want.Permissions.Allow {
			if !containsString(settings.Permissions.Allow, allow) {
				settings.Permissions.Allow = append(settings.Permissions.Allow, allow)
			}
		}
		return storeClaudeManagedSettings(settingsDir, settingsPath, settings)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return storeClaudeManagedSettings(settingsDir, settingsPath, want)
}

// managedSettingsMatch reports whether the platform-managed parts of settings
// already say what want says.
func managedSettingsMatch(settings, want claudeManagedSettings) bool {
	if len(settings.EnabledPlugins) != len(want.EnabledPlugins) {
		return false
	}
	for name, enabled := range want.EnabledPlugins {
		if settings.EnabledPlugins[name] != enabled {
			return false
		}
	}
	for _, allow := range want.Permissions.Allow {
		if !containsString(settings.Permissions.Allow, allow) {
			return false
		}
	}
	return true
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func storeClaudeManagedSettings(settingsDir, settingsPath string, settings claudeManagedSettings) error {
	f, err := os.CreateTemp(settingsDir, ".settings-*")
	if err != nil {
		return fmt.Errorf("create claude managed settings: %w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := json.NewEncoder(f).Encode(settings); err != nil {
		f.Close()
		return fmt.Errorf("encode claude managed settings: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("sync claude managed settings: %w", err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, settingsPath); err != nil {
		return fmt.Errorf("install claude managed settings: %w", err)
	}
	return nil
}

// validateClaudeManagedSettings insists the session HOME declares the Claude
// CLI's one sanctioned tool surface: marketplace plugins (AC-E6, AC-L1). Archive
// validation runs it, and the pod normalises to its own selection right
// afterwards (ensureClaudeManagedSettings).
func validateClaudeManagedSettings(homeDir string) error {
	settings, err := loadClaudeManagedSettings(homeDir)
	if err != nil {
		return err
	}
	return validateClaudeToolSurface(settings)
}

// validateClaudeToolSurface requires every enabled plugin to be an enabled
// marketplace plugin; a session that chose none has none (AC-L1). Which
// plugins is the pod's to say (ensureClaudeManagedSettings).
func validateClaudeToolSurface(settings claudeManagedSettings) error {
	for name, enabled := range settings.EnabledPlugins {
		if !enabled || !managedClaudePlugin(name) {
			return fmt.Errorf("claude managed settings may only enable %s plugins, got %s", claudePluginMarketplace, name)
		}
	}
	return nil
}

// claudePluginNamePattern mirrors the control plane's session plugin names
// (session.NormalizePlugins) so a selection it accepted is one this pod can
// install and an archive can carry.
var claudePluginNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// managedClaudePlugin reports whether name is a plugin the platform installs:
// one from its own marketplace. Which ones a given session runs is decided by
// the pod (claudePluginsFromEnv), never by an archive.
func managedClaudePlugin(name string) bool {
	plugin, ok := strings.CutSuffix(name, "@"+claudePluginMarketplace)
	return ok && claudePluginNamePattern.MatchString(plugin)
}

// claudePluginsFromEnv resolves the plugins a claude-code pod enables: the
// session's own selection when the control plane passed one (AC-L1), otherwise
// none. The agent installs them from the K3s MCP sidecar's seed
// (claude_plugins.go).
func claudePluginsFromEnv() ([]string, error) {
	raw, set := os.LookupEnv(claudePluginsEnv)
	if !set {
		return nil, nil
	}
	names := strings.Split(raw, ",")
	plugins := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !claudePluginNamePattern.MatchString(name) || seen[name] {
			return nil, fmt.Errorf("%s must be a comma-separated list of distinct plugin names, got %q", claudePluginsEnv, raw)
		}
		seen[name] = true
		plugins = append(plugins, name+"@"+claudePluginMarketplace)
	}
	return plugins, nil
}

// loadClaudeManagedSettings reads and shape-checks the platform-owned settings
// file. The tool surface it belongs to is decided by validateClaudeToolSurface.
func loadClaudeManagedSettings(homeDir string) (claudeManagedSettings, error) {
	var settings claudeManagedSettings
	settingsDir := filepath.Join(homeDir, claudeSettingsDir)
	dirInfo, err := os.Lstat(settingsDir)
	if errors.Is(err, os.ErrNotExist) {
		return settings, errors.New("claude archive is missing managed settings directory")
	}
	if err != nil {
		return settings, err
	}
	if !dirInfo.IsDir() {
		return settings, errors.New("claude managed settings path is not a directory")
	}
	settingsPath := filepath.Join(settingsDir, claudeSettingsFile)
	info, err := os.Lstat(settingsPath)
	if errors.Is(err, os.ErrNotExist) {
		return settings, errors.New("claude archive is missing managed settings")
	}
	if err != nil {
		return settings, err
	}
	if !info.Mode().IsRegular() {
		return settings, errors.New("claude managed settings is not a regular file")
	}
	f, err := os.Open(settingsPath)
	if err != nil {
		return settings, err
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return settings, fmt.Errorf("decode claude managed settings: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return settings, errors.New("claude managed settings has trailing JSON")
		}
		return settings, fmt.Errorf("decode claude managed settings trailer: %w", err)
	}
	allowed := make(map[string]struct{}, len(settings.Permissions.Allow))
	for _, tool := range settings.Permissions.Allow {
		if _, duplicate := allowed[tool]; duplicate {
			return settings, fmt.Errorf("claude managed settings repeats %s permission", tool)
		}
		allowed[tool] = struct{}{}
	}
	for _, tool := range claudeManagedTools {
		if _, ok := allowed[tool]; !ok {
			return settings, fmt.Errorf("claude managed settings is missing %s permission", tool)
		}
	}
	if len(allowed) != len(claudeManagedTools) {
		return settings, errors.New("claude managed settings contains non-platform permissions")
	}
	// An archive carrying none of the managed parts — or the shape of a type
	// this pod is not — is acceptable: the caller rewrites them right after.
	// Something the platform never installs is not.
	for name := range settings.EnabledPlugins {
		if !managedClaudePlugin(name) {
			return settings, fmt.Errorf("claude managed settings enables unmanaged plugin %s", name)
		}
	}
	for name := range settings.MCPServers {
		return settings, fmt.Errorf("claude managed settings registers MCP server %s", name)
	}
	return settings, nil
}

// claudeRoutes serves one agent workload. monitor is the second lane of a
// manager pod, which this pod reports beside the first one so that a reader
// outside the session can see both and the pod they are in (AC-N11,
// manager_lane.go); it is nil for every workload that is the only one in its
// pod, and for the monitor lane's own routes.
func claudeRoutes(logger *slog.Logger, c *claudeWorkload, monitor *claudeWorkload) http.Handler {
	mux := http.NewServeMux()

	// Everything the manager work system serves from an agent — the pod's
	// lanes, the schedule count, the work views — goes on through its one seam
	// (session_work_agent.go), so this server names none of those handlers.
	mountManagerWorkRoutes(mux, c, monitor)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status := "awaiting restore"
		if c.isReady() {
			status = "ok"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": status, "workload": c.cli.workloadName()})
	})

	// AC-F3's idle exception, read side. It stays answerable while the workload
	// is awaiting restore — an unready agent is simply not waiting on anyone.
	mux.HandleFunc("GET "+approvalWaitPath, func(w http.ResponseWriter, _ *http.Request) {
		serveApprovalWait(w, &c.approvals)
	})

	// AC-N4: whether this session's auth slot holds a login, asked by the
	// control plane before it returns the slot to the pool.
	mux.HandleFunc("GET "+authSlotPath, func(w http.ResponseWriter, _ *http.Request) {
		serveAuthSlot(w, c.authSlot)
	})

	// Whether this lane would start a prompt right away, for a sidecar in the
	// same pod (agent_loopback.go). Loopback-only.
	mux.HandleFunc("GET "+agentQueuePath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentQueue(w, r, c)
	})

	// What came of one prompt this lane was given, by the receipt its write
	// returned (AC-N11, turn_ticket.go). Loopback-only: the caller is the
	// sidecar answering the other lane.
	mux.HandleFunc("GET "+agentTurnPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentTurn(w, r, c)
	})

	// This run's recent prompts, for the sidecar assembling the monitor lane's
	// standing (AC-N16, session_work_monitor_view.go). Loopback-only like the
	// receipt route beside it.
	mux.HandleFunc("GET "+agentTurnsPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentTurns(w, r, c)
	})

	mux.HandleFunc("GET /attach", func(w http.ResponseWriter, r *http.Request) {
		if !c.isReady() {
			http.Error(w, "claude workload is awaiting restore", http.StatusServiceUnavailable)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		logger.Info("claude attach stream opened", "remote", r.RemoteAddr)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				logger.Info("claude attach stream closed", "remote", r.RemoteAddr, "reason", c.redactString(err.Error()))
				return
			}
		}
	})

	mux.HandleFunc("POST /write", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxClaudePromptBytes)
		prompt, err := io.ReadAll(r.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "prompt exceeds 1 MiB", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "read prompt: "+c.redactString(err.Error()), http.StatusBadRequest)
			return
		}
		toolApprovals, err := claudeToolApprovalsChosen(r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		key := r.Header.Get("X-Direct-Event")
		if key != "" && (!fromLoopback(r) || len(key) != 64) {
			http.Error(w, "invalid direct event", http.StatusForbidden)
			return
		}
		turnKey, err := turnKeyChosen(r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		attachments, err := attachmentsChosen(c, r.URL.Query()["attachment"])
		if err != nil {
			http.Error(w, c.redactString(err.Error()), attachmentStatus(err))
			return
		}
		receipt, err := c.enqueueEvent(string(prompt), toolApprovals, key, turnKey, attachments...)
		if err != nil {
			switch {
			case errors.Is(err, errAttachmentsUnsupported):
				http.Error(w, err.Error(), attachmentStatus(err))
			case errors.Is(err, errToolApprovalsUnsupported):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, errTurnKeyReused):
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			case errors.Is(err, errTurnKeyStorage):
				http.Error(w, c.redactString(err.Error()), http.StatusInternalServerError)
			case errors.Is(err, errClaudeQueueFull):
				http.Error(w, err.Error(), http.StatusTooManyRequests)
			case errors.Is(err, errClaudeOutputFull):
				http.Error(w, err.Error(), http.StatusInsufficientStorage)
			case errors.Is(err, errClaudeAwaitingRestore), errors.Is(err, errClaudeStopping):
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
			default:
				http.Error(w, err.Error(), http.StatusConflict)
			}
			return
		}
		if !receipt.Replayed {
			n, _, _ := parseTurnTicket(receipt.Ticket)
			c.personMessages.add(personMessage{FromPerson: saidByPerson(r), At: c.timestamp(), Text: strings.ToValidUTF8(string(prompt), "\uFFFD"), Attachments: len(attachments), ticket: n})
		}
		// The receipt travels back with the acceptance, which is what lets the
		// caller stop waiting and still be able to ask later (turn_ticket.go).
		// Every client that predates receipts reads `status` and ignores this.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(receipt)
	})

	// AC-J9: a message for the turn that is running, not for the queue
	// behind it. The answer says applied only when codex took it into that
	// turn; anything else is a rejection with its reason.
	mux.HandleFunc("POST "+steerPath, func(w http.ResponseWriter, r *http.Request) {
		steerer, ok := c.cli.(steerable)
		if !ok || !steerer.takesSteering() {
			http.Error(w, errSteerUnsupported.Error(), http.StatusBadRequest)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxSteerBodyBytes)
		var body struct {
			Text string `json:"text"`
			// The request this message is for, when the caller has more than
			// one in flight and must not reach the wrong one (steer_target.go).
			Ticket string `json:"ticket"`
			Seq    int    `json:"seq"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "read steered message: "+c.redactString(err.Error()), http.StatusBadRequest)
			return
		}
		ticket, seq, err := steerTicketAndSeq(strings.TrimSpace(body.Ticket), body.Seq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Mid-turn delivery carries text only. Rather than put a message into
		// the running turn with its photos stripped, a message that names
		// attachments is refused here; the caller's existing fallback holds the
		// whole message — words and photos — for the next turn (AC-J9).
		if len(r.URL.Query()["attachment"]) > 0 {
			http.Error(w, errAttachmentsOnSteer.Error(), attachmentStatus(errAttachmentsOnSteer))
			return
		}
		outcome, target, err := c.steerTargeted(r.Context(), strings.TrimSpace(body.Text), ticket, seq)
		switch {
		case errors.Is(err, errSteerInvalid), errors.Is(err, errSteerTicketInvalid):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, errSteerNoTurn), errors.Is(err, errSteerTargetNotRunning), errors.Is(err, errSteerTargetMoved):
			// A refusal, not a failure: it carries the target's own state so
			// the caller learns what its receipt came to without asking again —
			// and so that "not delivered" is never read as "ended".
			writeSteerRefusal(w, c.redactString(err.Error()), target)
			return
		case err != nil:
			http.Error(w, c.redactString(err.Error()), http.StatusServiceUnavailable)
			return
		}
		if outcome.applied() && !outcome.Replayed {
			c.personMessages.add(personMessage{FromPerson: saidByPerson(r), At: c.timestamp(), Text: strings.TrimSpace(body.Text)})
		}
		answer := steerAnswer{steerOutcome: outcome}
		if ticket != "" {
			answer.Target = &target
		}
		w.Header().Set("Content-Type", "application/json")
		if !outcome.applied() {
			w.WriteHeader(http.StatusConflict)
		}
		_ = json.NewEncoder(w).Encode(answer)
	})

	mux.HandleFunc("GET /read", func(w http.ResponseWriter, r *http.Request) {
		if !c.isReady() {
			http.Error(w, "claude workload is awaiting restore", http.StatusServiceUnavailable)
			return
		}
		offset := 0
		if value := r.URL.Query().Get("offset"); value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 {
				http.Error(w, "offset must be a non-negative integer", http.StatusBadRequest)
				return
			}
			offset = n
		}
		payload, next := c.out.Since(offset)
		page := map[string]any{"payload": string(payload), "nextOffset": next}
		turnKey, err := turnKeyChosen(r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		raw := r.URL.Query().Get("ticket")
		if turnKey != "" {
			if raw != "" {
				http.Error(w, "name the turn by ticket or by turnKey, not both", http.StatusBadRequest)
				return
			}
			turn, err := c.turnKeyOutcome(turnKey)
			if err != nil {
				http.Error(w, c.redactString(err.Error()), http.StatusInternalServerError)
				return
			}
			c.attachTurnProgress(&turn)
			page["turn"] = turn
		} else if raw != "" {
			turn, err := c.ticketOutcome(raw, false)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			c.attachTurnProgress(&turn)
			page["turn"] = turn
		} else if turns := c.tickets.turnsInPage(offset, next); len(turns) > 0 {
			page["turns"] = turns
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(page)
	})

	mux.HandleFunc("GET /stream", func(w http.ResponseWriter, r *http.Request) {
		if !c.isReady() {
			http.Error(w, "claude workload is awaiting restore", http.StatusServiceUnavailable)
			return
		}
		serveOutputStream(w, r, &c.out)
	})

	mux.HandleFunc("POST "+pluginRefreshPath, func(w http.ResponseWriter, _ *http.Request) {
		result, err := c.refreshPlugins()
		if err != nil {
			http.Error(w, c.redactString(err.Error()), pluginRefreshStatus(err))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	// AC-J7: the skills MCP's refresh_skills, from inside the running turn.
	mux.HandleFunc("POST "+pluginRefreshTurnPath, func(w http.ResponseWriter, r *http.Request) {
		if !fromLoopback(r) {
			http.Error(w, "the in-turn refresh is only for the session's own skills MCP", http.StatusForbidden)
			return
		}
		result, err := c.refreshPluginsInTurn()
		if err != nil {
			http.Error(w, c.redactString(err.Error()), pluginRefreshStatus(err))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	registerQuestionRoutes(mux, c)
	registerToolApprovalRoutes(mux, c)
	registerGitHubCredentialsRoute(mux, c)
	registerAttachmentRoutes(mux, c)

	mux.HandleFunc("POST /checkpoint", func(w http.ResponseWriter, r *http.Request) {
		archive, err := os.CreateTemp("", "claude-checkpoint-*.tar")
		if err != nil {
			http.Error(w, "create checkpoint archive: "+c.redactString(err.Error()), http.StatusInternalServerError)
			return
		}
		name := archive.Name()
		defer os.Remove(name)
		defer archive.Close()

		drainCtx, cancelDrain := context.WithTimeout(r.Context(), defaultClaudeCheckpointDrainTimeout)
		defer cancelDrain()
		if r.Header.Get("X-Session-Idle-Pair") == "required" {
			drainCtx = context.WithValue(drainCtx, idlePairKey{}, true)
		}
		scrollbackBytes, checkpointID, err := c.beginCheckpoint(drainCtx, r.Header.Get(claudeCheckpointIDHeader))
		if err != nil {
			status := http.StatusInternalServerError
			switch {
			case errors.Is(err, errClaudeCheckpointID):
				status = http.StatusBadRequest
			case errors.Is(err, errClaudeAdmissionClosed):
				status = http.StatusConflict
			case errors.Is(err, errClaudeAwaitingRestore), errors.Is(err, errClaudeStopping):
				status = http.StatusServiceUnavailable
			case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
				status = http.StatusRequestTimeout
			}
			http.Error(w, c.redactString(err.Error()), status)
			return
		}
		committed := false
		defer func() {
			if !committed {
				c.abortCheckpoint()
			}
		}()
		if err := writeStateArchiveExcluding(archive, c.stateDir, c.tools.SharedDir, scrollbackBytes, c.archiveExclusions()); err != nil {
			http.Error(w, "build checkpoint archive: "+c.redactString(err.Error()), http.StatusInternalServerError)
			return
		}
		if _, err := archive.Seek(0, io.SeekStart); err != nil {
			http.Error(w, "rewind checkpoint archive: "+c.redactString(err.Error()), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/x-tar")
		w.Header().Set(claudeCheckpointIDHeader, checkpointID)
		if _, err := io.Copy(w, archive); err != nil {
			logger.Error("stream claude checkpoint archive", "err", c.redactString(err.Error()))
			return
		}
		c.completeCheckpointStream()
		committed = true
	})

	mux.HandleFunc("POST /checkpoint/abort", func(w http.ResponseWriter, r *http.Request) {
		if err := c.abortCompletedCheckpoint(r.Header.Get(claudeCheckpointIDHeader)); err != nil {
			status := http.StatusConflict
			if errors.Is(err, errClaudeStopping) || errors.Is(err, errClaudeAwaitingRestore) {
				status = http.StatusServiceUnavailable
			}
			http.Error(w, c.redactString(err.Error()), status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"aborted"}`))
	})

	mux.HandleFunc("POST /restore", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxClaudeArchiveBytes)
		if err := c.restore(r.Body); err != nil {
			switch {
			case errors.Is(err, errClaudeAlreadyReady):
				http.Error(w, c.redactString(err.Error()), http.StatusConflict)
			case errors.Is(err, errClaudeStopping):
				http.Error(w, c.redactString(err.Error()), http.StatusServiceUnavailable)
			default:
				http.Error(w, "restore claude archive: "+c.redactString(err.Error()), http.StatusBadRequest)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"restored"}`))
	})

	return mux
}
