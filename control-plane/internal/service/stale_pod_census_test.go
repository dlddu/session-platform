package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// TestLeftoverCensusReportsEveryKind: the census is what an alert reads, so a
// kind the sweep saw none of has to say zero. A series that disappears reads as
// "no data", which is also what a sweep that stopped running looks like — and
// telling those two apart is the whole point of having the number.
func TestLeftoverCensusReportsEveryKind(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	svc := newService()
	sess, err := svc.Create(ctx, session.CreateRequest{Name: "frozen"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	pod := sess.Pod
	if _, err := svc.Snapshot(ctx, sess.ID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
		Name: pod, UID: "u1", Node: "node-a", SessionID: sess.ID,
		WorkloadType: session.WorkloadTypeShell, CreatedAt: now.Add(-24 * time.Hour),
	}}}
	metrics := observability.NewMetrics()
	scanner := service.NewLeftoverPodScanner(svc, lister, 30*time.Minute, func() time.Time { return now }, nil).
		WithCensusMetrics(metrics)

	if _, err := scanner.ScanOnce(ctx); err != nil {
		t.Fatalf("scan: %v", err)
	}
	b := &strings.Builder{}
	if err := metrics.WritePrometheus(b); err != nil {
		t.Fatalf("write metrics: %v", err)
	}
	got := b.String()
	if !strings.Contains(got, `session_platform_leftover_pods{kind="reclaimable"} 1`) {
		t.Errorf("the snapshotted session's leftover pod is not counted:\n%s", got)
	}
	// Kinds the sweep saw none of still carry a zero.
	for _, kind := range []string{"current", "superseded", "unrecorded", "protected", "terminating", "settling"} {
		want := `session_platform_leftover_pods{kind="` + kind + `"} 0`
		if !strings.Contains(got, want) {
			t.Errorf("missing %q — a kind with no pods must say zero, not vanish", want)
		}
	}
}

// TestLeftoverCensusWithoutMetricsIsHarmless: the scanner is useful on its own
// and a nil registry must not change what it answers.
func TestLeftoverCensusWithoutMetricsIsHarmless(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	lister := &fakePodLister{pods: []k8s.ObservedWorkloadPod{{
		Name: "sess-ghost-r1", UID: "u2", Node: "node-b", SessionID: "ghost",
		WorkloadType: session.WorkloadTypeClaudeCode, CreatedAt: time.Now().Add(-24 * time.Hour).UTC(),
	}}}

	found, err := service.NewLeftoverPodScanner(svc, lister, time.Minute, nil, nil).ScanOnce(ctx)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(found) != 1 || found[0].Kind != service.KindUnrecorded {
		t.Fatalf("found = %+v, want one unrecorded pod", found)
	}
}
