package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

type stopRecorder struct {
	*k8s.StubOrchestrator
	mu      sync.Mutex
	stopped []string
}

func (o *stopRecorder) Stop(ctx context.Context, refs ...k8s.PodRef) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.mu.Lock()
	for _, ref := range refs {
		o.stopped = append(o.stopped, ref.Name)
	}
	o.mu.Unlock()
	return o.StubOrchestrator.Stop(ctx, refs...)
}

func (o *stopRecorder) names() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.stopped...)
}

type hangingRestore struct {
	*archive.StubCheckpointer
	pod chan string
}

func (c *hangingRestore) Restore(ctx context.Context, _ *session.Checkpoint, into k8s.PodRef) error {
	c.pod <- into.Name
	<-ctx.Done()
	return ctx.Err()
}

func TestShutdownReclaimsThePodsOfARestoreInFlight(t *testing.T) {
	ctx := context.Background()
	orch := &stopRecorder{StubOrchestrator: k8s.NewStubOrchestrator("sessions")}
	ckpt := &hangingRestore{StubCheckpointer: archive.NewStubCheckpointer(true), pod: make(chan string, 1)}
	svc := service.New(orch, configmap.NewStore(fake.NewSimpleClientset(), "sessions"), ckpt, agent.NewStubClient())

	sess, err := svc.Create(ctx, session.CreateRequest{Name: "cut-off"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Snapshot(ctx, sess.ID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	restored := make(chan error, 1)
	go func() {
		_, err := svc.Restore(ctx, sess.ID)
		restored <- err
	}()
	var pod string
	select {
	case pod = <-ckpt.pod:
	case <-time.After(10 * time.Second):
		t.Fatal("the restore never reached the archive")
	}

	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := svc.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	// Shutdown has returned, so the process may exit now: the pod must be gone.
	found := false
	for _, name := range orch.names() {
		found = found || name == pod
	}
	if !found {
		t.Fatalf("stopped %v, want the restore's pod %s", orch.names(), pod)
	}
	if err := <-restored; !errors.Is(err, context.Canceled) {
		t.Errorf("restore = %v, want it cancelled", err)
	}
	got, err := svc.Get(ctx, sess.ID)
	if err != nil || got.State != session.StateSnapshot || got.Checkpoint == nil {
		t.Fatalf("session = %+v, %v; want it still restorable", got, err)
	}
	if _, err := svc.Create(ctx, session.CreateRequest{Name: "too-late"}); err == nil {
		t.Error("a create after shutdown began was accepted")
	}
}

func TestShutdownWithNothingInFlightReturnsAtOnce(t *testing.T) {
	if err := newService().Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}
