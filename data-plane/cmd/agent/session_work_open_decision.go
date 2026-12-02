package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// History stays ordered by physical turn id. On a review card the app submits
// latest_turn.id, so its projection and the submit transaction must choose
// the same outstanding offer, even on slots written before the append guard.
func workDecisionTail(ctx context.Context, tx *sql.Tx, task workTaskAnswer) (int64, *workTurn, error) {
	total, last, err := workTurnTail(ctx, tx, task.ID)
	if err != nil || last == nil || task.Status != workStatusReview {
		return total, last, err
	}
	details, err := readReviewDetails(ctx, tx, task.ID)
	if err != nil && !errors.Is(err, errUnparseableBook) {
		return 0, nil, err
	}
	// Without an identifiable offer the user can still submit their own words.
	withoutOffer := *last
	withoutOffer.Question = nil
	withoutOffer.Choices = []workChoice{}
	open, live := openReviewOf(details)
	if !live {
		return total, &withoutOffer, nil
	}
	id, ok := open["turn_id"].(float64)
	if !ok || id < 1 || float64(int64(id)) != id {
		return total, &withoutOffer, nil
	}
	candidate := last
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
