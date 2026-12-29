package main

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
)

// bookSlotShape builds a slot with the shape the owner measured: all 27
// relations are book-only — no official record repeats any of them — of which
// 19 are on terminal tasks and 8 on active ones (running 3, planned 5). All 8
// active ones carry a retention mark, and only 3 of those 8 carry the old
// seq/end_seq pair.
//
// None of that is a determination. A retention mark is not an official receipt,
// an old seq/end_seq is not proof a result was collected or is still
// outstanding, and being terminal is not a reason to discard anything. The
// fixture records the shape and leaves the judgement to the checks.
//
// Identifiers here are synthetic. The live slot's are not in this repository.
// workInTx runs one read or write against the slot and closes the transaction
// before returning. The handle allows a single connection, so a test that holds
// a transaction open while calling a product path deadlocks against itself.
func workInTx(t *testing.T, s *managerWorkDB, body func(tx *sql.Tx) error) {
	t.Helper()
	ctx := t.Context()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := body(tx); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// carryOneSlot is the migration step these tests exercise, run and closed.
func carryOneSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	ctx := t.Context()
	workInTx(t, s, func(tx *sql.Tx) error {
		if err := carryTaskRestrictions(ctx, tx); err != nil {
			return err
		}
		return carryPreservedRecords(ctx, tx)
	})
}

func bookSlotShape(t *testing.T, s *managerWorkDB) (active, terminal []string) {
	t.Helper()
	counts := []struct {
		status string
		n      int
	}{{workStatusCompleted, 19}, {workStatusRunning, 3}, {workStatusPlanned, 5}}
	withCursor := 0
	for _, c := range counts {
		for i := 0; i < c.n; i++ {
			id := "old-" + c.status + "-" + string(rune('a'+i))
			newWorkTask(t, s, id, "r"+id, map[string]any{"status": c.status, "session_id": "worker-" + id})
			details := map[string]any{}
			relation := map[string]any{"id": "book-only-" + id}
			if c.status != workStatusCompleted {
				// Every active one is marked for retention; three of them also
				// carry the cursor pair an older skill kept.
				details["preservation"] = map[string]any{"state": "keep"}
				if withCursor < 3 {
					relation["seq"] = 11
					relation["end_seq"] = 42
					withCursor++
				}
				active = append(active, id)
			} else {
				terminal = append(terminal, id)
			}
			seedTaskBook(t, s, id, details)
			encoded, err := json.Marshal([]any{relation})
			if err != nil {
				t.Fatal(err)
			}
			workExec(t, s, "UPDATE sp_work_task_book SET sessions=? WHERE task_id=?", string(encoded), id)
		}
	}
	if len(active) != 8 || len(terminal) != 19 || withCursor != 3 {
		t.Fatalf("fixture = %d active, %d terminal, %d with cursors; want 8, 19, 3",
			len(active), len(terminal), withCursor)
	}
	return active, terminal
}

// approvalShapes are the five approval statements the owner measured on tasks
// whose ledger holds no request at all: three that state a scope with an
// explicit list of restrictions, one that states a scope with its source and
// the words it came from, and one that states a scope and points at the task's
// own description.
//
// The intersection with the 27 relations was never measured, so these are
// separate tasks and no check here reads one as evidence about the other.
func approvalShapes(t *testing.T, s *managerWorkDB) []string {
	t.Helper()
	shapes := []map[string]any{
		{"scope": "merge", "restrictions": []any{"한 레포", "이 작업 동안만"}},
		{"scope": "deploy", "restrictions": []any{"staging 만"}},
		{"scope": "tool_call", "restrictions": []any{"읽기 전용"}},
		{"scope": "merge", "source": "review_answer", "user_text": "이대로 올려 주세요"},
		{"scope": "delete", "description_ref": true},
	}
	statuses := []string{workStatusRunning, workStatusRunning, workStatusRunning, workStatusRunning, workStatusPlanned}
	var ids []string
	for i, shape := range shapes {
		id := "approval-" + string(rune('a'+i))
		newWorkTask(t, s, id, "a"+id, map[string]any{"status": statuses[i]})
		seedTaskBook(t, s, id, map[string]any{"approval": shape})
		ids = append(ids, id)
	}
	return ids
}

// Every one of the five measured approval shapes is preserved as a restriction
// that grants nothing, and none of them holds the slot. That is the whole point
// of (c): the limit and its provenance survive, no right is widened, and the
// conversion can still happen.
func TestEveryMeasuredApprovalShapeIsPreservedAsALimit(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := t.Context()
	ids := approvalShapes(t, s)
	carryOneSlot(t, s)
	kept := map[string][]workTaskRestriction{}
	workInTx(t, s, func(tx *sql.Tx) error {
		for _, id := range ids {
			one, err := readTaskRestrictions(ctx, tx, id)
			if err != nil {
				return err
			}
			kept[id] = one
		}
		return nil
	})
	for _, id := range ids {
		if len(kept[id]) != 1 {
			t.Fatalf("%s preserved %d restrictions, want 1", id, len(kept[id]))
		}
		if kept[id][0].Action == "" {
			t.Fatalf("%s lost the action it restricted: %+v", id, kept[id][0])
		}
	}
	// The explicit list is kept as the list it was, not flattened to prose.
	first := kept[ids[0]]
	if !strings.Contains(first[0].Restrictions, "한 레포") || !strings.Contains(first[0].Restrictions, "이 작업 동안만") {
		t.Fatalf("the explicit restrictions were not preserved: %+v", first[0])
	}
	// The quoted statement keeps both its words and where they came from.
	quoted := kept[ids[3]]
	if quoted[0].Quoted != "이대로 올려 주세요" || quoted[0].Source != "review_answer" {
		t.Fatalf("the quoted provenance was not preserved: %+v", quoted[0])
	}
	// The one that pointed at the task's description keeps the pointer and not
	// a copy: the description is the task's, and stays there.
	pointed := kept[ids[4]]
	if pointed[0].DescribesTask != ids[4] {
		t.Fatalf("the description pointer was not preserved: %+v", pointed[0])
	}
	body := mustWork(t, s, "task_get", map[string]any{"id": ids[4]})["task"].(map[string]any)["description"]
	if strings.Contains(pointed[0].Restrictions, body.(string)) || pointed[0].Quoted == body {
		t.Fatalf("the task's own description was copied into the restriction: %+v", pointed[0])
	}
}

// A preserved restriction is not a permission, and nothing may read it as one.
// The three acts that could be widened by mistaking it for one — collecting a
// worker's result, reclaiming its pod, and settling a review — all still demand
// their own official evidence with a restriction sitting right there.
func TestAPreservedRestrictionGrantsNothing(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := t.Context()
	ids := approvalShapes(t, s)
	carryOneSlot(t, s)
	// A merge approval on record does not make the worker collectable.
	workInTx(t, s, func(tx *sql.Tx) error {
		if err := verifyWorkerResults(ctx, tx, "worker-"+ids[0]); err == nil {
			t.Fatal("a preserved approval let a worker be reclaimed")
		}
		return nil
	})
	// And the task is still only settled through the review route: a status
	// write to completed still needs the completion verdict nobody recorded.
	if code := func() string {
		_, code := workCall(t, s, "task_put", map[string]any{
			"id": ids[0], "request_id": "widen-1", "expected_version": taskVersionOf(t, s, ids[0]),
			"task": map[string]any{
				"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
				"completion_criteria": "PR 이 머지되면 끝", "status": workStatusCompleted,
			},
		})
		return code
	}(); code == "" {
		t.Fatal("a preserved approval completed a task with no verdict on record")
	}
}

// A statement whose action, target, source or withdrawal differs is a different
// claim, and each is carried as its own row with its own path — none of them is
// folded into another, and none is read off some other statement beside it.
func TestADifferentStatementIsNotTheSameStatement(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := t.Context()
	unmigratedSlot(t, s)
	newWorkTask(t, s, "many", "n1", map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, "many", map[string]any{
		"approval": map[string]any{
			"scope": "merge", "target": "repo-a", "source": "review_answer",
			"restrictions": []any{"한 레포"},
			"deploy": map[string]any{
				"restrictions": []any{"staging 만"}, "target": "repo-b",
				"source": "somewhere_else", "withdrawn_at": "2026-12-01T00:00:00Z",
			},
		},
	})
	carryOneSlot(t, s)
	var kept []workTaskRestriction
	workInTx(t, s, func(tx *sql.Tx) error {
		var err error
		kept, err = readTaskRestrictions(ctx, tx, "many")
		return err
	})
	if len(kept) != 2 {
		t.Fatalf("two differing statements carried as %d rows: %+v", len(kept), kept)
	}
	byPath := map[string]workTaskRestriction{}
	for _, one := range kept {
		byPath[one.SourcePath] = one
	}
	top, nested := byPath["approval.restrictions"], byPath["approval.deploy.restrictions"]
	if top.Action != "merge" || top.Target != "repo-a" || top.Source != "review_answer" ||
		!strings.Contains(top.Restrictions, "한 레포") || top.WithdrawnAt != "" {
		t.Fatalf("the top-level statement was not carried as itself: %+v", top)
	}
	// The nested one keeps its own action, its own narrower target and source,
	// and its own withdrawal — not the record's.
	if nested.Action != "deploy" || nested.Target != "repo-b" || nested.Source != "somewhere_else" ||
		!strings.Contains(nested.Restrictions, "staging 만") ||
		nested.WithdrawnAt != "2026-12-01T00:00:00Z" {
		t.Fatalf("the nested statement was folded into the record's own: %+v", nested)
	}
	if nested.AppliesTo != "deploy" {
		t.Fatalf("the nested statement lost what it was written under: %+v", nested)
	}
}

// The shapes #242 measured, each carried as what it says — this is the
// regression for the loss that fixture found, where every nested shape came
// across as the string "[]" while the row still looked preserved.
func TestEveryNestedApprovalShapeKeepsItsLimits(t *testing.T) {
	s := aSlotOnDisk(t, t.TempDir())
	ctx := t.Context()
	cases := []struct {
		id       string
		approval map[string]any
		path     string
		action   string
		contains string
		denial   bool
		applies  string
	}{
		{id: "nested-action", path: "approval.merge.restrictions", action: "merge", contains: "한 레포", applies: "merge",
			approval: map[string]any{"merge": map[string]any{"restrictions": []any{"한 레포"}}}},
		{id: "current-exclusions", path: "approval.current.exclusions", action: "current", contains: "운영 반영 제외", applies: "current",
			approval: map[string]any{"current": map[string]any{"exclusions": []any{"운영 반영 제외"}}}},
		{id: "scope-excluded", path: "approval.deployment.excluded", action: "deployment", contains: "prod", applies: "deployment",
			approval: map[string]any{"deployment": map[string]any{"excluded": []any{"prod"}}}},
		{id: "singular", path: "approval.restriction", action: "merge", contains: "이 작업 동안만",
			approval: map[string]any{"scope": "merge", "restriction": "이 작업 동안만"}},
		{id: "denied-merge", path: "approval.merge", action: "merge", denial: true,
			approval: map[string]any{"merge": false}},
		{id: "denied-deployment", path: "approval.deployment", action: "deployment", denial: true,
			approval: map[string]any{"deployment": false}},
	}
	for _, c := range cases {
		newWorkTask(t, s, c.id, "seed-"+c.id, map[string]any{"status": workStatusRunning})
		seedTaskBook(t, s, c.id, map[string]any{"approval": c.approval})
	}
	newWorkTask(t, s, "no-approval", "seed-none", map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, "no-approval", map[string]any{"preservation": map[string]any{"state": "keep"}})
	carryOneSlot(t, s)

	for _, c := range cases {
		var kept []workTaskRestriction
		workInTx(t, s, func(tx *sql.Tx) error {
			var err error
			kept, err = readTaskRestrictions(ctx, tx, c.id)
			return err
		})
		if len(kept) != 1 {
			t.Fatalf("%s carried %d rows: %+v", c.id, len(kept), kept)
		}
		one := kept[0]
		if one.SourcePath != c.path {
			t.Fatalf("%s lost where it was written: %q, want %q", c.id, one.SourcePath, c.path)
		}
		if one.Action != c.action {
			t.Fatalf("%s lost its action: %q, want %q", c.id, one.Action, c.action)
		}
		if one.AppliesTo != c.applies {
			t.Fatalf("%s applies_to = %q, want %q", c.id, one.AppliesTo, c.applies)
		}
		if c.denial {
			// An explicit false is a refusal on record, told apart from an
			// absence — which carries no row at all.
			if !one.ExplicitDenial || one.Restrictions != "[]" {
				t.Fatalf("%s did not carry as an explicit refusal: %+v", c.id, one)
			}
			continue
		}
		if one.ExplicitDenial {
			t.Fatalf("%s carried as a refusal when it stated limits: %+v", c.id, one)
		}
		if one.Restrictions == "[]" || !strings.Contains(one.Restrictions, c.contains) {
			t.Fatalf("%s lost its limits: %q, want it to contain %q", c.id, one.Restrictions, c.contains)
		}
	}

	// After a restart, both lanes answer the same six through the ordinary read.
	dir := slotDirOf(s)
	s.Close()
	again, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	parent, monitor := workCaller{lane: laneParent, incarnation: "p"}, workCaller{lane: laneMonitor, incarnation: "m"}
	for lane, caller := range map[string]workCaller{"parent": parent, "monitor": monitor} {
		for _, c := range cases {
			answer, err := again.work(ctx, caller, "task_get", workArgs{ID: c.id})
			if err != nil {
				t.Fatalf("%s lane task_get(%s) after a restart: %v", lane, c.id, err)
			}
			rows, _ := answer.(map[string]any)["restrictions"].([]workTaskRestriction)
			if len(rows) != 1 || rows[0].SourcePath != c.path {
				t.Fatalf("%s lane lost %s after a restart: %+v", lane, c.id, rows)
			}
			if rows[0].ExplicitDenial != c.denial {
				t.Fatalf("%s lane changed %s's refusal state after a restart: %+v", lane, c.id, rows[0])
			}
		}
		// Absence still reads as absence on both lanes.
		answer, err := again.work(ctx, caller, "task_get", workArgs{ID: "no-approval"})
		if err != nil {
			t.Fatalf("%s lane task_get(no-approval): %v", lane, err)
		}
		if rows, stated := answer.(map[string]any)["restrictions"]; stated {
			t.Fatalf("%s lane invented a restriction for a task with none: %v", lane, rows)
		}
	}

	// An absent approval key carries nothing at all — absence and an explicit
	// false must not read the same.
	var none []workTaskRestriction
	workInTx(t, again, func(tx *sql.Tx) error {
		var err error
		none, err = readTaskRestrictions(ctx, tx, "no-approval")
		return err
	})
	if len(none) != 0 {
		t.Fatalf("a task with no approval carried %d rows: %+v", len(none), none)
	}
}

// The preflight names a row only when nothing can account for it, and the
// carry is what accounts for the approvals. Before it runs every statement is
// in front of a person; after it runs the limits are preserved and the slot can
// convert — which is the difference between a conversion that happens and one
// that is blocked forever on the presence of a key.
func TestPreflightBlocksBeforeTheCarryAndClearsAfterIt(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	ctx := t.Context()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = bookSlotShape(t, s)
	stated := approvalShapes(t, s)

	before, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	blocked := map[string]bool{}
	for _, blocker := range before["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerApproval {
			blocked[blocker.Task] = true
			if blocker.Value == "" || blocker.Grounds == "" || blocker.Question == "" {
				t.Fatalf("a blocking statement was reported with nothing to act on: %+v", blocker)
			}
		}
	}
	for _, id := range stated {
		if !blocked[id] {
			t.Fatalf("an unaccounted statement was not named before the carry: %s", id)
		}
	}

	carryOneSlot(t, s)

	after, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	for _, blocker := range after["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerApproval {
			t.Fatalf("a preserved statement is still blocking the slot: %+v", blocker)
		}
	}
	// Every one of the 27 relations is book-only, so every one is still
	// reported — and reported separately from the approvals, never summed with
	// them, because the two sets were never measured against each other.
	relations := 0
	for _, blocker := range after["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerSession {
			relations++
		}
	}
	if relations != 27 {
		t.Fatalf("book-only relations named = %d, want all 27", relations)
	}
}

// A book-only relation is preserved and permits nothing — not collection, not
// reclaim, not deletion — whether its task is active or terminal, whether it
// carries a retention mark, and whether it carries the old cursor pair. None of
// those three is an official receipt, and being terminal is not a reason to
// discard the relation either.
func TestBookOnlyRelationsPermitNothingWhateverTheyAreMarkedWith(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	ctx := t.Context()
	active, terminal := bookSlotShape(t, s)
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	workInTx(t, s, func(tx *sql.Tx) error {
		for _, id := range append(append([]string{}, active...), terminal...) {
			if err := verifyWorkerResults(ctx, tx, "book-only-"+id); err == nil {
				t.Fatalf("a book-only relation permitted a reclaim: %s", id)
			}
		}
		return nil
	})
	// The preflight names every one of them so the owner can see them, and
	// names the task each belongs to: one session can be tied to more than one
	// task, so the pair is the fact, not the session alone.
	report, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	pairs := map[string]bool{}
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerSession {
			if blocker.Task == "" || blocker.Value == "" {
				t.Fatalf("a relation was reported without both halves of the pair: %+v", blocker)
			}
			pairs[blocker.Task+"/"+blocker.Value] = true
		}
	}
	if len(pairs) != 27 {
		t.Fatalf("distinct (task, session) pairs named = %d, want 27", len(pairs))
	}
}

// The upgrade carries an open decision across. A slot that had somebody waiting
// must still read as waiting afterwards, or the first status write walks past
// their question.
func TestUpgradeCarriesTheOpenDecisionAndItsSettlements(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "carried", "c1", map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, "carried", map[string]any{
		"review": map[string]any{
			"target": "dlddu/session-platform", "scope": "contents:read", "route": "소유자가 범위를 더한다",
			"question": "읽기 권한을 더해 주시겠습니까?", "basis": "403 으로 거절됐다",
			"turn_id": 2, "opened_at": "2026-12-01T00:00:00Z", "applied": false,
		},
		"review_history": []any{
			map[string]any{
				"closed_at": "2026-11-30T00:00:00Z", "to_status": workStatusRunning,
				"from_status": workStatusPlanned, "evidence": "권한이 붙었다",
				"review": map[string]any{"target": "앞선 결정", "scope": "s", "route": "r",
					"question": "q", "basis": "b", "turn_id": 1, "opened_at": "2026-11-29T00:00:00Z"},
			},
		},
	})
	ctx := t.Context()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := carryReviewSubjects(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	details := reviewDetailsOf(t, s, "carried")
	open, waiting := details[workReviewKey].(map[string]any)
	if !waiting {
		t.Fatalf("the carried slot no longer reads as waiting on anybody: %v", details)
	}
	if open["target"] != "dlddu/session-platform" || open["question"] != "읽기 권한을 더해 주시겠습니까?" {
		t.Fatalf("the carried decision lost what it was about: %v", open)
	}
	history := details[workReviewHistoryKey].([]any)
	if len(history) != 1 {
		t.Fatalf("settlements carried = %v", history)
	}
	settled := history[0].(map[string]any)
	if settled["to_status"] != workStatusRunning || settled["evidence"] != "권한이 붙었다" {
		t.Fatalf("the carried settlement lost its facts: %v", settled)
	}
	if named := settled["review"].(map[string]any)["target"]; named != "앞선 결정" {
		t.Fatalf("the settlement lost the decision it closed: %v", settled)
	}
	// Running it again carries nothing twice.
	tx, err = db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := carryReviewSubjects(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if again := reviewDetailsOf(t, s, "carried")[workReviewHistoryKey].([]any); len(again) != 1 {
		t.Fatalf("a second carry doubled the settlements: %v", again)
	}
}

// The carried decision is not a copy of whatever else was in the record. A key
// that is not one of the facts a decision states does not come across, because
// the thing being retired is a column that means "whatever the writer put
// there".
func TestUpgradeCarriesTheFactsAndNotTheBlob(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "mixed", "m1", map[string]any{"status": workStatusRunning})
	seedTaskBook(t, s, "mixed", map[string]any{
		"review": map[string]any{
			"target": "t", "scope": "s", "route": "r", "question": "q", "basis": "b",
			"turn_id": 3, "opened_at": "2026-12-01T00:00:00Z", "applied": false,
			"private_note": "이건 결정이 아니다",
		},
		"technical_wait": map[string]any{"owner": "ci"},
		"approval":       map[string]any{"scope": "merge"},
	})
	ctx := t.Context()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := carryReviewSubjects(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	columns := workRows(t, s, "SELECT * FROM sp_work_review_subject WHERE task_id=?", "mixed")
	if len(columns) != 1 {
		t.Fatalf("carried rows = %v", columns)
	}
	for name, value := range columns[0] {
		if strings.Contains(name, "note") || strings.Contains(name, "approval") || strings.Contains(name, "wait") {
			t.Fatalf("a key that is not a decision came across as %s=%v", name, value)
		}
	}
	for _, text := range columns[0] {
		if got, ok := text.(string); ok && strings.Contains(got, "이건 결정이 아니다") {
			t.Fatalf("the blob came across inside a column: %v", columns[0])
		}
	}
}
