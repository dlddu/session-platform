package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// What this file is for: the surface a model is handed said the opposite of what
// the code does. `task_review_resume` advertised "moves a task in review back to
// running" and `task_review_complete` "completes a task that is in review, which
// is the only way out of review other than resuming", while both of them refuse
// a task shown at review — the one exit is the person's own submitted request.
// A caller that believes the description reaches for the wrong call, is refused,
// and has no reason to think the refusal is the contract rather than a bug.
//
// A text-only assertion would not have caught it either, because the old text
// was perfectly well-formed. So every claim checked here is checked twice: the
// sentence has to be in the exposed description, **and** the behaviour it claims
// has to be what the handler actually does in the same test. The pairing is the
// point — neither half alone is a regression test for "the surface tells the
// truth".

// exposedWorkTools reads the surface the way a client does: through the real
// tools/list, not through the Go slice behind it. A description that is correct
// in the source and dropped on the way to the wire is still a wrong surface.
func exposedWorkTools(t *testing.T, h http.Handler) map[string]map[string]any {
	t.Helper()
	list := sessionDBCall(t, h, "tools/list", map[string]any{})
	tools := map[string]map[string]any{}
	for _, raw := range list.Result.(map[string]any)["tools"].([]any) {
		tool := raw.(map[string]any)
		tools[tool["name"].(string)] = tool
	}
	return tools
}

// schemaText is every word of one tool a model is shown: the description and
// every description inside the input schema, at any depth. The precondition has
// to be findable, and a caller who reads only the arguments is still a caller.
func schemaText(t *testing.T, tool map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(tool)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

// TestTheReviewSurfaceDoesNotPromiseADirectExitFromReview is the narrow one: no
// exposed tool may claim to take a task out of review, and the two that used to
// are checked against the handler in the same breath.
func TestTheReviewSurfaceDoesNotPromiseADirectExitFromReview(t *testing.T) {
	s, h := newTestSessionDB(t)
	tools := exposedWorkTools(t, h)
	if len(tools) == 0 {
		t.Fatal("tools/list offered nothing")
	}

	// ① The sentences that were wrong are gone from the whole surface — not just
	// from the two tools, because the same guidance was copied around.
	for name, tool := range tools {
		text := schemaText(t, tool)
		for _, wrong := range []string{
			"a task in review back to running",
			"Completes a task that is in review",
			"only way out of review",
			"review -> running",
			"review -> completed",
			"review → running",
			"review → completed",
		} {
			if strings.Contains(text, wrong) {
				t.Errorf("%s still advertises %q, which the handler refuses", name, wrong)
			}
		}
	}

	// ② Every tool that writes a task's status away from review states the one
	// precondition. The list is the tools that can land a task on a status other
	// than review — so if a fourth is ever added, this fails until it says so.
	for _, name := range []string{taskReviewResumeTool, taskReviewCompleteTool, "task_put"} {
		tool, offered := tools[name]
		if !offered {
			t.Fatalf("%s is not on tools/list; this test is checking the wrong surface", name)
		}
		text := schemaText(t, tool)
		// "submit" covers submitted/submitting/submission, which is the word the
		// contract uses for the one exit.
		if !strings.Contains(text, "submit") {
			t.Errorf("%s says nothing about the person's submission, which is the one exit from review:\n%s",
				name, text)
		}
		if !strings.Contains(text, workStatusPlanned) {
			t.Errorf("%s does not say where that submission puts the task (%s):\n%s",
				name, workStatusPlanned, text)
		}
	}

	// ③ And the behaviour those sentences describe. Measured, not asserted from
	// the text: a task shown at review refuses all three writers.
	newWorkTask(t, s, "asked", "seed-asked", map[string]any{"status": workStatusRunning})
	openOneReview(t, s, "asked", "asked", repoApproval())
	if got := taskStatusOf(t, s, "asked"); got != workStatusReview {
		t.Fatalf("fixture is at %q, want review", got)
	}
	version, book := taskVersionOf(t, s, "asked"), bookVersionOf(t, s, "asked")

	refusals := map[string]string{}
	for _, name := range []string{taskReviewResumeTool, taskReviewCompleteTool} {
		answer, code := workCall(t, s, name, closingArgs(t, s, name, "asked", "in-review-"+name))
		if code != "conflict" {
			t.Fatalf("%s on a task shown at review = %s %v, want conflict", name, code, answer)
		}
		reason := answer["error"].(string)
		refusals[name] = reason
		// The refusal has to name the exit, or a caller learns only that it was
		// wrong and not what to do instead.
		if !strings.Contains(reason, "request") || !strings.Contains(reason, workStatusPlanned) {
			t.Errorf("%s refusal does not point at the submission: %q", name, reason)
		}
	}
	answer, code := workCall(t, s, "task_put", map[string]any{
		"id": "asked", "request_id": "in-review-put", "expected_version": version,
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusRunning,
		},
	})
	if code != "conflict" {
		t.Fatalf("task_put off review = %s %v, want conflict", code, answer)
	}
	// Nothing moved on any of the three refusals.
	if taskVersionOf(t, s, "asked") != version || bookVersionOf(t, s, "asked") != book ||
		taskStatusOf(t, s, "asked") != workStatusReview {
		t.Fatalf("a refused call still moved the task: %v v%v book v%v",
			taskStatusOf(t, s, "asked"), taskVersionOf(t, s, "asked"), bookVersionOf(t, s, "asked"))
	}

	// ④ The positive half, so ③ is not passing because the calls are broken: the
	// person submits, and then the call the description points at works.
	view := workViewHandler(t, s)
	if c := submitRequest(t, view, "req-1", "asked", "설치 범위에 레포를 더해 뒀습니다", nil); c != http.StatusCreated {
		t.Fatalf("submitting the request = %d, want 201", c)
	}
	if got := taskStatusOf(t, s, "asked"); got != workStatusPlanned {
		t.Fatalf("after the submission = %q, want %s — the description says this is the exit",
			got, workStatusPlanned)
	}
	// Completion is still not reachable here, exactly as the corrected
	// description now says: their request arrived on a turn nobody has closed.
	blocked, code := workCall(t, s, taskReviewCompleteTool,
		closingArgs(t, s, taskReviewCompleteTool, "asked", "too-early"))
	if code != "conflict" || !strings.Contains(blocked["error"].(string), "ended_at") {
		t.Fatalf("complete straight after the submission = %s %v, want the open request refusal",
			code, blocked)
	}
	// Resume is, and it is what the description points at.
	resumed := mustWork(t, s, taskReviewResumeTool,
		closingArgs(t, s, taskReviewResumeTool, "asked", "after-submission"))
	if got := resumed["task"].(map[string]any)["status"]; got != workStatusRunning {
		t.Fatalf("resume after the submission = %v, want running", got)
	}
}

// TestALegacyTechnicalWaitIsRefusedUnderTheStatusItIsShownAt pins the other text
// a reader is handed on this path: the refusal's own basis note. A legacy
// `blocked` row carrying a technical wait reads as `running`, and the note used
// to say the basis read it "as review" — the opposite of the classification it
// was explaining.
func TestALegacyTechnicalWaitIsRefusedUnderTheStatusItIsShownAt(t *testing.T) {
	s, _ := newTestSessionDB(t)
	newWorkTask(t, s, "anchor", "seed-anchor", map[string]any{"status": workStatusRunning})

	seedStoredStatus(t, s, "wait", workStatusBlockedLegacy)
	seedTaskBook(t, s, "wait", map[string]any{
		workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "2026-11-28T10:00:00Z", "retry": true,
		},
	})
	if got := taskStatusOf(t, s, "wait"); got != workStatusRunning {
		t.Fatalf("the technical wait is shown at %q, want running", got)
	}
	answer, code := workCall(t, s, taskReviewResumeTool,
		closingArgs(t, s, taskReviewResumeTool, "wait", "wait-resume"))
	if code != "conflict" {
		t.Fatalf("resume on a task with no open review = %s %v, want conflict", code, answer)
	}
	reason := answer["error"].(string)
	if !strings.Contains(reason, "reads it as "+workStatusRunning) {
		t.Errorf("the basis note does not name the status the row is shown at: %q", reason)
	}
	if strings.Contains(reason, "reads it as "+workStatusReview) {
		t.Errorf("the basis note still says review for a technical wait: %q", reason)
	}

	// A legacy row with no statement reads as review, and there the note does say
	// review — so the fix is the resolved status travelling through, not the word
	// being swapped for another constant.
	seedStoredStatus(t, s, "silent", workStatusBlockedLegacy)
	seedTaskBook(t, s, "silent", map[string]any{"note": "승인 기다리는 중"})
	if got := taskStatusOf(t, s, "silent"); got != workStatusReview {
		t.Fatalf("the silent legacy row is shown at %q, want review", got)
	}
	quiet, code := workCall(t, s, taskReviewResumeTool,
		closingArgs(t, s, taskReviewResumeTool, "silent", "silent-resume"))
	if code != "conflict" {
		t.Fatalf("resume on a shown-review legacy row = %s %v, want conflict", code, quiet)
	}
	if reason := quiet["error"].(string); !strings.Contains(reason, "reads it as "+workStatusReview) {
		t.Errorf("the silent legacy row's note = %q, want review named", reason)
	}
}

// closingArgs is one well-formed call to either closing tool, so a refusal under
// test is the rule being checked and not a missing argument.
func closingArgs(t *testing.T, s *sessionDB, tool, id, tag string) map[string]any {
	t.Helper()
	args := map[string]any{
		"task_id": id, "request_id": tag,
		"expected_version":      taskVersionOf(t, s, id),
		"expected_book_version": bookVersionOf(t, s, id),
	}
	if tool == taskReviewResumeTool {
		args["outcome"] = map[string]any{
			"evidence": "설치 범위에 레포가 들어왔고 ls-remote 가 통한다", "remaining": "대조를 이어간다",
		}
		return args
	}
	// A completion names the turn the acceptance is on — the person's own
	// latest submitted request — rather than asserting a boolean about what
	// somebody else said (AC-N15).
	args["outcome"] = map[string]any{
		"accepted": true, "evidence": "본인이 결과를 수락했다",
		"accepted_turn_id":    latestSubmittedRequestTurn(t, s, id),
		"completion_criteria": "PR 이 머지되면 끝",
	}
	return args
}

// latestSubmittedRequestTurn answers the turn id of the task's newest turn that
// carries a person's submitted request. Fixtures read it rather than counting:
// the walk to a state puts turns on a task, so which turn the acceptance is on
// is a fact about the task and not a number a test can know.
func latestSubmittedRequestTurn(t *testing.T, s *sessionDB, id string) int64 {
	t.Helper()
	row := workRow(t, s,
		`SELECT id AS v FROM sp_work_turns
		  WHERE task_id=? AND request IS NOT NULL AND trim(request) <> ''
		  ORDER BY id DESC LIMIT 1`, id)
	if row == nil {
		t.Fatalf("task %s carries no submitted request to accept", id)
	}
	return row["v"].(int64)
}

func bookVersionOf(t *testing.T, s *sessionDB, id string) float64 {
	t.Helper()
	_, book := taskGuardsOf(t, s, id)
	return book
}
