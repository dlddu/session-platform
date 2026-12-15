package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// Expected values, fixed outside the database and outside the carry's output.
// Every string is invented for this fixture.
const (
	standingAction     = "표본 분류"
	standingTarget     = "합성 전시물 기준"
	standingSource     = "합성 공식 출처"
	standingPath       = "approval." + standingAction + ".restrictions"
	standingFirstLimit = "첫 번째 한도: 북관 밖으로 내보내지 않는다."
	standingNewerLimit = "갱신된 한도: 북관과 남관 안에서만 다룬다."
	standingOtherLimit = "다른 출처의 한도: 열람 기록을 남긴다."
	standingOtherSrc   = "typed-source"
	standingWithdrawn  = "2026-12-09T00:00:00Z"
)

// standingRecord is the record as the official old generator wrote it, then as
// the current verified original stands. `stated` nil means the decision was
// removed from the record entirely.
func standingRecord(stated []string, withdrawnAt string) map[string]any {
	inner := map[string]any{"source": standingSource, "target": standingTarget}
	if stated != nil {
		listed := make([]any, len(stated))
		for i, one := range stated {
			listed[i] = one
		}
		inner["restrictions"] = listed
	}
	if withdrawnAt != "" {
		inner["withdrawn_at"] = withdrawnAt
	}
	return map[string]any{"approval": map[string]any{
		"scope": standingAction, "source": standingSource, "target": standingTarget,
		standingAction: inner,
	}}
}

// seedStandingSlot writes an old-generator row bearing the record's own source
// — which is what makes it attributable to this decision — plus, optionally, an
// independently sourced row at the very same path and one at an empty path.
func seedStandingSlot(t *testing.T, dir, id string, withIndependent bool) *managerWorkDB {
	t.Helper()
	s := aSlotOnDisk(t, dir)
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{})
	// Released table shape, so the old row really predates the newer columns.
	workExec(t, s, "DROP TABLE IF EXISTS sp_work_task_restriction")
	workExec(t, s, workRestrictionDDLAsReleased)
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,explicit_denial)
	 VALUES (?,1,?,?,?,?,'2026-12-01T00:00:00Z',?,?,0)`,
		id, standingAction, standingTarget, `["`+standingFirstLimit+`"]`, standingSource,
		standingPath, standingAction)
	if withIndependent {
		// Same sentence-bearing path, different source: its own decision.
		workExec(t, s, `INSERT INTO sp_work_task_restriction
		 (task_id,seq,action,target,restrictions,source,recorded_at,withdrawn_at,source_path,applies_to,explicit_denial)
		 VALUES (?,2,?,?,?,?,'2026-12-02T00:00:00Z',?,?,?,0)`,
			id, standingAction, standingTarget, `["`+standingOtherLimit+`"]`, standingOtherSrc,
			standingWithdrawn, standingPath, standingAction)
		// An empty path with no source at all: provenance is indeterminable.
		workExec(t, s, `INSERT INTO sp_work_task_restriction
		 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,explicit_denial)
		 VALUES (?,3,?,?,?,'','2026-12-03T00:00:00Z','',?,0)`,
			id, standingAction, standingTarget, `["출처를 알 수 없는 한도."]`, standingAction)
	}
	return s
}

// convertStandingSlot runs the owner's path once and restarts, returning the
// reopened slot.
func convertStandingSlot(t *testing.T, s *managerWorkDB, dir string, record map[string]any, id string) *managerWorkDB {
	t.Helper()
	ctx := context.Background()
	encoded := standingJSON(t, record)
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?", encoded, id)
	s.Close()
	upgraded, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upgraded.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatalf("the upgrade failed: %v", err)
	}
	o := newBookOperator(t, upgraded)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if backup, ok := run["backup"].(map[string]any); !ok || backup["integrity_check"] != "ok" {
		t.Fatalf("the copy was not verified: %v", run["backup"])
	}
	runID := run["run_id"].(string)
	if code, applied := o.apply(runID); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	// Retrying the same run neither revives nor duplicates.
	if code, retried := o.apply(runID); code != http.StatusOK ||
		retried["phase"] != workRoundPhaseApplied {
		t.Fatalf("retry = %d %v", code, retried)
	}
	upgraded.Close()
	again, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { again.Close() })
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	return again
}

// An old-generator row at the same decision stops being current once the
// verified record amends, removes or withdraws it — and it is still readable
// as an attributable past observation on both lanes.
//
// 731 measured, at c6d005d1, that on amendment both the first and the newer
// limit read as current; on removal the first limit stayed; on withdrawal a row
// with no withdrawal time sat beside the withdrawn one. A fresh verified run
// did not change it.
func TestAnOldRowStopsBeingCurrentWhenTheRecordNoLongerBearsItOut(t *testing.T) {
	ctx := context.Background()
	for _, shape := range []struct {
		name        string
		record      map[string]any
		wantCurrent []string
	}{
		{"amended", standingRecord([]string{standingNewerLimit}, ""), []string{standingNewerLimit}},
		{"removed", standingRecord(nil, ""), nil},
		{"withdrawn", standingRecord([]string{standingFirstLimit}, standingWithdrawn), []string{standingFirstLimit}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			dir := t.TempDir()
			const id = "st-same-source"
			s := seedStandingSlot(t, dir, id, false)
			again := convertStandingSlot(t, s, dir, shape.record, id)

			for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
				answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
				if err != nil {
					t.Fatalf("%s task_get: %v", lane.lane, err)
				}
				kept, _ := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
				scopes := 0
				var current, past []workTaskRestriction
				for _, one := range kept {
					if shape.name == "removed" && one.StatementKind == workStatementScope {
						if one.SourcePath != "approval.scope" || one.Action != standingAction || one.Source != standingSource || one.Target != standingTarget || one.Quoted != "" || one.Restrictions != "[]" || one.Standing != workStandingCurrent {
							t.Fatalf("%s scope = %+v", lane.lane, one)
						}
						scopes++
						continue
					}
					if one.Standing == workStandingCurrent {
						current = append(current, one)
					} else {
						past = append(past, one)
					}
				}
				// The first limit is never current any more.
				for _, one := range current {
					if one.Restrictions == `["`+standingFirstLimit+`"]` && shape.name != "withdrawn" {
						t.Fatalf("%s %s: the superseded first limit still reads as current: %+v",
							lane.lane, shape.name, one)
					}
				}
				if shape.name == "removed" && scopes != 1 {
					t.Fatalf("%s scopes = %d", lane.lane, scopes)
				}
				if len(current) != len(shape.wantCurrent) {
					t.Fatalf("%s %s: %d current statements, want %d: %+v",
						lane.lane, shape.name, len(current), len(shape.wantCurrent), kept)
				}
				for i, want := range shape.wantCurrent {
					if current[i].Restrictions != `["`+want+`"]` {
						t.Fatalf("%s %s: current[%d] = %q, want %q",
							lane.lane, shape.name, i, current[i].Restrictions, want)
					}
				}
				if shape.name == "withdrawn" {
					// Exactly one statement, carrying the withdrawal time; no
					// companion row without it.
					if current[0].WithdrawnAt != standingWithdrawn {
						t.Fatalf("%s withdrawn: the current statement lost its time: %+v", lane.lane, current[0])
					}
					for _, one := range kept {
						if one.Standing == workStandingCurrent && one.WithdrawnAt == "" {
							t.Fatalf("%s withdrawn: a row without the withdrawal reads as current: %+v", lane.lane, one)
						}
					}
				}
				// The old text is kept and readable as past.
				if shape.name != "withdrawn" {
					found := 0
					for _, one := range past {
						if one.Restrictions == `["`+standingFirstLimit+`"]` {
							found++
							if one.Standing != workStandingSuperseded || one.StatementKind != workStatementLimit || one.SourcePath != standingPath || one.Source != standingSource || one.Target != standingTarget || one.Quoted != "" {
								t.Fatalf("%s %s: past row is not marked: %+v", lane.lane, shape.name, one)
							}
						}
					}
					if found != 1 {
						t.Fatalf("%s %s: want one copy of the old text: %+v", lane.lane, shape.name, kept)
					}
				}
			}
		})
	}
}

// Concurrent limits from a different source keep their value and effect even at
// the same sentence-bearing path, and a row with no source at all is marked as
// undetermined rather than guessed either way.
func TestADifferentSourceKeepsItsOwnEffectAtTheSamePath(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	const id = "st-mixed"
	s := seedStandingSlot(t, dir, id, true)
	again := convertStandingSlot(t, s, dir, standingRecord([]string{standingNewerLimit}, ""), id)

	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		kept, _ := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
		var independent, undetermined, superseded *workTaskRestriction
		for i, one := range kept {
			switch {
			case one.Source == standingOtherSrc:
				independent = &kept[i]
			case one.Source == "" && one.SourcePath == "":
				undetermined = &kept[i]
			case one.Restrictions == `["`+standingFirstLimit+`"]`:
				superseded = &kept[i]
			}
		}
		if independent == nil {
			t.Fatalf("%s lost the independently sourced limit: %+v", lane.lane, kept)
		}
		if independent.Standing != workStandingCurrent {
			t.Fatalf("%s demoted another source's decision: %+v", lane.lane, *independent)
		}
		if independent.WithdrawnAt != standingWithdrawn {
			t.Fatalf("%s lost the other source's withdrawal: %+v", lane.lane, *independent)
		}
		if independent.Restrictions != `["`+standingOtherLimit+`"]` {
			t.Fatalf("%s rewrote the other source's sentence: %+v", lane.lane, *independent)
		}
		if undetermined == nil {
			t.Fatalf("%s lost the row with no source: %+v", lane.lane, kept)
		}
		if undetermined.Standing != workStandingPast {
			t.Fatalf("%s treated an unattributable row as current: %+v", lane.lane, *undetermined)
		}
		if superseded == nil || superseded.Standing != workStandingSuperseded {
			t.Fatalf("%s did not demote the amended first limit: %+v", lane.lane, kept)
		}
	}
	// And no duplication across the retry that convertStandingSlot already ran.
	var rows []workTaskRestriction
	workInTx(t, again, func(tx *sql.Tx) error {
		var err error
		rows, err = readTaskRestrictions(ctx, tx, id)
		return err
	})
	seen := map[string]int{}
	for _, one := range rows {
		seen[one.Source+"|"+one.Restrictions]++
	}
	for key, count := range seen {
		if count != 1 {
			t.Fatalf("a retry duplicated %s (%d times): %+v", key, count, rows)
		}
	}
	_ = fmt.Sprintf
}

// standingJSON encodes the fixture's own record, so the expectation never
// borrows the implementation's formatting.
func standingJSON(t *testing.T, value map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestStandingOfDifferentQuotesAtOneIdentity(t *testing.T) {
	for _, change := range []string{"confirmed", "quote", "amend", "withdraw"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			const id = "quote-case"
			const original = "original decision"
			const sibling = "uncorroborated words"
			const revised = "revised proof"
			const originalAt = "2026-12-01T00:00:00Z"
			s := seedStandingSlot(t, dir, id, false)
			workExec(t, s, "UPDATE sp_work_task_restriction SET quoted=? WHERE task_id=?", original, id)
			workExec(t, s, `INSERT INTO sp_work_task_restriction (task_id,seq,action,target,restrictions,source,quoted,recorded_at,source_path,applies_to,explicit_denial)
      SELECT task_id,2,action,target,restrictions,source,?,recorded_at,source_path,applies_to,explicit_denial FROM sp_work_task_restriction WHERE task_id=? AND seq=1`, sibling, id)
			for n := 1; n <= 52; n++ {
				workExec(t, s, `INSERT INTO sp_work_task_restriction (task_id,seq,action,target,restrictions,source,quoted,recorded_at,withdrawn_at,source_path,applies_to,explicit_denial)
          SELECT task_id,?,action,target,restrictions,?,?,?,nullif(?,''),source_path,applies_to,explicit_denial FROM sp_work_task_restriction WHERE task_id=? AND seq=1`, n+2, fmt.Sprintf("independent-%d", n), fmt.Sprintf("proof-%d", n), fmt.Sprintf("2026-11-01T00:00:%02dZ", n), collisionWithdrawal(n), id)
			}
			quote, body, withdrawal := original, standingFirstLimit, ""
			switch change {
			case "quote":
				quote = revised
			case "amend":
				body = standingNewerLimit
			case "withdraw":
				withdrawal = standingWithdrawn
			}
			record := standingRecord([]string{body}, withdrawal)
			record["approval"].(map[string]any)[standingAction].(map[string]any)["user_text"] = quote
			again := convertStandingSlot(t, s, dir, record, id)
			for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
				ans, err := again.work(t.Context(), lane, "task_get", workArgs{ID: id})
				if err != nil {
					t.Fatal(err)
				}
				rows := ans.(map[string]any)["restrictions"].([]workTaskRestriction)
				bySeq := map[int64]workTaskRestriction{}
				for _, r := range rows {
					bySeq[r.Seq] = r
				}
				freshSeq := int64(55)
				wantCount := 55
				if change == "confirmed" {
					freshSeq = 1
					wantCount = 54
				}
				if len(bySeq) != wantCount {
					t.Fatalf("%s rows=%d", lane.lane, len(bySeq))
				}
				originalStanding := workStandingSuperseded
				if change == "confirmed" {
					originalStanding = workStandingCurrent
				}
				if change == "quote" {
					originalStanding = workStandingPast
				}
				for seq, want := range map[int64]struct{ quote, standing string }{1: {original, originalStanding}, 2: {sibling, workStandingPast}} {
					r := bySeq[seq]
					if r.Standing != want.standing || r.Quoted != want.quote || r.Source != standingSource || r.SourcePath != standingPath || r.RecordedAt != originalAt || r.WithdrawnAt != "" || r.Restrictions != `["`+standingFirstLimit+`"]` {
						t.Errorf("%s seq=%d: %+v", lane.lane, seq, r)
					}
				}
				r := bySeq[freshSeq]
				if r.Standing != workStandingCurrent || r.Quoted != quote || r.Source != standingSource || r.SourcePath != standingPath || r.Restrictions != `["`+body+`"]` || r.WithdrawnAt != withdrawal {
					t.Errorf("%s verified: %+v", lane.lane, r)
				}
				for n := 1; n <= 52; n++ {
					r := bySeq[int64(n+2)]
					if r.Standing != workStandingCurrent || r.Source != fmt.Sprintf("independent-%d", n) || r.Quoted != fmt.Sprintf("proof-%d", n) || r.RecordedAt != fmt.Sprintf("2026-11-01T00:00:%02dZ", n) || r.WithdrawnAt != collisionWithdrawal(n) || r.Restrictions != `["`+standingFirstLimit+`"]` {
						t.Errorf("%s control %d: %+v", lane.lane, n, r)
					}
				}
			}
		})
	}
}

func collisionWithdrawal(n int) string {
	if n%2 == 0 {
		return standingWithdrawn
	}
	return ""
}
