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
	"net/http"
	"strings"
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
// request: not the two review calls and not the ordinary task writer. Two
// starting shapes, because the guard asks the read path rather than the record.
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
			// No formal review recorded: a row an older image's task_put moved
			// to review bare. The guard must not depend on the record.
			id: "task-no-record", shown: workStatusReview,
			build: func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
				seedStoredStatus(t, s, id, workStatusReview)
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
			if _, kept := reviewDetailsOf(t, s, fixture.id)[workReviewHistoryKey]; kept {
				t.Fatalf("a refused exit wrote history")
			}
		})
	}
}

// A write that keeps the task shown as `review` is bookkeeping about the
// question rather than an answer to it, so it is not refused.
func TestShownReviewMetaUpdatesAreNotRefused(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "task-a", "c1", map[string]any{"status": workStatusRunning})
	openOneReview(t, s, "task-a", "a", repoApproval())
	for i, status := range []string{workStatusReview, workStatusReview} {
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
		if on := storedStatusOf(t, s, "task-a"); on != workStatusReview {
			t.Fatalf("[%d] a meta update wrote the byte %q", i, on)
		}
		if _, open := reviewDetailsOf(t, s, "task-a")[workReviewKey]; !open {
			t.Fatalf("[%d] a meta update closed the review", i)
		}
	}
}

// The one exit, both ways a person can take it, measured end to end: the
// request turn, the receipt and the version move together once, and a resend of
// the same id does nothing a second time.
func TestASubmittedReviewAnswerIsTheOneExitFromReview(t *testing.T) {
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
			if _, kept := reviewDetailsOf(t, s, "task-a")[workReviewHistoryKey]; kept {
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
			body := func() int { return submitReviewAnswer(t, h, "req-1", "task-a", text, choiceTurn) }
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

// task_put does not put a task into review: the question would be missing, and
// once there the task is out of every writer's reach. The answered row is the
// one this was seen on — the person had answered, the old review record was
// still open, task_review_open refused, and a bare write went through instead.
func TestTaskPutDoesNotEnterReviewWithoutAQuestion(t *testing.T) {
	put := func(t *testing.T, s *managerWorkDB, id, requestID string, version float64, title string) (map[string]any, string) {
		t.Helper()
		return workCall(t, s, "task_put", map[string]any{
			"id": id, "request_id": requestID, "expected_version": version,
			"task": map[string]any{
				"session_id": "worker-1", "title": title, "description": "목적과 요구",
				"completion_criteria": "PR 이 머지되면 끝", "status": workStatusReview,
			},
		})
	}
	refused := func(t *testing.T, decoded map[string]any, code string) {
		t.Helper()
		message, _ := decoded["error"].(string)
		if code != "conflict" || !strings.Contains(message, taskReviewOpenTool) {
			t.Fatalf("task_put → review = %q %v, want a conflict naming %s", code, decoded, taskReviewOpenTool)
		}
	}
	for _, from := range []struct {
		name  string
		shown string
		build func(t *testing.T, s *managerWorkDB, h http.Handler, id string)
	}{
		{"planned", workStatusPlanned, func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
			newWorkTask(t, s, id, "c-"+id, nil)
		}},
		{"running", workStatusRunning, func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
			newWorkTask(t, s, id, "c-"+id, map[string]any{"status": workStatusRunning})
		}},
		{"answered", workStatusPlanned, func(t *testing.T, s *managerWorkDB, h http.Handler, id string) {
			newWorkTask(t, s, id, "c-"+id, map[string]any{"status": workStatusRunning})
			receiveReviewAnswerState(t, s, h, id, id, repoApproval())
		}},
		{"unknown", "unknown", func(t *testing.T, s *managerWorkDB, _ http.Handler, id string) {
			seedStoredStatus(t, s, id, legacyBlockedWord)
		}},
	} {
		t.Run(from.name, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			id := "task-" + from.name
			from.build(t, s, workViewHandler(t, s), id)
			version, stored := taskVersionOf(t, s, id), storedStatusOf(t, s, id)
			decoded, code := put(t, s, id, "bare", version, "작업 '하나'")
			refused(t, decoded, code)
			if got := taskStatusOf(t, s, id); got != from.shown {
				t.Fatalf("a refused write moved the task to %q, want %q", got, from.shown)
			}
			if storedStatusOf(t, s, id) != stored || taskVersionOf(t, s, id) != version {
				t.Fatalf("a refused write changed the row")
			}
		})
	}
	t.Run("created", func(t *testing.T) {
		s, _ := newTestManagerWorkDB(t)
		decoded, code := put(t, s, "task-new", "create", 0, "작업 '하나'")
		refused(t, decoded, code)
		wantWorkCode(t, s, "task_get", map[string]any{"id": "task-new"}, "not_found")
	})
	// Correcting a task while its question stays open is not an entry.
	t.Run("kept", func(t *testing.T) {
		s, _ := newTestManagerWorkDB(t)
		newWorkTask(t, s, "task-kept", "c1", map[string]any{"status": workStatusRunning})
		openOneReview(t, s, "task-kept", "kept", repoApproval())
		decoded, code := put(t, s, "task-kept", "retitle", taskVersionOf(t, s, "task-kept"), "고친 제목")
		if code != "" || decoded["task"].(map[string]any)["title"] != "고친 제목" {
			t.Fatalf("correcting a task at review = %q %v", code, decoded)
		}
		latest := mustWork(t, s, "task_get", map[string]any{"id": "task-kept"})["latest_turn"].(map[string]any)
		if latest["question"] == nil {
			t.Fatal("correcting the task lost its open question")
		}
	})
}
