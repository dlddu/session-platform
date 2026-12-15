package main

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"
)

// The two duties and the control, as approved anonymous shapes. #7 states a
// prohibition beside past clean/remote observations; #24 states a prohibition
// beside an unpushed branch and commit; the control is the same kind of task
// with no duty at all. Every value is invented for this fixture.
const (
	holdFixtureSeven = `{"preservation":{"state":"remote_preserved","target":"보존 대상 칠",` +
		`"commit":"7777777777777777777777777777777777777777","path":"보관 경로 칠",` +
		`"workspace_copy":"작업 사본 칠","do_not_archive_or_delete":true,` +
		`"uncommitted":false,"unpushed":false,` +
		`"snapshot_observation":{"at":"2026-12-07T00:00:00Z","evidence":"그때의 관측 메모 칠",` +
		`"initiated_by_parent":false,"local_tmp_commit_preserved":false,"state":"관측 상태 칠"}}}`
	holdFixtureTwentyFour = `{"preservation":{"state":"remote_preserved","target":"보존 대상 이십사",` +
		`"preserve":true,"unpushed_branch":"가상 가지 이십사",` +
		`"unpushed_commit":"2424242424242424242424242424242424242424"}}`
	holdFixtureControl = `{"preservation":{"state":"remote_preserved","target":"대조 대상",` +
		`"uncommitted":false,"unpushed":false}}`
)

// seedHoldSlot writes the two duties and the control onto completed tasks whose
// worker has finished, so reclaim has everything it needs except permission.
func seedHoldSlot(t *testing.T, s *managerWorkDB) (seven, twentyFour, control string) {
	t.Helper()
	for id, payload := range map[string]string{
		"h-seven":   holdFixtureSeven,
		"h-twenty4": holdFixtureTwentyFour,
		"h-control": holdFixtureControl,
	} {
		collectedWork(t, s, id, "w-"+id)
		// Terminal by record, which is what these fixtures stand for; the
		// completion route has its own tests.
		workExec(t, s, "UPDATE sp_work_tasks SET status=?, session_id=? WHERE id=?", workStatusCompleted, "worker-"+id, id)
		seedTaskBook(t, s, id, map[string]any{})
		workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?", payload, id)
	}
	return "h-seven", "h-twenty4", "h-control"
}

// Both duties are carried as present obligations bound to their target, their
// companion observations survive, and reclaim refuses exactly the two held
// tasks for exactly that reason while the control is allowed.
func TestAPreservationDutyIsCarriedAndEnforcedAtReclaim(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	seven, twentyFour, control := seedHoldSlot(t, s)

	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, applied := o.apply(run["run_id"].(string))
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	s.Close()
	again, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}

	// Both lanes read the duty and the observations beside it.
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		for id, want := range map[string]struct{ field, target string }{
			seven:      {"do_not_archive_or_delete", "보존 대상 칠"},
			twentyFour: {"preserve", "보존 대상 이십사"},
		} {
			answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
			if err != nil {
				t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
			}
			detail := answer.(map[string]any)
			duties, _ := detail["preserved_obligations"].([]workPreservedObligation)
			if len(duties) != 1 {
				t.Fatalf("%s %s duties = %+v", lane.lane, id, duties)
			}
			if duties[0].Field != want.field || duties[0].Target != want.target {
				t.Fatalf("%s %s duty lost its subject: %+v", lane.lane, id, duties[0])
			}
			if duties[0].Forbids == "" {
				t.Fatalf("%s %s duty forbids nothing: %+v", lane.lane, id, duties[0])
			}
			observed, _ := detail["preserved_observations"].([]workPreservedObservation)
			if len(observed) == 0 {
				t.Fatalf("%s %s lost the observations beside its duty", lane.lane, id)
			}
		}
		// The control carries no duty at all.
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: control})
		if err != nil {
			t.Fatalf("%s task_get(%s): %v", lane.lane, control, err)
		}
		if duties, stated := answer.(map[string]any)["preserved_obligations"]; stated {
			t.Fatalf("%s invented a duty for the control: %v", lane.lane, duties)
		}
	}

	// Reclaim: only the held tasks are refused, and for the duty.
	handle, err := again.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{seven, twentyFour} {
		tx, err := handle.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		err = verifyWorkerResults(ctx, tx, "worker-"+id)
		tx.Rollback()
		if err == nil {
			t.Fatalf("%s was reclaimable despite its duty", id)
		}
		if !strings.Contains(err.Error(), "preservation duty") {
			t.Fatalf("%s was refused for the wrong reason: %v", id, err)
		}
	}
	// The control, same conditions, is not refused for a duty.
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = verifyWorkerResults(ctx, tx, "worker-"+control)
	tx.Rollback()
	if err != nil && strings.Contains(err.Error(), "preservation duty") {
		t.Fatalf("the control was refused for a duty it does not have: %v", err)
	}

	// The held tasks and their material are still there.
	for _, id := range []string{seven, twentyFour} {
		if n := workRow(t, again, "SELECT count(*) AS n FROM sp_work_tasks WHERE id=?", id)["n"].(int64); n != 1 {
			t.Fatalf("%s was removed", id)
		}
		if n := workRow(t, again,
			"SELECT count(*) AS n FROM sp_work_preserved_obligation WHERE task_id=?", id)["n"].(int64); n != 1 {
			t.Fatalf("%s lost its duty", id)
		}
	}
}

// The nested booleans #7 states are each carried as the explicit false they
// are, told apart from absence — the sentence map used to skip non-string
// values and then let the slot through as ready.
func TestNestedExplicitFalsesAreCarriedIndividually(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "h-nested"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	seedTaskBook(t, s, id, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		holdFixtureSeven, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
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
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		byPath := map[string]workPreservedObservation{}
		for _, one := range answer.(map[string]any)["preserved_observations"].([]workPreservedObservation) {
			byPath[one.SourcePath] = one
		}
		for _, path := range []string{
			"preservation.snapshot_observation.initiated_by_parent",
			"preservation.snapshot_observation.local_tmp_commit_preserved",
		} {
			one, found := byPath[path]
			if !found {
				t.Fatalf("%s lost %s entirely: %v", lane.lane, path, byPath)
			}
			if one.ValueKind != workObservationBool || one.Bool == nil || *one.Bool {
				t.Fatalf("%s %s is not the explicit false it was: %+v", lane.lane, path, one)
			}
		}
		// A sibling that was never written stays absent.
		if _, found := byPath["preservation.snapshot_observation.remote_confirmed"]; found {
			t.Fatalf("%s invented a nested observation", lane.lane)
		}
		// The non-boolean siblings in the same container survive too.
		for _, path := range []string{
			"preservation.snapshot_observation.at",
			"preservation.snapshot_observation.evidence",
			"preservation.snapshot_observation.state",
		} {
			if _, found := byPath[path]; !found {
				t.Fatalf("%s lost the sibling %s", lane.lane, path)
			}
		}
	}
}

// A credential value is never copied into any container, text column, ordinary
// read or refusal — at any depth — while its non-sensitive siblings survive.
func TestACredentialValueIsNeverCopiedAnywhere(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "h-credential"
	// A harmless synthetic marker standing where a credential would sit.
	const marker = "SYNTHETIC-CREDENTIAL-MARKER-DO-NOT-COPY"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	seedTaskBook(t, s, id, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		`{"preservation":{"state":"remote_preserved","target":"자격 대상",`+
			`"latest":{"branch":"가상 가지","temporary_credentials":"`+marker+`","uncommitted":0,"unpushed":0,"untracked":0},`+
			`"merge_handoff":{"credentials":"`+marker+`","remote":"가상 원격","seq":7,"source":"가상 출처","turn_id":9,"worktrees":"가상 작업트리"},`+
			`"credential_cleanup":"임시 인증 파일을 정리했다고 기록했다.",`+
			`"token_revoked":"아직 정리하지 않았다고 적혀 있다."}}`, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	// Nowhere in the slot does the marker appear.
	for _, table := range []string{
		"sp_work_preserved_observation", "sp_work_preserved_record",
		"sp_work_task_restriction", "sp_work_tasks", "sp_work_turns",
	} {
		var columns []string
		for _, row := range workRows(t, s, "SELECT name FROM pragma_table_info('"+table+"')") {
			columns = append(columns, "coalesce(cast("+row["name"].(string)+" as text),'')")
		}
		got := workRow(t, s, "SELECT count(*) AS n FROM "+table+" WHERE "+
			strings.Join(columns, "||")+" LIKE ?", "%"+marker+"%")["n"].(int64)
		if got != 0 {
			t.Fatalf("the credential marker reached %d row(s) of %s", got, table)
		}
	}
	// And not into the ordinary read either, on either lane.
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		answer, err := s.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		byPath := map[string]workPreservedObservation{}
		for _, one := range answer.(map[string]any)["preserved_observations"].([]workPreservedObservation) {
			if strings.Contains(one.Text, marker) {
				t.Fatalf("%s answered the credential marker at %s", lane.lane, one.SourcePath)
			}
			byPath[one.SourcePath] = one
		}
		// The credential subjects carry their observation, and the two states
		// are told apart.
		if got := byPath["preservation.credential_cleanup"].Text; got != workCleanupRecorded {
			t.Fatalf("%s cleanup state = %q, want %q", lane.lane, got, workCleanupRecorded)
		}
		if got := byPath["preservation.token_revoked"].Text; got != workCleanupNotRecorded {
			t.Fatalf("%s not-cleaned state = %q, want %q", lane.lane, got, workCleanupNotRecorded)
		}
		if got := byPath["preservation.latest.temporary_credentials"].Text; strings.Contains(got, marker) {
			t.Fatalf("%s nested credential leaked: %q", lane.lane, got)
		}
		if got := byPath["preservation.merge_handoff.credentials"].Text; strings.Contains(got, marker) {
			t.Fatalf("%s nested credential leaked: %q", lane.lane, got)
		}
		// Non-sensitive siblings in the same containers survive, including the
		// three zeros and the references.
		for path, want := range map[string]int64{
			"preservation.latest.uncommitted":    0,
			"preservation.latest.unpushed":       0,
			"preservation.latest.untracked":      0,
			"preservation.merge_handoff.seq":     7,
			"preservation.merge_handoff.turn_id": 9,
		} {
			one, found := byPath[path]
			if !found || one.Int == nil || *one.Int != want {
				t.Fatalf("%s lost %s: %+v", lane.lane, path, one)
			}
		}
		for _, path := range []string{
			"preservation.latest.branch", "preservation.merge_handoff.remote",
			"preservation.merge_handoff.source", "preservation.merge_handoff.worktrees",
		} {
			if _, found := byPath[path]; !found {
				t.Fatalf("%s lost the sibling %s", lane.lane, path)
			}
		}
	}
	_ = sql.ErrNoRows
}
