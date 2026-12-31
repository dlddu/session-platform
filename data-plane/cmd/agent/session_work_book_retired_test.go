package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// unmigratedSlot gives this slot the retired bookkeeping, which is what an
// existing slot carries until its owner converts it.
func unmigratedSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	ctx := context.Background()
	// One ordinary call first, so the schema has been laid down and its version
	// recorded. A table created in a database with no sp_work_meta reads as a
	// namespace collision on the next open, which is the schema gate doing its
	// job — the slot this stands for had its schema long before it had this
	// table.
	if _, err := s.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, workRetiredBookDDL); err != nil {
		t.Fatal(err)
	}
}

// convertedSlot is one whose owner has converted it: the table is gone.
func convertedSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	for _, table := range workRetiredBookTables {
		workExec(t, s, "DROP TABLE IF EXISTS "+table)
	}
}

// A database this image creates has no retired bookkeeping in it, and reopening
// it does not grow one. This is the production path, with none of the test
// seeding: the live schema is additive and runs on every open, so a table left
// in it would be rebuilt on a converted slot at the next restart — which would
// un-retire the calls behind the owner's back.
func TestAFreshSlotNeverBuildsTheRetiredBookkeeping(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	for _, open := range []string{"first open", "restart"} {
		db, err := newManagerWorkDB(dir, false, testLogger())
		if err != nil {
			t.Fatal(err)
		}
		handle, err := db.handle(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// One ordinary call, so the slot has really been through migrateWork
		// rather than only having been created: the additive live schema runs
		// on every open, which is exactly where a leftover CREATE would show.
		if _, err := db.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
			t.Fatalf("%s: %v", open, err)
		}
		for _, table := range workRetiredBookTables {
			var n int
			if err := handle.QueryRowContext(ctx,
				"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Fatalf("%s built %s on a fresh slot", open, table)
			}
		}
		db.Close()
	}
}

// On a converted slot the two generic calls end, each in the way its own
// contract allows, and everything the slot is actually for keeps working.
func TestTheGenericCallsEndOnAConvertedSlot(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "task-conv"
	turn := collectedWork(t, s, id, "c1")
	criteria := workTaskCriteriaOf(t, s, id)

	// A write committed while the slot still carried the table.
	committed := map[string]any{
		"task_id": id, "request_id": "book-1",
		"expected_book_version": bookVersionFromTaskGet(t, s, id),
		"record": map[string]any{
			"stage": "진행", "owner": "silas", "sessions": []any{},
			"details": map[string]any{"note": "전환 전에 커밋됐다"},
		},
	}
	before := mustWork(t, s, taskBookPutTool, committed)

	convertedSlot(t, s)

	// The identical past request still replays its original answer, with no
	// side effect — the receipt is the answer, not the table.
	replayed := mustWork(t, s, taskBookPutTool, committed)
	if replayed["task_id"] != before["task_id"] {
		t.Fatalf("the replay answered differently: %v vs %v", replayed, before)
	}
	// The same key with different arguments is not that request.
	altered := map[string]any{}
	for k, v := range committed {
		altered[k] = v
	}
	altered["record"] = map[string]any{
		"stage": "진행", "owner": "silas", "sessions": []any{},
		"details": map[string]any{"note": "다른 내용"},
	}
	if _, code := workCall(t, s, taskBookPutTool, altered); code == "" {
		t.Fatal("the same request_id with different arguments succeeded on a converted slot")
	}
	// A request this slot never saw is a new write, and it is refused by name.
	fresh, code := workCall(t, s, taskBookPutTool, map[string]any{
		"task_id": id, "request_id": "book-new",
		"expected_book_version": bookVersionFromTaskGet(t, s, id),
		"record": map[string]any{
			"stage": "진행", "owner": "silas", "sessions": []any{},
			"details": map[string]any{"note": "전환 뒤의 새 쓰기"},
		},
	})
	if code != "conflict" {
		t.Fatalf("a new generic write on a converted slot = %q %v, want conflict", code, fresh)
	}
	// The read has no request_id and never did, so there is no past answer to
	// replay: it is refused outright, and it says where the facts went.
	readBack, code := workCall(t, s, taskBookGetTool, map[string]any{"task_id": id})
	if code != "not_found" {
		t.Fatalf("the generic read on a converted slot = %q %v, want not_found", code, readBack)
	}
	if message := readBack["error"].(string); !strings.Contains(message, taskCompletionVerdictTool) ||
		!strings.Contains(message, "task_get") {
		t.Fatalf("the refusal does not say where the facts went: %s", message)
	}

	// And the slot still does what it is for: the list and the detail answer,
	// the verdict records, and the task completes.
	if page := mustWork(t, s, "task_list", map[string]any{}); len(page["tasks"].([]any)) == 0 {
		t.Fatal("the list stopped answering on a converted slot")
	}
	if got := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)["id"]; got != id {
		t.Fatalf("the detail stopped answering on a converted slot: %v", got)
	}
	mustWork(t, s, taskCompletionVerdictTool,
		verdictArgs(t, s, id, "verdict-1", turn, criteria, "전환된 슬롯에서도 판정이 된다"))
	done := mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": "done-1", "expected_version": taskVersionOf(t, s, id),
		"task": workTaskFieldsOf(t, s, id, workStatusCompleted),
	})
	if done["task"].(map[string]any)["status"] != workStatusCompleted {
		t.Fatalf("a converted slot could not complete a task: %v", done["task"])
	}
}

// An unmigrated slot keeps the old contract exactly, across a restart: a record
// written before it reads back the same after one.
func TestAnUnmigratedSlotKeepsTheOldContractAcrossARestart(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	first, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	handle, err := first.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := handle.ExecContext(ctx, workRetiredBookDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := handle.ExecContext(ctx,
		`INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
		 VALUES ('task-a','진행','silas','[]','{"note":"재시작 전"}')`); err != nil {
		t.Fatal(err)
	}
	first.Close()

	second, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	reopened, err := second.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var details string
	if err := reopened.QueryRowContext(ctx,
		"SELECT details FROM sp_work_task_book WHERE task_id='task-a'").Scan(&details); err != nil {
		t.Fatalf("the record an unmigrated slot committed did not survive a restart: %v", err)
	}
	if !strings.Contains(details, "재시작 전") {
		t.Fatalf("the record read back as %q", details)
	}
}

// A list that cannot ask the database is the whole list: hiding the pair on a
// guess would take a live record away from an unconverted slot.
func TestTheRetiredPairIsListedWhenTheSlotCannotBeRead(t *testing.T) {
	s, err := newManagerWorkDB(filepath.Join(t.TempDir(), "not-mounted"), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	var names []string
	for _, definition := range s.toolDefinitions(context.Background(), workCaller{lane: laneMonitor}) {
		names = append(names, definition["name"].(string))
	}
	for _, name := range []string{taskBookGetTool, taskBookPutTool, taskCancelBackfillTool, roundInspect} {
		if !containsString(names, name) {
			t.Fatalf("%s is missing: %v", name, names)
		}
	}
}

// Only the bookkeeping pair tells its caller to read the bookkeeping. Every
// other call that swaps book_version points at task_get, which carries it on
// every slot.
func TestStaleBookVersionPointsAtTaskGet(t *testing.T) {
	var refused workError
	if err := workGuardConflict(workGuardBook); !errors.As(err, &refused) ||
		strings.Contains(refused.ErrorText, taskBookGetTool) || !strings.Contains(refused.ErrorText, "task_get") {
		t.Fatalf("refusal = %v", err)
	}
	version := int64(1)
	err := validateReviewTool(taskReviewResumeTool, workArgs{TaskID: "task-a", ExpectedVersion: &version})
	if err == nil || strings.Contains(err.Error(), taskBookGetTool) || !strings.Contains(err.Error(), "task_get") {
		t.Fatalf("refusal = %v", err)
	}
}
