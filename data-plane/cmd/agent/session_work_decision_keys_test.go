package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// The expected decisions, fixed here rather than read back from the carry or
// from the database. Every sentence, repository and target below is invented
// for this fixture.
var (
	// Eight explicit exclusion sentences at the top level. Five of them are
	// also written into the task body; the other three exist only here.
	decisionExcludes = []string{
		"초판 표지 사진은 내보내지 않는다.",
		"색인 교정본은 외부 전시에 쓰지 않는다.",
		"접지 견본은 재인쇄하지 않는다.",
		"표본 번호는 공개 목록에 넣지 않는다.",
		"촬영 원본은 압축본으로 대체하지 않는다.",
		"제본 시편은 분해하지 않는다.",
		"가제본은 배포하지 않는다.",
		"보존 상자는 반출하지 않는다.",
	}
	decisionInBody = decisionExcludes[:5]
	// Two constraints and one publication scope, present in neither the typed
	// rows nor the task body.
	decisionConstraints = []string{
		"열람은 북관 안에서만 한다.",
		"복제는 한 부로 제한한다.",
	}
	decisionPublicationScope = "가상 도록 북관 전시 안내"
	decisionTopRepo          = "가상 전시관 본관"
	decisionRepositories     = []string{
		"가상 전시관 북관", "가상 전시관 남관", "가상 전시관 동관", "가상 전시관 서관",
	}
	decisionMergeExclude  = "병합 전 교정본은 합치지 않는다."
	decisionAnotherAction = "공개"
	decisionAnotherLimit  = "공개 전 열람 기록을 남긴다."
)

// decisionRecord is the synthetic legacy record: decisions written under keys
// the limit list did not accept, plus the repo narrowing and two sibling
// actions that must not be mixed.
func decisionRecord() map[string]any {
	excludes := make([]any, len(decisionExcludes))
	for i, one := range decisionExcludes {
		excludes[i] = one
	}
	constraints := make([]any, len(decisionConstraints))
	for i, one := range decisionConstraints {
		constraints[i] = one
	}
	repositories := make([]any, len(decisionRepositories))
	for i, one := range decisionRepositories {
		repositories[i] = map[string]any{"repo": one}
	}
	return map[string]any{"approval": map[string]any{
		"scope":             "표본 분류",
		"target":            "합성 전시물 본관",
		"source":            "합성 출처",
		"excludes":          excludes,
		"constraints":       constraints,
		"publication_scope": decisionPublicationScope,
		"repo":              decisionTopRepo,
		"repositories":      repositories,
		"merge": map[string]any{
			"excludes": []any{decisionMergeExclude},
			"repo":     "가상 전시관 병합관",
		},
		decisionAnotherAction: map[string]any{
			"exclude": []any{decisionAnotherLimit},
		},
		// Previous boundaries, one per status the comparison names.
		"prior_limits":                     []any{"이전에는 북관 밖 열람도 허용했다."},
		"scope_before_boundary_correction": []any{"정정 전에는 남관까지 포함했다."},
		"scope_before_proposal_gate":       []any{"관문 전에는 제안 없이 공개했다."},
	}}
}

// seedDecisionSlot writes the record and, as the combined case requires, an old
// typed row in the released table shape so the qualifiers column arrives by
// upgrade with its default.
func seedDecisionSlot(t *testing.T, dir, id string) *managerWorkDB {
	t.Helper()
	s := aSlotOnDisk(t, dir)
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning,
		// Five of the eight exclusions also appear in the body. The body is not
		// where a decision is read from, and it must not change the count.
		"description": "무엇을: 합성 도록 점검\n\n" + joinLines(decisionInBody)})
	seedTaskBook(t, s, id, map[string]any{})
	encoded, err := json.Marshal(decisionRecord())
	if err != nil {
		t.Fatal(err)
	}
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		string(encoded), id)
	workExec(t, s, "DROP TABLE IF EXISTS sp_work_task_restriction")
	workExec(t, s, workRestrictionDDLAsReleased)
	// An independently recorded row of its own, so the combined upgrade case is
	// exercised without this fixture itself duplicating one of the eight.
	workExec(t, s, `INSERT INTO sp_work_task_restriction
	 (task_id,seq,action,target,restrictions,source,recorded_at,source_path,applies_to,explicit_denial)
	 VALUES (?,1,'표본 분류','합성 전시물 구행',?,'typed-source','2026-12-01T00:00:00Z',
	         'recorded/typed-source','',0)`,
		id, `["구행만 가진 별개의 제한."]`)
	if workColumnIsThere(t, s, "sp_work_task_restriction", "qualifiers") {
		t.Fatal("the fixture did not reproduce the released shape")
	}
	return s
}

func joinLines(lines []string) string {
	out := ""
	for _, one := range lines {
		out += one + "\n"
	}
	return out
}

// Every explicit decision written outside the limit list reaches the ordinary
// read, attributed once each to its own action, target and source — and a
// scope stays a scope rather than becoming a fresh permission or a blanket
// prohibition.
func TestDecisionsOutsideTheLimitListReachTheOrdinaryRead(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	const id = "dk-record"
	s := seedDecisionSlot(t, dir, id)

	// Upgrade, verified backup, one apply, restart.
	s.Close()
	upgraded, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upgraded.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
		t.Fatalf("the upgrade failed: %v", err)
	}
	if got := workRow(t, upgraded,
		"SELECT qualifiers AS q FROM sp_work_task_restriction WHERE task_id=? AND seq=1",
		id)["q"]; got != "{}" {
		t.Fatalf("the upgraded row's qualifiers = %v, want the column default", got)
	}
	o := newBookOperator(t, upgraded)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	if backup, ok := run["backup"].(map[string]any); !ok || backup["integrity_check"] != "ok" {
		t.Fatalf("the copy was not verified: %v", run["backup"])
	}
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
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
		answer, err := again.work(ctx, lane, "task_get", workArgs{ID: id})
		if err != nil {
			t.Fatalf("%s task_get: %v", lane.lane, err)
		}
		kept := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
		byPath := map[string][]workTaskRestriction{}
		for _, one := range kept {
			byPath[one.SourcePath] = append(byPath[one.SourcePath], one)
		}

		// (1) Eight exclusions, each once, on this record's own action/target/
		// source — including the three that are nowhere in the body, and no
		// extra copy for the five that are.
		seen := map[string]int{}
		for _, one := range byPath["approval.excludes"] {
			if one.StatementKind != workStatementLimit {
				t.Fatalf("%s an exclusion is not a limit: %+v", lane.lane, one)
			}
			if one.Action != "표본 분류" || one.Target != "합성 전시물 본관" || one.Source != "합성 출처" {
				t.Fatalf("%s an exclusion lost its attribution: %+v", lane.lane, one)
			}
			var listed []string
			if err := json.Unmarshal([]byte(one.Restrictions), &listed); err != nil {
				t.Fatalf("%s exclusions are not a list: %q", lane.lane, one.Restrictions)
			}
			for _, sentence := range listed {
				seen[sentence]++
			}
		}
		for _, sentence := range decisionExcludes {
			if seen[sentence] != 1 {
				t.Fatalf("%s exclusion %q appears %d time(s), want exactly once", lane.lane, sentence, seen[sentence])
			}
		}
		if len(seen) != len(decisionExcludes) {
			t.Fatalf("%s carried %d distinct exclusions, want %d", lane.lane, len(seen), len(decisionExcludes))
		}

		// (2) Two constraints as limits, one publication scope as a scope.
		constraints := byPath["approval.constraints"]
		if len(constraints) != 1 || constraints[0].StatementKind != workStatementLimit {
			t.Fatalf("%s constraints = %+v", lane.lane, constraints)
		}
		var statedConstraints []string
		if err := json.Unmarshal([]byte(constraints[0].Restrictions), &statedConstraints); err != nil {
			t.Fatal(err)
		}
		if len(statedConstraints) != len(decisionConstraints) {
			t.Fatalf("%s carried %d constraints, want %d", lane.lane, len(statedConstraints), len(decisionConstraints))
		}
		publication := byPath["approval.publication_scope"]
		if len(publication) != 1 || publication[0].StatementKind != workStatementScope {
			t.Fatalf("%s publication scope is not a scope: %+v", lane.lane, publication)
		}
		if publication[0].ExplicitDenial {
			t.Fatalf("%s a scope became a prohibition: %+v", lane.lane, publication[0])
		}

		// (3) The repo narrowing applies to this record's statements, keeps the
		// plural entries, and the nested merge qualifier is not lost.
		for _, path := range []string{"approval.excludes", "approval.constraints", "approval.publication_scope"} {
			for _, one := range byPath[path] {
				if !jsonFieldEquals(one.Qualifiers, "repo", decisionTopRepo) {
					t.Fatalf("%s %s lost the record's repo: %q", lane.lane, path, one.Qualifiers)
				}
				for _, repo := range decisionRepositories {
					if !containsString([]string{one.Qualifiers}, one.Qualifiers) ||
						!jsonListContains(one.Qualifiers, "repositories", repo) {
						t.Fatalf("%s %s lost repository %q: %q", lane.lane, path, repo, one.Qualifiers)
					}
				}
			}
		}
		merge := byPath["approval.merge.excludes"]
		if len(merge) != 1 {
			t.Fatalf("%s merge.excludes = %+v", lane.lane, merge)
		}
		if !jsonFieldEquals(merge[0].Qualifiers, "repo", "가상 전시관 병합관") {
			t.Fatalf("%s merge lost its own nested repo: %q", lane.lane, merge[0].Qualifiers)
		}
		if merge[0].Action != "merge" || merge[0].AppliesTo != "merge" {
			t.Fatalf("%s merge.excludes is not attributed to merge: %+v", lane.lane, merge[0])
		}
		// (4) The sibling action's exclude is its own and is not mixed in.
		sibling := byPath["approval."+decisionAnotherAction+".exclude"]
		if len(sibling) != 1 || sibling[0].Action != decisionAnotherAction {
			t.Fatalf("%s the sibling action's limit is missing or misattributed: %+v", lane.lane, sibling)
		}
		if sibling[0].Restrictions != `["`+decisionAnotherLimit+`"]` {
			t.Fatalf("%s the sibling limit changed: %+v", lane.lane, sibling[0])
		}
		for _, one := range merge {
			if one.Restrictions != `["`+decisionMergeExclude+`"]` {
				t.Fatalf("%s merge and the sibling were mixed: %+v", lane.lane, one)
			}
		}

		// (5) The three previous boundaries are history, never current.
		for _, path := range []string{
			"approval.prior_limits",
			"approval.scope_before_boundary_correction",
			"approval.scope_before_proposal_gate",
		} {
			rows := byPath[path]
			if len(rows) != 1 {
				t.Fatalf("%s %s = %+v", lane.lane, path, rows)
			}
			if !rows[0].Superseded {
				t.Fatalf("%s %s reads as a current allowance: %+v", lane.lane, path, rows[0])
			}
			if rows[0].Supersedes == "" {
				t.Fatalf("%s %s lost what replaced it: %+v", lane.lane, path, rows[0])
			}
			if rows[0].WithdrawnAt != "" {
				t.Fatalf("%s %s invented a withdrawal time: %+v", lane.lane, path, rows[0])
			}
		}
	}
}

// jsonListContains reads one string out of a named list inside a qualifiers
// value, without trusting the implementation's own formatting beyond JSON.
func jsonListContains(encoded, field, want string) bool {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(encoded), &decoded); err != nil {
		return false
	}
	listed, isList := decoded[field].([]any)
	if !isList {
		return false
	}
	for _, item := range listed {
		if text, isText := item.(string); isText && text == want {
			return true
		}
	}
	return false
}

// A past, wider boundary does not make a present act possible, and an unknown
// key does not refuse the whole conversion. The control carries an unrelated
// key, an unrelated target and a valid current limit at once.
func TestAPastBoundaryGrantsNothingAndOneUnknownKeyDoesNotRefuseEverything(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	const id = "dk-control"
	s := aSlotOnDisk(t, dir)
	newWorkTask(t, s, id, "seed-"+id, map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, id, map[string]any{})
	workExec(t, s, "UPDATE sp_work_task_book SET sessions='[]', details=? WHERE task_id=?",
		`{"approval":{"scope":"공개","target":"합성 전시물 대조","source":"합성 출처",`+
			`"constraints":["현재는 북관 안에서만 공개한다."],`+
			`"scope_before_proposal_gate":["관문 전에는 어디서나 공개했다."],`+
			`"전시_배치_메모":"이 이미지가 자리를 모르는 메모."}}`, id)
	o := newBookOperator(t, s)
	code, run := o.backup()
	if code != http.StatusOK {
		t.Fatalf("backup = %d %v", code, run)
	}
	code, applied := o.apply(run["run_id"].(string))
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("one unknown key refused the whole conversion: %d %v", code, applied)
	}
	var kept []workTaskRestriction
	workInTx(t, s, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, id)
		return err
	})
	current, past := 0, 0
	for _, one := range kept {
		if one.Superseded {
			past++
			continue
		}
		current++
		if one.SourcePath != "approval.constraints" {
			t.Fatalf("an unexpected statement reads as current: %+v", one)
		}
	}
	if current != 1 || past != 1 {
		t.Fatalf("expected one current limit and one past boundary: %+v", kept)
	}
	// The unknown memo is not transcribed into any statement.
	for _, one := range kept {
		if one.Restrictions != "" && jsonListContainsAny(one.Restrictions, "메모") {
			t.Fatalf("an arbitrary memo was transcribed: %+v", one)
		}
	}
}

func jsonListContainsAny(encoded, needle string) bool {
	var listed []string
	if err := json.Unmarshal([]byte(encoded), &listed); err != nil {
		return false
	}
	for _, one := range listed {
		if fmt.Sprintf("%s", one) != "" && containsSubstring(one, needle) {
			return true
		}
	}
	return false
}
