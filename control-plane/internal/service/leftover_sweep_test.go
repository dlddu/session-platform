package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

type sweepOrch struct {
	*k8s.StubOrchestrator
	deleted []session.WorkloadPodTarget
	err     error
}

func (o *sweepOrch) ReclaimWorkloadPod(_ context.Context, _ string, target session.WorkloadPodTarget) (string, error) {
	if o.err != nil {
		return "", o.err
	}
	o.deleted = append(o.deleted, target)
	return "accepted", nil
}

type sweepAgent struct {
	*autoAgent
	awaiting bool
	stateErr error
	clearErr error
}

func (a *sweepAgent) AwaitingRestore(context.Context, string) (bool, error) {
	return a.awaiting, a.stateErr
}

func (a *sweepAgent) ClearAutoArchiveTarget(ctx context.Context, pod string) error {
	if a.clearErr != nil {
		return a.clearErr
	}
	return a.autoAgent.ClearAutoArchiveTarget(ctx, pod)
}

type sweepCkpt struct {
	*archive.StubCheckpointer
	quarantined, aborted []string
}

func (c *sweepCkpt) ArchiveLeftoverPod(ctx context.Context, id string, ref k8s.PodRef, token string) (*session.Checkpoint, error) {
	c.quarantined = append(c.quarantined, ref.Name)
	return c.StubCheckpointer.ArchiveLeftoverPod(ctx, id, ref, token)
}

func (c *sweepCkpt) AbortCheckpoint(_ context.Context, ref k8s.PodRef, _ *session.Checkpoint) error {
	c.aborted = append(c.aborted, ref.Name)
	return nil
}

type sweepFixture struct {
	svc      *service.Service
	orch     *sweepOrch
	agent    *sweepAgent
	ckpt     *sweepCkpt
	store    *configmap.Store
	archives *memAutoArchives
}

func newSweepFixture() *sweepFixture {
	f := &sweepFixture{
		orch:     &sweepOrch{StubOrchestrator: k8s.NewStubOrchestrator("sessions")},
		agent:    &sweepAgent{autoAgent: newAutoAgent()},
		ckpt:     &sweepCkpt{StubCheckpointer: archive.NewStubCheckpointer(true)},
		store:    configmap.NewStore(fake.NewSimpleClientset(), "sessions"),
		archives: &memAutoArchives{now: time.Now, writers: map[string]string{}},
	}
	f.svc = service.New(f.orch, f.store, f.ckpt, f.agent, service.WithAutoArchives(f.archives))
	return f
}

// leftover creates a live session and returns an old pod its record does not name.
func (f *sweepFixture) leftover(t *testing.T, name string) k8s.ObservedWorkloadPod {
	t.Helper()
	sess, err := f.svc.Create(context.Background(), session.CreateRequest{Name: name})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return k8s.ObservedWorkloadPod{
		Name: sess.Pod + "-rold", UID: "uid-" + name, Node: "node-a", SessionID: sess.ID,
		WorkloadType: session.WorkloadTypeShell, CreatedAt: time.Now().Add(-24 * time.Hour),
	}
}

func (f *sweepFixture) uploaded(pod k8s.ObservedWorkloadPod) {
	f.archives.mu.Lock()
	defer f.archives.mu.Unlock()
	f.archives.writers[quarantineRef(pod.SessionID, pod.Name)] = session.PodWriter(pod.Name)
}

func TestReclaimLeftoverPod(t *testing.T) {
	ctx := context.Background()

	t.Run("a pod that never got its archive is deleted without one", func(t *testing.T) {
		f := newSweepFixture()
		pod := f.leftover(t, "empty")
		f.agent.awaiting = true
		got, err := f.svc.ReclaimLeftoverPod(ctx, "sessions", pod)
		if err != nil || got.Backup != service.BackupNotNeeded || got.Outcome != "accepted" {
			t.Fatalf("reclaim = %+v, %v", got, err)
		}
		if len(f.ckpt.quarantined) != 0 {
			t.Errorf("quarantined %v, want nothing", f.ckpt.quarantined)
		}
		if len(f.orch.deleted) != 1 || f.orch.deleted[0] != pod.Target("sessions") {
			t.Errorf("deleted = %+v, want exactly the observed pod", f.orch.deleted)
		}
	})

	t.Run("a pod that ran is quarantined and disarmed first", func(t *testing.T) {
		f := newSweepFixture()
		pod := f.leftover(t, "ran")
		f.uploaded(pod)
		got, err := f.svc.ReclaimLeftoverPod(ctx, "sessions", pod)
		if err != nil || got.Backup != service.BackupQuarantine || got.Ref == "" {
			t.Fatalf("reclaim = %+v, %v", got, err)
		}
		if len(f.agent.cleared) != 1 || f.agent.cleared[0] != pod.Name {
			t.Errorf("withdrew URLs from %v, want %s", f.agent.cleared, pod.Name)
		}
		if len(f.orch.deleted) != 1 || len(f.ckpt.aborted) != 0 {
			t.Errorf("deleted %v, aborted %v", f.orch.deleted, f.ckpt.aborted)
		}
	})

	for name, tc := range map[string]struct {
		breakIt func(*testing.T, *sweepFixture, *k8s.ObservedWorkloadPod)
		reopens bool
	}{
		"the archive is not in the store": {func(*testing.T, *sweepFixture, *k8s.ObservedWorkloadPod) {}, true},
		"the upload URL is not given back": {func(_ *testing.T, f *sweepFixture, p *k8s.ObservedWorkloadPod) {
			f.uploaded(*p)
			f.agent.clearErr = errors.New("no answer")
		}, true},
		"the delete is refused": {func(_ *testing.T, f *sweepFixture, p *k8s.ObservedWorkloadPod) {
			f.uploaded(*p)
			f.orch.err = session.ErrConflict
		}, true},
		"the agent does not answer": {func(_ *testing.T, f *sweepFixture, _ *k8s.ObservedWorkloadPod) {
			f.agent.stateErr = errors.New("no route to host")
		}, false},
		"the record names the pod by now": {func(t *testing.T, f *sweepFixture, p *k8s.ObservedWorkloadPod) {
			sess, err := f.svc.Get(ctx, p.SessionID)
			if err != nil {
				t.Fatal(err)
			}
			p.Name = sess.Pod
			f.agent.awaiting = true
		}, false},
		"a restore holds the session": {func(t *testing.T, f *sweepFixture, p *k8s.ObservedWorkloadPod) {
			f.agent.awaiting = true
			if err := f.store.Lock(ctx, p.SessionID, "restore"); err != nil {
				t.Fatal(err)
			}
		}, false},
		"it belongs to the manager lane": {func(_ *testing.T, f *sweepFixture, p *k8s.ObservedWorkloadPod) {
			f.agent.awaiting = true
			p.WorkloadType = session.WorkloadTypeCodexManager
		}, false},
	} {
		t.Run("kept when "+name, func(t *testing.T) {
			f := newSweepFixture()
			pod := f.leftover(t, "kept")
			tc.breakIt(t, f, &pod)
			if _, err := f.svc.ReclaimLeftoverPod(ctx, "sessions", pod); err == nil {
				t.Fatal("reclaim succeeded, want a refusal")
			}
			if len(f.orch.deleted) != 0 {
				t.Fatalf("deleted %v", f.orch.deleted)
			}
			if reopened := len(f.ckpt.aborted) != 0; reopened != tc.reopens {
				t.Errorf("reopened = %v, want %v", reopened, tc.reopens)
			}
		})
	}
}

func TestLeftoverSweep(t *testing.T) {
	ctx := context.Background()
	scan := func(t *testing.T, f *sweepFixture, enabled bool, pods ...k8s.ObservedWorkloadPod) {
		t.Helper()
		scanner := service.NewLeftoverPodScanner(f.svc, &fakePodLister{pods: pods}, 30*time.Minute, nil, nil).
			WithSweep(f.svc, "sessions", enabled)
		if _, err := scanner.ScanOnce(ctx); err != nil {
			t.Fatalf("scan: %v", err)
		}
	}

	t.Run("a dry run changes nothing", func(t *testing.T) {
		f := newSweepFixture()
		pod := f.leftover(t, "dry")
		scan(t, f, false, pod)
		if len(f.orch.deleted)+len(f.ckpt.quarantined)+len(f.agent.cleared) != 0 {
			t.Fatalf("deleted %v, quarantined %v, withdrew %v", f.orch.deleted, f.ckpt.quarantined, f.agent.cleared)
		}
	})

	t.Run("one pod per scan", func(t *testing.T) {
		f := newSweepFixture()
		f.agent.awaiting = true
		scan(t, f, true, f.leftover(t, "first"), f.leftover(t, "second"))
		if len(f.orch.deleted) != 1 {
			t.Fatalf("deleted %v, want one", f.orch.deleted)
		}
	})

	t.Run("a pod that cannot be archived does not shield the next", func(t *testing.T) {
		f := newSweepFixture()
		stuck, next := f.leftover(t, "stuck"), f.leftover(t, "next")
		f.uploaded(next)
		scan(t, f, true, stuck, next)
		if len(f.orch.deleted) != 1 || f.orch.deleted[0].Name != next.Name {
			t.Fatalf("deleted %v, want %s", f.orch.deleted, next.Name)
		}
	})

	for name, tc := range map[string]struct {
		awaiting bool
		age      time.Duration
		deleted  int
	}{
		"is swept when it never held state":    {true, 24 * time.Hour, 1},
		"is kept when it holds state":          {false, 24 * time.Hour, 0},
		"is kept while its create may be late": {true, time.Minute, 0},
	} {
		t.Run("a pod without a record "+name, func(t *testing.T) {
			f := newSweepFixture()
			f.agent.awaiting = tc.awaiting
			pod := f.leftover(t, "unrecorded")
			pod.SessionID, pod.CreatedAt = "ghost", time.Now().Add(-tc.age)
			scan(t, f, true, pod)
			if len(f.orch.deleted) != tc.deleted || len(f.ckpt.quarantined) != 0 {
				t.Fatalf("deleted %v, quarantined %v; want %d deleted", f.orch.deleted, f.ckpt.quarantined, tc.deleted)
			}
		})
	}
}
