package main

import (
	"net/http"
	"reflect"
	"testing"
)

func TestOpenDecisionSurvivesOrdinaryWriters(t *testing.T) {
	for _, op := range []string{"append", "patch"} {
		t.Run(op, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			const id = "task-integrity"
			newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
			openOneReview(t, s, id, "review", repoApproval())
			get := func() map[string]any { return mustWork(t, s, "task_get", map[string]any{"id": id}) }
			initial := get()
			turn := initial["latest_turn"].(map[string]any)
			key := int64(turn["id"].(float64))
			args := map[string]any{"task_id": id, "request_id": "note", "turn": map[string]any{"explanation": "observation"}}
			switch op {
			case "append", "patch":
				tool := "turn_append"
				if op == "patch" {
					tool = "turn_patch"
					args["turn_id"] = key
					args["turn"] = map[string]any{"question": nil, "choices": []any{}}
				}
				got, code := workCall(t, s, tool, args)
				if code != "conflict" || !reflect.DeepEqual(initial, get()) {
					t.Fatalf("%s expected atomic conflict; got %q %v", tool, code, got)
				}
			default:
				seedV4ReviewTurn(t, s, id, "explanation", "historical result")
				app := workViewHandler(t, s)
				if current := get()["latest_turn"]; !reflect.DeepEqual(current, turn) {
					t.Errorf("expected decision %d, got %v", key, current)
				}
				var chosen *int64
				text := "Please explain the scope"
				if op == "legacy-pick" {
					chosen = &key
					text = turn["choices"].([]any)[0].(map[string]any)["request_text"].(string)
				}
				if got := submitReviewAnswer(t, app, "answer", id, text, chosen); got != http.StatusCreated {
					t.Fatalf("submit=%d, want 201", got)
				}
				after := get()
				if got := submitReviewAnswer(t, app, "answer", id, text, chosen); got != http.StatusOK || !reflect.DeepEqual(after, get()) {
					t.Fatalf("replay=%d, task changed", got)
				}
			}
		})
	}
}

func TestOpenDecisionThroughMonitorLanes(t *testing.T) {
	for _, mode := range []string{"single", "split"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			writer := workCaller{}
			if mode == "split" {
				var parent workCaller
				s, parent, writer = newLaneTestDB(t)
				// The review calls are the ones a selection never moves — a
				// person's judgement is the monitor's to record (AC-N15) — so
				// the parent is refused this one on the lane alone, whatever is
				// selected (AC-N17, isLaneOnlyLedgerWrite).
				if _, why := laneTool(t, s, parent, taskReviewOpenTool, map[string]any{}); why == "" {
					t.Fatal("parent exposed writer")
				}
			}
			h := workViewHandler(t, s)
			const id = "task-review"
			newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
			openOneReview(t, s, id, "current", repoApproval())
			current := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
			k := int64(current["id"].(float64))
			versions := func() []any {
				return []any{mustWork(t, s, "task_get", map[string]any{"id": id}), apiTurnsFor(t, h, id), workRow(t, s, "SELECT count(*) AS n FROM sp_work_write_replies"), workRow(t, s, "SELECT count(*) AS n FROM sp_work_review_answer_decision")}
			}
			before := versions()
			args := map[string]any{"task_id": id, "turn_id": k, "request_id": "changed-meaning", "turn": map[string]any{"question": "A different question?", "choices": []map[string]string{{"label": "Proceed", "request_text": "Proceed with the different action"}}}}
			fillWorkCASArgs(t, s, "turn_patch", args)
			reply, why := laneTool(t, s, writer, "turn_patch", args)
			if why != "" || reply["code"] != "conflict" || !reflect.DeepEqual(before, versions()) {
				t.Fatalf("decision patch: %v %s", reply, why)
			}
			args = map[string]any{"task_id": id, "turn_id": k, "request_id": "note", "turn": map[string]any{"explanation": "Monitor observation"}}
			fillWorkCASArgs(t, s, "turn_patch", args)
			reply, why = laneTool(t, s, writer, "turn_patch", args)
			if why != "" || reply["turn"] == nil {
				t.Fatalf("result note: %v %s", reply, why)
			}
			args = map[string]any{"task_id": id, "request_id": "racing-note", "turn": map[string]any{"explanation": "another observation"}}
			fillWorkCASArgs(t, s, "turn_append", args)
			start := make(chan struct{})
			appendDone := make(chan map[string]any, 1)
			go func() { <-start; reply, _ := laneTool(t, s, writer, "turn_append", args); appendDone <- reply }()
			close(start)
			text := current["choices"].([]any)[0].(map[string]any)["request_text"].(string)
			code := submitReviewAnswer(t, h, "send", id, text, &k)
			reply = <-appendDone
			if code != 201 || reply["code"] != "conflict" || taskStatusOf(t, s, id) != workStatusPlanned {
				t.Fatalf("submit %d append %v", code, reply)
			}
			after := versions()
			if submitReviewAnswer(t, h, "send", id, text, &k) != 200 || !reflect.DeepEqual(after, versions()) {
				t.Fatal("request replay changed ledger")
			}
		})
	}
}

// Recreate the pre-upgrade schema for a historical write. The next real
// operation must upgrade the slot before it can serve the decision.
func seedV4ReviewTurn(t *testing.T, s *managerWorkDB, id, field, value string) {
	t.Helper()
	seedV4ReviewSchema(t, s)
	if field == "request" {
		workExec(t, s, "INSERT INTO sp_work_turns(task_id,request,requested_at) VALUES(?,?,?)", id, value, "2026-01-01")
	} else {
		workExec(t, s, "INSERT INTO sp_work_turns(task_id,explanation,requested_at) VALUES(?,?,?)", id, value, "2026-01-01")
	}
}

func TestSQLiteReviewDecisionFence(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "decision"
	newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
	k := int64(openOneReview(t, s, id, "ask", repoApproval())["review"].(map[string]any)["turn_id"].(float64))
	db, err := s.handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() []any {
		return []any{mustWork(t, s, "task_get", map[string]any{"id": id}), apiTurnsFor(t, workViewHandler(t, s), id), workRow(t, s, "SELECT count(*) AS n FROM sp_work_write_replies")}
	}
	before := snapshot()
	for _, q := range []string{
		"INSERT INTO sp_work_turns(task_id,requested_at) VALUES('decision','now')",
		"INSERT INTO sp_work_turns(task_id,requested_at,request) VALUES('decision','now','request text')",
		"UPDATE sp_work_turns SET question=NULL,choices='[]' WHERE question IS NOT NULL",
		"UPDATE sp_work_turns SET question='different question' WHERE question IS NOT NULL",
		"UPDATE sp_work_turns SET choices='[]' WHERE question IS NOT NULL",
	} {
		if _, e := db.Exec(q); e == nil || !reflect.DeepEqual(before, snapshot()) {
			t.Fatalf("expected atomic refusal: %s: %v", q, e)
		}
	}
	workExec(t, s, "UPDATE sp_work_turns SET explanation=? WHERE id=?", "recorded result", k)
	workExec(t, s, "CREATE TRIGGER fail_request BEFORE INSERT ON sp_work_turn_origin BEGIN SELECT RAISE(ABORT,'fixture failed origin'); END")
	before = snapshot()
	h := workViewHandler(t, s)
	if submitReviewAnswer(t, h, "atomic", id, "my request", nil) < 400 || !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("failed request moved review")
	}
	workExec(t, s, "DROP TRIGGER fail_request")
	if submitReviewAnswer(t, h, "atomic", id, "my request", nil) != 201 || submitReviewAnswer(t, h, "atomic", id, "my request", nil) != 200 {
		t.Fatal("request or replay failed")
	}
}

func seedV4ReviewSchema(t *testing.T, s *managerWorkDB) {
	t.Helper()
	workExec(t, s, "DROP TRIGGER sp_work_review_refuses_turn")
	workExec(t, s, "DROP TRIGGER sp_work_review_preserves_offer")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionStatusFence)
}
