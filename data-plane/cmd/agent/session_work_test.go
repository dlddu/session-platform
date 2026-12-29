package main

import (
	"context"
	"encoding/json"

	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The work tools are exercised through tools/call arguments rather than through
// the Go structs: which fields a caller named is part of the contract (an
// absent field is left alone, an explicit null clears it), and only the JSON
// path carries that.
// fillWorkCASArgs supplies the compare-and-swap counters a write needs when the
// caller has not named them. It exists so a test about something else does not
// have to read the counters first; the exclusion contract itself is pinned by
// session_work_cas_test.go, which always names them explicitly, and by the
// validation test that shows a missing counter is refused.
func fillWorkCASArgs(t *testing.T, s *managerWorkDB, name string, args map[string]any) {
	t.Helper()
	taskID, _ := args["task_id"].(string)
	if taskID == "" {
		return
	}
	lane := ""
	switch name {
	case "turn_append", "turn_patch", "turn_dispatch":
		lane = "expected_turn_version"
	case taskBookPutTool:
		lane = "expected_book_version"
	default:
		return
	}
	// A dispatch also needs the token that holds the turn. Tests about
	// something else get the live one; the ownership contract itself is pinned
	// by session_work_cas_test.go, which passes tokens explicitly (including
	// wrong and stale ones).
	if name == "turn_dispatch" {
		if _, named := args["claim_token"]; !named {
			if turnID, ok := args["turn_id"]; ok {
				if token := liveClaimToken(t, s, turnID); token != "" {
					args["claim_token"] = token
				}
			}
		}
	}
	_, laneNamed := args[lane]
	_, versionNamed := args["expected_version"]
	// A turn write holds both counters. A test about something else should not
	// have to read either; one about the counters themselves names them, and a
	// named counter is never replaced here — that is how a deliberately stale
	// one still reaches the code under test.
	if laneNamed && (versionNamed || lane != "expected_turn_version") {
		return
	}
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := migrateWork(ctx, tx); err != nil {
		t.Fatal(err)
	}
	turn, book, err := workGuards(ctx, tx, taskID)
	if err != nil {
		t.Fatal(err)
	}
	var version int64
	if err := tx.QueryRowContext(ctx, "SELECT version FROM sp_work_tasks WHERE id=?", taskID).Scan(&version); err != nil {
		version = 0
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if lane == "expected_turn_version" {
		if !laneNamed {
			args[lane] = turn
		}
		if !versionNamed {
			args["expected_version"] = version
		}
		return
	}
	args[lane] = book
}

func workCall(t *testing.T, s *managerWorkDB, name string, args map[string]any) (map[string]any, string) {
	t.Helper()
	fillWorkCASArgs(t, s, name, args)
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	out, rpcErr := s.callWork(context.Background(), workCaller{}, name, raw)
	if rpcErr != nil {
		t.Fatalf("%s: JSON-RPC error %+v", name, rpcErr)
	}
	result := out.(map[string]any)
	text := result["content"].([]map[string]any)[0]["text"].(string)
	var decoded map[string]any
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		t.Fatalf("%s: %v (%s)", name, err, text)
	}
	if result["isError"] == true {
		code, _ := decoded["code"].(string)
		return decoded, code
	}
	return decoded, ""
}

func mustWork(t *testing.T, s *managerWorkDB, name string, args map[string]any) map[string]any {
	t.Helper()
	decoded, code := workCall(t, s, name, args)
	if code != "" {
		t.Fatalf("%s: %s %v", name, code, decoded["error"])
	}
	return decoded
}

func wantWorkCode(t *testing.T, s *managerWorkDB, name string, args map[string]any, want string) {
	t.Helper()
	decoded, code := workCall(t, s, name, args)
	if code != want {
		t.Fatalf("%s = %q %v, want %s", name, code, decoded, want)
	}
}

// newWorkTask puts a task into the state a fixture asks for by **walking the
// real path to it**, because a task can only be created at `planned` now
// (AC-N15, session_work_transitions.go) and every move after that needs the
// evidence its event needs.
//
// This is deliberately not a seeding back door. A fixture that wants a
// `running` task gets one that was claimed, with the instruction on a turn; one
// that wants `completed` gets one that was claimed and then finished against
// its own criteria. So the fixtures exercise the contract on the way in instead
// of asserting against states nothing could have produced — and a fixture that
// asks for a state the contract cannot reach fails here, loudly, rather than
// silently testing a shape the server would never answer with.
func newWorkTask(t *testing.T, s *managerWorkDB, id, requestID string, fields map[string]any) map[string]any {
	t.Helper()
	task := map[string]any{
		"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
		"delivery": fixtureDelivery(), "completion_criteria": "PR 이 머지되면 끝", "status": "planned",
	}
	for key, value := range fields {
		task[key] = value
	}
	want, _ := task["status"].(string)
	task["status"] = workStatusPlanned
	created := mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": requestID, "expected_version": 0, "task": task,
	})["task"].(map[string]any)
	if want == "" || want == workStatusPlanned {
		return created
	}
	return walkWorkTaskTo(t, s, id, requestID, task, want)
}

type fixtureWorkerAnswer struct {
	acceptedAt time.Time
	turnTicketAnswer
	recordEnd func()
	// close collects the turn with close=true, the way a monitor ends a turn
	// whose result is in: the platform writes the worker's end on it.
	close func()
}

// dispatchFixtureTurn records the assignment on this exact turn. Only the model
// runner is a stub: /write issues the ticket and the real worker resolves it
// to the sequence and output of the accepted prompt.
func dispatchFixtureTurn(t *testing.T, slot *managerWorkDB, call func(string, map[string]any) map[string]any, id, tag string, turnID int64, instruction string) fixtureWorkerAnswer {
	t.Helper()
	return dispatchFixtureTurnWithRetry(t, slot, call, id, tag, turnID, instruction, nil)
}

func dispatchFixtureTurnWithRetry(t *testing.T, slot *managerWorkDB, call func(string, map[string]any) map[string]any, id, tag string, turnID int64, instruction string, beforeDispatch func(string)) fixtureWorkerAnswer {
	t.Helper()
	runner := newFakeClaudeRunner()
	final := "검증 결과: " + instruction + "\n" + mergedPRObservation(t) + fixtureLines + deliveryObservations
	runner.output = func(_ int, opts runnerOptions) {
		if err := json.NewEncoder(opts.Stdout).Encode(map[string]any{"type": "item.completed", "item": map[string]string{"type": "agent_message", "phase": "final_answer", "text": final}}); err != nil {
			t.Error(err)
		}
	}
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	cli.task = true
	worker, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
	target := server.URL + "/write"
	// A separate loopback sidecar serves the worker handover on the same
	// fixture slot. The relay under test keeps its own configured monitor.
	handover, err := newManagerWorkDB(filepath.Dir(slot.path), false, slot.logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { handover.Close() })
	handover.monitorLane = newMonitorLaneClient(target)
	parent := laneCaller(laneParent, "fixture-parent")
	write := func(name, step string, fields map[string]any) map[string]any {
		t.Helper()
		state := call("task_get", map[string]any{"id": id})
		fields["task_id"], fields["turn_id"], fields["request_id"] = id, turnID, tag+"-"+step
		fields["expected_version"] = state["task"].(map[string]any)["version"]
		fields["expected_turn_version"] = state["turn_version"]
		return call(name, fields)
	}
	taken := write("turn_patch", "take", map[string]any{"turn": map[string]any{
		"instruction": instruction, "started_at": "2026-11-30T00:00:00Z",
	}})
	token, ok := taken["claim_token"].(string)
	if !ok || token == "" {
		t.Fatal("turn claim returned no ownership token")
	}
	dispatch := func(state string) string {
		t.Helper()
		return write("turn_dispatch", state, map[string]any{"claim_token": token, "operation_key": tag,
			"operation_target": target, "dispatch_state": state})["operation_key"].(string)
	}
	if beforeDispatch != nil {
		beforeDispatch(target)
	}
	operationKey := dispatch(dispatchIntended)
	issued, refusal := laneTool(t, handover, parent, laneAskTool, map[string]any{"task_id": id, "turn_id": turnID, "request_id": operationKey, "request": instruction})
	acceptedAt := time.Now()
	ticket, _ := issued["ticket"].(string)
	if refusal != "" || ticket == "" || issued["state"] != turnTicketQueued {
		t.Fatalf("handover %s/%d: %v %s", id, turnID, issued, refusal)
	}
	waitForIdleLane(t, worker)
	result, refusal := laneTool(t, handover, parent, laneAnswerTool, map[string]any{"ticket": ticket})
	var answer turnTicketAnswer
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &answer); err != nil || refusal != "" || answer.Ticket != ticket || answer.State != turnTicketDone || answer.Status != "ok" || answer.Seq < 1 || issued["accepted_seq"] != float64(answer.Seq) || answer.FinalAnswer != final || answer.EndedAt == "" {
		t.Fatalf("worker collection %s/%d: %+v %s %v", id, turnID, answer, refusal, err)
	}
	// Reading the answer collected it onto the turn: the receipt, the accepted
	// seq and the final. Saying again that it went out restates the record.
	if result["collected"] != collectedAnswered {
		t.Fatalf("worker answer %s/%d was not collected onto its turn: %v", id, turnID, result)
	}
	dispatch(dispatchDispatched)
	closeTurn := func() {
		t.Helper()
		closed, code := workCall(t, handover, turnCollectTool, map[string]any{"task_id": id, "turn_id": turnID, "close": true})
		if code != "" || closed["collected"] != collectedClosed {
			t.Fatalf("closing %s/%d: %s %v", id, turnID, code, closed)
		}
	}
	// recordEnd used to append this worker's seq/end_seq to the retired
	// record's session array. That cursor is one of the facts the retirement
	// drops: which worker a task is tied to is the task's own session_id and
	// its turns' dispatch targets, and the worker's receipt and end are on the
	// dispatch record — which is what verifyWorkerResults reads. A fixture that
	// still wrote the cursor would be rehearsing a contract no reader has.
	return fixtureWorkerAnswer{acceptedAt, answer, func() {}, closeTurn}
}

func takeTaskTurn(t *testing.T, s *managerWorkDB, id, tag string, turnID int64, instruction string) fixtureWorkerAnswer {
	t.Helper()
	return dispatchFixtureTurn(t, s, func(name string, args map[string]any) map[string]any {
		t.Helper()
		return mustWork(t, s, name, args)
	}, id, tag, turnID, instruction)
}

func takeWorkTurn(t *testing.T, s *managerWorkDB, id, tag string) (int64, fixtureWorkerAnswer) {
	t.Helper()
	const instruction = "이 작업을 세션에 맡긴다"
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": tag + "-turn",
		"turn": map[string]any{"instruction": instruction}})["turn"].(map[string]any)
	turnID := int64(turn["id"].(float64))
	return turnID, takeTaskTurn(t, s, id, tag, turnID, instruction)
}

func answerWorkTurn(t *testing.T, s *managerWorkDB, id, tag string, turnID int64, answer fixtureWorkerAnswer) {
	t.Helper()
	answer.recordEnd()
	answer.close()
}

// putWorkTaskStatus moves one task with the ordinary writer, holding the version
// the slot actually has rather than a number the test counted.
func putWorkTaskStatus(t *testing.T, s *managerWorkDB, id, requestID, status string) map[string]any {
	t.Helper()
	return mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": requestID, "expected_version": taskVersionOf(t, s, id),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": status,
		},
	})["task"].(map[string]any)
}

// walkWorkTaskTo drives a freshly created task to `want` through the events the
// table allows, supplying each event's evidence the way the monitor would.
func walkWorkTaskTo(
	t *testing.T, s *managerWorkDB, id, requestID string, task map[string]any, want string,
) map[string]any {
	t.Helper()
	put := func(status string, tag string) map[string]any {
		body := map[string]any{}
		for k, v := range task {
			body[k] = v
		}
		body["status"] = status
		return mustWork(t, s, "task_put", map[string]any{
			"id": id, "request_id": requestID + "-" + tag,
			"expected_version": taskVersionOf(t, s, id), "task": body,
		})["task"].(map[string]any)
	}
	// Every path out of `planned` that is not the receipt starts with somebody
	// taking the work on, which is takeWorkTurn's job.
	claim := func() { takeWorkTurn(t, s, id, requestID) }
	switch want {
	case workStatusRunning:
		claim()
		return put(workStatusRunning, "run")
	case workStatusCompleted:
		turnID, answer := takeWorkTurn(t, s, id, requestID)
		put(workStatusRunning, "run")
		// A completion needs what the work produced and the turn it ran on
		// closed, so the fixture writes both the way the monitor would: the
		// session's own answer, then the turn ended.
		answerWorkTurn(t, s, id, requestID, turnID, answer)
		verifyWorkResult(t, s, id, requestID+"-verify", turnID, answer.turnTicketAnswer)
		return put(workStatusCompleted, "done")
	case workStatusReview, legacyBlockedWord:
		// `review` is reached by asking somebody something, which is
		// task_review_open's job — the status alone is not the event.
		claim()
		put(workStatusRunning, "run")
		openOneReview(t, s, id, "fixture-"+id, repoApproval())
		return mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	case workStatusCancelled:
		claim()
		put(workStatusRunning, "run")
		prepareRunningCancellation(t, s, id, requestID)
		return put(workStatusCancelled, "off")
	}
	t.Fatalf("newWorkTask cannot reach %q through any event the table allows", want)
	return nil
}

func TestWorkTaskCRUDVersionAndRetire(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	created := newWorkTask(t, s, "task-a", "c1", nil)
	if created["version"].(float64) != 1 || created["created_at"] == nil || created["updated_at"] == nil {
		t.Fatalf("created = %v", created)
	}
	if created["session_id"] != "worker-1" || created["completion_criteria"] != "PR 이 머지되면 끝" {
		t.Fatalf("created = %v", created)
	}
	// A create is replayed, not repeated.
	again := mustWork(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "c1", "expected_version": 0, "task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"delivery": fixtureDelivery(), "completion_criteria": "PR 이 머지되면 끝", "status": "planned",
		},
	})["task"].(map[string]any)
	if again["version"].(float64) != 1 {
		t.Fatalf("replay = %v", again)
	}
	// The same request id with different arguments is a mistake, not a second
	// write.
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "c1", "expected_version": 0, "task": map[string]any{
			"session_id": "worker-1", "title": "다른 제목", "description": "", "completion_criteria": "", "status": "planned",
		},
	}, "conflict")
	// An unassigned task is null, not an empty string.
	takeWorkTurn(t, s, "task-a", "assign")
	running := mustWork(t, s, "task_put", map[string]any{"id": "task-a", "request_id": "start", "expected_version": created["version"], "task": map[string]any{"session_id": "worker-1", "title": "작업 '하나'", "description": "", "completion_criteria": "PR 이 머지되면 끝", "status": "running"}})["task"].(map[string]any)
	unassigned := mustWork(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "u1", "expected_version": running["version"], "task": map[string]any{
			"session_id": nil, "title": "작업 '하나'", "description": "", "completion_criteria": "PR 이 머지되면 끝", "status": "running",
		},
	})["task"].(map[string]any)
	if unassigned["session_id"] != nil || unassigned["version"].(float64) != running["version"].(float64)+1 || unassigned["status"] != "running" {
		t.Fatalf("unassigned = %v", unassigned)
	}
	if unassigned["created_at"] != created["created_at"] {
		t.Fatalf("created_at moved on replacement: %v -> %v", created["created_at"], unassigned["created_at"])
	}
	// A stale version loses.
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "stale", "expected_version": 1, "task": map[string]any{
			"session_id": nil, "title": "x", "description": "", "completion_criteria": "", "status": "running",
		},
	}, "conflict")
	mustWork(t, s, "task_delete", map[string]any{"id": "task-a", "request_id": "d1", "expected_version": unassigned["version"]})
	wantWorkCode(t, s, "task_get", map[string]any{"id": "task-a"}, "not_found")
	// A retired id is not revivable: a person removed that task.
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "task-a", "request_id": "revive", "expected_version": 0, "task": map[string]any{
			"session_id": nil, "title": "x", "description": "", "completion_criteria": "", "status": "planned",
		},
	}, "conflict")
}

func TestWorkTaskListFilters(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": "running"})
	newWorkTask(t, s, "task-b", "c2", map[string]any{"session_id": nil, "status": "review"})
	newWorkTask(t, s, "task-c", "c3", map[string]any{"session_id": "worker-2"})
	page := mustWork(t, s, "task_list", map[string]any{"session_id": "none"})
	tasks := page["tasks"].([]any)
	if len(tasks) != 1 || tasks[0].(map[string]any)["id"] != "task-b" {
		t.Fatalf("session_id=none selected %v", tasks)
	}
	page = mustWork(t, s, "task_list", map[string]any{"status": "running"})
	if len(page["tasks"].([]any)) != 1 {
		t.Fatalf("status filter = %v", page["tasks"])
	}
	// One page at a time, cursor by id.
	first := mustWork(t, s, "task_list", map[string]any{"limit": 2})
	if len(first["tasks"].([]any)) != 2 || first["next_cursor"] != "task-b" {
		t.Fatalf("first page = %v", first)
	}
	second := mustWork(t, s, "task_list", map[string]any{"limit": 2, "after_id": first["next_cursor"]})
	if len(second["tasks"].([]any)) != 1 || second["next_cursor"] != "" {
		t.Fatalf("second page = %v", second)
	}
	wantWorkCode(t, s, "task_list", map[string]any{"limit": 101}, "invalid_argument")
	wantWorkCode(t, s, "task_list", map[string]any{"status": "almost-done"}, "invalid_argument")
}

// A turn is written as it happens: the request arrives, the parent passes an
// instruction on, the session answers, and the parent explains it. Each step
// touches its own fields and leaves the rest alone.
func TestWorkTurnLifecycleAndOpenQueue(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", nil)
	appended := mustWork(t, s, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "t1", "expected_version": 1,
		"turn": map[string]any{"request": "이거 해 줘"},
	})["turn"].(map[string]any)
	turnID := appended["id"].(float64)
	if turnID < 1 || appended["instruction"] != nil || appended["response"] != nil ||
		appended["started_at"] != nil || appended["ended_at"] != nil {
		t.Fatalf("appended = %v", appended)
	}
	if len(appended["choices"].([]any)) != 0 || len(appended["artifacts"].([]any)) != 0 {
		t.Fatalf("appended = %v", appended)
	}
	open := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a", "open": true})
	if len(open["turns"].([]any)) != 1 {
		t.Fatalf("open queue = %v", open)
	}
	answer := dispatchFixtureTurnWithRetry(t, s, func(name string, args map[string]any) map[string]any { return mustWork(t, s, name, args) }, "task-a", "op-2", int64(turnID), "담당 세션에게 전달한 지시", func(target string) {
		// Dispatch is recorded beside the turn, before the outside action.
		mustWork(t, s, "turn_dispatch", map[string]any{
			"task_id": "task-a", "turn_id": turnID, "request_id": "d1", "expected_version": 1,
			"operation_key": "op-1", "operation_target": target, "dispatch_state": "intended",
		})
		// A different key on a turn that already recorded one is refused: the first
		// may have landed outside this database.
		wantWorkCode(t, s, "turn_dispatch", map[string]any{
			"task_id": "task-a", "turn_id": turnID, "request_id": "d2", "expected_version": 1,
			"operation_key": "op-2", "dispatch_state": "dispatched",
		}, "conflict")
		mustWork(t, s, "turn_dispatch", map[string]any{
			"task_id": "task-a", "turn_id": turnID, "request_id": "d3", "expected_version": 1,
			"operation_key": "op-2", "operation_target": target, "observed": "not_accepted", "dispatch_state": "intended",
		})
	})
	answer.recordEnd()
	patched := mustWork(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": turnID, "request_id": "p1", "expected_version": 1,
		"turn": map[string]any{
			// started_at is not written again: the turn was taken above, and
			// taking a turn somebody already holds is refused.
			"instruction": "담당 세션에게 전달한 지시",
		},
	})["turn"].(map[string]any)
	if patched["request"] != "이거 해 줘" || patched["instruction"] != "담당 세션에게 전달한 지시" {
		t.Fatalf("patched = %v", patched)
	}
	// Explaining the answer leaves the instruction given on the same turn, and
	// closing it writes the worker's end beside the answer already collected.
	mustWork(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": turnID, "request_id": "p2", "expected_version": 1,
		"turn": map[string]any{
			"explanation": "부모의 사용자 설명", "artifacts": []any{"https://github.com/dlddu/x/pull/1"},
		},
	})
	answer.close()
	answered := mustWork(t, s, "task_get", map[string]any{"id": "task-a"})["latest_turn"].(map[string]any)
	if answered["instruction"] != "담당 세션에게 전달한 지시" {
		t.Fatalf("answering cleared the instruction: %v", answered)
	}
	if answered["response"] != answer.FinalAnswer || answered["explanation"] != "부모의 사용자 설명" {
		t.Fatalf("answered = %v", answered)
	}
	if answered["session_seq"].(float64) != float64(answer.Seq) || len(answered["artifacts"].([]any)) != 1 {
		t.Fatalf("answered = %v", answered)
	}
	// An ended turn has left the queue.
	open = mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a", "open": true})
	if len(open["turns"].([]any)) != 0 {
		t.Fatalf("open queue after the answer = %v", open)
	}
	// An explicit null clears one field and only that one. A turn write may
	// clear a question; it may not ask one (AC-N13).
	cleared := mustWork(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": turnID, "request_id": "p3", "expected_version": 1,
		"turn": map[string]any{"question": nil, "choices": nil, "artifacts": nil},
	})["turn"].(map[string]any)
	if cleared["question"] != nil || len(cleared["choices"].([]any)) != 0 || len(cleared["artifacts"].([]any)) != 0 || cleared["response"] == nil {
		t.Fatalf("cleared = %v", cleared)
	}
	// A turn write holds the task's version but does not spend it.
	task := mustWork(t, s, "task_get", map[string]any{"id": "task-a"})
	if task["task"].(map[string]any)["version"].(float64) != 1 {
		t.Fatalf("a turn write moved the task version: %v", task)
	}
	if task["turns_total"].(float64) != 1 || task["latest_turn"] == nil {
		t.Fatalf("task_get = %v", task)
	}
	wantWorkCode(t, s, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "t9", "expected_version": 2,
		"turn": map[string]any{"request": "x"},
	}, "conflict")
	wantWorkCode(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": turnID + 1000, "request_id": "p9", "expected_version": 1,
		"turn": map[string]any{"response": "x"},
	}, "not_found")
}

// Turn ids rise across the whole database, which is what makes ordering by id
// the order things happened — in one task and between tasks.
func TestWorkTurnIDsAreGlobalAndOrdered(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", nil)
	newWorkTask(t, s, "task-b", "c2", nil)
	ids := []float64{}
	for i, task := range []string{"task-a", "task-b", "task-a", "task-b"} {
		appended := mustWork(t, s, "turn_append", map[string]any{
			"task_id": task, "request_id": "t" + string(rune('0'+i)), "expected_version": 1,
			"turn": map[string]any{"request": "r"},
		})["turn"].(map[string]any)
		ids = append(ids, appended["id"].(float64))
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			t.Fatalf("turn ids did not rise across tasks: %v", ids)
		}
	}
	page := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})
	turns := page["turns"].([]any)
	if len(turns) != 2 ||
		turns[0].(map[string]any)["id"].(float64) != ids[0] ||
		turns[1].(map[string]any)["id"].(float64) != ids[2] {
		t.Fatalf("task-a turns = %v", turns)
	}
	// A turn id that belongs to another task is not on this one.
	wantWorkCode(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": ids[1], "request_id": "cross", "expected_version": 1,
		"turn": map[string]any{"response": "x"},
	}, "not_found")
}

// A turn needs a task: the database refuses an orphan rather than keeping a
// record no reader can place.
func TestWorkTurnRequiresItsTask(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	wantWorkCode(t, s, "turn_append", map[string]any{
		"task_id": "absent", "request_id": "t1", "expected_version": 1,
		"turn": map[string]any{"request": "r"},
	}, "not_found")
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	newWorkTask(t, s, "task-a", "c1", nil)
	if _, err := db.ExecContext(ctx,
		"INSERT INTO sp_work_turns (task_id,requested_at) VALUES ('ghost','2026-11-19T00:00:00Z')"); err == nil {
		t.Fatal("a turn with no task was accepted")
	}
}

func TestWorkArgumentValidation(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", nil)
	for name, args := range map[string]map[string]any{
		"unknown field": {"id": "task-a", "nonsense": 1},
		"missing id":    {},
	} {
		if _, code := workCall(t, s, "task_get", args); code != "invalid_argument" {
			t.Fatalf("%s = %q", name, code)
		}
	}
	// A turn field the schema does not have is refused rather than dropped.
	wantWorkCode(t, s, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "t1", "expected_version": 1,
		"turn": map[string]any{"request": "r", "wait_reason": "nope"},
	}, "invalid_argument")
	// A patch has to say what it changes.
	wantWorkCode(t, s, "turn_patch", map[string]any{
		"task_id": "task-a", "turn_id": 1, "request_id": "p1", "expected_version": 1,
		"turn": map[string]any{},
	}, "invalid_argument")
	for _, turn := range []map[string]any{
		{"requested_at": "yesterday"},
		{"choices": []any{map[string]any{"label": "", "request_text": "x"}}},
		{"choices": []any{
			map[string]any{"label": "1", "request_text": "x"}, map[string]any{"label": "2", "request_text": "x"},
			map[string]any{"label": "3", "request_text": "x"}, map[string]any{"label": "4", "request_text": "x"},
			map[string]any{"label": "5", "request_text": "x"}, map[string]any{"label": "6", "request_text": "x"},
			map[string]any{"label": "7", "request_text": "x"},
		}},
		{"session_seq": -1},
	} {
		wantWorkCode(t, s, "turn_append", map[string]any{
			"task_id": "task-a", "request_id": "bad", "expected_version": 1, "turn": turn,
		}, "invalid_argument")
	}
	// The agreed task shape is a full replacement: every field is named.
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "task-b", "request_id": "c2", "expected_version": 0,
		"task": map[string]any{"title": "x", "status": "planned"},
	}, "invalid_argument")
}

// The task and turn rows carry the agreed columns and nothing else: a field
// that was deliberately left out of the schema must not reappear.
func TestWorkSchemaHasOnlyTheAgreedColumns(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", nil)
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]string{
		"sp_work_tasks": "id,session_id,title,description,completion_criteria,status,version,created_at,updated_at",
		"sp_work_turns": "id,task_id,session_seq,request,instruction,response,explanation,question,choices," +
			"artifacts,requested_at,started_at,ended_at",
	} {
		rows, err := db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?) ORDER BY cid", table)
		if err != nil {
			t.Fatal(err)
		}
		columns := []string{}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatal(err)
			}
			columns = append(columns, name)
		}
		rows.Close()
		if got := strings.Join(columns, ","); got != want {
			t.Fatalf("%s columns = %s, want %s", table, got, want)
		}
	}
	// The index the agreed shape asks for: a task's turns in id order.
	var indexed int
	if err := db.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='index' AND name='sp_work_turns_task'").Scan(&indexed); err != nil {
		t.Fatal(err)
	}
	if indexed != 1 {
		t.Fatal("sp_work_turns has no (task_id, id) index")
	}
}

// liveClaimToken reads the token currently holding one turn, or "" when nothing
// holds it.
func liveClaimToken(t *testing.T, s *managerWorkDB, turnID any) string {
	t.Helper()
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	switch v := turnID.(type) {
	case int64:
		id = v
	case int:
		id = int64(v)
	case float64:
		id = int64(v)
	default:
		return ""
	}
	var token string
	err = db.QueryRowContext(ctx, "SELECT claim_token FROM sp_work_turn_claim WHERE turn_id=?", id).Scan(&token)
	if err != nil {
		return ""
	}
	return token
}
