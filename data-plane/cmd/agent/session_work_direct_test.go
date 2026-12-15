package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// directWork calls one work tool as one named lane, filling the compare-and-swap
// counters a write needs when the test is about something else. It goes through
// callWork rather than the MCP handler, so what comes back is the tool's own
// answer or its own refusal; the refusals that happen in front of the arguments
// are reached through laneTool instead (session_work_lane_test.go).
func directWork(t *testing.T, s *managerWorkDB, caller workCaller, name string,
	args map[string]any) (map[string]any, string) {
	t.Helper()
	fillWorkCASArgs(t, s, name, args)
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	out, rpcErr := s.callWork(context.Background(), caller, name, raw)
	if rpcErr != nil {
		t.Fatalf("%s: JSON-RPC error %+v", name, rpcErr)
	}
	result := out.(map[string]any)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(result["content"].([]map[string]any)[0]["text"].(string)), &decoded); err != nil {
		t.Fatal(err)
	}
	if result["isError"] == true {
		code, _ := decoded["code"].(string)
		return decoded, code
	}
	return decoded, ""
}

func mustDirectWork(t *testing.T, s *managerWorkDB, caller workCaller, name string, args map[string]any) map[string]any {
	t.Helper()
	decoded, code := directWork(t, s, caller, name, args)
	if code != "" {
		t.Fatalf("%s as %q: %s %v", name, caller.lane, code, decoded["error"])
	}
	return decoded
}

// seedDirectTask creates one planned task through the monitor lane, which is the
// lane that owns the records before anybody selects anything.
func seedDirectTask(t *testing.T, s *managerWorkDB, monitor workCaller, id string) map[string]any {
	t.Helper()
	return mustDirectWork(t, s, monitor, "task_put", map[string]any{
		"id": id, "request_id": "seed-" + id, "expected_version": 0,
		"task": map[string]any{"session_id": "worker-1", "title": "작업 " + id,
			"description": "목적", "completion_criteria": "PR 머지", "status": workStatusPlanned},
	})["task"].(map[string]any)
}

func claimArgs(taskID, requestID, selection string, version int64) map[string]any {
	return map[string]any{"task_id": taskID, "request_id": requestID, "selection_id": selection,
		"expected_version": version, "basis": "사용자가 이 작업을 직접 진행해 달라고 했다"}
}

func taskVersion(t *testing.T, task map[string]any) int64 {
	t.Helper()
	version, ok := task["version"].(float64)
	if !ok {
		t.Fatalf("task has no version: %v", task)
	}
	return int64(version)
}

// putStatusArgs is a task_put that only renames the task, so a test can prove
// *who may write* without also arguing about which status transitions are legal
// (session_work_transitions.go owns that). It carries the version off the task
// it was read from, so the write under test fails on the boundary rather than
// on a counter.
func putStatusArgs(task map[string]any, id, requestID, title string) map[string]any {
	version, _ := task["version"].(float64)
	return map[string]any{"id": id, "request_id": requestID,
		"expected_version": int64(version),
		"task": map[string]any{"session_id": task["session_id"], "title": title,
			"description": task["description"], "completion_criteria": task["completion_criteria"],
			"status": task["status"]},
	}
}

// TestDirectMovesOneTasksWritesAndLeavesEveryOtherAlone is the single-writer
// property, which is the whole point: the right to write one task moves to the
// parent lane, it is never held twice, and no other task changes hands (AC-N17).
func TestDirectMovesOneTasksWritesAndLeavesEveryOtherAlone(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	selected := seedDirectTask(t, db, monitor, "task-a")
	other := seedDirectTask(t, db, monitor, "task-b")

	// Before any selection the parent writes nothing, and the refusal says which
	// call takes one.
	_, code := directWork(t, db, parent, "task_put", putStatusArgs(selected, "task-a", "p-early", "모르는 사이에"))
	if code != "conflict" {
		t.Fatalf("an unselected task_put = %q, want conflict", code)
	}

	claim := mustDirectWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, selected)))
	hold := claim["direct"].(map[string]any)
	if hold["state"] != directStateHeld || hold["holder_lane"] != laneParent {
		t.Fatalf("claim did not put the parent in the writer role: %v", hold)
	}
	if hold["generation"].(float64) != 1 {
		t.Fatalf("first generation = %v, want 1", hold["generation"])
	}

	// The parent now writes the selected task.
	renamed := mustDirectWork(t, db, parent, "task_put",
		putStatusArgs(selected, "task-a", "p-1", "부모가 직접 쓴 제목"))["task"].(map[string]any)
	if renamed["title"] != "부모가 직접 쓴 제목" {
		t.Fatalf("the parent's write did not land: %v", renamed)
	}

	// And the monitor does not — on this task, and on this task only.
	denied, code := directWork(t, db, monitor, "task_put",
		putStatusArgs(renamed, "task-a", "m-1", "모니터가 끼어든 제목"))
	if code != "conflict" {
		t.Fatalf("the monitor writing a selected task = %q, want conflict", code)
	}
	for _, want := range []string{"sel-1", directGetTool} {
		if !strings.Contains(denied["error"].(string), want) {
			t.Errorf("the monitor's refusal does not name %q: %v", want, denied["error"])
		}
	}
	// Every other task is exactly as it was: the monitor writes it, the parent
	// cannot. A selection moves one task, not a lane.
	mustDirectWork(t, db, monitor, "task_put", putStatusArgs(other, "task-b", "m-2", "모니터의 다른 작업"))
	if _, code := directWork(t, db, parent, "task_put",
		putStatusArgs(other, "task-b", "p-2", "부모가 넘본 다른 작업")); code != "conflict" {
		t.Fatalf("the parent writing an unselected task = %q, want conflict", code)
	}
}

// TestDirectUnlocksSixWritesAndNoMore pins the set. A selection is not a lane
// promotion: the calls where a person's judgement is recorded, and the ones
// that are not about one task at all, stay the monitor's whatever is selected.
// The completion verdict is not one of those — it is the monitor's judgement
// about a result, made on one named task, which is exactly the shape a
// selection moves.
func TestDirectUnlocksSevenWritesAndNoMore(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")
	mustDirectWork(t, db, parent, directClaimTool, claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, task)))

	// Seven since the completion verdict became its own call: it is a write
	// about one named task, so a selection moves it with the rest.
	if len(directUnlockedWrites) != 7 {
		t.Fatalf("a selection unlocks %d calls, want the seven it is documented to", len(directUnlockedWrites))
	}
	for _, name := range directUnlockedWrites {
		if !isWorkLedgerWrite(name) {
			t.Errorf("%s is unlocked but is not a record write", name)
		}
		if isLaneOnlyLedgerWrite(name) {
			t.Errorf("%s is both unlocked and lane-only", name)
		}
	}
	// task_delete retires an id for good and the three review calls are where a
	// person's decision is written (AC-N15); none is reachable while holding a
	// selection, and the refusal arrives before the arguments are read.
	for _, name := range []string{"task_delete", taskReviewOpenTool, taskReviewResumeTool,
		taskReviewCompleteTool, monitorPutTool, monitorDeleteTool, taskCancelBackfillTool} {
		if !isLaneOnlyLedgerWrite(name) {
			t.Errorf("%s should be settled on the lane alone", name)
		}
		if _, refusal := laneTool(t, db, parent, name, map[string]any{"task_id": "task-a", "id": "task-a"}); refusal == "" {
			t.Errorf("%s was not refused on the lane while a selection was held", name)
		}
	}
}

// TestOnlyOneDirectIsHeldAtATime: the second selection is refused by name, and
// the database itself holds the invariant rather than the Go check alone.
func TestOnlyOneDirectIsHeldAtATime(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	first := seedDirectTask(t, db, monitor, "task-a")
	second := seedDirectTask(t, db, monitor, "task-b")
	mustDirectWork(t, db, parent, directClaimTool, claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, first)))

	refused, code := directWork(t, db, parent, directClaimTool,
		claimArgs("task-b", "claim-2", "sel-2", taskVersion(t, second)))
	if code != "conflict" {
		t.Fatalf("a second selection = %q, want conflict", code)
	}
	for _, want := range []string{"task-a", "sel-1", directReleaseTool} {
		if !strings.Contains(refused["error"].(string), want) {
			t.Errorf("the refusal does not name %q: %v", want, refused["error"])
		}
	}
	if held := workRow(t, db, "SELECT count(*) AS n FROM sp_work_direct WHERE state='held'"); held["n"].(int64) != 1 {
		t.Fatalf("held direct-hold rows = %v, want exactly 1", held["n"])
	}
	// Claiming a task that does not exist is a missing task, not a selection.
	if _, code := directWork(t, db, parent, directClaimTool,
		claimArgs("task-nope", "claim-3", "sel-3", 1)); code != "not_found" {
		t.Fatalf("claiming an unknown task = %q, want not_found", code)
	}
	// And a selection is made on the task the person is actually looking at.
	if _, code := directWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-4", "sel-1", 99)); code != "conflict" {
		t.Fatalf("a stale expected_version = %q, want conflict", code)
	}
}

// TestDirectClaimInheritsWorkAlreadyInFlight is the inheritance: an assignment
// that has already left is continued, not sent again. The parent receives the
// turn with what its dispatch record already says, its claim token is reissued
// so the monitor's stops working, and started_at is not rewritten into the time
// it was taken over.
func TestDirectClaimInheritsWorkAlreadyInFlight(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")

	turn := mustDirectWork(t, db, monitor, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "m-append", "expected_version": taskVersion(t, task),
		"turn": map[string]any{"request": "이 작업을 진행해줘"},
	})["turn"].(map[string]any)
	turnID := int64(turn["id"].(float64))

	// The monitor takes the turn and records that an assignment went out.
	taken := mustDirectWork(t, db, monitor, "turn_patch", map[string]any{
		"task_id": "task-a", "request_id": "m-take", "turn_id": turnID,
		"turn": map[string]any{"started_at": "2026-12-03T10:00:00Z", "session_seq": 7},
	})
	monitorToken := taken["claim_token"].(string)
	if monitorToken == "" {
		t.Fatal("taking a turn did not mint a claim token")
	}
	mustDirectWork(t, db, monitor, "turn_dispatch", map[string]any{
		"task_id": "task-a", "request_id": "m-dispatch", "turn_id": turnID,
		"claim_token": monitorToken, "operation_key": "op-1", "operation_target": "worker-1",
		"dispatch_state": dispatchDispatched,
	})

	fresh := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	claim := mustDirectWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, fresh)))

	inflight := claim["inflight"].([]any)
	if len(inflight) != 1 {
		t.Fatalf("inflight turns = %d, want the one that is open", len(inflight))
	}
	got := inflight[0].(map[string]any)
	if int64(got["turn_id"].(float64)) != turnID || got["had_claim"] != true {
		t.Fatalf("the open turn did not come back as taken: %v", got)
	}
	// What already left is reported, so the parent continues it rather than
	// dispatching a second time.
	if got["operation_key"] != "op-1" || got["operation_target"] != "worker-1" ||
		got["dispatch_state"] != dispatchDispatched {
		t.Fatalf("the dispatch record was not handed over: %v", got)
	}
	if got["started_at"] != "2026-12-03T10:00:00Z" {
		t.Fatalf("started_at = %v; a handover is not a restart", got["started_at"])
	}
	if got["session_seq"].(float64) != 7 {
		t.Fatalf("session_seq = %v, want the seq it was accepted at", got["session_seq"])
	}

	// The token moved. The monitor's no longer holds the turn, and the parent's
	// does — so of the two lanes exactly one can act for this assignment.
	parentToken := got["claim_token"].(string)
	if parentToken == "" || parentToken == monitorToken {
		t.Fatalf("the claim token was not reissued: %q (was %q)", parentToken, monitorToken)
	}
	if live := liveClaimToken(t, db, turnID); live != parentToken {
		t.Fatalf("the live token is %q, want the reissued %q", live, parentToken)
	}
	stale, code := directWork(t, db, parent, "turn_dispatch", map[string]any{
		"task_id": "task-a", "request_id": "p-stale", "turn_id": turnID,
		"claim_token": monitorToken, "operation_key": "op-1", "operation_target": "worker-1",
		"dispatch_state": dispatchDispatched,
	})
	if code != "conflict" || !strings.Contains(stale["error"].(string), "claim_token") {
		t.Fatalf("the monitor's old token still acts for the turn: %q %v", code, stale["error"])
	}
	// Re-dispatching the same key and target with the inherited token is the
	// continuation, and it is not a second assignment.
	mustDirectWork(t, db, parent, "turn_dispatch", map[string]any{
		"task_id": "task-a", "request_id": "p-continue", "turn_id": turnID,
		"claim_token": parentToken, "operation_key": "op-1", "operation_target": "worker-1",
		"dispatch_state": dispatchDispatched,
	})
	if n := workRow(t, db, "SELECT count(*) AS n FROM sp_work_turn_admin WHERE turn_id=?", turnID); n["n"].(int64) != 1 {
		t.Fatalf("dispatch records for the turn = %v, want the one that went out", n["n"])
	}
}

// TestDirectClaimReplaysRatherThanSelectingTwice: a lost reply costs a repeated
// call and never a second generation or a second token.
func TestDirectClaimReplaysRatherThanSelectingTwice(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")
	turn := mustDirectWork(t, db, monitor, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "m-append", "expected_version": taskVersion(t, task),
		"turn": map[string]any{"request": "진행해줘"},
	})["turn"].(map[string]any)
	turnID := int64(turn["id"].(float64))
	mustDirectWork(t, db, monitor, "turn_patch", map[string]any{
		"task_id": "task-a", "request_id": "m-take", "turn_id": turnID,
		"turn": map[string]any{"started_at": "2026-12-03T10:00:00Z"},
	})
	fresh := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)

	args := claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, fresh))
	first := mustDirectWork(t, db, parent, directClaimTool, args)
	second := mustDirectWork(t, db, parent, directClaimTool, args)

	firstJSON, _ := json.Marshal(first)
	secondJSON, _ := json.Marshal(second)
	if string(firstJSON) != string(secondJSON) {
		t.Fatalf("the replay differs from the answer it replays:\n%s\n%s", firstJSON, secondJSON)
	}
	if rows := workRow(t, db, "SELECT count(*) AS n FROM sp_work_direct"); rows["n"].(int64) != 1 {
		t.Fatalf("direct-hold rows after a replayed claim = %v, want 1", rows["n"])
	}
	token := first["inflight"].([]any)[0].(map[string]any)["claim_token"].(string)
	if live := liveClaimToken(t, db, turnID); live != token {
		t.Fatalf("the replay reminted the token: live %q, answered %q", live, token)
	}
	// The same request_id with different arguments is a conflict rather than a
	// second selection.
	if _, code := directWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-1", "sel-other", taskVersion(t, fresh))); code != "conflict" {
		t.Fatalf("a reused request_id with new arguments = %q, want conflict", code)
	}
}

// TestDirectSurvivesTheParentRestarting: the parent lane comes back without the
// tokens it minted. The same selection is picked up where it was left — the row
// names the holder that is actually there, and the generation does not move,
// because a restart is not a second choice.
func TestDirectSurvivesTheParentRestarting(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")
	mustDirectWork(t, db, parent, directClaimTool, claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, task)))

	// A different selection on a task that is still held is refused rather than
	// quietly renamed: the generation and the release note are what say which
	// selection did what.
	if _, code := directWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-x", "sel-other", taskVersion(t, task))); code != "conflict" {
		t.Fatalf("re-selecting a held task under a new selection_id = %q, want conflict", code)
	}

	// The restarted lane reads what it is holding, then takes it up again.
	restarted := laneCaller(laneParent, "parent-run-2")
	read := mustDirectWork(t, db, restarted, directGetTool, map[string]any{})["direct"].(map[string]any)
	if read["selection_id"] != "sel-1" {
		t.Fatalf("the restarted lane cannot find its selection: %v", read)
	}
	again := mustDirectWork(t, db, restarted, directClaimTool,
		claimArgs("task-a", "claim-2", "sel-1", taskVersion(t, task)))
	resumed := again["direct"].(map[string]any)
	if again["already_held"] != true {
		t.Fatal("a re-claim of the same selection should say it was already held")
	}
	if resumed["generation"].(float64) != 1 {
		t.Fatalf("generation after a restart = %v, want 1", resumed["generation"])
	}
	if resumed["holder_incarnation"] != "parent-run-2" {
		t.Fatalf("holder_incarnation = %v, want the lane that is actually there", resumed["holder_incarnation"])
	}
	if resumed["version"].(float64) != 2 {
		t.Fatalf("version after the holder changed = %v, want 2", resumed["version"])
	}
	if rows := workRow(t, db, "SELECT count(*) AS n FROM sp_work_direct"); rows["n"].(int64) != 1 {
		t.Fatalf("a restart created %v direct-hold rows, want 1", rows["n"])
	}
	// The release the lane read before the restart is refused: it was read from
	// a holder it is no longer about.
	if _, code := directWork(t, db, restarted, directReleaseTool, map[string]any{
		"task_id": "task-a", "request_id": "rel-stale", "expected_direct_version": 1,
		"reason": "끝", "next_action": "없음",
	}); code != "conflict" {
		t.Fatalf("a release holding the pre-restart version = %q, want conflict", code)
	}
}

// TestDirectReleaseIsRecordedAndCompareAndSwapped: handing a task back is a
// compare-and-swap, it says what was left open, and it survives the next claim
// as its own generation instead of being overwritten by it.
func TestDirectReleaseIsRecordedAndCompareAndSwapped(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")
	turn := mustDirectWork(t, db, monitor, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "m-append", "expected_version": taskVersion(t, task),
		"turn": map[string]any{"request": "진행해줘"},
	})["turn"].(map[string]any)
	turnID := int64(turn["id"].(float64))
	fresh := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	claimed := mustDirectWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, fresh)))["direct"].(map[string]any)

	release := func(requestID string, version int64) (map[string]any, string) {
		return directWork(t, db, parent, directReleaseTool, map[string]any{
			"task_id": "task-a", "request_id": requestID, "expected_direct_version": version,
			"reason": "사용자 요청 범위가 끝났다", "next_action": "모니터가 머지 후속을 맡는다",
		})
	}
	if _, code := release("rel-stale", int64(claimed["version"].(float64))+1); code != "conflict" {
		t.Fatalf("a release on the wrong version = %q, want conflict", code)
	}
	done := mustDirectWork(t, db, parent, directReleaseTool, map[string]any{
		"task_id": "task-a", "request_id": "rel-1", "expected_direct_version": int64(claimed["version"].(float64)),
		"reason": "사용자 요청 범위가 끝났다", "next_action": "모니터가 머지 후속을 맡는다",
	})
	released := done["direct"].(map[string]any)
	if released["state"] != directStateReleased || released["released_at"] == nil {
		t.Fatalf("the release was not recorded: %v", released)
	}
	if released["release_reason"] != "사용자 요청 범위가 끝났다" ||
		released["release_next_action"] != "모니터가 머지 후속을 맡는다" {
		t.Fatalf("the release note was not kept: %v", released)
	}
	// What was still running goes back with it, and no token comes with it.
	open := done["open_turns"].([]any)
	if len(open) != 1 || int64(open[0].(map[string]any)["turn_id"].(float64)) != turnID {
		t.Fatalf("the release did not say what was left open: %v", open)
	}
	if token, named := open[0].(map[string]any)["claim_token"]; named && token != "" {
		t.Fatalf("a release minted a token: %v", token)
	}
	// Releasing twice would record a return that did not happen.
	if _, code := release("rel-2", int64(released["version"].(float64))); code != "conflict" {
		t.Fatalf("a second release = %q, want conflict", code)
	}

	// The right went back: the monitor writes this task again and the parent
	// does not.
	after := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	mustDirectWork(t, db, monitor, "task_put", putStatusArgs(after, "task-a", "m-after", "모니터가 이어서"))
	reread := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	if _, code := directWork(t, db, parent, "task_put",
		putStatusArgs(reread, "task-a", "p-after", "부모가 아직")); code != "conflict" {
		t.Fatalf("the parent still writes a released task = %q, want conflict", code)
	}

	// Selecting it again is the next generation beside the first, not over it.
	next := mustDirectWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-2", "sel-2", taskVersion(t, reread)))["direct"].(map[string]any)
	if next["generation"].(float64) != 2 {
		t.Fatalf("the second selection's generation = %v, want 2", next["generation"])
	}
	history := mustDirectWork(t, db, parent, directGetTool,
		map[string]any{"task_id": "task-a"})["history"].([]any)
	if len(history) != 2 {
		t.Fatalf("direct-hold history = %d rows, want both generations", len(history))
	}
	first := history[0].(map[string]any)
	if first["selection_id"] != "sel-1" || first["state"] != directStateReleased ||
		first["release_reason"] != "사용자 요청 범위가 끝났다" {
		t.Fatalf("the first generation's release record did not survive the next claim: %v", first)
	}
}

// TestDirectKeepsOneTaskOffTheHandover: the one way to get the work done twice
// is to select a task and hand it over as well, so that is refused — and
// handing over any other task is untouched.
func TestDirectKeepsOneTaskOffTheHandover(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	// A stub monitor lane, so "the handover was refused" and "the handover had
	// nowhere to go" cannot be mistaken for each other: a selected task must be
	// turned away before anything is sent, and a released one must get through.
	var queued int
	lane := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queued++
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "queued", "ticket": fmt.Sprintf("run-%d", queued)})
	}))
	t.Cleanup(lane.Close)
	db.monitorLane = newMonitorLaneClient("http://127.0.0.1:1/monitor/write")
	db.monitorLane.writeURL = lane.URL

	selected := seedDirectTask(t, db, monitor, "task-a")
	seedDirectTask(t, db, monitor, "task-b")
	turn := mustDirectWork(t, db, monitor, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "m-append", "expected_version": taskVersion(t, selected),
		"turn": map[string]any{"request": "진행해줘"},
	})["turn"].(map[string]any)
	turnID := int64(turn["id"].(float64))
	fresh := mustDirectWork(t, db, monitor, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	held := mustDirectWork(t, db, parent, directClaimTool,
		claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, fresh)))["direct"].(map[string]any)

	payload, refusal := laneTool(t, db, parent, laneAskTool, map[string]any{
		"request_id": "ask-1", "request": "이 작업을 맡아줘", "task_id": "task-a", "turn_id": turnID,
	})
	if refusal != "" {
		t.Fatalf("the handover was refused in front of its arguments: %s", refusal)
	}
	denial, _ := payload["error"].(string)
	for _, want := range []string{"sel-1", directReleaseTool} {
		if !strings.Contains(denial, want) {
			t.Errorf("handing over a selected task: the refusal does not name %q: %s", want, denial)
		}
	}
	if queued != 0 {
		t.Fatalf("a selected task was sent to the monitor anyway (%d prompts)", queued)
	}
	// Another task is handed over exactly as before: a selection takes one task
	// off the queue, not the queue itself.
	if other, _ := laneTool(t, db, parent, laneAskTool, map[string]any{
		"request_id": "ask-other", "request": "다른 작업을 맡아줘",
	}); other["ticket"] == nil {
		t.Fatalf("an unselected handover was blocked: %v", other)
	}

	// Handing the task back lifts this gate. What governs the handover from
	// there is the assignment contract it always was — the turn has to carry
	// the instruction and an intended dispatch naming this handover
	// (captureLaneAssignment, session_work_terminal.go) — and this fixture's
	// turn carries neither. So the refusal that remains is that one and not
	// this one: a released task is no longer *selected*, which is all a release
	// claims to do. The monitor's own round is how it gets picked up.
	mustDirectWork(t, db, parent, directReleaseTool, map[string]any{
		"task_id": "task-a", "request_id": "rel-1", "expected_direct_version": int64(held["version"].(float64)),
		"reason": "모니터에 넘긴다", "next_action": "일반 회차가 맡는다",
	})
	handed, refusal := laneTool(t, db, parent, laneAskTool, map[string]any{
		"request_id": "ask-2", "request": "이제 맡아줘", "task_id": "task-a", "turn_id": turnID,
	})
	if refusal != "" {
		t.Fatalf("the handover after a release was refused in front of its arguments: %s", refusal)
	}
	after, _ := handed["error"].(string)
	if strings.Contains(after, directReleaseTool) || strings.Contains(after, "sel-1") {
		t.Fatalf("a released task is still held off the handover: %s", after)
	}
	if !strings.Contains(after, "no current intended assignment") {
		t.Fatalf("the remaining refusal is not the assignment contract's: %s", after)
	}
}

// TestTheMonitorReadsWhichTaskToSkip: the read is how a round learns what is
// not its to write, and taking or handing back a selection is not the monitor's
// to call at all.
func TestTheMonitorReadsWhichTaskToSkip(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")

	empty := mustDirectWork(t, db, monitor, directGetTool, map[string]any{})
	if empty["direct"] != nil {
		t.Fatalf("with nothing selected the read answers %v, want no direct hold", empty["direct"])
	}
	mustDirectWork(t, db, parent, directClaimTool, claimArgs("task-a", "claim-1", "sel-1", taskVersion(t, task)))
	seen := mustDirectWork(t, db, monitor, directGetTool, map[string]any{})["direct"].(map[string]any)
	if seen["task_id"] != "task-a" || seen["selection_id"] != "sel-1" {
		t.Fatalf("the monitor cannot see which task to skip: %v", seen)
	}

	for _, name := range []string{directClaimTool, directReleaseTool} {
		if _, refusal := laneTool(t, db, monitor, name, map[string]any{"task_id": "task-a"}); refusal == "" {
			t.Errorf("the monitor was allowed to call %s", name)
		} else if !strings.Contains(refusal, directGetTool) {
			t.Errorf("%s: the monitor's refusal does not point at the read: %s", name, refusal)
		}
	}
	// A manager running a single lane already writes every record, so there is
	// nothing for a selection to move and it is offered none of the three.
	single := laneNames(t, db, workCaller{})
	for _, name := range []string{directClaimTool, directReleaseTool, directGetTool} {
		if containsString(single, name) {
			t.Errorf("an unpaired manager is offered %s", name)
		}
		if _, refusal := laneTool(t, db, workCaller{}, name, map[string]any{"task_id": "task-a"}); refusal == "" {
			t.Errorf("an unpaired manager was allowed to call %s", name)
		}
	}
	// A single lane keeps writing every task: the boundary this adds is between
	// two lanes, and a manager that has only one is not behind it.
	mustWork(t, db, "task_put", putStatusArgs(
		mustWork(t, db, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any),
		"task-a", "single-1", "단일 레인이 쓴 제목"))
}

// TestDirectToolsValidateTheirArguments: the selection's own arguments are
// checked before anything is read, so a malformed call is never half a move.
func TestDirectToolsValidateTheirArguments(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	task := seedDirectTask(t, db, monitor, "task-a")
	version := taskVersion(t, task)

	for name, args := range map[string]map[string]any{
		"a claim with no selection_id": {"task_id": "task-a", "request_id": "c1",
			"expected_version": version, "basis": "근거"},
		"a claim with no basis": {"task_id": "task-a", "request_id": "c2",
			"selection_id": "sel-1", "expected_version": version, "basis": ""},
		"a claim with no expected_version": {"task_id": "task-a", "request_id": "c3",
			"selection_id": "sel-1", "basis": "근거"},
		"a claim with no task_id": {"request_id": "c4", "selection_id": "sel-1",
			"expected_version": version, "basis": "근거"},
		"a basis past its bound": {"task_id": "task-a", "request_id": "c5", "selection_id": "sel-1",
			"expected_version": version, "basis": strings.Repeat("가", directBasisMax+1)},
	} {
		if _, code := directWork(t, db, parent, directClaimTool, args); code != "invalid_argument" {
			t.Errorf("%s = %q, want invalid_argument", name, code)
		}
	}
	for name, args := range map[string]map[string]any{
		"a release with no version": {"task_id": "task-a", "request_id": "r1",
			"reason": "끝", "next_action": "없음"},
		"a release with no reason": {"task_id": "task-a", "request_id": "r2",
			"expected_direct_version": 1, "reason": "", "next_action": "없음"},
		"a release with no next_action": {"task_id": "task-a", "request_id": "r3",
			"expected_direct_version": 1, "reason": "끝", "next_action": ""},
		"a note past its bound": {"task_id": "task-a", "request_id": "r4",
			"expected_direct_version": 1, "reason": strings.Repeat("가", directNoteMax+1), "next_action": "없음"},
	} {
		if _, code := directWork(t, db, parent, directReleaseTool, args); code != "invalid_argument" {
			t.Errorf("%s = %q, want invalid_argument", name, code)
		}
	}
	// Releasing a task nobody ever selected is a missing record.
	if _, code := directWork(t, db, parent, directReleaseTool, map[string]any{
		"task_id": "task-a", "request_id": "r5", "expected_direct_version": 1,
		"reason": "끝", "next_action": "없음",
	}); code != "not_found" {
		t.Fatalf("releasing an unselected task = %q, want not_found", code)
	}
	// Nothing was selected by any of it.
	if rows := workRow(t, db, "SELECT count(*) AS n FROM sp_work_direct"); rows["n"].(int64) != 0 {
		t.Fatalf("a refused call left %v direct-hold rows behind", rows["n"])
	}
}
