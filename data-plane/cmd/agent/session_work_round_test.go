package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func callTestRound(t *testing.T, s *managerWorkDB, name string, params map[string]any) map[string]any {
	t.Helper()
	if params == nil {
		params = map[string]any{}
	}
	raw, err := json.Marshal(params)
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

// reserveLikeAnEarlierImage leaves the two rows an earlier image wrote when its
// monitor reserved an assignment. This image never writes them, so a fixture
// that needs a slot carrying one has to put it there itself.
func reserveLikeAnEarlierImage(t *testing.T, s *managerWorkDB, task string, turn int64, target string) string {
	t.Helper()
	key := receiptDigest("fixture", task, turn, "assign", target)
	workExec(t, s, "INSERT INTO sp_work_round_effect VALUES(?,?,'assign',?,?)", task, turn, target, key)
	workExec(t, s, `INSERT INTO sp_work_round_permit(operation_key,monitor,generation,run,monitor_version,task_version,book_version)
	 VALUES(?,'monitor',1,'one',1,1,1)`, key)
	return key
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
	newWorkTask(t, db, "reserved", "create-reserved", nil)
	reserveLikeAnEarlierImage(t, db, "reserved", 0, "worker-1")
	if !containsString(laneNames(t, db, workCaller{lane: laneMonitor, incarnation: "m1"}), roundInspect) {
		t.Fatal("the monitor lane lost its reservation ledger along with the settlement call")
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

// Nothing adds to the ledger any more, so a slot without a reservation has
// nothing to read and is not shown the call. A client holding an older list
// still gets the empty ledger rather than a refusal.
func TestTheReservationLedgerIsListedOnlyWhereItHoldsSomething(t *testing.T) {
	db, _ := newTestManagerWorkDB(t)
	monitor := workCaller{lane: laneMonitor, incarnation: "m1"}
	newWorkTask(t, db, "a", "create-a", nil)
	if names := laneNames(t, db, monitor); containsString(names, roundInspect) {
		t.Fatalf("an empty ledger is offered: %v", names)
	}
	if empty := callTestRound(t, db, roundInspect, nil); empty["reserved"] != float64(0) {
		t.Fatalf("the unlisted call = %v, want an empty ledger", empty)
	}
	reserveLikeAnEarlierImage(t, db, "a", 0, "worker-1")
	if names := laneNames(t, db, monitor); !containsString(names, roundInspect) {
		t.Fatalf("a reservation to reconcile is hidden: %v", names)
	}
}

// A reservation an earlier image made is still there after a restart, still
// readable with what became of it, and it is the monitor lane's to read.
func TestAnEarlierReservationSurvivesARestart(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	key := reserveLikeAnEarlierImage(t, s, "a", 0, "worker-1")
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	observed := callTestRound(t, resumed, roundInspect, nil)
	if observed["reserved"] != float64(1) || observed["uncollected"] != float64(1) {
		t.Fatalf("the audit lost the uncollected reservation: %v", observed)
	}
	item := observed["reservations"].([]any)[0].(map[string]any)
	if item["action_intents"].([]any)[0].(map[string]any)["operation_key"] != key {
		t.Fatal(item)
	}
	parent := workCaller{lane: laneParent, incarnation: "direct-parent"}
	if _, err = resumed.work(context.Background(), parent, roundInspect, workArgs{}); err == nil {
		t.Fatal("the parent lane read the monitor's reservation ledger")
	}
}

// The ledger pages on the two ids of the row the previous page ended on, and
// every reservation is met exactly once.
func TestTheReservationLedgerPages(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	for _, id := range []string{"a", "b", "c"} {
		newWorkTask(t, s, id, "create-"+id, nil)
		reserveLikeAnEarlierImage(t, s, id, 0, "worker-"+id)
	}
	var got []string
	params := map[string]any{"limit": 1}
	for {
		page := callTestRound(t, s, roundInspect, params)
		for _, row := range page["reservations"].([]any) {
			got = append(got, row.(map[string]any)["task_id"].(string))
		}
		next, more := page["next_cursor"].(map[string]any)
		if !more {
			break
		}
		params["after_id"], params["after_turn_id"] = next["task_id"], next["turn_id"]
	}
	if strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("pages = %v", got)
	}
}

// A send that meets an earlier reservation is refused until the receiver's own
// refusal is on record, and one recorded refusal lets out exactly one send.
func TestAReservedAssignmentGoesOutOnlyOnARecordedRefusal(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	appendResult := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "original request"}, "request_id": "submit"})
	id := appendResult["turn"].(map[string]any)["id"]
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "a", "turn_id": id, "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": "read fixture"}})
	key := reserveLikeAnEarlierImage(t, s, "a", int64(id.(float64)), "worker-a")
	send := map[string]any{"task_id": "a", "turn_id": id, "request_id": "old-attempt", "claim_token": claim["claim_token"], "operation_key": key, "operation_target": "worker-a", "dispatch_state": "intended"}
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
	// A key of the caller's own does not walk around the reservation either.
	send["operation_key"], send["request_id"] = "another-key", "walk-around"
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
	if r := callTestRound(t, s, roundInspect, nil); r["reserved"] != float64(1) || len(r["reservations"].([]any)) != 1 {
		t.Fatal(r)
	}
	send["operation_key"] = key
	send["observed"] = "not_accepted"
	send["proof_id"] = "refusal"
	send["expected_book_version"] = mustWork(t, s, "task_get", map[string]any{"id": "a"})["book_version"]
	send["request_id"] = "recovered"
	if got := mustWork(t, s, "turn_dispatch", send); got["operation_key"] != key {
		t.Fatal(got)
	}
	send["request_id"] = "duplicate-proof"
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
}

// A task nobody reserved is sent the ordinary way: the guard has nothing to say
// about it, and no row about a monitor is needed for it.
func TestAnUnreservedAssignmentNeedsNoMonitorRow(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "original request"}, "request_id": "submit"})["turn"].(map[string]any)["id"]
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "a", "turn_id": turn, "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": "read fixture"}})
	got := mustWork(t, s, "turn_dispatch", map[string]any{"task_id": "a", "turn_id": turn, "request_id": "send", "claim_token": claim["claim_token"], "operation_key": "mine", "operation_target": "worker-a", "dispatch_state": "intended"})
	if got["operation_key"] != "mine" {
		t.Fatal(got)
	}
}

func TestRoundInheritsActualDirectHold(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	key := reserveLikeAnEarlierImage(t, s, "a", 0, "worker")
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
	if err := json.Unmarshal([]byte(payload), &claim); err != nil || len(claim.Task.Intents) != 1 || claim.Task.Intents[0].Key != key {
		t.Fatal(payload, err)
	}
	// Still walked: what a hold stops is the send, not the reading.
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
