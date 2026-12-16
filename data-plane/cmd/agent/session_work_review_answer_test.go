package main

import (
	"net/http"
	"strings"
	"testing"
)

// A slot the previous image served (version 6) steps to the review answer names
// on open: the decision record beside the route is renamed with its rows, the
// notice record it also kept is dropped (notices are no longer recorded), and
// the review triggers are rebuilt with bodies that count the new origin and
// read the renamed decision table.
func TestAVersionSixSlotStepsToTheReviewAnswerNames(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "seed-a", map[string]any{"title": "작업"})
	// Put the slot back the way version 6 left it.
	workExec(t, s, "DROP TRIGGER sp_work_review_refuses_turn")
	workExec(t, s, "DROP TRIGGER sp_work_review_preserves_offer")
	workExec(t, s, "ALTER TABLE sp_work_review_answer_decision RENAME TO sp_work_request_decision")
	workExec(t, s, `CREATE TABLE sp_work_request_wake (turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL,
		source_id TEXT NOT NULL, state TEXT NOT NULL, attempts INTEGER NOT NULL, ticket TEXT NOT NULL,
		recorded_at TEXT NOT NULL, claimed_at TEXT NOT NULL)`)
	workExec(t, s, `INSERT INTO sp_work_request_wake VALUES (9,'task-a','app-1','pending',0,'','2026-12-01T00:00:00Z','')`)
	workExec(t, s, `INSERT INTO sp_work_request_decision (turn_id,choice_turn_id,choice_index,action,target,recorded_at)
		VALUES (9,8,0,'accept','dlddu/x#1','2026-12-01T00:00:00Z')`)
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionUnfenced)

	mustWork(t, s, "task_list", map[string]any{})

	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionReviewSubject {
		t.Fatalf("version = %d, want %d", v, workSchemaVersionReviewSubject)
	}
	for _, pair := range workReviewAnswerRenames {
		if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE type='table' AND name=?", pair[0])["n"].(int64); n != 0 {
			t.Errorf("%s is still there after the step", pair[0])
		}
	}
	for _, table := range []string{"sp_work_request_wake", "sp_work_review_answer_wake", "sp_work_review_answer_notice"} {
		if workTableIsThere(t, s, table) {
			t.Errorf("%s is still there after the step", table)
		}
	}
	if d := workRow(t, s, "SELECT action FROM sp_work_review_answer_decision WHERE turn_id=9"); d == nil || d["action"] != "accept" {
		t.Fatalf("the recorded decision did not move with its table: %v", d)
	}
	body := workRow(t, s, "SELECT sql FROM sqlite_master WHERE type='trigger' AND name='sp_work_review_preserves_offer'")
	if body == nil || !strings.Contains(body["sql"].(string), workTurnOriginReviewAnswer) ||
		!strings.Contains(body["sql"].(string), "sp_work_review_answer_decision") {
		t.Fatalf("the review trigger was not rebuilt for the new names: %v", body)
	}
	if workRow(t, s, "SELECT name FROM sqlite_master WHERE type='trigger' AND name='sp_work_review_refuses_turn'") == nil {
		t.Fatal("the turn fence for review was not rebuilt")
	}
}

// A retry of an id the route stored before the rename is that store's retry:
// it answers with the turn already there rather than being judged again as a
// new answer to a task that has since moved on.
func TestAPreUpgradeRequestIdStillReplays(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-old", "c1", map[string]any{"status": "running"})
	storeLegacyAppRequest(t, s, "app-old-1", "task-old", "이것도 같이 봐 주세요")
	turns := taskTurnCount(t, s, "task-old")

	res := postReviewAnswer(t, workViewHandler(t, s), "app-old-1", "task-old", "이것도 같이 봐 주세요", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("replay of a pre-upgrade id = %d %s, want 200", res.Code, res.Body.String())
	}
	if got := taskTurnCount(t, s, "task-old"); got != turns {
		t.Fatalf("turns = %d, want %d — the replay stored a second turn", got, turns)
	}
	// The same id with other words is still a conflict, not a fresh answer.
	res = postReviewAnswer(t, workViewHandler(t, s), "app-old-1", "task-old", "다른 말", nil)
	if res.Code != http.StatusConflict {
		t.Fatalf("reused pre-upgrade id = %d, want 409", res.Code)
	}
}
