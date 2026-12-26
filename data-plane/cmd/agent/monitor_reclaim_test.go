package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReclaimMonitorProof(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof")
	t.Setenv("MONITOR_LANE_PROOF_FILE", path)
	proof, err := newMonitorProof(path)
	if err != nil {
		t.Fatal(err)
	}
	s := &managerWorkDB{monitorLane: &monitorLaneClient{}, reclaimURL: "http://control"}
	ctx := context.WithValue(context.Background(), monitorProofKey{}, "Bearer "+proof)
	mon := workCaller{lane: laneMonitor, incarnation: "run"}
	if !s.canReclaim(ctx, mon) {
		t.Fatal("monitor denied")
	}
	// The raw SQL debug switch opens the parent's pair; it must not take the
	// monitor's recovery tool away.
	s.rawSQL = true
	if !s.canReclaim(ctx, mon) {
		t.Fatal("monitor denied on a raw SQL debug sidecar")
	}
	s.rawSQL = false
	for _, caller := range []workCaller{{}, {lane: laneParent, incarnation: "other"}} {
		if s.canReclaim(ctx, caller) {
			t.Fatal("foreign lane allowed")
		}
	}
	if s.canReclaim(context.Background(), mon) {
		t.Fatal("role path alone authorized")
	}
	if _, err := newMonitorProof(path); err != nil {
		t.Fatal(err)
	}
	if s.canReclaim(ctx, mon) {
		t.Fatal("stale process credential allowed")
	}
}

func TestMonitorVerifierAcrossContainerUIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof")
	t.Setenv("MONITOR_LANE_PROOF_FILE", path)
	if err := os.WriteFile(path, []byte("legacy-private-file"), 0600); err != nil {
		t.Fatal(err)
	}
	proof, err := newMonitorProof(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0444 {
		t.Fatalf("verifier mode %o: sidecar runs under a different UID and GID", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(proof))
	if !slices.Equal(data, digest[:]) {
		t.Fatal("shared file must contain only the binary verifier")
	}
	db, err := newManagerWorkDB(t.TempDir(), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.monitorLane, db.reclaimURL = &monitorLaneClient{}, "http://control"
	handler := withManagerWorkDBMCP(http.NotFoundHandler(), db)
	for _, tc := range []struct {
		lane, bearer string
		visible      bool
	}{
		{laneMonitor, proof, true},
		{laneParent, proof, false},
		{laneMonitor, "", false},
		{laneMonitor, hex.EncodeToString(data), false},
	} {
		client := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.URL.Path = managerWorkDBLaneMCPPath(tc.lane, "test-instance")
			if tc.bearer != "" {
				r.Header.Set("Authorization", "Bearer "+tc.bearer)
			}
			handler.ServeHTTP(w, r)
		})
		if got := slices.Contains(managerWorkDBToolNames(t, client), monitorReclaimTool); got != tc.visible {
			t.Fatalf("%s reclaim listed=%v, want %v", tc.lane, got, tc.visible)
		}
	}
}

func TestMonitorReclaimPreservesReceipts(t *testing.T) {
	for _, mode := range []string{"success", "lost response", "unpreserved", "foreign worker", "open preserved", "open assignment", "refused"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			// An existing slot still carries the retired bookkeeping until its
			// owner converts it; the live schema does not build it any more.
			unmigratedSlot(t, s)
			ctx := context.Background()
			terminalFixture(t, s, workViewHandler(t, s), "task")
			db, err := s.handle(ctx)
			if err != nil {
				t.Fatal(err)
			}
			err = s.workTx(ctx, db, func(tx *sql.Tx) error {
				if _, err := tx.ExecContext(ctx, `UPDATE sp_work_turn_admin SET operation_target='worker-1'`); err != nil {
					return err
				}
				if mode == "unpreserved" {
					_, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET response=NULL")
					return err
				}
				if mode == "open assignment" {
					// The worker had not finished: no end anywhere.
					if _, err := tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET worker_ended_at=NULL"); err != nil {
						return err
					}
					_, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET ended_at=NULL")
					return err
				}
				if mode == "open preserved" {
					// The answer is in and the worker's end is kept beside its
					// receipt; only the turn is still open.
					_, err := tx.ExecContext(ctx, "UPDATE sp_work_turns SET ended_at=NULL")
					return err
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("Authorization") != "Bearer test" || r.URL.Path != "/api/v1/internal/monitor/sessions/worker-1/reclaim-workload-pod" {
					t.Error("wrong request")
				}
				if mode == "refused" {
					w.Header().Set("X-Session-Reclaim", "refused")
					w.Header().Set("X-Session-Reclaim-Reason", "grant-not-pinned")
					w.WriteHeader(403)
					return
				}
				if mode == "lost response" {
					w.WriteHeader(502)
					return
				}
				json.NewEncoder(w).Encode(map[string]any{"sessionId": "worker-1", "outcome": "accepted", "target": map[string]string{"name": "sess-worker", "uid": "uid", "node": "node", "namespace": "ns"}})
			}))
			defer h.Close()
			s.reclaimURL = h.URL
			s.reclaimTokenFile = filepath.Join(t.TempDir(), "token")
			if err := os.WriteFile(s.reclaimTokenFile, []byte("test"), 0600); err != nil {
				t.Fatal(err)
			}
			target := monitorPodTarget{"worker-1", "sess-worker", "uid", "node"}
			if mode == "foreign worker" {
				target.Session = "other"
			}
			outcome, err := s.reclaimStoredWorker(ctx, target)
			switch mode {
			case "refused":
				if !errors.Is(err, errReclaimRefused) || !strings.Contains(err.Error(), "(HTTP 403): grant-not-pinned") || calls != 1 {
					t.Fatalf("expected definite refusal with reason, got %v", err)
				}
				if _, err = s.reclaimStoredWorker(ctx, target); err == nil || calls != 2 {
					t.Fatal("definite refusal blocked retry")
				}
				return
			case "success", "open preserved":
				if err != nil || outcome != "accepted" {
					t.Fatalf("%q: %v", outcome, err)
				}
			case "lost response":
				if err == nil {
					t.Fatal("lost response accepted")
				}
			default:
				if err == nil || calls != 0 {
					t.Fatalf("unsafe attempt %d, %v", calls, err)
				}
				return
			}
			repeated, err := s.reclaimStoredWorker(ctx, target)
			if err != nil || calls != 1 || (mode == "success" && repeated != "accepted") || (mode == "lost response" && repeated != "pending") {
				t.Fatalf("repeat: %s, %v; %d calls", repeated, err, calls)
			}
			target.Name = "replacement"
			if _, err := s.reclaimStoredWorker(ctx, target); err == nil || calls != 1 {
				t.Fatal("reused UID crossed targets")
			}
		})
	}
}

func TestMonitorReclaimRefusalCompatibility(t *testing.T) {
	token := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(token, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		reason  string
		marked  bool
		refused bool
	}{
		{"", true, true},
		{"unexpected private data", true, true},
		{"grant-missing", false, false},
	} {
		h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tc.marked {
				w.Header().Set("X-Session-Reclaim", "refused")
			}
			w.Header().Set("X-Session-Reclaim-Reason", tc.reason)
			http.Error(w, "private body", http.StatusForbidden)
		}))
		s := &managerWorkDB{reclaimURL: h.URL, reclaimTokenFile: token}
		_, err := s.submitMonitorReclaim(context.Background(), monitorPodTarget{"worker", "pod", "uid", "node"})
		h.Close()
		if err == nil || errors.Is(err, errReclaimRefused) != tc.refused || strings.Contains(err.Error(), "private") {
			t.Errorf("reason %q marked %t: %v", tc.reason, tc.marked, err)
		}
	}
}
