package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// collidingRow is one row of 725's shape, held outside the database. The
// independent restriction sits at a path the carry itself also uses — that is
// the whole point: a path prefix cannot say who wrote a row.
type collidingRow struct {
	Blocker     bool
	Scope       []string
	Action      string
	AppliesTo   string
	Restriction string
	Source      string
	SourcePath  string
	WithdrawnAt string
}

// collidingFixture reproduces 725's input: the 723 generator's scope arrays and
// the independent typed restriction at the colliding path, with an explicit
// withdrawal on 26 of the 52 non-blocking rows.
func collidingFixture() []collidingRow {
	actions := []string{
		"그림 목록을 점검한다", "도형의 순서를 살핀다", "색상표의 캡션을 대조한다",
		"표본의 묶음을 확인한다", "제목을 교정한다", "페이지 배치를 살핀다", "표지를 검토한다",
	}
	rows := make([]collidingRow, 0, 62)
	for row := 0; row < 62; row++ {
		count := 6
		switch {
		case row < 10:
			count = 7
		case row < 52:
			count = 6
		case row < 61:
			count = 2
		default:
			count = 3
		}
		scope := make([]string, count)
		for item := 0; item < count; item++ {
			scope[item] = fmt.Sprintf("가상 도록 %d권에서 %s.", row+1, actions[item])
		}
		if row == 12 {
			scope[4] = scope[1]
		}
		one := collidingRow{
			Blocker: row >= 52, Scope: scope,
			Action:      "표본 분류",
			AppliesTo:   fmt.Sprintf("합성 전시물 %d", row+1),
			Restriction: "전시물의 여백을 보존한다.",
			// 725's literals: the independent source, and a path the carry
			// itself writes to.
			Source:     "typed-source",
			SourcePath: "approval.표본 분류.limits",
		}
		// 26 of the 52 non-blocking rows carry an explicit withdrawal.
		if row < 52 && row%2 == 0 {
			one.WithdrawnAt = fmt.Sprintf("2026-12-%02dT00:00:00Z", (row%27)+1)
		}
		rows = append(rows, one)
	}
	return rows
}

// seedCollidingFixture writes the legacy allowance and the independent typed
// restriction. The typed row's restriction sentence and source do not come from
// the book, so no rule over the record can reproduce it.
func seedCollidingFixture(t *testing.T, s *managerWorkDB, rows []collidingRow, onlyNonBlocking bool) []string {
	t.Helper()
	var ids []string
	for i, row := range rows {
		if onlyNonBlocking && row.Blocker {
			continue
		}
		id := fmt.Sprintf("pc-%02d", i)
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		scope := make([]any, len(row.Scope))
		for j, one := range row.Scope {
			scope[j] = one
		}
		seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{"scope": scope}})
		limits, err := json.Marshal([]string{row.Restriction})
		if err != nil {
			t.Fatal(err)
		}
		workExec(t, s, `INSERT INTO sp_work_task_restriction
		 (task_id,seq,action,target,restrictions,source,recorded_at,withdrawn_at,source_path,
		  applies_to,explicit_denial,statement_kind,qualifiers)
		 VALUES (?,1,?,?,?,?,'2026-12-01T00:00:00Z',?,?,?,0,'limit','{}')`,
			id, row.Action, row.AppliesTo, string(limits), row.Source,
			nullableWorkText(row.WithdrawnAt), row.SourcePath, row.AppliesTo)
		ids = append(ids, id)
	}
	return ids
}

// An independently recorded restriction that happens to sit at a path the carry
// also writes to is not the carry's to delete, and its explicit withdrawal
// survives with it.
//
// 725 measured this at `4570fa6`: before the conversion both lanes read 52/52
// independent restrictions and 26/52 withdrawals; after a verified apply and a
// restart both read 0/52 and no withdrawal at all, while the allowance
// sentences carried 322/322. The mark that caused it came from a path prefix,
// which is not provenance — on a real slot every row shares it.
func TestAnIndependentRestrictionAtACollidingPathIsNotDeleted(t *testing.T) {
	for _, shape := range []struct {
		name            string
		onlyNonBlocking bool
		wantSentences   int
	}{
		{"non-blocking only", true, 322},
		{"all rows", false, 343},
	} {
		t.Run(shape.name, func(t *testing.T) {
			s := aSlotOnDisk(t, t.TempDir())
			ctx := context.Background()
			rows := collidingFixture()
			ids := seedCollidingFixture(t, s, rows, shape.onlyNonBlocking)

			// The v3 upgrade itself: reopen so the columns are added by name.
			s.Close()
			upgraded, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer upgraded.Close()
			if _, err := upgraded.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
				t.Fatalf("the upgrade failed: %v", err)
			}
			// Nothing was marked as the carry's own on the strength of a path.
			if n := workRow(t, upgraded,
				"SELECT count(*) AS n FROM sp_work_task_restriction WHERE derived_from=?",
				workDerivedFromBook)["n"].(int64); n != 0 {
				t.Fatalf("the upgrade claimed %d independent rows as derived", n)
			}

			before, withdrawnBefore := countIndependent(t, ctx, upgraded, rows, ids)
			for lane, count := range before {
				if count != len(ids) {
					t.Fatalf("%s read %d/%d independent restrictions before the conversion", lane, count, len(ids))
				}
			}
			wantWithdrawn := 0
			for i, row := range rows {
				if shape.onlyNonBlocking && row.Blocker {
					continue
				}
				_ = i
				if row.WithdrawnAt != "" {
					wantWithdrawn++
				}
			}
			for lane, count := range withdrawnBefore {
				if count != wantWithdrawn {
					t.Fatalf("%s read %d/%d withdrawals before the conversion", lane, count, wantWithdrawn)
				}
			}

			o := newBookOperator(t, upgraded)
			code, run := o.backup()
			if code != http.StatusOK {
				t.Fatalf("backup = %d %v", code, run)
			}
			code, applied := o.apply(run["run_id"].(string))
			if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
				t.Fatalf("apply = %d %v", code, applied)
			}

			upgraded.Close()
			again, err := newManagerWorkDB(slotDirOf(s), false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer again.Close()
			if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
				t.Fatal(err)
			}

			after, withdrawnAfter := countIndependent(t, ctx, again, rows, ids)
			for lane, count := range after {
				if count != len(ids) {
					t.Fatalf("%s kept %d/%d independent restrictions after the conversion", lane, count, len(ids))
				}
			}
			for lane, count := range withdrawnAfter {
				if count != wantWithdrawn {
					t.Fatalf("%s kept %d/%d withdrawals after the conversion", lane, count, wantWithdrawn)
				}
			}
			// The allowance sentences carried at the same time.
			sentences := countScopeSentences(t, ctx, again, rows, shape.onlyNonBlocking)
			for lane, count := range sentences {
				if count != shape.wantSentences {
					t.Fatalf("%s carried %d/%d allowance sentences", lane, count, shape.wantSentences)
				}
			}
		})
	}
}

// countIndependent reads both lanes and counts the independent restrictions and
// the explicit withdrawals still attached to them, comparing each against the
// fixture held outside the database.
func countIndependent(t *testing.T, ctx context.Context, s *managerWorkDB,
	rows []collidingRow, ids []string) (map[string]int, map[string]int) {
	t.Helper()
	kept := map[string]int{}
	withdrawn := map[string]int{}
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		for _, id := range ids {
			var index int
			fmt.Sscanf(id, "pc-%d", &index)
			want := rows[index]
			answer, err := s.work(ctx, lane, "task_get", workArgs{ID: id})
			if err != nil {
				t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
			}
			for _, one := range answer.(map[string]any)["restrictions"].([]workTaskRestriction) {
				if one.Source != want.Source {
					continue
				}
				if one.SourcePath != want.SourcePath || one.Action != want.Action ||
					one.AppliesTo != want.AppliesTo || one.Target != want.AppliesTo {
					t.Fatalf("%s %s independent row lost its own facts: %+v", lane.lane, id, one)
				}
				if one.Restrictions != `["`+want.Restriction+`"]` {
					t.Fatalf("%s %s independent row lost its sentence: %+v", lane.lane, id, one)
				}
				kept[string(lane.lane)]++
				if want.WithdrawnAt != "" {
					if one.WithdrawnAt != want.WithdrawnAt {
						t.Fatalf("%s %s withdrawal = %q, want %q", lane.lane, id, one.WithdrawnAt, want.WithdrawnAt)
					}
					withdrawn[string(lane.lane)]++
				} else if one.WithdrawnAt != "" {
					t.Fatalf("%s %s invented a withdrawal: %+v", lane.lane, id, one)
				}
			}
		}
	}
	return kept, withdrawn
}

func countScopeSentences(t *testing.T, ctx context.Context, s *managerWorkDB,
	rows []collidingRow, onlyNonBlocking bool) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		for i, row := range rows {
			if onlyNonBlocking && row.Blocker {
				continue
			}
			answer, err := s.work(ctx, lane, "task_get", workArgs{ID: fmt.Sprintf("pc-%02d", i)})
			if err != nil {
				t.Fatalf("%s task_get: %v", lane.lane, err)
			}
			for _, one := range answer.(map[string]any)["restrictions"].([]workTaskRestriction) {
				if one.SourcePath != "approval.scope" {
					continue
				}
				var carried []string
				if err := json.Unmarshal([]byte(one.Restrictions), &carried); err != nil {
					t.Fatalf("%s allowance is not a list: %q", lane.lane, one.Restrictions)
				}
				for j, want := range row.Scope {
					if carried[j] != want {
						t.Fatalf("%s row %d allowance[%d] = %q, want %q", lane.lane, i, j, carried[j], want)
					}
				}
				out[string(lane.lane)] += len(carried)
			}
		}
	}
	return out
}

// A row the reader reproduces exactly from the record as it stands is adopted
// rather than duplicated; one it cannot reproduce is left alone. Retrying the
// conversion neither duplicates nor revives anything.
func TestAdoptionIsByProofAndRetryAddsNothing(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "pc-proof"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
		"scope": []any{"가상 도록 1권에서 그림 목록을 점검한다."},
	}})
	// (a) A row an earlier carry could really have written: identical to what
	// the reader produces from this record right now.
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,
	  explicit_denial,statement_kind,qualifiers)
	 VALUES (?,1,'','',?,'','2026-12-01T00:00:00Z','approval.scope','',0,'scope','{}')`,
		id, `["가상 도록 1권에서 그림 목록을 점검한다."]`)
	// (b) A row at the same colliding path with its own source and sentence.
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,
	  explicit_denial,statement_kind,qualifiers)
	 VALUES (?,2,'표본 분류','합성 전시물 1',?, 'typed-source','2026-12-01T00:00:00Z',
	         'approval.표본 분류.limits','합성 전시물 1',0,'limit','{}')`,
		id, `["전시물의 여백을 보존한다."]`)

	o := newBookOperator(t, s)
	for attempt := 0; attempt < 2; attempt++ {
		code, run := o.backup()
		if code != http.StatusOK {
			t.Fatalf("backup %d = %d %v", attempt, code, run)
		}
		code, applied := o.apply(run["run_id"].(string))
		if attempt == 0 {
			if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
				t.Fatalf("apply = %d %v", code, applied)
			}
			break
		}
	}
	var kept []workTaskRestriction
	workInTx(t, s, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, id)
		return err
	})
	scope, independent := 0, 0
	for _, one := range kept {
		switch one.SourcePath {
		case "approval.scope":
			scope++
		case "approval.표본 분류.limits":
			independent++
			if one.Source != "typed-source" {
				t.Fatalf("the independent row was rewritten: %+v", one)
			}
		}
	}
	if scope != 1 {
		t.Fatalf("the reproducible row was duplicated rather than adopted: %+v", kept)
	}
	if independent != 1 {
		t.Fatalf("the independent row was removed or duplicated: %+v", kept)
	}
}
