package main

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// bookDumpOf is every value the conversion reads, as the slot holds it. It is
// compared whole so a refusal that quietly changed one byte cannot pass.
func bookDumpOf(t *testing.T, s *managerWorkDB) []map[string]any {
	t.Helper()
	return workRows(t, s, "SELECT task_id,stage,owner,sessions,details FROM sp_work_task_book ORDER BY task_id")
}

// A write that keeps every count the copy was compared on — same rows, same
// tables, same schema version, no insert — still has to stop the apply. Counts
// are not the values, and the conversion carries values.
//
// #242's operator fixture found this: on supplier a801c321 both of these
// answered 200 applied and dropped the target.
func TestApplyRefusesAValueChangeThatKeepsEveryCount(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	newWorkTask(t, s, "tampered", "t1", map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, "tampered", map[string]any{
		"approval": map[string]any{"merge": map[string]any{"restrictions": []any{"한 레포"}}},
	})
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	runID := run["run_id"].(string)
	before := bookDumpOf(t, s)

	// The same byte length, in place, on a row that was already there.
	workExec(t, s, `UPDATE sp_work_task_book
	   SET details=replace(details,'한 레포','두 레포') WHERE task_id='tampered'`)
	after := bookDumpOf(t, s)
	if len(after) != len(before) || after[0]["details"] == before[0]["details"] {
		t.Fatalf("the fixture did not change a value in place: %v → %v", before, after)
	}

	code, refused := o.apply(runID)
	if code != http.StatusConflict {
		t.Fatalf("apply over a changed value = %d %v, want 409", code, refused)
	}
	// Nothing was carried and nothing was dropped.
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("a refused apply dropped the target")
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_task_restriction")["n"].(int64); n != 0 {
		t.Fatalf("a refused apply carried %d restrictions", n)
	}
	// The slot's own values are exactly as the tamper left them: the refusal
	// restored nothing and destroyed nothing.
	if now := bookDumpOf(t, s); len(now) != len(after) || now[0]["details"] != after[0]["details"] {
		t.Fatalf("the refusal rewrote the slot: %v → %v", after, now)
	}
	// Retrying the same run is refused again, not eventually accepted.
	if code, again := o.apply(runID); code != http.StatusConflict {
		t.Fatalf("retrying the same run = %d %v, want 409", code, again)
	}
	// A new backup of the slot as it is now verifies, and converts.
	code, fresh := o.backup()
	if code != http.StatusOK {
		t.Fatalf("a new backup = %d %v", code, fresh)
	}
	if fresh["run_id"] == runID {
		t.Fatal("the new backup reused the stale run")
	}
	if code, applied := o.apply(fresh["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("the new run did not apply = %d %v", code, applied)
	}
	if workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("the new run reported success with the target still there")
	}
}

// Swapping the verified copy for another valid database of the same size is the
// other half: the run's authority is the copy it actually verified, not a file
// of the right length sitting at the right path.
func TestApplyRefusesASwappedCopyOfTheSameSize(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	other := aSlotOnDisk(t, t.TempDir())
	for _, slot := range []*managerWorkDB{s, other} {
		newWorkTask(t, slot, "swapped", "s1", map[string]any{"status": workStatusRunning})
		seedTaskBook(t, slot, "swapped", map[string]any{
			"approval": map[string]any{"merge": map[string]any{"restrictions": []any{"한 레포"}}},
		})
	}
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	runID := run["run_id"].(string)
	mine := filepath.Join(filepath.Dir(s.path), workBookMaintenanceDir, runID, workRoundBackupName)

	// Another slot takes its own copy, and that copy is put in place of this
	// run's. It is a valid database, and of the same size.
	_, theirRun := newBookOperator(t, other).backup()
	theirs := filepath.Join(filepath.Dir(other.path), workBookMaintenanceDir,
		theirRun["run_id"].(string), workRoundBackupName)
	swapped, err := os.ReadFile(theirs)
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(mine)
	if err != nil {
		t.Fatal(err)
	}
	if len(swapped) != len(original) {
		t.Skipf("the two copies are %d and %d bytes; this case needs them equal", len(original), len(swapped))
	}
	if err := os.WriteFile(mine, swapped, 0o600); err != nil {
		t.Fatal(err)
	}

	before := bookDumpOf(t, s)
	code, refused := o.apply(runID)
	if code != http.StatusConflict {
		t.Fatalf("apply over a swapped copy = %d %v, want 409", code, refused)
	}
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("a refused apply dropped the target")
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_task_restriction")["n"].(int64); n != 0 {
		t.Fatalf("a refused apply carried %d restrictions", n)
	}
	if now := bookDumpOf(t, s); len(now) != len(before) || now[0]["details"] != before[0]["details"] {
		t.Fatalf("the refusal rewrote the slot: %v → %v", before, now)
	}
	// And a new run, with a copy this slot really took, converts.
	code, fresh := o.backup()
	if code != http.StatusOK {
		t.Fatalf("a new backup = %d %v", code, fresh)
	}
	if code, applied := o.apply(fresh["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("the new run did not apply = %d %v", code, applied)
	}
}
