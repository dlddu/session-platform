package agent_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// AC-E10: the client sends the K3s MCP arguments to the agent's route and
// maps each refusal to its session error.
func TestHTTPClientInstallGitHubCredentials(t *testing.T) {
	status := http.StatusOK
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/github-credentials" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		if status != http.StatusOK {
			http.Error(w, "refused", status)
			return
		}
		_, _ = w.Write([]byte(`{"expiresAt":"2026-12-09T15:00:00Z","repositorySelection":"selected","permissions":"contents=write","files":["~/.git-credentials"],"note":"x"}`))
	}))
	t.Cleanup(srv.Close)
	host, portStr, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	port, _ := strconv.Atoi(portStr)
	cs := fake.NewSimpleClientset(&corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "sess-gh", Namespace: "sessions"},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning, PodIP: host},
	})
	c := agent.NewHTTPClient(cs, "sessions", agent.WithPort(port))

	in := session.GitHubCredentialsRequest{Repositories: []string{"session-platform"}, Permissions: map[string]string{"contents": "write"}}
	creds, err := c.InstallGitHubCredentials(context.Background(), "sess-gh", in)
	if err != nil {
		t.Fatal(err)
	}
	if creds.ExpiresAt != "2026-12-09T15:00:00Z" || creds.Permissions != "contents=write" || len(creds.Files) != 1 {
		t.Errorf("creds = %+v", creds)
	}
	if repos, _ := got["repositories"].([]any); len(repos) != 1 || repos[0] != "session-platform" {
		t.Errorf("agent got %v", got)
	}
	empty, _ := json.Marshal(session.GitHubCredentialsRequest{})
	if string(empty) != "{}" {
		t.Errorf("an empty request is %s, want {} so the K3s MCP applies its own defaults", empty)
	}
	for code, want := range map[int]error{
		http.StatusBadRequest:         session.ErrInvalidInput,
		http.StatusNotFound:           session.ErrInvalidState,
		http.StatusServiceUnavailable: session.ErrGitHubCredentialsUnavailable,
		http.StatusBadGateway:         session.ErrGitHubCredentialsFailed,
	} {
		status = code
		if _, err := c.InstallGitHubCredentials(context.Background(), "sess-gh", in); !errors.Is(err, want) {
			t.Errorf("agent %d: %v, want %v", code, err, want)
		}
	}
}
