package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bookOperator drives the owner's route the way an owner does: over HTTP, by
// run id, with nothing but the verbs.
type bookOperator struct {
	t  *testing.T
	m  *workBookMaintenance
	db *managerWorkDB
}

func newBookOperator(t *testing.T, db *managerWorkDB) *bookOperator {
	t.Helper()
	return &bookOperator{t: t, m: newWorkBookMaintenance(db), db: db}
}

func (o *bookOperator) call(method, verb string, body string) (int, map[string]any) {
	o.t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, managerWorkDBBookMaintenancePath+verb, reader)
	w := httptest.NewRecorder()
	o.m.serve(w, r)
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out == nil {
		out = map[string]any{}
	}
	if _, named := out["error"]; !named && w.Code >= 400 {
		out["error"] = strings.TrimSpace(w.Body.String())
	}
	return w.Code, out
}

func (o *bookOperator) preflight() (int, map[string]any) {
	return o.call(http.MethodPost, "/preflight", "")
}
func (o *bookOperator) backup() (int, map[string]any) {
	return o.call(http.MethodPost, "/backup", "")
}
func (o *bookOperator) apply(runID string) (int, map[string]any) {
	return o.call(http.MethodPost, "/apply", `{"run_id":"`+runID+`"}`)
}

// aSlotOnDisk is a real isolated slot at a path of its own, so two of them can
// be driven side by side.
func aSlotOnDisk(t *testing.T, dir string) *managerWorkDB {
	t.Helper()
	db, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	unmigratedSlot(t, db)
	return db
}

// The whole owner path on one slot carrying the measured shape: preflight says
// what is unaccounted for and writes nothing, the copy is new and consistent,
// and the apply carries, replaces the stored triggers, re-checks and drops —
// after which the slot works and the facts are readable.
func TestTheOwnerConvertsOneSlotEndToEnd(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	active, _ := bookSlotShape(t, s)
	stated := approvalShapes(t, s)
	o := newBookOperator(t, s)

	// (1) Preflight writes nothing and names the slot and the target.
	code, before := o.preflight()
	if code != http.StatusOK {
		t.Fatalf("preflight = %d %v", code, before)
	}
	if before["slot"] != s.path {
		t.Fatalf("preflight did not name this slot: %v", before["slot"])
	}
	if before["ready"] != false {
		t.Fatalf("a slot with unaccounted rows reported ready: %v", before)
	}
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("preflight removed the target")
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_task_restriction")["n"].(int64); n != 0 {
		t.Fatalf("preflight carried %d restrictions; it must write nothing", n)
	}

	// (2) A new consistent copy, in its own run directory.
	code, run := o.backup()
	if code != http.StatusOK || run["phase"] != workRoundPhaseVerified {
		t.Fatalf("backup = %d %v", code, run)
	}
	runID := run["run_id"].(string)
	copyPath := filepath.Join(filepath.Dir(s.path), workBookMaintenanceDir, runID, workRoundBackupName)
	if _, err := os.Stat(copyPath); err != nil {
		t.Fatalf("the copy is not on disk: %v", err)
	}
	// The copy is a database of its own: reopened independently, it passes its
	// own integrity check and still holds the target with the same rows.
	backup := run["backup"].(map[string]any)
	if backup["integrity_check"] != "ok" {
		t.Fatalf("the copy's own integrity check said %v", backup["integrity_check"])
	}
	if rows := backup["rows"].(map[string]any); rows["sp_work_task_book"] == nil {
		t.Fatalf("the copy was not compared on the target: %v", rows)
	}

	// (3) Apply. One transaction carries, replaces the triggers, re-checks and
	// drops.
	code, applied := o.apply(runID)
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	if workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("the apply reported success with the target still there")
	}
	for _, table := range workBookCarriedRelations {
		if !workTableIsThere(t, s, table) {
			t.Fatalf("the conversion left no %s behind", table)
		}
	}

	// (4) The facts are readable through the ordinary product read, on the
	// lane that already makes it before it acts.
	held := mustWork(t, s, "task_get", map[string]any{"id": active[0]})
	holds, ok := held["session_holds"].([]any)
	if !ok || len(holds) == 0 {
		t.Fatalf("task_get does not answer the preserved relation: %v", held)
	}
	first := holds[0].(map[string]any)
	if first["accounted_by_official_records"] != false || first["session_id"] == nil {
		t.Fatalf("a preserved relation reads as accounted for: %v", first)
	}
	limited := mustWork(t, s, "task_get", map[string]any{"id": stated[0]})
	kept, ok := limited["restrictions"].([]any)
	if !ok || len(kept) != 1 {
		t.Fatalf("task_get does not answer the preserved limit: %v", limited)
	}
	if action := kept[0].(map[string]any)["action"]; action != "merge" {
		t.Fatalf("the preserved limit lost its action: %v", kept[0])
	}

	// (5) The slot still works, and the retired calls are over.
	if page := mustWork(t, s, "task_list", map[string]any{}); len(page["tasks"].([]any)) == 0 {
		t.Fatal("the list stopped answering after the conversion")
	}
	if _, code := workCall(t, s, taskBookGetTool, map[string]any{"task_id": active[0]}); code != "not_found" {
		t.Fatalf("the retired read answered %q after the conversion", code)
	}
	// An ordinary turn write still lands, which is what the replaced triggers
	// protect: a slot whose old trigger bodies named the dropped table would
	// fail here.
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": active[0], "request_id": "after-1",
		"expected_version": taskVersionOf(t, s, active[0]), "expected_turn_version": turnVersionOfTask(t, s, active[0]),
		"turn": map[string]any{"request": "전환 뒤에도 턴은 써진다"}})
	if turn["turn"] == nil {
		t.Fatalf("a turn write failed after the conversion: %v", turn)
	}

	// (6) Reopened, the slot stays converted and the run reads back.
	s.Close()
	again, err := newManagerWorkDB(filepath.Dir(s.path), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatalf("the reopened slot does not answer: %v", err)
	}
	handle, err := again.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := handle.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name='sp_work_task_book'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("reopening the converted slot rebuilt the target")
	}
	reread := newBookOperator(t, again)
	if code, got := reread.call(http.MethodGet, "/runs/"+runID, ""); code != http.StatusOK ||
		got["phase"] != workRoundPhaseApplied {
		t.Fatalf("the run does not read back after a restart: %d %v", code, got)
	}
	// Applying the same run again is the same answer, not a second conversion.
	if code, retried := reread.apply(runID); code != http.StatusOK || retried["phase"] != workRoundPhaseApplied {
		t.Fatalf("a retried apply = %d %v", code, retried)
	}
}

// Everything the apply refuses, with the original intact afterwards.
func TestTheApplyRefusesAndLeavesTheSlotAsItWas(t *testing.T) {
	t.Run("no copy", func(t *testing.T) {
		s := aSlotOnDisk(t, t.TempDir())
		bookSlotShape(t, s)
		o := newBookOperator(t, s)
		if code, got := o.apply("20260101T000000Z"); code != http.StatusNotFound {
			t.Fatalf("apply with no run = %d %v", code, got)
		}
		if !workTableIsThere(t, s, "sp_work_task_book") {
			t.Fatal("a refused apply dropped the target")
		}
	})

	t.Run("drifted since the copy", func(t *testing.T) {
		s := aSlotOnDisk(t, t.TempDir())
		bookSlotShape(t, s)
		approvalShapes(t, s)
		o := newBookOperator(t, s)
		_, run := o.backup()
		runID := run["run_id"].(string)
		// One ordinary write lands after the copy was verified.
		newWorkTask(t, s, "arrived-later", "late-1", nil)
		code, got := o.apply(runID)
		if code != http.StatusConflict || !strings.Contains(got["error"].(string), "changed after its copy") {
			t.Fatalf("apply over a drifted slot = %d %v", code, got)
		}
		if !workTableIsThere(t, s, "sp_work_task_book") {
			t.Fatal("a drifted apply dropped the target anyway")
		}
		// The retry is a new copy and a new verification, and it converts.
		code, second := o.backup()
		if code != http.StatusOK {
			t.Fatalf("the retry copy = %d %v", code, second)
		}
		if second["run_id"] == runID {
			t.Fatal("the retry reused the first run rather than taking a new copy")
		}
		if code, applied := o.apply(second["run_id"].(string)); code != http.StatusOK ||
			applied["phase"] != workRoundPhaseApplied {
			t.Fatalf("the retry apply = %d %v", code, applied)
		}
		if workTableIsThere(t, s, "sp_work_task_book") {
			t.Fatal("the retry reported success with the target still there")
		}
	})

	// One case changes the data being retired. The other changes the
	// official session assignment used to classify a preserved relation.
	for _, change := range []struct{ name, update string }{
		{"book value", "UPDATE sp_work_task_book SET details=replace(details,'staging','testing') WHERE task_id='approval-b'"},
		{"carry input", "UPDATE sp_work_tasks SET session_id=replace(session_id,'worker','runner') WHERE id='old-running-a'"},
	} {
		t.Run(change.name, func(t *testing.T) {
			s := aSlotOnDisk(t, t.TempDir())
			bookSlotShape(t, s)
			approvalShapes(t, s)
			o := newBookOperator(t, s)
			code, run := o.backup()
			if code != http.StatusOK {
				t.Fatalf("backup: %d %v", code, run)
			}
			workExec(t, s, change.update)
			id := run["run_id"].(string)
			for i := 0; i < 2; i++ {
				if code, reply := o.apply(id); code != http.StatusConflict {
					t.Fatalf("stale run: %d %v", code, reply)
				}
			}
			if !workTableIsThere(t, s, "sp_work_task_book") {
				t.Fatal("a refused run dropped the book")
			}
			code, fresh := o.backup()
			if code != http.StatusOK || fresh["run_id"] == id {
				t.Fatalf("fresh backup: %d %v", code, fresh)
			}
			if code, reply := o.apply(fresh["run_id"].(string)); code != http.StatusOK {
				t.Fatalf("fresh run: %d %v", code, reply)
			}
		})
	}

	t.Run("a row nothing accounts for", func(t *testing.T) {
		s := aSlotOnDisk(t, t.TempDir())
		newWorkTask(t, s, "unreadable", "u1", nil)
		seedTaskBook(t, s, "unreadable", map[string]any{})
		// details that is not JSON at all: nothing can classify it, so the
		// conversion must stop on this slot with the target intact.
		workExec(t, s, "UPDATE sp_work_task_book SET details='{' WHERE task_id='unreadable'")
		o := newBookOperator(t, s)
		_, run := o.backup()
		code, got := o.apply(run["run_id"].(string))
		if code != http.StatusConflict || !strings.Contains(got["error"].(string), "not ready") {
			t.Fatalf("apply over an unaccounted row = %d %v", code, got)
		}
		if !workTableIsThere(t, s, "sp_work_task_book") {
			t.Fatal("a slot that is not ready was converted anyway")
		}
		if row := workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id='unreadable'"); row["d"] != "{" {
			t.Fatalf("the unreadable row was rewritten: %v", row)
		}
	})

	t.Run("another slot's run", func(t *testing.T) {
		mine := aSlotOnDisk(t, t.TempDir())
		theirs := aSlotOnDisk(t, t.TempDir())
		bookSlotShape(t, mine)
		_, run := newBookOperator(t, mine).backup()
		code, got := newBookOperator(t, theirs).apply(run["run_id"].(string))
		if code == http.StatusOK {
			t.Fatalf("one slot's run applied to another: %v", got)
		}
		if !workTableIsThere(t, theirs, "sp_work_task_book") {
			t.Fatal("another slot's run converted this one")
		}
	})
}

// Converting one slot touches nothing about another: not its target, not its
// data, not its runs, not its copies, and not what its API answers.
func TestConvertingOneSlotLeavesTheOtherAlone(t *testing.T) {
	first := aSlotOnDisk(t, t.TempDir())
	second := aSlotOnDisk(t, t.TempDir())
	activeFirst, _ := bookSlotShape(t, first)
	approvalShapes(t, first)
	bookSlotShape(t, second)
	approvalShapes(t, second)

	// The second slot takes a copy of its own first, so there is an existing
	// backup to be preserved.
	_, theirRun := newBookOperator(t, second).backup()
	theirCopy := filepath.Join(filepath.Dir(second.path), workBookMaintenanceDir,
		theirRun["run_id"].(string), workRoundBackupName)
	theirSize := fileSizeOf(t, theirCopy)
	theirBook := workRow(t, second, "SELECT count(*) AS n FROM sp_work_task_book")["n"].(int64)
	theirTasks := len(mustWork(t, second, "task_list", map[string]any{})["tasks"].([]any))

	o := newBookOperator(t, first)
	_, run := o.backup()
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("the first slot did not convert: %d %v", code, applied)
	}

	// The second slot is untouched in every way that can be checked.
	if !workTableIsThere(t, second, "sp_work_task_book") {
		t.Fatal("converting one slot dropped the other's target")
	}
	if now := workRow(t, second, "SELECT count(*) AS n FROM sp_work_task_book")["n"].(int64); now != theirBook {
		t.Fatalf("the other slot's records moved: %d → %d", theirBook, now)
	}
	if now := len(mustWork(t, second, "task_list", map[string]any{})["tasks"].([]any)); now != theirTasks {
		t.Fatalf("the other slot's tasks moved: %d → %d", theirTasks, now)
	}
	if now := fileSizeOf(t, theirCopy); now != theirSize {
		t.Fatalf("the other slot's existing copy was rewritten: %d → %d bytes", theirSize, now)
	}
	// Its retired calls still work, because its owner has not converted it.
	if _, code := workCall(t, second, taskBookGetTool,
		map[string]any{"task_id": activeFirst[0]}); code == "not_found" {
		t.Fatal("the other slot's retired read was retired with the first slot's conversion")
	}
	// And its runs are its own: the first slot's run id is not one of them.
	code, listed := newBookOperator(t, second).call(http.MethodGet, "/runs", "")
	if code != http.StatusOK {
		t.Fatalf("the other slot cannot list its runs: %v", listed)
	}
	for _, entry := range listed["runs"].([]any) {
		if entry.(map[string]any)["phase"] == workRoundPhaseApplied {
			t.Fatalf("the other slot reports an applied run: %v", entry)
		}
	}
}

func fileSizeOf(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Size()
}
