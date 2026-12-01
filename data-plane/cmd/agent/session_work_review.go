// `review` is the one status a person's judgement puts a task in, and the three
// moves into and out of it (AC-N13).
//
// What this replaced: the domain carried two statuses for "not moving" —
// `blocked` and `review` — and nothing said which was which. In practice both
// meant the same thing, that the work had reached something only the person
// could settle, and having two names for it cost twice: a reader had to ask for
// both to see everything waiting on them, and a writer had to guess which one
// the other side would filter on. So there is one: `review`. Nothing is renamed
// into existence beside it — no "waiting", no "held", no second chip — because a
// second name for one fact is the problem rather than the fix.
//
// `blocked` does not become a different status and it does not disappear from
// the slots that already hold it. It becomes an **alias on input** and a
// **classification on output**:
//
//   - On input (a status filter, a task_put) `blocked` is accepted and read as
//     `review`. An older writer and a filter somebody saved last month keep
//     working, and nothing new is stored under the word.
//   - On output, a row an older image wrote as `blocked` is resolved to the
//     status it actually is, from evidence that is already there. It is never
//     answered as `blocked`, never answered as `unknown`, and never left out of
//     a page — the stored byte and what decided travel with it
//     (`stored_status`, `status_basis`) so nobody has to take the resolution on
//     trust.
//
// The resolution is deliberately not a blanket mapping. A slot holds two
// different things under the one old word, and flattening them either invents a
// decision for a person who has none to make, or quietly resumes work nobody
// approved:
//
//   - **A person has to decide** → `review`. This is the default and the
//     ambiguous case: a row whose bookkeeping says nothing at all is a row this
//     code cannot explain, and the safe reading of "cannot explain" is that
//     somebody should look.
//   - **A pre-approved technical wait is running** → `running`, and only on a
//     structured, explicit statement in the parent's own bookkeeping that names
//     the three facts such a wait has: who owns it, when it is due, and what
//     retry is allowed (`details.technical_wait`). A CI run in flight is not a
//     question for anybody, and parking it in `review` would put a decision in
//     front of a person that does not exist.
//
// Prose does not count, a string that reads like an approval does not count,
// and a malformed statement is reported rather than guessed at — the same rule
// the cancellation backfill follows, for the same reason: this runs over work a
// person already has.
//
// The three moves. They carry the evidence a status on its own cannot, and they
// are not a fence around a bare status write: the agreed contract is that a task
// record is a full replacement under version CAS with no transition *table* on
// the status value, because the correction it names (a task written `completed`
// when nobody had decided anything, put back to `review`) depends on that
// (session_work_tasks.go). So task_put still writes any status in the domain,
// with one exception that is not a transition table either: a task **shown** as
// `review` is not left by task_put at all, because the one thing that leaves
// review is the person it is waiting on submitting their request.
//
// Which is the thing to be clear about, since these three are easy to read as
// the whole path: **none of them is the exit from `review`.**
//
//	the person's own submitted request
//	                      review -> planned, in the transaction that stores
//	                      their words (session_work_views.go). A sentence they
//	                      picked from the ones offered, or their own words.
//	                      This — and only this — is the exit. Everything a
//	                      parent might mistake for it (a draft a pick filled,
//	                      a deferral, an approval granted somewhere else, a
//	                      result somebody accepted) is recorded *beside* the
//	                      open question while the task stays in review.
//
//	task_review_open      -> review, from whatever the task is at. Records, in
//	                      one transaction, the exact target, the scope, the
//	                      official approval route, the question a person can
//	                      answer and the basis for asking — and asks it on the
//	                      turn the parent is already in. Asking the same thing
//	                      twice is not a second review.
//	task_review_resume    -> running, on a task that **already left** review on
//	                      their stored request and still carries the open
//	                      record. Called while the task is still shown at
//	                      `review` it is a conflict. Only with the confirmation
//	                      named, and only when there is work left — an approval
//	                      that is not applied is not a confirmation, so the
//	                      task stays where the request left it.
//	task_review_complete  -> completed, on a task in that same state. Also a
//	                      conflict while the task is shown at `review`. Only
//	                      when the result was accepted, the task's own
//	                      completion criteria are echoed back verbatim, no
//	                      request is still open and nothing is left — so a
//	                      completion cannot follow a submission directly: the
//	                      request turn it arrived on has to be closed first.
//
// None of the three touches a turn's `request`, `instruction`, `response` or
// `explanation`, and none closes a turn: the exchanges are what happened, and a
// status move does not rewrite how the task got here. What a review replaces is
// kept — the previous review, and the status a legacy row carried, go onto
// `details.review_history` rather than over the top of each other.
//
// What this does **not** claim: the platform cannot see whether an approval was
// really applied out there. What it can do is refuse a resume that names no
// confirmation, keep the named confirmation beside the task, and never move the
// task itself on the strength of a guess. That limit is stated here rather than
// papered over, because a gate that pretends to verify is worse than one that
// says what it checks.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// workStatusReview is the one status a person's judgement puts a task in,
	// and workStatusBlockedLegacy the word an older image wrote for the same
	// thing. The second is an alias on input and a classification on output; it
	// is in no domain list, so nothing offers it and nothing stores it.
	workStatusReview        = "review"
	workStatusBlockedLegacy = "blocked"
	workStatusRunning       = "running"
	workStatusPlanned       = "planned"
	workStatusCompleted     = "completed"

	// The three review calls. They are named for what they do to the task
	// rather than for the status they write, because the status is the easy
	// half — the checks are the point. Only the first of them moves a task into
	// review; the other two run after the person has answered, and neither is
	// the way out of it (that is their submitted request).
	taskReviewOpenTool     = "task_review_open"
	taskReviewResumeTool   = "task_review_resume"
	taskReviewCompleteTool = "task_review_complete"

	// workReviewKey is where an open review lives in the parent's own
	// bookkeeping, and workReviewHistoryKey where the ones before it went. Both
	// are inside `details`, which is the parent's record beside the task — the
	// agreed task gains no column (session_work_parent.go).
	workReviewKey        = "review"
	workReviewHistoryKey = "review_history"
	// workTechnicalWaitKey is where a pre-approved technical wait is stated. It
	// is the one statement that resolves a legacy `blocked` row to `running`,
	// so its shape is checked rather than trusted.
	workTechnicalWaitKey = "technical_wait"

	// workReviewTextMax bounds one review's fields for the reason a task's text
	// is bounded: the slot's storage budget is shared with the session's own
	// archive, so a review is a review and not an attachment. The whole
	// bookkeeping record is bounded again at workLegacyBytesMax.
	workReviewTextMax = 4096
	// workReviewHistoryKept bounds how many closed reviews are carried. The
	// oldest go first, and the count is bounded rather than the bytes so that
	// what is kept is whole entries — half a record of why a task was held is
	// worse than one fewer.
	workReviewHistoryKept = 32
)

// workReviewInput is one decision a person has to make, as the monitor records
// it. Every field is required: a review that names no target, no scope or no
// route is not something a person can act on, and a review with no question is
// not something they can answer.
type workReviewInput struct {
	// Target is exactly what the decision is about — the repository, the pull
	// request, the resource. Not a category.
	Target string `json:"target"`
	// Scope is how far the decision reaches, so that granting it is not
	// open-ended.
	Scope string `json:"scope"`
	// Route is the official way this is approved. It is recorded because a
	// question without one leaves the person to find the door themselves.
	Route string `json:"route"`
	// Question is what the person is asked, in the monitor's own words, and it
	// is stored verbatim. Nothing here rewrites it or dresses it up.
	Question string `json:"question"`
	// Basis is why this is being asked — what was observed that made the
	// decision necessary. It is what a reader checks the question against.
	Basis string `json:"basis"`
	// Choices are sentences the person may send instead of writing their own.
	// They are a draft, not a permission and not a submission: pressing one
	// fills the request box, and what moves the task is the monitor reading
	// what came back (AC-N8).
	Choices []workChoice `json:"choices,omitempty"`
}

// workReviewOutcome is how a review ends. Which fields matter depends on which
// of the two ways out is being taken, and each refuses what it cannot check.
type workReviewOutcome struct {
	// Evidence is what confirmed the decision was applied — the status that
	// appeared, the permission that now answers, the run that went green. A
	// resume with nothing here is refused: the platform cannot see out there,
	// so the confirmation has to be named by whoever did see it.
	Evidence string `json:"evidence,omitempty"`
	// Remaining is what is left to do. A resume requires it (otherwise the task
	// is finished, not resumed) and a completion requires it to be empty.
	Remaining string `json:"remaining,omitempty"`
	// Accepted says the final result was accepted. Only a completion reads it,
	// and only `true` completes.
	Accepted *bool `json:"accepted,omitempty"`
	// AcceptedTurnID is the turn carrying the person's own submitted request
	// that *is* the acceptance. Required by a completion, and checked rather
	// than trusted: it has to be this task's **latest** request turn.
	//
	// The boolean above was not enough, and #150 measured why — a writer that
	// set `accepted: true` completed a task whose person had actually rejected
	// the result on their last message. "Accepted" is a fact about what they
	// said, so it is read from what they said: naming an older turn is refused,
	// which means a rejection that arrived after the acceptance cannot be
	// stepped over.
	AcceptedTurnID *int64 `json:"accepted_turn_id,omitempty"`
	// AcceptedRequest is that turn's stored request, verbatim. Naming the turn
	// was not enough — it is the latest turn whether they accepted, held,
	// rejected or asked for something else, so an id match said nothing about
	// *what* they said (#150). Echoing it puts the sentence the completion
	// claims to be acting on into the call, where the server compares it with
	// what is stored and a reader of the history can see it.
	AcceptedRequest string `json:"accepted_request,omitempty"`
	// CompletionCriteria is the task's own completion criteria, echoed back
	// verbatim. It is how "the criteria were met" is a statement about *these*
	// criteria rather than about whatever the caller remembers — a mismatch is
	// refused rather than resolved.
	CompletionCriteria *string `json:"completion_criteria,omitempty"`
}

// isReviewTool reports whether a name is one of the three moves.
func isReviewTool(name string) bool {
	switch name {
	case taskReviewOpenTool, taskReviewResumeTool, taskReviewCompleteTool:
		return true
	}
	return false
}

func reviewToolDefinitions() []map[string]any {
	str := func() map[string]any { return map[string]any{"type": "string"} }
	integer := func(min int) map[string]any {
		return map[string]any{"type": "integer", "minimum": min, "maximum": requestSafeInt}
	}
	choice := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"label":        map[string]any{"type": "string", "description": "What the person sees on the choice (at most 80 characters)."},
			"action":       map[string]any{"type": "string", "enum": workDecisions, "description": "What taking this choice decides: accept (this result is what I wanted — the only decision a completion may stand on), reject, cancel or correct. Optional: leave it out for a question that only wants their words back, and that choice settles nothing terminal. The words cannot carry this — a rejection reads as plainly as an acceptance — so it is declared here and recorded against the turn when they pick."},
			"request_text": map[string]any{"type": "string", "description": "The sentence pressing it puts in their request box (at most 1000 characters)."},
		},
		"required": []string{"label", "request_text"}, "additionalProperties": false,
	}
	review := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"target":   map[string]any{"type": "string", "description": "Exactly what the decision is about — this repository, this pull request, this resource. Not a category."},
			"scope":    map[string]any{"type": "string", "description": "How far the decision reaches, so granting it is not open-ended."},
			"route":    map[string]any{"type": "string", "description": "The official way this is approved, so the person is not left to find the door."},
			"question": map[string]any{"type": "string", "description": "What the person is asked, in your own words. Stored verbatim — it is not rewritten or dressed up."},
			"basis":    map[string]any{"type": "string", "description": "What was observed that made this decision necessary. It is what a reader checks the question against."},
			"choices":  map[string]any{"type": "array", "maxItems": workChoiceMax, "items": choice},
		},
		"required": []string{"target", "scope", "route", "question", "basis", "choices"}, "additionalProperties": false,
	}
	outcome := func(properties map[string]any, required []string) map[string]any {
		return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
	}
	return []map[string]any{
		{
			"name": taskReviewOpenTool,
			"description": "Moves a task to review because something has come up that only the person can settle, and records it on the turn you are in: the exact target, how far the decision reaches, the official approval route, the question they can answer and what you saw that made it necessary. " +
				"One call, one transaction — the question and the status cannot land apart. " +
				"Ask from running. From planned only the outstanding, unapplied question on its official receipt can be reopened. Correcting completed requires the latest correct choice on that completed result; use task-id/turn/result-turn-id as its target. " +
				"Asking the same thing again is not a second review: a call naming the same target, scope and route while that review is still open answers already_open and writes nothing, so a retry or a fresh request from the person never stacks approvals. A different decision while one is open is a conflict. " +
				"This is not for a technical wait. A CI run in flight or a retry the policy already allows is not a question for anybody — it stays running, with its owner, due and retry recorded in " +
				taskBookPutTool + " under details." + workTechnicalWaitKey + ".",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(),
				"turn_id":               integer(1),
				"expected_version":      integer(1),
				"expected_turn_version": integer(1),
				"expected_book_version": integer(1),
				"review":                review,
			}, "required": []string{"task_id", "request_id", "turn_id",
				"expected_version", "expected_turn_version", "expected_book_version", "review"},
				"additionalProperties": false},
		},
		{
			"name": taskReviewResumeTool,
			"description": "Moves a task to running once the person you were waiting on has submitted their request and you have read what came back: the decision is actually in force and there is more for the work to do. " +
				"It does not take a task out of review, and calling it on a task still shown at review is a conflict — the one thing that leaves review is that person's own submitted request, which receives the task as " + workStatusPlanned + " in the transaction that stores their words. This call is what you do next, on a task that already left review that way and still carries the open record. " +
				"So: pressing a choice fills a draft, submitting it becomes the next turn and moves the task to " + workStatusPlanned + ", and this is the separate third step where you say you have read it. A draft, a deferral, an approval granted somewhere else and a result somebody accepted are none of them that submission — record those beside the open question with " + taskBookPutTool + " or turn_patch and wait for it. " +
				"The submitted request turn must be claimed, dispatched and carry the worker\u0027s observed intake sequence. outcome.evidence names what confirmed the decision is in force. " +
				"outcome.remaining says what is left; a task with nothing left is finished rather than resumed, so that is " + taskReviewCompleteTool + ". " +
				"The turns are left exactly as they are: the question stays asked and the exchanges stay as they happened. What this review was about goes onto details." + workReviewHistoryKey + " with the confirmation beside it.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(),
				"expected_version":      integer(1),
				"expected_book_version": integer(1),
				"outcome": outcome(map[string]any{
					"evidence":  map[string]any{"type": "string", "description": "What confirmed the decision is in force, read from what came back after they submitted their request. Required — a resume that names nothing is refused, and their submission is a precondition of this call rather than the confirmation itself."},
					"remaining": map[string]any{"type": "string", "description": "What is left to do. Required — a task with nothing left is completed, not resumed. Empty is not how you say the decision went unapplied: that leaves the task where it is."},
				}, []string{"evidence", "remaining"}),
			}, "required": []string{"task_id", "request_id", "expected_version", "expected_book_version", "outcome"},
				"additionalProperties": false},
		},
		{
			"name": taskReviewCompleteTool,
			"description": "Completes a task once the person you were waiting on has submitted their request and what came back is the accepted final result with nothing left. " +
				"Only running work may complete. Submission of an accept choice moves review to planned, never completed. Take the receipt via " + taskReviewResumeTool + " after its actual dispatch and intake, collect its final and end, then complete against the accepted result turn. Free text and receipts without a bound result are not terminal decisions. " +
				"First record the verifier’s completion_check on the accepted result turn using task_book_put. Every one of these has to hold: outcome.accepted is true (the final result was accepted), outcome.completion_criteria repeats the task's own criteria verbatim (so \"the criteria were met\" is about these criteria and not about what you remember — a mismatch is refused), outcome.remaining is empty, no request is still open on any turn, and no decision is left unapplied. " +
				"It closes the open review rather than requiring one to have been closed already — the person accepting the result is what settles the decision they were asked about, and outcome.evidence has to say how that acceptance was observed. " +
				"A task that records no completion criteria cannot be completed this way: write them with task_put first, because there is otherwise nothing to have met. " +
				"The ordinary pre-approved path is untouched — a task that never needed anybody's judgement still goes planned → running → completed with task_put.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(),
				"expected_version":      integer(1),
				"expected_book_version": integer(1),
				"outcome": outcome(map[string]any{
					"accepted":            map[string]any{"type": "boolean", "description": "The final result was accepted. Only true completes, and true on its own does not — the acceptance is read from accepted_turn_id and accepted_request."},
					"accepted_turn_id":    integer(1),
					"accepted_request":    map[string]any{"type": "string", "description": "The person's own submitted request, verbatim, from the turn named by accepted_turn_id. Checked against what is stored: a completion that cannot echo what they actually said is not reading their acceptance."},
					"evidence":            map[string]any{"type": "string", "description": "How that acceptance was observed. Required — a submitted sentence, a deferral or an approval that was never applied is not an acceptance. The submission is what makes this call reachable at all; the acceptance is a separate observation on top of it."},
					"completion_criteria": map[string]any{"type": "string", "description": "The task's own completion_criteria, verbatim."},
					"remaining":           map[string]any{"type": "string", "description": "What is left. Must be empty or absent."},
				}, []string{"accepted", "accepted_turn_id", "accepted_request", "evidence", "completion_criteria"}),
			}, "required": []string{"task_id", "request_id", "expected_version", "expected_book_version", "outcome"},
				"additionalProperties": false},
		},
	}
}

func validateReviewTool(name string, a workArgs) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if !workID.MatchString(a.TaskID) {
		return bad("task_id must be 1..128 letters, digits, _ or -")
	}
	if a.ExpectedVersion == nil || *a.ExpectedVersion < 1 || *a.ExpectedVersion > requestSafeInt {
		return bad("expected_version must be the task's current version")
	}
	if a.ExpectedBookVersion == nil || *a.ExpectedBookVersion < 1 || *a.ExpectedBookVersion > requestSafeInt {
		return bad("expected_book_version must be the book_version " + taskBookGetTool + " returned")
	}
	if name == taskReviewOpenTool {
		if a.TurnID == nil || *a.TurnID < 1 || *a.TurnID > requestSafeInt {
			return bad("turn_id must be the turn you are recording this question on")
		}
		if a.ExpectedTurnVersion == nil || *a.ExpectedTurnVersion < 1 || *a.ExpectedTurnVersion > requestSafeInt {
			return bad("expected_turn_version must be the turn_version the task's turns were read at")
		}
		return validateReviewInput(a.Review)
	}
	if a.Outcome == nil {
		return bad("outcome required")
	}
	if len(a.Outcome.Evidence) > workReviewTextMax || len(a.Outcome.Remaining) > workReviewTextMax {
		return bad(fmt.Sprintf("evidence and remaining must each be at most %d characters", workReviewTextMax))
	}
	if name == taskReviewResumeTool {
		if strings.TrimSpace(a.Outcome.Evidence) == "" {
			return bad("outcome.evidence must name what confirmed the decision is in force — " +
				"this platform cannot see that for itself, so a resume that names nothing is refused")
		}
		if strings.TrimSpace(a.Outcome.Remaining) == "" {
			return bad("outcome.remaining must say what is left to do — a task with nothing left is finished, " +
				"which is " + taskReviewCompleteTool)
		}
		return nil
	}
	if a.Outcome.AcceptedTurnID == nil || *a.Outcome.AcceptedTurnID < 1 {
		return bad("outcome.accepted_turn_id must be the turn carrying the person's own " +
			"submitted request that accepts the result — a boolean on its own is the writer's " +
			"word for what somebody else said")
	}
	if strings.TrimSpace(a.Outcome.AcceptedRequest) == "" {
		return bad("outcome.accepted_request must be that turn's request verbatim — naming the " +
			"turn is not enough, because it is the latest turn whether they accepted, held or " +
			"asked for something else")
	}
	if a.Outcome.Accepted == nil || !*a.Outcome.Accepted {
		return bad("outcome.accepted must be true — a result that was not accepted is not a completion")
	}
	// Named for the reason a resume names its confirmation: the acceptance is
	// something only the person gave and only the monitor saw, so a completion
	// that cannot say how it was observed is a claim rather than a record. It is
	// also what separates a real acceptance from a permission somebody said they
	// would grant and never applied.
	if strings.TrimSpace(a.Outcome.Evidence) == "" {
		return bad("outcome.evidence must name how the final acceptance was observed — " +
			"a submitted sentence, a deferral or an approval that was never applied is not one")
	}
	if a.Outcome.CompletionCriteria == nil {
		return bad("outcome.completion_criteria must repeat the task's own criteria verbatim")
	}
	if strings.TrimSpace(a.Outcome.Remaining) != "" {
		return bad("outcome.remaining must be empty to complete — what is left means the task is not done")
	}
	return nil
}

func validateReviewInput(review *workReviewInput) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if review == nil {
		return bad("review required")
	}
	for field, value := range map[string]string{
		"target": review.Target, "scope": review.Scope, "route": review.Route,
		"question": review.Question, "basis": review.Basis,
	} {
		if strings.TrimSpace(value) == "" {
			return bad("review." + field + " is required — " + reviewFieldReason(field))
		}
		if len(value) > workReviewTextMax {
			return bad(fmt.Sprintf("review.%s must be at most %d characters", field, workReviewTextMax))
		}
	}
	// At least one, because the exit from review is now the person's own
	// submission: a question that offers nothing leaves them only free text to
	// get the work moving again. Free text is never taken away by this — the
	// request route accepts their own words whether choices were offered or not
	// — so what this requires is that there is also something to pick.
	if len(review.Choices) == 0 {
		return bad("review.choices must offer at least one real sentence the person can send — " +
			"the one way out of review is their own submitted request, and a question that offers nothing " +
			"leaves them only free text. Their own words stay available either way")
	}
	if len(review.Choices) > workChoiceMax {
		return bad(fmt.Sprintf("at most %d choices — a person picks from a short list or writes their own", workChoiceMax))
	}
	real := 0
	for _, offered := range review.Choices {
		if strings.TrimSpace(offered.Label) == "" || len(offered.Label) > workChoiceLabelMax {
			return bad(fmt.Sprintf("each choice label must be 1..%d characters", workChoiceLabelMax))
		}
		if strings.TrimSpace(offered.RequestText) == "" || len(offered.RequestText) > workChoiceTextMax {
			return bad(fmt.Sprintf("each choice request_text must be 1..%d characters", workChoiceTextMax))
		}
		if offered.Action != "" && !containsString(workDecisions, offered.Action) {
			return bad("each choice action must be one of " + strings.Join(workDecisions, ", ") +
				" — it is what taking the choice decides, and a word nothing reads is worse than " +
				"none. Leave it out for a question that only wants their words back")
		}
		if !isFreeInputPlaceholder(offered.Label) && !isFreeInputPlaceholder(offered.RequestText) {
			real++
		}
	}
	// Non-empty is not the same as meaningful. A question whose only offer is
	// "write your own" offers nothing — free text is already there, on every
	// question, so putting it in the list as the one choice is a question
	// dressed as a question (audit 367). At least one of the offered sentences
	// has to be something other than the input box they already have.
	if real == 0 {
		return bad("review.choices offers only free input, which every question already has — " +
			"at least one choice has to be a real sentence the person can send as it stands. " +
			"Their own words stay available either way, so this takes nothing away")
	}
	if isFreeInputPlaceholder(review.Question) {
		return bad("review.question is a placeholder, not a question — write what the person is " +
			"being asked, in your own words; it is stored verbatim and it is what a reader checks " +
			"the basis against")
	}
	return nil
}

// workFreeInputPlaceholders are the phrases that mean "type something here".
// It is a list rather than a rule because that is what the thing is: a handful
// of labels an author reaches for when they have not written a choice yet. The
// list cannot be complete and does not try to be — it catches the ones the
// audit actually found, and the surrounding checks (non-empty, bounded, at
// least one real offer) do the rest.
var workFreeInputPlaceholders = []string{
	"직접 입력", "직접입력", "자유 입력", "자유입력", "직접 작성", "직접 쓰기",
	"write your own", "free text", "free input", "type your own", "other",
	"기타", "...", "n/a",
}

func isFreeInputPlaceholder(text string) bool {
	folded := strings.ToLower(strings.TrimSpace(text))
	for _, placeholder := range workFreeInputPlaceholders {
		if folded == strings.ToLower(placeholder) {
			return true
		}
	}
	return false
}

// reviewFieldReason says why a field cannot be left out, so a refusal teaches
// the shape instead of only rejecting it.
func reviewFieldReason(field string) string {
	switch field {
	case "target":
		return "a decision about a category is not one anybody can give"
	case "scope":
		return "an approval with no reach is open-ended"
	case "route":
		return "a question with no official route leaves the person to find the door"
	case "question":
		return "a review the person cannot answer is a dead end"
	default:
		return "what you saw is what a reader checks the question against"
	}
}

func runReviewTool(ctx context.Context, tx *sql.Tx, name string, a workArgs, now time.Time) (any, error) {
	switch name {
	case taskReviewOpenTool:
		return openTaskReview(ctx, tx, a, now)
	case taskReviewResumeTool:
		return closeTaskReview(ctx, tx, a, now, workStatusRunning)
	case taskReviewCompleteTool:
		return closeTaskReview(ctx, tx, a, now, workStatusCompleted)
	}
	return nil, workFail("invalid_argument", "unknown review tool")
}

// openTaskReview records one decision and moves the task to review in the same
// transaction, so the question and the status cannot land apart.
func openTaskReview(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	// The app submits a choice by its text and turn. Check new offers after
	// receipt replay so an older committed request can still be replayed.
	offered := make(map[string]bool, len(a.Review.Choices))
	for _, choice := range a.Review.Choices {
		if offered[choice.RequestText] {
			return nil, workFail("invalid_argument", "each review choice needs a distinct request_text")
		}
		offered[choice.RequestText] = true
	}
	task, err := loadWorkTask(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	// Any status may be the one before this. There is no source this refuses,
	// deliberately: the correction the owner's target-state document names is a
	// task sitting at `completed` with no decision ever recorded, and the whole
	// point of that correction is that it carries the person's own statement and
	// the monitor's check — which is this call's arguments. Refusing `completed`
	// here would send that correction through a bare status write, losing the
	// evidence on the one move that exists to preserve it.
	details, err := readReviewDetails(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	// Asking the same thing again is not a second review. This is checked
	// before any counter is taken, so a retry of an answer the caller never saw
	// — and a fresh request from the person about the same decision — costs a
	// repeated call and never a duplicate approval.
	openShown, err := workStatusAsShown(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	open, found := openReviewOf(details)
	if found && openShown != workStatusPlanned {
		if sameReviewSubject(open, a.Review) {
			answer, answerErr := resolveWorkTaskAnswer(ctx, tx, task)
			if answerErr != nil {
				return nil, answerErr
			}
			return map[string]any{
				"task": answer, "review": open, "already_open": true, "task_version": task.Version,
			}, nil
		}
		return nil, workFail("conflict", "this task is already in review about "+
			reviewSubjectLine(open)+" — settle or resume that one before asking something else, "+
			"so a person is never holding two open decisions on one task")
	}
	turn, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
	if err != nil {
		return nil, err
	}
	if turn.EndedAt != nil {
		return nil, workFail("conflict", "that turn has ended — a question cannot be asked on an exchange that is over; "+
			"append the turn you are in and record it there")
	}
	if turn.Question != nil {
		return nil, workFail("conflict", "that turn already asks a question — a person was shown it, "+
			"so it is not rewritten here")
	}
	if openShown == workStatusCompleted {
		resultID, err := terminalDecisionResult(ctx, tx, task.ID, workDecisionCorrect)
		if err != nil {
			return nil, err
		}
		if a.Review.Target != workResultTarget(task.ID, resultID) {
			return nil, workFail("conflict", "correction names a different result")
		}
	} else {
		source := task
		source.Status = openShown
		needsPerson := openShown == workStatusRunning
		if openShown == workStatusPlanned && found {
			_, decided, err := decisionOfTurn(ctx, tx, turn.ID)
			if err != nil {
				return nil, err
			}
			applied, known := open["applied"].(bool)
			needsPerson = !decided && known && !applied && sameReviewSubject(open, a.Review)
		}
		if err := checkReviewAskSource(ctx, tx, source, turn.ID, a.Review, needsPerson); err != nil {
			return nil, err
		}
	}
	if _, _, err = requireWorkTaskVersion(ctx, tx, a.TaskID, *a.ExpectedVersion, a.ExpectedTurnVersion); err != nil {
		return nil, err
	}
	if _, err = swapWorkGuard(ctx, tx, a.TaskID, workGuardBook, *a.ExpectedBookVersion); err != nil {
		return nil, err
	}
	// The question goes on the turn verbatim, with the choices beside it. The
	// choices are a draft the person may send; what moves the task is the
	// monitor reading what came back (AC-N8).
	if _, err = tx.ExecContext(ctx,
		"UPDATE sp_work_turns SET question=?,choices=? WHERE task_id=? AND id=?",
		a.Review.Question, encodeWorkChoices(a.Review.Choices), a.TaskID, *a.TurnID); err != nil {
		return nil, err
	}
	for _, choice := range a.Review.Choices {
		if choice.Action == workDecisionAccept || choice.Action == workDecisionCancel || choice.Action == workDecisionCorrect {
			if a.Review.Target != workResultTarget(task.ID, *a.TurnID) {
				return nil, workFail("conflict", "terminal choices must name this result turn as their target")
			}
			if err := rememberResultOffer(ctx, tx, task.ID, *a.TurnID); err != nil {
				return nil, err
			}
			break
		}
	}
	record := map[string]any{
		"target": a.Review.Target, "scope": a.Review.Scope, "route": a.Review.Route,
		"question": a.Review.Question, "basis": a.Review.Basis,
		"turn_id": *a.TurnID, "opened_at": workNow(now), "applied": false,
	}
	// A legacy row's own word is kept: it is the only record that this task was
	// once written as blocked, and the move overwrites the status byte.
	if task.Status == workStatusBlockedLegacy {
		record["from_status"] = workStatusBlockedLegacy
	}
	details[workReviewKey] = record
	if err = writeReviewDetails(ctx, tx, a.TaskID, details); err != nil {
		return nil, err
	}
	openEvent := workEventAsk
	if openShown == workStatusCompleted {
		// The repair the product documents: a task recorded finished when the
		// person had decided nothing goes back to review on their stated
		// correction. A separate event because what it means is different, and a
		// reader of the history should be able to tell the two apart.
		openEvent = workEventCorrect
	}
	moved, err := setWorkTaskStatus(ctx, tx, task, openShown, workStatusReview, openEvent,
		workTransitionEvidence{turnID: a.TurnID, note: "review opened"}, now)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"task": workTaskAnswer{workTask: moved}, "review": record, "already_open": false,
		"task_version": moved.Version,
	}, nil
}

// closeTaskReview settles a review that the person has **already answered** —
// it is not the way out of review, which is their own submitted request. What
// it does is take the task on from where that request left it, with the checks
// of whichever way is being taken. Both ways share everything except what they
// have to be sure of, so they share the code: a resume and a completion that
// drifted apart would be two different ideas of what review means.
func closeTaskReview(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time, to string) (any, error) {
	task, err := loadWorkTask(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	effective, basis, err := resolveWorkStatus(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	details, err := readReviewDetails(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	open, hasOpen := openReviewOf(details)
	// A review is settled here when the task still **carries** an open record —
	// and not when it is merely **at** review, which is the clause right below
	// and a refusal. The two are different sentences, and only the second one
	// opens these calls.
	//
	// A stored request moves a task that was waiting on a person out of review
	// and into `planned` in the transaction that stores it (receipt: the words
	// arrived, nobody has picked them up yet; session_work_views.go). The
	// decision it was waiting on is not settled by somebody sending a sentence,
	// so the recorded review stays open — and the status byte no longer says
	// `review`. Asking only the byte left the monitor with no way to close its
	// own review once the person had answered: the two calls that carry the
	// evidence both refused, measured on the combined tree.
	//
	// So the question is the record, not the word. That also means this is not
	// a rule about `planned`: a task at any status that still carries an open
	// review can be settled, and a task that carries none cannot — which is the
	// old sentence, kept for every task that never had one.
	// The one exit from review is the person's own submitted request (AC-N7
	// 7번): a sentence they picked from the ones offered, or their own words,
	// stored through the request route, which receives the task as `planned` in
	// the transaction that stores it. **These two calls are not that exit.**
	//
	// An earlier revision of this file let them be, and that was the hole the
	// server contract names: with the generic writer fenced, `task_review_resume`
	// still took a task from `review` to `running` with no request stored at
	// all. A deferral, an approval granted elsewhere and a result somebody
	// accepted are not the request either — they are things to record beside
	// the question while it stays open.
	//
	// So the question is put to the same read path the receipt and the generic
	// writer ask (`workStatusAsShown`): the three writers cannot disagree about
	// which tasks are in review.
	shown, err := workStatusAsShown(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	if shown == workStatusReview {
		return nil, workFail("conflict", "this task is at "+workStatusReview+
			", and the only thing that leaves it is the person it is waiting on sending a request — "+
			"their pick or their own words, stored on the task, which receives it as "+
			workStatusPlanned+". "+to+" here would settle their question for them. "+
			"A draft, a deferral, an approval granted elsewhere and a result somebody accepted are none of them that request: "+
			"record those beside the question with "+taskBookPutTool+" or turn_patch and wait for it"+
			legacyBasisSuffix(task, effective, basis))
	}
	if !hasOpen && !(shown == workStatusRunning && to == workStatusCompleted) {
		return nil, workFail("conflict", "this task is at "+effective+
			" and carries no open review, so there is no question here for this call to settle — "+
			"only a task whose recorded review is still open is settled this way"+
			legacyBasisSuffix(task, effective, basis))
	}
	// Out of review with the review still open: that is the receipt state, and
	// the only thing that produces it is the request route. Asked positively
	// rather than assumed, so these calls cannot be opened by some other write
	// that merely moved the status off `review`.
	answered, err := reviewAnsweredByARequest(ctx, tx, a.TaskID, open)
	if err != nil {
		return nil, err
	}
	if !answered {
		return nil, workFail("conflict", "this task left "+workStatusReview+
			" without the person's request being stored on it, so there is nothing here that settled the question — "+
			"the request route is the one exit, and it stores their words as the next turn. "+
			"If the status was moved some other way, put it back with task_put and wait for them")
	}
	// Checked here as well as in the conditional UPDATE below, so a caller
	// holding a version the task has moved past is told that before anything
	// is read or built on it. The UPDATE is still the swap that excludes.
	if task.Version != *a.ExpectedVersion {
		return nil, workFail("conflict", "expected_version does not match the task's current version")
	}
	// A completion closes the open review rather than requiring it to have been
	// closed already — that is what completing *is*: the person accepted the
	// result, so the decision they were asked about is settled by the same act.
	//
	// An earlier revision refused a completion while a review was open, meaning
	// a formally opened review could only ever be completed by first resuming it
	// — review → running → review → completed — and the only completions this
	// code could actually reach were on tasks whose review nobody had recorded.
	// Measured on the combined tree, which is where it showed: the receipt
	// state is an open review by construction.
	//
	// What keeps an *unsettled* decision from completing is not this check but
	// the four below plus the evidence the caller has to name: a submission
	// alone leaves a request turn with no ended_at, an unapplied permission is
	// one nobody can name a confirmation for, and an explanation or a deferral
	// satisfies neither. None of them is a completion.
	if to == workStatusCompleted {
		if err = requireCompletableTask(ctx, tx, task, a.Outcome); err != nil {
			return nil, err
		}
		if shown != workStatusRunning {
			return nil, workFail("conflict", "take the submitted request before completing its result")
		}
		result, err := terminalDecisionResult(ctx, tx, task.ID, workDecisionAccept)
		if err != nil {
			return nil, err
		}
		if err = requireObservedEnd(ctx, tx, task.ID, *a.Outcome.AcceptedTurnID); err != nil {
			return nil, err
		}
		if err = requireNoOutstandingAssignment(ctx, tx, task.ID); err != nil {
			return nil, err
		}
		if err = rememberCompletedResult(ctx, tx, task.ID, result, task.Version+1); err != nil {
			return nil, err
		}
	} else {
		latestRequest, _, _, err := latestRequestTurnOf(ctx, tx, task.ID)
		if err != nil {
			return nil, err
		}
		_, latest, err := workTurnTail(ctx, tx, task.ID)
		if err != nil {
			return nil, err
		}
		if latest == nil || latest.ID != latestRequest {
			return nil, workFail("conflict", "take this review's submitted request, not another turn")
		}
		if err = requireGenericWriteEvidence(ctx, tx, task, workEventClaim); err != nil {
			return nil, err
		}
	}
	entry := map[string]any{
		"closed_at": workNow(now), "to_status": to,
		"evidence": a.Outcome.Evidence, "applied": true,
	}
	if a.Outcome.Remaining != "" {
		entry["remaining"] = a.Outcome.Remaining
	}
	if a.Outcome.Accepted != nil {
		entry["accepted"] = *a.Outcome.Accepted
	}
	// A legacy row carries no recorded review, so what is kept is the reading
	// that got it here: the stored word and the field that decided. Without
	// that, resuming a legacy row would erase the only account of why it was
	// ever held.
	if hasOpen {
		entry["review"] = open
	} else {
		entry["review"] = map[string]any{
			"from_status": task.Status, "status_basis": basis,
			"note": "no review was recorded on this task; the status was read from the stored word",
		}
	}
	// Where it was when it was settled. For a task the receipt had moved to
	// `planned` this is the only record that the decision was closed from the
	// queue rather than from review, and it is a fact about this closing rather
	// than about the review it closes — so it sits on the entry, not inside it.
	entry["from_status"] = task.Status
	details[workReviewHistoryKey] = appendReviewHistory(details[workReviewHistoryKey], entry)
	delete(details, workReviewKey)
	if _, err = swapWorkGuard(ctx, tx, a.TaskID, workGuardBook, *a.ExpectedBookVersion); err != nil {
		return nil, err
	}
	if err = writeReviewDetails(ctx, tx, a.TaskID, details); err != nil {
		return nil, err
	}
	closeEvent := workEventResume
	if to == workStatusCompleted {
		closeEvent = workEventAcceptAndComplete
	}
	moved, err := setWorkTaskStatus(ctx, tx, task, shown, to, closeEvent,
		workTransitionEvidence{note: "review " + string(closeEvent)}, now)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"task": workTaskAnswer{workTask: moved}, "closed": entry, "task_version": moved.Version,
	}, nil
}

// reviewAnsweredByARequest reports whether a formal user request is stored on
// this task *after* the review was opened — which is what makes the receipt
// state the receipt state rather than some other write that moved the status.
//
// Both request origins count. `app_request` is one stored through the route
// today; `user_request` is one a migration carried out of the ledger, and a
// slot that still holds those must not be told its person never answered.
// A review record with no turn recorded on it (one an older image wrote) is
// answered by any stored request, because there is no point to compare against
// and refusing would strand the task.
func reviewAnsweredByARequest(ctx context.Context, tx *sql.Tx, taskID string, open map[string]any) (bool, error) {
	after := int64(0)
	switch recorded := open["turn_id"].(type) {
	case float64:
		after = int64(recorded)
	case int64:
		after = recorded
	}
	var stored int
	err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM sp_work_turns t
		   JOIN sp_work_turn_origin o ON o.turn_id = t.id
		  WHERE t.task_id=? AND t.id>=? AND o.origin IN (?,?)`,
		taskID, after, workTurnOriginAppRequest, workTurnOriginUserRequest).Scan(&stored)
	return stored != 0, err
}

// requireCompletableTask is everything a completion has to be sure of beyond
// the status: the result was accepted, the criteria it was measured against are
// the task's own, nothing is left, and no request is still waiting for an
// answer.
func requireCompletableTask(ctx context.Context, tx *sql.Tx, task workTask, outcome *workReviewOutcome) error {
	// The acceptance, read from what the person actually said last. Three
	// questions, and each of them is one a writer cannot answer for them:
	// is there a submitted request on this task at all, is the turn named
	// *that* request, and is it the latest one — so a rejection that arrived
	// after an earlier acceptance cannot be stepped over by naming the older
	// turn (#150's second false positive).
	if outcome.AcceptedTurnID != nil {
		latest, author, found, err := latestRequestTurnOf(ctx, tx, task.ID)
		if err != nil {
			return err
		}
		if !found {
			return workFail("conflict",
				"no submitted request on this task, so there is nothing here that accepted "+
					"anything — the acceptance a completion names is the person's own stored request")
		}
		if *outcome.AcceptedTurnID != latest {
			return workFail("conflict", fmt.Sprintf(
				"outcome.accepted_turn_id is turn %d, and this task's latest submitted request is "+
					"turn %d (from %s) — a completion reads the acceptance from what they said "+
					"last, so naming an earlier turn would step over whatever came after it",
				*outcome.AcceptedTurnID, latest, author))
		}
		// And what they said has to be what the completion says they said. The
		// id matched whether they accepted, held, rejected or asked for
		// something else, so the sentence is compared with the stored one —
		// byte for byte, not by looking for words that read like approval.
		// Keyword matching would be the server guessing at natural language,
		// and a writer that cannot quote the person is a writer that is not
		// reading them.
		stored, err := storedRequestOfTurn(ctx, tx, task.ID, latest)
		if err != nil {
			return err
		}
		// The decision the person took, recorded when they took it. This is the
		// check the verbatim echo could not be: a rejection is the latest turn
		// and its text is there to copy, so quoting it proved only that the
		// writer could read. A choice they were offered, with the action the
		// monitor declared on it, is a fact about what they decided.
		decision, decided, err := decisionOfTurn(ctx, tx, latest)
		if err != nil {
			return err
		}
		if !decided {
			return workFail("conflict", fmt.Sprintf(
				"turn %d carries no decision — it is the person's own words (free text), or a "+
					"sentence that was offered without an action, and neither settles this "+
					"result. What they asked for is the next thing to do: claim the work, run it "+
					"and complete it on the outcome, or ask them again with choices that say "+
					"what taking them decides", latest))
		}
		if decision.Action != workDecisionAccept {
			return workFail("conflict", fmt.Sprintf(
				"turn %d is a %q decision, not an acceptance — a completion may only stand on %q. "+
					"Their answer is what to do next, not a result to finish on",
				latest, decision.Action, workDecisionAccept))
		}
		if outcome.AcceptedRequest != stored {
			return workFail("conflict", fmt.Sprintf(
				"outcome.accepted_request is not turn %d's request verbatim — stored is %q. "+
					"A completion acts on what the person actually submitted, so it has to be "+
					"able to quote it; if that sentence is not an acceptance of this result, this "+
					"task is not finished and what they asked for is the next thing to do",
				latest, stored))
		}
	}
	if task.CompletionCriteria == nil || strings.TrimSpace(*task.CompletionCriteria) == "" {
		return workFail("conflict", "this task records no completion criteria, so there is nothing to have met — "+
			"write them with task_put first")
	}
	if *outcome.CompletionCriteria != *task.CompletionCriteria {
		return workFail("conflict", "outcome.completion_criteria is not this task's criteria verbatim — "+
			"read the task again and echo what it says, so \"the criteria were met\" is about these criteria")
	}
	open, err := taskOpenRequestCount(ctx, tx, task.ID)
	if err != nil {
		return err
	}
	if open != 0 {
		return workFail("conflict", fmt.Sprintf(
			"%d request(s) on this task have no ended_at — a completion over an unanswered request claims work nobody did. "+
				"Close them with turn_patch, or say what is left and resume", open))
	}
	return nil
}

// taskOpenRequestCount counts the turns that still need somebody: a request
// arrived and the turn has no ended_at. It is the same rule turn_list({open:
// true}) selects on, so a completion cannot disagree with the list a parent
// reads its work from.
func taskOpenRequestCount(ctx context.Context, tx *sql.Tx, taskID string) (int, error) {
	var open int
	err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_turns WHERE task_id=? AND request IS NOT NULL AND ended_at IS NULL",
		taskID).Scan(&open)
	return open, err
}

// setWorkTaskStatus writes one status under the version the caller held. The
// expected version is in the WHERE clause and the row count is checked, so a
// status move is the same single-winner swap task_put is.
func setWorkTaskStatus(
	ctx context.Context, tx *sql.Tx, task workTask, shown, status string,
	event workEvent, evidence workTransitionEvidence, now time.Time,
) (workTask, error) {
	if err := recordWorkTransition(ctx, tx, task, shown, event, status,
		task.Version+1, evidence, now); err != nil {
		return workTask{}, err
	}
	stamp := workNow(now)
	result, err := tx.ExecContext(ctx,
		"UPDATE sp_work_tasks SET status=?,version=?,updated_at=? WHERE id=? AND version=?",
		status, task.Version+1, stamp, task.ID, task.Version)
	if err != nil {
		return workTask{}, translateWorkTransitionAbort(err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return workTask{}, err
	}
	if changed != 1 {
		return workTask{}, workFail("conflict", "expected_version does not match the task's current version")
	}
	moved := task
	moved.Status = status
	moved.Version = task.Version + 1
	moved.UpdatedAt = &stamp
	return moved, nil
}

// openReviewOf answers the review this task is waiting on, if any. A record
// whose `applied` is true is one that has been settled and is not open.
func openReviewOf(details map[string]any) (map[string]any, bool) {
	record, ok := details[workReviewKey].(map[string]any)
	if !ok {
		return nil, false
	}
	if applied, isBool := record["applied"].(bool); isBool && applied {
		return nil, false
	}
	return record, true
}

// sameReviewSubject reports whether a call is asking what is already open. The
// subject is the target, the scope and the route — what the decision *is*. The
// question's wording is deliberately not part of it: a monitor that rephrases
// the same ask on a retry must not thereby create a second approval.
func sameReviewSubject(open map[string]any, asked *workReviewInput) bool {
	text := func(key string) string {
		value, _ := open[key].(string)
		return value
	}
	return text("target") == asked.Target && text("scope") == asked.Scope && text("route") == asked.Route
}

func reviewSubjectLine(open map[string]any) string {
	text := func(key string) string {
		value, _ := open[key].(string)
		return value
	}
	return fmt.Sprintf("target %q, scope %q, route %q", text("target"), text("scope"), text("route"))
}

// appendReviewHistory adds one closed review, oldest first, dropping whole
// entries from the front when there are too many. Entries are dropped whole
// because half an account of why a task was held is worse than one fewer.
func appendReviewHistory(current any, entry map[string]any) []any {
	history, _ := current.([]any)
	history = append(history, entry)
	if len(history) > workReviewHistoryKept {
		history = history[len(history)-workReviewHistoryKept:]
	}
	return history
}

// readReviewDetails reads the parent's own details JSON for one task. A task
// with no bookkeeping yet answers an empty map rather than not_found: a task
// created after the cutover simply has nothing recorded beside it.
func readReviewDetails(ctx context.Context, tx *sql.Tx, taskID string) (map[string]any, error) {
	book, found, err := readTaskBook(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	details := map[string]any{}
	if !found || book.details == "" {
		return details, nil
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(book.details), &decoded); err != nil || decoded == nil {
		// Unparseable bookkeeping is not an empty record: overwriting it would
		// destroy the only copy of whatever is in there. The classifier reads
		// the same silence as "nothing stated", which lands on review.
		return details, errUnparseableBook
	}
	return decoded, nil
}

// errUnparseableBook is bookkeeping this code cannot read. It is distinct from
// absent on purpose: absent is written from scratch, unparseable is left alone.
var errUnparseableBook = workFail("conflict",
	"this task's bookkeeping is not JSON this image can read, so it is left exactly as it is — "+
		"nothing here overwrites a record that may be the only copy of something. Read it with "+
		taskBookGetTool+" and repair it with "+taskBookPutTool)

// writeReviewDetails replaces the details half of one task's bookkeeping,
// leaving the stage, owner and session relations the parent keeps there alone.
// It goes to the owned record, which is where a parent's write goes
// (session_work_parent.go).
func writeReviewDetails(ctx context.Context, tx *sql.Tx, taskID string, details map[string]any) error {
	book, _, err := readTaskBook(ctx, tx, taskID)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(details)
	if err != nil {
		return err
	}
	if len(encoded) > workLegacyBytesMax {
		return workFail("invalid_argument",
			"this task's bookkeeping would pass 64KiB — it is a record, not an output archive. "+
				"Trim it with "+taskBookPutTool)
	}
	sessions := book.sessions
	if sessions == "" {
		sessions = "[]"
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
		 VALUES (?,?,?,?,?)
		 ON CONFLICT(task_id) DO UPDATE SET details=excluded.details`,
		taskID, book.stage, book.owner, sessions, string(encoded))
	return err
}

// --------------------------------------------------------------- the alias

// workStatusFilter resolves a status filter to the effective status it selects.
// `blocked` is the one alias: a filter somebody saved while that word was a
// status still selects the work it was saved to find, which is now review.
// Anything outside the domain is refused rather than answered with an empty
// page — "no such status" and "no such work" are different answers.
func workStatusFilter(raw string) (string, bool) {
	if raw == "" {
		return "", true
	}
	if raw == workStatusBlockedLegacy {
		return workStatusReview, true
	}
	if isWorkStatus(raw) {
		return raw, true
	}
	return "", false
}

// workTaskInputStatus resolves a status a writer gives. `blocked` is accepted
// and stored as review: an image older than this one cannot know the new word,
// and refusing it would stop work a person left rather than move it. The
// answer says the alias was applied, so a writer is never left believing it
// stored something this slot does not hold.
func workTaskInputStatus(raw string) (status string, aliased bool) {
	if raw == workStatusBlockedLegacy {
		return workStatusReview, true
	}
	return raw, false
}

// --------------------------------------------------- resolving a stored row

// workTaskAnswer is one task as a reader gets it: the agreed columns, with the
// status resolved, and — only when a byte on disk had to be resolved — what the
// slot holds and what decided.
//
// The two extra fields are not columns and are not part of the agreed task: the
// table still has exactly the columns it agreed to
// (TestWorkSchemaHasOnlyTheAgreedColumns fixes that), and they are absent from
// every answer about a task whose status needed no deciding, which is every
// task written by this image. They are here rather than hidden because the
// resolution is a judgement this code made about somebody's work, and a
// judgement nobody can check is one nobody should have to accept.
type workTaskAnswer struct {
	workTask
	// StoredStatus is the word the slot actually holds, present only when the
	// answer's own status is not it. Today that is `blocked` and nothing else.
	StoredStatus string `json:"stored_status,omitempty"`
	// StatusBasis names the field that decided, so a reader can go and read the
	// same field. It is present exactly when StoredStatus is.
	StatusBasis string `json:"status_basis,omitempty"`
}

// resolveWorkTaskAnswer is the one place a stored row becomes an answer, so the
// tool path, the sidecar view and the control plane cannot disagree about what
// a task's status is.
func resolveWorkTaskAnswer(ctx context.Context, tx *sql.Tx, task workTask) (workTaskAnswer, error) {
	if task.Status != workStatusBlockedLegacy {
		return projectUnknownWorkStatus(workTaskAnswer{workTask: task}), nil
	}
	effective, basis, err := resolveWorkStatus(ctx, tx, task)
	if err != nil {
		return workTaskAnswer{}, err
	}
	answer := workTaskAnswer{workTask: task, StoredStatus: task.Status, StatusBasis: basis}
	answer.Status = effective
	return answer, nil
}

// resolveWorkStatus answers the status a task actually has, and what decided it.
//
// A row this image wrote needs nothing decided: its status is the answer and
// the basis is empty. A row an older image wrote as `blocked` is the whole
// reason this function exists, and the order of the cases below is the
// judgement:
//
//  1. Two statements that disagree are a disagreement, not a tie to break.
//     It goes to a person.
//  2. A recorded, unsettled decision is a person's to make.
//  3. A question asked on a turn nobody has closed is a person's to answer,
//     whatever the bookkeeping says about waits.
//  4. A technical wait that does not state what a wait has to state is not one
//     this code will act on — it says so rather than resuming the work.
//  5. A technical wait that states all three facts is a wait, not a question.
//     This is the only way to `running`.
//  6. Silence is the ambiguous case, and it goes to a person. Nothing is
//     resumed on the strength of a row that explains nothing, and no question
//     is invented for it either — the answer says there was no basis, which is
//     the honest account of what this code found.
func resolveWorkStatus(ctx context.Context, tx *sql.Tx, task workTask) (string, string, error) {
	if task.Status != workStatusBlockedLegacy {
		return task.Status, "", nil
	}
	details, err := readReviewDetails(ctx, tx, task.ID)
	if errors.Is(err, errUnparseableBook) {
		return workStatusReview, "details is not readable JSON, so the bookkeeping states nothing either way", nil
	}
	if err != nil {
		return "", "", err
	}
	_, reviewOpen := openReviewOf(details)
	wait := readTechnicalWait(details)
	asked, err := taskHasOpenQuestion(ctx, tx, task.ID)
	if err != nil {
		return "", "", err
	}
	switch {
	case reviewOpen && wait.present:
		return workStatusReview, "details." + workReviewKey + " and details." + workTechnicalWaitKey +
			" disagree, and a disagreement is for a person to settle", nil
	case reviewOpen:
		return workStatusReview, "details." + workReviewKey, nil
	case asked:
		return workStatusReview, "a question on an open turn", nil
	case wait.present && !wait.stated:
		return workStatusReview, "details." + workTechnicalWaitKey + " " + wait.why, nil
	case wait.stated:
		return workStatusRunning, "details." + workTechnicalWaitKey, nil
	}
	return workStatusReview, "no recorded basis", nil
}

// legacyBasisSuffix adds what decided to a refusal about a legacy row, so
// somebody told "this task is at review" can see which field said so.
func legacyBasisSuffix(task workTask, resolved, basis string) string {
	if task.Status != workStatusBlockedLegacy || basis == "" {
		return ""
	}
	// The resolved status is passed in rather than assumed to be `review`. A
	// technical wait on a legacy row reads as `running`, and a message that
	// said `review` there told the caller the opposite of what the
	// classification had just decided.
	return fmt.Sprintf(" (this slot holds %q on it; %s is what reads it as %s)",
		workStatusBlockedLegacy, basis, resolved)
}

// technicalWait is what one task's bookkeeping says about being in a
// pre-approved technical wait: whether it says anything, whether what it says
// is the shape a wait has to be, and why not when it is not.
type technicalWait struct {
	// present is a details.technical_wait key of any shape. Silence is the
	// ordinary case — most tasks are not waiting on a machine.
	present bool
	// stated is a statement this code will act on: all three facts, each in the
	// shape it has to be.
	stated bool
	// why is what is missing or wrong, for a reader of the basis.
	why string
}

// readTechnicalWait reads the one statement that resolves a legacy `blocked`
// row to `running`.
//
// The three facts are not decoration. A wait with no owner is one nobody will
// come back to; a wait with no due is one that cannot be told from a wait that
// has hung; and a wait with no retry condition is one where "try again" is a
// guess rather than a policy. A row missing any of them is a row that cannot be
// distinguished from work that quietly stopped, and this code will not call
// that running.
//
// Nothing is interpreted. A string that reads like a wait is not an object, a
// due date is not parsed into a time (that would be this code deciding what
// "overdue" means on somebody else's work), and prose anywhere in details is
// not a statement. Anything that is not the shape is reported and goes to a
// person.
func readTechnicalWait(details map[string]any) technicalWait {
	raw, named := details[workTechnicalWaitKey]
	if !named {
		return technicalWait{}
	}
	stated, isObject := raw.(map[string]any)
	if !isObject {
		return technicalWait{present: true, why: "is not a JSON object, so the bookkeeping states nothing either way"}
	}
	missing := []string{}
	for _, field := range []string{"owner", "due"} {
		value, _ := stated[field].(string)
		if strings.TrimSpace(value) == "" {
			missing = append(missing, field)
		}
	}
	if !hasRetryCondition(stated["retry"]) {
		missing = append(missing, "retry")
	}
	if len(missing) != 0 {
		return technicalWait{present: true,
			why: "names no " + strings.Join(missing, ", ") + ", so it cannot be told from work that stopped"}
	}
	return technicalWait{present: true, stated: true}
}

// hasRetryCondition reports whether a retry condition is actually stated. The
// three shapes it takes are the three a parent writes without ambiguity: `true`
// for "the policy allows it", a sentence for one condition, and an object for a
// condition with parts. `false` is a statement too — that no retry is allowed —
// and a wait nobody may retry is one somebody has to look at.
func hasRetryCondition(raw any) bool {
	switch value := raw.(type) {
	case bool:
		return value
	case string:
		return strings.TrimSpace(value) != ""
	case map[string]any:
		return len(value) != 0
	}
	return false
}

// taskHasOpenQuestion reports whether a question is sitting on a turn nobody has
// closed. It is asked about a legacy row because a question is the plainest
// evidence there is that somebody is waiting on a person — plainer than any
// bookkeeping, since it is what the person was actually shown.
func taskHasOpenQuestion(ctx context.Context, tx *sql.Tx, taskID string) (bool, error) {
	var asked int
	err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_turns WHERE task_id=? AND question IS NOT NULL AND ended_at IS NULL",
		taskID).Scan(&asked)
	return asked != 0, err
}
