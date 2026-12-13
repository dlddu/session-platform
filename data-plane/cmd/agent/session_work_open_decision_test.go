package main

import (
	"net/http"
	"reflect"
	"testing"
)

func TestOpenDecisionSurvivesOrdinaryWriters(t *testing.T) {
	for _, op := range []string{"append", "patch", "legacy-pick", "legacy-free"} {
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

func TestOpenDecisionLegacyAuthority(t *testing.T) {
	for _, mode := range []string{"missing-pointer", "consumed", "applied", "foreign", "missing-turn"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			h := workViewHandler(t, s)
			const id = "task-review"
			newWorkTask(t, s, id, "reg", map[string]any{"status": workStatusRunning})
			opened := openOneReview(t, s, id, "current", repoApproval())
			review := opened["review"].(map[string]any)
			k := int64(review["turn_id"].(float64))
			switch mode {
			case "missing-pointer":
				delete(review, "turn_id")
			case "applied":
				review["applied"] = true
			case "foreign":
				newWorkTask(t, s, "another", "other", map[string]any{"status": workStatusRunning})
				other := openOneReview(t, s, "another", "other", repoApproval())
				review["turn_id"] = other["review"].(map[string]any)["turn_id"]
			case "missing-turn":
				review["turn_id"] = k + 200
			case "consumed":
				seedV4ReviewTurn(t, s, id, "request", "historic free input")
				workExec(t, s, "INSERT INTO sp_work_turn_origin(turn_id,origin,source_id,author) SELECT max(id),'app_request','prior','user' FROM sp_work_turns WHERE task_id=?", id)
			}
			seedTaskBook(t, s, id, map[string]any{workReviewKey: review})
			read := func() map[string]any { return mustWork(t, s, "task_get", map[string]any{"id": id}) }
			initial := read()
			if len(initial["latest_turn"].(map[string]any)["choices"].([]any)) != 0 {
				t.Fatal("unbound choice exposed")
			}
			text := repoApproval()["choices"].([]any)[0].(map[string]any)["request_text"].(string)
			if submitReviewAnswer(t, h, "old", id, text, &k) != 409 || !reflect.DeepEqual(initial, read()) {
				t.Fatal("old offer accepted or state changed")
			}
			if submitReviewAnswer(t, h, "fresh", id, "Please recheck the current scope", nil) != 201 || taskStatusOf(t, s, id) != workStatusPlanned {
				t.Fatal("official free input failed")
			}
		})
	}
}

func TestLegacyResultChoiceKeepsIdentity(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	app := workViewHandler(t, s)
	const id = "finished-report"
	k := terminalFixture(t, s, app, id)
	seedV4ReviewTurn(t, s, id, "explanation", "Later inspection")
	before := apiTurnsFor(t, app, id).Turns
	original := before[len(before)-2]
	if original.ID != k || original.Response == nil || original.EndedAt == nil {
		t.Fatal("missing collected final/end")
	}
	record := map[string]any{"stage": "inspection", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"note": "follow-up inspection"}}
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "notes", "record": record})
	if taskBookDetails(t, s, id)[workReviewKey] == nil {
		t.Fatal("book update lost review")
	}
	record["details"] = map[string]any{workReviewKey: map[string]any{"turn_id": k + 1}}
	wantWorkCode(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "redirect", "record": record}, "conflict")
	text := original.Choices[1].RequestText
	for i, status := range []int{201, 200} {
		if got := submitReviewAnswer(t, app, "reply", id, text, &k); got != status {
			t.Fatalf("submit %d: %d", i, got)
		}
	}
	after := apiTurnsFor(t, app, id).Turns
	if len(after) != len(before)+1 || !reflect.DeepEqual(before, after[:len(before)]) {
		t.Fatal("history changed")
	}
	d := workRow(t, s, "SELECT choice_turn_id,choice_index,action,target FROM sp_work_review_answer_decision WHERE turn_id=?", after[len(before)].ID)
	if d["choice_turn_id"] != k || d["choice_index"] != int64(1) || d["action"] != workDecisionReject || d["target"] != workResultTarget(id, k) {
		t.Fatalf("wrong decision %v", d)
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

func TestLegacyLifecycleDecision(t *testing.T) {
	for _, mode := range []string{"match", "match-free", "different", "absent", "consumed"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			const id = "decision"
			newWorkTask(t, s, id, "create", map[string]any{"status": workStatusRunning})
			offer := repoApproval()
			offer["choices"].([]any)[0].(map[string]any)["action"] = workDecisionReject
			k := int64(openOneReview(t, s, id, "ask", offer)["review"].(map[string]any)["turn_id"].(float64))
			condition := offer["question"]
			if mode == "different" {
				condition = "Some other question?"
			}
			details := map[string]any{"lifecycle": map[string]any{"next_action": map[string]any{"condition": condition}, "resume_condition": map[string]any{"kind": "user_response", "turn_id": k}}}
			if mode == "absent" {
				details = map[string]any{}
			}
			if mode == "consumed" {
				details[workReviewHistoryKey] = []any{map[string]any{"turn_id": k, "applied": true}}
			}
			seedTaskBook(t, s, id, details)
			workExec(t, s, "UPDATE sp_work_turns SET ended_at='2026-01-01' WHERE id=?", k)
			h := workViewHandler(t, s)
			before := apiTurnsFor(t, h, id)
			turn := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
			text := before.Turns[len(before.Turns)-1].Choices[0].RequestText
			if mode == "match" || mode == "match-free" {
				if len(turn["choices"].([]any)) == 0 {
					t.Fatal("lost current lifecycle decision")
				}
				db, err := s.handle(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec("UPDATE sp_work_turns SET choices='[]' WHERE id=?", k); err == nil {
					t.Fatal("legacy offer changed")
				}
				record := map[string]any{"owner": "monitor", "stage": "review", "sessions": []any{}, "details": map[string]any{"note": "existing worker ended"}}
				mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "note", "record": record})
				var pick *int64
				if mode == "match" {
					pick = &k
				} else {
					text = "Please clarify the result"
				}
				if submitReviewAnswer(t, h, "answer", id, text, pick) != 201 || submitReviewAnswer(t, h, "answer", id, text, pick) != 200 {
					t.Fatal("bound submission or replay failed")
				}
			} else {
				if len(turn["choices"].([]any)) != 0 || submitReviewAnswer(t, h, "old", id, text, &k) != 409 {
					t.Fatal("unbound decision revived")
				}
				if submitReviewAnswer(t, h, "answer", id, "Please clarify", nil) != 201 || submitReviewAnswer(t, h, "answer", id, "Please clarify", nil) != 200 {
					t.Fatal("free input or replay failed")
				}
			}
			actions := workRow(t, s, "SELECT count(*) AS n FROM sp_work_review_answer_decision WHERE choice_turn_id=? AND action=?", k, workDecisionReject)["n"].(int64)
			if (mode == "match" && actions != 1) || (mode != "match" && actions != 0) {
				t.Fatalf("typed decisions %d", actions)
			}
			after := apiTurnsFor(t, h, id)
			if len(after.Turns) != len(before.Turns)+1 || !reflect.DeepEqual(before.Turns, after.Turns[:len(before.Turns)]) {
				t.Fatal("history changed")
			}
		})
	}
}

func seedV4ReviewSchema(t *testing.T, s *managerWorkDB) {
	t.Helper()
	workExec(t, s, "DROP TRIGGER sp_work_review_refuses_turn")
	workExec(t, s, "DROP TRIGGER sp_work_review_preserves_offer")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionStatusFence)
}
