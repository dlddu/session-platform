package service_test

import (
	"context"
	"errors"
	"testing"

	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

type githubAgent struct {
	*agent.StubClient
	pods []string
	in   session.GitHubCredentialsRequest
}

func (a *githubAgent) InstallGitHubCredentials(_ context.Context, pod string, in session.GitHubCredentialsRequest) (session.GitHubCredentials, error) {
	a.pods = append(a.pods, pod)
	a.in = in
	return session.GitHubCredentials{ExpiresAt: "soon", Files: []string{"~/.git-credentials"}}, nil
}

// AC-E10: an install reaches the session's own pod — restoring a frozen
// session first — and refuses every other workload type before any pod.
func TestInstallGitHubCredentials(t *testing.T) {
	ctx := context.Background()
	ckpt := archive.NewStubCheckpointer(true)
	fa := &githubAgent{StubClient: agent.NewStubClient()}
	svc := service.New(
		k8s.NewStubOrchestrator("sessions"),
		configmap.NewStore(fake.NewSimpleClientset(), "sessions"),
		ckpt, fa,
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, ckpt),
	)
	claude, err := svc.Create(ctx, session.CreateRequest{Name: "work", WorkloadType: session.WorkloadTypeClaudeCode})
	if err != nil {
		t.Fatal(err)
	}
	in := session.GitHubCredentialsRequest{Repositories: []string{"session-platform"}}
	res, err := svc.InstallGitHubCredentials(ctx, claude.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "active" || res.Credentials.ExpiresAt != "soon" || len(fa.pods) != 1 || fa.pods[0] != claude.Pod ||
		fa.in.Repositories[0] != "session-platform" {
		t.Fatalf("install = %+v, agent saw %v %+v", res, fa.pods, fa.in)
	}

	if _, err := svc.Snapshot(ctx, claude.ID); err != nil {
		t.Fatal(err)
	}
	res, err = svc.InstallGitHubCredentials(ctx, claude.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "snapshot->restore->github-credentials" || res.Session.State != session.StateActive {
		t.Fatalf("install into a frozen session = %+v", res)
	}

	shell, err := svc.Create(ctx, session.CreateRequest{Name: "sh"})
	if err != nil {
		t.Fatal(err)
	}
	before := len(fa.pods)
	if _, err := svc.InstallGitHubCredentials(ctx, shell.ID, in); !errors.Is(err, session.ErrInvalidState) {
		t.Fatalf("shell install = %v, want ErrInvalidState", err)
	}
	if _, err := svc.InstallGitHubCredentials(ctx, "nope", in); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("unknown install = %v", err)
	}
	if len(fa.pods) != before {
		t.Error("a refused install reached a pod")
	}
}
