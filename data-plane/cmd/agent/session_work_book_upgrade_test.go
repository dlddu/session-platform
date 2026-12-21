package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// workRestrictionDDLBeforeThePaths is the table exactly as the released
// supplier built it: ten columns, none of the three a current read asks for.
const workRestrictionDDLBeforeThePaths = `
CREATE TABLE IF NOT EXISTS sp_work_task_restriction (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT NOT NULL,
	restrictions TEXT NOT NULL,
	source TEXT NOT NULL,
	quoted TEXT,
	describes_task TEXT,
	recorded_at TEXT NOT NULL,
	withdrawn_at TEXT,
	PRIMARY KEY (task_id, seq)
);
`

// A slot whose restriction table was built by the released supplier is read and
// converted by this one without losing anything.
//
// #242 measured both halves of this: a slot created at 491a16c0 answered HTTP
// 500 to the ordinary apply and to a fresh backup, and the released
// d13a048c table re-opened under the current schema still had only its ten
// columns, so the ordinary read failed with `no such column: source_path`.
func TestASlotBuiltBeforeTheRestrictionPathsStillReadsAndConverts(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "task-upgrade"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{
		"approval": map[string]any{"merge": map[string]any{"restrictions": []any{"한 레포"}}},
	})

	// Put the slot back to the released shape: the old table, with a row in it
	// the way an earlier carry left one.
	workExec(t, s, "DROP TABLE IF EXISTS sp_work_task_restriction")
	workExec(t, s, workRestrictionDDLBeforeThePaths)
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at)
	 VALUES (?,1,'merge','','[]','','2026-12-01T00:00:00Z')`, id)
	for _, column := range workTaskRestrictionColumns {
		if workColumnIsThere(t, s, "sp_work_task_restriction", column.Name) {
			t.Fatalf("the fixture did not reproduce the released shape: %s is there", column.Name)
		}
	}

	// Re-opening at the same version adds the columns by name, and the carried
	// row survives it.
	s.Close()
	again, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatalf("re-opening a released slot: %v", err)
	}
	for _, column := range workTaskRestrictionColumns {
		if !workColumnIsThere(t, again, "sp_work_task_restriction", column.Name) {
			t.Fatalf("re-opening did not add %s", column.Name)
		}
	}
	if n := workRow(t, again, "SELECT count(*) AS n FROM sp_work_task_restriction")["n"].(int64); n != 1 {
		t.Fatalf("the carried row did not survive the upgrade: %d rows", n)
	}
	// The ordinary read answers rather than failing on a missing name.
	if _, code := workCall(t, again, "task_get", map[string]any{"id": id}); code != "" {
		t.Fatalf("task_get on an upgraded slot = %q", code)
	}

	// And the owner's path works end to end on it.
	o := newBookOperator(t, again)
	if code, report := o.preflight(); code != http.StatusOK {
		t.Fatalf("preflight on an upgraded slot = %d %v", code, report)
	}
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup on an upgraded slot = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply on an upgraded slot = %d %v", code, applied)
	}
	// The nested limit the old row had lost is there now, read the ordinary way.
	// The released row's provenance cannot be proven — an empty path says
	// nothing about who wrote it — so it is kept rather than deleted, and the
	// nested limit the record states is carried beside it.
	kept := mustWork(t, again, "task_get", map[string]any{"id": id})["restrictions"].([]any)
	var derived, preserved int
	for _, raw := range kept {
		one := raw.(map[string]any)
		switch one["source_path"] {
		case "approval.merge.restrictions":
			derived++
			if !strings.Contains(one["restrictions"].(string), "한 레포") {
				t.Fatalf("the conversion did not re-derive the nested limit: %v", one)
			}
		case "":
			preserved++
		}
	}
	if derived != 1 {
		t.Fatalf("the nested limit was not carried exactly once: %v", kept)
	}
	if preserved != 1 {
		t.Fatalf("the released row of unknown provenance was not preserved: %v", kept)
	}
}

// slotDirOf is the directory a slot's database lives in.
func slotDirOf(s *managerWorkDB) string {
	cut := strings.LastIndex(s.path, "/")
	return s.path[:cut]
}

// The apply preserves the limits of the original it actually verified, not the
// ones an earlier pass happened to carry.
//
// #242 measured this on an 8278bd2 slot: after an equal-length content change,
// the fresh backup's copy independently read `no upload / new note`, but the
// apply of that same new run answered 200 and the ordinary task_get still said
// `no export / old note`.
func TestTheApplyPreservesTheVerifiedOriginalNotTheEarlierCarry(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	const id = "task-stale"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{
		"approval": map[string]any{"merge": map[string]any{"restrictions": []any{"no export"}}},
	})

	// Opening the slot carried it once, from the record as it was then.
	carryOneSlot(t, s)
	first := mustWork(t, s, "task_get", map[string]any{"id": id})["restrictions"].([]any)
	if !strings.Contains(first[0].(map[string]any)["restrictions"].(string), "no export") {
		t.Fatalf("the first carry did not read the record: %v", first)
	}

	// The record is edited to the same byte length, then a fresh copy is taken
	// — so the run's verified original is the new content.
	workExec(t, s, `UPDATE sp_work_task_book
	   SET details=replace(details,'no export','no upload') WHERE task_id=?`, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup after the edit = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply of the fresh run = %d %v", code, applied)
	}

	// The ordinary read answers the original this run verified.
	kept := mustWork(t, s, "task_get", map[string]any{"id": id})["restrictions"].([]any)
	if len(kept) != 1 {
		t.Fatalf("restrictions after the conversion = %v", kept)
	}
	got := kept[0].(map[string]any)["restrictions"].(string)
	if strings.Contains(got, "no export") {
		t.Fatalf("the apply answered the earlier carry rather than the verified original: %q", got)
	}
	if !strings.Contains(got, "no upload") {
		t.Fatalf("the apply did not preserve the verified original's limit: %q", got)
	}
}

// A task whose legacy original is gone keeps what it has. The conversion
// re-derives only from a record that is still there; it does not invent a fact
// for a task it can no longer read.
func TestTheApplyInventsNothingForATaskWithNoRemainingOriginal(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	const kept, gone = "task-kept", "task-gone"
	for _, id := range []string{kept, gone} {
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, id, map[string]any{
			"approval": map[string]any{"merge": map[string]any{"restrictions": []any{"한 레포 " + id}}},
		})
	}
	carryOneSlot(t, s)
	// One task's legacy original is removed before the copy is taken.
	workExec(t, s, "DELETE FROM sp_work_task_book WHERE task_id=?", gone)

	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	for _, id := range []string{kept, gone} {
		rows, ok := mustWork(t, s, "task_get", map[string]any{"id": id})["restrictions"].([]any)
		if !ok || len(rows) != 1 {
			t.Fatalf("%s lost its preserved limit: %v", id, rows)
		}
		if !strings.Contains(rows[0].(map[string]any)["restrictions"].(string), id) {
			t.Fatalf("%s answered somebody else's limit: %v", id, rows[0])
		}
	}
}
