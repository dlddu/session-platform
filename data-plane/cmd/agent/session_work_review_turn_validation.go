package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// A turn owns one question and its drafts. An unrelated patch must still be
// able to update an older turn that predates the choice requirement.
func validateTurnQuestion(previous *workTurn, input *workTurnInput) error {
	question := input.Question
	if previous != nil && !input.named("question") {
		if !input.named("choices") {
			return nil
		}
		question = previous.Question
	}
	if question == nil {
		return nil
	}
	if strings.TrimSpace(*question) == "" || isFreeInputPlaceholder(*question) {
		return workFail("invalid_argument", "question must state the decision")
	}
	var choices []workChoice
	if input.rawChoices != nil {
		choices = *input.rawChoices
	} else if previous != nil && previous.Question != nil && *previous.Question == *question && !input.named("choices") {
		choices = previous.Choices
	}
	return validateQuestionOffers(choices)
}

func validateQuestionOffers(choices []workChoice) error {
	if len(choices) > workChoiceMax {
		return workFail("invalid_argument", "too many choices")
	}
	real := false
	for _, c := range choices {
		if strings.TrimSpace(c.Label) == "" || len(c.Label) > workChoiceLabelMax || strings.TrimSpace(c.RequestText) == "" || len(c.RequestText) > workChoiceTextMax {
			return workFail("invalid_argument", "each choice needs a bounded label and request_text")
		}
		if c.Action != "" && !containsString(workDecisions, c.Action) {
			return workFail("invalid_argument", "unrecognized choice action")
		}
		if !isFreeInputPlaceholder(c.Label) && !isFreeInputPlaceholder(c.RequestText) {
			real = true
		}
	}
	if !real {
		return workFail("invalid_argument", "a question must offer a request to send; free input is already available")
	}
	return nil
}

func workTurnDispatchTarget(ctx context.Context, tx *sql.Tx, id int64) (string, error) {
	var target string
	err := tx.QueryRowContext(ctx, `SELECT operation_target FROM sp_work_turn_admin WHERE turn_id=?`, id).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return target, err
}

func validateDispatchedTurnPatch(ctx context.Context, tx *sql.Tx, current workTurn, input *workTurnInput) error {
	if !input.named("session_seq") {
		return nil
	}
	target, err := workTurnDispatchTarget(ctx, tx, current.ID)
	if err != nil || target == "" {
		return err
	}
	if input.SessionSeq == nil || (current.SessionSeq != nil && *input.SessionSeq != *current.SessionSeq) {
		return workFail("conflict", "the accepted session_seq belongs to this dispatch")
	}
	if proof, ok := ctx.Value(remoteEvidenceKey{}).(collectedRemote); ok && proof.receipt.AcceptedSeq == int(*input.SessionSeq) {
		return nil
	}
	var needsRemote, observed bool
	err = tx.QueryRowContext(ctx, `SELECT (session_id=? OR 'session/'||session_id=?) IS TRUE,
        EXISTS(SELECT 1 FROM sp_work_observed_turn o WHERE o.turn_id=? AND o.operation_target=? AND o.session_seq=?)
        FROM sp_work_tasks WHERE id=?`, target, target, current.ID, target, *input.SessionSeq, current.TaskID).Scan(&needsRemote, &observed)
	if err == nil && needsRemote && !observed {
		return workFail("conflict", "the worker write receipt has not been collected")
	}
	return err
}

// Filled by the collector from the worker's final/end or the parent's own
// reply. The work tool arguments and mutable task book cannot attest authorship.
type observedWorkAnswer struct {
	taskID           string
	turnID           int64
	workerTarget     string
	finalSeq, endSeq int64
	parentAuthored   bool
	text             string
}

func matchesObservedWorkAnswer(turn workTurn, dispatchTarget string, observed observedWorkAnswer) bool {
	if turn.TaskID != observed.taskID || turn.ID != observed.turnID || turn.EndedAt == nil || strings.TrimSpace(*turn.EndedAt) == "" || strings.TrimSpace(observed.text) == "" {
		return false
	}
	if dispatchTarget == "" {
		return observed.parentAuthored && observed.workerTarget == "" && turn.SessionSeq == nil && turn.Response == nil && turn.Explanation != nil && *turn.Explanation == observed.text
	}
	return !observed.parentAuthored && observed.workerTarget == dispatchTarget && turn.SessionSeq != nil && *turn.SessionSeq > 0 && *turn.SessionSeq == observed.finalSeq && observed.finalSeq == observed.endSeq && turn.Response != nil && *turn.Response == observed.text
}
