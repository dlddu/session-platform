package main

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
)

// workRestrictionDDLAsReleased is the table exactly as #478 built it — taken
// from that revision, which has no qualifiers column at all. A slot booted on
// that release and upgraded here gets the column with its default, which is the
// state this file is about.
//
// Revision: 6ab8665a67bcae8f29cd1e7a00caebc1b89ae4b7 (#478 merge).
const workRestrictionDDLAsReleased = `
CREATE TABLE sp_work_task_restriction (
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
	source_path TEXT NOT NULL DEFAULT '',
	applies_to TEXT NOT NULL DEFAULT '',
	explicit_denial INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (task_id, seq)
);`

// The expected values, named here rather than read back out of the database or
// out of the implementation. All of them are invented for this fixture.
const (
	qualifierCaseTask        = "qc-nested"
	qualifierCaseAction      = "표본 분류"
	qualifierCaseRestriction = "전시물의 여백을 보존한다."
	qualifierCaseSource      = "typed-source"
	qualifierCasePath        = "approval.표본 분류.restrictions"
	// The nested item states exactly three direct keys and no scope of its own.
	// It names no target, so the old row names none either — that is what makes
	// the eight identity fields agree and puts this on the branch under test.
	// The repository is a different fact from the target and must not stand in
	// for it.
	qualifierCaseRepository = "가상 전시관 북관"
	qualifierCaseOldTarget  = ""
)

// seedReleasedQualifierSlot builds the fixture: the legacy record carrying the
// nested item, and an old typed row in the released table shape — no
// qualifiers column — which the upgrade then gives the column's default.
func seedReleasedQualifierSlot(t *testing.T, dir string) *managerWorkDB {
	t.Helper()
	s := aSlotOnDisk(t, dir)
	newWorkTask(t, s, qualifierCaseTask, "seed-"+qualifierCaseTask,
		map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, qualifierCaseTask, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		`{"approval":{"`+qualifierCaseAction+`":{`+
			`"repository":"`+qualifierCaseRepository+`",`+
			`"restrictions":["`+qualifierCaseRestriction+`"],`+
			`"source":"`+qualifierCaseSource+`"}}}`, qualifierCaseTask)
	// Put the restriction table back to the released shape and write the old
	// row through it, so the column really arrives by upgrade.
	workExec(t, s, "DROP TABLE IF EXISTS sp_work_task_restriction")
	workExec(t, s, workRestrictionDDLAsReleased)
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,explicit_denial)
	 VALUES (?,1,?,?,?,?,'2026-12-01T00:00:00Z',?,?,0)`,
		qualifierCaseTask, qualifierCaseAction, qualifierCaseOldTarget,
		`["`+qualifierCaseRestriction+`"]`, qualifierCaseSource,
		qualifierCasePath, qualifierCaseAction)
	if workColumnIsThere(t, s, "sp_work_task_restriction", "qualifiers") {
		t.Fatal("the fixture did not reproduce the released shape: qualifiers is already there")
	}
	return s
}

// A row written before the qualifiers column existed recovers the narrowing it
// always had, and that narrowing is not the old row's target.
//
// The failure this pins: on an identity match the carry stamped derived_from
// and moved on, so the freshly read statement — the only thing carrying the
// nested repository — was never recorded. The eight identity fields agreed, the
// row count looked right, and the repository was simply gone.
func TestANestedQualifierIsRecoveredOnAReleasedRow(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := seedReleasedQualifierSlot(t, dir)

	// The upgrade itself brings the column in with its default.
	s.Close()
	upgraded, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upgraded.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatalf("the upgrade failed: %v", err)
	}
	if !workColumnIsThere(t, upgraded, "sp_work_task_restriction", "qualifiers") {
		t.Fatal("the upgrade did not add the qualifiers column")
	}
	if got := workRow(t, upgraded,
		"SELECT qualifiers AS q FROM sp_work_task_restriction WHERE task_id=? AND seq=1",
		qualifierCaseTask)["q"]; got != "{}" {
		t.Fatalf("the upgraded row's qualifiers = %v, want the column default", got)
	}
	// The eight identity fields really do agree, so the problem branch is the
	// one being exercised and not some other path.
	var old workTaskRestriction
	workInTx(t, upgraded, func(tx *sql.Tx) error {
		rows, err := readTaskRestrictions(ctx, tx, qualifierCaseTask)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			t.Fatalf("the fixture has %d old rows", len(rows))
		}
		old = rows[0]
		return nil
	})
	fresh := statedRestrictionsOf(qualifierCaseTask, map[string]any{
		qualifierCaseAction: map[string]any{
			"repository":   qualifierCaseRepository,
			"restrictions": []any{qualifierCaseRestriction},
			"source":       qualifierCaseSource,
		},
	})
	if len(fresh) != 1 {
		t.Fatalf("the reader produced %d statements", len(fresh))
	}
	if workRestrictionIdentity(old) != workRestrictionIdentity(fresh[0]) {
		t.Fatalf("the identity fields do not agree, so this is not the branch under test:\n old  %+v\n new %+v",
			old, fresh[0])
	}

	// The owner's path, once.
	o := newBookOperator(t, upgraded)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if backup, ok := run["backup"].(map[string]any); !ok || backup["integrity_check"] != "ok" {
		t.Fatalf("the copy was not verified: %v", run["backup"])
	}
	code, applied := o.apply(run["run_id"].(string))
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}

	// Restart, then read both lanes' ordinary answer.
	upgraded.Close()
	again, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	for _, lane := range []workCaller{{lane: laneParent, incarnation: "p"}, {lane: laneMonitor, incarnation: "m"}} {
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: qualifierCaseTask})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		kept := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
		var statement *workTaskRestriction
		for i, one := range kept {
			if one.SourcePath == qualifierCasePath && one.Source == qualifierCaseSource &&
				one.Action == qualifierCaseAction && one.Restrictions == `["`+qualifierCaseRestriction+`"]` {
				statement = &kept[i]
			}
		}
		if statement == nil {
			t.Fatalf("%s lost the statement entirely: %+v", lane.lane, kept)
		}
		// The repository comes back from the qualifiers of the matching
		// statement — not from a scope, not from another row, not from a count.
		if !jsonFieldEquals(statement.Qualifiers, "repository", qualifierCaseRepository) {
			t.Fatalf("%s did not recover the nested repository: qualifiers=%q", lane.lane, statement.Qualifiers)
		}
		// And it is told apart from the old row's target.
		if statement.Target == qualifierCaseRepository {
			t.Fatalf("%s folded the repository into the target: %+v", lane.lane, statement)
		}
		if statement.Target != qualifierCaseOldTarget {
			t.Fatalf("%s rewrote the target: %+v", lane.lane, statement)
		}
	}
}

// jsonFieldEquals reads one top-level string field out of a qualifiers value
// without trusting the implementation's own output shape.
func jsonFieldEquals(encoded, field, want string) bool {
	needle := `"` + field + `":"` + want + `"`
	for i := 0; i+len(needle) <= len(encoded); i++ {
		if encoded[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

// Agreeing on the eight identity fields is not agreeing in meaning. Each pair
// below differs in exactly one thing the identity does not cover, and in each
// the old row is preserved untouched while the complete statement is recorded
// beside it rather than replacing it.
func TestIdentityAgreementIsNotMeaningAgreement(t *testing.T) {
	ctx := context.Background()
	for _, differs := range []struct {
		name string
		seed func(t *testing.T, s *managerWorkDB, id string)
	}{
		{"a quotation the record does not make", func(t *testing.T, s *managerWorkDB, id string) {
			workExec(t, s, "UPDATE sp_work_task_restriction SET quoted=? WHERE task_id=?",
				"사람이 남긴 다른 문장", id)
		}},
		{"a description pointer", func(t *testing.T, s *managerWorkDB, id string) {
			workExec(t, s, "UPDATE sp_work_task_restriction SET describes_task=? WHERE task_id=?",
				"다른 작업", id)
		}},
		{"an explicit refusal", func(t *testing.T, s *managerWorkDB, id string) {
			workExec(t, s, "UPDATE sp_work_task_restriction SET explicit_denial=1 WHERE task_id=?", id)
		}},
	} {
		t.Run(differs.name, func(t *testing.T) {
			dir := t.TempDir()
			s := seedReleasedQualifierSlot(t, dir)
			differs.seed(t, s, qualifierCaseTask)
			s.Close()
			again, err := newManagerWorkDB(dir, false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer again.Close()
			if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
				t.Fatal(err)
			}
			o := newBookOperator(t, again)
			code, run := o.backup()
			if code != http.StatusOK {
				t.Fatalf("backup = %d %v", code, run)
			}
			if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
				applied["phase"] != workRoundPhaseApplied {
				t.Fatalf("apply = %d %v", code, applied)
			}
			var kept []workTaskRestriction
			workInTx(t, again, func(tx *sql.Tx) error {
				var err error
				kept, err = readTaskRestrictions(ctx, tx, qualifierCaseTask)
				return err
			})
			if len(kept) != 2 {
				t.Fatalf("meanings were merged instead of kept apart: %+v", kept)
			}
			var complete, preserved int
			for _, one := range kept {
				if jsonFieldEquals(one.Qualifiers, "repository", qualifierCaseRepository) {
					complete++
				} else if one.Qualifiers == "{}" {
					preserved++
				}
			}
			if complete != 1 || preserved != 1 {
				t.Fatalf("expected the old row preserved and the complete statement beside it: %+v", kept)
			}
		})
	}
}

// A withdrawn row is not revived and an old limit does not become current: the
// withdrawal is part of the identity, so a withdrawn row never matches a
// statement that does not carry the same withdrawal, and a retry adds nothing.
func TestAWithdrawnRowIsNotRevivedByCompletion(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s := seedReleasedQualifierSlot(t, dir)
	workExec(t, s, "UPDATE sp_work_task_restriction SET withdrawn_at=? WHERE task_id=?",
		"2026-12-09T00:00:00Z", qualifierCaseTask)
	s.Close()
	again, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if _, err := again.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatal(err)
	}
	o := newBookOperator(t, again)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	runID := run["run_id"].(string)
	if code, applied := o.apply(runID); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	// Retrying the same run is the same answer, not a second conversion.
	if code, retried := o.apply(runID); code != http.StatusOK ||
		retried["phase"] != workRoundPhaseApplied {
		t.Fatalf("retry = %d %v", code, retried)
	}
	var kept []workTaskRestriction
	workInTx(t, again, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, qualifierCaseTask)
		return err
	})
	withdrawn, current := 0, 0
	for _, one := range kept {
		if one.WithdrawnAt == "2026-12-09T00:00:00Z" {
			withdrawn++
		} else {
			current++
		}
	}
	if withdrawn != 1 {
		t.Fatalf("the withdrawal was lifted or duplicated: %+v", kept)
	}
	if current > 1 {
		t.Fatalf("a retry produced duplicate current statements: %+v", kept)
	}
}
