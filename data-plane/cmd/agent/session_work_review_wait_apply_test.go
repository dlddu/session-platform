package main

import (
	"strings"
	"testing"
)

// reviewWaitFixture seeds a task in the state the ten are actually in — at
// `review`, with a turn that asks nothing — and swaps the shipped allowlist for
// targets pinned to it. The shipped list is checked as data elsewhere
// (session_work_review_wait_test.go); this is how the run itself is exercised.
func reviewWaitFixture(t *testing.T, ids ...string) (*sessionDB, map[string]int64) {
	t.Helper()
	s, _ := newTestSessionDB(t)
	// Seeded whole while the fixture is still at v3, because the served schema
	// refuses a turn insert on a task at review outright
	// (sp_work_review_refuses_turn, session_work_open_decision.go): the only way
	// a turn reaches such a task is the person's official request submission.
	// That fence is the product working, so the fixture is built before it exists
	// rather than around it, and the first work call below migrates into it.
	turns := map[string]int64{}
	for index, id := range ids {
		if index == 0 {
			seedStoredStatus(t, s, id, workStatusReview)
		} else {
			seedStoredStatusRaw(t, s, id, workStatusReview)
		}
		workExec(t, s,
			`INSERT INTO sp_work_turns (task_id,request,requested_at,started_at,ended_at,choices,artifacts)
			 VALUES (?,?,?,?,?,'[]','[]')`,
			id, "사용자가 보낸 말", "2026-11-30T03:00:00Z", "2026-11-30T03:01:00Z", "2026-11-30T03:02:00Z")
		turns[id] = workRow(t, s,
			"SELECT id FROM sp_work_turns WHERE task_id=? ORDER BY id DESC LIMIT 1", id)["id"].(int64)
	}
	// The first work call migrates the fixture to the shape this image serves.
	mustWork(t, s, "task_get", map[string]any{"id": ids[0]})
	targets := make([]reviewWaitTarget, 0, len(ids))
	for _, id := range ids {
		turnID := turns[id]
		turnVersion, _ := taskGuardsOf(t, s, id)
		targets = append(targets, reviewWaitTarget{
			id: id, latestTurnID: turnID, taskVersion: int64(taskVersionOf(t, s, id)),
			turnVersion: int64(turnVersion), turnEnded: true,
			wait: map[string]any{
				"kind": workWaitTechnical, "reason": id + " 는 기계를 기다린다",
				"next_owner": "implementation", "release": "증거가 관측되면",
			},
		})
	}
	shipped := reviewWaitTargets
	reviewWaitTargets = targets
	t.Cleanup(func() { reviewWaitTargets = shipped })
	return s, turns
}

func bookOf(t *testing.T, s *sessionDB, id string) int64 {
	t.Helper()
	_, book := taskGuardsOf(t, s, id)
	return int64(book)
}

func reconcile(t *testing.T, s *sessionDB, args map[string]any) map[string]any {
	t.Helper()
	return mustWork(t, s, taskReviewWaitReconcileTool, args)
}

// report reads and writes nothing, and answers the counter an apply has to pin.
// A request_id alone must never write: every other argument is a condition, and
// getting the conditions right is not the same as asking for a write.
func TestReviewWaitReportWritesNothingAndNamesTheCounterToPin(t *testing.T) {
	s, _ := reviewWaitFixture(t, "alpha")
	before := bookOf(t, s, "alpha")

	got := reconcile(t, s, map[string]any{"request_id": "r1", "mode": reviewWaitModeReport})
	recorded := got["recorded"].([]any)
	if len(recorded) != 1 {
		t.Fatalf("recorded = %v, want the one target it would write", got)
	}
	planned := recorded[0].(map[string]any)
	if int64(planned["book_version_before"].(float64)) != before {
		t.Fatalf("report named %v as the counter, slot holds %d", planned["book_version_before"], before)
	}
	if _, carried := taskBookDetails(t, s, "alpha")[workReviewWaitKey]; carried {
		t.Fatalf("report wrote the record")
	}
	if bookOf(t, s, "alpha") != before {
		t.Fatalf("report moved the counter")
	}
	// And a caller that names no mode is told, rather than defaulted into a write.
	wantWorkCode(t, s, taskReviewWaitReconcileTool,
		map[string]any{"request_id": "r2"}, "invalid_argument")
	if _, carried := taskBookDetails(t, s, "alpha")[workReviewWaitKey]; carried {
		t.Fatalf("a call with no mode wrote")
	}
}

// An apply writes one key and moves one counter. The task's own status and both
// identity lanes are left exactly where they were, and the turn is untouched.
func TestReviewWaitApplyWritesOnlyTheRecordAndTheBookCounter(t *testing.T) {
	s, turns := reviewWaitFixture(t, "alpha")
	version, turnVersion := taskVersionOf(t, s, "alpha"), int64(0)
	tv, book := taskGuardsOf(t, s, "alpha")
	turnVersion = int64(tv)
	// The whole turn row, because the person's own words are in it: a one-off
	// that reconciles a *display* must not be able to touch what they said, what
	// the worker answered, or when the exchange happened.
	turnColumns := "session_seq,request,instruction,response,explanation,question,choices," +
		"artifacts,requested_at,started_at,ended_at"
	turnBefore := workRow(t, s, "SELECT "+turnColumns+" FROM sp_work_turns WHERE id=?", turns["alpha"])
	turnsBefore := workRow(t, s, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id=?", "alpha")["n"]

	got := reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": book}})
	if len(got["recorded"].([]any)) != 1 {
		t.Fatalf("recorded = %v", got)
	}
	if storedStatusOf(t, s, "alpha") != workStatusReview {
		t.Fatalf("the status byte moved")
	}
	if taskVersionOf(t, s, "alpha") != version {
		t.Fatalf("the task version moved")
	}
	nowTurn, nowBook := taskGuardsOf(t, s, "alpha")
	if int64(nowTurn) != turnVersion {
		t.Fatalf("the turn lane moved: %v -> %v", turnVersion, nowTurn)
	}
	if int64(nowBook) != int64(book)+1 {
		t.Fatalf("book counter = %v, want %v", nowBook, int64(book)+1)
	}
	turnAfter := workRow(t, s, "SELECT "+turnColumns+" FROM sp_work_turns WHERE id=?", turns["alpha"])
	for _, column := range strings.Split(turnColumns, ",") {
		if turnBefore[column] != turnAfter[column] {
			t.Fatalf("the turn's %s changed: %v -> %v", column, turnBefore[column], turnAfter[column])
		}
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id=?", "alpha")["n"]; n != turnsBefore {
		t.Fatalf("the turn count changed: %v -> %v", turnsBefore, n)
	}
	wait := mustWork(t, s, "task_get", map[string]any{"id": "alpha"})["task"].(map[string]any)["review_wait"].(map[string]any)
	if wait["kind"] != workWaitTechnical || wait["next_owner"] != "implementation" {
		t.Fatalf("the written record does not read back: %v", wait)
	}
}

// A write is only applied against the counter the caller just read. Without
// one there is no statement about when they looked; with a stale one the
// bookkeeping moved under them. Both skip, and neither writes.
func TestReviewWaitApplyNeedsTheCounterTheCallerRead(t *testing.T) {
	s, _ := reviewWaitFixture(t, "alpha")
	book := bookOf(t, s, "alpha")

	got := reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply})
	if len(got["recorded"].([]any)) != 0 || len(got["skipped"].([]any)) != 1 {
		t.Fatalf("an apply with no pinned counter did not skip: %v", got)
	}
	if bookOf(t, s, "alpha") != book {
		t.Fatalf("the counter moved on a skip")
	}

	// Somebody else writes the bookkeeping between the read and the apply.
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": "alpha", "request_id": "other",
		"expected_book_version": book, "record": map[string]any{
			"stage": "진행", "owner": "다른 부모", "sessions": []any{},
			"details": map[string]any{"approval": "다른 부모가 적은 범위"},
		}})
	moved := reconcile(t, s, map[string]any{"request_id": "a2", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": book}})
	if len(moved["recorded"].([]any)) != 0 {
		t.Fatalf("wrote against a stale counter: %v", moved)
	}
	if _, carried := taskBookDetails(t, s, "alpha")[workReviewWaitKey]; carried {
		t.Fatalf("a stale apply wrote the record")
	}
}

// Each identity lane is checked, and a target that moved is skipped with what
// differs named rather than written on a stale reading.
func TestReviewWaitSkipsATargetThatMovedSinceItWasRead(t *testing.T) {
	for name, drift := range map[string]func(*reviewWaitTarget){
		"task version":  func(target *reviewWaitTarget) { target.taskVersion += 1 },
		"turn lane":     func(target *reviewWaitTarget) { target.turnVersion += 1 },
		"latest turn":   func(target *reviewWaitTarget) { target.latestTurnID += 1 },
		"turn openness": func(target *reviewWaitTarget) { target.turnEnded = false },
	} {
		s, _ := reviewWaitFixture(t, "alpha")
		drift(&reviewWaitTargets[0])
		book := bookOf(t, s, "alpha")

		got := reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
			"expected_book_versions": map[string]any{"alpha": book}})
		if len(got["recorded"].([]any)) != 0 {
			t.Fatalf("%s: wrote against a changed target: %v", name, got)
		}
		if len(got["skipped"].([]any)) != 1 {
			t.Fatalf("%s: did not report the skip: %v", name, got)
		}
		if _, carried := taskBookDetails(t, s, "alpha")[workReviewWaitKey]; carried {
			t.Fatalf("%s: wrote the record anyway", name)
		}
	}
}

// Running it again writes nothing: the record is already there and says the
// same thing, so the target is counted and the counter stays put.
func TestReviewWaitApplyIsHarmlessToRepeat(t *testing.T) {
	s, _ := reviewWaitFixture(t, "alpha")
	book := bookOf(t, s, "alpha")
	reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": book}})
	after := bookOf(t, s, "alpha")

	again := reconcile(t, s, map[string]any{"request_id": "a2", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": after}})
	if len(again["recorded"].([]any)) != 0 {
		t.Fatalf("a second run wrote again: %v", again)
	}
	held := again["already_held"].([]any)
	if len(held) != 1 || held[0] != "alpha" {
		t.Fatalf("already_held = %v", again["already_held"])
	}
	if bookOf(t, s, "alpha") != after {
		t.Fatalf("a second run moved the counter")
	}
}

// A record somebody else wrote is preserved and reported as a conflict, not
// counted as done and not overwritten: it is an account of this task's wait,
// and this one-off is not the only thing entitled to have written one.
func TestReviewWaitPreservesADifferentRecordAndReportsIt(t *testing.T) {
	for name, existing := range map[string]map[string]any{
		"a different review wait": {workReviewWaitKey: map[string]any{
			"kind": workWaitTechnical, "reason": "다른 담당이 적은 사유",
			"next_owner": "monitor", "release": "다른 조건",
		}},
		"a technical wait": {workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "내일", "retry": true,
		}},
	} {
		s, _ := reviewWaitFixture(t, "alpha")
		seedTaskBook(t, s, "alpha", existing)
		book := bookOf(t, s, "alpha")
		before := taskBookDetails(t, s, "alpha")

		got := reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
			"expected_book_versions": map[string]any{"alpha": book}})
		if len(got["recorded"].([]any)) != 0 {
			t.Fatalf("%s: overwrote it: %v", name, got)
		}
		if len(got["already_held"].([]any)) != 0 {
			t.Fatalf("%s: counted a different record as done: %v", name, got)
		}
		if len(got["conflicting"].([]any)) != 1 {
			t.Fatalf("%s: did not report the conflict: %v", name, got)
		}
		after := taskBookDetails(t, s, "alpha")
		for key, value := range before {
			if _, same := after[key]; !same {
				t.Fatalf("%s: the existing record lost %s (%v)", name, key, value)
			}
		}
		if bookOf(t, s, "alpha") != book {
			t.Fatalf("%s: a conflict moved the counter", name)
		}
	}
}

// A pull request's state is transient, so a reason resting on one is only
// applied against a reading taken now — and an approval nobody looked at is
// never read as an approval that is not there.
func TestReviewWaitAppliesPullRequestReasonsOnlyAgainstAFreshReading(t *testing.T) {
	pinned := reviewWaitPREvidence{Number: 7, Head: "0123456789012345678901234567890123456789",
		CISuccess: "success", Approval: reviewWaitApprovalAbsent, Mergeable: "CONFLICTING"}
	observed := func(change func(*reviewWaitPREvidence)) map[string]any {
		seen := pinned
		change(&seen)
		return map[string]any{"number": seen.Number, "head": seen.Head,
			"ci_success": seen.CISuccess, "approval": seen.Approval, "mergeable": seen.Mergeable}
	}
	for name, args := range map[string]map[string]any{
		"nothing observed": nil,
		"approval unchecked": observed(func(seen *reviewWaitPREvidence) {
			seen.Approval = reviewWaitApprovalUnchecked
		}),
		"head moved":    observed(func(seen *reviewWaitPREvidence) { seen.Head = "a" + pinned.Head[1:] }),
		"ci changed":    observed(func(seen *reviewWaitPREvidence) { seen.CISuccess = "failure" }),
		"now mergeable": observed(func(seen *reviewWaitPREvidence) { seen.Mergeable = "CLEAN" }),
		"now approved":  observed(func(seen *reviewWaitPREvidence) { seen.Approval = "success" }),
	} {
		s, _ := reviewWaitFixture(t, "alpha")
		reviewWaitTargets[0].pr = &pinned
		book := bookOf(t, s, "alpha")
		call := map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
			"expected_book_versions": map[string]any{"alpha": book}}
		if args != nil {
			call["observed_pull_requests"] = map[string]any{"alpha": args}
		}

		got := reconcile(t, s, call)
		if len(got["recorded"].([]any)) != 0 {
			t.Fatalf("%s: applied a reason that is no longer true: %v", name, got)
		}
		if len(got["skipped"].([]any)) != 1 {
			t.Fatalf("%s: did not report the skip: %v", name, got)
		}
	}

	// And the matching reading does apply.
	s, _ := reviewWaitFixture(t, "alpha")
	reviewWaitTargets[0].pr = &pinned
	book := bookOf(t, s, "alpha")
	got := reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": book},
		"observed_pull_requests": map[string]any{"alpha": observed(func(*reviewWaitPREvidence) {})}})
	if len(got["recorded"].([]any)) != 1 {
		t.Fatalf("a matching reading did not apply: %v", got)
	}
}

// A failure is not a skip. An injected read failure part-way through the run
// takes the whole run back with it, so the target written before it is not left
// committed on the strength of a check that never ran.
func TestReviewWaitRollsBackEverythingOnAnInjectedReadFailure(t *testing.T) {
	s, turns := reviewWaitFixture(t, "alpha", "beta")
	alphaBook, betaBook := bookOf(t, s, "alpha"), bookOf(t, s, "beta")
	// beta's newest turn comes back with choices that will not decode. The run
	// writes alpha first, then fails reading beta.
	workExec(t, s, "UPDATE sp_work_turns SET choices='{not json' WHERE id=?", turns["beta"])

	_, code := workCall(t, s, taskReviewWaitReconcileTool, map[string]any{
		"request_id": "a1", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": alphaBook, "beta": betaBook}})
	if code == "" {
		t.Fatalf("an unreadable turn was swallowed instead of failing the run")
	}
	if _, carried := taskBookDetails(t, s, "alpha")[workReviewWaitKey]; carried {
		t.Fatalf("alpha's write survived a failed run")
	}
	if bookOf(t, s, "alpha") != alphaBook {
		t.Fatalf("alpha's counter moved in a run that failed: %d -> %d",
			alphaBook, bookOf(t, s, "alpha"))
	}
}

// Nothing outside the list is reachable, and the way out of review is unchanged:
// after the record is written, the person's own submitted request still takes
// the task to planned.
func TestReviewWaitLeavesOtherCardsAndTheWayOutOfReviewAlone(t *testing.T) {
	s, _ := reviewWaitFixture(t, "alpha")
	newWorkTask(t, s, "someone-elses", "c1", nil)
	book := bookOf(t, s, "alpha")

	reconcile(t, s, map[string]any{"request_id": "a1", "mode": reviewWaitModeApply,
		"expected_book_versions": map[string]any{"alpha": book}})

	other := mustWork(t, s, "task_get", map[string]any{"id": "someone-elses"})["task"].(map[string]any)
	if other["status"] != workStatusPlanned {
		t.Fatalf("a task outside the list moved to %v", other["status"])
	}
	if _, carried := taskBookDetails(t, s, "someone-elses")[workReviewWaitKey]; carried {
		t.Fatalf("a task outside the list was written")
	}
	if _, carried := other["review_wait"]; carried {
		t.Fatalf("a planned task outside the list carries a wait")
	}
}
