package service

import (
	"context"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"k8s.io/client-go/kubernetes/fake"
)

func TestParentResumeRecoversAcrossControlPlaneRestart(t *testing.T) {
	ctx := context.Background()
	client := fake.NewSimpleClientset()
	orch := k8s.NewStubOrchestrator("sessions")
	ck := archive.NewStubCheckpointer(true)
	makeService := func() *Service {
		return New(orch, configmap.NewStore(client, "sessions"), ck, agent.NewStubClient(), WithWorkloadCheckpointer(session.WorkloadTypeCodexManager, ck))
	}
	s := makeService()
	a, err := s.Create(ctx, session.CreateRequest{Name: "parent", WorkloadType: session.WorkloadTypeCodexManager})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(ctx, session.CreateRequest{Name: "unrelated"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ParentResume(ctx, b.ID, b.Pod, "wrong", true); err == nil {
		t.Fatal("accepted shell")
	}
	if _, err = s.ParentResume(ctx, a.ID, b.Pod, "wrong", true); err == nil {
		t.Fatal("accepted another pod")
	}
	if _, err = s.Snapshot(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ParentResume(ctx, a.ID, a.Pod, "source", true); err != nil {
		t.Fatal(err)
	}
	s = makeService()
	frozen, err := s.Get(ctx, a.ID)
	if err != nil || !frozen.ResumePending || frozen.State != session.StateSnapshot {
		t.Fatalf("missing durable intent %+v %v", frozen, err)
	}
	s.scanParentResumes(ctx)
	s.scanParentResumes(ctx)
	got, err := s.Get(ctx, a.ID)
	if err != nil || got.State != session.StateActive || got.ResumePending || got.ParentResume != "source" {
		t.Fatalf("resume %+v %v", got, err)
	}
	if _, err = s.ParentResume(ctx, a.ID, got.Pod, "source", true); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, a.ID); got.State != session.StateActive {
		t.Fatal("duplicate snapshot")
	}
	if got, _ := s.Get(ctx, b.ID); got.State != session.StateSnapshot {
		t.Fatal("restored unrelated snapshot")
	}
}

type unavailableRestore struct{ *k8s.StubOrchestrator }

func (unavailableRestore) RestoreInto(context.Context, string, string, k8s.WorkloadSpec) (k8s.SessionPods, error) {
	return k8s.SessionPods{}, session.ErrInvalidState
}

func TestParentResumeExhaustionPreservesSnapshot(t *testing.T) {
	ctx := context.Background()
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	orch := k8s.NewStubOrchestrator("sessions")
	ck := archive.NewStubCheckpointer(true)
	pool := k8s.NewMemoryAuthPool(1)
	create := func(o k8s.PodOrchestrator) *Service {
		return New(o, store, ck, agent.NewStubClient(), WithWorkloadCheckpointer(session.WorkloadTypeCodexManager, ck), WithAuthPool(session.WorkloadTypeCodexManager, pool))
	}
	s := create(unavailableRestore{orch})
	a, err := s.Create(ctx, session.CreateRequest{Name: "parent", WorkloadType: session.WorkloadTypeCodexManager})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.ParentResume(ctx, a.ID, a.Pod, "source", true); err != nil {
		t.Fatal(err)
	}
	for range maxResumeAttempts + 2 {
		s.scanParentResumes(ctx)
	}
	s = create(orch)
	s.scanParentResumes(ctx)
	row, err := s.Get(ctx, a.ID)
	if err != nil || row.State != session.StateSnapshot || row.ResumeAttempts != maxResumeAttempts || pool.Holder(0) != a.ID {
		t.Fatalf("lost retry fence or slot %+v %v", row, err)
	}
	if _, err = s.Restore(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
}
