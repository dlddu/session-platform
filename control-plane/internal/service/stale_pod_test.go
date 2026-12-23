package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// fakePodLister stands in for the cluster: the scanner's whole job is to
// compare what the apiserver reports against the stored records, so the test
// states the cluster side directly.
type fakePodLister struct {
	pods []k8s.ObservedWorkloadPod
	err  error
}

func (f *fakePodLister) ListWorkloadPods(context.Context) ([]k8s.ObservedWorkloadPod, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.pods, nil
}

func kindOf(t *testing.T, found []service.Leftover, pod string) service.LeftoverKind {
	t.Helper()
	for _, item := range found {
		if item.Pod.Name == pod {
			return item.Kind
		}
	}
	t.Fatalf("pod %q missing from the scan", pod)
	return ""
}

// TestLeftoverPodScanClassification pins the mechanical predicate: a pod is
// leftover only when a record positively states that it is not the session's
// current pod. Everything the records do not state is protected.
func TestLeftoverPodScanClassification(t *testing.T) {
	ctx := context.Background()
	const grace = 30 * time.Minute
	// Every pod is aged past the grace period unless a case says otherwise, so
	// the assertions do not depend on the wall clock.
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	old := now.Add(-24 * time.Hour)

	t.Run("a pod the record names is current", func(t *testing.T) {
		svc := newService()
		sess, err := svc.Create(ctx, session.CreateRequest{Name: "live"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: sess.Pod, UID: "u1", Node: "node-a", SessionID: sess.ID,
			WorkloadType: session.WorkloadTypeShell, CreatedAt: old,
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		if got := kindOf(t, found, sess.Pod); got != service.KindCurrent {
			t.Errorf("kind = %q, want current", got)
		}
	})

	t.Run("a pod the record does not name is superseded and sweepable", func(t *testing.T) {
		svc := newService()
		sess, err := svc.Create(ctx, session.CreateRequest{Name: "restored"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		// The record still names its own pod; this is the one a provisioning
		// round left behind beside it.
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: sess.Pod + "-rstale", UID: "u2", Node: "node-b", SessionID: sess.ID,
			WorkloadType: session.WorkloadTypeShell, CreatedAt: old,
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		got := kindOf(t, found, sess.Pod+"-rstale")
		if got != service.KindSuperseded {
			t.Fatalf("kind = %q, want superseded", got)
		}
		if !got.Swept() {
			t.Error("a superseded pod is what the mechanical sweep exists for")
		}
	})

	t.Run("a snapshotted session's pod is reclaimable and sweepable", func(t *testing.T) {
		svc := newService()
		sess, err := svc.Create(ctx, session.CreateRequest{Name: "frozen"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		pod := sess.Pod
		if _, err := svc.Snapshot(ctx, sess.ID); err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		// The record now names no pods at all, yet the pod kept running.
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: pod, UID: "u3", Node: "node-c", SessionID: sess.ID,
			WorkloadType: session.WorkloadTypeShell, CreatedAt: old,
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		got := kindOf(t, found, pod)
		if got != service.KindReclaimable {
			t.Fatalf("kind = %q, want reclaimable", got)
		}
		if !got.Swept() {
			t.Error("a snapshotted session's leftover pod is sweepable")
		}
	})

	t.Run("a pod no record mentions is unrecorded and never swept", func(t *testing.T) {
		svc := newService()
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: "sess-ghost-r1", UID: "u4", Node: "node-d", SessionID: "ghost",
			WorkloadType: session.WorkloadTypeClaudeCode, CreatedAt: old,
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		got := kindOf(t, found, "sess-ghost-r1")
		if got != service.KindUnrecorded {
			t.Fatalf("kind = %q, want unrecorded", got)
		}
		if got.Swept() {
			t.Error("no record states anything about this pod, so the sweep must not act on it")
		}
	})

	t.Run("the manager lane and an unstated type are protected", func(t *testing.T) {
		svc := newService()
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{
			{Name: "sess-manager", UID: "u5", Node: "node-e", SessionID: "manager",
				WorkloadType: session.WorkloadTypeCodexManager, CreatedAt: old},
			{Name: "sess-untyped", UID: "u6", Node: "node-f", SessionID: "untyped", CreatedAt: old},
		}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, pod := range []string{"sess-manager", "sess-untyped"} {
			got := kindOf(t, found, pod)
			if got != service.KindProtected {
				t.Errorf("%s kind = %q, want protected", pod, got)
			}
			if got.Swept() {
				t.Errorf("%s must never be swept", pod)
			}
		}
	})

	t.Run("a pod already going is terminating, not leftover", func(t *testing.T) {
		svc := newService()
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: "sess-going", UID: "u7", Node: "node-g", SessionID: "going",
			WorkloadType: session.WorkloadTypeShell, CreatedAt: old, Terminating: true,
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		if got := kindOf(t, found, "sess-going"); got != service.KindTerminating {
			t.Errorf("kind = %q, want terminating", got)
		}
	})

	t.Run("young disagreement is settling, not a verdict", func(t *testing.T) {
		svc := newService()
		sess, err := svc.Create(ctx, session.CreateRequest{Name: "just-provisioned"})
		if err != nil {
			t.Fatalf("create: %v", err)
		}
		// Same shape as the superseded case, differing only in age: a pod the
		// record has not caught up with yet must not be called leftover.
		lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
			Name: sess.Pod + "-rfresh", UID: "u8", Node: "node-h", SessionID: sess.ID,
			WorkloadType: session.WorkloadTypeShell, CreatedAt: now.Add(-time.Minute),
		}}}
		found, err := service.NewLeftoverPodScanner(svc, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		got := kindOf(t, found, sess.Pod+"-rfresh")
		if got != service.KindSettling {
			t.Fatalf("kind = %q, want settling", got)
		}
		if got.Swept() {
			t.Error("the grace period exists so a provisioning race is not read as leftover")
		}
	})
}

// TestLeftoverPodScanAbortsOnReadFailure: a half-read of either side would
// invent leftovers or hide them, so neither failure may be rounded down to an
// empty result.
func TestLeftoverPodScanAbortsOnReadFailure(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	boom := errors.New("apiserver unavailable")
	lister := &fakePodLister{err: boom}

	found, err := service.NewLeftoverPodScanner(svc, lister, time.Minute, nil, nil).ScanOnce(ctx)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the list failure", err)
	}
	if found != nil {
		t.Errorf("found = %v, want nothing reported when the cluster could not be read", found)
	}
}

// TestLeftoverPodScanWithAnInFlightSnapshot pins which pod a snapshot
// transaction speaks for.
//
// This is drawn from a session whose agent answered the checkpoint request with
// 408 for nineteen days. The idle reaper retried every few minutes and every
// round wrote a fresh preparing transaction, so the record was almost never
// without one. A scanner that reads "a transaction exists" as settling leaves
// that session's other pod — 463 hours old, named by nothing — outside the
// sweep permanently, which is the one outcome the sweep exists to prevent.
func TestLeftoverPodScanWithAnInFlightSnapshot(t *testing.T) {
	ctx := context.Background()
	const grace = 30 * time.Minute
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	old := now.Add(-463 * time.Hour)
	const (
		sourcePod   = "sess-wedged-r6afc9b02"
		besidePod   = "sess-wedged-r36543d82"
		sessionID   = "wedged"
		podWorkload = session.WorkloadTypeClaudeCode
	)
	record := &session.Session{
		ID: sessionID, WorkloadType: podWorkload, State: session.StateActive, Pod: sourcePod,
		SnapshotTransaction: &session.SnapshotTransaction{
			Generation: "g1", Owner: "g1", SourcePod: sourcePod,
			Phase: session.SnapshotPhasePreparing,
		},
	}
	lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{
		{Name: sourcePod, UID: "u1", Node: "node-a", SessionID: sessionID, WorkloadType: podWorkload, CreatedAt: old},
		{Name: besidePod, UID: "u2", Node: "node-b", SessionID: sessionID, WorkloadType: podWorkload, CreatedAt: old},
	}}
	mgr := staleList{newService(), []*session.Session{record}}

	found, err := service.NewLeftoverPodScanner(mgr, lister, grace, func() time.Time { return now }, nil).ScanOnce(ctx)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	// The record still names the source pod, so it is current either way; what
	// the transaction must not do is extend that cover to the pod beside it.
	if got := kindOf(t, found, sourcePod); got.Swept() {
		t.Errorf("the pod being archived has kind %q; it must never be swept", got)
	}
	if got := kindOf(t, found, besidePod); got != service.KindSuperseded {
		t.Errorf("kind = %q, want superseded: no record names this pod and the transaction is about another one", got)
	}
}

// TestLeftoverPodScanSettlesTheSnapshotSourcePod: the narrow case the
// transaction check is for. Between the commit and the record naming no pods,
// the source pod is one the records are actively mid-change about, and age
// alone cannot tell that apart from abandonment.
func TestLeftoverPodScanSettlesTheSnapshotSourcePod(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	const sourcePod = "sess-committing-r1"
	record := &session.Session{
		ID: "committing", WorkloadType: session.WorkloadTypeShell, State: session.StateActive,
		SnapshotTransaction: &session.SnapshotTransaction{
			Generation: "g1", Owner: "g1", SourcePod: sourcePod,
			Phase: session.SnapshotPhaseCommitting,
		},
	}
	lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
		Name: sourcePod, UID: "u1", Node: "node-a", SessionID: record.ID,
		WorkloadType: session.WorkloadTypeShell, CreatedAt: now.Add(-24 * time.Hour),
	}}}
	mgr := staleList{newService(), []*session.Session{record}}

	found, err := service.NewLeftoverPodScanner(mgr, lister, 30*time.Minute, func() time.Time { return now }, nil).ScanOnce(ctx)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if got := kindOf(t, found, sourcePod); got != service.KindSettling {
		t.Fatalf("kind = %q, want settling: the snapshot reclaiming this pod is still in flight", got)
	}
}
