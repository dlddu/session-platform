package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"
)

// The expected sentences live here, outside any database, so the comparison is
// against something the conversion never touched. Every value is invented for
// this fixture and appears nowhere else — not in another field, not on a Task,
// not on a Turn.
var reportFixtureFindings = []struct{ Role, Body string }{
	{"claude", "첫 표본의 워터마크는 안쪽 여백에 있었다."},
	{"codex", "두 번째 표본의 색인에서 중복 항목을 확인했다."},
	{"constraints", "세 번째 표본은 표지 사진만 판독할 수 있었다."},
	{"not_performed", "네 번째 표본의 제본 강도는 시험하지 않았다."},
	{"proposed_followup", "다섯 번째 표본은 다음 판본과 대조하자는 의견을 남겼다."},
}

const reportFixtureFullReport = "가상 도록의 표본을 검토한 종합 보고서."

// cancelledReportSlot is the cancelled record exactly as reported: a state, a
// full report, and five findings filed under their own names.
func cancelledReportSlot(t *testing.T, s *managerWorkDB, id string) {
	t.Helper()
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCancelled})
	workExec(t, s, "UPDATE sp_work_tasks SET session_id=NULL WHERE id=?", id)
	findings := map[string]any{}
	for _, one := range reportFixtureFindings {
		findings[one.Role] = one.Body
	}
	seedTaskBook(t, s, id, map[string]any{"preservation": map[string]any{
		"state": "summary_in_parent_ledger", "full_report": reportFixtureFullReport,
		"key_findings": findings,
	}})
}

// The counter-example: a record whose state row carried while its report and
// its five findings did not. One written row made the task-level check true, so
// the official preflight answered ready and the apply dropped the table.
//
// Each sentence is compared on its own — body, the name it was filed under,
// where it was written — and the report separately. A suggestion left for later
// is not an approval, and an observation of the time is not a present one, so
// the role travels with the sentence rather than being flattened away.
func TestTheFullReportAndEveryNamedFindingAreRecovered(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "r-cancelled"
	cancelledReportSlot(t, s, id)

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
		kept, _ := answer.(map[string]any)["preserved_records"].([]workPreservedRecord)
		byPath := map[string]workPreservedRecord{}
		for _, one := range kept {
			byPath[one.SourcePath] = one
		}
		// The report itself.
		report, found := byPath["preservation.full_report"]
		if !found || report.ResultText != reportFixtureFullReport {
			t.Fatalf("%s lost the full report: %+v", lane.lane, kept)
		}
		if report.State != "summary_in_parent_ledger" {
			t.Fatalf("%s lost the state the record was left in: %+v", lane.lane, report)
		}
		// Each finding, under its own name, individually.
		for _, want := range reportFixtureFindings {
			path := "preservation.key_findings." + want.Role
			got, found := byPath[path]
			if !found {
				t.Fatalf("%s lost the finding filed as %q: %+v", lane.lane, want.Role, kept)
			}
			if got.ResultText != want.Body {
				t.Fatalf("%s finding %q = %q, want %q", lane.lane, want.Role, got.ResultText, want.Body)
			}
			if got.Role != want.Role {
				t.Fatalf("%s finding at %s lost its name: %+v", lane.lane, path, got)
			}
		}
		if len(kept) != len(reportFixtureFindings)+2 {
			t.Fatalf("%s carried %d rows, want the record, the report and five findings", lane.lane, len(kept))
		}
	}
	// None of the sentences was copied anywhere else.
	for _, one := range append([]struct{ Role, Body string }{{"full_report", reportFixtureFullReport}},
		reportFixtureFindings...) {
		if n := workRow(t, again, `SELECT count(*) AS n FROM sp_work_turns
		 WHERE coalesce(request,'')||coalesce(response,'')||coalesce(explanation,'')||coalesce(instruction,'') LIKE ?`,
			"%"+one.Body+"%")["n"].(int64); n != 0 {
			t.Fatalf("%q was copied onto %d turn(s)", one.Role, n)
		}
		if n := workRow(t, again, `SELECT count(*) AS n FROM sp_work_tasks
		 WHERE coalesce(title,'')||coalesce(description,'')||coalesce(completion_criteria,'') LIKE ?`,
			"%"+one.Body+"%")["n"].(int64); n != 0 {
			t.Fatalf("%q was copied onto %d task(s)", one.Role, n)
		}
	}
}

// A record with a known state and one key this image cannot place is refused
// before anything changes, and the refusal names the key. This is the shape that
// used to pass: the state row carried, the task-level check went true, and the
// unplaced key went with the table.
func TestAKnownStatePlusAnUnplaceableKeyIsRefused(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "r-unplaceable"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusCompleted})
	seedTaskBook(t, s, id, map[string]any{"preservation": map[string]any{
		// A duty with nothing naming what it is about: no target, no state, no
		// grounds. It is refused by path rather than bound to a guess.
		"do_not_archive_or_delete": true,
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
		t.Fatalf("a record with an unplaceable key reported ready: %v", report)
	}
	named := map[string]bool{}
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerUnplaceable && blocker.Task == id {
			named[blocker.Value] = true
			if blocker.Grounds == "" || blocker.Question == "" {
				t.Fatalf("an unplaceable key was reported with nothing to act on: %+v", blocker)
			}
		}
	}
	// `unpushed_commits` is an observation of the time and is carried under the
	// local category. What still blocks is the obligation: a present duty whose
	// target this image cannot name is not an observation and is not carried.
	// `do_not_archive_or_delete` is now carried as a present duty bound to its
	// target and enforced at reclaim, so it is no longer an unplaceable key.
	// What still blocks here is the record stating nothing that names what the
	// duty is about (TestAPreservationDutyIsCarriedAndEnforcedAtReclaim covers
	// the carried-and-enforced case).
	if report["ready"].(bool) {
		t.Fatalf("a duty with no named target reported ready: %v", report)
	}
	if named["unpushed_commits"] {
		t.Fatalf("a placeable observation was reported unplaceable: %v", report["blockers"])
	}

	before := workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id=?", id)["d"]
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, refused := o.apply(run["run_id"].(string))
	if code != http.StatusConflict {
		t.Fatalf("apply = %d %v, want 409", code, refused)
	}
	if message, _ := refused["error"].(string); message == "" {
		t.Fatalf("the refusal said nothing: %v", refused)
	}
	if !workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("a refused apply dropped the target")
	}
	for _, table := range []string{"sp_work_preserved_record", "sp_work_task_restriction", "sp_work_session_hold"} {
		if n := workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"].(int64); n != 0 {
			t.Fatalf("a refused apply carried %d rows into %s", n, table)
		}
	}
	if now := workRow(t, s, "SELECT details AS d FROM sp_work_task_book WHERE task_id=?", id)["d"]; now != before {
		t.Fatalf("the refusal rewrote the record")
	}
}

// A nested qualifier keeps its own shape: a different pull request on the same
// repository, a separate repository's own gate, how many targets were allowed,
// and which head was reviewed as against which was ruled invalid.
func TestNestedQualifiersKeepTheirShape(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "q-nested"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
		"act-gate": map[string]any{
			"restrictions":             []any{"bound-one"},
			"targets":                  []any{map[string]any{"repo": "repo-a", "head": "head-a1"}, map[string]any{"repo": "repo-a", "head": "head-a2"}},
			"repository_gate":          map[string]any{"repo": "repo-a", "normal_gates_required": true},
			"separate_repository_gate": map[string]any{"repo": "repo-b", "normal_gates_required": true},
			"max_target_count":         2,
			"reviewed_head":            "head-a1",
			"invalid_head":             "head-a9",
		},
	}})
	carryOneSlot(t, s)
	var kept []workTaskRestriction
	workInTx(t, s, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, id)
		return err
	})
	if len(kept) != 1 {
		t.Fatalf("carried %d rows: %+v", len(kept), kept)
	}
	q := kept[0].Qualifiers
	for _, want := range []string{
		`"repo":"repo-a"`, `"head":"head-a1"`, `"head":"head-a2"`,
		`"repo":"repo-b"`, `"max_target_count":2`,
		`"reviewed_head":"head-a1"`, `"invalid_head":"head-a9"`,
	} {
		if !containsSubstring(q, want) {
			t.Fatalf("the qualifiers lost %s: %s", want, q)
		}
	}
	// The two gates are distinct claims, not one.
	if !containsSubstring(q, `"repository_gate"`) || !containsSubstring(q, `"separate_repository_gate"`) {
		t.Fatalf("the two repository gates were folded together: %s", q)
	}
}

func containsSubstring(haystack, needle string) bool {
	return len(haystack) >= len(needle) && fmt.Sprintf("%s", haystack) != "" &&
		(len(needle) == 0 || indexOfSubstring(haystack, needle) >= 0)
}

func indexOfSubstring(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
