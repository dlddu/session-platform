package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// AC-E10: POST /sessions/{id}/github-credentials is for claude-code and
// codex-task sessions, is scoped like every other session-id route, and says
// plainly when the session's pod cannot issue a token (the stub agent has no
// K3s MCP sidecar).
func TestGitHubCredentialsEndpoint(t *testing.T) {
	srv := newTenantServer(t)
	create := func(workloadType string) session.Session {
		t.Helper()
		body := map[string]string{"name": "s-" + workloadType}
		if workloadType != "" {
			body["workloadType"] = workloadType
		}
		resp, raw := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions", "omni", body)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create %s = %d %s", workloadType, resp.StatusCode, raw)
		}
		var s session.Session
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	claude := create("claude-code")
	manager := create("codex-manager")
	shell := create("")

	args := map[string]any{"repositories": []string{"session-platform"}, "permissions": map[string]string{"contents": "write"}}
	for _, tc := range []struct {
		name, id, tenant string
		body             any
		want             int
	}{
		{"no sidecar token", claude.ID, "omni", args, http.StatusServiceUnavailable},
		{"empty body", claude.ID, "omni", nil, http.StatusServiceUnavailable},
		{"another tenant", claude.ID, "beta", args, http.StatusNotFound},
		{"unknown session", "nope", "", args, http.StatusNotFound},
		{"codex-manager", manager.ID, "omni", args, http.StatusUnprocessableEntity},
		{"shell", shell.ID, "omni", args, http.StatusUnprocessableEntity},
		{"unknown field", claude.ID, "omni", map[string]string{"token": "x"}, http.StatusBadRequest},
		{"permission not a string", claude.ID, "omni", map[string]any{"permissions": map[string]int{"contents": 1}}, http.StatusBadRequest},
	} {
		resp, body := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions/"+tc.id+"/github-credentials", tc.tenant, tc.body)
		if resp.StatusCode != tc.want {
			t.Errorf("%s: install = %d %s, want %d", tc.name, resp.StatusCode, body, tc.want)
		}
	}
}
