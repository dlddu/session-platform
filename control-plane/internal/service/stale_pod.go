package service

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// LeftoverKind is what one workload pod is, judged against the session records.
//
// The judgement is deliberately coarse and mechanical. It asks only what the
// records already state — never what a pod "looks like" or what its name
// suggests — because a sweep that infers ownership is a sweep that eventually
// deletes a live session's pod.
type LeftoverKind string

const (
	// KindCurrent: a record names this pod. Nothing to do.
	KindCurrent LeftoverKind = "current"
	// KindSuperseded: the record exists and names *other* pods, so this one is
	// what a provisioning round left behind — typically a restore that brought
	// up a fresh pod while the previous one kept running.
	KindSuperseded LeftoverKind = "superseded"
	// KindReclaimable: the record exists, says the session is snapshotted, and
	// names no pods at all. The platform considers the session switched off
	// while the pod is still running.
	KindReclaimable LeftoverKind = "reclaimable"
	// KindUnrecorded: no record mentions this pod's session id. The platform
	// does not know the session at all, so no archive of it can exist and
	// nothing will ever bring it back — but equally, nothing says what it was
	// doing. It is swept only when its agent says it never held session state.
	KindUnrecorded LeftoverKind = "unrecorded"
	// KindProtected: a pod the sweep must not judge — the manager lane, or a
	// pod whose workload type the cluster does not state.
	KindProtected LeftoverKind = "protected"
	// KindTerminating: the apiserver already accepted a delete for this pod.
	KindTerminating LeftoverKind = "terminating"
	// KindSettling: the records and the cluster disagree, but not for long
	// enough to call it leftover. A fresh pod whose record has not been written
	// yet looks exactly like a superseded one; the only difference is age.
	KindSettling LeftoverKind = "settling"
)

// Leftover is one classified pod together with the record it was judged
// against, so a report can say *why* without a second lookup.
type Leftover struct {
	Pod  k8s.ObservedWorkloadPod
	Kind LeftoverKind
	// RecordState is the stored session's state, or empty when no record
	// exists. RecordPods is what the record names as the session's pods.
	RecordState session.State
	RecordPods  []string
}

// Swept reports whether this kind is one the mechanical sweep may act on.
// Only the two shapes where a record positively states that the pod is not the
// session's current pod qualify. Everything else — including KindUnrecorded,
// where no record states anything — is left for a judgement with more context
// than a predicate has.
func (k LeftoverKind) Swept() bool {
	return k == KindSuperseded || k == KindReclaimable
}

// workloadPodLister is the slice of the orchestrator a sweep needs.
type workloadPodLister interface {
	ListWorkloadPods(context.Context) ([]k8s.ObservedWorkloadPod, error)
}

// LeftoverPodScanner compares the workload pods the cluster holds against the
// session records and classifies the difference.
//
// Classifying only ever reads. Acting on what it finds is a separate step, off
// unless WithSweep turns it on (leftover_sweep.go).
type LeftoverPodScanner struct {
	mgr     session.Manager
	pods    workloadPodLister
	grace   time.Duration
	now     func() time.Time
	log     *slog.Logger
	metrics *observability.Metrics

	reclaimer    leftoverReclaimer
	namespace    string
	sweepEnabled bool
}

// WithCensusMetrics attaches the registry each scan reports its census to. It
// returns the scanner so a caller can wire it inline.
func (s *LeftoverPodScanner) WithCensusMetrics(m *observability.Metrics) *LeftoverPodScanner {
	s.metrics = m
	return s
}

// NewLeftoverPodScanner builds a scanner. grace is how long the cluster and the
// records are allowed to disagree before the difference counts as leftover;
// now defaults to time.Now().UTC() and log to slog.Default() when nil.
func NewLeftoverPodScanner(mgr session.Manager, pods workloadPodLister, grace time.Duration, now func() time.Time, log *slog.Logger) *LeftoverPodScanner {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	if log == nil {
		log = slog.Default()
	}
	return &LeftoverPodScanner{mgr: mgr, pods: pods, grace: grace, now: now, log: log}
}

// Run scans once per interval until ctx is cancelled.
func (s *LeftoverPodScanner) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.ScanOnce(ctx); err != nil {
				s.log.Warn("leftover pod scan failed", "err", err)
			}
		}
	}
}

// ScanOnce classifies every workload pod once and reports what it found.
//
// Either read failing aborts the scan rather than being treated as an empty
// result: a session list that failed would make every pod look unrecorded, and
// a pod list that failed would make every leftover look already gone. Both are
// the kind of confident wrong answer this scan exists to avoid.
func (s *LeftoverPodScanner) ScanOnce(ctx context.Context) ([]Leftover, error) {
	pods, err := s.pods.ListWorkloadPods(ctx)
	if err != nil {
		return nil, err
	}
	sessions, err := s.mgr.List(ctx)
	if err != nil {
		return nil, err
	}
	records := make(map[string]*session.Session, len(sessions))
	for _, sess := range sessions {
		records[sess.ID] = sess
	}
	now := s.now()
	found := make([]Leftover, 0, len(pods))
	counts := map[LeftoverKind]int{}
	for _, pod := range pods {
		item := s.classify(pod, records[pod.SessionID], now)
		counts[item.Kind]++
		found = append(found, item)
		if item.Kind == KindCurrent || item.Kind == KindTerminating {
			continue
		}
		// Identifiers go to the log, never to a metric label — see
		// internal/observability on why.
		s.log.Info("leftover pod observed",
			"kind", string(item.Kind), "session", pod.SessionID, "pod", pod.Name,
			"node", pod.Node, "workload", string(pod.WorkloadType),
			"age", now.Sub(pod.CreatedAt).Truncate(time.Minute).String(),
			"record_state", string(item.RecordState), "record_pods", item.RecordPods,
			"sweepable", item.Kind.Swept())
	}
	s.log.Info("leftover pod scan finished",
		"pods", len(pods), "current", counts[KindCurrent], "superseded", counts[KindSuperseded],
		"reclaimable", counts[KindReclaimable], "unrecorded", counts[KindUnrecorded],
		"protected", counts[KindProtected], "terminating", counts[KindTerminating],
		"settling", counts[KindSettling])
	census := make(map[string]int, len(counts))
	for kind, n := range counts {
		census[string(kind)] = n
	}
	s.metrics.LeftoverPodCensus(census)
	s.sweep(ctx, found)
	return found, nil
}

// classify answers for one pod. The order of the checks is the safety order:
// every reason to leave a pod alone is settled before any reason to act on it.
func (s *LeftoverPodScanner) classify(pod k8s.ObservedWorkloadPod, record *session.Session, now time.Time) Leftover {
	item := Leftover{Pod: pod}
	if record != nil {
		item.RecordState, item.RecordPods = record.State, record.Pods()
	}
	switch {
	case pod.Terminating:
		item.Kind = KindTerminating
	case pod.WorkloadType == "" || pod.WorkloadType == session.WorkloadTypeCodexManager:
		// The manager lane is what supervises the others; reclaiming it would
		// remove the supervisor. An unstated workload type is protected for the
		// plainer reason that the sweep cannot tell what it is holding.
		item.Kind = KindProtected
	case record == nil && now.Sub(pod.CreatedAt) < s.grace:
		// A create writes its record only once the pod answers.
		item.Kind = KindSettling
	case record == nil:
		item.Kind = KindUnrecorded
	case slices.Contains(record.Pods(), pod.Name):
		item.Kind = KindCurrent
	case record.SnapshotTransaction != nil && record.SnapshotTransaction.SourcePod == pod.Name:
		// A snapshot is mid-flight for *this* pod: the record is between states
		// and will name a different pod set once it commits or rolls back.
		//
		// Scoped to the transaction's source pod on purpose. A session whose agent
		// cannot be checkpointed is retried by the idle reaper every few minutes,
		// and every round writes a fresh preparing transaction — so "a transaction
		// exists" is a condition that never clears, and reading it as settling
		// would hide every *other* pod of that session from the sweep for as long
		// as the agent stays broken. A transaction states something about the pod
		// being archived and nothing at all about the pods beside it.
		item.Kind = KindSettling
	case now.Sub(pod.CreatedAt) < s.grace:
		// A pod provisioned moments ago whose record has not been written yet
		// is indistinguishable from one left behind. Age is the only thing that
		// separates them, so young disagreement is not yet a verdict.
		item.Kind = KindSettling
	case record.State == session.StateSnapshot:
		item.Kind = KindReclaimable
	default:
		item.Kind = KindSuperseded
	}
	return item
}
