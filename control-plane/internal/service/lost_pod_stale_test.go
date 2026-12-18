package service_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// staleList answers List with what the sessions looked like before, the way a
// long scan still holds the listing it started from.
type staleList struct {
	*service.Service
	listed []*session.Session
}

func (s staleList) List(context.Context) ([]*session.Session, error) { return s.listed, nil }

func (f *autoFixture) scanStale(t *testing.T, listed ...*session.Session) {
	t.Helper()
	reaper := service.NewIdleReaper(staleList{f.svc, listed}, session.MaxIdle, time.Minute, f.now, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := reaper.ScanOnce(context.Background()); err != nil {
		t.Fatalf("scan: %v", err)
	}
}

// AC-C5.
func TestReaperKeepsASessionFrozenAfterItWasListed(t *testing.T) {
	ctx := context.Background()
	f := newAutoFixture()
	listed := f.create(t, "frozen-mid-scan")
	frozen, err := f.svc.Snapshot(ctx, listed.ID)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	f.scanStale(t, listed)

	got, err := f.svc.Get(ctx, listed.ID)
	if err != nil || got.State != session.StateSnapshot || got.Checkpoint == nil || got.Checkpoint.Ref != frozen.Checkpoint.Ref {
		t.Fatalf("session = %+v, %v; want the snapshot kept as it was", got, err)
	}
}

// AC-C5.
func TestReaperKeepsASessionRestoredAfterItWasListed(t *testing.T) {
	ctx := context.Background()
	f := newAutoFixture()
	listed := f.create(t, "restored-mid-scan")
	if _, err := f.svc.Snapshot(ctx, listed.ID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	live, err := f.svc.Restore(ctx, listed.ID)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}

	f.scanStale(t, listed)

	if got, err := f.svc.Get(ctx, listed.ID); err != nil || got.State != session.StateActive || got.Pod != live.Pod {
		t.Fatalf("session = %+v, %v; want it still active in %s", got, err, live.Pod)
	}
}

// AC-C5.
func TestACommittedSnapshotWithoutItsPodIsFinishedNotDeleted(t *testing.T) {
	ctx := context.Background()
	f := newAutoFixture()
	sess := f.create(t, "cut-off")
	ref := "s3://bucket/committed/checkpoint.tar"
	next := *sess
	next.SnapshotTransaction = &session.SnapshotTransaction{
		Generation: "g1", Owner: "g1", SourcePod: sess.Pod, Phase: session.SnapshotPhaseCommitting,
		Checkpoint: &session.Checkpoint{Ref: ref, CreatedAt: f.now()},
	}
	if err := f.store.Lock(ctx, sess.ID, "g1"); err != nil {
		t.Fatal(err)
	}
	if err := f.store.CompareAndSwapSession(ctx, sess.ID, "g1", sess.State, nil, &next); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Unlock(ctx, sess.ID, "g1"); err != nil {
		t.Fatal(err)
	}
	f.losePod(t, sess, false)

	current, err := f.svc.Get(ctx, sess.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.scanStale(t, current)
	if _, err := f.svc.Get(ctx, sess.ID); err != nil {
		t.Fatalf("after the scan: %v; want the committed snapshot kept", err)
	}

	if _, err := f.svc.Read(ctx, sess.ID, 0); err != nil {
		t.Fatalf("read: %v", err)
	}
	if f.ckpt.last() != ref {
		t.Fatalf("restored %q, want the committed archive %q", f.ckpt.last(), ref)
	}
}
