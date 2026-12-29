package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// A slot whose triggers an older image created keeps those bodies, which also
// treat a `blocked` row as review. No row is written under that word any more.
const workReviewDecisionDDL = `
CREATE TRIGGER IF NOT EXISTS sp_work_review_refuses_turn
BEFORE INSERT ON sp_work_turns
WHEN EXISTS(SELECT 1 FROM sp_work_tasks w WHERE w.id=NEW.task_id
 AND w.status='review')
BEGIN SELECT RAISE(ABORT,'review requires a submitted review answer'); END;
CREATE TRIGGER IF NOT EXISTS sp_work_review_preserves_offer
BEFORE UPDATE OF question,choices ON sp_work_turns
WHEN (NEW.question IS NOT OLD.question OR NEW.choices IS NOT OLD.choices)
 AND EXISTS (SELECT 1 FROM sp_work_tasks w
 JOIN sp_work_turns t ON t.task_id=w.id
 WHERE w.status='review' AND t.id=OLD.id
 AND t.question IS NOT NULL
 AND t.id=(SELECT max(id) FROM sp_work_turns WHERE task_id=t.task_id)
 AND NOT EXISTS (SELECT 1 FROM sp_work_review_answer_decision WHERE choice_turn_id=t.id)
 AND NOT EXISTS (SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns r ON r.id=o.turn_id
 WHERE r.task_id=t.task_id AND r.id>t.id AND o.origin IN ` + workPersonOriginsSQL + `))
BEGIN SELECT RAISE(ABORT,'preserve the outstanding review question and choices'); END;
`

// History stays ordered by physical turn id. On a review card the app submits
// latest_turn.id, so its projection and the submit transaction must choose
// the same outstanding offer.
//
// The offer is the one on the turn the open review names. That is not always
// the physically latest turn: a review an earlier image opened may sit on an
// older one, and reading only the latest would show the person a review that
// asks nothing. A task at review with no open review to follow — a row a plain
// status write moved there — is read from its latest turn.
//
// Outside review nothing is on offer: a question and choices an older image let
// a plain turn write put on a running or finished task stay in the turn list as
// history, and the latest turn is projected without them.
func workDecisionTail(ctx context.Context, tx *sql.Tx, task workTaskAnswer) (int64, *workTurn, error) {
	total, last, err := workTurnTail(ctx, tx, task.ID)
	if err != nil || last == nil {
		return total, last, err
	}
	if task.Status == workStatusReview {
		asked, err := openReviewTurn(ctx, tx, task.ID)
		if err != nil {
			return 0, nil, err
		}
		if asked != nil {
			return total, asked, nil
		}
		stands, err := offerStands(ctx, tx, last, "", 0)
		if err != nil {
			return 0, nil, err
		}
		if stands {
			return total, last, nil
		}
	}
	withoutOffer := *last
	withoutOffer.Question = nil
	withoutOffer.Choices = []workChoice{}
	return total, &withoutOffer, nil
}

// openReviewTurn answers the turn the task's open review asks on, or nil when
// there is none whose offer still stands.
func openReviewTurn(ctx context.Context, tx *sql.Tx, taskID string) (*workTurn, error) {
	open, found, err := readOpenReviewSubject(ctx, tx, taskID)
	if err != nil || !found {
		return nil, err
	}
	turn, err := loadWorkTurn(ctx, tx, taskID, open["turn_id"].(int64))
	if err != nil {
		var known workError
		if errors.As(err, &known) && known.Code == "not_found" {
			return nil, nil
		}
		return nil, err
	}
	if turn.Question == nil || *turn.Question != open["question"] {
		return nil, nil
	}
	returned, err := reviewReturnedThrough(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	stands, err := offerStands(ctx, tx, &turn, open["opened_at"].(string), returned)
	if err != nil || !stands {
		return nil, err
	}
	return &turn, nil
}

// offerStands says whether a turn's question is one a person can still answer:
// it offers usable choices, and nobody has answered it. An answer stored before
// openedAt belongs to an earlier review, however much later its turn id is than
// the turn this one asks on; an empty openedAt counts every later answer. An
// answer up to returned is one the review was shown again after
// (session_work_review_return.go), so it settled nothing either.
func offerStands(ctx context.Context, tx *sql.Tx, turn *workTurn, openedAt string, returned int64) (bool, error) {
	if turn.Question == nil || strings.TrimSpace(*turn.Question) == "" ||
		isFreeInputPlaceholder(*turn.Question) || validateQuestionOffers(turn.Choices) != nil {
		return false, nil
	}
	seen := make(map[string]bool, len(turn.Choices))
	for _, offer := range turn.Choices {
		if seen[offer.RequestText] {
			return false, nil
		}
		seen[offer.RequestText] = true
	}
	var answered bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_review_answer_decision WHERE choice_turn_id=? AND turn_id>?)
 OR EXISTS(SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns r ON r.id=o.turn_id
  WHERE r.task_id=? AND r.id>? AND r.requested_at>=? AND o.origin IN `+workPersonOriginsSQL+`)`,
		turn.ID, returned, turn.TaskID, max(turn.ID, returned), openedAt).Scan(&answered)
	return !answered, err
}
