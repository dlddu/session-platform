package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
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
// the same outstanding offer, even on slots written before the append guard.
// Outside review nothing is on offer: a question and choices an older image let
// a plain turn write put on a running or finished task stay in the turn list as
// history, and the latest turn is projected without them.
func workDecisionTail(ctx context.Context, tx *sql.Tx, task workTaskAnswer) (int64, *workTurn, error) {
	total, last, err := workTurnTail(ctx, tx, task.ID)
	if err != nil || last == nil {
		return total, last, err
	}
	if task.Status != workStatusReview {
		withoutOffer := *last
		withoutOffer.Question = nil
		withoutOffer.Choices = []workChoice{}
		return total, &withoutOffer, nil
	}
	// The outstanding offer is identified from the records themselves. A task
	// at review cannot take a new turn (sp_work_review_refuses_turn), so the
	// latest turn is the one the question is on; a recorded decision or a later
	// turn of the person's own closes it. The retired bookkeeping used to carry
	// a copy of the turn id and question — reading the turn is reading the same
	// fact one hop closer to it.
	withoutOffer := *last
	withoutOffer.Question = nil
	withoutOffer.Choices = []workChoice{}
	candidate := last
	if candidate.Question == nil {
		return total, &withoutOffer, nil
	}
	var closed bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_review_answer_decision WHERE choice_turn_id=?)
 OR EXISTS(SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns r ON r.id=o.turn_id
  WHERE r.task_id=? AND r.id>? AND o.origin IN `+workPersonOriginsSQL+`)`,
		candidate.ID, task.ID, candidate.ID).Scan(&closed)
	if err != nil {
		return 0, nil, err
	}
	if closed {
		return total, &withoutOffer, nil
	}
	if strings.TrimSpace(*candidate.Question) == "" || isFreeInputPlaceholder(*candidate.Question) || validateQuestionOffers(candidate.Choices) != nil {
		return total, &withoutOffer, nil
	}
	seen := make(map[string]bool, len(candidate.Choices))
	for _, offer := range candidate.Choices {
		if seen[offer.RequestText] {
			return total, &withoutOffer, nil
		}
		seen[offer.RequestText] = true
	}
	var consumed bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_review_answer_decision WHERE choice_turn_id=?)
 OR EXISTS(SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns t ON t.id=o.turn_id
 WHERE t.task_id=? AND t.id>? AND o.origin IN `+workPersonOriginsSQL+`)`, candidate.ID, task.ID, candidate.ID).Scan(&consumed)
	if err != nil {
		return 0, nil, err
	}
	if consumed {
		return total, &withoutOffer, nil
	}
	return total, candidate, nil
}

func preserveOpenDecision(ctx context.Context, tx *sql.Tx, id string, next *map[string]any) error {
	task, err := loadWorkTask(ctx, tx, id)
	if err != nil {
		return err
	}
	shown, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil || shown.Status != workStatusReview {
		return err
	}
	previous, err := readReviewDetails(ctx, tx, id)
	if err != nil {
		return err
	}
	if _, explicit := previous[workReviewKey]; !explicit && previous["lifecycle"] != nil {
		_, offer, err := workDecisionTail(ctx, tx, shown)
		if err != nil {
			return err
		}
		if offer != nil && offer.Question != nil {
			incoming, supplied := (*next)["lifecycle"]
			if !supplied {
				if *next == nil {
					*next = make(map[string]any)
				}
				(*next)["lifecycle"] = previous["lifecycle"]
			} else {
				lifecycle, _ := incoming.(map[string]any)
				resume, _ := lifecycle["resume_condition"].(map[string]any)
				action, _ := lifecycle["next_action"].(map[string]any)
				if resume["kind"] != "user_response" || resume["turn_id"] != float64(offer.ID) || action["condition"] != *offer.Question {
					return workFail("conflict", "preserve the outstanding lifecycle question until submission")
				}
			}
		}
	}
	for _, key := range []string{workReviewKey, workReviewHistoryKey} {
		original, existing := previous[key]
		incoming, specified := (*next)[key]
		if !specified {
			if existing {
				if *next == nil {
					*next = make(map[string]any)
				}
				(*next)[key] = original
			}
			continue
		}
		oldJSON, err := json.Marshal(original)
		if err != nil {
			return err
		}
		newJSON, err := json.Marshal(incoming)
		if err != nil {
			return err
		}
		if !existing || !bytes.Equal(oldJSON, newJSON) {
			return workFail("conflict", "preserve the open review and its history in bookkeeping")
		}
	}
	return nil
}
