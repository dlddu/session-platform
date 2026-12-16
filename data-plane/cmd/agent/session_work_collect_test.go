package main

import (
	"testing"
)

// The observation tables a version 7 slot carries, as that image created them.
// Kept here only to build such a slot; this image never creates them.
const workObservationDDLVersion7 = `
CREATE TABLE sp_work_observed_turn (
  turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, session_id TEXT,
  instruction TEXT, claim_token TEXT, operation_key TEXT, operation_target TEXT,
  ticket TEXT NOT NULL, session_seq INTEGER, final_text TEXT, ended_at TEXT,
  UNIQUE(operation_target,ticket)
);
CREATE TABLE sp_work_completed_result (task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, task_version INTEGER NOT NULL);
CREATE TABLE sp_work_decided_result (receipt_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, result_turn_id INTEGER NOT NULL, result_ticket TEXT NOT NULL);
CREATE UNIQUE INDEX sp_work_direct_receipt ON sp_work_observed_turn(ticket) WHERE operation_target IS NULL;
CREATE TABLE sp_work_decided_basis (receipt_id INTEGER PRIMARY KEY, request_text TEXT NOT NULL, criteria TEXT);
CREATE TABLE sp_work_result_offer (result_turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL, result_ticket TEXT NOT NULL, choices TEXT NOT NULL, criteria TEXT);
CREATE TABLE sp_work_result_check (
 turn_id INTEGER PRIMARY KEY REFERENCES sp_work_observed_turn(turn_id) ON DELETE CASCADE,
 task_id TEXT NOT NULL, ticket TEXT NOT NULL, criteria TEXT, evidence TEXT
);
CREATE TABLE sp_work_check_source (
 result_turn_id INTEGER PRIMARY KEY REFERENCES sp_work_result_check(turn_id) ON DELETE CASCADE,
 source_turn_id INTEGER NOT NULL, source_ticket TEXT NOT NULL
);
CREATE TRIGGER sp_work_capture_result_criteria AFTER INSERT ON sp_work_observed_turn
BEGIN
 INSERT INTO sp_work_result_check(turn_id,task_id,ticket,criteria)
 SELECT NEW.turn_id,NEW.task_id,NEW.ticket,completion_criteria FROM sp_work_tasks WHERE id=NEW.task_id;
END;`

// A slot the previous image served kept a worker's answer beside the turn, in
// the observed rows, until the monitor copied it across. Opening it moves what
// is still a fact onto the records that keep it now and drops the rest: the
// receipt and the worker's end onto the dispatch record, the accepted seq and
// final onto the still-open turn, and the latest judgement as the completion
// verdict. The turn
// stays open, and closes later from the record alone — the receipt the image
// change took with the old pod is not needed.
func TestAVersionSevenSlotCarriesItsObservationsOver(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "observed"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	turn := workRow(t, s, "SELECT id,instruction FROM sp_work_turns WHERE task_id=? ORDER BY id DESC LIMIT 1", id)
	admin := workRow(t, s, "SELECT operation_key,operation_target FROM sp_work_turn_admin WHERE turn_id=?", turn["id"])
	claim := workRow(t, s, "SELECT claim_token FROM sp_work_turn_claim WHERE turn_id=?", turn["id"])

	// Put the slot back the way version 7 left it: the answer only in the
	// observed row, nothing collected on the turn or the dispatch record.
	workExec(t, s, "DROP INDEX sp_work_turn_admin_ticket")
	workExec(t, s, "ALTER TABLE sp_work_turn_admin DROP COLUMN ticket")
	workExec(t, s, "ALTER TABLE sp_work_turn_admin DROP COLUMN worker_ended_at")
	workExec(t, s, "DROP TABLE sp_work_completion_verdict")
	workExec(t, s, workObservationDDLVersion7)
	workExec(t, s, "UPDATE sp_work_turns SET session_seq=NULL,response=NULL WHERE id=?", turn["id"])
	workExec(t, s, `INSERT INTO sp_work_observed_turn
	 (turn_id,task_id,session_id,instruction,claim_token,operation_key,operation_target,ticket,session_seq,final_text,ended_at)
	 VALUES (?,?,?,?,?,?,?,?,?,?,?)`, turn["id"], id, "worker-1", turn["instruction"], claim["claim_token"],
		admin["operation_key"], admin["operation_target"], answer["ticket"], answer["seq"], answer["final_answer"], answer["ended_at"])
	workExec(t, s, "UPDATE sp_work_result_check SET evidence='checked against the merged PR' WHERE turn_id=?", turn["id"])
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionReviewAnswer)

	mustWork(t, s, "task_list", map[string]any{})

	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionReviewSubject {
		t.Fatalf("version = %d, want %d", v, workSchemaVersionReviewSubject)
	}
	for _, table := range []string{"sp_work_completion_check", "sp_work_observed_turn", "sp_work_completed_result", "sp_work_decided_result",
		"sp_work_decided_basis", "sp_work_result_offer", "sp_work_result_check", "sp_work_check_source"} {
		if workTableIsThere(t, s, table) {
			t.Errorf("%s survived the step", table)
		}
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE type='trigger' AND name='sp_work_capture_result_criteria'")["n"].(int64); n != 0 {
		t.Error("the criteria trigger survived the step")
	}
	carried := workRow(t, s, `SELECT a.ticket,a.worker_ended_at,a.dispatch_state,t.session_seq,t.response,t.ended_at
	 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE t.id=?`, turn["id"])
	if carried["ticket"] != answer["ticket"] || carried["worker_ended_at"] != answer["ended_at"] || carried["dispatch_state"] != workDispatchStateDispatched ||
		carried["session_seq"] != int64(answer["seq"].(float64)) || carried["response"] != answer["final_answer"] || carried["ended_at"] != nil {
		t.Fatalf("carried over: %v", carried)
	}
	verdict := workRow(t, s, "SELECT result_turn_id,criteria,evidence FROM sp_work_completion_verdict WHERE task_id=?", id)
	if verdict == nil || verdict["result_turn_id"] != turn["id"] || verdict["criteria"] != "PR 이 머지되면 끝" || verdict["evidence"] != "checked against the merged PR" {
		t.Fatalf("completion verdict: %v", verdict)
	}
	// The lane that read the receipt is not asked again: the record has the end.
	closed := mustWork(t, s, turnCollectTool, map[string]any{"task_id": id, "turn_id": turn["id"], "close": true})
	if closed["collected"] != collectedClosed || closed["turn"].(map[string]any)["ended_at"] != answer["ended_at"] {
		t.Fatalf("closing a carried turn: %v", closed)
	}
}

// A writer types none of what came back, on any turn: a new turn has no
// worker whose final it could carry, and a request is closed by collecting the
// parent's reply.
func TestTypedResultsAreRefusedEverywhere(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "typed"
	newWorkTask(t, s, id, "seed", nil)
	wantWorkCode(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "append-response",
		"turn": map[string]any{"instruction": "do it", "response": "done"}}, "invalid_argument")
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "append",
		"turn": map[string]any{"instruction": "do it"}})["turn"].(map[string]any)
	wantWorkCode(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "patch-response",
		"turn": map[string]any{"response": "done"}}, "invalid_argument")
	// Nobody was handed this turn and it is not a request: nothing to collect.
	wantWorkCode(t, s, turnCollectTool, map[string]any{"task_id": id, "turn_id": turn["id"]}, "conflict")
	if got := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any); got["response"] != nil {
		t.Fatalf("a typed response landed: %v", got)
	}
}

// A collected receipt is the proof that the dispatch landed, so the escape
// hatch for "the first one never landed" is closed once there is one.
func TestACollectedReceiptCannotBeDeclaredNotAccepted(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "landed"
	newWorkTask(t, s, id, "seed", nil)
	claimAndDispatch(t, s, id)
	turn := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	got, code := workCall(t, s, "turn_dispatch", map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "rekey",
		"operation_key": "another", "operation_target": "elsewhere", "dispatch_state": dispatchIntended, "observed": "not_accepted"})
	if code != "conflict" {
		t.Fatalf("re-keying over a collected receipt = %q %v, want conflict", code, got)
	}
}

// The monitor quotes the task's completion criteria as they are now. No copy
// of earlier criteria is kept, so a verdict quoting the criteria the task had
// when its result came back is refused once the task says something else.
func TestACompletionVerdictQuotesTheTasksCriteriaAsTheyAreNow(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "criteria-now"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	turn := int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, turn, answer)
	stale := resultVerdictArgs(t, s, id, turn, "stale")
	mustWork(t, s, "task_put", map[string]any{"id": id, "request_id": "reword", "expected_version": taskVersionOf(t, s, id),
		"task": map[string]any{"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되고 배포되면 끝", "status": workStatusPlanned}})
	wantWorkCode(t, s, taskCompletionVerdictTool, stale, "conflict")
	mustWork(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, turn, "current"))
	if got := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})["completion_verdict"].(map[string]any); got["completion_criteria"] != "PR 이 머지되고 배포되면 끝" {
		t.Fatalf("recorded verdict: %v", got)
	}
}

// A slot version 8 served kept the verdict under the completion check's name.
// Opening it renames the table with its rows and moves the slot to the current
// version;
// a slot holding both tables is refused with nothing changed.
func TestAVersionEightSlotRenamesItsCompletionChecks(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	const id = "version-eight"
	newWorkTask(t, s, id, "seed", nil)
	answer := claimAndDispatch(t, s, id)
	turn := int64(mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)["id"].(float64))
	closeCollected(t, s, id, turn, answer)
	mustWork(t, s, taskCompletionVerdictTool, resultVerdictArgs(t, s, id, turn, "judge"))
	workExec(t, s, "ALTER TABLE sp_work_completion_verdict RENAME TO sp_work_completion_check")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionCollected)

	mustWork(t, s, "task_list", map[string]any{})

	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionReviewSubject {
		t.Fatalf("version = %d, want %d", v, workSchemaVersionReviewSubject)
	}
	if workTableIsThere(t, s, "sp_work_completion_check") {
		t.Fatal("the old table survived the step")
	}
	if got := workRow(t, s, "SELECT result_turn_id FROM sp_work_completion_verdict WHERE task_id=?", id); got == nil || got["result_turn_id"] != turn {
		t.Fatalf("renamed verdict: %v", got)
	}

	workExec(t, s, "CREATE TABLE sp_work_completion_check (task_id TEXT PRIMARY KEY)")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionCollected)
	wantWorkCode(t, s, "task_list", map[string]any{}, "schema_version")
	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionCollected {
		t.Fatalf("a refused step moved the version to %d", v)
	}
}
