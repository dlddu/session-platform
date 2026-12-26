package service_test

import (
	"context"
	"errors"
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

// unreadablePodOrchestrator answers Gone with an error — an RBAC denial, an
// unreachable API server, a timeout — so a test can tell "the pod is certainly
// gone" apart from "nobody could say". Everything else is the stub's.
type unreadablePodOrchestrator struct {
	*k8s.StubOrchestrator
	err error
}

func (o unreadablePodOrchestrator) Gone(context.Context, k8s.PodRef) (bool, error) {
	return false, o.err
}

// strandedFixture is a session that holds a committed snapshot in its manifest
// and a live record whose workload pod has since disappeared underneath it —
// the state a reclaimed node leaves behind.
type strandedFixture struct {
	svc       *service.Service
	store     *configmap.Store
	orch      *k8s.StubOrchestrator
	manifests *memManifests
	id        string
	lostPod   string
}

func newStrandedSession(t *testing.T, ctx context.Context) strandedFixture {
	t.Helper()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{
		Name:         "stranded-agent",
		WorkloadType: session.WorkloadTypeClaudeCode,
		Model:        "claude-opus-5-5",
		Plugins:      []string{"session-platform", "development"},
		Tenant:       "pocket-aide",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	restored, err := f.svc.Restore(ctx, created.ID)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	// The node is reclaimed: the pod goes without the control plane being told,
	// so the record still names it and still says active.
	if err := f.orch.Stop(ctx, k8s.PodRef{Name: restored.Pod}); err != nil {
		t.Fatalf("lose pod: %v", err)
	}
	return strandedFixture{
		svc: f.svc, store: f.store, orch: f.orch, manifests: f.manifests,
		id: created.ID, lostPod: restored.Pod,
	}
}

// AC-C5/AC-B4: a session stranded by a lost pod comes back under its own id. Its
// record is the only copy of its metadata, so recovery reinstates it in place
// rather than demanding it be deleted first, and the identity and settings the
// manifest froze survive the trip.
func TestRecoverReinstatesASessionStrandedByAGonePod(t *testing.T) {
	ctx := context.Background()
	f := newStrandedSession(t, ctx)

	got, err := f.svc.Recover(ctx, f.id, session.RestoreOptions{}, nil)
	if err != nil {
		t.Fatalf("recover a stranded session: %v", err)
	}
	if got.ID != f.id {
		t.Fatalf("recovered id = %q, want the same id %q", got.ID, f.id)
	}
	if got.State != session.StateActive {
		t.Fatalf("recovered state = %q, want active", got.State)
	}
	if got.Pod == "" || got.Pod == f.lostPod {
		t.Fatalf("recovered pod = %q, want a fresh pod", got.Pod)
	}
	if got.Tenant != "pocket-aide" || got.Model != "claude-opus-5-5" ||
		got.WorkloadType != session.WorkloadTypeClaudeCode {
		t.Fatalf("recovered ownership/settings = %+v, want them preserved", got)
	}
	if len(got.Plugins) != 2 {
		t.Fatalf("recovered plugins = %v, want the frozen selection", got.Plugins)
	}
	stored, err := f.store.Get(ctx, f.id)
	if err != nil {
		t.Fatalf("record after recovery: %v", err)
	}
	if stored.Pod != got.Pod || stored.Tenant != "pocket-aide" {
		t.Fatalf("stored record = %+v, want the recovered one", stored)
	}
}

// A session that is still running is not stranded: recovering its id would
// destroy a live session, so it stays refused as already existing (AC-B4).
func TestRecoverRefusesASessionWhosePodStillRuns(t *testing.T) {
	ctx := context.Background()
	f := newRecoverFixture()
	created, err := f.svc.Create(ctx, session.CreateRequest{
		Name: "live", WorkloadType: session.WorkloadTypeClaudeCode,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := f.svc.Restore(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.Recover(ctx, created.ID, session.RestoreOptions{}, nil); !errors.Is(err, session.ErrAlreadyExists) {
		t.Fatalf("recover a live session: err = %v, want ErrAlreadyExists", err)
	}
	stored, err := f.store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("record after refusal: %v", err)
	}
	if stored.Pod != restored.Pod || stored.State != session.StateActive {
		t.Fatalf("live record = %+v, want it untouched", stored)
	}
}

// A pod whose existence cannot be read is not a gone pod. Recovery refuses the
// id and leaves the record alone, so an RBAC denial or an unreachable API
// server never costs a session that was still running.
func TestRecoverRefusesWhenPodExistenceIsUnreadable(t *testing.T) {
	ctx := context.Background()
	stub := k8s.NewStubOrchestrator("sessions")
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	manifests := newMemManifests()
	lookupErr := errors.New("pods is forbidden: RBAC denies get")
	svc := service.New(
		unreadablePodOrchestrator{StubOrchestrator: stub, err: lookupErr},
		store, archive.NewStubCheckpointer(true), agent.NewStubClient(),
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, archive.NewStubCheckpointer(true)),
		service.WithSessionManifests(manifests),
	)
	created, err := svc.Create(ctx, session.CreateRequest{
		Name: "unreadable", WorkloadType: session.WorkloadTypeClaudeCode,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := svc.Restore(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Recover(ctx, created.ID, session.RestoreOptions{}, nil)
	if !errors.Is(err, session.ErrAlreadyExists) {
		t.Fatalf("recover with unreadable pod state: err = %v, want ErrAlreadyExists", err)
	}
	stored, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("record after refusal: %v", err)
	}
	if stored.Pod != restored.Pod || stored.State != session.StateActive {
		t.Fatalf("record = %+v, want it preserved untouched", stored)
	}
}

// Recovery reinstates in place only over a record it owns. A record held by
// another tenant is refused, so recovering an id can never hand one tenant's
// live session to another (AC-K2).
func TestRecoverRefusesToReinstateOverAnotherTenantsRecord(t *testing.T) {
	ctx := context.Background()
	f := newStrandedSession(t, ctx)
	stored, err := f.store.Get(ctx, f.id)
	if err != nil {
		t.Fatal(err)
	}
	moved := *stored
	moved.Tenant = "someone-else"
	if err := f.store.Put(ctx, &moved); err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.Recover(ctx, f.id, session.RestoreOptions{}, nil); !errors.Is(err, session.ErrAlreadyExists) {
		t.Fatalf("recover across tenants: err = %v, want ErrAlreadyExists", err)
	}
	after, err := f.store.Get(ctx, f.id)
	if err != nil {
		t.Fatalf("record after refusal: %v", err)
	}
	if after.Tenant != "someone-else" {
		t.Fatalf("record tenant = %q, want the other tenant's record untouched", after.Tenant)
	}
}

// Two clients recovering the same stranded id must not both restore it: the
// session lock serialises them, so one wins and the other is refused rather
// than leaving two rounds of pods behind.
func TestConcurrentRecoveriesOfAStrandedSessionRestoreItOnce(t *testing.T) {
	ctx := context.Background()
	f := newStrandedSession(t, ctx)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	for i := range errs {
		go func() {
			defer wg.Done()
			_, errs[i] = f.svc.Recover(ctx, f.id, session.RestoreOptions{}, nil)
		}()
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("concurrent recoveries succeeded %d times, want exactly 1 (errs=%v)", succeeded, errs)
	}
	stored, err := f.store.Get(ctx, f.id)
	if err != nil {
		t.Fatalf("record after concurrent recovery: %v", err)
	}
	if stored.State != session.StateActive || stored.Pod == "" {
		t.Fatalf("record = %+v, want one active restored session", stored)
	}
	if got := f.orch.RunningCount(); got != 1 {
		t.Fatalf("running pods = %d, want exactly one round", got)
	}
}

// newWedgedPreparingSession leaves a session holding a durable preparing
// transaction whose source pod has disappeared, and whose abort can never
// succeed because there is no pod left to answer it.
func newWedgedPreparingSession(t *testing.T, ctx context.Context, orch k8s.PodOrchestrator,
	store *configmap.Store, ckpt archive.Checkpointer, agentClient agent.Client,
) (*service.Service, *session.Session, string) {
	t.Helper()
	const generation = "0123456789abcdef0123456789abcdef"
	svc := service.New(orch, store, archive.NewStubCheckpointer(true), agentClient,
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, ckpt))
	created, err := svc.Create(ctx, session.CreateRequest{
		Name: "wedged", WorkloadType: session.WorkloadTypeClaudeCode,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created.SnapshotTransaction = &session.SnapshotTransaction{
		Generation: generation,
		SourcePod:  created.Pod,
		Phase:      session.SnapshotPhasePreparing,
	}
	if err := store.Put(ctx, created); err != nil {
		t.Fatalf("put preparing: %v", err)
	}
	return svc, created, generation
}

// AC-C5: a prepare interrupted by the loss of its source pod must not wedge the
// session. The barrier the prepare closed lived in that pod and went with it,
// so once the pod is confirmed gone the abort has nothing left to reopen and
// the transaction is cleared instead of failing every access forever.
func TestPreparingSnapshotWhoseSourcePodIsGoneIsCleared(t *testing.T) {
	ctx := context.Background()
	orch := k8s.NewStubOrchestrator("sessions")
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	abortErr := errors.New("dial tcp: no route to host")
	ckpt := &abortTrackingCheckpointer{abortErr: abortErr}
	svc, created, _ := newWedgedPreparingSession(t, ctx, orch, store, ckpt, agent.NewStubClient())
	if err := orch.Stop(ctx, k8s.PodRef{Name: created.Pod}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Write(ctx, created.ID, "after the node went"); err != nil {
		if errors.Is(err, abortErr) {
			t.Fatalf("write still fails on the dead pod's abort: %v", err)
		}
		t.Fatalf("write on a cleared prepare: %v", err)
	}
	stored, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.SnapshotTransaction != nil {
		t.Fatalf("transaction = %+v, want it cleared", stored.SnapshotTransaction)
	}
}

// The same abort failure against a pod that is still there is a real failure:
// the transaction stays, so a reachable pod is never left fenced behind a
// transaction the control plane quietly dropped.
func TestPreparingAbortFailureIsKeptWhenTheSourcePodStillRuns(t *testing.T) {
	ctx := context.Background()
	orch := k8s.NewStubOrchestrator("sessions")
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	abortErr := errors.New("abort rejected")
	ckpt := &abortTrackingCheckpointer{abortErr: abortErr}
	svc, created, generation := newWedgedPreparingSession(t, ctx, orch, store, ckpt, agent.NewStubClient())

	if _, err := svc.Write(ctx, created.ID, "pod is alive"); !errors.Is(err, abortErr) {
		t.Fatalf("write = %v, want the abort failure", err)
	}
	stored, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.SnapshotTransaction == nil || stored.SnapshotTransaction.Generation != generation {
		t.Fatalf("transaction = %+v, want the prepare preserved", stored.SnapshotTransaction)
	}
}

// Nor may an unreadable pod state clear a prepare: a denial or a timeout is not
// evidence the pod is gone, so the transaction and the error both stand.
func TestPreparingAbortFailureIsKeptWhenPodStateIsUnreadable(t *testing.T) {
	ctx := context.Background()
	stub := k8s.NewStubOrchestrator("sessions")
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	abortErr := errors.New("abort rejected")
	ckpt := &abortTrackingCheckpointer{abortErr: abortErr}
	orch := unreadablePodOrchestrator{StubOrchestrator: stub, err: errors.New("context deadline exceeded")}
	svc, created, generation := newWedgedPreparingSession(t, ctx, orch, store, ckpt, agent.NewStubClient())
	if err := stub.Stop(ctx, k8s.PodRef{Name: created.Pod}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Write(ctx, created.ID, "state unknown"); !errors.Is(err, abortErr) {
		t.Fatalf("write = %v, want the abort failure", err)
	}
	stored, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.SnapshotTransaction == nil || stored.SnapshotTransaction.Generation != generation {
		t.Fatalf("transaction = %+v, want the prepare preserved", stored.SnapshotTransaction)
	}
}

// newLostPodRecoverService builds a service whose agent calls always fail, so a
// read reaches the lost-pod handling, with manifests and an optional
// orchestrator override.
func newLostPodRecoverService(t *testing.T, orch k8s.PodOrchestrator,
) (*service.Service, *configmap.Store, *memManifests) {
	t.Helper()
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	manifests := newMemManifests()
	svc := service.New(orch, store, archive.NewStubCheckpointer(true),
		failingAgent{err: errors.New("dial tcp: no route to host")},
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, archive.NewStubCheckpointer(true)),
		service.WithSessionManifests(manifests),
	)
	return svc, store, manifests
}

// AC-C5/AC-B5/AC-B4: with no automatic archive to adopt, a lost pod still
// clears the record — nothing is being served under it and its metadata is not
// the only copy, because the committed snapshot's manifest holds the identity
// and settings. That is what makes the cleanup safe: the id is recoverable
// afterwards, and it comes back as itself.
func TestLostPodWithACommittedSnapshotIsRecoverableAfterCleanup(t *testing.T) {
	ctx := context.Background()
	orch := k8s.NewStubOrchestrator("sessions")
	svc, store, _ := newLostPodRecoverService(t, orch)
	created, err := svc.Create(ctx, session.CreateRequest{
		Name:         "reclaimed-node",
		WorkloadType: session.WorkloadTypeClaudeCode,
		Model:        "claude-opus-5-5",
		Plugins:      []string{"session-platform"},
		Tenant:       "pocket-aide",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Snapshot(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := svc.Restore(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := orch.Stop(ctx, k8s.PodRef{Name: restored.Pod}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Read(ctx, created.ID, 0); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("read on a lost pod without an automatic archive: %v, want not found", err)
	}
	if _, err := store.Get(ctx, created.ID); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("record after cleanup: %v, want removed", err)
	}

	back, err := svc.Recover(ctx, created.ID, session.RestoreOptions{}, nil)
	if err != nil {
		t.Fatalf("recover after cleanup: %v", err)
	}
	if back.ID != created.ID || back.Tenant != "pocket-aide" || back.Model != "claude-opus-5-5" {
		t.Fatalf("recovered session = %+v, want the same id, owner and settings", back)
	}
}

// A recovery with nothing to recover from must not consume what is left. The
// stranded record is the session's remaining metadata, so an id whose archive
// never committed is reported not found with that record still in place.
func TestRecoverAStrandedSessionWithNoArchiveKeepsTheRecord(t *testing.T) {
	ctx := context.Background()
	orch := k8s.NewStubOrchestrator("sessions")
	svc, store, _ := newLostPodRecoverService(t, orch)
	created, err := svc.Create(ctx, session.CreateRequest{
		Name: "never-archived", WorkloadType: session.WorkloadTypeClaudeCode,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := orch.Stop(ctx, k8s.PodRef{Name: created.Pod}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Recover(ctx, created.ID, session.RestoreOptions{}, nil); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("recover without an archive: %v, want not found", err)
	}
	stored, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("record after a recovery with no archive: %v, want kept", err)
	}
	if stored.Pod != created.Pod {
		t.Fatalf("record = %+v, want it untouched", stored)
	}
}

// A refused admission is a failed recovery: the stranded record stays exactly
// as it was, so a rejected attempt costs the session nothing.
func TestRecoverAdmitRejectionLeavesAStrandedRecordIntact(t *testing.T) {
	ctx := context.Background()
	f := newStrandedSession(t, ctx)
	refused := errors.New("tenant is out of session slots")

	if _, err := f.svc.Recover(ctx, f.id, session.RestoreOptions{}, func(*session.Session) error {
		return refused
	}); !errors.Is(err, refused) {
		t.Fatalf("recover with a refused admission: %v, want the refusal", err)
	}
	stored, err := f.store.Get(ctx, f.id)
	if err != nil {
		t.Fatalf("record after refusal: %v", err)
	}
	if stored.Pod != f.lostPod || stored.State != session.StateActive {
		t.Fatalf("record = %+v, want the stranded record intact", stored)
	}
}
