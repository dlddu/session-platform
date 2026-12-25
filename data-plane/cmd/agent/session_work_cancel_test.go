package main

import (
	"strings"
	"testing"
)

// bookWithDetails writes one task's bookkeeping with the details JSON a test
// wants on it. The rest of the record is the parent's ordinary notes: what is
// under test is the details, so the fields beside it are the same every time.
func bookWithDetails(t *testing.T, s *managerWorkDB, taskID, requestID string, details map[string]any) {
	t.Helper()
	mustWork(t, s, taskBookPutTool, map[string]any{
		"task_id": taskID, "request_id": requestID, "record": map[string]any{
			"stage": "collect", "owner": "부모 1", "sessions": []any{}, "details": details,
		},
	})
}

// Cancelling running work asks the person through review like any other
// decision (AC-N13): the cancel choice is offered on the actual result while
// the task is in review, the person's pick receives it at planned, and the
// monitor resumes it with the cancellation as what is left. The status write
// that follows is the cancel itself, from running.
func prepareRunningCancellation(t *testing.T, s *managerWorkDB, id, tag string) {
	t.Helper()
	turn, _ := openCollectedResultReview(t, s, id, tag+"-stop")
	before := taskTurnCount(t, s, id)
	receipt := submittedChoiceReceipt(t, s, tag+"-confirm", id, cancelResultText, turn)
	if taskTurnCount(t, s, id) != before+1 || taskStatusOf(t, s, id) != workStatusPlanned {
		t.Fatalf("cancel request did not receive the task once: %+v", receipt)
	}
	decision := workRow(t, s, "SELECT choice_turn_id,action FROM sp_work_review_answer_decision WHERE turn_id=?", receipt.ID)
	if decision["choice_turn_id"] != turn || decision["action"] != workDecisionCancel {
		t.Fatalf("cancel receipt %d: %v", receipt.ID, decision)
	}
	_, answer := resumeOneReview(t, s, id, tag+"-resume", "취소 선택을 받았다", "요청대로 작업을 취소하고 닫는다")
	answerWorkTurn(t, s, id, tag+"-resume-assign", receipt.ID, answer)
	details := taskBookDetails(t, s, id)
	details["cancelled"] = true
	bookWithDetails(t, s, id, tag+"-cancelled", details)
}

// backfilled indexes one run's answer by task id, so a test asserts about the
// task it means rather than about a position in a list.
func backfilled(t *testing.T, answer map[string]any, key string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, row := range answer[key].([]any) {
		entry := row.(map[string]any)
		out[entry["id"].(string)] = entry
	}
	return out
}

// cancelled is a status of its own, and it is additive: every status a slot
// already held still reads as itself, and the new one is selectable the same
// way the others are.
func TestCancelledIsItsOwnSelectableStatus(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": "cancelled"})
	newWorkTask(t, s, "task-b", "c2", map[string]any{"status": "completed"})
	page := mustWork(t, s, "task_list", map[string]any{"status": "cancelled"})
	tasks := page["tasks"].([]any)
	if len(tasks) != 1 || tasks[0].(map[string]any)["id"] != "task-a" {
		t.Fatalf("status=cancelled selected %v, want task-a alone", tasks)
	}
	// Completed is untouched by the addition: a reader asking for delivered work
	// gets the task whose criteria were met and not the one that was called off.
	page = mustWork(t, s, "task_list", map[string]any{"status": "completed"})
	tasks = page["tasks"].([]any)
	if len(tasks) != 1 || tasks[0].(map[string]any)["id"] != "task-b" {
		t.Fatalf("status=completed selected %v, want task-b alone", tasks)
	}
	// A status outside the domain is still refused, and the refusal names the
	// whole domain including the new member.
	decoded, code := workCall(t, s, "task_list", map[string]any{"status": "aborted"})
	if code != "invalid_argument" || !strings.Contains(decoded["error"].(string), "cancelled") {
		t.Fatalf("task_list status=aborted = %q %v, want the domain named", code, decoded)
	}
}

// The one-off writes the status only where the bookkeeping says so in a
// structured field. Everything else — prose, a string that reads as
// cancellation, a title prefix, two fields that disagree — is left alone, and
// the ones that are a decision rather than silence are reported.
func TestCancelBackfillWritesOnlyStructuredStatements(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	seedStoredStatus(t, s, "t4-prose", "blocked")
	// Recorded as a boolean, on a task that had been written as delivered and
	// decorated so a person could see it anyway. This is the case the one-off
	// exists for.
	newWorkTask(t, s, "t1-flag", "c1", map[string]any{
		"status": "completed", "title": "[취소] 결제 재시도",
	})
	bookWithDetails(t, s, "t1-flag", "b1", map[string]any{"cancelled": true})
	// Recorded as an object beside the task. The status is one a task stopped
	// at, because that is the only kind this one-off writes — what this case is
	// about is the shape of the statement, not which status carried it.
	newWorkTask(t, s, "t2-note", "c2", map[string]any{
		"status": "completed", "title": "영수증 메일 재발송",
	})
	bookWithDetails(t, s, "t2-note", "b2", map[string]any{
		"cancellation": map[string]any{"at": "2026-11-20T01:00:00Z", "by": "부모 1", "reason": "요구가 바뀜"},
	})
	// An explicit no is a statement too, and it is not silence.
	newWorkTask(t, s, "t3-not", "c3", map[string]any{"status": "running"})
	bookWithDetails(t, s, "t3-not", "b3", map[string]any{"cancelled": false})
	// Prose is not a statement. This is the line the rule is drawn at: a
	// sentence a parent wrote for itself is not a machine-readable flag.
	// Seeded with the stored representation rather than through task_put,
	// which refuses the retired word: raw SQL is the only way to build a row an
	// older image left.
	bookWithDetails(t, s, "t4-prose", "b4", map[string]any{"note": "사용자가 취소했다고 함"})
	// A title prefix is not a statement either, and this is the task that would
	// be wrecked if it were: it is *about* cancellation.
	newWorkTask(t, s, "t5-title", "c5", map[string]any{
		"status": "review", "title": "[취소] 취소 흐름 점검",
	})
	// A string that reads as cancellation is the wrong shape, so it is reported
	// rather than read.
	newWorkTask(t, s, "t6-string", "c6", map[string]any{"status": "running"})
	bookWithDetails(t, s, "t6-string", "b6", map[string]any{"cancelled": "true"})
	// Two fields that disagree are a disagreement to be told about, not one to
	// pick a side in.
	newWorkTask(t, s, "t7-both", "c7", map[string]any{"status": "running"})
	bookWithDetails(t, s, "t7-both", "b7", map[string]any{
		"cancelled": false, "cancellation": map[string]any{"by": "부모 2"},
	})
	// A title that is nothing but the prefix: a task has to have a title, so
	// this one keeps the one it has and the run says it did. Stopped, for the
	// same reason as t2-note — the case is about the title.
	newWorkTask(t, s, "t8-bare", "c8", map[string]any{"status": "completed", "title": "[취소]"})
	bookWithDetails(t, s, "t8-bare", "b8", map[string]any{"cancelled": true})

	versions := map[string]float64{}
	for _, id := range []string{"t1-flag", "t3-not", "t4-prose", "t5-title", "t6-string", "t7-both"} {
		versions[id] = taskVersionOf(t, s, id)
	}
	answer := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-1"})
	if answer["scanned"].(float64) != 8 {
		t.Fatalf("scanned = %v, want every task on the page", answer["scanned"])
	}
	wrote := backfilled(t, answer, "cancelled")
	if len(wrote) != 3 {
		t.Fatalf("cancelled = %v, want t1-flag, t2-note and t8-bare alone", wrote)
	}
	// The decorated title is cleaned and the title it had is in the answer.
	flag := wrote["t1-flag"]
	if flag["from_status"] != "completed" || flag["evidence"] != "details.cancelled" {
		t.Fatalf("t1-flag = %v", flag)
	}
	if flag["title"] != "결제 재시도" || flag["original_title"] != "[취소] 결제 재시도" {
		t.Fatalf("t1-flag title = %v", flag)
	}
	// The object says which field spoke, and an undecorated title is not
	// reported as having had something taken off it.
	note := wrote["t2-note"]
	if note["from_status"] != "completed" || note["evidence"] != "details.cancellation" {
		t.Fatalf("t2-note = %v", note)
	}
	if note["title"] != "영수증 메일 재발송" || note["original_title"] != nil {
		t.Fatalf("t2-note title = %v", note)
	}
	bare := wrote["t8-bare"]
	if bare["title"] != "[취소]" || bare["title_kept"] != true || bare["original_title"] != nil {
		t.Fatalf("t8-bare = %v", bare)
	}
	// All three had been counted as delivered — which is now the only kind this
	// one-off writes at all, and the whole reason the status is not a flavour of
	// completed. A live task carrying the same statement is refused instead
	// (TestCancelBackfillRefusesLiveTasksAndChangesNothingAboutThem).
	if answer["counted_as_delivered"].(float64) != 3 {
		t.Fatalf("counted_as_delivered = %v, want the three written as completed", answer["counted_as_delivered"])
	}
	refused := backfilled(t, answer, "refused")
	if len(refused) != 2 {
		t.Fatalf("refused = %v, want the wrong shape and the disagreement", refused)
	}
	if !strings.Contains(refused["t6-string"]["reason"].(string), "JSON boolean") {
		t.Fatalf("t6-string = %v", refused["t6-string"])
	}
	if !strings.Contains(refused["t7-both"]["reason"].(string), "says false") {
		t.Fatalf("t7-both = %v", refused["t7-both"])
	}
	// What was left alone is still exactly as it was — including the status and
	// the title of the task that is merely about cancellation.
	// `want` is the byte on the row, which is what "still exactly as it was"
	// means. `task_get` answers the status the task is shown at and carries the
	// stored byte beside it, so a legacy `blocked` reads as unknown over an
	// untouched `blocked` — both are checked.
	for id, want := range map[string]string{
		"t3-not": "running", "t4-prose": "blocked", "t5-title": "review",
		"t6-string": "running", "t7-both": "running",
	} {
		answer := mustWork(t, s, "task_get", map[string]any{"id": id})
		task := answer["task"].(map[string]any)
		stored := want
		if s, named := task["stored_status"].(string); named {
			stored = s
		}
		if stored != want || task["version"].(float64) != versions[id] {
			t.Fatalf("%s = %v, want %s at version 1", id, task, want)
		}
		if want == legacyBlockedWord && task["status"] != "unknown" {
			t.Fatalf("%s is shown at %v, want the retired byte shown as unknown", id, task["status"])
		}
		if want != legacyBlockedWord && task["status"] != want {
			t.Fatalf("%s is shown at %v, want %s", id, task["status"], want)
		}
	}
	titled := mustWork(t, s, "task_get", map[string]any{"id": "t5-title"})
	if titled["task"].(map[string]any)["title"] != "[취소] 취소 흐름 점검" {
		t.Fatalf("a title was read as a flag: %v", titled)
	}
	if titled["original_title"] != nil {
		t.Fatalf("a task nothing was taken off carries an original title: %v", titled)
	}
	// The written task says cancelled, its version moved because a status is a
	// new state of the task, and the title it had is answered beside it.
	written := mustWork(t, s, "task_get", map[string]any{"id": "t1-flag"})
	task := written["task"].(map[string]any)
	if task["status"] != "cancelled" || task["title"] != "결제 재시도" {
		t.Fatalf("t1-flag after the run = %v", task)
	}
	if task["version"].(float64) != versions["t1-flag"]+1 {
		t.Fatalf("the status was written without moving the version: %v", task)
	}
	if written["original_title"] != "[취소] 결제 재시도" {
		t.Fatalf("the title it had was not kept: %v", written)
	}
}

// Cancelling says where a task stopped. It does not rewrite how it got there:
// an open turn stays open, and what the parent already handed to another system
// stays recorded.
func TestCancelBackfillLeavesTurnsAndDispatchAlone(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	// Stopped, because that is the only kind the one-off writes — what this
	// case is about is what cancelling does not touch.
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": "completed"})
	appended := mustWork(t, s, "turn_append", map[string]any{
		"task_id": "task-a", "request_id": "t1", "expected_version": taskVersionOf(t, s, "task-a"),
		"turn": map[string]any{"request": "이거 해 줘"},
	})["turn"].(map[string]any)
	turnID := appended["id"].(float64)
	takeTaskTurn(t, s, "task-a", "op-1", int64(turnID), "이거 해 줘")
	bookWithDetails(t, s, "task-a", "b1", map[string]any{"cancellation": map[string]any{}})
	mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-1"})

	task := mustWork(t, s, "task_get", map[string]any{"id": "task-a"})["task"].(map[string]any)
	if task["status"] != "cancelled" {
		t.Fatalf("task = %v", task)
	}
	// The turn nobody answered is still a turn nobody answered. Ending it here
	// would write an end nobody gave.
	open := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a", "open": true})
	if len(open["turns"].([]any)) != 1 {
		t.Fatalf("cancelling closed an open turn: %v", open)
	}
	turn := open["turns"].([]any)[0].(map[string]any)
	if turn["ended_at"] != nil || turn["started_at"] == nil {
		t.Fatalf("the open turn changed: %v", turn)
	}
	// The operation the parent handed over happened, and calling the task off
	// does not unhappen it.
	row := workRow(t, s,
		`SELECT count(*) AS n FROM sp_work_turn_admin
		 WHERE turn_id=? AND operation_key='op-1' AND dispatch_state='dispatched'`, int64(turnID))
	if row == nil || row["n"].(int64) != 1 {
		t.Fatalf("the dispatch record was touched: %v", row)
	}
}

// A dry run writes nothing, a second real run has nothing left to write, and a
// page is resumed with the cursor it was given.
func TestCancelBackfillDryRunsPagesAndRepeats(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	versions := map[string]float64{}
	for _, id := range []string{"task-a", "task-b", "task-c"} {
		newWorkTask(t, s, id, "c-"+id, map[string]any{
			"status": "completed", "title": "[취소] " + id,
		})
		versions[id] = taskVersionOf(t, s, id)
		bookWithDetails(t, s, id, "b-"+id, map[string]any{"cancelled": true})
	}
	// A dry run reports exactly what it would do and leaves the records alone.
	dry := mustWork(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "dry-1", "dry_run": true,
	})
	if dry["dry_run"] != true || len(dry["cancelled"].([]any)) != 3 {
		t.Fatalf("dry run = %v", dry)
	}
	for _, id := range []string{"task-a", "task-b", "task-c"} {
		task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
		if task["status"] != "completed" || task["title"] != "[취소] "+id {
			t.Fatalf("a dry run wrote %s: %v", id, task)
		}
	}
	// One task at a time, resumed with the cursor the page gave back.
	first := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "page-1", "limit": 1})
	if len(first["cancelled"].([]any)) != 1 || first["next_cursor"] != "task-a" {
		t.Fatalf("first page = %v", first)
	}
	second := mustWork(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "page-2", "limit": 1, "after_id": first["next_cursor"],
	})
	if len(second["cancelled"].([]any)) != 1 || second["next_cursor"] != "task-b" {
		t.Fatalf("second page = %v", second)
	}
	// The last page reaches the end, so it hands back no cursor.
	last := mustWork(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "page-3", "limit": 1, "after_id": second["next_cursor"],
	})
	if len(last["cancelled"].([]any)) != 1 || last["next_cursor"] != "" {
		t.Fatalf("last page = %v", last)
	}
	// Run again over everything: all three are already cancelled, nothing is
	// written a second time, and the title kept for the first run is still the
	// decorated one rather than the cleaned one.
	repeat := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-again"})
	if repeat["already_cancelled"].(float64) != 3 || len(repeat["cancelled"].([]any)) != 0 {
		t.Fatalf("second run = %v", repeat)
	}
	for _, id := range []string{"task-a", "task-b", "task-c"} {
		answer := mustWork(t, s, "task_get", map[string]any{"id": id})
		task := answer["task"].(map[string]any)
		if task["status"] != "cancelled" || task["title"] != id {
			t.Fatalf("%s after two runs = %v", id, task)
		}
		if task["version"].(float64) != versions[id]+1 {
			t.Fatalf("%s was written twice: %v", id, task)
		}
		if answer["original_title"] != "[취소] "+id {
			t.Fatalf("%s lost the title it had: %v", id, answer)
		}
	}
	// The same request_id replays the answer it committed; the same id with
	// different arguments is a mistake rather than a second run.
	again := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-again"})
	if again["already_cancelled"].(float64) != 3 {
		t.Fatalf("replay = %v", again)
	}
	wantWorkCode(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "run-again", "limit": 1,
	}, "conflict")
	// Pagination and the cursor are validated the way every other page is.
	wantWorkCode(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "bad-1", "limit": workListLimitMax + 1,
	}, "invalid_argument")
	wantWorkCode(t, s, taskCancelBackfillTool, map[string]any{
		"request_id": "bad-2", "after_id": "has space",
	}, "invalid_argument")
}

// A task with no bookkeeping at all is silence rather than a decision, so it is
// scanned and passed over without being reported as refused.
func TestCancelBackfillSaysNothingAboutTasksWithNoBookkeeping(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	newWorkTask(t, s, "task-a", "c1", nil)
	answer := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-1"})
	if answer["scanned"].(float64) != 1 {
		t.Fatalf("scanned = %v", answer["scanned"])
	}
	if len(answer["cancelled"].([]any)) != 0 || len(answer["refused"].([]any)) != 0 {
		t.Fatalf("a task with no bookkeeping was acted on or reported: %v", answer)
	}
	if answer["next_cursor"] != "" {
		t.Fatalf("a finished scan handed back a cursor: %v", answer)
	}
}

// The one-off does not call live work off. A task that is still planned,
// running, blocked, review — or at a status this image does not know — carries,
// at most, a cancellation somebody asked for; whether it took effect is not
// settled, and settling it by scan is how a task a person is in the middle of
// gets closed under them. The live rows are refused by name, nothing about them
// moves, and the one row that had really stopped is still migrated in the same
// run: narrowing the rule must not cost the rule its purpose.
func TestCancelBackfillRefusesLiveTasksAndChangesNothingAboutThem(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	for _, status := range []string{legacyBlockedWord, "unknown"} {
		id := "live-" + status
		seedStoredStatus(t, s, id, status)
		workExec(t, s, "UPDATE sp_work_tasks SET title=? WHERE id=?", "[취소] 살아 있는 작업 "+status, id)
	}
	live := []string{"planned", "running", "blocked", "review", "unknown"}
	for _, status := range live {
		id := "live-" + status
		// `blocked` goes in as the stored byte: task_put refuses the retired
		// word, and the legacy case is what the list is here to cover.
		if status != legacyBlockedWord && status != "unknown" {
			newWorkTask(t, s, id, "seed-"+status, map[string]any{"status": status, "title": "[취소] 살아 있는 작업 " + status})
		}
		bookWithDetails(t, s, id, "book-"+status, map[string]any{"cancelled": true})
	}
	// The row the one-off exists for, in the same page as the live ones.
	newWorkTask(t, s, "stopped-done", "seed-done", map[string]any{
		"status": "completed", "title": "[취소] 끝난 작업",
	})
	bookWithDetails(t, s, "stopped-done", "book-done", map[string]any{"cancelled": true})

	// Before anything is written, what the live rows looked like.
	before := map[string]map[string]any{}
	for _, status := range live {
		id := "live-" + status
		before[id] = mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	}

	// The dry run and the real run have to pick the same rows — a rehearsal that
	// does not predict the write is not a rehearsal.
	rehearsal := mustWork(t, s, taskCancelBackfillTool,
		map[string]any{"request_id": "dry-1", "dry_run": true})
	applied := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-1"})
	for _, answer := range []map[string]any{rehearsal, applied} {
		written := backfilled(t, answer, "cancelled")
		if len(written) != 1 || written["stopped-done"] == nil {
			t.Fatalf("selected %v, want the stopped row alone", written)
		}
		if answer["counted_as_delivered"].(float64) != 1 {
			t.Fatalf("counted_as_delivered = %v, want 1", answer["counted_as_delivered"])
		}
		refused := backfilled(t, answer, "refused")
		if len(refused) != len(live) {
			t.Fatalf("refused %v, want every live row named", refused)
		}
		for _, status := range live {
			entry := refused["live-"+status]
			if entry == nil {
				t.Fatalf("live %s was not reported: %v", status, refused)
			}
			// The reason carries the status, so a reader knows which live row
			// this was and does not have to go and look it up.
			if reason := entry["reason"].(string); !strings.Contains(reason, status) {
				t.Fatalf("live %s refusal = %q, want its status named", status, reason)
			}
		}
	}

	// Nothing about a refused row moved: not its status, not the decorated
	// title, not its version, and no original-title record was laid down.
	for _, status := range live {
		id := "live-" + status
		now := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
		was := before[id]
		if now["status"] != was["status"] || now["title"] != was["title"] ||
			now["version"].(float64) != was["version"].(float64) {
			t.Fatalf("live %s moved: %v -> %v", status, was, now)
		}
		if got := mustWork(t, s, "task_get", map[string]any{"id": id}); got["original_title"] != nil {
			t.Fatalf("live %s had an original title recorded: %v", status, got)
		}
	}

	// The eligible legacy row still migrated, prefix off and original kept.
	done := mustWork(t, s, "task_get", map[string]any{"id": "stopped-done"})
	if task := done["task"].(map[string]any); task["status"] != "cancelled" || task["title"] != "끝난 작업" {
		t.Fatalf("the stopped row = %v, want cancelled with the prefix off", task)
	}
	if done["original_title"] != "[취소] 끝난 작업" {
		t.Fatalf("original_title = %v, want the decorated title kept", done["original_title"])
	}

	// Running it again writes nothing new and still refuses the same live rows,
	// so a retry is safe rather than merely harmless once.
	again := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-2"})
	if len(again["cancelled"].([]any)) != 0 || again["already_cancelled"].(float64) != 1 {
		t.Fatalf("a second run = %v, want nothing new and the one row counted", again)
	}
	if len(again["refused"].([]any)) != len(live) {
		t.Fatalf("a second run refused %v, want the live rows named again", again["refused"])
	}
}

// Live work still reaches cancelled — just not by scan. The status the stored
// request leaves a reviewed task at is planned, and from there a parent writes
// cancelled the ordinary way, holding the version it read. This is the positive
// half of the rule above: the one-off is narrow, and the deliberate write is
// not blocked by its narrowness.
func TestCancelledIsReachedFromLiveWorkByTheOrdinaryWriteOnly(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	// planned is where a stored request leaves a task that had been in review
	// (session_work_views.go, reviewAnswerReceiptStatus).
	newWorkTask(t, s, "task-live", "seed-1", map[string]any{"status": workStatusRunning})
	offered := openResultReview(t, s, "task-live", "cancel-result")
	receipt := submitTerminalChoice(t, s, "task-live", "cancel-choice", offered, cancelResultText, workDecisionCancel, 2)
	details := taskBookDetails(t, s, "task-live")
	details["cancelled"] = true
	bookWithDetails(t, s, "task-live", "book-1", details)

	// The scan will not touch it, however loudly the bookkeeping states it.
	answer := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "run-1"})
	if len(answer["cancelled"].([]any)) != 0 || len(answer["refused"].([]any)) != 1 {
		t.Fatalf("the scan acted on live work: %v", answer)
	}

	newWorkTask(t, s, "planned-row", "new-planned", nil)
	bookWithDetails(t, s, "planned-row", "cancel-from-planned", map[string]any{"cancelled": true})
	mustWork(t, s, "task_put", terminalTaskPut(t, s, "planned-row", "cancel-planned", workStatusCancelled))
	if got := storedStatusOf(t, s, "planned-row"); got != workStatusCancelled {
		t.Fatalf("planned work called off by the ordinary write = %q, want cancelled", got)
	}

	// The parent's own write does, with the version it read.
	_, received := resumeOneReview(t, s, "task-live", "cancel-choice", "취소 선택을 확인했다", "작업을 취소하고 기록한다")
	answerWorkTurn(t, s, "task-live", "cancel-assignment", receipt.ID, received)
	version := int64(taskVersionOf(t, s, "task-live"))
	moved := mustWork(t, s, "task_put", map[string]any{
		"id": "task-live", "request_id": "put-1", "expected_version": version,
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": "cancelled",
		},
	})["task"].(map[string]any)
	if moved["status"] != "cancelled" {
		t.Fatalf("the ordinary write = %v, want cancelled", moved)
	}
	if int64(moved["version"].(float64)) != version+1 {
		t.Fatalf("cancel version %v, before %v", moved["version"], version)
	}
	// And a stale version is still refused, so the narrowing did not loosen the
	// ordinary write's own guard.
	wantWorkCode(t, s, "task_put", map[string]any{
		"id": "task-live", "request_id": "put-2", "expected_version": version,
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": "completed",
		},
	}, "conflict")
}
