package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// scopeRow is one synthetic row of the reported shape, built outside the
// database so the comparison is against something the conversion never saw.
type scopeRow struct {
	Blocker   bool
	Scope     []string
	Action    string
	AppliesTo string
	Limits    []string
	Source    string
}

// scopeFixtureRows reproduces the reported generator: 62 rows, 343 sentences,
// of which 52 rows / 322 sentences are non-blocking and 10 rows / 21 sentences
// are blocked. Row 13 repeats one of its own sentences on purpose.
//
// Beside each row's legacy allowance sits a restriction that was recorded
// independently — it has its own action, its own target and its own source, and
// it cannot be reproduced from the legacy JSON by any rule.
func scopeFixtureRows() []scopeRow {
	actions := []string{
		"그림 목록을 점검한다", "도형의 순서를 살핀다", "색상표의 캡션을 대조한다",
		"표본의 묶음을 확인한다", "제목을 교정한다", "페이지 배치를 살핀다", "표지를 검토한다",
	}
	rows := make([]scopeRow, 0, 62)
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
		rows = append(rows, scopeRow{
			Blocker: row >= 52, Scope: scope,
			Action:    "표본 분류",
			AppliesTo: fmt.Sprintf("합성 전시물 %d", row+1),
			Limits:    []string{"전시물의 여백을 보존한다."},
			// Its own source, independent of the legacy record.
			Source: fmt.Sprintf("독립 출처 %d", row+1),
		})
	}
	return rows
}

// seedScopeFixture writes the fixture into a slot: the legacy allowance in the
// retired record, and the independently recorded restriction in the typed
// relation with its own source.
func seedScopeFixture(t *testing.T, s *managerWorkDB, rows []scopeRow, onlyNonBlocking bool) []string {
	t.Helper()
	var ids []string
	for i, row := range rows {
		if onlyNonBlocking && row.Blocker {
			continue
		}
		id := fmt.Sprintf("sc-%02d", i)
		newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
		scope := make([]any, len(row.Scope))
		for j, one := range row.Scope {
			scope[j] = one
		}
		seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{"scope": scope}})
		limits, err := json.Marshal(row.Limits)
		if err != nil {
			t.Fatal(err)
		}
		workExec(t, s, `INSERT INTO sp_work_task_restriction
		 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,
		  explicit_denial,statement_kind,qualifiers)
		 VALUES (?,1,?,?,?,?,'2026-12-01T00:00:00Z',?,?,0,'limit','{}')`,
			id, row.Action, row.AppliesTo, string(limits), row.Source,
			"recorded/"+row.Source, row.AppliesTo)
		ids = append(ids, id)
	}
	return ids
}

// A restriction recorded independently of the retired record survives the
// conversion, and the legacy allowance is carried beside it.
//
// The loss: the conversion deleted *every* restriction row of a task and then
// rebuilt only what the legacy JSON could produce. A row nothing in that JSON
// describes — its own action, its own target, its own source — was simply gone,
// while the sentences carried, so a reader counting rows saw a conversion that
// looked complete.
func TestAnIndependentlyRecordedRestrictionSurvivesTheConversion(t *testing.T) {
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
			rows := scopeFixtureRows()
			ids := seedScopeFixture(t, s, rows, shape.onlyNonBlocking)

			// Before the conversion, both lanes read every independent
			// restriction with its own action, target, source and sentence.
			before := map[string]int{}
			for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
				for _, id := range ids {
					answer, err := s.work(ctx, lane, "task_get", workArgs{ID: id})
					if err != nil {
						t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
					}
					for _, one := range answer.(map[string]any)["restrictions"].([]workTaskRestriction) {
						if one.SourcePath == "recorded/"+sourceOf(rows, id) {
							before[string(lane.lane)]++
						}
					}
				}
			}
			for lane, count := range before {
				if count != len(ids) {
					t.Fatalf("%s lane read %d/%d independent restrictions before the conversion", lane, count, len(ids))
				}
			}

			o := newBookOperator(t, s)
			code, run := o.backup()
			if code != http.StatusOK {
				t.Fatalf("backup = %d %v", code, run)
			}
			code, applied := o.apply(run["run_id"].(string))
			if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
				t.Fatalf("apply = %d %v", code, applied)
			}

			// Restart, then compare both lanes against the fixture held outside
			// the database.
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
				independent, sentences := 0, 0
				for i, row := range rows {
					id := fmt.Sprintf("sc-%02d", i)
					if shape.onlyNonBlocking && row.Blocker {
						continue
					}
					answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
					if err != nil {
						t.Fatalf("%s task_get(%s): %v", lane.lane, id, err)
					}
					kept, _ := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
					for _, one := range kept {
						switch one.SourcePath {
						case "recorded/" + row.Source:
							independent++
							if one.Action != row.Action || one.AppliesTo != row.AppliesTo ||
								one.Source != row.Source {
								t.Fatalf("%s %s lost the independent restriction's own facts: %+v", lane.lane, id, one)
							}
							if one.Restrictions != `["전시물의 여백을 보존한다."]` {
								t.Fatalf("%s %s lost the independent restriction's sentence: %+v", lane.lane, id, one)
							}
						case "approval.scope":
							var carried []string
							if err := json.Unmarshal([]byte(one.Restrictions), &carried); err != nil {
								t.Fatalf("%s %s allowance is not a list: %q", lane.lane, id, one.Restrictions)
							}
							if len(carried) != len(row.Scope) {
								t.Fatalf("%s %s allowance = %d sentences, want %d", lane.lane, id, len(carried), len(row.Scope))
							}
							for j, want := range row.Scope {
								if carried[j] != want {
									t.Fatalf("%s %s allowance[%d] = %q, want %q", lane.lane, id, j, carried[j], want)
								}
							}
							sentences += len(carried)
						}
					}
				}
				if independent != len(ids) {
					t.Fatalf("%s lane kept %d/%d independently recorded restrictions", lane.lane, independent, len(ids))
				}
				if sentences != shape.wantSentences {
					t.Fatalf("%s lane carried %d/%d allowance sentences", lane.lane, sentences, shape.wantSentences)
				}
			}
		})
	}
}

func sourceOf(rows []scopeRow, id string) string {
	var i int
	fmt.Sscanf(id, "sc-%d", &i)
	return rows[i].Source
}

// An item the legacy original no longer states is not resurrected, and an
// independent row with the same wording but its own source is not folded into
// it. Replacing from one origin must not reach into another's.
func TestReconcileFollowsEachOriginSeparately(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := context.Background()
	const id = "sc-origins"
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{"approval": map[string]any{
		"scope": []any{"가상 도록 1권에서 그림 목록을 점검한다."},
	}})
	// Same wording, different origin and target.
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,
	  explicit_denial,statement_kind,qualifiers)
	 VALUES (?,1,'표본 분류','합성 전시물 1',?, '독립 출처 1','2026-12-01T00:00:00Z',
	         'recorded/독립 출처 1','합성 전시물 1',0,'limit','{}')`,
		id, `["가상 도록 1권에서 그림 목록을 점검한다."]`)
	carryOneSlot(t, s)

	// The legacy original is then narrowed: the sentence is withdrawn there.
	workExec(t, s, `UPDATE sp_work_task_book SET details=? WHERE task_id=?`,
		`{"approval":{"scope":[],"withdrawn_at":"2026-12-09T00:00:00Z"}}`, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	var kept []workTaskRestriction
	workInTx(t, s, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, id)
		return err
	})
	independent, derived := 0, 0
	for _, one := range kept {
		switch one.SourcePath {
		case "recorded/독립 출처 1":
			independent++
			if one.Source != "독립 출처 1" || one.Target != "합성 전시물 1" {
				t.Fatalf("the independent row lost its own attribution: %+v", one)
			}
		case "approval.scope":
			derived++
			if one.Restrictions != "[]" {
				t.Fatalf("a withdrawn allowance came back: %+v", one)
			}
		}
	}
	if independent != 1 {
		t.Fatalf("the independent row was folded away or duplicated: %+v", kept)
	}
	if derived > 1 {
		t.Fatalf("the derived row was duplicated: %+v", kept)
	}
}
