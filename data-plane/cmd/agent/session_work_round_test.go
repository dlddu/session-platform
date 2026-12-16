package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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

// A round ends on its last page, not on a per-item write. The call that
// recorded one is not on any lane's list, no listed tool sends a monitor to it,
// nothing dispatches it, and a monitor still holding the older list is told
// what is true rather than "unknown tool".
func TestRoundSettlementIsNeitherOfferedNorCallable(t *testing.T) {
	db, h := newTestManagerWorkDB(t)
	for _, caller := range []workCaller{{lane: laneMonitor, incarnation: "m1"}, {lane: laneParent, incarnation: "p1"}, {}} {
		for _, definition := range managerWorkDBToolDefinitions(true, caller) {
			name, _ := definition["name"].(string)
			text, _ := definition["description"].(string)
			if name == roundSettleTool {
				t.Fatalf("the %q lane is still offered %s", caller.lane, roundSettleTool)
			}
			if strings.Contains(text, roundSettleTool) {
				t.Fatalf("%s's description still sends a monitor to %s", name, roundSettleTool)
			}
		}
	}
	if isWorkTool(roundSettleTool) || isRoundTool(roundSettleTool) {
		t.Fatalf("%s is still dispatched", roundSettleTool)
	}
	if !containsString(laneNames(t, db, workCaller{lane: laneMonitor, incarnation: "m1"}), roundIntent) {
		t.Fatal("the monitor lane lost its reservation call along with the settlement call")
	}
	resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": roundSettleTool, "arguments": map[string]any{}})
	if resp.Error == nil {
		t.Fatalf("%s = %+v, want a refusal", roundSettleTool, resp.Result)
	}
	if strings.Contains(resp.Error.Message, "unknown tool") {
		t.Fatalf("%s = %q, want the real answer rather than \"unknown tool\"", roundSettleTool, resp.Error.Message)
	}
	if !strings.Contains(resp.Error.Message, workRemovedToolSuccessor(roundSettleTool)) {
		t.Fatalf("%s = %q, want it to carry the answer", roundSettleTool, resp.Error.Message)
	}
}

func TestRoundEffectRecoveryAndAuthority(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker-1", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	ctx := context.Background()
	parent := workCaller{lane: laneParent, incarnation: "direct-parent"}
	// The direct hold is the selection record's, not a note's: it is taken and
	// released through the parent's own calls (session_work_direct.go). While
	// it is held no reservation may be made, and the task is still walked —
	// what the hold stops is the send, not the reading.
	if isWorkTool(directClaimTool) {
		if _, rpc := s.callWork(ctx, parent, directClaimTool,
			[]byte(`{"task_id":"a","request_id":"hold-a","selection_id":"sel","expected_version":1,"basis":"user direct request"}`)); rpc != nil {
			t.Fatal(rpc)
		}
		if blocked := callTestRound(t, s, roundIntent, args); blocked["code"] != "conflict" {
			t.Fatalf("a held task was cleared to send: %v", blocked)
		}
		if got := roundWalk(t, s, 20); len(got) != 1 || got[0] != "a/0" {
			t.Fatalf("walk = %v", got)
		}
		if _, rpc := s.callWork(ctx, parent, directReleaseTool,
			[]byte(`{"task_id":"a","request_id":"free-a","expected_direct_version":1,"reason":"done","next_action":"monitor continues"}`)); rpc != nil {
			t.Fatal(rpc)
		}
	}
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

	// A refused hop is retried on the slot's own records: the reservation this
	// round made, and no worker receipt on any turn carrying its key. The proof
	// id is consumed once, so the same refusal grants exactly one more send.
	args["expected_version"] = 1
	args["proof_id"] = "receipt-1"
	for _, expect := range []bool{true, false} {
		r := callTestRound(t, resumed, roundIntent, args)
		if r["may_attempt"] != expect || r["operation_key"] != got["operation_key"] {
			t.Fatalf("proof replay expected may_attempt=%v: %v", expect, r)
		}
	}
	// A different proof id is a different refusal and gets its own single grant.
	args["proof_id"] = "receipt-2"
	if r := callTestRound(t, resumed, roundIntent, args); r["may_attempt"] != true {
		t.Fatalf("a second recorded refusal was not honoured: %v", r)
	}
	// The reservation is what the audit page carries — the round records no
	// reading of its own beside it.
	observed := callTestRound(t, resumed, roundInspect, nil)
	item := observed["reservations"].([]any)[0].(map[string]any)
	if item["action_intents"].([]any)[0].(map[string]any)["operation_key"] != got["operation_key"] {
		t.Fatal(item)
	}
	if observed["reserved"] != float64(1) || observed["uncollected"] != float64(1) {
		t.Fatalf("the audit lost the uncollected reservation: %v", observed)
	}
	// Reserving creates no user turn.
	if task := mustWork(t, resumed, "task_get", map[string]any{"id": "a"}); task["turns_total"] != float64(0) {
		t.Fatal(task)
	}
	page, err := resumed.workTasksView(ctx, workArgs{})
	if err != nil {
		t.Fatal(err)
	}
	// The work view is the task's own record. A round adds no second answer to
	// it, so a reader of the task cannot find a stale verdict beside it.
	raw, err := json.Marshal(page.(map[string]any)["tasks"].([]workTaskView)[0])
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("monitor_observation")) {
		t.Fatalf("the work view still carries a round's own observation: %s", raw)
	}
	version := int64(1)
	zero := int64(0)
	if _, err = resumed.work(ctx, parent, roundIntent, workArgs{ID: "monitor", RunID: "one", Generation: 1,
		ExpectedVersion: &version, TaskID: "a", TurnID: &zero, Action: "assign", OperationTarget: "worker-1",
		TaskVersion: 1, ExpectedTurnVersion: &version, ExpectedBookVersion: &version}); err == nil {
		t.Fatal("the parent lane reserved monitor work")
	}
}

// Both arms use a real slot, loopback worker admission and matching final/end.
// The runner alone is local and synthetic, so these timings include neither
// remote queue pressure nor model inference.
func TestRoundWorkerWaitAndAdmission(t *testing.T) {
	for _, mode := range []string{"legacy", "platform"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			// An existing slot still carries the retired bookkeeping until its
			// owner converts it; the live schema does not build it any more.
			unmigratedSlot(t, s)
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
				if got := roundWalk(t, s, 20); len(got) != len(ids) {
					t.Fatalf("walk = %v", got)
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
					// The walk is the round: this task's own open page names
					// the turn, read straight off the record.
					page := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true, "limit": 1})
					entry := page["turns"].([]any)[0].(map[string]any)
					if int64(entry["id"].(float64)) != turnID {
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
					// The worker's receipt on its own turn is what says the
					// instruction landed, and asking the round to send the same
					// assignment again is refused on that record.
					if ticket := workRow(t, s, "SELECT ticket FROM sp_work_turn_admin WHERE turn_id=?", turnID)["ticket"]; ticket == nil || ticket == "" {
						t.Fatalf("%s kept no worker receipt on turn %d", id, turnID)
					}
					book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
					again := callTestRound(t, s, roundIntent, map[string]any{"task_id": id, "turn_id": turnID, "action": "assign", "operation_target": "worker-" + id, "task_version": 1, "expected_turn_version": 1, "expected_book_version": book["book_version"]})
					if again["may_attempt"] != false && again["code"] != "conflict" {
						t.Fatalf("%s was cleared to send its instruction a second time: %v", id, again)
					}
				}
			}
			t.Logf("%s preparation calls=%d, first/last durable intent=%v/%v, loopback worker receipt waits=%v longest=%v", mode, calls, first, last, waits, waits[len(waits)-1])
		})
	}
}

func TestRoundRollbackRefusesAnAmbiguousSend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "a", "create-a", nil)
	appendResult := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "original request"}, "request_id": "submit"})
	id := appendResult["turn"].(map[string]any)["id"]
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "a", "turn_id": id, "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": "read fixture"}})
	task := mustWork(t, s, "task_get", map[string]any{"id": "a"})
	grant := callTestRound(t, s, roundIntent, map[string]any{"task_id": "a", "turn_id": id, "task_version": 1, "expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"], "claim_token": claim["claim_token"], "action": "assign", "operation_target": "worker-a"})
	if grant["may_attempt"] != true {
		t.Fatal(grant)
	}
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "expected_version": 1, "request_id": "rollback", "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"legacy","generation":2}`}})
	send := map[string]any{"task_id": "a", "turn_id": id, "request_id": "old-attempt", "claim_token": claim["claim_token"], "operation_key": grant["operation_key"], "operation_target": "worker-a", "dispatch_state": "intended"}
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
	// The ledger is still readable during the rollback, and the reservation the
	// refused send hangs off is exactly what it carries.
	if r := callTestRound(t, s, roundInspect, nil); r["reserved"] != float64(1) || len(r["reservations"].([]any)) != 1 {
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

func TestRoundInheritsActualDirectHold(t *testing.T) {
	if !isWorkTool("task_direct_claim") {
		t.Skip("slot version predates the direct writer")
	}
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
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
	// Still walked, still unreservable.
	if got := roundWalk(t, s, 20); len(got) != 1 || got[0] != "a/0" {
		t.Fatalf("walk = %v", got)
	}
}

// The backstop survives the narrower round. A person's submitted review answer
// receives the task as planned in the transaction that stores their words, so
// the task the answer notice may have missed is in the next round's scope by
// the time the round looks — and its unstarted answer turn still comes first.
// This is the one path the planned/running filter could have cut, so it is
// asserted on the real review-answer write rather than on a hand-made origin row.
func TestARoundStillCatchesASubmittedReviewAnswer(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	// Another planned task so "the answer comes first" is a real ordering
	// rather than the only item there was.
	newWorkTask(t, s, "other", "make-other", nil)
	mustWork(t, s, "turn_append", map[string]any{"task_id": "other", "request_id": "ask-other", "turn": map[string]any{"request": "fixture"}})

	newWorkTask(t, s, "asked", "make-asked", map[string]any{"status": workStatusReview})
	if status := workRow(t, s, "SELECT status FROM sp_work_tasks WHERE id='asked'")["status"]; status != workStatusReview {
		t.Fatalf("fixture did not reach review: %v", status)
	}
	// While it is at review the walk does not reach it: task_list is asked for
	// the planned and the running work only.
	for _, key := range roundWalk(t, s, 20) {
		if strings.HasPrefix(key, "asked/") {
			t.Fatalf("a task at review was walked: %v", key)
		}
	}

	// The person submits. The same transaction takes the task out of review.
	if _, _, err := storeReviewAnswer(t, s, "app-answer-1", "asked", "권한이 붙었다", nil); err != nil {
		t.Fatal(err)
	}
	if status := workRow(t, s, "SELECT status FROM sp_work_tasks WHERE id='asked'")["status"]; status != workStatusPlanned {
		t.Fatalf("a submitted review answer left the task at %v, want %s", status, workStatusPlanned)
	}

	// So the next round sees it, and the unstarted answer turn is served first.
	found := false
	for _, key := range roundWalk(t, s, 20) {
		if strings.HasPrefix(key, "asked/") && key != "asked/0" {
			found = true
		}
	}
	if !found {
		t.Fatal("the walk did not reach the answered task's open turn")
	}
}
