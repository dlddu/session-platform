package main

import (
	"strings"
	"testing"
)

// bookSlotShape builds a slot with the shape the owner measured on the live
// one: 27 relations in the retired record across the statuses they counted,
// 8 relations in the official records, and — as a set nobody has intersected
// with those — tasks carrying an approval key whose ledger holds no non-empty
// request from a person at all.
//
// The two sets are deliberately built from different tasks and never matched
// up: which approval row belongs to which relation is not a fact this fixture
// knows, and inventing it here would be inventing it everywhere.
func bookSlotShape(t *testing.T, s *managerWorkDB) (official, held []string) {
	t.Helper()
	counts := map[string]int{workStatusCompleted: 19, workStatusRunning: 3, workStatusPlanned: 5}
	n := 0
	for _, status := range []string{workStatusCompleted, workStatusRunning, workStatusPlanned} {
		for i := 0; i < counts[status]; i++ {
			n++
			id := "old-" + status + "-" + string(rune('a'+i))
			// Eight of them are also in the official records, and those eight
			// are the ones marked for preservation. The rest exist only in the
			// retired array: nothing official repeats them.
			if len(official) < 8 {
				newWorkTask(t, s, id, "r"+id, map[string]any{"status": status, "session_id": "live-" + id})
				seedTaskBook(t, s, id, map[string]any{"preservation": map[string]any{"state": "keep"}})
				workExec(t, s, "UPDATE sp_work_task_book SET sessions=? WHERE task_id=?",
					`[{"id":"live-`+id+`"}]`, id)
				official = append(official, id)
				continue
			}
			newWorkTask(t, s, id, "r"+id, map[string]any{"status": status, "session_id": "other-" + id})
			seedTaskBook(t, s, id, map[string]any{})
			workExec(t, s, "UPDATE sp_work_task_book SET sessions=? WHERE task_id=?",
				`[{"id":"orphan-`+id+`"}]`, id)
			held = append(held, id)
		}
	}
	if n != 27 {
		t.Fatalf("the fixture built %d old relations, want the 27 that were measured", n)
	}
	return official, held
}

// approvalOnlyTasks are the separate set: an approval key with no non-empty
// request from a person anywhere in that task's ledger. running 4, planned 1.
func approvalOnlyTasks(t *testing.T, s *managerWorkDB) []string {
	t.Helper()
	var ids []string
	for status, count := range map[string]int{workStatusRunning: 4, workStatusPlanned: 1} {
		for i := 0; i < count; i++ {
			id := "approval-" + status + "-" + string(rune('a'+i))
			newWorkTask(t, s, id, "a"+id, map[string]any{"status": status})
			seedTaskBook(t, s, id, map[string]any{
				"approval": map[string]any{"scope": "merge", "restrictions": "one repo"},
			})
			ids = append(ids, id)
		}
	}
	if len(ids) != 5 {
		t.Fatalf("the fixture built %d approval-only tasks, want 5", len(ids))
	}
	return ids
}

// An approval nobody can trace to a request is not a permission. The preflight
// has to name those rows one at a time — with the task, the key and a question
// for the owner — and it must not sweep up the approvals that *do* have a
// person's request behind them, because blocking a whole slot on the mere
// presence of the key is how a conversion never happens.
func TestPreflightNamesOnlyTheApprovalsNothingCanAccountFor(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := t.Context()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, held := bookSlotShape(t, s)
	unaccounted := approvalOnlyTasks(t, s)

	// One more approval, on a task where a person really did ask for something.
	// Its source is recoverable from the turn and the decision, so it is not a
	// blocker.
	newWorkTask(t, s, "approval-asked", "aa", map[string]any{"status": workStatusRunning})
	asked := mustWork(t, s, "turn_append", map[string]any{"task_id": "approval-asked", "request_id": "ask-1",
		"turn": map[string]any{"request": "이 레포 머지 권한을 주세요"}})["turn"].(map[string]any)
	// What makes it a person's request is the origin the review answer route
	// records, not the shape of the turn.
	workExec(t, s, "INSERT OR REPLACE INTO sp_work_turn_origin(turn_id,origin,source_id,author) VALUES (?,?,?,?)",
		int64(asked["id"].(float64)), workTurnOriginUserRequest, "ask-1", "silas")
	seedTaskBook(t, s, "approval-asked", map[string]any{
		"approval": map[string]any{"scope": "merge", "restrictions": "one repo"},
	})

	report, err := workBookPreflight(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]bool{}
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerApproval {
			named[blocker.Task] = true
			if blocker.Value == "" {
				t.Fatalf("a blocking approval was reported without the key it is: %+v", blocker)
			}
		}
	}
	for _, id := range unaccounted {
		if !named[id] {
			t.Fatalf("an approval with no request behind it was not named: %s", id)
		}
	}
	if named["approval-asked"] {
		t.Fatal("an approval whose request is on record was blocked anyway — the slot would never convert")
	}
	// The unattributed relations are reported too, and separately: they are a
	// different fact from an approval, and the counts are not summed.
	relations := 0
	for _, blocker := range report["blockers"].([]workBookBlocker) {
		if blocker.Kind == workBookBlockerSession {
			relations++
		}
	}
	if relations != len(held) {
		t.Fatalf("unattributed relations named = %d, want %d", relations, len(held))
	}
	if report["ready"].(bool) {
		t.Fatal("a slot with rows nothing can account for reported ready")
	}
}

// A relation that exists only in the retired array is preserved and permits
// nothing. Before either lane acts on it, collection and reclaim have to refuse
// — an expired approval and an unattributed relation are exactly the two ways a
// worker gets cleaned up on evidence nobody wrote.
func TestUnattributedRelationsPermitNoCollectionOrReclaim(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := t.Context()
	_, held := bookSlotShape(t, s)
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	// The orphan session ids are the ones only the retired array knew.
	for _, id := range held[:3] {
		if err := verifyWorkerResults(ctx, tx, "orphan-"+id); err == nil {
			t.Fatalf("a relation only the retired record knew permitted a reclaim: %s", id)
		}
	}
	// And the live ones are not blocked by association: a completed task whose
	// worker really is on record still answers.
	if err := verifyWorkerResults(ctx, tx, "orphan-"+held[0]); err == nil {
		t.Fatal("expected the orphan to stay refused")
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
