package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// roleServer is a K3s MCP that answers role_get with reply, counting calls.
func roleServer(t *testing.T, status int, contentType, reply string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Method != "tools/call" ||
			req.Params.Name != roleGetTool || len(req.Params.Arguments) != 0 {
			t.Errorf("unexpected call %+v (%v)", req, err)
		}
		calls.Add(1)
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

const roleReply = `{"jsonrpc":"2.0","id":1,"result":{"isError":false,"content":[{"type":"text","text":"{}"}],` +
	`"structuredContent":{"role":"verifier","version":1,"workType":"verify","content":"# 검증\n고치지 않는다."}}}`

func roleSource(t *testing.T, mcpURL string) *roleInstructions {
	t.Helper()
	t.Setenv(roleSessionEnv, "1")
	return roleSessionFromEnv(func() string { return mcpURL }, filepath.Join(t.TempDir(), "state"))
}

func TestRoleSessionFromEnvIsOnlyForRoleSessions(t *testing.T) {
	t.Setenv(roleSessionEnv, "")
	if r := roleSessionFromEnv(func() string { return "http://127.0.0.1:8093/mcp" }, "/session/state"); r != nil {
		t.Fatalf("plain session got a role source: %+v", r)
	}
	t.Setenv(roleSessionEnv, "1")
	r := roleSessionFromEnv(func() string { return "http://127.0.0.1:8093/mcp" }, "/session/state")
	if r == nil || r.file != "/session/role-instructions.md" {
		t.Fatalf("role source = %+v, want one writing beside the state directory", r)
	}
	if file, err := (*roleInstructions)(nil).path(context.Background()); file != "" || err != nil {
		t.Fatalf("nil source = %q, %v", file, err)
	}
}

// AC-R1: the role is read once per pod and handed to every turn unchanged.
func TestRoleIsReadOnceAndKeptForEveryTurn(t *testing.T) {
	for name, tc := range map[string]struct{ contentType, body string }{
		"json":         {"application/json", roleReply},
		"event stream": {"text/event-stream", "event: message\ndata: " + roleReply + "\n\n"},
	} {
		srv, calls := roleServer(t, http.StatusOK, tc.contentType, tc.body)
		r := roleSource(t, srv.URL)
		for i := 0; i < 3; i++ {
			file, err := r.path(context.Background())
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			got, _ := os.ReadFile(file)
			if string(got) != "# 검증\n고치지 않는다." {
				t.Fatalf("%s: role file = %q", name, got)
			}
		}
		if calls.Load() != 1 {
			t.Errorf("%s: role_get called %d times, want once", name, calls.Load())
		}
	}
}

func TestFailedRoleReadIsNotRemembered(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		want   string
	}{
		"no binding": {http.StatusOK, `{"jsonrpc":"2.0","id":1,"result":{"isError":true,"content":[{"type":"text","text":"this session has no role"}]}}`, "has no role"},
		"refused":    {http.StatusOK, `{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"unknown tool: role_get"}}`, "unknown tool"},
		"no content": {http.StatusOK, `{"jsonrpc":"2.0","id":1,"result":{"isError":false,"structuredContent":{"role":"x"}}}`, "without the role"},
		"no token":   {http.StatusServiceUnavailable, `{}`, "status 503"},
		"not json":   {http.StatusOK, `<html>`, "not JSON-RPC"},
	} {
		srv, calls := roleServer(t, tc.status, "application/json", tc.body)
		r := roleSource(t, srv.URL)
		for i := 0; i < 2; i++ {
			if _, err := r.path(context.Background()); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s: err = %v, want %q", name, err, tc.want)
			}
		}
		if calls.Load() != 2 {
			t.Errorf("%s: role_get called %d times, want a retry on the second turn", name, calls.Load())
		}
	}
	r := roleSource(t, "")
	if _, err := r.path(context.Background()); err == nil || !strings.Contains(err.Error(), "no K3s MCP sidecar") {
		t.Errorf("no sidecar: err = %v", err)
	}
}

func TestRoleFlagStandsBeforeThePrompt(t *testing.T) {
	got := withRoleFile([]string{"runner", "--model", "m", "--", "-- tricky"}, "/session/role-instructions.md")
	want := []string{"runner", "--model", "m", roleFileFlag, "/session/role-instructions.md", "--", "-- tricky"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

// AC-R1: a role session's turn carries its role, and a turn whose role cannot
// be read never starts the runner.
func TestRoleSessionTurns(t *testing.T) {
	t.Run("role read", func(t *testing.T) {
		srv, _ := roleServer(t, http.StatusOK, "application/json", roleReply)
		runner := newFakeClaudeRunner()
		c, agentSrv := newClaudeTestServer(t, runner, platformDefaultModel, false, nil)
		c.role = roleSource(t, srv.URL)
		writeViaHTTP(t, agentSrv, "hello", http.StatusOK)
		run := receiveClaudeRun(t, runner.started)
		waitClaudeIdle(t, c)
		want := []string{defaultClaudeRunnerBinary, roleFileFlag, c.role.file, "--", "hello"}
		if !reflect.DeepEqual(run.argv, want) {
			t.Fatalf("argv = %q, want %q", run.argv, want)
		}
	})
	t.Run("role unreadable", func(t *testing.T) {
		srv, _ := roleServer(t, http.StatusServiceUnavailable, "application/json", `{}`)
		runner := newFakeClaudeRunner()
		c, agentSrv := newClaudeTestServer(t, runner, platformDefaultModel, false, nil)
		c.role = roleSource(t, srv.URL)
		writeViaHTTP(t, agentSrv, "hello", http.StatusOK)
		deadline := time.Now().Add(5 * time.Second)
		for !strings.Contains(string(c.out.snapshot()), "status=error") {
			if time.Now().After(deadline) {
				t.Fatalf("turn never ended: %q", c.out.snapshot())
			}
			time.Sleep(10 * time.Millisecond)
		}
		if runs, _ := runner.snapshot(); len(runs) != 0 {
			t.Fatalf("the runner started without the role: %v", runs)
		}
		if out := string(c.out.snapshot()); !strings.Contains(out, "role could not be read") {
			t.Errorf("output does not say why the turn did not start: %q", out)
		}
	})
}

// claude-code learns its sidecar's endpoint only when the workload prepares
// its home, after the role source exists; the source must ask at read time.
func TestRoleSourceAsksForTheSidecarWhenItReads(t *testing.T) {
	srv, calls := roleServer(t, http.StatusOK, "application/json", roleReply)
	t.Setenv(roleSessionEnv, "1")
	known := ""
	r := roleSessionFromEnv(func() string { return known }, filepath.Join(t.TempDir(), "state"))
	if _, err := r.path(context.Background()); err == nil {
		t.Fatal("read a role before the sidecar was known")
	}
	known = srv.URL
	if _, err := r.path(context.Background()); err != nil {
		t.Fatalf("role not read once the sidecar was known: %v", err)
	}
	if calls.Load() != 1 {
		t.Errorf("role_get called %d times, want once", calls.Load())
	}
}
