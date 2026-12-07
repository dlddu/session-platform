// The one-off that records why ten existing tasks at `review` are waiting, and
// gives the ones whose next move is the person's a card they can answer on.
// This file is the tool as a caller meets it; the run is
// session_work_review_wait_apply.go and the list is
// session_work_review_wait_targets.go.
//
// Why it exists: those ten sit at `review` with no open `details.review` and no
// question on any turn, so their detail screen shows the word `review` and
// nothing else (session_work_review_wait.go).
//
// It is narrow in six ways, each checked rather than asserted:
//
//   - It can only touch the tasks named in reviewWaitTargets. No scan, no
//     filter, no pagination — a normal card elsewhere on the slot cannot be
//     reached by this call at all.
//   - Each target pins the identity it was reviewed against: task version,
//     turn-lane counter, latest turn id, whether that turn has ended, and that
//     the turn carries no question and no choices.
//   - A write also requires the caller's explicit expected bookkeeping counter
//     for that target. All three lanes are therefore in the apply contract, and
//     a counter that is missing or has moved is a skip.
//   - A target whose reason rests on a pull request pins that pull request's
//     transient state, and the caller must pass a freshly read match. Those are
//     the facts most likely to have changed, and a reason asserting a stale one
//     is worse than no reason.
//   - It writes exactly one key, `details.review_wait`. No task row, so no
//     status and no version moves and no transition event is needed. No turn, so
//     request, instruction, response, explanation, question and choices are all
//     unreachable from here — a response cannot be overwritten by code that
//     never writes that column, and a closed exchange stays closed.
//   - Applying is a mode the caller names. A request_id alone reads; it never
//     writes.
//
// Why a work tool rather than a script: it runs where every other write runs —
// behind the same schema gate, inside the caller's one transaction, under a
// request_id that replays its first committed answer, so a mid-run failure rolls
// the whole run back. A script with its own handle on the file would be a second
// writer with none of that. This is the shape task_cancel_backfill established
// (session_work_cancel.go).
package main

import "strconv"

// taskReviewWaitReconcileTool is the one-off.
const taskReviewWaitReconcileTool = "task_review_wait_reconcile"

// The two modes. Naming the write explicitly is what keeps a read from becoming
// one by accident: every other argument of this call is a *condition*, and a
// caller that got the conditions right but meant to look first should not have
// written because of it.
const (
	reviewWaitModeReport = "report"
	reviewWaitModeApply  = "apply"
)

// What an observed approval status can say. The distinction between the last
// two is the point: "nobody looked" and "somebody looked and there is nothing
// there" are different facts, and reading the first as the second would let a
// missing observation stand in for evidence that no approval exists.
const (
	reviewWaitApprovalUnchecked = "unchecked"
	reviewWaitApprovalAbsent    = "absent"
)

func taskReviewWaitReconcileDefinition() map[string]any {
	description := "One-off over " + strconv.Itoa(len(reviewWaitTargets)) + " named tasks: records " +
		"why each is waiting at review, so its detail screen can say the reason and whose move is " +
		"next instead of only the word review — and, for the ones whose next move is the person's, " +
		"the question and the sentences they can send. It can touch no other task: the list is " +
		"fixed in the image and there is no filter or scan. mode=report reads and writes nothing, " +
		"and reports each target's current bookkeeping counter so an apply can pin it. mode=apply " +
		"writes, and requires for every target it writes an expected_book_versions entry equal to " +
		"that counter: missing or moved is a skip and a re-judgement, never a write. Every target " +
		"is also checked against the identity it was reviewed with — task version, turn-lane " +
		"counter, latest turn id, whether that turn has ended, and that it carries no question and " +
		"no choices — and any difference is a skip with what differs named. A target whose reason " +
		"rests on a pull request must be given that pull request as just read, including an " +
		"explicit approval state: \"unchecked\" means nobody looked and is never applied, " +
		"\"absent\" means the head carries no such status. It writes one key, details.review_wait: " +
		"no task row, so no status and no version moves; no turn, so no request, response, " +
		"explanation, question or choice list can be written from here and a closed exchange stays " +
		"closed. A target already carrying an equivalent record is counted as already held and left " +
		"alone, so running it again writes nothing; one carrying a different record is left " +
		"untouched and reported as a conflict rather than counted as done."
	observed := map[string]any{"type": "object", "properties": map[string]any{
		"number": map[string]any{"type": "integer", "minimum": 1},
		"head":   map[string]any{"type": "string", "description": "The pull request's head SHA as just read."},
		"ci_success": map[string]any{"type": "string",
			"description": "The ci-success check conclusion on that head."},
		"approval": map[string]any{"type": "string",
			"description": "The review/manual-approval state on that head: its state, " +
				"\"absent\" when the head carries no such status, or \"unchecked\" when it was not read."},
		"mergeable": map[string]any{"type": "string"},
	}, "required": []string{"number", "head", "ci_success", "approval", "mergeable"},
		"additionalProperties": false}
	return map[string]any{
		"name":        taskReviewWaitReconcileTool,
		"description": description,
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"request_id": map[string]any{"type": "string"},
			"mode": map[string]any{"type": "string",
				"enum":        []string{reviewWaitModeReport, reviewWaitModeApply},
				"description": "report reads and writes nothing; apply writes."},
			"observed_pull_requests": map[string]any{"type": "object",
				"description":          "task_id -> that task's pull request as just read.",
				"additionalProperties": observed},
			"expected_book_versions": map[string]any{"type": "object",
				"description": "task_id -> the bookkeeping counter just read for it. " +
					"Required under mode=apply for every target to be written.",
				"additionalProperties": map[string]any{"type": "integer", "minimum": 1}},
		}, "required": []string{"request_id", "mode"}, "additionalProperties": false},
	}
}

// reviewWaitReconcileResult is what one run reports. Every target is accounted
// for in exactly one of the four lists: a one-off that claims to have looked at
// its whole list owes an account of the ones it decided not to touch.
type reviewWaitReconcileResult struct {
	Mode string `json:"mode"`
	// Allowlisted is how many tasks this call could ever touch, so "wrote
	// nothing" can be told from "had nothing to write".
	Allowlisted int `json:"allowlisted"`
	// Recorded is what was written, or under mode=report what would be.
	Recorded []reviewWaitWritten `json:"recorded"`
	// AlreadyHeld carries an equivalent record already. This is the only list a
	// second run is expected to fill.
	AlreadyHeld []string `json:"already_held"`
	// Conflicting carries a *different* record already. It is left exactly as it
	// is and reported here rather than counted as done: something else wrote a
	// wait on this task, and overwriting it would destroy that account.
	Conflicting []reviewWaitSkip `json:"conflicting"`
	Skipped     []reviewWaitSkip `json:"skipped"`
}

// reviewWaitWritten is one task the wait was recorded on, with the before and
// after a reader checks the run against.
type reviewWaitWritten struct {
	ID string `json:"id"`
	// Status, TaskVersion and TurnVersion are reported unchanged, so a reader can
	// see that this call moved none of them.
	Status      string `json:"status"`
	TaskVersion int64  `json:"task_version"`
	TurnVersion int64  `json:"turn_version"`
	// BookVersionBefore is the counter as this transaction read it — under
	// mode=report it is the value to pin in expected_book_versions. After is
	// where the one counter this call moves ended up.
	BookVersionBefore int64 `json:"book_version_before"`
	BookVersionAfter  int64 `json:"book_version_after"`
	// Kind, NextOwner and Choices are what the detail screen will now be able to
	// put in front of the person.
	Kind      string `json:"kind"`
	NextOwner string `json:"next_owner"`
	Choices   int    `json:"choices"`
}

// reviewWaitSkip is one target deliberately not written, and why.
type reviewWaitSkip struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
