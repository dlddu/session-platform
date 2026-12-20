package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// receiptFixture builds the same finished task the receipt test uses, lets the
// caller bend the ledger, and returns what a reclaim of worker-1 answers.
// calls is how many times the control plane was asked, so a refusal that never
// reached the network is distinguishable from one the server gave.
func receiptFixture(t *testing.T, bend func(ctx context.Context, tx *sql.Tx) error) (outcome string, calls int, err error) {
	t.Helper()
	s, _ := newTestManagerWorkDB(t)
	unmigratedSlot(t, s)
	ctx := context.Background()
	terminalFixture(t, s, workViewHandler(t, s), "task")
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE sp_work_turn_admin SET operation_target='worker-1'`); err != nil {
			return err
		}
		return bend(ctx, tx)
	}); err != nil {
		t.Fatal(err)
	}
	h := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		json.NewEncoder(w).Encode(map[string]any{
			"sessionId": "worker-1", "outcome": "accepted",
			"target": map[string]string{"name": "sess-worker", "uid": "uid", "node": "node", "namespace": "ns"},
		})
	}))
	defer h.Close()
	s.reclaimURL = h.URL
	s.reclaimTokenFile = filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(s.reclaimTokenFile, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	outcome, err = s.reclaimStoredWorker(ctx, monitorPodTarget{"worker-1", "sess-worker", "uid", "node"})
	return outcome, calls, err
}

// TestReclaimAcceptsLedgerRecordedResultWithoutReceipt: a receipt and a
// recorded result say the same thing — the ledger holds what the turn produced.
// Turns from before the platform handed receipts to the sender carry none and
// never can, and one of them in a finished task used to seal the pod in place.
func TestReclaimAcceptsLedgerRecordedResultWithoutReceipt(t *testing.T) {
	outcome, calls, err := receiptFixture(t, func(ctx context.Context, tx *sql.Tx) error {
		// The answer, the seq and the end are all recorded; only the receipt
		// the platform would have issued is missing.
		_, err := tx.ExecContext(ctx, "UPDATE sp_work_turn_admin SET ticket=NULL")
		return err
	})
	if err != nil || outcome != "accepted" || calls != 1 {
		t.Fatalf("outcome=%q calls=%d err=%v — a result in the ledger is a result, receipt or not", outcome, calls, err)
	}
}

// TestReclaimSkipsTurnThatEndedEmpty: a duplicate dispatch — two turns sent to
// the same worker at the same moment, one of which never ran — left a turn that
// ended with no answer and no receipt. There is nothing of it to lose, and no
// retry can put a result on it once the task is finished.
func TestReclaimSkipsTurnThatEndedEmpty(t *testing.T) {
	outcome, calls, err := receiptFixture(t, func(ctx context.Context, tx *sql.Tx) error {
		// A turn cannot be added while the task is under review
		// (sp_work_review_refuses_turn), and the task this really happened on
		// was finished — which is why no retry can ever fill the empty turn in.
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_tasks SET status='completed' WHERE id='task'"); err != nil {
			return err
		}
		// The empty twin sits beside the real turn, assigned to the same worker.
		_, err := tx.ExecContext(ctx, `INSERT INTO sp_work_turns(task_id,session_seq,response,requested_at,ended_at)
      VALUES('task',3,NULL,'2026-11-28T10:00:00Z','2026-11-28T10:02:36Z')`)
		if err != nil {
			return err
		}
		var twin int64
		if err := tx.QueryRowContext(ctx, "SELECT max(id) FROM sp_work_turns").Scan(&twin); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_turn_admin(turn_id,operation_key,operation_target,dispatch_state,dispatched_at)
      VALUES(?,'dup-dispatch','worker-1','dispatched','2026-11-28T10:00:00Z')`, twin)
		return err
	})
	if err != nil || outcome != "accepted" || calls != 1 {
		t.Fatalf("outcome=%q calls=%d err=%v — a turn that ended empty holds nothing to preserve", outcome, calls, err)
	}
}

// TestReclaimStillRefusesWorkInFlight is the boundary the skip must not cross:
// a turn with no answer and no end is work the pod may still be doing, which is
// the case this guard exists for.
func TestReclaimStillRefusesWorkInFlight(t *testing.T) {
	outcome, calls, err := receiptFixture(t, func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE sp_work_tasks SET status='completed' WHERE id='task'"); err != nil {
			return err
		}
		// Same empty turn as above, minus the end: nothing says it finished.
		_, err := tx.ExecContext(ctx, `INSERT INTO sp_work_turns(task_id,session_seq,response,requested_at)
      VALUES('task',3,NULL,'2026-11-28T10:00:00Z')`)
		if err != nil {
			return err
		}
		var open int64
		if err := tx.QueryRowContext(ctx, "SELECT max(id) FROM sp_work_turns").Scan(&open); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_turn_admin(turn_id,operation_key,operation_target,dispatch_state,dispatched_at)
      VALUES(?,'in-flight','worker-1','dispatched','2026-11-28T10:00:00Z')`, open)
		return err
	})
	if err == nil || calls != 0 {
		t.Fatalf("outcome=%q calls=%d err=%v — an unfinished turn must stop the reclaim before the network", outcome, calls, err)
	}
	if !strings.Contains(err.Error(), "lacks a collected worker receipt") {
		t.Errorf("err = %v, want the receipt refusal", err)
	}
}
