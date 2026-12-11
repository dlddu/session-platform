package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// A lifecycle-only book can identify an offer only on its latest turn.
// Closed worker output and a consumed user decision are independent facts.
const legacyDecisionPredicate = `
 json_type(b.details,'$.review') IS NULL
 AND json_extract(b.details,'$.lifecycle.resume_condition.kind')='user_response'
 AND json_extract(b.details,'$.lifecycle.resume_condition.turn_id')=t.id
 AND json_extract(b.details,'$.lifecycle.next_action.condition')=t.question
 AND t.id=(SELECT max(id) FROM sp_work_turns WHERE task_id=t.task_id)
 AND NOT EXISTS (SELECT 1 FROM json_each(b.details,'$.review_history') h
   WHERE json_extract(CASE WHEN h.type='object' THEN h.value END,'$.turn_id')=t.id)`

// A blocked row can still be active technical work. Match the historical
// resolver: only a stated owner, due and retry, without an open review or an
// unclosed question, qualify. Invalid or absent bookkeeping states no wait.
const blockedTechnicalWaitSQL = `EXISTS (
 SELECT 1 FROM sp_work_task_book b WHERE b.task_id=w.id AND json_valid(b.details)
 AND NOT (json_type(b.details,'$.review') IS 'object' AND json_type(b.details,'$.review.applied') IS NOT 'true')
 AND NOT EXISTS (SELECT 1 FROM sp_work_turns t WHERE t.task_id=w.id AND t.question IS NOT NULL AND t.ended_at IS NULL)
 AND json_type(b.details,'$.technical_wait.owner')='text' AND trim(json_extract(b.details,'$.technical_wait.owner'),` + workSpaceSQL + `)!=''
 AND json_type(b.details,'$.technical_wait.due')='text' AND trim(json_extract(b.details,'$.technical_wait.due'),` + workSpaceSQL + `)!=''
 AND CASE json_type(b.details,'$.technical_wait.retry')
 WHEN 'true' THEN 1 WHEN 'text' THEN trim(json_extract(b.details,'$.technical_wait.retry'),` + workSpaceSQL + `)!=''
 WHEN 'object' THEN EXISTS(SELECT 1 FROM json_each(b.details,'$.technical_wait.retry')) ELSE 0 END)`

// Unicode White_Space, the set strings.TrimSpace uses in readTechnicalWait.
const workSpaceSQL = "char(9,10,11,12,13,32,133,160,5760,8192,8193,8194,8195,8196,8197,8198,8199,8200,8201,8202,8232,8233,8239,8287,12288)"

const workReviewDecisionDDL = `
CREATE TRIGGER IF NOT EXISTS sp_work_review_refuses_turn
BEFORE INSERT ON sp_work_turns
WHEN EXISTS(SELECT 1 FROM sp_work_tasks w WHERE w.id=NEW.task_id
 AND (w.status='review' OR (w.status='blocked' AND NOT ` + blockedTechnicalWaitSQL + `)))
BEGIN SELECT RAISE(ABORT,'review requires official request submission'); END;
CREATE TRIGGER IF NOT EXISTS sp_work_review_preserves_offer
BEFORE UPDATE OF question,choices ON sp_work_turns
WHEN (NEW.question IS NOT OLD.question OR NEW.choices IS NOT OLD.choices)
 AND EXISTS (SELECT 1 FROM sp_work_tasks w
 JOIN sp_work_task_book b ON b.task_id=w.id
 JOIN sp_work_turns t ON t.task_id=w.id
 WHERE w.status IN ('review','blocked') AND t.id=OLD.id AND json_valid(b.details)
 AND ((json_extract(b.details,'$.review.turn_id')=t.id
 AND json_extract(b.details,'$.review.question')=t.question
 AND json_type(b.details,'$.review.applied') IS NOT 'true') OR (` + legacyDecisionPredicate + `))
 AND NOT EXISTS (SELECT 1 FROM sp_work_request_decision WHERE choice_turn_id=t.id)
 AND NOT EXISTS (SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns r ON r.id=o.turn_id
 WHERE r.task_id=t.task_id AND r.id>t.id AND o.origin IN ('app_request','user_request')))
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
	details, err := readReviewDetails(ctx, tx, task.ID)
	if err != nil && !errors.Is(err, errUnparseableBook) {
		return 0, nil, err
	}
	// Without an identifiable offer the user can still submit their own words.
	withoutOffer := *last
	withoutOffer.Question = nil
	withoutOffer.Choices = []workChoice{}
	candidate := last
	if open, live := openReviewOf(details); live {
		id, ok := open["turn_id"].(float64)
		if !ok || id < 1 || float64(int64(id)) != id {
			return total, &withoutOffer, nil
		}
		if int64(id) != last.ID {
			turn, err := loadWorkTurn(ctx, tx, task.ID, int64(id))
			if err != nil {
				var failure workError
				if errors.As(err, &failure) && failure.Code == "not_found" {
					return total, &withoutOffer, nil
				}
				return 0, nil, err
			}
			candidate = &turn
		}
		if candidate.Question == nil || open["question"] != *candidate.Question {
			return total, &withoutOffer, nil
		}
	} else {
		var bound bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_task_book b ON b.task_id=t.task_id
 WHERE t.id=? AND json_valid(b.details) AND `+legacyDecisionPredicate+`)`, last.ID).Scan(&bound)
		if err != nil || !bound || last.Question == nil {
			return total, &withoutOffer, err
		}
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
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sp_work_request_decision WHERE choice_turn_id=?)
 OR EXISTS(SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns t ON t.id=o.turn_id
 WHERE t.task_id=? AND t.id>? AND o.origin IN (?,?))`, candidate.ID, task.ID, candidate.ID, workTurnOriginAppRequest, workTurnOriginUserRequest).Scan(&consumed)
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
