// Package service wires the adapter ports together into a concrete
// session.Manager: the uniform "resume-on-access" rule for non-active access
// (AC-C2/AC-C3), and IdleReaper as the idle->snapshot trigger (AC-B1).
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/store"
)

// Service is the concrete Manager. It owns no workload itself (AC-A1).
type Service struct {
	orch               k8s.PodOrchestrator
	store              store.StateStore
	ckpts              map[session.WorkloadType]archive.Checkpointer
	agent              agent.Client
	now                func() time.Time // injectable clock for tests
	leaseRenewInterval time.Duration
	// authPools are the login slot pools by the type that leases from them
	// (AC-N2): codex-task and codex-manager.
	authPools map[session.WorkloadType]k8s.AuthPool
	manifests SessionManifests
	// autoArchives enables AC-B5; autoTargets is the URL each live pod holds.
	autoArchives AutoArchives
	autoTargets  autoArchiveTargets
	rounds       provisioningRounds
	// log and metrics record what a provisioning round did. Session and pod
	// identifiers go to log only — see internal/observability on why they are
	// not label values.
	log     *slog.Logger
	metrics *observability.Metrics
}

// WithObservability replaces the logger and attaches a metrics registry to the
// provisioning rounds. Either may be nil: a nil logger falls back to
// slog.Default and a nil registry discards its observations.
func WithObservability(log *slog.Logger, m *observability.Metrics) Option {
	return func(s *Service) {
		if log != nil {
			s.log = log
		}
		s.metrics = m
	}
}

// SessionManifests keeps each session's manifest in durable storage beside its
// archives (AC-B4). Nil disables both writing and recovery.
type SessionManifests interface {
	PutManifest(ctx context.Context, m session.Manifest) error
	// GetManifest returns session.ErrNotFound when the id has no manifest.
	GetManifest(ctx context.Context, id string) (*session.Manifest, error)
	// DeleteSessionObjects removes the session's manifest and archives.
	DeleteSessionObjects(ctx context.Context, id string) error
}

// WithSessionManifests records a manifest on every committed snapshot and
// enables Recover.
func WithSessionManifests(m SessionManifests) Option {
	return func(s *Service) { s.manifests = m }
}

const defaultLeaseRenewInterval = 5 * time.Second

// defaultLeaseDuration mirrors the ConfigMap store's own validity. It is only
// the fallback for a store that does not report its lease duration; the real
// value comes from the adapter through leaseDurationReporter.
const defaultLeaseDuration = 15 * time.Second

// leaseRenewSafetyMaxMargin caps what is cut off the end of every retry
// budget. A round cannot see the clock of the replica that would take its
// lease over, nor whether a renewal it stopped waiting for is still in flight,
// so it stops using the lease some margin before the lease would expire. The
// margin is a fifth of the validity up to this cap, so a short lease keeps a
// usable retry window instead of being consumed entirely by the margin.
const leaseRenewSafetyMaxMargin = 3 * time.Second

// leaseSafetyMargin is how much of leaseDur a round refuses to spend.
func leaseSafetyMargin(leaseDur time.Duration) time.Duration {
	if m := leaseDur / 5; m < leaseRenewSafetyMaxMargin {
		return m
	}
	return leaseRenewSafetyMaxMargin
}

const (
	leaseRenewMinBackoff      = 250 * time.Millisecond
	leaseRenewMaxBackoffShift = 3
)

// The two verdicts that end a round. Everything else a renewal can return is
// unconfirmed — a fact about the request, not about ownership — and is retried.
var (
	// errLeaseOwnershipLost means the Lease was read and someone else holds it.
	errLeaseOwnershipLost = errors.New("lease ownership lost")
	// errLeaseValidityLost means ownership is still unknown and the window in
	// which it would have been safe to assume it has passed.
	errLeaseValidityLost = errors.New("lease validity elapsed without a confirmed renewal")
)

// createRoundTimeout backstops a Create detached from its caller: a helper pod
// and a workload pod at the orchestrator's 5-minute ready bound each, plus the
// reachability check, fit well inside it.
const createRoundTimeout = 15 * time.Minute

// restoreRoundTimeout backstops a Restore detached from its caller, for the
// same reason and with the same budget as createRoundTimeout: the pods' ready
// bounds, the archive download and the agent's own restore work fit inside it.
const restoreRoundTimeout = 15 * time.Minute

// snapshotRoundTimeout backstops a Snapshot detached from its caller: the
// agent's five-minute drain, building and streaming the archive, and the
// upload fit inside it.
const snapshotRoundTimeout = 15 * time.Minute

type agentCheckpointAborter interface {
	AbortCheckpoint(context.Context, string, string) error
}

// approvalWaitReporter answers whether a session is blocked on a human (AC-F3).
type approvalWaitReporter interface {
	AwaitingApproval(context.Context, string) (bool, error)
}

// scheduleReporter answers how many schedules a codex session's scheduler
// holds (docs/prd/session-scheduler.md AC-P3).
type scheduleReporter interface {
	ActiveSchedules(context.Context, string) (int, error)
}

// Option customises workload-specific service behaviour.
type Option func(*Service)

// WithWorkloadCheckpointer installs the snapshot strategy for a workload. Each
// type has its own archive gate, so one type's strategy never depends on
// another's being enabled (AC-E5).
func WithWorkloadCheckpointer(workload session.WorkloadType, ckpt archive.Checkpointer) Option {
	return func(s *Service) {
		if ckpt != nil {
			s.ckpts[workload] = ckpt
		}
	}
}

// WithAuthPool makes sessions of the type lease a login slot from pool for
// as long as they have a pod (AC-N2, AC-N3).
func WithAuthPool(workload session.WorkloadType, pool k8s.AuthPool) Option {
	return func(s *Service) {
		if pool != nil {
			s.authPools[workload] = pool
		}
	}
}

// WithClock replaces the service clock, which a test must own to pin AC-F3's
// idle exception (docs/test/approval-gate.md scenario 5).
func WithClock(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// WithLeaseRenewInterval overrides the heartbeat cadence for long snapshot
// transactions. It has to stay well inside the store's Lease duration, or a
// still-running side effect outlives its own ownership token.
func WithLeaseRenewInterval(interval time.Duration) Option {
	return func(s *Service) {
		if interval > 0 {
			s.leaseRenewInterval = interval
		}
	}
}

// New builds a Service from its adapter ports.
func New(orch k8s.PodOrchestrator, store store.StateStore, ckpt archive.Checkpointer, agent agent.Client, opts ...Option) *Service {
	s := &Service{
		orch: orch, store: store, agent: agent,
		ckpts:              map[session.WorkloadType]archive.Checkpointer{session.WorkloadTypeShell: ckpt},
		authPools:          map[session.WorkloadType]k8s.AuthPool{},
		now:                func() time.Time { return time.Now().UTC() },
		leaseRenewInterval: defaultLeaseRenewInterval,
		log:                slog.Default(),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

var _ session.Manager = (*Service)(nil)

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// renewLeaseContext keeps a long round's occupancy Lease alive. It cancels the
// operation context only for the two verdicts that make continuing unsafe —
// ownership demonstrably lost, or the validity window gone without a confirmed
// renewal — so the durable transaction is left for the new holder. An
// unconfirmed renewal is neither, and is retried inside the validity the round
// already holds.
func (s *Service) renewLeaseContext(parent context.Context, id, token string) (context.Context, func() error) {
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	renewErr := make(chan error, 1)
	stop := make(chan struct{})
	leaseDur := s.leaseDuration()
	go func() {
		defer close(done)
		ticker := time.NewTicker(s.leaseRenewInterval)
		defer ticker.Stop()
		// Lock returned a freshly written Lease, so the first window starts here.
		confirmed := s.now()
		for {
			select {
			case <-ctx.Done():
				return
			case <-stop:
				return
			case <-ticker.C:
			}
			err := s.renewWithinLease(ctx, id, token, leaseDur, &confirmed)
			if err == nil {
				continue
			}
			// stopRenewal and a cancelled parent are normal shutdown, not a verdict.
			select {
			case <-stop:
				return
			default:
			}
			if ctx.Err() != nil {
				return
			}
			renewErr <- err
			cancel()
			return
		}
	}()
	var stopped bool
	return ctx, func() error {
		if !stopped {
			close(stop)
			cancel()
			stopped = true
		}
		<-done
		select {
		case err := <-renewErr:
			return err
		default:
			return nil
		}
	}
}

// renewWithinLease retries an unconfirmed renewal until the lease the round
// already holds runs out, and never a moment longer.
//
// The budget is anchored on `confirmed` — the instant *before* the last
// renewal the API server acknowledged. Anchoring there rather than on the
// clock after it keeps the window no longer than the real one: the RenewTime
// the other replicas read is at or after that instant, so a slow success can
// only make this estimate more pessimistic, never optimistic. Retrying moves
// nothing — only an acknowledged renewal advances the anchor, so a round can
// never talk itself into a longer lease than the store granted.
//
// The margin covers what this process cannot observe: clock skew against the
// replica that would take the lease over, and the flight time of a renewal the
// API server may still be applying when we stop waiting for it.
func (s *Service) renewWithinLease(ctx context.Context, id, token string, leaseDur time.Duration, confirmed *time.Time) error {
	// lastErr is carried so the closing verdict still names what actually went
	// wrong. A caller matching on the store's error has to keep matching once
	// the retry sits between it and the round.
	var lastErr error
	for attempt := 0; ; attempt++ {
		deadline := confirmed.Add(leaseDur - leaseSafetyMargin(leaseDur))
		attemptStart := s.now()
		if !attemptStart.Before(deadline) {
			return validityLost(id, *confirmed, attemptStart, leaseDur, lastErr)
		}
		budget := deadline.Sub(attemptStart)
		if budget > s.leaseRenewInterval {
			budget = s.leaseRenewInterval
		}
		renewCtx, renewCancel := context.WithTimeout(ctx, budget)
		err := s.store.Renew(renewCtx, id, token)
		renewCancel()
		switch {
		case err == nil:
			*confirmed = attemptStart
			return nil
		case errors.Is(err, session.ErrConflict):
			return fmt.Errorf("%w: %s is held by another round: %w", errLeaseOwnershipLost, lockDesc(id), err)
		case ctx.Err() != nil:
			return ctx.Err()
		}
		lastErr = err
		s.logLeaseRenewUnconfirmed(id, attempt, err)
		now := s.now()
		remaining := deadline.Sub(now)
		if remaining <= 0 {
			return validityLost(id, *confirmed, now, leaseDur, err)
		}
		backoff := leaseRenewMinBackoff << min(attempt, leaseRenewMaxBackoffShift)
		if backoff > remaining {
			backoff = remaining
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}
}

// leaseDuration is the store's own validity when the adapter reports one, so a
// round bounds itself by the value the store actually grants instead of a
// constant that can drift away from it.
func (s *Service) leaseDuration() time.Duration {
	if r, ok := s.store.(leaseDurationReporter); ok {
		if d := r.LeaseDuration(); d > 0 {
			return d
		}
	}
	return defaultLeaseDuration
}

// leaseDurationReporter is optional on store.StateStore — a store that does
// not implement it is read as granting defaultLeaseDuration.
type leaseDurationReporter interface {
	LeaseDuration() time.Duration
}

func lockDesc(id string) string { return "session " + id + " lock" }

// validityLost is the verdict a round ends on when its renewals never
// confirmed. It wraps both the verdict and the last underlying failure: the
// verdict is what the round acts on, the cause is what an operator reads.
func validityLost(id string, confirmed, at time.Time, leaseDur time.Duration, cause error) error {
	held := at.Sub(confirmed).Round(time.Millisecond)
	if cause == nil {
		return fmt.Errorf("%w: %s unconfirmed for %s of a %s lease", errLeaseValidityLost, lockDesc(id), held, leaseDur)
	}
	return fmt.Errorf("%w: %s unconfirmed for %s of a %s lease: %w",
		errLeaseValidityLost, lockDesc(id), held, leaseDur, cause)
}

// roundLog carries one provisioning round's identity through its phases. The
// operation id is the lease token: it already fences every write the round
// makes, so a log line and the Lease that authorised it carry the same value
// and a reader can line them up without a second correlation key.
type roundLog struct {
	svc       *Service
	operation string
	session   string
	opID      string
	started   time.Time
	phase     string
}

func (s *Service) beginRound(operation, id, token string) *roundLog {
	r := &roundLog{svc: s, operation: operation, session: id, opID: token, started: s.now(), phase: "start"}
	s.logger().Info("provisioning round started", r.attrs()...)
	return r
}

// phaseDone marks a phase boundary. The phases are the places a round can stop,
// so naming the last one that completed is what turns "it failed" into "it
// failed waiting for the pod" without re-reading the code.
func (r *roundLog) phaseDone(phase string, extra ...any) {
	if r == nil {
		return
	}
	r.phase = phase
	r.svc.logger().Info("provisioning phase finished", append(r.attrs(), extra...)...)
}

// finished closes the round. result is the closed vocabulary the metrics use;
// err is logged whole and never put in a label.
func (r *roundLog) finished(result string, err error) {
	if r == nil {
		return
	}
	d := r.svc.now().Sub(r.started)
	attrs := append(r.attrs(), "result", result, "duration", d.String())
	if err != nil {
		attrs = append(attrs, "err", err.Error())
		r.svc.logger().Error("provisioning round failed", attrs...)
	} else {
		r.svc.logger().Info("provisioning round committed", attrs...)
	}
	r.svc.metrics.RoundFinished(r.operation, result, d)
}

// reclaimed records that this round deleted pods, and why. The actor is always
// this round: the pods it names carry its own provisioning suffix, so it can
// only ever reclaim what it built, never a pod a later holder provisioned.
func (r *roundLog) reclaimed(reason string, pods []k8s.PodRef) {
	if r == nil || len(pods) == 0 {
		return
	}
	names := make([]string, 0, len(pods))
	for _, p := range pods {
		names = append(names, p.Name)
	}
	r.svc.logger().Error("reclaiming pods provisioned by this round",
		append(r.attrs(), "reason", reason, "actor", "control-plane round", "pods", strings.Join(names, ","))...)
	r.svc.metrics.PodsReclaimed(reason, len(pods))
}

// orchestratorReclaimed records the reclamation the orchestrator does inside
// its own provisioning call, which the round never sees as a pod list.
func (r *roundLog) orchestratorReclaimed(cause error) {
	if r == nil {
		return
	}
	r.svc.logger().Error("orchestrator reclaimed the pods of a round that could not finish provisioning",
		append(r.attrs(), "reason", reclaimReason(cause), "actor", "orchestrator provision", "err", cause.Error())...)
}

func (r *roundLog) attrs() []any {
	return []any{"operation", r.operation, "session", r.session, "operation_id", r.opID, "phase", r.phase}
}

// classifyRoundError maps a round's error to the closed result vocabulary. The
// two lease verdicts are distinguished because they mean opposite things to an
// operator: ownership lost is another replica doing its job, validity lost is
// this replica unable to reach the store.
func classifyRoundError(err error) string {
	switch {
	case err == nil:
		return observability.ResultOK
	case errors.Is(err, errLeaseOwnershipLost), errors.Is(err, session.ErrConflict):
		return observability.ResultOwnershipLost
	case errors.Is(err, errLeaseValidityLost):
		return observability.ResultValidityLost
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return observability.ResultCancelled
	default:
		return observability.ResultWorkloadFailed
	}
}

func (s *Service) logger() *slog.Logger {
	if s.log != nil {
		return s.log
	}
	return slog.Default()
}

// logLeaseRenewUnconfirmed records a renewal the round is about to retry. It is
// the signal that the store is slow while a lease is held — the condition that
// used to end rounds silently.
// renewVerdict maps the renewal loop's closing error to the metric vocabulary.
func renewVerdict(err error) string {
	switch {
	case errors.Is(err, errLeaseOwnershipLost):
		return observability.RenewOwnershipLost
	case errors.Is(err, errLeaseValidityLost):
		return observability.RenewValidityLost
	default:
		return observability.RenewOther
	}
}

// reclaimReason separates "we lost the lease" from "the round failed on its
// own" so the pods_reclaimed counter answers whether reclamation was the
// platform tidying up after itself or after a lost race.
func reclaimReason(err error) string {
	switch {
	case errors.Is(err, errLeaseOwnershipLost), errors.Is(err, session.ErrConflict):
		return observability.ReasonOwnershipLost
	default:
		return observability.ReasonRoundFailed
	}
}

func (s *Service) logLeaseRenewUnconfirmed(id string, attempt int, err error) {
	s.logger().Warn("lease renewal unconfirmed; retrying inside the held validity",
		"session", id, "attempt", attempt, "err", err.Error())
	s.metrics.LeaseRenewFailed(observability.RenewUnconfirmed)
}

// Create provisions a dedicated pod and registers the session as active
// (AC-A1, AC-A2). "Active" means more than pod Ready: the selected workload
// agent must pass the control-plane reachability check before the session is
// stored (AC-D1/E1).
func (s *Service) Create(ctx context.Context, req session.CreateRequest) (*session.Session, error) {
	// Provisioning outlives the caller's connection. A pod that waits for a
	// node to scale up can take minutes to become Ready, longer than a proxy
	// between the caller and this API keeps a silent request open; tying the
	// round to that request meant the caller's timeout cancelled waitReady,
	// which reclaimed the pod, so each retry triggered a scale-up and kept
	// nothing. Detached, the session lands in the store once Ready and the
	// caller finds it with List. The orchestrator's own ready bound still ends
	// a round that cannot succeed; createRoundTimeout is only a backstop.
	ctx, finish := s.rounds.detach(ctx, createRoundTimeout)
	defer finish()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, session.ErrInvalidInput
	}
	// Normalize before provisioning: a bad request must not leak a pod (AC-E1).
	workload, err := session.NormalizeWorkloadType(req.WorkloadType)
	if err != nil {
		return nil, err
	}
	model, err := session.NormalizeModel(workload, req.Model)
	if err != nil {
		return nil, err
	}
	plugins, err := session.NormalizePlugins(workload, req.Plugins)
	if err != nil {
		return nil, err
	}
	effort, err := session.NormalizeReasoningEffort(workload, req.ReasoningEffort)
	if err != nil {
		return nil, err
	}
	if req.Role && !session.TakesRole(workload) {
		return nil, session.ErrInvalidInput
	}
	memory := req.MemoryMultiplier
	if memory == 0 {
		memory = session.DefaultMemoryMultiplier(workload)
	}
	if !session.ValidMemoryMultiplier(memory) {
		return nil, session.ErrInvalidInput
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}

	spec := k8s.WorkloadSpec{Type: workload, Model: model, Plugins: plugins, ReasoningEffort: effort, MemoryMultiplier: memory, Role: req.Role}
	// The slot is leased before the pod exists and given back on every
	// failure below, so an aborted create never strands one (AC-N2).
	if spec.AuthSlot, err = s.acquireAuthSlot(ctx, workload, id); err != nil {
		return nil, err
	}
	created := false
	defer func() {
		if !created {
			s.releaseAuthSlotBestEffort(workload, id, nil)
		}
	}()
	pods, err := s.orch.Start(ctx, id, spec)
	if err != nil {
		return nil, err
	}
	// Only the workload pod runs a session agent (AC-F4).
	if err := s.orch.Reach(ctx, pods.Workload); err != nil {
		// A pod whose workload agent is unreachable must not become active;
		// reclaim the whole set instead of leaking it (AC-A3 hygiene).
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}

	now := s.now()
	sess := &session.Session{
		ID:              id,
		WorkloadType:    workload,
		Model:           model,
		Plugins:         plugins,
		ReasoningEffort: effort,
		Role:            req.Role,
		Tenant:          req.Tenant,
		Name:            name,
		State:           session.StateActive,
		Pod:             pods.Workload.Name,
		AuxiliaryPods:   pods.Names(),
		CreatedAt:       now,
		LastAccess:      now,
	}
	sess.SetMemoryTier(memory)
	if err := s.store.Put(ctx, sess); err != nil {
		// best-effort rollback of every pod we just started
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	created = true
	s.armAutoArchiveBestEffort(sess)
	return sess, nil
}

func (s *Service) Get(ctx context.Context, id string) (*session.Session, error) {
	sess, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return normalizeStoredSession(sess)
}

func (s *Service) List(ctx context.Context) ([]*session.Session, error) {
	sessions, err := s.store.List(ctx)
	if err != nil {
		return nil, err
	}
	for i, sess := range sessions {
		sessions[i], err = normalizeStoredSession(sess)
		if err != nil {
			return nil, err
		}
	}
	return sessions, nil
}

func normalizeStoredSession(sess *session.Session) (*session.Session, error) {
	workload, err := session.NormalizeStoredWorkloadType(sess.WorkloadType)
	if err != nil {
		return nil, err
	}
	model, err := session.NormalizeModel(workload, sess.Model)
	if err != nil {
		return nil, err
	}
	effort, err := session.NormalizeReasoningEffort(workload, sess.ReasoningEffort)
	if err != nil {
		return nil, err
	}
	sess.WorkloadType = workload
	sess.Model = model
	sess.ReasoningEffort = effort
	return sess, nil
}

// activate ensures the target session is active so a read/write can be served
// from a live pod, and reports which branch brought it there. This is the
// shared core of the uniform "resume-on-access" policy (AC-C2/AC-C3/AC-C4).
func (s *Service) activate(ctx context.Context, id string, opts session.RestoreOptions) (*session.Session, string, error) {
	if err := validRestoreOptions(opts); err != nil {
		return nil, "", err
	}
	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if sess.SnapshotTransaction != nil {
		sess, err = s.recoverSnapshot(ctx, id)
		if err != nil {
			return nil, "", err
		}
	}
	switch sess.State {
	case session.StateActive:
		if err := memoryTierFixed(sess, opts); err != nil {
			return nil, "", err
		}
		return sess, "active", nil
	case session.StateIdle:
		if err := memoryTierFixed(sess, opts); err != nil {
			return nil, "", err
		}
		// idle still holds its pod; resume it to active atomically (AC-C1).
		if err := s.store.CompareAndSwapState(ctx, id, session.StateIdle, session.StateActive); err != nil {
			return nil, "", err
		}
		sess, err = s.Get(ctx, id)
		if err != nil {
			return nil, "", err
		}
		return sess, "idle->active", nil
	case session.StateSnapshot:
		// pod was reclaimed at freeze; restore it into a fresh one (AC-B2).
		sess, err = s.restore(ctx, id, opts)
		if err != nil {
			return nil, "", err
		}
		return sess, "snapshot->restore", nil
	default:
		return nil, "", session.ErrInvalidState
	}
}

// Read brings the session active and returns workload output accumulated after
// offset, plus the nextOffset cursor (AC-C2, AC-D3/E3).
func (s *Service) Read(ctx context.Context, id string, offset int64) (*session.ReadResult, error) {
	sess, branch, err := s.activate(ctx, id, session.RestoreOptions{})
	if err != nil {
		return nil, err
	}
	payload, next, err := s.agent.Read(ctx, sess.Pod, offset)
	if err != nil {
		if adopted, lostErr := s.podLost(ctx, id, sess, err); !adopted {
			return nil, lostErr
		}
		return s.Read(ctx, id, offset)
	}
	s.touch(ctx, id)
	return &session.ReadResult{
		Session:    sess,
		Path:       dispatchPath(branch, "read"),
		Payload:    payload,
		NextOffset: next,
	}, nil
}

// podLost answers a failed agent call. When the session's workload pod no
// longer exists (its node was reclaimed or it was evicted), the session can
// never be served from it again: it becomes a snapshot of the pod's automatic
// archive when there is one (AC-B5), and the caller retries through restore;
// otherwise it is terminated — freeing its auth slot — and reported as not
// found, so a client opens a new session instead of retrying a dead one
// forever (AC-C5). A session that moved on from the pod since it was read is
// retried as it now stands. Any other failure, and a pod whose state cannot be read,
// returns the original error.
func (s *Service) podLost(ctx context.Context, id string, sess *session.Session, cause error) (bool, error) {
	outcome, err := s.handleLostPod(ctx, sess)
	switch {
	case err != nil:
		return false, errors.Join(cause, err)
	case outcome == lostPodAdopted, outcome == lostPodSuperseded:
		return true, nil
	case outcome == lostPodTerminated:
		return false, fmt.Errorf("%w: session %s lost its pod %s", session.ErrNotFound, id, sess.Pod)
	default:
		return false, cause
	}
}

// Stream passively observes the retained pod's append-only output. Deliberately
// unlike Read, it neither promotes idle nor restores snapshots nor touches
// LastAccess — see the passive-stream note in docs/prd/state-api.md (AC-C2) and
// AC-B1's "SSE is not activity".
func (s *Service) Stream(ctx context.Context, id string, offset int64) (io.ReadCloser, error) {
	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		return nil, session.ErrInvalidState
	}
	return s.agent.Stream(ctx, sess.Pod, offset)
}

// Write validates workload-specific limits, brings the session active, and
// sends the payload to the agent (AC-C3, AC-D2/E2).
func (s *Service) Write(ctx context.Context, id, payload string) (*session.WriteResult, error) {
	return s.WriteTurn(ctx, id, payload, session.WriteOptions{})
}

// WriteTurn is Write with what the caller chose for the turn this write
// queues (AC-E2). A choice the session's workload cannot honour is refused
// before anything is sent, so a turn never quietly runs without it.
func (s *Service) WriteTurn(ctx context.Context, id, payload string, opts session.WriteOptions) (*session.WriteResult, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.WorkloadType.QueuesPrompts() && len(payload) > session.MaxClaudePromptBytes {
		return nil, session.ErrWorkloadPromptTooLarge
	}
	if err := checkTurnKey(current, opts.TurnKey); err != nil {
		return nil, err
	}
	writer, err := s.turnWriter(current, opts)
	if err != nil {
		return nil, err
	}
	sess, branch, err := s.activate(ctx, id, session.RestoreOptions{})
	if err != nil {
		return nil, err
	}
	var receipt session.TurnAcceptance
	if client, ok := s.agent.(interface {
		WriteQueued(context.Context, string, string, session.WriteOptions) (session.TurnAcceptance, error)
	}); ok {
		receipt, err = client.WriteQueued(ctx, sess.Pod, payload, opts)
	} else if opts.TurnKey != "" {
		return nil, fmt.Errorf("%w: this deployment's agent client cannot carry a turnKey", session.ErrInvalidInput)
	} else {
		err = writer(ctx, sess.Pod, payload)
	}
	if err != nil {
		if adopted, lostErr := s.podLost(ctx, id, sess, err); !adopted {
			return nil, lostErr
		}
		return s.WriteTurn(ctx, id, payload, opts)
	}
	s.touch(ctx, id)
	return &session.WriteResult{
		Session: sess,
		Path:    dispatchPath(branch, "write"), TurnAcceptance: receipt,
	}, nil
}

func checkTurnKey(sess *session.Session, key string) error {
	if key != "" && !sess.WorkloadType.QueuesPrompts() {
		return fmt.Errorf("%w: turnKey names a turn, and a %s session has none", session.ErrInvalidInput, sess.WorkloadType)
	}
	return session.CheckTurnKey(key)
}

// turnWriter is how this write reaches the agent: the plain write, the one that
// asks for the owner's decision on the turn's tool calls, or the one that lands
// on a lane that is not the person's chat (AC-N11, lane.go).
//
// The lane is decided before the approval capability because the two are
// mutually exclusive: a write that named both would otherwise get whichever the
// order of these checks happened to prefer.
func (s *Service) turnWriter(sess *session.Session, opts session.WriteOptions) (func(context.Context, string, string) error, error) {
	if !opts.Lane.IsDefault() {
		if opts.ToolApprovals {
			return nil, errLaneWithToolApprovals
		}
		return s.laneWriter(sess, opts.Lane)
	}
	if !opts.ToolApprovals {
		return s.agent.Write, nil
	}
	if sess.WorkloadType != session.WorkloadTypeClaudeCode {
		return nil, fmt.Errorf("%w: only claude-code sessions put their tool calls to the session owner", session.ErrToolApprovalsUnsupported)
	}
	writer, ok := s.agent.(toolApprovalWriter)
	if !ok {
		return nil, session.ErrToolApprovalsUnsupported
	}
	return writer.WriteWithToolApprovals, nil
}

// RefreshPlugins fetches a codex session's plugin skills again without ending
// its conversation (AC-J7). Like a write it brings the session active first; a
// session restored for it already starts from the current marketplace, and the
// refresh then simply finds nothing new.
func (s *Service) RefreshPlugins(ctx context.Context, id string) (*session.PluginRefreshResult, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !current.WorkloadType.IsCodex() {
		return nil, fmt.Errorf("%w: plugin refresh is offered for codex-manager and codex-task sessions only", session.ErrInvalidState)
	}
	sess, branch, err := s.activate(ctx, id, session.RestoreOptions{})
	if err != nil {
		return nil, err
	}
	changes, err := s.agent.RefreshPlugins(ctx, sess.Pod)
	if err != nil {
		return nil, err
	}
	s.touch(ctx, id)
	return &session.PluginRefreshResult{
		Session: sess,
		Path:    dispatchPath(branch, "refresh-plugins"),
		Changes: changes,
	}, nil
}

// githubCredentialsAgent is the agent capability behind AC-E10.
type githubCredentialsAgent interface {
	InstallGitHubCredentials(ctx context.Context, pod string, in session.GitHubCredentialsRequest) (session.GitHubCredentials, error)
}

// InstallGitHubCredentials has a claude-code or codex-task session's pod issue
// a GitHub token through its own K3s MCP sidecar and install it for git and
// gh (AC-E10). Like a write it brings an idle session active and restores a
// snapshotted one first, so the files land in the HOME the next turn uses.
func (s *Service) InstallGitHubCredentials(ctx context.Context, id string, in session.GitHubCredentialsRequest) (*session.GitHubCredentialsResult, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.WorkloadType != session.WorkloadTypeClaudeCode && current.WorkloadType != session.WorkloadTypeCodexTask {
		return nil, fmt.Errorf("%w: GitHub credentials are installed into claude-code and codex-task sessions only", session.ErrInvalidState)
	}
	installer, ok := s.agent.(githubCredentialsAgent)
	if !ok {
		return nil, fmt.Errorf("%w: this deployment's agent client cannot install GitHub credentials", session.ErrGitHubCredentialsUnavailable)
	}
	sess, branch, err := s.activate(ctx, id, session.RestoreOptions{})
	if err != nil {
		return nil, err
	}
	creds, err := installer.InstallGitHubCredentials(ctx, sess.Pod, in)
	if err != nil {
		return nil, err
	}
	s.touch(ctx, id)
	return &session.GitHubCredentialsResult{Session: sess, Path: dispatchPath(branch, "github-credentials"), Credentials: creds}, nil
}

// attachmentAgent is the agent capability behind a chat message's images
// (AC-J5).
type attachmentAgent interface {
	UploadAttachment(ctx context.Context, pod string, body io.Reader) (session.Attachment, error)
}

// UploadAttachment streams one image to a session's own pod, where it is
// validated and stored for a later write to name (AC-J5). Like a write it
// brings an idle session active and restores a snapshotted one first, so the
// file is in the tree the next turn reads.
//
// The bytes pass through without being held or copied here: the control plane
// is a conduit, and an image that fails the pod's format or size rules is
// refused by the pod rather than by a second, drifting copy of those rules.
func (s *Service) UploadAttachment(ctx context.Context, id string, body io.Reader) (*session.AttachmentResult, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !current.WorkloadType.TakesAttachments() {
		return nil, fmt.Errorf("%w: %s turns take no attachments", session.ErrAttachmentsUnsupported, current.WorkloadType)
	}
	uploader, ok := s.agent.(attachmentAgent)
	if !ok {
		return nil, fmt.Errorf("%w: this deployment's agent client cannot take attachments", session.ErrAttachmentsUnsupported)
	}
	sess, branch, err := s.activate(ctx, id, session.RestoreOptions{})
	if err != nil {
		return nil, err
	}
	attachment, err := uploader.UploadAttachment(ctx, sess.Pod, body)
	if err != nil {
		return nil, err
	}
	s.touch(ctx, id)
	return &session.AttachmentResult{Session: sess, Path: dispatchPath(branch, "attachments"), Attachment: attachment}, nil
}

// questionAgent is the agent capability behind a claude-code turn's
// AskUserQuestion (AC-E2).
type questionAgent interface {
	PendingQuestions(ctx context.Context, pod string) ([]session.PendingQuestion, error)
	AnswerQuestion(ctx context.Context, pod, questionID string, answers map[string]string) error
}

// Questions lists what a claude-code session's running turn asked a person
// (AC-E2). It is passive like Stream: it neither restores a snapshot nor
// counts as an access. A session without a live pod has no running turn, so
// nothing waits.
func (s *Service) Questions(ctx context.Context, id string) ([]session.PendingQuestion, error) {
	sess, agentQ, err := s.questionTarget(ctx, id)
	if err != nil {
		return nil, err
	}
	if agentQ == nil {
		return []session.PendingQuestion{}, nil
	}
	return agentQ.PendingQuestions(ctx, sess.Pod)
}

// AnswerQuestion hands a person's answer to the turn waiting on it (AC-E2).
// Answering is an access, like a write.
func (s *Service) AnswerQuestion(ctx context.Context, id, questionID string, answers map[string]string) error {
	if questionID == "" || len(answers) == 0 {
		return fmt.Errorf("%w: answer each question", session.ErrInvalidInput)
	}
	sess, agentQ, err := s.questionTarget(ctx, id)
	if err != nil {
		return err
	}
	if agentQ == nil {
		return session.ErrQuestionNotFound
	}
	if err := agentQ.AnswerQuestion(ctx, sess.Pod, questionID, answers); err != nil {
		return err
	}
	s.touch(ctx, id)
	return nil
}

// steerAgent is the agent capability behind a mid-turn message (AC-J9).
type steerAgent interface {
	Steer(ctx context.Context, pod string, req session.SteerRequest) (session.Steered, error)
}

// Steer hands text to the session's running turn instead of the queue behind
// it (AC-J9). Passive like Questions: it neither restores a snapshot nor
// promotes an idle session — a session with no pod has no running turn, so
// there is nothing to steer and the answer says so.
func (s *Service) Steer(ctx context.Context, id string, req session.SteerRequest) (session.Steered, error) {
	if req.Text == "" {
		return session.Steered{}, fmt.Errorf("%w: text is required", session.ErrInvalidInput)
	}
	if req.Seq < 0 || (req.Seq != 0 && !req.Targeted()) {
		return session.Steered{}, fmt.Errorf("%w: seq names a turn of a receipt, so it needs the ticket it belongs to", session.ErrInvalidInput)
	}
	if !req.Lane.IsDefault() && strings.TrimSpace(req.Ticket) == "" {
		// A message that names a lane must name the request too, and this is a
		// rule about the request's shape rather than about the session — so it
		// is refused here, before the session is looked up and before anything
		// reaches the agent.
		//
		// Without it, a lane named with no receipt would relay as the
		// *untargeted* steer, which the agent delivers to whichever turn is
		// running in that lane. That would make the monitor lane reachable as
		// general input by any caller, which is a wider power than naming one
		// handed-over request — the only thing this field was opened for. The
		// parent lane keeps its untargeted path untouched: it is the default
		// lane, so this predicate never fires for it.
		return session.Steered{}, fmt.Errorf(
			"%w: a message for the %q lane names the request it is for, because that lane's receipts are its own",
			session.ErrInvalidInput, req.Lane)
	}
	sess, err := s.Get(ctx, id)
	if err != nil {
		return session.Steered{}, err
	}
	if !session.SteerableWorkload(sess.WorkloadType) {
		return session.Steered{}, fmt.Errorf("%w: mid-turn messages are taken by codex sessions only", session.ErrInvalidState)
	}
	if !req.Lane.IsDefault() {
		// Naming the second conversation of a session that does not run one is
		// refused rather than defaulted to the chat: a caller that thinks it is
		// steering the monitor must never silently reach the person's turn. The
		// same guard the lane write keeps (laneWriter).
		if sess.WorkloadType != session.WorkloadTypeCodexManager {
			return session.Steered{}, fmt.Errorf(
				"%w: only a manager session runs a second conversation", session.ErrLanesUnsupported)
		}
		if _, err := s.laneIO(); err != nil {
			return session.Steered{}, err
		}
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		// A session with no pod has no run, so a receipt for it cannot be
		// resolved here either — and a receipt whose run is gone is exactly
		// what unknown_run means to the caller holding it.
		return steerNoTurn(req), nil
	}
	agentS, ok := s.agent.(steerAgent)
	if !ok {
		return steerNoTurn(req), nil
	}
	steered, err := agentS.Steer(ctx, sess.Pod, req)
	if err != nil {
		return session.Steered{}, err
	}
	if steered.Applied() {
		s.touch(ctx, id)
	}
	return steered, nil
}

// steerNoTurn is the rejection for a session that is not running a turn at all.
// A targeted message gets the receipt it named back with unknown_run, because
// that is what the caller's receipt now means: the run that issued it is gone.
func steerNoTurn(req session.SteerRequest) session.Steered {
	rejected := session.Steered{Status: "rejected", Reason: "no turn is running"}
	if req.Targeted() {
		rejected.Ticket = req.Ticket
		rejected.Target = &session.SteerTarget{Ticket: req.Ticket, State: "unknown_run"}
	}
	return rejected
}

// toolApprovalAgent is the agent capability behind a claude-code turn's tool
// calls waiting on the session owner (AC-E2, 「턴 중 도구 승인」).
type toolApprovalAgent interface {
	PendingToolApprovals(ctx context.Context, pod string) (session.ToolApprovalPage, error)
	DecideToolApproval(ctx context.Context, pod, approvalID string, decision session.ToolApprovalDecision) error
}

// toolApprovalWriter is the agent capability behind a write that asks for the
// owner's decision on every tool call of the turn it queues (AC-E2).
type toolApprovalWriter interface {
	WriteWithToolApprovals(ctx context.Context, pod, payload string) error
}

// ToolApprovals lists the tool calls a claude-code session's running turn put
// to its owner (AC-E2). Like Questions it is passive: it neither restores a
// snapshot nor counts as an access, and a session without a live pod has no
// running turn, so nothing waits.
func (s *Service) ToolApprovals(ctx context.Context, id string) (session.ToolApprovalPage, error) {
	sess, err := s.Get(ctx, id)
	if err != nil {
		return session.ToolApprovalPage{}, err
	}
	agentA, err := s.toolApprovalAgentFor(sess)
	if err != nil || agentA == nil {
		return session.ToolApprovalPage{Approvals: []session.PendingToolApproval{}}, err
	}
	return agentA.PendingToolApprovals(ctx, sess.Pod)
}

// DecideToolApproval relays the owner's decision to the turn waiting on it
// (AC-E2). Deciding is an access, like a write. The decision must name the
// call it was taken on; the agent binds it to that call and refuses anything
// else, so nothing here has to trust the caller's reading of what is waiting.
func (s *Service) DecideToolApproval(ctx context.Context, id, approvalID string, decision session.ToolApprovalDecision) error {
	if approvalID == "" || !decision.Valid() {
		return fmt.Errorf("%w: decide approve or deny and name the call with its argsHash and epoch", session.ErrInvalidInput)
	}
	sess, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	agentA, err := s.toolApprovalAgentFor(sess)
	if err != nil {
		return err
	}
	if agentA == nil {
		return session.ErrToolApprovalNotFound
	}
	if err := agentA.DecideToolApproval(ctx, sess.Pod, approvalID, decision); err != nil {
		return err
	}
	s.touch(ctx, id)
	return nil
}

// toolApprovalAgentFor is the session's agent when a turn could be waiting on
// the owner there, and nil when the session has no live pod to ask.
func (s *Service) toolApprovalAgentFor(sess *session.Session) (toolApprovalAgent, error) {
	if sess.WorkloadType != session.WorkloadTypeClaudeCode {
		return nil, fmt.Errorf("%w: only claude-code sessions put their tool calls to the session owner", session.ErrInvalidState)
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		return nil, nil
	}
	agentA, ok := s.agent.(toolApprovalAgent)
	if !ok {
		return nil, nil
	}
	return agentA, nil
}

// questionTarget is the session a question route acts on, and its agent when
// a turn could be waiting there.
func (s *Service) questionTarget(ctx context.Context, id string) (*session.Session, questionAgent, error) {
	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if sess.WorkloadType != session.WorkloadTypeClaudeCode {
		return nil, nil, fmt.Errorf("%w: questions are asked by claude-code sessions only", session.ErrInvalidState)
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		return sess, nil, nil
	}
	agentQ, ok := s.agent.(questionAgent)
	if !ok {
		return sess, nil, nil
	}
	return sess, agentQ, nil
}

// reviewAnswerAgent is the agent capability behind the one write on the work
// path: a person's review answer becoming the next turn of a task (AC-N10).
type reviewAnswerAgent interface {
	CreateReviewAnswer(ctx context.Context, pod string, in session.ReviewAnswerInput) (session.ReviewAnswerStored, error)
}

// CreateReviewAnswer stores one person's review answer as the next turn of a task of
// the chat slot (AC-N10, the write side of the work records).
//
// It is as passive as the reads beside it: it neither restores a snapshot nor
// counts as an access, so a person leaving a request never wakes the session
// and never moves its idle clock — the parent picks it up when it next reads
// the task's open turns. A session with no live pod cannot be written to, which
// is reported rather than swallowed: the caller can say the request was not
// stored instead of implying it was.
//
// The slot is reached through the pod holding it now, exactly as on the read
// side, so a request lands in the records the current chat sees.
func (s *Service) CreateReviewAnswer(
	ctx context.Context, id string, in session.ReviewAnswerInput,
) (session.ReviewAnswerStored, error) {
	var empty session.ReviewAnswerStored
	if err := validateReviewAnswer(in); err != nil {
		return empty, err
	}
	sess, err := s.Get(ctx, id)
	if err != nil {
		return empty, err
	}
	if sess.WorkloadType != session.WorkloadTypeCodexManager {
		return empty, fmt.Errorf("%w: only codex-chat sessions keep work records", session.ErrWorkUnsupported)
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		return empty, session.ErrWorkUnavailable
	}
	agentR, ok := s.agent.(reviewAnswerAgent)
	if !ok {
		return empty, fmt.Errorf("%w: this deployment's agent cannot store review answers", session.ErrWorkUnsupported)
	}
	return agentR.CreateReviewAnswer(ctx, sess.Pod, in)
}

// validateReviewAnswer bounds what reaches the slot. The slot applies the same
// rules itself; refusing here keeps a malformed request from costing a hop into
// the pod, and keeps the message about the field rather than the hop.
func validateReviewAnswer(in session.ReviewAnswerInput) error {
	if !workRecordID.MatchString(in.ID) {
		return fmt.Errorf("%w: id must be 1..128 letters, digits, _ or -", session.ErrInvalidInput)
	}
	if !workRecordID.MatchString(in.TaskID) {
		return fmt.Errorf("%w: task_id must be 1..128 letters, digits, _ or -", session.ErrInvalidInput)
	}
	if !workRecordID.MatchString(in.Author) {
		return fmt.Errorf("%w: author must be 1..128 letters, digits, _ or -", session.ErrInvalidInput)
	}
	if text := strings.TrimSpace(in.Text); text == "" || len(in.Text) > session.ReviewAnswerTextMax {
		return fmt.Errorf("%w: text must be 1..%d characters", session.ErrInvalidInput, session.ReviewAnswerTextMax)
	}
	// A pick names the turn it was offered on. Zero or negative is not a turn
	// id, and refusing it here keeps a caller from learning "stale" for a
	// number that was never a turn in the first place.
	if in.ChoiceTurnID != nil && *in.ChoiceTurnID < 1 {
		return fmt.Errorf("%w: choice_turn_id must be a positive turn id", session.ErrInvalidInput)
	}
	return nil
}

// workRecordID is the work records' own id shape, so an id this service accepts
// is one the slot will accept too.
var workRecordID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// Switch makes the target session active — promoting idle or restoring a
// snapshot as needed — and is a no-op for an already-active session (AC-C4).
// opts applies only when a snapshot is restored.
func (s *Service) Switch(ctx context.Context, id string, opts session.RestoreOptions) (*session.Session, error) {
	sess, branch, err := s.activate(ctx, id, opts)
	if err != nil {
		return nil, err
	}
	if branch == "idle->active" {
		// resuming from idle counts as an access; record it.
		return s.touchGet(ctx, id)
	}
	return sess, nil
}

// Snapshot checkpoints an active/idle session and reclaims its pod (AC-B1,
// AC-A3). Explicit snapshots have no idle precondition.
//
// The round outlives the caller's connection, like Create and Restore. An
// agent workload first lets its running turns finish (up to five minutes) and
// then streams its whole state; a long-lived manager's is hundreds of MiB. A
// client between the person and this API gives up well before that, and tied
// to its request the stream was cut mid-transfer, leaving a preparing record
// for the next access to undo — so a large session could never be archived on
// demand. Detached, the caller that gives up finds the session snapshotted
// with Get or List. A failed round is logged here because its caller may no
// longer be there to hear the error.
func (s *Service) Snapshot(ctx context.Context, id string) (*session.Session, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), snapshotRoundTimeout)
	defer cancel()
	sess, err := s.snapshot(ctx, id, nil, nil, nil)
	if err != nil {
		slog.Warn("snapshot failed", "session", id, "err", err)
	}
	return sess, err
}

// SnapshotIfIdle is the reaper-safe variant. It acquires the same occupancy
// Lease as Snapshot, reloads LastAccess under that Lease, and does nothing when
// a client accessed the session after cutoff.
func (s *Service) SnapshotIfIdle(ctx context.Context, id string, cutoff time.Time) (*session.Session, bool, error) {
	snapshotted := false
	sess, err := s.snapshot(ctx, id, &cutoff, &snapshotted, nil)
	return sess, snapshotted, err
}

func (s *Service) snapshot(ctx context.Context, id string, idleCutoff *time.Time, snapshotted *bool, source *resumeSource) (result *session.Session, retErr error) {
	token, err := newID()
	if err != nil {
		return nil, err
	}
	if source != nil {
		ctx = agent.WithIdlePair(ctx, source.uid)
	}
	if err := s.store.Lock(ctx, id, token); err != nil {
		return nil, err
	}
	defer s.unlockBestEffort(id, token)
	operationCtx, stopRenewal := s.renewLeaseContext(ctx, id, token)
	ctx = operationCtx
	defer func() {
		if err := stopRenewal(); err != nil {
			s.metrics.LeaseRenewFailed(renewVerdict(err))
			result = nil
			retErr = errors.Join(retErr, err)
		}
	}()

	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if sess.SnapshotTransaction != nil {
		sess, err = s.recoverSnapshotLocked(ctx, sess, token)
		if err != nil {
			return nil, err
		}
	}
	if source != nil {
		if sess.Pod != source.pod || sess.WorkloadType != session.WorkloadTypeCodexManager || sess.ParentResume == source.uid || sess.State == session.StateSnapshot {
			return nil, session.ErrInvalidState
		}
		copy := *sess
		copy.ParentResume, copy.ResumePending, copy.ResumeAttempts = source.uid, true, 0
		sess = &copy
	}
	if idleCutoff != nil {
		// Recovery CAS monotonically merges concurrent Touch values in storage;
		// reload so the cutoff decision observes that authoritative timestamp
		// rather than the caller's pre-recovery copy.
		sess, err = s.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if sess.LastAccess.After(*idleCutoff) {
			return sess, nil
		}
		if s.holdingForApproval(ctx, sess) || s.holdingForSchedules(ctx, sess) {
			// AC-F3's and AC-P3's exceptions to AC-B1: the only places the
			// platform advances lastAccess with no client access behind it.
			return s.touchGet(ctx, id)
		}
	}
	if sess.State == session.StateSnapshot {
		return sess, nil // already frozen
	}

	ckpt, err := s.checkpointerFor(sess.WorkloadType)
	if err != nil {
		return nil, err
	}
	frozen, err := s.snapshotWithTransactionLocked(ctx, sess, token, ckpt)
	if err == nil && snapshotted != nil {
		*snapshotted = true
	}
	return frozen, err
}

func (s *Service) snapshotWithTransactionLocked(
	ctx context.Context,
	sess *session.Session,
	generation string,
	ckpt archive.Checkpointer,
) (*session.Session, error) {
	podRef := k8s.PodRef{Name: sess.Pod}
	next := *sess
	next.SnapshotTransaction = &session.SnapshotTransaction{
		Generation: generation,
		Owner:      generation,
		SourcePod:  sess.Pod,
		Phase:      session.SnapshotPhasePreparing,
	}
	// The generation and initial owner fence are durable before admission can
	// close. The single resourceVersion update also refuses to overwrite a
	// concurrently recovered transaction.
	if err := s.store.CompareAndSwapSession(
		ctx, sess.ID, generation, sess.State, sess.SnapshotTransaction, &next,
	); err != nil {
		return nil, err
	}
	sess = &next
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cp, err := ckpt.CheckpointWithGeneration(ctx, sess.ID, podRef, generation)
	if err != nil {
		if ctx.Err() != nil {
			// Renewal loss (or caller cancellation) leaves the durable prepare for
			// the next Lease holder; this stale owner must not abort underneath it.
			return nil, err
		}
		return nil, s.rollbackPreparingSnapshot(ctx, sess, ckpt, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Written before the commit so every committed snapshot is recoverable
	// (AC-B4); a failed write rolls the snapshot back like a failed archive.
	if s.manifests != nil {
		if err := s.manifests.PutManifest(ctx, session.ManifestFor(sess, cp)); err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			return nil, s.rollbackPreparingSnapshot(ctx, sess, ckpt, err)
		}
	}
	// Persist both the durable archive ref and the commit decision before issuing
	// Kubernetes DELETE. From this point recovery completes reclamation; it never
	// risks reopening admission after an ambiguously accepted DELETE.
	expectedTxn := cloneSnapshotTransaction(sess.SnapshotTransaction)
	committingTxn := cloneSnapshotTransaction(expectedTxn)
	committingTxn.Phase = session.SnapshotPhaseCommitting
	committingTxn.Checkpoint = cp
	next = *sess
	next.SnapshotTransaction = committingTxn
	if err := s.store.CompareAndSwapSession(
		ctx, sess.ID, generation, sess.State, expectedTxn, &next,
	); err != nil {
		if errors.Is(err, session.ErrConflict) {
			// A recovering holder claimed this prepare first. Abort this exact
			// generation and conditionally clear only our old owner record.
			return nil, s.rollbackPreparingSnapshot(ctx, sess, ckpt, err)
		}
		// The update result itself may be ambiguous. Leave admission closed and let
		// recovery re-read the authoritative phase before choosing abort or commit.
		return nil, err
	}
	sess = &next
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Ask the slot's login state while the pod still answers (AC-N4).
	signedIn := s.authSlotSignedIn(ctx, sess)
	s.disarmAutoArchiveBestEffort(sess, sess.Pod)
	if err := s.orch.Stop(ctx, sessionPodRefs(sess)...); err != nil {
		// DELETE errors are outcome-ambiguous. The durable commit record makes a
		// retry safe, whereas aborting here could reopen a pod already terminating.
		return nil, err
	}
	frozen, err := s.finalizeSnapshotLocked(ctx, sess, generation)
	if err == nil && frozen.WorkloadType != session.WorkloadTypeCodexManager {
		s.releaseAuthSlotBestEffort(frozen.WorkloadType, frozen.ID, signedIn)
	}
	return frozen, err
}

func (s *Service) recoverSnapshot(ctx context.Context, id string) (result *session.Session, retErr error) {
	token, err := newID()
	if err != nil {
		return nil, err
	}
	if err := s.store.Lock(ctx, id, token); err != nil {
		return nil, err
	}
	defer s.unlockBestEffort(id, token)
	operationCtx, stopRenewal := s.renewLeaseContext(ctx, id, token)
	ctx = operationCtx
	defer func() {
		if err := stopRenewal(); err != nil {
			result = nil
			retErr = errors.Join(retErr, err)
		}
	}()

	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.recoverSnapshotLocked(ctx, sess, token)
}

func (s *Service) recoverSnapshotLocked(ctx context.Context, sess *session.Session, token string) (*session.Session, error) {
	txn := sess.SnapshotTransaction
	if txn == nil {
		return sess, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if txn.Generation == "" || txn.SourcePod == "" {
		return nil, session.ErrInvalidState
	}
	switch txn.Phase {
	case session.SnapshotPhasePreparing:
		if sess.State == session.StateSnapshot {
			return nil, session.ErrInvalidState
		}
		// Claim the prepare in durable metadata before touching the agent. If the
		// expired holder resumes, its owner=A -> committing CAS now conflicts, so
		// it cannot delete the pod after this holder reopens admission.
		if txn.Owner != token {
			expectedTxn := cloneSnapshotTransaction(txn)
			claimedTxn := cloneSnapshotTransaction(txn)
			claimedTxn.Owner = token
			next := *sess
			next.SnapshotTransaction = claimedTxn
			if err := s.store.CompareAndSwapSession(
				ctx, sess.ID, token, sess.State, expectedTxn, &next,
			); err != nil {
				if errors.Is(err, session.ErrConflict) {
					fresh, getErr := s.Get(ctx, sess.ID)
					if getErr != nil {
						return nil, errors.Join(err, getErr)
					}
					return s.recoverSnapshotLocked(ctx, fresh, token)
				}
				return nil, err
			}
			sess, txn = &next, claimedTxn
		}
		if err := s.abortPreparingGeneration(ctx, txn.SourcePod, func() error {
			return s.abortSnapshotGeneration(ctx, sess.WorkloadType, txn.SourcePod, txn.Generation)
		}); err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		expectedTxn := cloneSnapshotTransaction(txn)
		next := *sess
		next.SnapshotTransaction = nil
		if next.ResumePending {
			next.ParentResume = ""
			next.ResumePending = false
		}
		if err := s.store.CompareAndSwapSession(
			ctx, sess.ID, token, sess.State, expectedTxn, &next,
		); err != nil {
			return nil, err
		}
		return &next, nil
	case session.SnapshotPhaseCommitting:
		if txn.Checkpoint == nil || txn.Checkpoint.Ref == "" {
			return nil, session.ErrInvalidState
		}
		s.disarmAutoArchiveBestEffort(sess, txn.SourcePod)
		if err := s.orch.Stop(ctx, sessionReclaimRefs(sess, txn.SourcePod)...); err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		frozen, err := s.finalizeSnapshotLocked(ctx, sess, token)
		if err == nil && frozen.WorkloadType != session.WorkloadTypeCodexManager {
			// The pod may already be gone, so the login state stays unknown.
			s.releaseAuthSlotBestEffort(frozen.WorkloadType, frozen.ID, nil)
		}
		return frozen, err
	default:
		return nil, session.ErrInvalidState
	}
}

func (s *Service) rollbackPreparingSnapshot(ctx context.Context, sess *session.Session, ckpt archive.Checkpointer, cause error) error {
	txn := sess.SnapshotTransaction
	if txn == nil {
		return cause
	}
	rollbackCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := s.abortPreparingGeneration(rollbackCtx, txn.SourcePod, func() error {
		return s.abortSnapshotGenerationWithCheckpointer(rollbackCtx, ckpt, txn.SourcePod, txn.Generation)
	}); err != nil {
		return errors.Join(cause, err)
	}
	if err := rollbackCtx.Err(); err != nil {
		return errors.Join(cause, err)
	}
	expectedTxn := cloneSnapshotTransaction(txn)
	next := *sess
	next.SnapshotTransaction = nil
	if next.ResumePending {
		next.ParentResume = ""
		next.ResumePending = false
	}
	if err := s.store.CompareAndSwapSession(
		rollbackCtx, sess.ID, txn.Owner, sess.State, expectedTxn, &next,
	); err != nil {
		return errors.Join(cause, err)
	}
	return cause
}

// abortPreparingGeneration runs a prepare-phase abort, which reopens the source
// pod's admission barrier so an interrupted prepare leaves nothing fenced.
//
// A prepare holds no committed archive, and the barrier it closed lives in the
// source pod. So when that pod is definitively gone the barrier went with it and
// there is nothing left to reopen: the abort is vacuously satisfied and the
// caller may clear the transaction. Only a confirmed absent pod gets this; an
// abort that failed for any other reason still fails, so a reachable pod — or
// one whose state nobody could read — is never left fenced behind a transaction
// the control plane quietly dropped.
//
// Without this, a session whose pod was reclaimed mid-prepare wedges
// permanently: the transaction makes every read, write and idle freeze run the
// same abort against a pod that will never answer, and each one fails before it
// can reach the lost-pod handling that would resolve the session (AC-C5).
func (s *Service) abortPreparingGeneration(ctx context.Context, pod string, abort func() error) error {
	err := abort()
	if err == nil {
		return nil
	}
	if !s.podDefinitivelyGone(ctx, pod) {
		return err
	}
	slog.Warn("snapshot prepare abort target pod is gone; clearing the transaction",
		"pod", pod, "err", err)
	return nil
}

func (s *Service) abortSnapshotGeneration(ctx context.Context, workload session.WorkloadType, pod, generation string) error {
	if ckpt := s.ckpts[workload]; ckpt != nil && ckpt.Enabled() {
		return s.abortSnapshotGenerationWithCheckpointer(ctx, ckpt, pod, generation)
	}
	// A gate turned off after a crash still leaves the source pod's admission
	// barrier closed; reopen it through the agent directly.
	aborter, ok := s.agent.(agentCheckpointAborter)
	if !ok {
		return errors.New("snapshot generation abort is unavailable")
	}
	abortCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return aborter.AbortCheckpoint(abortCtx, pod, generation)
}

func (s *Service) abortSnapshotGenerationWithCheckpointer(ctx context.Context, ckpt archive.Checkpointer, pod, generation string) error {
	abortCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return ckpt.AbortCheckpoint(abortCtx, k8s.PodRef{Name: pod}, &session.Checkpoint{AbortToken: generation})
}

func (s *Service) finalizeSnapshotLocked(ctx context.Context, sess *session.Session, token string) (*session.Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	txn := sess.SnapshotTransaction
	if txn == nil || txn.Phase != session.SnapshotPhaseCommitting || txn.Checkpoint == nil {
		return nil, session.ErrInvalidState
	}
	expectedTxn := cloneSnapshotTransaction(txn)
	next := *sess
	next.State = session.StateSnapshot
	next.Pod = ""
	next.AuxiliaryPods = nil
	next.Checkpoint = txn.Checkpoint
	next.SnapshotTransaction = nil
	if err := s.store.CompareAndSwapSession(
		ctx, sess.ID, token, sess.State, expectedTxn, &next,
	); err != nil {
		if errors.Is(err, session.ErrConflict) {
			fresh, getErr := s.Get(ctx, sess.ID)
			if getErr == nil && fresh.State == session.StateSnapshot && fresh.SnapshotTransaction == nil {
				return fresh, nil
			}
		}
		return nil, err
	}
	return &next, nil
}

func cloneSnapshotTransaction(txn *session.SnapshotTransaction) *session.SnapshotTransaction {
	if txn == nil {
		return nil
	}
	cloned := *txn
	if txn.Checkpoint != nil {
		checkpoint := *txn.Checkpoint
		cloned.Checkpoint = &checkpoint
	}
	return &cloned
}

// Restore restores a snapshotted session into a new pod and marks it active
// (AC-B2). Guarded by the per-session lock so concurrent restores are atomic
// (AC-C1).
func (s *Service) Restore(ctx context.Context, id string) (*session.Session, error) {
	return s.restore(ctx, id, session.RestoreOptions{})
}

// memoryTierFixed refuses a memory tier change for a session that already
// holds a pod: only a restore starts a new pod, so only a restore can change
// the tier, and a silent no-op would leave the caller believing it had.
func memoryTierFixed(sess *session.Session, opts session.RestoreOptions) error {
	if opts.MemoryMultiplier != nil && *opts.MemoryMultiplier != sess.MemoryTier() {
		return fmt.Errorf("%w: memoryMultiplier can change only when a snapshotted session is restored", session.ErrInvalidState)
	}
	return nil
}

func validRestoreOptions(opts session.RestoreOptions) error {
	if opts.MemoryMultiplier != nil && !session.ValidMemoryMultiplier(*opts.MemoryMultiplier) {
		return session.ErrInvalidInput
	}
	return nil
}

func (s *Service) restore(ctx context.Context, id string, opts session.RestoreOptions) (result *session.Session, retErr error) {
	if err := validRestoreOptions(opts); err != nil {
		return nil, err
	}
	// A restore outlives the caller's connection, as a Create does: a restore
	// pod that waits for an image pull or a node, then the archive and the
	// agent's own restore, can take longer than a caller keeps a request open.
	// Tied to the request, the caller's timeout cancelled the round and
	// reclaimed the pods, so every retry started over and none finished.
	// Detached, the session turns active once the round completes and the
	// caller finds it with Get or List; a caller that gives up early is told
	// nothing it can act on, which is why the K3s MCP offers a restore tool
	// that answers "pending" instead.
	ctx, finish := s.rounds.detach(ctx, restoreRoundTimeout)
	defer finish()
	token, err := newID()
	if err != nil {
		return nil, err
	}
	if err := s.store.Lock(ctx, id, token); err != nil {
		return nil, err
	}
	defer s.unlockBestEffort(id, token)
	round := s.beginRound(observability.OpRestore, id, token)
	defer func() { round.finished(classifyRoundError(retErr), retErr) }()
	operationCtx, stopRenewal := s.renewLeaseContext(ctx, id, token)
	ctx = operationCtx
	defer func() {
		if err := stopRenewal(); err != nil {
			s.metrics.LeaseRenewFailed(renewVerdict(err))
			result = nil
			retErr = errors.Join(retErr, err)
		}
	}()

	sess, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if sess.SnapshotTransaction != nil {
		sess, err = s.recoverSnapshotLocked(ctx, sess, token)
		if err != nil {
			return nil, err
		}
	}
	if expected, ok := ctx.Value(resumeRestoreKey{}).(string); ok {
		if sess.State != session.StateSnapshot || !sess.ResumePending || sess.ParentResume != expected || sess.ResumeAttempts >= maxResumeAttempts {
			return nil, session.ErrInvalidState
		}
		next := *sess
		next.ResumeAttempts++
		if err := s.store.CompareAndSwapSession(ctx, id, token, sess.State, nil, &next); err != nil {
			return nil, err
		}
		sess = &next
	}
	if sess.State != session.StateSnapshot {
		// already live; nothing to restore
		if err := memoryTierFixed(sess, opts); err != nil {
			return nil, err
		}
		return sess, nil
	}

	// RestoreInto shapes the new pod as a restore target from the snapshot ref.
	// Every workload restores by unpacking its filesystem archive: a shell gets
	// its home directory and scrollback back under a fresh shell process, agent
	// workloads their workspace, CLI state, and output. All preserve the output
	// byte stream, so a pre-snapshot read cursor remains valid.
	// The restore pod runs the session's own workload type: the type is fixed at
	// creation and a restore never changes it (AC-E1). Sessions stored before
	// the type axis existed carry no type, so normalize to the shell default.
	workload, err := session.NormalizeStoredWorkloadType(sess.WorkloadType)
	if err != nil {
		return nil, err
	}
	model, err := session.NormalizeModel(workload, sess.Model)
	if err != nil {
		return nil, err
	}
	// The plugin selection is as fixed as the model: a restore pod installs the
	// set the session was created with, never the type default (AC-L1).
	plugins, err := session.NormalizePlugins(workload, sess.Plugins)
	if err != nil {
		return nil, err
	}
	effort, err := session.NormalizeReasoningEffort(workload, sess.ReasoningEffort)
	if err != nil {
		return nil, err
	}
	ckpt, err := s.checkpointerFor(workload)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	memory := sess.MemoryTier()
	if opts.MemoryMultiplier != nil {
		memory = *opts.MemoryMultiplier
	}
	spec := k8s.WorkloadSpec{Type: workload, Model: model, Plugins: plugins, ReasoningEffort: effort, MemoryMultiplier: memory, Role: sess.Role}
	// codex-manager retains its DB slot across snapshots; other types can use
	// any free login slot (AC-N3). A full pool leaves the session frozen.
	if spec.AuthSlot, err = s.acquireAuthSlot(ctx, workload, id); err != nil {
		return nil, err
	}
	keepSlot := false
	defer func() {
		if !keepSlot && workload != session.WorkloadTypeCodexManager {
			s.releaseAuthSlotBestEffort(workload, id, nil)
		}
	}()
	pods, err := s.orch.RestoreInto(ctx, id, checkpointRef(sess.Checkpoint), spec)
	if err != nil {
		// The orchestrator reclaims whatever it had provisioned before it
		// returned, so the pods are already gone by here — say so, or the only
		// record of the deletion is the kubelet's.
		round.orchestratorReclaimed(err)
		return nil, err
	}
	round.phaseDone("pods-provisioned", "pod", pods.Workload.Name)
	if err := ctx.Err(); err != nil {
		round.reclaimed(reclaimReason(err), pods.All())
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	// The archive is applied to the workload pod; auxiliary pods hold no
	// session state and are started fresh alongside it (AC-B2, AC-F4).
	if err := ckpt.Restore(ctx, sess.Checkpoint, pods.Workload); err != nil {
		round.reclaimed(reclaimReason(err), pods.All())
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	round.phaseDone("archive-applied")
	if err := ctx.Err(); err != nil {
		round.reclaimed(reclaimReason(err), pods.All())
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	// Same bar as Create: the restored session only counts as active once its
	// workload agent is reachable again (AC-D1/E1).
	if err := s.orch.Reach(ctx, pods.Workload); err != nil {
		round.reclaimed(reclaimReason(err), pods.All())
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	round.phaseDone("agent-reachable")
	if err := ctx.Err(); err != nil {
		round.reclaimed(reclaimReason(err), pods.All())
		s.stopPodsBestEffort(pods.All())
		return nil, err
	}
	now := s.now()
	next := *sess
	next.ResumePending = false
	next.State = session.StateActive
	next.Pod = pods.Workload.Name
	next.AuxiliaryPods = pods.Names()
	next.Model = model
	next.SetMemoryTier(memory)
	next.Checkpoint = nil
	next.LastAccess = now
	if err := s.store.CompareAndSwapSession(
		ctx, id, token, session.StateSnapshot, sess.SnapshotTransaction, &next,
	); err != nil {
		fresh, getErr := s.getSessionBestEffort(id)
		if getErr == nil &&
			fresh.State == session.StateActive &&
			fresh.Pod == pods.Workload.Name &&
			fresh.Checkpoint == nil &&
			fresh.SnapshotTransaction == nil {
			// The API server committed the aggregate update but the response was
			// lost. Deleting these pods here would corrupt an active session.
			keepSlot = true
			return fresh, nil
		}
		if getErr == nil ||
			errors.Is(err, session.ErrConflict) ||
			errors.Is(getErr, session.ErrNotFound) {
			// The authoritative record proves our target was not committed, or
			// the CAS was definitively rejected.
			round.reclaimed(observability.ReasonCommitRejected, pods.All())
			s.stopPodsBestEffort(pods.All())
		}
		if getErr != nil && !errors.Is(err, session.ErrConflict) && !errors.Is(getErr, session.ErrNotFound) {
			// The pods may be live under a committed record; their slot must
			// stay held. A stale lease is reclaimed later (AC-N2).
			keepSlot = true
		}
		return nil, errors.Join(err, getErr)
	}
	keepSlot = true
	s.armAutoArchiveBestEffort(&next)
	return &next, nil
}

// Recover puts a session whose record was lost back from the manifest its last committed
// snapshot left, then restores it like any snapshot (AC-B4). The id must not
// name a session that still exists.
func (s *Service) Recover(ctx context.Context, id string, opts session.RestoreOptions, admit func(*session.Session) error) (*session.Session, error) {
	if err := validRestoreOptions(opts); err != nil {
		return nil, err
	}
	if s.manifests == nil {
		return nil, session.ErrCheckpointDisabled
	}
	if !session.ValidSessionID(id) {
		return nil, session.ErrNotFound
	}
	m, err := s.manifests.GetManifest(ctx, id)
	if err != nil {
		return nil, err
	}
	if m.ID != id {
		return nil, fmt.Errorf("manifest for %s names session %s", id, m.ID)
	}
	if m.AutoArchive != nil && s.autoArchives != nil {
		// The automatic archive wins when its pod's upload is what the key
		// holds; otherwise the key still holds the last snapshot (AC-B5).
		writer, exists, err := s.autoArchives.ArchiveWriter(ctx, m.AutoArchive.Ref)
		if err != nil {
			return nil, err
		}
		if exists && (writer == m.AutoArchive.Writer || m.AutoArchive.Writer == "" || m.Checkpoint.Ref == "") {
			m.Checkpoint = *m.AutoArchive
		}
	}
	if m.Checkpoint.Ref == "" {
		return nil, fmt.Errorf("%w: session %s left no archive", session.ErrNotFound, id)
	}
	frozen := m.SnapshotSession(s.now())
	if frozen.WorkloadType, err = session.NormalizeStoredWorkloadType(frozen.WorkloadType); err != nil {
		return nil, err
	}
	if admit != nil {
		if err := admit(frozen); err != nil {
			return nil, err
		}
	}
	if _, err := s.checkpointerFor(frozen.WorkloadType); err != nil {
		return nil, err
	}
	if err := s.reinstate(ctx, frozen); err != nil {
		return nil, err
	}
	return s.restore(ctx, id, opts)
}

// reinstate writes the frozen record under the session lock.
//
// An id with no record left is the plain recovery of a lost session. An id
// that still has one is reinstated in place only when that record is
// definitively stranded — its workload pod confirmed gone — and only for the
// owner it already names. That is what brings back a session stranded by a
// reclaimed node whose automatic archive could not be adopted: its record is
// the only copy of its metadata, so deleting it to satisfy the refusal would
// destroy what the recovery needs (AC-C5, AC-B4). Anything else is still
// refused as already existing — a session that is still running, a pod whose
// existence cannot be read, a record another tenant holds (AC-K2).
func (s *Service) reinstate(ctx context.Context, frozen *session.Session) error {
	token, err := newID()
	if err != nil {
		return err
	}
	if err := s.store.Lock(ctx, frozen.ID, token); err != nil {
		return err
	}
	defer s.unlockBestEffort(frozen.ID, token)
	existing, err := s.store.Get(ctx, frozen.ID)
	switch {
	case errors.Is(err, session.ErrNotFound):
		return s.store.Put(ctx, frozen)
	case err != nil:
		return err
	}
	if existing.Tenant != frozen.Tenant || !s.strandedByALostPod(ctx, existing) {
		return fmt.Errorf("%w: %s", session.ErrAlreadyExists, frozen.ID)
	}
	// Reclaim what is left of the dead round before the record stops naming it,
	// so the restore that follows does not leave it behind. The workload pod is
	// already gone — that is what was just established — so this only clears
	// pods that outlived it. Leaking one must not fail a recovery, so it is
	// best effort.
	var sourcePod string
	if txn := existing.SnapshotTransaction; txn != nil {
		sourcePod = txn.SourcePod
	}
	s.stopPodsBestEffort(sessionReclaimRefs(existing, sourcePod))
	return s.store.Put(ctx, frozen)
}

// strandedByALostPod reports whether a record is left over from a round whose
// workload pod is definitively gone, so nothing is still being served under it.
// A record holding no pod is not stranded: a snapshot comes back through
// restore, and a round still provisioning one may yet produce it.
func (s *Service) strandedByALostPod(ctx context.Context, sess *session.Session) bool {
	return sess.Pod != "" && s.podDefinitivelyGone(ctx, sess.Pod)
}

// podDefinitivelyGone reports whether a pod is certainly no longer there. Only
// the orchestrator's unambiguous answer counts: a lookup that failed — an RBAC
// denial, an unreachable API server, a timeout — is not evidence of absence and
// reports false. The repair paths that key off this keep a session whose state
// is merely unknown, because reading a transient failure as a dead pod is the
// expensive mistake, not the other way round (AC-C5).
func (s *Service) podDefinitivelyGone(ctx context.Context, pod string) bool {
	if pod == "" {
		return false
	}
	gone, err := s.orch.Gone(ctx, k8s.PodRef{Name: pod})
	if err != nil {
		slog.Warn("pod existence unreadable; not treating it as gone", "pod", pod, "err", err)
		return false
	}
	return gone
}

func (s *Service) getSessionBestEffort(id string) (*session.Session, error) {
	readCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.Get(readCtx, id)
}

// stopPodsBestEffort reclaims a whole provisioning attempt, so a failed create
// or restore leaks no pod (AC-A3 hygiene).
func (s *Service) stopPodsBestEffort(pods []k8s.PodRef) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = s.orch.Stop(cleanupCtx, pods...)
}

// sessionPodRefs builds orchestrator refs for every pod a session record names,
// workload pod first (AC-A2's workload pod plus AC-F4's auxiliary pods). Refs
// rebuilt from stored state carry the name only; the orchestrator falls back to
// its own namespace.
func sessionPodRefs(sess *session.Session) []k8s.PodRef {
	names := sess.Pods()
	refs := make([]k8s.PodRef, 0, len(names))
	for _, name := range names {
		refs = append(refs, k8s.PodRef{Name: name})
	}
	return refs
}

// sessionReclaimRefs is sessionPodRefs plus an extra pod the record may no
// longer name — the snapshot transaction's source pod, which a restore can
// have replaced. Passing both keeps reclamation idempotent without deleting the
// same pod twice.
func sessionReclaimRefs(sess *session.Session, extraPod string) []k8s.PodRef {
	refs := sessionPodRefs(sess)
	if extraPod == "" {
		return refs
	}
	for _, ref := range refs {
		if ref.Name == extraPod {
			return refs
		}
	}
	return append(refs, k8s.PodRef{Name: extraPod})
}

func (s *Service) unlockBestEffort(id, token string) {
	unlockCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = s.store.Unlock(unlockCtx, id, token)
}

// Terminate reclaims the pod (if any) and removes the session (AC-A3). It uses
// the same per-session Lease as snapshot/restore so deletion cannot race a
// restore target into existence or remove metadata underneath a snapshot
// transaction.
func (s *Service) Terminate(ctx context.Context, id string) error {
	return s.terminate(ctx, id, "")
}

// terminate is Terminate when lostPod is empty. Otherwise the session goes
// because lostPod is gone without an archive, and errPodSuperseded is returned
// with nothing changed unless it still runs in that pod. Only the former takes
// the stored archives with it: a session that merely lost its pod can still be
// recovered from its last snapshot (AC-B4).
func (s *Service) terminate(ctx context.Context, id, lostPod string) (retErr error) {
	token, err := newID()
	if err != nil {
		return err
	}
	if err := s.store.Lock(ctx, id, token); err != nil {
		return err
	}
	defer s.unlockBestEffort(id, token)

	operationCtx, stopRenewal := s.renewLeaseContext(ctx, id, token)
	ctx = operationCtx
	deleteCommitted := false
	defer func() {
		// Once deletion commits, absence is authoritative; a simultaneous heartbeat
		// failure must not turn success into an outcome-ambiguous 500 response.
		if err := stopRenewal(); err != nil && !deleteCommitted {
			retErr = errors.Join(retErr, err)
		}
	}()

	sess, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if lostPod != "" && !stillRunsIn(sess, lostPod) {
		return errPodSuperseded
	}
	if sess.SnapshotTransaction != nil {
		expectedTxn := cloneSnapshotTransaction(sess.SnapshotTransaction)
		claimedTxn := cloneSnapshotTransaction(expectedTxn)
		claimedTxn.Owner = token
		next := *sess
		next.SnapshotTransaction = claimedTxn
		if err := s.store.CompareAndSwapSession(
			ctx, id, token, sess.State, expectedTxn, &next,
		); err != nil {
			return err
		}
		sess = &next
	}

	var sourcePod string
	if txn := sess.SnapshotTransaction; txn != nil {
		sourcePod = txn.SourcePod
	}
	signedIn := s.authSlotSignedIn(ctx, sess)
	if lostPod == "" {
		// A pod that kept its URL would upload an archive on its way out, after
		// the deletion below has run.
		s.disarmAutoArchiveBestEffort(sess, sess.Pod)
		if sourcePod != sess.Pod {
			s.disarmAutoArchiveBestEffort(sess, sourcePod)
		}
	}
	for _, ref := range sessionReclaimRefs(sess, sourcePod) {
		if ref.Name == "" {
			continue
		}
		if err := s.orch.Stop(ctx, ref); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	retErr = s.store.Delete(ctx, id, token)
	deleteCommitted = retErr == nil
	if deleteCommitted {
		s.releaseAuthSlotBestEffort(sess.WorkloadType, id, signedIn)
		if lostPod == "" {
			s.deleteSessionObjectsBestEffort(id)
		}
	}
	return retErr
}

const deleteObjectsTimeout = 30 * time.Second

// deleteSessionObjectsBestEffort runs only once the record is gone: the other
// order could leave a session frozen onto an archive that no longer exists.
func (s *Service) deleteSessionObjectsBestEffort(id string) {
	if s.manifests == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), deleteObjectsTimeout)
	defer cancel()
	if err := s.manifests.DeleteSessionObjects(ctx, id); err != nil {
		s.log.Warn("a deleted session's stored archives were not all removed", "session", id, "err", err)
	}
}

// holdingForApproval reports whether the idle count must be held because the
// session is waiting on a human (AC-F3).
//
// Its only caller is the reaper path (idleCutoff != nil) — which is why a
// user-driven Snapshot still freezes a waiting session, as AC-F3 requires.
func (s *Service) holdingForApproval(ctx context.Context, sess *session.Session) bool {
	if !sess.WorkloadType.HasApprovalGate() || sess.Pod == "" {
		return false
	}
	reporter, ok := s.agent.(approvalWaitReporter)
	if !ok {
		return false
	}
	awaiting, err := reporter.AwaitingApproval(ctx, sess.Pod)
	if err != nil {
		slog.Warn("approval wait unreadable; applying the ordinary idle rule",
			"session", sess.ID, "pod", sess.Pod, "err", err)
		return false
	}
	return awaiting
}

// holdingForSchedules reports whether a codex session's idle count must be
// held because its scheduler still has schedules (AC-P3). Like
// holdingForApproval it is asked only on the reaper path, and an unreadable
// answer applies the ordinary idle rule.
func (s *Service) holdingForSchedules(ctx context.Context, sess *session.Session) bool {
	if !sess.WorkloadType.IsCodex() || sess.Pod == "" {
		return false
	}
	reporter, ok := s.agent.(scheduleReporter)
	if !ok {
		return false
	}
	active, err := reporter.ActiveSchedules(ctx, sess.Pod)
	if err != nil {
		slog.Warn("scheduler state unreadable; applying the ordinary idle rule",
			"session", sess.ID, "pod", sess.Pod, "err", err)
		return false
	}
	return active > 0
}

// touch updates LastAccess without changing state.
func (s *Service) touch(ctx context.Context, id string) {
	_ = s.store.Touch(ctx, id, s.now())
}

func (s *Service) touchGet(ctx context.Context, id string) (*session.Session, error) {
	s.touch(ctx, id)
	return s.Get(ctx, id)
}

func (s *Service) checkpointerFor(workload session.WorkloadType) (archive.Checkpointer, error) {
	workload, err := session.NormalizeStoredWorkloadType(workload)
	if err != nil {
		return nil, err
	}
	ckpt := s.ckpts[workload]
	if ckpt == nil || !ckpt.Enabled() {
		// Never reclaim a pod behind synthetic checkpoint metadata: with a gate
		// off, the live pod is the only copy of the session's state.
		return nil, session.ErrCheckpointDisabled
	}
	return ckpt, nil
}

// checkpointRef returns the checkpoint archive reference the restore pod should
// resume from, or "" when there is no checkpoint (the orchestrator then
// provisions a plain fresh pod). Snapshot always records one before a session
// reaches StateSnapshot, so the nil case is defensive.
func checkpointRef(cp *session.Checkpoint) string {
	if cp == nil {
		return ""
	}
	return cp.Ref
}

// dispatchPath renders the ReadResult/WriteResult Path label for the branch that
// activate took. Active is served directly; non-active branches append the op,
// e.g. "idle->active->read" or "snapshot->restore->write".
func dispatchPath(branch, op string) string {
	if branch == "active" {
		return "active"
	}
	return branch + "->" + op
}

// authSlotReporter reads a pod's slot login state (AC-N4); like
// approvalWaitReporter it is an optional capability of the agent client.
type authSlotReporter interface {
	AuthSlotSignedIn(context.Context, string) (bool, error)
}

// acquireAuthSlot leases the session a login slot when its type has a pool,
// and returns nil for every other type (AC-N2).
func (s *Service) acquireAuthSlot(ctx context.Context, workload session.WorkloadType, id string) (*int, error) {
	pool, ok := s.authPools[workload]
	if !ok {
		return nil, nil
	}
	slot, err := pool.Acquire(ctx, id, s.staleAuthHolder)
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

// staleAuthHolder is AC-N2's holder half of the reclaim rule: a holder whose
// record is gone or frozen without a DB can be reclaimed after the age gate.
func (s *Service) staleAuthHolder(ctx context.Context, holder string) (bool, error) {
	sess, err := s.store.Get(ctx, holder)
	if errors.Is(err, session.ErrNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return sess.WorkloadType != session.WorkloadTypeCodexManager && sess.State == session.StateSnapshot && sess.Pod == "", nil
}

// authSlotSignedIn asks the session's pod whether its slot holds a login, so
// the release can rank the slot for the next session (AC-N4). Unknown is nil:
// no pool, no pod, or an agent that does not answer.
func (s *Service) authSlotSignedIn(ctx context.Context, sess *session.Session) *bool {
	if _, ok := s.authPools[sess.WorkloadType]; !ok || sess.Pod == "" {
		return nil
	}
	reporter, ok := s.agent.(authSlotReporter)
	if !ok {
		return nil
	}
	askCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	signedIn, err := reporter.AuthSlotSignedIn(askCtx, sess.Pod)
	if err != nil {
		slog.Warn("auth slot state unreadable; releasing without it", "session", sess.ID, "err", err)
		return nil
	}
	return &signedIn
}

// releaseAuthSlotBestEffort gives the session's slot back. A failure only
// leaves a lease the next acquire reclaims (AC-N2, AC-N3), so it never fails
// the freeze or delete that called it.
func (s *Service) releaseAuthSlotBestEffort(workload session.WorkloadType, id string, signedIn *bool) {
	pool, ok := s.authPools[workload]
	if !ok {
		return
	}
	releaseCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Release(releaseCtx, id, signedIn); err != nil {
		slog.Warn("auth slot release failed; the next acquire reclaims it", "session", id, "err", err)
	}
}

// workAgent is the agent capability behind the agreed work records (AC-N9).
type workAgent interface {
	WorkTasks(ctx context.Context, pod string, limit int, afterID, status, sessionID string) (session.WorkTaskPage, error)
	WorkTurns(ctx context.Context, pod, taskID string, cursor session.WorkTurnCursor, limit int, openOnly bool) (session.WorkTurnPage, error)
}

// workMonitorAgent is the capability behind where the monitor lane stands
// (AC-N16). It is a second interface rather than a method on workAgent so that
// an agent image which has the work records but not this read is reported as
// not offering it, rather than making the records themselves unsupported.
type workMonitorAgent interface {
	WorkMonitor(ctx context.Context, pod string) (session.WorkMonitorView, error)
}

// workReadable is the check every call on this path shares: the slot keeps work
// records, a live pod holds the slot now, and this deployment's agent can be
// asked. The records belong to the slot rather than to the session, so a
// session with no live pod is unavailable rather than empty — the rows are
// still on the volume, and claiming "no tasks" would be wrong.
//
// Spanned because it reads the session record a second time under the same
// request — the admission check in the API layer read it first — and a trace
// that shows two unnamed store reads in a row cannot say whether the second is
// this gate or a retry of the first.
func (s *Service) workReadable(ctx context.Context, id string) (*session.Session, workAgent, error) {
	ctx, span := observability.StartSpan(ctx, "work records readable", observability.SpanKindInternal)
	defer span.End()
	sess, err := s.Get(ctx, id)
	if err != nil {
		span.Fail(err)
		return sess, nil, err
	}
	if sess.WorkloadType != session.WorkloadTypeCodexManager {
		err := fmt.Errorf("%w: only codex-chat sessions keep work records", session.ErrWorkUnsupported)
		span.Fail(err)
		return sess, nil, err
	}
	if sess.State == session.StateSnapshot || sess.Pod == "" {
		span.Fail(session.ErrWorkUnavailable)
		return sess, nil, session.ErrWorkUnavailable
	}
	agentW, ok := s.agent.(workAgent)
	if !ok {
		err := fmt.Errorf("%w: this deployment's agent offers no work records", session.ErrWorkUnsupported)
		span.Fail(err)
		return sess, nil, err
	}
	return sess, agentW, nil
}

// WorkTasks reads one keyset page of the slot's work tasks (AC-N9). Passive:
// no restore, no access, no turn — opening a panel never wakes a session.
func (s *Service) WorkTasks(
	ctx context.Context, id string, limit int, afterID, status, sessionID string,
) (session.WorkTaskPage, error) {
	empty := session.WorkTaskPage{Tasks: []session.WorkTaskRecord{}}
	if status != "" && !session.IsWorkStatus(status) {
		return empty, fmt.Errorf("%w: status must be one of %s",
			session.ErrInvalidInput, strings.Join(session.WorkStatuses, ", "))
	}
	sess, agentW, err := s.workReadable(ctx, id)
	if err != nil {
		return empty, err
	}
	return agentW.WorkTasks(ctx, sess.Pod, limit, afterID, status, sessionID)
}

// WorkMonitor reads where the session's monitor lane stands (AC-N16). Passive
// in the same way the two page reads are: no restore, no access, no turn — and
// it queues the monitor nothing, so opening the panel cannot be a second way to
// ask for work.
//
// It shares workReadable's checks, which means a snapshot session is
// unavailable rather than unpaired: the handover rows are still on the slot's
// volume, and answering "no monitor" for a session that has one would be the
// reassuring wrong answer this view exists to avoid.
func (s *Service) WorkMonitor(ctx context.Context, id string) (session.WorkMonitorView, error) {
	sess, _, err := s.workReadable(ctx, id)
	if err != nil {
		return session.WorkMonitorView{}, err
	}
	agentM, ok := s.agent.(workMonitorAgent)
	if !ok {
		return session.WorkMonitorView{}, fmt.Errorf(
			"%w: this deployment's agent cannot be asked where the monitor lane stands",
			session.ErrWorkUnsupported)
	}
	return agentM.WorkMonitor(ctx, sess.Pod)
}

// WorkTurns reads one keyset page of one task's turns (AC-N9).
func (s *Service) WorkTurns(
	ctx context.Context, id, taskID string, cursor session.WorkTurnCursor, limit int, openOnly bool,
) (session.WorkTurnPage, error) {
	empty := session.WorkTurnPage{Turns: []session.WorkTurn{}}
	if !workRecordID.MatchString(taskID) {
		return empty, fmt.Errorf("%w: task id must be 1..128 letters, digits, _ or -", session.ErrInvalidInput)
	}
	sess, agentW, err := s.workReadable(ctx, id)
	if err != nil {
		return empty, err
	}
	return agentW.WorkTurns(ctx, sess.Pod, taskID, cursor, limit, openOnly)
}
