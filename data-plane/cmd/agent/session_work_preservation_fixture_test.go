package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// preservationSlot is the measured preservation shape: eleven records, ten on
// completed tasks and one on a cancelled one, none of them with an assignee, a
// linked session or a dispatch. The cancelled one carries five distinct
// substantive result texts and they are written *only* here.
//
// Every id, word and sentence is invented for this fixture.
func preservationSlot(t *testing.T, s *managerWorkDB) (completed []string, cancelled string, texts []string) {
	t.Helper()
	texts = []string{
		"결과 하나: 대조 범위를 좁혀 재측정했다",
		"결과 둘: 같은 입력에서 응답이 갈렸다",
		"결과 셋: 원본은 그대로 두고 사본만 교체했다",
		"결과 넷: 경계값에서만 재현된다",
		"결과 다섯: 후속 확인은 남겨 두었다",
	}
	for i := 0; i < 10; i++ {
		id := fmt.Sprintf("p-done-%02d", i)
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
		workExec(t, s, "UPDATE sp_work_tasks SET session_id=NULL WHERE id=?", id)
		seedTaskBook(t, s, id, map[string]any{"preservation": map[string]any{
			"state":  []string{"remote_kept", "clean", "already_deleted"}[i%3],
			"target": fmt.Sprintf("target-%02d", i),
			"source": fmt.Sprintf("source-%02d", i),
			"basis":  fmt.Sprintf("근거 %02d: 그때의 판단", i),
		}})
		completed = append(completed, id)
	}
	cancelled = "p-cancelled"
	newWorkTask(t, s, cancelled, "seed-"+cancelled, map[string]any{"status": workStatusCancelled})
	workExec(t, s, "UPDATE sp_work_tasks SET session_id=NULL WHERE id=?", cancelled)
	seedTaskBook(t, s, cancelled, map[string]any{"preservation": map[string]any{
		"state": "study", "target": "target-study", "source": "source-study",
		"results": texts,
	}})
	return completed, cancelled, texts
}

// Every preservation record is carried, and the five result texts that exist
// nowhere else are recoverable afterwards through the ordinary read — on both
// lanes, after a restart.
//
// Before this, a record counted as accounted for merely because its task had
// some dispatch target, so the official preflight answered ready with zero
// blockers and the apply dropped the table. The sentences below were the only
// copy.
func TestPreservationRecordsAndTheirResultsSurviveTheConversion(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	completed, cancelled, texts := preservationSlot(t, s)

	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, applied := o.apply(run["run_id"].(string))
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	// Restart, then read through both lanes.
	s.Close()
	again, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		// (a) The ten completed records keep their own target, source and the
		// grounds stated at the time.
		for i, id := range completed {
			answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
			if err != nil {
				t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
			}
			kept, _ := answer.(map[string]any)["preserved_records"].([]workPreservedRecord)
			if len(kept) != 1 {
				t.Fatalf("%s %s preserved records = %+v", lane.lane, id, kept)
			}
			if kept[0].Target != fmt.Sprintf("target-%02d", i) ||
				kept[0].Source != fmt.Sprintf("source-%02d", i) ||
				kept[0].Basis != fmt.Sprintf("근거 %02d: 그때의 판단", i) {
				t.Fatalf("%s %s lost its own facts: %+v", lane.lane, id, kept[0])
			}
			if kept[0].State == "" {
				t.Fatalf("%s %s lost the state it was left in: %+v", lane.lane, id, kept[0])
			}
		}
		// (b) All five result sentences, whole, in order, each with where it
		// was written.
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: cancelled})
		if err != nil {
			t.Fatalf("%s task_get(%s): %v", lane.lane, cancelled, err)
		}
		kept, _ := answer.(map[string]any)["preserved_records"].([]workPreservedRecord)
		var recovered []string
		for _, one := range kept {
			if one.ResultText != "" {
				recovered = append(recovered, one.ResultText)
				if !strings.HasPrefix(one.SourcePath, "preservation.results[") {
					t.Fatalf("%s a result lost where it was written: %+v", lane.lane, one)
				}
			}
		}
		if len(recovered) != len(texts) {
			t.Fatalf("%s recovered %d of %d result texts: %v", lane.lane, len(recovered), len(texts), recovered)
		}
		for i, want := range texts {
			if recovered[i] != want {
				t.Fatalf("%s result %d = %q, want %q", lane.lane, i, recovered[i], want)
			}
		}
	}
	// The target is gone and no result text was copied onto a task or a turn.
	if workTableIsThere(t, again, "sp_work_task_book") {
		t.Fatal("the apply reported success with the target still there")
	}
	for _, text := range texts {
		if n := workRow(t, again, `SELECT count(*) AS n FROM sp_work_turns
		 WHERE coalesce(request,'')||coalesce(response,'')||coalesce(explanation,'')||coalesce(instruction,'') LIKE ?`,
			"%"+text+"%")["n"].(int64); n != 0 {
			t.Fatalf("a result text was copied onto %d turn(s): %q", n, text)
		}
	}
}

// A record that states nothing anybody can act on is refused before the slot
// changes, and the refusal survives a restart. A terminal status is not grounds
// for dismissing it, and tidying the row away is not a way to pass.
func TestAPreservationRecordStatingNothingIsRefused(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "p-silent"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	// keep / unpushed / uncollected / unclassified, with nothing stated about
	// what it is about, where it came from or on what grounds.
	seedTaskBook(t, s, id, map[string]any{"preservation": map[string]any{
		"keep": true, "unpushed": true, "uncollected": true, "unclassified": true,
	}})
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	report, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if report["ready"].(bool) {
		t.Fatalf("a record stating nothing reported ready: %v", report)
	}
	named := false
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Task == id && blocker.Value == "preservation" {
			named = true
			if blocker.Grounds == "" || blocker.Question == "" {
				t.Fatalf("the row was reported with nothing to act on: %+v", blocker)
			}
		}
	}
	if !named {
		t.Fatalf("the row was not named: %v", report["blockers"])
	}

	before := workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id=?", id)["d"]
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, refused := o.apply(run["run_id"].(string))
	if code != http.StatusConflict || !strings.Contains(refused["error"].(string), "not ready") {
		t.Fatalf("apply = %d %v, want 409 not ready", code, refused)
	}
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("a refused apply dropped the target")
	}
	for _, table := range []string{"sp_work_task_restriction", "sp_work_preserved_record", "sp_work_session_hold"} {
		if n := workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"].(int64); n != 0 {
			t.Fatalf("a refused apply carried %d rows into %s", n, table)
		}
	}
	if now := workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id=?", id)["d"]; now != before {
		t.Fatalf("the refusal rewrote the record: %v → %v", before, now)
	}
}
