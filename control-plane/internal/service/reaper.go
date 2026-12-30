package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// IdleReaper is the operational idle->snapshot trigger (AC-B1, AC-D5, AC-A3).
//
// Scope: it implements only the plain "idle >= maxIdle -> snapshot" rule. The
// finer trigger policy stays deferred — see the TODO(policy) on session.MaxIdle,
// which docs/doc-tracker.md anchors to.
type IdleReaper struct {
	mgr      session.Manager
	maxIdle  time.Duration
	interval time.Duration
	now      func() time.Time
	log      *slog.Logger
	// failures counts consecutive snapshot failures per session. A session id
	// is an unbounded key, which is why it lives in a map here and in the log
	// line, never in a metric label.
	failures map[string]int
	// retryAt is when a stuck session's snapshot is attempted next.
	retryAt    map[string]time.Time
	stuckAfter int
	metrics    *observability.Metrics
}

// DefaultStuckSnapshotRounds is how many consecutive failures make a session's
// snapshot stuck rather than merely unlucky.
//
// A snapshot fails transiently often enough — a busy agent, a brief apiserver
// hiccup — that treating the first failure as an incident would train everyone
// to ignore it. What is not transient is a failure whose cause cannot change by
// retrying: an archive over the size limit is the same size on the next scan,
// and a session that exceeded it kept its pod, and its node, for fifteen days
// while the reaper retried every six minutes.
const DefaultStuckSnapshotRounds = 3

// A stuck snapshot is retried ever more rarely, up to stuckRetryMax apart. Each
// attempt holds the session's Lease until the agent gives up, so retrying on
// every scan leaves almost no moment in which the session can be read.
const (
	stuckRetryMin = 15 * time.Minute
	stuckRetryMax = 6 * time.Hour
)

func stuckRetryDelay(failuresPastThreshold int) time.Duration {
	delay := stuckRetryMin
	for ; failuresPastThreshold > 0 && delay < stuckRetryMax; failuresPastThreshold-- {
		delay *= 2
	}
	return min(delay, stuckRetryMax)
}

type idleSnapshotManager interface {
	SnapshotIfIdle(context.Context, string, time.Time) (*session.Session, bool, error)
}

// lostPodReconciler resolves sessions whose pod disappeared (AC-C5, AC-B5)
// without waiting for a client to touch them.
type lostPodReconciler interface {
	ReconcileLostPod(context.Context, *session.Session) (bool, error)
}

// autoArchiveRefresher keeps live pods' automatic-archive URLs valid (AC-B5).
type autoArchiveRefresher interface {
	RefreshAutoArchiveTargets(context.Context, []*session.Session)
}

// NewIdleReaper builds a reaper over the session manager. now defaults to
// time.Now().UTC() and log to slog.Default() when nil.
func NewIdleReaper(mgr session.Manager, maxIdle, interval time.Duration, now func() time.Time, log *slog.Logger) *IdleReaper {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	if log == nil {
		log = slog.Default()
	}
	return &IdleReaper{
		mgr: mgr, maxIdle: maxIdle, interval: interval, now: now, log: log,
		failures: map[string]int{}, retryAt: map[string]time.Time{}, stuckAfter: DefaultStuckSnapshotRounds,
	}
}

// WithStuckSnapshotMetrics attaches the registry the reaper reports stuck
// snapshots to, and optionally overrides the threshold (0 keeps the default).
// It returns the reaper so a caller can wire it inline, and is separate from
// the constructor because every existing call site predates it.
func (r *IdleReaper) WithStuckSnapshotMetrics(m *observability.Metrics, stuckAfter int) *IdleReaper {
	r.metrics = m
	if stuckAfter > 0 {
		r.stuckAfter = stuckAfter
	}
	return r
}

// Run scans once per interval until ctx is cancelled.
func (r *IdleReaper) Run(ctx context.Context) {
	t := time.NewTicker(r.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.ScanOnce(ctx)
		}
	}
}

// ScanOnce snapshots every session whose idle time has reached maxIdle and
// returns how many it snapshotted. Per-session errors are logged and skipped so
// one bad session does not block the rest; only a failure to list sessions
// aborts the scan.
func (r *IdleReaper) ScanOnce(ctx context.Context) (int, error) {
	sessions, err := r.mgr.List(ctx)
	if err != nil {
		r.log.Warn("idle reaper: list sessions failed", "err", err)
		return 0, err
	}
	if refresher, ok := r.mgr.(autoArchiveRefresher); ok {
		refresher.RefreshAutoArchiveTargets(ctx, sessions)
	}
	lost, _ := r.mgr.(lostPodReconciler)
	now := r.now()
	cutoff := now.Add(-r.maxIdle)
	snapshotted := 0
	seen := make(map[string]struct{}, len(sessions))
	for _, sess := range sessions {
		seen[sess.ID] = struct{}{}
		if sess.State == session.StateSnapshot {
			delete(r.failures, sess.ID) // frozen: whatever failed before is settled
			delete(r.retryAt, sess.ID)
			continue
		}
		if lost != nil {
			handled, err := lost.ReconcileLostPod(ctx, sess)
			if err != nil {
				r.log.Warn("idle reaper: lost pod unresolved", "session", sess.ID, "pod", sess.Pod, "err", err)
				continue
			}
			if handled {
				r.log.Info("idle reaper: resolved a session that lost its pod (AC-C5, AC-B5)", "session", sess.ID, "pod", sess.Pod)
				continue
			}
		}
		idle := sess.IdleFor(now)
		if idle < r.maxIdle {
			// Used since it failed, so what failed may have changed.
			delete(r.retryAt, sess.ID)
			continue // still within the idle budget (e.g. the 59-minute boundary)
		}
		if now.Before(r.retryAt[sess.ID]) {
			continue
		}
		didSnapshot := true
		var snapshotErr error
		if guarded, ok := r.mgr.(idleSnapshotManager); ok {
			_, didSnapshot, snapshotErr = guarded.SnapshotIfIdle(ctx, sess.ID, cutoff)
		} else {
			_, snapshotErr = r.mgr.Snapshot(ctx, sess.ID)
		}
		if snapshotErr != nil {
			if errors.Is(snapshotErr, session.ErrCheckpointDisabled) {
				r.log.Debug("idle reaper: workload snapshot strategy disabled", "session", sess.ID)
				continue
			}
			r.failures[sess.ID]++
			r.metrics.IdleSnapshotFailed()
			// Past the threshold the line changes level, not just wording. A
			// cause that cannot change by retrying produces an unbroken run of
			// identical WARNs, and a run of WARNs is what nobody reads.
			if n := r.failures[sess.ID]; n >= r.stuckAfter {
				// Counted from now, not from the scan's start: an attempt can take minutes.
				retry := r.now().Add(stuckRetryDelay(n - r.stuckAfter))
				r.retryAt[sess.ID] = retry
				r.log.Error("idle reaper: snapshot keeps failing, the pod and its node stay held",
					"session", sess.ID, "pod", sess.Pod, "idle", idle.String(), "consecutive", n, "retry_at", retry, "err", snapshotErr)
			} else {
				r.log.Warn("idle reaper: snapshot failed", "session", sess.ID, "idle", idle.String(), "err", snapshotErr)
			}
			continue
		}
		// Anything that is not a failure breaks the run, including a guarded
		// scan that decided not to snapshot: the counter measures consecutive
		// failures, and that was not one.
		delete(r.failures, sess.ID)
		delete(r.retryAt, sess.ID)
		if !didSnapshot {
			continue
		}
		snapshotted++
		r.log.Info("idle reaper: snapshotted idle session (AC-B1)", "session", sess.ID, "idle", idle.String())
	}
	// A session that is gone stops being stuck. Without this the gauge would
	// only ever climb, and a number that never falls is not a signal.
	for id := range r.failures {
		if _, ok := seen[id]; !ok {
			delete(r.failures, id)
		}
	}
	for id := range r.retryAt {
		if _, ok := seen[id]; !ok {
			delete(r.retryAt, id)
		}
	}
	r.metrics.IdleSnapshotStuckSessions(r.stuckCount())
	return snapshotted, nil
}

// StuckSnapshots reports the sessions whose snapshot has failed at least
// stuckAfter times in a row, with their counts, so a caller can name them
// without reading the log.
func (r *IdleReaper) StuckSnapshots() map[string]int {
	stuck := map[string]int{}
	for id, n := range r.failures {
		if n >= r.stuckAfter {
			stuck[id] = n
		}
	}
	return stuck
}

func (r *IdleReaper) stuckCount() int {
	n := 0
	for _, count := range r.failures {
		if count >= r.stuckAfter {
			n++
		}
	}
	return n
}
