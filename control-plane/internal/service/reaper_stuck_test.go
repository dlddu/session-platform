package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// failingSnapshotManager fails every idle snapshot with the same cause, the way
// an over-size archive or an agent deadline does: retrying changes nothing.
type failingSnapshotManager struct {
	*service.Service
	err    error
	healed bool
}

func (m *failingSnapshotManager) SnapshotIfIdle(ctx context.Context, id string, cutoff time.Time) (*session.Session, bool, error) {
	if m.healed {
		return m.Service.SnapshotIfIdle(ctx, id, cutoff)
	}
	return nil, false, m.err
}

func metricsText(t *testing.T, m *observability.Metrics) string {
	t.Helper()
	b := &strings.Builder{}
	if err := m.WritePrometheus(b); err != nil {
		t.Fatalf("write metrics: %v", err)
	}
	return b.String()
}

// TestIdleReaperReportsStuckSnapshots: a snapshot whose cause cannot change by
// retrying must become visible as something other than another WARN. The pod it
// leaves running holds a node for as long as the failure lasts.
func TestIdleReaperReportsStuckSnapshots(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	sess, err := svc.Create(ctx, session.CreateRequest{Name: "archive-too-large"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	mgr := &failingSnapshotManager{Service: svc, err: errors.New("workload archive exceeds 4294967296 bytes")}
	metrics := observability.NewMetrics()
	now := sess.LastAccess.Add(session.MaxIdle + time.Minute)
	clock := func() time.Time { return now }
	reaper := service.NewIdleReaper(mgr, session.MaxIdle, time.Hour, clock, nil).
		WithStuckSnapshotMetrics(metrics, 3)

	// Under the threshold the session is merely unlucky, not stuck.
	for i := 0; i < 2; i++ {
		if _, err := reaper.ScanOnce(ctx); err != nil {
			t.Fatalf("scan %d: %v", i, err)
		}
	}
	if stuck := reaper.StuckSnapshots(); len(stuck) != 0 {
		t.Fatalf("stuck = %v after 2 failures, want none below the threshold", stuck)
	}

	if _, err := reaper.ScanOnce(ctx); err != nil {
		t.Fatalf("third scan: %v", err)
	}
	stuck := reaper.StuckSnapshots()
	if stuck[sess.ID] != 3 {
		t.Fatalf("stuck = %v, want the session at 3 consecutive failures", stuck)
	}
	if got := metricsText(t, metrics); !strings.Contains(got, "session_platform_idle_snapshot_stuck_sessions 1") {
		t.Errorf("exposition does not report one stuck session:\n%s", got)
	}
	if got := metricsText(t, metrics); !strings.Contains(got, "session_platform_idle_snapshot_failures_total 3") {
		t.Errorf("exposition does not count the three failures:\n%s", got)
	}

	// A retry that finally succeeds takes the gauge back down on its own —
	// otherwise the alert would stay lit after the cause was fixed.
	mgr.healed = true
	now = now.Add(time.Hour)
	if _, err := reaper.ScanOnce(ctx); err != nil {
		t.Fatalf("healed scan: %v", err)
	}
	if stuck := reaper.StuckSnapshots(); len(stuck) != 0 {
		t.Fatalf("stuck = %v after the snapshot succeeded, want none", stuck)
	}
	if got := metricsText(t, metrics); !strings.Contains(got, "session_platform_idle_snapshot_stuck_sessions 0") {
		t.Errorf("gauge did not fall after recovery:\n%s", got)
	}
}

// TestIdleReaperForgetsSessionsThatLeft: a gauge that only climbs is not a
// signal, so a session that is gone stops being counted.
func TestIdleReaperForgetsSessionsThatLeft(t *testing.T) {
	ctx := context.Background()
	svc := newService()
	sess, err := svc.Create(ctx, session.CreateRequest{Name: "doomed"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	mgr := &failingSnapshotManager{Service: svc, err: errors.New("agent returned 408: context deadline exceeded")}
	metrics := observability.NewMetrics()
	clock := func() time.Time { return sess.LastAccess.Add(session.MaxIdle + time.Minute) }
	reaper := service.NewIdleReaper(mgr, session.MaxIdle, time.Hour, clock, nil).
		WithStuckSnapshotMetrics(metrics, 1)

	if _, err := reaper.ScanOnce(ctx); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(reaper.StuckSnapshots()) != 1 {
		t.Fatalf("stuck = %v, want the session counted at threshold 1", reaper.StuckSnapshots())
	}

	if err := svc.Terminate(ctx, sess.ID); err != nil {
		t.Fatalf("terminate: %v", err)
	}
	if _, err := reaper.ScanOnce(ctx); err != nil {
		t.Fatalf("scan after delete: %v", err)
	}
	if stuck := reaper.StuckSnapshots(); len(stuck) != 0 {
		t.Fatalf("stuck = %v, want the departed session forgotten", stuck)
	}
	if got := metricsText(t, metrics); !strings.Contains(got, "session_platform_idle_snapshot_stuck_sessions 0") {
		t.Errorf("gauge still counts a session that is gone:\n%s", got)
	}
}

// countingSnapshotManager fails every idle snapshot and counts the attempts.
type countingSnapshotManager struct {
	*service.Service
	attempts int
}

func (m *countingSnapshotManager) SnapshotIfIdle(context.Context, string, time.Time) (*session.Session, bool, error) {
	m.attempts++
	return nil, false, errors.New("agent returned 408: context deadline exceeded")
}

func TestIdleReaperBacksOffAStuckSnapshot(t *testing.T) {
	ctx := context.Background()
	svc, store, _ := newServiceWithStore()
	sess, err := svc.Create(ctx, session.CreateRequest{Name: "never-drains"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	mgr := &countingSnapshotManager{Service: svc}
	now := sess.LastAccess.Add(session.MaxIdle + time.Minute)
	reaper := service.NewIdleReaper(mgr, session.MaxIdle, time.Minute, func() time.Time { return now }, nil).
		WithStuckSnapshotMetrics(observability.NewMetrics(), 3)
	scanFor := func(d time.Duration) int {
		t.Helper()
		before := mgr.attempts
		for end := now.Add(d); now.Before(end); now = now.Add(time.Minute) {
			if _, err := reaper.ScanOnce(ctx); err != nil {
				t.Fatalf("scan: %v", err)
			}
		}
		return mgr.attempts - before
	}

	if got := scanFor(3 * time.Minute); got != 3 {
		t.Fatalf("attempts before the threshold = %d, want one per scan", got)
	}
	if got := scanFor(24 * time.Hour); got < 6 || got > 9 {
		t.Errorf("attempts in the next day = %d, want a handful", got)
	}
	if got := scanFor(24 * time.Hour); got != 4 {
		t.Errorf("attempts per day once fully backed off = %d, want one every six hours", got)
	}
	if reaper.StuckSnapshots()[sess.ID] == 0 {
		t.Error("a session waiting for its next attempt is still stuck")
	}

	// Someone uses the session: its next idle spell is tried right away.
	used := *sess
	used.LastAccess = now
	if err := store.Put(ctx, &used); err != nil {
		t.Fatalf("touch: %v", err)
	}
	if got := scanFor(session.MaxIdle); got != 0 {
		t.Errorf("attempts while in use = %d, want none", got)
	}
	if got := scanFor(time.Minute); got != 1 {
		t.Errorf("attempts once idle again = %d, want one", got)
	}
}
