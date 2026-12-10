package main

// The one exit from `review`, measured on this image's own binary.
//
// `review` is where the work stopped because somebody has to settle something,
// and the one thing that settles it is that person submitting a request — a
// sentence they picked from the ones offered, or their own words. Everything
// here is driven through the real surfaces: the task writer through the tool
// (JSON-RPC `tools/call`) and the submission through the sidecar's loopback
// route, over a temporary SQLite file per test.
//
// Why a file of its own rather than more cases in the review tests: those are
// about what the three review calls record, and this is about who may leave the
// status at all. The hole this closes was exactly that distinction being
// missing — the two special calls were fenced and the ordinary writer was not,
// so `task_put(planned)` walked a task out of review with no request stored.
// Measured on this branch's binary before the fix: review v2 → planned v3 with
// the turn count unchanged and zero request turns.

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

// reviewExitFixture is one starting shape and what the writer may do to it.
type reviewExitFixture struct {
	id string
	// shown is the status the read path answers for it, which is what the guard
	// asks — not the byte on disk.
	shown string
	build func(t *testing.T, s *managerWorkDB, h http.Handler, id string)
}

// everyExitFromShownReviewIsRefused is the status set a writer could try. It is
// the whole write domain, so a status added to the domain is covered here the
// day it lands; `cancelled` (dlddu/session-platform#274) joins it that way
// without this file naming it.
func everyExitFromShownReviewIsRefused(t *testing.T, s *managerWorkDB, id string) {
	t.Helper()
	for _, want := range workStatuses {
		if want == workStatusReview {
			continue
		}
		before := taskVersionOf(t, s, id)
		turns := len(mustWork(t, s, "turn_list", map[string]any{"task_id": id})["turns"].([]any))
		stored := storedStatusOf(t, s, id)
		decoded, code := workCall(t, s, "task_put", map[string]any{
			"id": id, "request_id": "exit-" + want + "-" + id, "expected_version": before,
			"task": map[string]any{
				"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
				"completion_criteria": "PR 이 머지되면 끝", "status": want,
			},
		})
		if code != "conflict" {
			t.Fatalf("[%s] task_put → %s left review = %q %v", id, want, code, decoded)
		}
		// The refusal names the one exit rather than only saying no.
		if message, _ := decoded["error"].(string); message == "" {
			t.Fatalf("[%s] the refusal said nothing", id)
		}
		// Nothing moved: not the shown status, not the byte, not the version,
		// not the turns.
		if got := taskStatusOf(t, s, id); got != workStatusReview {
			t.Fatalf("[%s] a refused exit moved the shown status to %q", id, got)
		}
		if on := storedStatusOf(t, s, id); on != stored {
			t.Fatalf("[%s] a refused exit rewrote the byte %q → %q", id, stored, on)
		}
		if now := taskVersionOf(t, s, id); now != before {
			t.Fatalf("[%s] a refused exit moved the version %v → %v", id, before, now)
		}
		if now := len(mustWork(t, s, "turn_list", map[string]any{"task_id": id})["turns"].([]any)); now != turns {
			t.Fatalf("[%s] a refused exit changed the turn count %d → %d", id, turns, now)
		}
	}
}

// No writer leaves a task shown as `review` without the person's own submitted
// request: not the two review calls, not the ordinary task writer, and not the
// legacy alias. Three starting shapes, because the guard asks the read path and
// a row an older image wrote is shown as review just as a formally opened one
// is.
func TestNoWriterLeavesShownReviewWithoutASubmission(t *testing.T) {
	for _, fixture := range []reviewExitFixture{
		{
			id: "task-with-record", shown: workStatusReview,
			build: func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
				newWorkTask(t, s, id, "c-"+id, map[string]any{"status": workStatusRunning})
				openOneReview(t, s, id, id, repoApproval())
			},
		},
		{
			// No formal review recorded — the alias is the one door into review
			// that records nothing. The guard must not depend on the record.
			id: "task-no-record", shown: workStatusReview,
			build: func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
				seedStoredStatus(t, s, id, workStatusReview)
			},
		},
		{
			// The byte on disk is the old word, written by an image this one
			// replaced. It is shown as review because nothing explains it.
			id: "task-raw-blocked", shown: workStatusReview,
			build: func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
				// A live task first: the work tables are created on the first
				// work call, and raw SQL is how a row an older image left is
				// built — there is no tool in this image that writes that word.
				seedStoredStatus(t, s, id, workStatusBlockedLegacy)
				newWorkTask(t, s, "task-live", "c-live", nil)
			},
		},
	} {
		t.Run(fixture.id, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			h := workViewHandler(t, s)
			fixture.build(t, s, h, fixture.id)
			if got := taskStatusOf(t, s, fixture.id); got != fixture.shown {
				t.Fatalf("fixture is shown as %q, want %q", got, fixture.shown)
			}
			if requests := taskOpenRequests(t, s, fixture.id); requests != 0 {
				t.Fatalf("fixture already has %d stored requests", requests)
			}

			// ① the ordinary writer, every status in the domain
			everyExitFromShownReviewIsRefused(t, s, fixture.id)

			other := otherResultReceipt(t, s, "fence")
			// ② and ③ the two review calls
			version := taskVersionOf(t, s, fixture.id)
			_, bookVersion := taskGuardsOf(t, s, fixture.id)
			wantWorkCode(t, s, taskReviewResumeTool, map[string]any{
				"task_id": fixture.id, "request_id": "r-" + fixture.id,
				"expected_version": version, "expected_book_version": bookVersion,
				"outcome": map[string]any{
					"evidence": "다른 곳에서 승인을 받았다고 들었다", "remaining": "이어 간다",
				},
			}, "conflict")
			wantWorkCode(t, s, taskReviewCompleteTool, map[string]any{
				"task_id": fixture.id, "request_id": "d-" + fixture.id,
				"expected_version": version, "expected_book_version": bookVersion,
				"outcome": map[string]any{
					"accepted": true, "completion_criteria": "PR 이 머지되면 끝",
					"evidence": "누군가 결과를 수락했다", "accepted_turn_id": other.ID, "accepted_request": *other.Request,
				},
			}, "conflict")

			// Nothing any of the three did left a mark.
			if got := taskStatusOf(t, s, fixture.id); got != workStatusReview {
				t.Fatalf("after 3/3 refusals the task is %q", got)
			}
			if now := taskVersionOf(t, s, fixture.id); now != version {
				t.Fatalf("after 3/3 refusals the version is %v, was %v", now, version)
			}
			if _, kept := taskBookDetails(t, s, fixture.id)[workReviewHistoryKey]; kept {
				t.Fatalf("a refused exit wrote history")
			}
		})
	}
}

// A write that keeps the task shown as `review` is bookkeeping about the
// question rather than an answer to it, so it is not refused — including the
// legacy alias, which resolves to `review` and must never be refused by a raw
// string comparison against the shown word.
func TestShownReviewMetaUpdatesAreNotRefused(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": workStatusRunning})
	openOneReview(t, s, "task-a", "a", repoApproval())
	for i, status := range []string{workStatusReview, workStatusBlockedLegacy, workStatusReview} {
		before := taskVersionOf(t, s, "task-a")
		answer, code := workCall(t, s, "task_put", map[string]any{
			"id": "task-a", "request_id": "meta-" + status + "-" + string(rune('a'+i)),
			"expected_version": before,
			"task": map[string]any{
				"session_id": "worker-2", "title": "제목을 고친다", "description": "왜를 고친다",
				"completion_criteria": "기준을 고친다", "status": status,
			},
		})
		if code != "" {
			t.Fatalf("[%d] a meta update at %s was refused: %q %v", i, status, code, answer["error"])
		}
		task := answer["task"].(map[string]any)
		if task["status"] != workStatusReview || task["title"] != "제목을 고친다" {
			t.Fatalf("[%d] the meta update landed as %v", i, task)
		}
		if task["version"].(float64) != before+1 {
			t.Fatalf("[%d] version %v → %v", i, before, task["version"])
		}
		if status == workStatusBlockedLegacy && answer["alias_applied"] != workStatusBlockedLegacy {
			t.Fatalf("[%d] the alias was not reported: %v", i, answer)
		}
		if on := storedStatusOf(t, s, "task-a"); on != workStatusReview {
			t.Fatalf("[%d] a meta update wrote the byte %q", i, on)
		}
		if _, open := taskBookDetails(t, s, "task-a")[workReviewKey]; !open {
			t.Fatalf("[%d] a meta update closed the review", i)
		}
	}
}

// A legacy row whose bookkeeping states a pre-approved technical wait is shown
// as `running`, not as review — so the guard is not its business and the
// ordinary moves still work on it.
func TestLegacyTechnicalWaitIsNotFencedAsReview(t *testing.T) {
	s, parent, monitor := newLaneTestDB(t)
	seedStoredStatus(t, s, "task-wait", workStatusBlockedLegacy)
	newWorkTask(t, s, "task-live", "c0", nil)
	seedTaskBook(t, s, "task-wait", map[string]any{
		workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "2026-11-30T14:00:00Z", "retry": true,
		},
	})
	if got := taskStatusOf(t, s, "task-wait"); got != workStatusRunning {
		t.Fatalf("a stated technical wait is shown as %q, want running", got)
	}
	const id = "task-wait"
	snapshot := func() []any {
		return []any{storedStatusOf(t, s, id), mustWork(t, s, "task_get", map[string]any{"id": id}), mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id}), taskTurnCount(t, s, id)}
	}
	before := snapshot()
	wantWorkCode(t, s, "task_put", terminalTaskPut(t, s, id, "no-legacy-result", workStatusCompleted), "conflict")
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatalf("rejected legacy completion changed %v to %v", before, after)
	}
	const prompt = "CI 결과와 완료 조건을 대조해 주세요"
	if code := submitRequest(t, workViewHandler(t, s), "check-ci", id, prompt, nil); code != http.StatusCreated {
		t.Fatalf("submit: %d", code)
	}
	args := map[string]any{"task_id": id, "turn_id": latestRequestTurn(t, s, id), "request_id": "direct-result", "turn": map[string]any{}}
	fillWorkCASArgs(t, s, "turn_patch", args)
	runner := newFakeClaudeRunner()
	reply := mergedPRObservation(t)
	runner.output = func(_ int, opts runnerOptions) {
		binding, err := laneTool(t, s, parent, parentReplyTool, map[string]any{"task_id": id, "turn_id": args["turn_id"]})
		if err != "" || binding["task_id"] != id {
			t.Errorf("parent context %v %s", binding, err)
			return
		}
		event := map[string]any{"type": "item.completed", "item": map[string]any{"type": "mcp_tool_call", "server": "db", "tool": parentReplyTool, "status": "completed", "result": managerWorkDBToolResult(binding, false)}}
		enc := json.NewEncoder(opts.Stdout)
		if err := enc.Encode(event); err != nil {
			t.Error(err)
		}
		if err := enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"type": "agent_message", "phase": "final_answer", "text": reply}}); err != nil {
			t.Error(err)
		}
	}
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	agent, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
	s.parentAgent, _ = newHTTPSchedulerAgent(server.URL, false)
	queued, err := agent.enqueueWithReceipt(prompt, false)
	if err != nil {
		t.Fatal(err)
	}
	waitForIdleLane(t, agent)
	final, err := agent.answerTurnTicket(queued.Ticket)
	if err != nil || final.FinalAnswer != reply {
		t.Fatalf("parent utterance %+v %v", final, err)
	}
	args["turn"].(map[string]any)["ended_at"] = final.EndedAt
	args["turn"].(map[string]any)["explanation"] = final.FinalAnswer
	recorded, denied := laneTool(t, s, monitor, "turn_patch", args)
	if denied != "" || recorded["code"] != nil {
		t.Fatalf("record parent reply: %v %s", recorded, denied)
	}
	verifyWorkResult(t, s, id, "verify-direct", args["turn_id"].(int64), final)
	moved, code := workCall(t, s, "task_put", map[string]any{
		"id": "task-wait", "request_id": "wait-done", "expected_version": taskVersionOf(t, s, "task-wait"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "옛 이미지가 적은 작업 task-wait",
			"description": "목적과 요구", "completion_criteria": "PR 이 머지되면 끝",
			"status": workStatusCompleted,
		},
	})
	if code != "" || moved["task"].(map[string]any)["status"] != workStatusCompleted {
		t.Fatalf("a technical wait could not be completed: %q %v", code, moved)
	}
}

// The one exit, both ways a person can take it, measured end to end: the
// request turn, the receipt and the version move together once, and a resend of
// the same id does nothing a second time.
func TestASubmittedRequestIsTheOneExitFromReview(t *testing.T) {
	for _, mode := range []string{"pick", "free"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			h := workViewHandler(t, s)
			newWorkTask(t, s, "task-a", "c1", map[string]any{"status": workStatusRunning})
			openOneReview(t, s, "task-a", "a", repoApproval())

			// Before the submission: nothing has moved and nothing is stored.
			version := taskVersionOf(t, s, "task-a")
			turns := len(mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any))
			if taskOpenRequests(t, s, "task-a") != 0 {
				t.Fatal("a request is already stored")
			}
			if _, kept := taskBookDetails(t, s, "task-a")[workReviewHistoryKey]; kept {
				t.Fatal("history exists before anything was settled")
			}

			asked := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any)
			last := asked[len(asked)-1].(map[string]any)
			offered := last["choices"].([]any)
			if len(offered) == 0 {
				t.Fatal("the question offers nothing to pick")
			}
			text := "제 말로 적겠습니다"
			var choiceTurn *int64
			if mode == "pick" {
				text = offered[0].(map[string]any)["request_text"].(string)
				id := int64(last["id"].(float64))
				choiceTurn = &id
			}
			body := func() int { return submitRequest(t, h, "req-1", "task-a", text, choiceTurn) }
			if got := body(); got != http.StatusCreated {
				t.Fatalf("the submission = %d", got)
			}
			if got := taskStatusOf(t, s, "task-a"); got != workStatusPlanned {
				t.Fatalf("after the submission the task is %q, want planned", got)
			}
			if now := taskVersionOf(t, s, "task-a"); now != version+1 {
				t.Fatalf("version %v → %v, want one move", version, now)
			}
			if now := len(mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any)); now != turns+1 {
				t.Fatalf("turns %d → %d, want one request turn", turns, now)
			}
			if got := taskOpenRequests(t, s, "task-a"); got != 1 {
				t.Fatalf("stored requests = %d", got)
			}
			// What was asked survives: the question, its choices, and the turn
			// it was asked on are untouched.
			stillAsked := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any)[len(asked)-1].(map[string]any)
			if stillAsked["id"] != last["id"] || stillAsked["question"] != last["question"] || stillAsked["question"] == nil || len(stillAsked["choices"].([]any)) == 0 || stillAsked["ended_at"] != nil {
				t.Fatalf("the submission rewrote what was asked: %v", stillAsked)
			}

			// A resend of the same id is the same answer, not a second one.
			afterVersion := taskVersionOf(t, s, "task-a")
			afterTurns := len(mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any))
			if got := body(); got != http.StatusOK {
				t.Fatalf("the resend = %d, want 200", got)
			}
			if now := taskVersionOf(t, s, "task-a"); now != afterVersion {
				t.Fatalf("the resend moved the version to %v", now)
			}
			if now := len(mustWork(t, s, "turn_list", map[string]any{"task_id": "task-a"})["turns"].([]any)); now != afterTurns {
				t.Fatalf("the resend added a turn (%d → %d)", afterTurns, now)
			}
			if got := taskStatusOf(t, s, "task-a"); got != workStatusPlanned {
				t.Fatalf("the resend moved the task to %q", got)
			}

			// And now the monitor's own exits are open, on the evidence and the
			// work actually left.
			resumed, _ := resumeOneReview(t, s, "task-a", "a", "ls-remote 가 200 으로 답한다", "대조를 끝낸다")
			if resumed["task"].(map[string]any)["status"] != workStatusRunning {
				t.Fatalf("resume after the submission = %v", resumed["task"])
			}
		})
	}
}

// taskOpenRequests counts the turns that carry a person's words on this task.
func taskOpenRequests(t *testing.T, s *managerWorkDB, id string) int {
	t.Helper()
	stored := 0
	for _, raw := range mustWork(t, s, "turn_list", map[string]any{"task_id": id})["turns"].([]any) {
		if raw.(map[string]any)["request"] != nil {
			stored++
		}
	}
	return stored
}
