package service_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

type memManifests struct {
	mu     sync.Mutex
	byID   map[string]session.Manifest
	putErr error
	puts   int

	deletes   []string
	deleteErr error
}

func newMemManifests() *memManifests {
	return &memManifests{byID: map[string]session.Manifest{}}
}

func (m *memManifests) PutManifest(_ context.Context, man session.Manifest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.puts++
	if m.putErr != nil {
		return m.putErr
	}
	m.byID[man.ID] = man
	return nil
}

func (m *memManifests) GetManifest(_ context.Context, id string) (*session.Manifest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	man, ok := m.byID[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	return &man, nil
}

func (m *memManifests) DeleteSessionObjects(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deletes = append(m.deletes, id)
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.byID, id)
	return nil
}

// loseRecord drops a session's record while its stored archives stay, which is
// what recovery exists for; deleting the session would take the archives too.
func loseRecord(t *testing.T, store *configmap.Store, id string) {
	t.Helper()
	ctx := context.Background()
	if err := store.Lock(ctx, id, "lose-record"); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, id, "lose-record"); err != nil {
		t.Fatal(err)
	}
	if err := store.Unlock(ctx, id, "lose-record"); err != nil {
		t.Fatal(err)
	}
}

type recoverFixture struct {
	svc       *service.Service
	store     *configmap.Store
	orch      *k8s.StubOrchestrator
	manifests *memManifests
}

func newRecoverFixture(opts ...service.Option) recoverFixture {
	f := recoverFixture{
		store:     configmap.NewStore(fake.NewSimpleClientset(), "sessions"),
		orch:      k8s.NewStubOrchestrator("sessions"),
		manifests: newMemManifests(),
	}
	opts = append([]service.Option{
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, archive.NewStubCheckpointer(true)),
		service.WithSessionManifests(f.manifests),
	}, opts...)
	f.svc = service.New(f.orch, f.store, archive.NewStubCheckpointer(true), agent.NewStubClient(), opts...)
	return f
}

func TestRecoverBringsBackALostSessionFromItsLastSnapshot(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{
		Name:         "long-running-agent",
		WorkloadType: session.WorkloadTypeClaudeCode,
		Model:        "claude-opus-5-5",
		Plugins:      []string{"session-platform", "development"},
		Tenant:       "pocket-aide",
	})
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := f.svc.Snapshot(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	loseRecord(t, f.store, created.ID)
	if _, err := f.svc.Get(ctx, created.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("get after losing the record = %v, want not found", err)
	}

	var admitted *session.Session
	got, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, func(s *session.Session) error {
		admitted = s
		return nil
	})
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if admitted == nil || admitted.Tenant != "pocket-aide" || admitted.State != session.StateSnapshot {
		t.Fatalf("admit saw %+v, want the frozen pocket-aide record", admitted)
	}
	if got.ID != created.ID || got.State != session.StateActive || got.Pod == "" || got.Pod == created.Pod {
		t.Fatalf("recovered = %+v, want the same id active in a new pod", got)
	}
	if got.WorkloadType != session.WorkloadTypeClaudeCode || got.Model != "claude-opus-5-5" ||
		got.Name != "long-running-agent" || got.Tenant != "pocket-aide" ||
		len(got.Plugins) != 2 || got.Plugins[1] != "development" ||
		!got.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("recovered metadata = %+v, want the original session's", got)
	}
	if f.orch.RunningCount() != 1 {
		t.Fatalf("running pods = %d, want the one restored pod", f.orch.RunningCount())
	}
	man, _ := f.manifests.GetManifest(ctx, created.ID)
	if man.Checkpoint.Ref != frozen.Checkpoint.Ref || man.Checkpoint.AbortToken != "" {
		t.Fatalf("manifest checkpoint = %+v, want the committed ref without the abort token", man.Checkpoint)
	}
}

// The memory tier lives in the manifest, not only in the ConfigMap
// record that was lost, so a recovered session comes back on the same
// memory tier it was created with — pod spec included.
func TestRecoverKeepsTheMemoryTier(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "hungry", MemoryMultiplier: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	loseRecord(t, f.store, created.ID)

	got, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, func(*session.Session) error { return nil })
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if got.MemoryTier() != 4 {
		t.Errorf("recovered session tier = %d, want 4", got.MemoryTier())
	}
	if m := f.orch.SpecFor(created.ID).MemoryMultiplier; m != 4 {
		t.Errorf("recovery provisioned with MemoryMultiplier = %d, want 4", m)
	}
	man, err := f.manifests.GetManifest(ctx, created.ID)
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if man.MemoryMultiplier != 4 {
		t.Errorf("manifest memoryMultiplier = %d, want 4", man.MemoryMultiplier)
	}
}

func TestRecoverRefusesWhatItCannotOrMustNotRecover(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	live, err := f.svc.Create(ctx, session.CreateRequest{Name: "still-here"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, live.ID); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		id   string
		want error
	}{
		{"never snapshotted", "0123456789abcdef0123456789abcdef", session.ErrNotFound},
		{"malformed id", "../../etc", session.ErrNotFound},
		{"session still exists", live.ID, session.ErrAlreadyExists},
	}
	before, err := f.store.Get(ctx, live.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := f.svc.Recover(ctx, tc.id, session.RestoreOptions{}, nil)
			if !errors.Is(err, tc.want) {
				t.Fatalf("recover err = %v, want %v", err, tc.want)
			}
			if errors.Is(err, session.ErrConflict) || strings.Contains(err.Error(), "concurrently") {
				t.Fatalf("recover err = %q reads as a race", err)
			}
		})
	}
	stored, err := f.store.Get(ctx, live.ID)
	if err != nil || stored.State != session.StateSnapshot || !stored.LastAccess.Equal(before.LastAccess) ||
		stored.Checkpoint == nil || stored.Checkpoint.Ref != before.Checkpoint.Ref {
		t.Fatalf("existing session after refused recover = %+v, %v; want it untouched (lastAccess %v)", stored, err, before.LastAccess)
	}
}

func TestRecoverAdmitRejectionWritesNothing(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "other-tenant", Tenant: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	loseRecord(t, f.store, created.ID)
	_, err = f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, func(*session.Session) error { return session.ErrNotFound })
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("recover err = %v, want the admit error", err)
	}
	if _, err := f.store.Get(ctx, created.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("record after rejected recover: %v, want none", err)
	}
	if f.orch.RunningCount() != 0 {
		t.Fatalf("running pods = %d, want none", f.orch.RunningCount())
	}
}

func TestRecoverNeedsManifestsAndAnArchiveGate(t *testing.T) {
	ctx := context.Background()
	t.Run("no manifest store", func(t *testing.T) {
		if _, err := newService().Recover(ctx, "0123456789abcdef0123456789abcdef", session.RestoreOptions{}, nil); !errors.Is(err, session.ErrCheckpointDisabled) {
			t.Fatalf("recover err = %v, want checkpoint disabled", err)
		}
	})
	t.Run("workload archive gate off", func(t *testing.T) {
		f := newRecoverFixture()
		created, err := f.svc.Create(ctx, session.CreateRequest{Name: "agent", WorkloadType: session.WorkloadTypeClaudeCode})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
			t.Fatal(err)
		}
		loseRecord(t, f.store, created.ID)
		gateOff := service.New(f.orch, f.store, archive.NewStubCheckpointer(true), agent.NewStubClient(),
			service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, archive.NewStubCheckpointer(false)),
			service.WithSessionManifests(f.manifests))
		if _, err := gateOff.Recover(ctx, created.ID, session.RestoreOptions{}, nil); !errors.Is(err, session.ErrCheckpointDisabled) {
			t.Fatalf("recover err = %v, want checkpoint disabled", err)
		}
		if _, err := f.store.Get(ctx, created.ID); !errors.Is(err, session.ErrNotFound) {
			t.Fatalf("record after gated recover: %v, want none", err)
		}
	})
}

func TestSnapshotManifestWriteFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	f.manifests.putErr = errors.New("s3 unavailable")
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "keep-me-live"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); !errors.Is(err, f.manifests.putErr) {
		t.Fatalf("snapshot err = %v, want the manifest error", err)
	}
	stored, err := f.store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.State != session.StateActive || stored.Pod != created.Pod || stored.SnapshotTransaction != nil || f.orch.RunningCount() != 1 {
		t.Fatalf("session after failed manifest = %+v running=%d, want it live and untouched", stored, f.orch.RunningCount())
	}
}

// Recovery restores like any snapshot, so it may change the memory tier too.
func TestRecoverChangesTheMemoryTier(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	eight := 8
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "grown"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	loseRecord(t, f.store, created.ID)

	got, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{MemoryMultiplier: &eight}, func(*session.Session) error { return nil })
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if got.MemoryTier() != 8 || f.orch.SpecFor(created.ID).MemoryMultiplier != 8 {
		t.Fatalf("recovered: session %d, pod %d; want 8, 8", got.MemoryTier(), f.orch.SpecFor(created.ID).MemoryMultiplier)
	}
}

// The two top tiers on the recover path, both directions. The tiers at and
// below 8 are pinned by TestRecoverKeepsTheMemoryTier (kept) and
// TestRecoverChangesTheMemoryTier (changed); 16 and 32 arrived after both were
// written, so nothing else reaches them through a recover.
func TestRecoverKeepsAndChangesTheTopMemoryTiers(t *testing.T) {
	ctx := context.Background()
	for _, tier := range []int{16, 32} {
		// Kept: created at the tier, recovered without naming one. The manifest
		// is what carries the tier past the lost record.
		f := newRecoverFixture()
		created, err := f.svc.Create(ctx, session.CreateRequest{Name: "top", MemoryMultiplier: tier})
		if err != nil {
			t.Fatalf("tier %d create: %v", tier, err)
		}
		if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
			t.Fatalf("tier %d snapshot: %v", tier, err)
		}
		loseRecord(t, f.store, created.ID)
		kept, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, func(*session.Session) error { return nil })
		if err != nil {
			t.Fatalf("tier %d recover: %v", tier, err)
		}
		if kept.MemoryTier() != tier {
			t.Errorf("tier %d: recovered session tier = %d", tier, kept.MemoryTier())
		}
		if m := f.orch.SpecFor(created.ID).MemoryMultiplier; m != tier {
			t.Errorf("tier %d: recovery provisioned with MemoryMultiplier = %d", tier, m)
		}
		man, err := f.manifests.GetManifest(ctx, created.ID)
		if err != nil {
			t.Fatalf("tier %d manifest: %v", tier, err)
		}
		if man.MemoryMultiplier != tier {
			t.Errorf("tier %d: manifest memoryMultiplier = %d", tier, man.MemoryMultiplier)
		}

		// Changed: created at the default, recovered onto the tier.
		g := newRecoverFixture()
		grown, err := g.svc.Create(ctx, session.CreateRequest{Name: "grown"})
		if err != nil {
			t.Fatalf("tier %d create (change): %v", tier, err)
		}
		if _, err := g.svc.Snapshot(ctx, grown.ID); err != nil {
			t.Fatalf("tier %d snapshot (change): %v", tier, err)
		}
		loseRecord(t, g.store, grown.ID)
		want := tier
		moved, err := g.svc.Recover(ctx, grown.ID, session.RestoreOptions{MemoryMultiplier: &want}, func(*session.Session) error { return nil })
		if err != nil {
			t.Fatalf("tier %d recover (change): %v", tier, err)
		}
		if moved.MemoryTier() != tier || g.orch.SpecFor(grown.ID).MemoryMultiplier != tier {
			t.Errorf("tier %d: recovered session %d, pod %d", tier, moved.MemoryTier(), g.orch.SpecFor(grown.ID).MemoryMultiplier)
		}
	}
}

func TestDeletingASessionRemovesItsStoredArchives(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "done"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Terminate(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.manifests.deletes, []string{created.ID}) {
		t.Fatalf("stored objects deleted for %v, want %s once", f.manifests.deletes, created.ID)
	}
	if _, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, nil); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("recover after delete = %v, want not found", err)
	}
}

func TestAFailedArchiveRemovalStillDeletesTheSession(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	f.manifests.deleteErr = errors.New("s3 unavailable")
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "done"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Terminate(ctx, created.ID); err != nil {
		t.Fatalf("terminate = %v, want the session deleted regardless", err)
	}
	if _, err := f.svc.Get(ctx, created.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("get after terminate = %v, want not found", err)
	}
}

// A delete that did not happen must leave the archives: the session still
// needs them to be restored.
func TestARefusedDeleteKeepsTheStoredArchives(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{Name: "busy"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Lock(ctx, created.ID, "another-replica"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Terminate(ctx, created.ID); !errors.Is(err, session.ErrConflict) {
		t.Fatalf("terminate under another's lease = %v, want conflict", err)
	}
	if len(f.manifests.deletes) != 0 {
		t.Fatalf("stored objects deleted for %v, want none", f.manifests.deletes)
	}
}
