// Showing an answered review again when the answer decided nothing.
//
// Any submitted answer takes a task out of review, and that is right: the
// platform does not read a person's words, so it cannot tell a decision from
// "what is #552?". But a question back leaves the decision where it was, and
// until this call existed nothing could put it in front of the person again —
// task_review_open answered already_open for the record that never closed,
// task_put may not enter review, and the task sat at planned with a question
// nobody could answer.
//
// The monitor is the one that read the answer, so the monitor says it was a
// question. What the platform checks is what it can see: which stored answer
// that was, that it carries no recorded decision, that the explanation is
// written, and that nothing newer has arrived or is still under way. The review
// itself is not opened again. The same record, on the same turn, with the same
// question and choices is shown, and what is written is one row beside it.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const taskReviewReturnTool = "task_review_return"

// The table is additive and the schema version does not move with it: an image
// without this file ignores the rows and serves the task as before.
//
// The trigger is the returned review's own copy of what
// sp_work_review_preserves_offer does for a first showing. That one stands down
// once a later answer is stored, which every returned review has.
const workReviewReturnDDL = `
CREATE TABLE IF NOT EXISTS sp_work_review_return (
	task_id TEXT NOT NULL,
	review_seq INTEGER NOT NULL,
	inquiry_turn_id INTEGER NOT NULL,
	explanation_turn_id INTEGER NOT NULL,
	undecided TEXT NOT NULL,
	returned_at TEXT NOT NULL,
	PRIMARY KEY (task_id, inquiry_turn_id)
);
CREATE TRIGGER IF NOT EXISTS sp_work_review_preserves_returned_offer
BEFORE UPDATE OF question,choices ON sp_work_turns
WHEN (NEW.question IS NOT OLD.question OR NEW.choices IS NOT OLD.choices)
 AND EXISTS (SELECT 1 FROM sp_work_review_subject s
 JOIN sp_work_tasks w ON w.id=s.task_id
 JOIN sp_work_review_return r ON r.task_id=s.task_id AND r.review_seq=s.seq
 WHERE s.task_id=OLD.task_id AND s.turn_id=OLD.id AND s.closed_at IS NULL AND w.status='review')
BEGIN SELECT RAISE(ABORT,'preserve the outstanding review question and choices'); END;
`

func reviewReturnToolDefinition() map[string]any {
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	integer := func(description string) map[string]any {
		return map[string]any{"type": "integer", "minimum": 1, "maximum": requestSafeInt, "description": description}
	}
	return map[string]any{
		"name": taskReviewReturnTool,
		"description": "Shows an answered review to the person again, because what they sent was a question back rather than a decision, the explanation they asked for is now on the task, and the decision is still theirs. " +
			"It takes the task from " + workStatusPlanned + " to " + workStatusReview + " with the review that is still open: the same target, scope, route, question, choices and turn. No second review, turn or notice is made, and their question and its explanation stay in the turns. " +
			"Use it only when nothing they said settles the matter. An instruction, an approval, a rejection, a deferral or a cancellation is an answer: act on it with " + taskReviewResumeTool + " or " + taskReviewCompleteTool + ", and never bring the question back over it. The platform cannot read which it was, so this is your statement. " +
			"It is refused (conflict) when the answer recorded a decision, when it is not the newest thing the person asked, when its turn or a later one has not ended, when no explanation is written, and when the task is not at " + workStatusPlanned + ". " +
			"Returning the same inquiry again while the review is showing answers already_shown and writes nothing. A task left at " + workStatusPlanned + " by an earlier image is recovered by this same call.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": map[string]any{"type": "string"}, "request_id": map[string]any{"type": "string"},
			"inquiry_turn_id":       integer("The turn that carries the person's question back: task_get's open_review.answered_turn_id."),
			"explanation_turn_id":   integer("The ended turn whose response or explanation answers it. Leave it out when that is the inquiry's own turn."),
			"undecided":             str("What the person still has to decide, and why their message did not decide it."),
			"expected_version":      integer("The task's current version."),
			"expected_turn_version": integer("The turn_version task_get returned."),
			"expected_book_version": integer("The book_version task_get returned."),
		}, "required": []string{"task_id", "request_id", "inquiry_turn_id", "undecided",
			"expected_version", "expected_turn_version", "expected_book_version"},
			"additionalProperties": false},
	}
}

func validateReviewReturn(a workArgs) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if a.InquiryTurnID == nil || *a.InquiryTurnID < 1 || *a.InquiryTurnID > requestSafeInt {
		return bad("inquiry_turn_id must be the turn that carries the person's question")
	}
	if a.ExplanationTurnID != nil && (*a.ExplanationTurnID < *a.InquiryTurnID || *a.ExplanationTurnID > requestSafeInt) {
		return bad("explanation_turn_id must be the inquiry's turn or a later one — an earlier turn cannot answer it")
	}
	if a.ExpectedTurnVersion == nil || *a.ExpectedTurnVersion < 1 || *a.ExpectedTurnVersion > requestSafeInt {
		return bad("expected_turn_version must be the turn_version the task's turns were read at")
	}
	if strings.TrimSpace(a.Undecided) == "" || len(a.Undecided) > workReviewTextMax {
		return bad(fmt.Sprintf("undecided must say what is still to be decided, in 1..%d characters", workReviewTextMax))
	}
	return nil
}

// returnTaskReview moves an answered task back to review on its own open
// record. Every check reads inside the transaction that writes, so an answer
// stored before it is seen and one stored after it finds the task in review.
func returnTaskReview(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	conflict := func(s string) error { return workFail("conflict", s) }
	task, err := loadWorkTask(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	shown, err := workStatusAsShown(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	open, found, err := readOpenReviewSubject(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, conflict("this task is at " + shown + " and carries no open review to show again — " +
			"a new decision is asked with " + taskReviewOpenTool)
	}
	inquiry := *a.InquiryTurnID
	if shown == workStatusReview {
		settled, err := reviewReturnedThrough(ctx, tx, a.TaskID)
		if err != nil {
			return nil, err
		}
		if settled != inquiry {
			return nil, conflict("this task is already at " + workStatusReview + " and waiting on the person")
		}
		answer, err := resolveWorkTaskAnswer(ctx, tx, task)
		if err != nil {
			return nil, err
		}
		return map[string]any{"task": answer, "review": open, "already_shown": true, "task_version": task.Version}, nil
	}
	if shown != workStatusPlanned {
		return nil, conflict("this task is at " + shown + " — only an answered review still at " +
			workStatusPlanned + " is shown again")
	}
	answered, _, stored, err := latestRequestTurnOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	asked, _ := open["turn_id"].(int64)
	if !stored || answered <= asked {
		return nil, conflict("no answer to this review is stored, so nothing the person asked can have been explained")
	}
	if answered != inquiry {
		return nil, conflict(fmt.Sprintf("turn %d is not the person's newest message on this task (%d is) — "+
			"read that one; an earlier question does not bring the review back over it", inquiry, answered))
	}
	decision, decided, err := decisionOfTurn(ctx, tx, inquiry)
	if err != nil {
		return nil, err
	}
	if decided {
		return nil, conflict("the person picked a choice that decides \"" + decision.Action +
			"\" there, so the review is answered — act on it with " + taskReviewResumeTool + " or " + taskReviewCompleteTool)
	}
	// A request a parent wrote down from the chat has no person origin, and it
	// is a newer instruction all the same. Work still under way is the other
	// thing a late explanation must not overtake.
	var newer int64
	var requested bool
	err = tx.QueryRowContext(ctx, `SELECT id,request IS NOT NULL FROM sp_work_turns
 WHERE task_id=? AND id>? AND ((id>? AND request IS NOT NULL) OR ended_at IS NULL) ORDER BY id LIMIT 1`,
		a.TaskID, asked, inquiry).Scan(&newer, &requested)
	if err == nil {
		if newer > inquiry && requested {
			return nil, conflict(fmt.Sprintf("turn %d carries a request that came after that question — act on it instead of asking again", newer))
		}
		return nil, conflict(fmt.Sprintf("turn %d has not ended — collect and close it first, so the review does not come back over work under way", newer))
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	explainedOn := inquiry
	if a.ExplanationTurnID != nil {
		explainedOn = *a.ExplanationTurnID
	}
	explanation, err := loadWorkTurn(ctx, tx, a.TaskID, explainedOn)
	if err != nil {
		return nil, err
	}
	written := func(text *string) bool { return text != nil && strings.TrimSpace(*text) != "" }
	if !written(explanation.Response) && !written(explanation.Explanation) {
		return nil, conflict(fmt.Sprintf("turn %d holds no response or explanation, so the person would be asked again without their answer", explainedOn))
	}
	if _, _, err = requireWorkTaskVersion(ctx, tx, a.TaskID, *a.ExpectedVersion, a.ExpectedTurnVersion); err != nil {
		return nil, err
	}
	if _, err = swapWorkGuard(ctx, tx, a.TaskID, workGuardBook, *a.ExpectedBookVersion); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO sp_work_review_return
 (task_id,review_seq,inquiry_turn_id,explanation_turn_id,undecided,returned_at)
 SELECT task_id,seq,?,?,?,? FROM sp_work_review_subject WHERE task_id=? AND closed_at IS NULL`,
		inquiry, explainedOn, a.Undecided, workNow(now), a.TaskID); err != nil {
		return nil, err
	}
	// Asked of the path the app reads, so the task is never put at review with
	// nothing on the card.
	offer, err := openReviewTurn(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if offer == nil {
		return nil, conflict("the question or the choices are no longer on the turn this review asked on, so there is nothing to show again")
	}
	moved, err := setWorkTaskStatus(ctx, tx, task, workStatusReview, now)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"task": workTaskAnswer{workTask: moved}, "review": open, "already_shown": false,
		"inquiry_turn_id": inquiry, "explanation_turn_id": explainedOn, "task_version": moved.Version,
	}, nil
}

// reviewReturnedThrough is the last answer the task's open review was returned
// after, or 0. Answers up to it asked something and settled nothing, so the
// question stands until a later one.
func reviewReturnedThrough(ctx context.Context, tx *sql.Tx, taskID string) (int64, error) {
	var through int64
	err := tx.QueryRowContext(ctx, `SELECT coalesce(max(r.inquiry_turn_id),0) FROM sp_work_review_return r
 JOIN sp_work_review_subject s ON s.task_id=r.task_id AND s.seq=r.review_seq
 WHERE s.task_id=? AND s.closed_at IS NULL`, taskID).Scan(&through)
	return through, err
}

// readOpenReviewState is the open review as task_get answers it. Off review
// nothing else on that answer says a decision is still recorded as open, which
// is how a task could wait at planned without anybody seeing why.
func readOpenReviewState(ctx context.Context, tx *sql.Tx, taskID string) (map[string]any, error) {
	open, found, err := readOpenReviewSubject(ctx, tx, taskID)
	if err != nil || !found {
		return nil, err
	}
	state := map[string]any{}
	for _, field := range []string{"turn_id", "target", "scope", "route", "question", "opened_at"} {
		state[field] = open[field]
	}
	answered, _, stored, err := latestRequestTurnOf(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	if asked, _ := open["turn_id"].(int64); stored && answered > asked {
		state["answered_turn_id"] = answered
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.inquiry_turn_id,r.explanation_turn_id,r.undecided,r.returned_at
 FROM sp_work_review_return r JOIN sp_work_review_subject s ON s.task_id=r.task_id AND s.seq=r.review_seq
 WHERE s.task_id=? AND s.closed_at IS NULL ORDER BY r.inquiry_turn_id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	returns := []map[string]any{}
	for rows.Next() {
		var inquiry, explanation int64
		var undecided, at string
		if err := rows.Scan(&inquiry, &explanation, &undecided, &at); err != nil {
			return nil, err
		}
		returns = append(returns, map[string]any{"inquiry_turn_id": inquiry,
			"explanation_turn_id": explanation, "undecided": undecided, "returned_at": at})
	}
	if len(returns) > 0 {
		state["returns"] = returns
	}
	return state, rows.Err()
}
