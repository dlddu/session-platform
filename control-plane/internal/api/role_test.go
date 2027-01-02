package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// AC-R1: a create request may start a role session for the types that put the
// role in front of every model turn, and the mark reaches provisioning. A type
// that would ignore it refuses the request before a pod exists.
func TestCreateRoleSession(t *testing.T) {
	srv, orch, _ := newServerWithOrchestrator()
	defer srv.Close()

	for _, workload := range []string{"claude-code", "codex-task", "shell"} {
		t.Run(workload, func(t *testing.T) {
			status, s := createRaw(t, srv.URL, map[string]any{"name": "role-" + workload, "workloadType": workload, "role": true})
			if status != http.StatusCreated {
				t.Fatalf("status = %d, want 201", status)
			}
			if !s.Role || !orch.SpecFor(s.ID).Role {
				t.Errorf("session role = %v, orchestrator role = %v, want both true", s.Role, orch.SpecFor(s.ID).Role)
			}
		})
	}

	t.Run("omitted is a plain session", func(t *testing.T) {
		status, s := createRaw(t, srv.URL, map[string]any{"name": "plain", "workloadType": "claude-code"})
		if status != http.StatusCreated || s.Role || orch.SpecFor(s.ID).Role {
			t.Errorf("status %d, role %v/%v", status, s.Role, orch.SpecFor(s.ID).Role)
		}
	})

	for _, tc := range []struct {
		name string
		body map[string]any
	}{
		{"codex-manager", map[string]any{"name": "x", "workloadType": "codex-manager", "role": true}},
		{"minimax-code", map[string]any{"name": "x", "workloadType": "minimax-code", "role": true}},
		{"string", map[string]any{"name": "x", "workloadType": "claude-code", "role": "yes"}},
	} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			before := orch.RunningCount()
			if status, _ := createRaw(t, srv.URL, tc.body); status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", status)
			}
			if after := orch.RunningCount(); after != before {
				t.Errorf("running pods %d -> %d: a rejected create provisioned", before, after)
			}
		})
	}
}

// AC-R1: the mark is as fixed as the model — a snapshot keeps it and the
// restore pod is provisioned as a role session again.
func TestRoleSurvivesSnapshotRestoreOverHTTP(t *testing.T) {
	srv, orch, _ := newServerWithOrchestrator()
	defer srv.Close()

	status, created := createRaw(t, srv.URL, map[string]any{"name": "role-round-trip", "workloadType": "claude-code", "role": true})
	if status != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", status)
	}
	post := func(path string) session.Session {
		t.Helper()
		resp, err := http.Post(srv.URL+"/api/v1/sessions/"+created.ID+path, "application/json", nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, resp.StatusCode)
		}
		var s session.Session
		if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		return s
	}
	if frozen := post("/snapshot"); frozen.State != session.StateSnapshot || !frozen.Role {
		t.Errorf("frozen state/role = %q/%v, want snapshot/true", frozen.State, frozen.Role)
	}
	if restored := post("/switch"); restored.State != session.StateActive || !restored.Role {
		t.Errorf("restored state/role = %q/%v, want active/true", restored.State, restored.Role)
	}
	if !orch.SpecFor(created.ID).Role {
		t.Error("the restore pod was provisioned without the role mark")
	}
}
