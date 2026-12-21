package repoaccess

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// Constraint C2 (docs/constraints.md): the allow list an earlier image wrote is
// still read by this one. The store is created with CREATE TABLE IF NOT EXISTS
// and has no migration step, so a renamed column or a changed time encoding
// would silently lose approved repositories. The fixture is a database file
// main 83268d2 wrote on the day in its name: one manual entry, one approved
// request, one rejected request and one open request. Never regenerate or
// delete it; a new schema adds a new fixture beside it.
func TestStoredAllowListStillReads(t *testing.T) {
	ctx := context.Background()
	raw, err := os.ReadFile(filepath.Join("testdata", "formats", "allowlist-2026-12-13.db"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "allowlist.db")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	at := func(nanos int) time.Time { return time.Date(2026, 12, 13, 2, 14, 58, nanos, time.UTC) }
	entries, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantEntries := []Entry{
		{Repo: "dlddu/pocket-aide", Source: "request", RequestSessionID: "0123456789abcdef0123456789abcdef", AddedAt: at(66467639)},
		{Repo: "dlddu/session-platform", Source: "manual", AddedAt: at(65492868)},
	}
	if !reflect.DeepEqual(entries, wantEntries) {
		t.Errorf("List =\n%+v\nwant\n%+v", entries, wantEntries)
	}

	requests, err := s.Requests(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantRequests := []Request{
		{ID: "rq_c796d349d733afb5", Repo: "dlddu/homelab-k3s-mcp", SessionID: "fedcba9876543210fedcba9876543210", Reason: "open request", RequestedAt: at(67787884)},
	}
	if !reflect.DeepEqual(requests, wantRequests) {
		t.Errorf("Requests =\n%+v\nwant\n%+v", requests, wantRequests)
	}

	for repo, want := range map[string]bool{
		"dlddu/session-platform": true,
		"DLDDU/Pocket-Aide":      true,
		"dlddu/flux-cd-apps":     false,
	} {
		got, err := s.Allowed(ctx, repo)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Allowed(%q) = %v, want %v", repo, got, want)
		}
	}
}
