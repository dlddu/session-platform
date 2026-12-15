package main

import (
	"context"
	"strings"
	"testing"
)

// bookSlot builds a slot that still carries the retired bookkeeping, filled the
// way an older image left it: a session relation no official record repeats, a
// skill-owned approval key, a preservation key and one unreadable details.
func bookSlot(t *testing.T) *managerWorkDB {
	t.Helper()
	s, _ := newTestManagerWorkDB(t)
	// This fixture is an older image's slot, so it still carries the table.
	unmigratedSlot(t, s)
	createRoundMonitor(t, s)
	for _, id := range []string{"keeps", "orphan", "approved", "kept", "broken"} {
		newWorkTask(t, s, id, "make-"+id, nil)
	}
	// A relation the task's own session_id repeats — not a blocker.
	workExec(t, s, "UPDATE sp_work_tasks SET session_id='worker-ok' WHERE id='keeps'")
	workExec(t, s, `INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
	 VALUES ('keeps','planned','monitor','[{"id":"worker-ok"}]','{}')`)
	// A relation nothing official repeats — a blocker.
	workExec(t, s, `INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
	 VALUES ('orphan','planned','monitor','[{"id":"worker-gone"}]','{}')`)
	// Skill-owned keys — blockers, judged with the consumer.
	workExec(t, s, `INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
	 VALUES ('approved','planned','monitor','[]','{"approval":{"scope":"repo"}}')`)
	workExec(t, s, `INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
	 VALUES ('kept','planned','monitor','[]','{"preservation":{"reason":"audit"}}')`)
	// Unreadable details — a person looks.
	workExec(t, s, `INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
	 VALUES ('broken','planned','monitor','[]','{not json')`)
	return s
}

// The preflight names each reason row by row and refuses to call the slot
// ready. It carries key names and ids, never a record's content.
func TestTaskBookPreflightNamesEveryBlockingRow(t *testing.T) {
	s := bookSlot(t)
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	report, err := workBookPreflight(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if report["present"] != true || report["ready"] != false {
		t.Fatalf("report = %v", report)
	}
	if report["rows"].(int64) != 5 {
		t.Fatalf("rows = %v", report["rows"])
	}
	counts := report["blocker_counts"].(map[string]int)
	// One skill-owned key blocks, not two: the preservation duty on this
	// fixture is about a session the official records name, so it can be read
	// from there. The approval cannot — nobody asked for anything on that task.
	if counts[workBookBlockerSession] != 1 || counts[workBookBlockerApproval] != 1 || counts[workBookBlockerUnparseable] != 1 {
		t.Fatalf("counts = %v", counts)
	}
	seen := map[string]string{}
	for _, b := range report["blockers"].([]workBookBlocker) {
		seen[b.Kind+"/"+b.Task] = b.Value
		if strings.Contains(b.Value, "repo") || strings.Contains(b.Value, "audit") {
			t.Fatalf("the preflight carried record content: %+v", b)
		}
	}
	if seen[workBookBlockerSession+"/orphan"] != "worker-gone" {
		t.Fatalf("the orphan relation is not named: %v", seen)
	}
	if seen[workBookBlockerApproval+"/approved"] != "approval" {
		t.Fatalf("the unaccountable approval is not named: %v", seen)
	}
	// The preservation duty on `kept` is about a session the official records
	// name, so it reads from there and does not hold the slot. Blocking on the
	// presence of the key is what would stop a conversion forever.
	if _, held := seen[workBookBlockerApproval+"/kept"]; held {
		t.Fatalf("a preservation duty the official records account for was reported as a blocker: %v", seen)
	}
	// Every blocker carries the grounds and the question the owner answers.
	for _, b := range report["blockers"].([]workBookBlocker) {
		if b.Kind == workBookBlockerApproval && (b.Grounds == "" || b.Question == "") {
			t.Fatalf("a blocking key was reported with nothing to act on: %+v", b)
		}
	}
	if _, ok := seen[workBookBlockerSession+"/keeps"]; ok {
		t.Fatal("a relation the official records repeat was reported as a blocker")
	}
}

// A slot with nothing to carry is ready, and so is one that never had the
// table — a new or restarted database included.
func TestTaskBookPreflightIsReadyWithNothingToCarry(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	mustWork(t, s, "task_list", map[string]any{})
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	report, err := workBookPreflight(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if report["ready"] != true || report["rows"].(int64) != 0 {
		t.Fatalf("a fresh slot is not ready: %v", report)
	}
	workExec(t, s, "DROP TABLE sp_work_task_book")
	gone, err := workBookPreflight(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if gone["present"] != false || gone["ready"] != true {
		t.Fatalf("a slot without the table is not ready: %v", gone)
	}
}

// The fences that used to read the bookkeeping now read the official records,
// and each refuses rather than widening when the official record is absent.
func TestFencesReadTheOfficialRecordsNotTheBook(t *testing.T) {
	s := bookSlot(t)
	ctx := context.Background()

	// A direct hold written only into the retired bookkeeping grants nothing:
	// the selection record is the authority.
	workExec(t, s, `UPDATE sp_work_task_book SET details='{"direct_execution":{"state":"active","selected_by":"parent"}}' WHERE task_id='keeps'`)
	task := mustWork(t, s, "task_get", map[string]any{"id": "keeps"})
	grant := callTestRound(t, s, roundIntent, map[string]any{
		"task_id": "keeps", "turn_id": 0, "action": "assign", "operation_target": "worker-1",
		"task_version":          task["task"].(map[string]any)["version"],
		"expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"],
	})
	if grant["may_attempt"] != true {
		t.Fatalf("a hold that exists only in the retired book still blocked a send: %v", grant)
	}

	// With no selection record at all the answer is a refusal, not "free". The
	// live schema recreates that table on every open, so this is asserted on
	// the fence itself rather than through a call that would heal the slot
	// first — which is also why the branch is unreachable on a served slot.
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DROP TABLE sp_work_direct"); err != nil {
		t.Fatal(err)
	}
	owner, err := roundDirectOwner(ctx, tx, "orphan")
	if err == nil || owner != "" {
		t.Fatalf("a slot with no selection record was treated as free: owner=%q err=%v", owner, err)
	}
	if !strings.Contains(err.Error(), "direct-selection") {
		t.Fatalf("the refusal does not say what is missing: %v", err)
	}
}

// A reclaim is refused unless the official records show the worker's results
// were collected. A session related only by the retired bookkeeping no longer
// widens that check — the preflight reports it instead.
func TestReclaimReadsTaskSessionAndDispatchTarget(t *testing.T) {
	s := bookSlot(t)
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	// 'keeps' is planned and uncollected, and task.session_id names this worker,
	// so the check must refuse.
	if err := verifyWorkerResults(ctx, tx, "worker-ok"); err == nil {
		t.Fatal("reclaim was allowed while an uncollected task names this worker")
	}
	// 'worker-gone' is related only by the retired bookkeeping. The check no
	// longer sees that relation, so the worker reads as absent from this slot
	// and the reclaim is refused rather than permitted — fail-closed, and the
	// preflight is what surfaces the relation for a person to resolve.
	err = verifyWorkerResults(ctx, tx, "worker-gone")
	if err == nil {
		t.Fatal("a reclaim was permitted for a worker the official records do not relate")
	}
	if !strings.Contains(err.Error(), "absent") {
		t.Fatalf("the refusal does not say the worker is absent: %v", err)
	}
}
