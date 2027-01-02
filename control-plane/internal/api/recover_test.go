package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"k8s.io/client-go/kubernetes/fake"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/archive"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/configmap"
	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/api"
	"github.com/dlddu/session-platform/control-plane/internal/service"
	"github.com/dlddu/session-platform/control-plane/internal/session"
	"github.com/dlddu/session-platform/control-plane/internal/tenancy"
)

type apiManifests struct {
	mu   sync.Mutex
	byID map[string]session.Manifest
}

func (m *apiManifests) PutManifest(_ context.Context, man session.Manifest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID[man.ID] = man
	return nil
}

func (m *apiManifests) GetManifest(_ context.Context, id string) (*session.Manifest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	man, ok := m.byID[id]
	if !ok {
		return nil, session.ErrNotFound
	}
	return &man, nil
}

func (m *apiManifests) DeleteSessionObjects(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byID, id)
	return nil
}

func newRecoverServers(t *testing.T, tenantConfigs ...string) (*configmap.Store, []*httptest.Server) {
	t.Helper()
	store := configmap.NewStore(fake.NewSimpleClientset(), "sessions")
	ckpt := archive.NewStubCheckpointer(true)
	mgr := service.New(
		k8s.NewStubOrchestrator("sessions"),
		store,
		ckpt,
		agent.NewStubClient(),
		service.WithWorkloadCheckpointer(session.WorkloadTypeClaudeCode, ckpt),
		service.WithSessionManifests(&apiManifests{byID: map[string]session.Manifest{}}),
	)
	var servers []*httptest.Server
	for _, raw := range tenantConfigs {
		cfg, err := tenancy.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		mux := http.NewServeMux()
		api.New(mgr, api.WithTenancy(headerResolver{cfg}, cfg)).Routes(mux)
		srv := httptest.NewServer(mux)
		t.Cleanup(srv.Close)
		servers = append(servers, srv)
	}
	return store, servers
}

const recoverTenants = `{"tenants":[
	{"name":"alpha","serviceAccounts":["alpha/sa"],"workloadTypes":["shell","claude-code"]},
	{"name":"beta","serviceAccounts":["beta/sa"],"workloadTypes":["*"]}
]}`

// freezeAndLose leaves a frozen session's archives without its record. Deleting
// the session through the API would remove the archives too.
func freezeAndLose(t *testing.T, store *configmap.Store, srv *httptest.Server, tenant string, body map[string]any) session.Session {
	t.Helper()
	s := mustCreate(t, srv, tenant, body)
	if resp, raw := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions/"+s.ID+"/snapshot", tenant, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("snapshot: %d %s", resp.StatusCode, raw)
	}
	ctx := context.Background()
	if err := store.Lock(ctx, s.ID, "lose-record"); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, s.ID, "lose-record"); err != nil {
		t.Fatal(err)
	}
	if err := store.Unlock(ctx, s.ID, "lose-record"); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRecoverSessionRouteAfterDelete(t *testing.T) {
	_, servers := newRecoverServers(t, recoverTenants)
	srv := servers[0]
	s := mustCreate(t, srv, "alpha", map[string]any{"name": "a1"})
	path := "/api/v1/sessions/" + s.ID
	if resp, raw := tenantCall(t, srv, http.MethodPost, path+"/snapshot", "alpha", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("snapshot: %d %s", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, srv, http.MethodDelete, path, "alpha", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d %s", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, srv, http.MethodPost, path+"/recover", "alpha", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("recover after delete: %d %s, want 404", resp.StatusCode, raw)
	}
}

// AC-B4 with AC-K2: a lost session comes back for its own tenant and the
// operator, and stays invisible to everyone else.
func TestRecoverSessionRoute(t *testing.T) {
	store, servers := newRecoverServers(t, recoverTenants)
	srv := servers[0]
	gone := freezeAndLose(t, store, srv, "alpha", map[string]any{"name": "a1"})
	path := "/api/v1/sessions/" + gone.ID + "/recover"

	if resp, raw := tenantCall(t, srv, http.MethodPost, path, "beta", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("other tenant recover: %d %s, want 404", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, srv, http.MethodGet, "/api/v1/sessions/"+gone.ID, "alpha", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("rejected recover left a record: %d %s", resp.StatusCode, raw)
	}
	resp, raw := tenantCall(t, srv, http.MethodPost, path, "alpha", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("owner recover: %d %s", resp.StatusCode, raw)
	}
	var got session.Session
	_ = json.Unmarshal(raw, &got)
	if got.ID != gone.ID || got.State != session.StateActive || got.Tenant != "alpha" || got.Name != "a1" {
		t.Fatalf("recovered = %+v", got)
	}
	if resp, raw := tenantCall(t, srv, http.MethodPost, path, "alpha", nil); resp.StatusCode != http.StatusConflict {
		t.Fatalf("recover of a live id: %d %s, want 409", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions/0123456789abcdef0123456789abcdef/recover", "", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown id: %d %s, want 404", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, srv, http.MethodPost, path, "alpha", map[string]any{"x": 1}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("non-empty body: %d %s, want 400", resp.StatusCode, raw)
	}

	opGone := freezeAndLose(t, store, srv, "beta", map[string]any{"name": "b1"})
	if resp, raw := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions/"+opGone.ID+"/recover", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("operator recover of a tenant session: %d %s", resp.StatusCode, raw)
	}
}

// AC-B4 with AC-K3: recovery provisions a pod, so the owning tenant must still
// be granted the session's workload type.
func TestRecoverSessionRouteRechecksTheTypeGrant(t *testing.T) {
	store, servers := newRecoverServers(t, recoverTenants, `{"tenants":[
		{"name":"alpha","serviceAccounts":["alpha/sa"],"workloadTypes":["shell"]}
	]}`)
	before, after := servers[0], servers[1]
	gone := freezeAndLose(t, store, before, "alpha", map[string]any{"name": "agent", "workloadType": "claude-code"})
	path := "/api/v1/sessions/" + gone.ID + "/recover"
	if resp, raw := tenantCall(t, after, http.MethodPost, path, "alpha", nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("recover after the grant was narrowed: %d %s, want 403", resp.StatusCode, raw)
	}
	if resp, raw := tenantCall(t, after, http.MethodPost, path, "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("operator recover: %d %s", resp.StatusCode, raw)
	}
}

// recover takes the same optional memoryMultiplier as switch — every tier the
// domain offers, and nothing between or beyond them.
func TestRecoverSessionRouteMemoryMultiplier(t *testing.T) {
	store, servers := newRecoverServers(t, recoverTenants)
	srv := servers[0]
	gone := freezeAndLose(t, store, srv, "alpha", map[string]any{"name": "a1"})
	path := "/api/v1/sessions/" + gone.ID + "/recover"

	for _, body := range []map[string]any{
		{"memoryMultiplier": 3}, {"memoryMultiplier": "4"}, {"doubleMemory": true},
		// Neither neighbour of the top tier is a tier, and a tier spelled as a
		// string stays a wire-contract violation however valid the number is.
		{"memoryMultiplier": 24}, {"memoryMultiplier": 64}, {"memoryMultiplier": "16"},
	} {
		if resp, raw := tenantCall(t, srv, http.MethodPost, path, "alpha", body); resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%v: %d %s, want 400", body, resp.StatusCode, raw)
		}
	}
	resp, raw := tenantCall(t, srv, http.MethodPost, path, "alpha", map[string]any{"memoryMultiplier": 4})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("recover with memoryMultiplier: %d %s", resp.StatusCode, raw)
	}
	var got session.Session
	_ = json.Unmarshal(raw, &got)
	if got.MemoryMultiplier != 4 {
		t.Fatalf("recovered memoryMultiplier = %d, want 4", got.MemoryMultiplier)
	}

	// The two top tiers, each on its own gone session — one recover per id, a
	// second call on the same id is a 409 rather than another tier change.
	for _, tier := range []int{16, 32} {
		g := freezeAndLose(t, store, srv, "alpha", map[string]any{"name": "top"})
		resp, raw := tenantCall(t, srv, http.MethodPost, "/api/v1/sessions/"+g.ID+"/recover", "alpha",
			map[string]any{"memoryMultiplier": tier})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("tier %d recover: %d %s", tier, resp.StatusCode, raw)
		}
		var s session.Session
		_ = json.Unmarshal(raw, &s)
		if s.MemoryMultiplier != tier {
			t.Fatalf("tier %d: recovered memoryMultiplier = %d", tier, s.MemoryMultiplier)
		}
	}
}
