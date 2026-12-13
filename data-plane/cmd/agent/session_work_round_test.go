package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundDiscoveryParity(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	for i := 0; i < 27; i++ {
		id := fmt.Sprintf("item-%02d", i)
		newWorkTask(t, s, id, "create-"+id, nil)
		count := i % 3
		if i == 0 {
			count = 23
		}
		for j := 0; j < count; j++ {
			mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": fmt.Sprintf("request-%s-%d", id, j), "turn": map[string]any{"request": "fixture"}})
		}
	}
	calls := 0
	var ids []string
	cursor := ""
	for {
		page := mustWork(t, s, "task_list", map[string]any{"after_id": cursor})
		calls++
		for _, v := range page["tasks"].([]any) {
			ids = append(ids, v.(map[string]any)["id"].(string))
		}
		cursor = page["next_cursor"].(string)
		if cursor == "" {
			break
		}
	}
	start := time.Now()
	var first time.Duration
	want := map[string]bool{}
	digest := sha256.New()
	for _, id := range ids {
		mustWork(t, s, "task_get", map[string]any{"id": id})
		mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
		calls += 2
		var after int64
		anyTurn := false
		for {
			page := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true, "after_turn_id": after})
			calls++
			for _, v := range page["turns"].([]any) {
				turn := int64(v.(map[string]any)["id"].(float64))
				want[fmt.Sprintf("%s/%d", id, turn)] = true
				fmt.Fprintf(digest, "%s/%d\n", id, turn)
				anyTurn = true
			}
			next, ok := page["next_cursor"].(float64)
			if !ok {
				break
			}
			after = int64(next)
		}
		if !anyTurn {
			want[id+"/0"] = true
			fmt.Fprintf(digest, "%s/0\n", id)
		}
		if first == 0 {
			first = time.Since(start)
		}
	}
	t.Logf("local SQLite fixture: tasks=%d entries=%d legacy read calls=%d after discovery first=%v last=%v", len(ids), len(want), calls, first, time.Since(start))
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	shadowStart := time.Now()
	rows, err := db.Query("SELECT t.id,coalesce(u.id,0) FROM sp_work_tasks t LEFT JOIN sp_work_turns u ON u.task_id=t.id AND u.request IS NOT NULL AND u.ended_at IS NULL")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for rows.Next() {
		var id string
		var turn int64
		if err := rows.Scan(&id, &turn); err != nil {
			t.Fatal(err)
		}
		key := fmt.Sprintf("%s/%d", id, turn)
		if !want[key] || seen[key] {
			t.Fatal(key)
		}
		seen[key] = true
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(seen) {
		t.Fatal("missing keys")
	}
	t.Logf("read-only SQL shadow %d keys, no missing or duplicate, elapsed %v", len(seen), time.Since(shadowStart))
	createRoundMonitor(t, s)
	shadow := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": true})
	if shadow["items"] != float64(len(want)) || shadow["sha256"] != fmt.Sprintf("%x", digest.Sum(nil)) {
		t.Fatal(shadow)
	}
	if got := callTestRound(t, s, roundInspect, nil); got["code"] != "not_found" {
		t.Fatal("shadow created round", got)
	}
	now := time.Now()
	prepared := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	elapsed := time.Since(now)
	if prepared["items"] != float64(len(want)) || prepared["tasks"] != float64(len(ids)) {
		t.Fatal(prepared)
	}
	staged := map[string]bool{}
	pages := 0
	var lastTask string
	var lastTurn int64
	for {
		page := callTestRound(t, s, roundInspect, map[string]any{"limit": 7, "after_id": lastTask, "after_turn_id": lastTurn})
		pages++
		for _, v := range page["observations"].([]any) {
			row := v.(map[string]any)
			key := fmt.Sprintf("%s/%.0f", row["task_id"], row["turn_id"])
			if staged[key] || !want[key] {
				t.Fatal(key)
			}
			staged[key] = true
		}
		c, ok := page["next_cursor"].(map[string]any)
		if !ok {
			break
		}
		lastTask = c["task_id"].(string)
		lastTurn = int64(c["turn_id"].(float64))
	}
	if len(staged) != len(want) {
		t.Fatal("missing durable items", len(staged))
	}
	t.Logf("new preparation 1 tool call, atomic first/last %v, %d keys audited in %d pages, no missing or duplicate", elapsed, len(staged), pages)

}

func callTestRound(t *testing.T, s *managerWorkDB, name string, params map[string]any) map[string]any {
	t.Helper()
	args := map[string]any{"id": "monitor", "generation": 1, "run_id": "one"}
	if name != roundInspect {
		args["expected_version"] = 1
	}
	for k, v := range params {
		args[k] = v
	}
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	out, rpc := s.callWork(context.Background(), workCaller{lane: laneMonitor, incarnation: "test"}, name, raw)
	if rpc != nil {
		t.Fatal(rpc)
	}
	value := out.(map[string]any)["content"].([]map[string]any)[0]["text"].(string)
	var decoded map[string]any
	if err = json.Unmarshal([]byte(value), &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}
func createRoundMonitor(t *testing.T, s *managerWorkDB) {
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "request_id": "monitor-create", "expected_version": 0, "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"platform","generation":1,"run":{"id":"one"}}`}})
}
func TestRoundEffectRecoveryAndAuthority(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker-1", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	ctx := context.Background()
	parent := workCaller{lane: laneParent, incarnation: "direct-parent"}
	setDirect := func(version int, state string) {
		mustWork(t, s, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "direct-" + state, "expected_book_version": version, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"direct_execution": map[string]any{"state": state, "selected_by": "parent"}}}})
	}
	setDirect(1, "active")
	args["expected_book_version"] = 2
	blocked := callTestRound(t, s, roundIntent, args)
	if blocked["code"] != "conflict" {
		t.Fatal(blocked)
	}
	batch := callTestRound(t, s, roundNext, nil)
	if batch["items"].([]any)[0].(map[string]any)["action"] != "direct" {
		t.Fatal(batch)
	}
	setDirect(2, "released")
	args["expected_book_version"] = 2
	if got := callTestRound(t, s, roundIntent, args); got["code"] != "conflict" {
		t.Fatal(got)
	}
	args["expected_book_version"] = 3
	got := callTestRound(t, s, roundIntent, args)
	if got["may_attempt"] != true {
		t.Fatal(got)
	}
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	retry := callTestRound(t, resumed, roundIntent, args)
	if retry["may_attempt"] != false || retry["operation_key"] != got["operation_key"] {
		t.Fatal(retry)
	}
	args["expected_version"] = 2
	stale := callTestRound(t, resumed, roundIntent, args)
	if stale["code"] != "conflict" {
		t.Fatal(stale)
	}

	args["expected_version"] = 1
	args["proof_id"] = "receipt-1"
	if denied := callTestRound(t, resumed, roundIntent, args); denied["code"] != "conflict" {
		t.Fatal(denied)
	}
	mustWork(t, resumed, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "record-refusal", "expected_book_version": 3, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"round_nonacceptance": map[string]any{"proof_id": "receipt-1", "target": "worker-1", "operation_key": got["operation_key"], "outcome": "not_accepted", "evidence": "receiver refused before enqueue"}}}})
	args["expected_book_version"] = 4
	for _, expect := range []bool{true, false} {
		r := callTestRound(t, resumed, roundIntent, args)
		if r["may_attempt"] != expect || r["operation_key"] != got["operation_key"] {
			t.Fatal(r)
		}
	}
	evidence := map[string]any{"task_id": "a", "turn_id": 0, "settlement": map[string]any{"state": "unknown", "owner": "monitor", "evidence": "acknowledgement unavailable", "next": "read worker receipt"}}
	for i := 0; i < 2; i++ {
		if result := callTestRound(t, resumed, roundSettle, evidence); result["recorded"] != true {
			t.Fatal(result)
		}
	}
	observed := callTestRound(t, resumed, roundInspect, nil)
	if observed["unknown"] != float64(1) || observed["pending"] != float64(0) {
		t.Fatal(observed)
	}
	item := observed["observations"].([]any)[0].(map[string]any)
	if item["action_intents"].([]any)[0].(map[string]any)["operation_key"] != got["operation_key"] {
		t.Fatal(item)
	}
	// Neither the inventory nor its observation creates a user turn.
	if task := mustWork(t, resumed, "task_get", map[string]any{"id": "a"}); task["turns_total"] != float64(0) {
		t.Fatal(task)
	}
	page, err := resumed.workTasksView(ctx, workArgs{})
	if err != nil {
		t.Fatal(err)
	}
	view := page.(map[string]any)["tasks"].([]workTaskView)[0].Observation
	if view == nil || view.Owner != "monitor" || view.Evidence != "acknowledgement unavailable" || view.Next != "read worker receipt" || view.Requested != nil {
		t.Fatal(view)
	}
	version := int64(1)
	dry := false
	if _, err = resumed.work(ctx, parent, roundPrepare, workArgs{ID: "monitor", RunID: "one", Generation: 1, ExpectedVersion: &version, DryRun: &dry}); err == nil {
		t.Fatal("parent prepared monitor work")
	}
}

// Both arms use a real slot, loopback worker admission and matching final/end.
// The runner alone is local and synthetic, so these timings include neither
// remote queue pressure nor model inference.
func TestRoundWorkerWaitAndSettlement(t *testing.T) {
	for _, mode := range []string{"legacy", "platform"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			createRoundMonitor(t, s)
			ids := []string{"task-a", "task-b"}
			for _, id := range ids {
				newWorkTask(t, s, id, "create-"+id, nil)
				mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "request-" + id, "turn": map[string]any{"request": "read fixture"}})
			}
			start := time.Now()
			var first, last time.Duration
			var calls int
			if mode == "platform" {
				got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
				if got["items"] != float64(len(ids)) {
					t.Fatal(got)
				}
				first = time.Since(start)
				last = first
				calls++
			} else {
				page := mustWork(t, s, "task_list", nil)
				calls++
				if len(page["tasks"].([]any)) != 2 {
					t.Fatal(page)
				}
				for _, id := range ids {
					mustWork(t, s, "task_get", map[string]any{"id": id})
					book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
					turns := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true})
					selected := turns["turns"].([]any)[0].(map[string]any)["id"]
					mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "prepare-" + id, "expected_book_version": book["book_version"], "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"pending_turn": selected}}})
					calls += 4
					last = time.Since(start)
					if first == 0 {
						first = last
					}
				}
			}
			var waits []time.Duration
			for i, id := range ids {
				turnID := int64(i + 1)
				var key string
				if mode == "platform" {
					batch := callTestRound(t, s, roundNext, map[string]any{"limit": 1})
					entry := batch["items"].([]any)[0].(map[string]any)
					if entry["task_id"] != id || int64(entry["turn_id"].(float64)) != turnID {
						t.Fatal(entry)
					}
				}
				call := func(name string, fields map[string]any) map[string]any {
					if mode == "platform" && name == "turn_dispatch" {
						if key == "" {
							book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
							intent := callTestRound(t, s, roundIntent, map[string]any{"task_id": id, "turn_id": turnID, "action": "assign", "operation_target": fields["operation_target"], "claim_token": fields["claim_token"], "task_version": fields["expected_version"], "expected_turn_version": fields["expected_turn_version"], "expected_book_version": book["book_version"]})
							if intent["may_attempt"] != true {
								t.Fatal(intent)
							}
							key = intent["operation_key"].(string)
						}
						fields["operation_key"] = key
					}
					return mustWork(t, s, name, fields)
				}
				answer := dispatchFixtureTurn(t, s, call, id, "dispatch-"+id, turnID, "read fixture")
				waits = append(waits, answer.acceptedAt.Sub(start))
				answerWorkTurn(t, s, id, "dispatch-"+id, turnID, answer)
				if mode == "platform" {
					done := callTestRound(t, s, roundSettle, map[string]any{"task_id": id, "turn_id": turnID, "settlement": map[string]any{"state": "accepted", "owner": "worker", "evidence": answer.FinalAnswer, "next": "review the result"}})
					if done["recorded"] != true {
						t.Fatal(done)
					}
				}
			}
			t.Logf("%s preparation calls=%d, first/last durable intent=%v/%v, loopback worker receipt waits=%v longest=%v", mode, calls, first, last, waits, waits[len(waits)-1])
		})
	}
}

func TestRoundRollbackRefusesAnAmbiguousSend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "a", "create-a", nil)
	appendResult := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "original request"}, "request_id": "submit"})
	id := appendResult["turn"].(map[string]any)["id"]
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "a", "turn_id": id, "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": "read fixture"}})
	task := mustWork(t, s, "task_get", map[string]any{"id": "a"})
	grant := callTestRound(t, s, roundIntent, map[string]any{"task_id": "a", "turn_id": id, "task_version": 1, "expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"], "claim_token": claim["claim_token"], "action": "assign", "operation_target": "worker-a"})
	if grant["may_attempt"] != true {
		t.Fatal(grant)
	}
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "expected_version": 1, "request_id": "rollback", "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"legacy","generation":2}`}})
	send := map[string]any{"task_id": "a", "turn_id": id, "request_id": "old-attempt", "claim_token": claim["claim_token"], "operation_key": grant["operation_key"], "operation_target": "worker-a", "dispatch_state": "intended"}
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
	if r := callTestRound(t, s, roundNext, nil); r["code"] != "conflict" {
		t.Fatal(r)
	}
	if r := callTestRound(t, s, roundInspect, nil); r["pending"] != float64(1) {
		t.Fatal(r)
	}
	proof := map[string]any{"operation_key": grant["operation_key"], "target": "worker-a", "proof_id": "refusal", "outcome": "not_accepted", "evidence": "fixture receiver refused before enqueue"}
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "audit", "expected_book_version": 1, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"round_nonacceptance": proof}}})
	send["observed"] = "not_accepted"
	send["proof_id"] = "refusal"
	send["expected_book_version"] = 2
	send["request_id"] = "recovered"
	got := mustWork(t, s, "turn_dispatch", send)
	if got["operation_key"] != grant["operation_key"] {
		t.Fatal(got)
	}
	send["request_id"] = "duplicate-proof"
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
}

func TestRoundPartialInventoryAndFairBatches(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	for _, id := range []string{"a", "b", "c"} {
		newWorkTask(t, s, id, "make-"+id, nil)
	}
	for i := 0; i < 3; i++ {
		mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "fixture"}, "request_id": fmt.Sprintf("turn-%d", i)})
	}
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TEMP TRIGGER fail_inventory BEFORE INSERT ON sp_work_round_item WHEN NEW.task='b' BEGIN SELECT RAISE(ABORT,'fixture'); END")
	if err != nil {
		t.Fatal(err)
	}
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["code"] != "storage_error" {
		t.Fatal(got)
	}
	if got := callTestRound(t, s, roundInspect, nil); got["code"] != "not_found" {
		t.Fatal("partial inventory survived", got)
	}
	if _, err = db.Exec("DROP TRIGGER fail_inventory"); err != nil {
		t.Fatal(err)
	}
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(5) {
		t.Fatal(got)
	}
	mustWork(t, s, "task_delete", map[string]any{"id": "b", "request_id": "retire-b", "expected_version": 1})
	batch := callTestRound(t, s, roundNext, map[string]any{"limit": 6})["items"].([]any)
	if len(batch) != 3 {
		t.Fatal("a task monopolized the batch", batch)
	}
	for i, v := range batch {
		item := v.(map[string]any)
		if item["task_id"] != []string{"a", "b", "c"}[i] {
			t.Fatal(item)
		}
		outcome := "observing"
		if item["task_id"] == "b" {
			if item["error"].(map[string]any)["code"] != "not_found" {
				t.Fatal(item)
			}
			outcome = "unknown"
		}
		settled := callTestRound(t, s, roundSettle, map[string]any{"task_id": item["task_id"], "turn_id": item["turn_id"], "settlement": map[string]any{"state": outcome, "owner": "monitor", "evidence": "fixture observation", "next": "reconcile original record"}})
		if settled["recorded"] != true {
			t.Fatal(settled)
		}
	}
	pending := callTestRound(t, s, roundNext, nil)["items"].([]any)
	if len(pending) != 1 || pending[0].(map[string]any)["turn_id"] != float64(2) {
		t.Fatal(pending)
	}
	audit := callTestRound(t, s, roundInspect, nil)
	if audit["unknown"] != float64(1) || audit["pending"] != float64(2) {
		t.Fatal(audit)
	}
}

func TestRoundInheritsActualDirectHold(t *testing.T) {
	if !isWorkTool("task_direct_claim") {
		t.Skip("slot version predates the direct writer")
	}
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	grant := callTestRound(t, s, roundIntent, args)
	if grant["may_attempt"] != true {
		t.Fatal(grant)
	}
	result, rpc := s.callWork(context.Background(), workCaller{lane: laneParent, incarnation: "direct-parent"}, "task_direct_claim", json.RawMessage(`{"task_id":"a","request_id":"claim-a","selection_id":"selection","expected_version":1,"basis":"user direct request"}`))
	if rpc != nil {
		t.Fatal(rpc)
	}
	var claim struct {
		Task struct {
			Intents []roundEffect `json:"action_intents"`
		} `json:"task"`
	}
	payload := result.(map[string]any)["content"].([]map[string]any)[0]["text"].(string)
	if err := json.Unmarshal([]byte(payload), &claim); err != nil || len(claim.Task.Intents) != 1 || claim.Task.Intents[0].Key != grant["operation_key"] {
		t.Fatal(payload, err)
	}
	if denied := callTestRound(t, s, roundIntent, args); denied["code"] != "conflict" {
		t.Fatal(denied)
	}
	batch := callTestRound(t, s, roundNext, nil)["items"].([]any)
	if batch[0].(map[string]any)["action"] != "direct" {
		t.Fatal(batch)
	}
}

// A person's unstarted review answer comes ahead of other open turns in a
// round. The turn's own origin says it is one, so this holds whether or not the
// wake reached the monitor lane — the case the round exists to catch.
func TestRoundPutsAnUnstartedReviewAnswerFirst(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	for _, id := range []string{"a", "b"} {
		newWorkTask(t, s, id, "make-"+id, nil)
		mustWork(t, s, "turn_append", map[string]any{"task_id": id, "turn": map[string]any{"request": "fixture"}, "request_id": "turn-" + id})
	}
	answered := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='b'")["id"].(int64)
	workExec(t, s, "INSERT INTO sp_work_turn_origin (turn_id,origin,source_id,author) VALUES (?,?,?,?)",
		answered, workTurnOriginReviewAnswer, "app-req-1", "user-1")

	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(2) {
		t.Fatal(got)
	}
	batch := callTestRound(t, s, roundNext, map[string]any{"limit": 1})["items"].([]any)
	if len(batch) != 1 || batch[0].(map[string]any)["task_id"] != "b" {
		t.Fatalf("the first item = %v, want the task holding the review answer", batch)
	}
}
