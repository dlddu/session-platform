package main

import (
	"context"
	"database/sql"
	"encoding/json"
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
	err := tx.QueryRowContext(ctx, `SELECT operation_target FROM sp_work_turn_admin WHERE turn_id=? AND dispatch_state=?`, id, dispatchDispatched).Scan(&target)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return target, err
}

func validateDispatchedTurnPatch(ctx context.Context, tx *sql.Tx, current workTurn, input *workTurnInput) error {
	seq := current.SessionSeq
	changed := false
	if input.named("session_seq") {
		seq = input.SessionSeq
		changed = current.SessionSeq != nil && (seq == nil || *seq != *current.SessionSeq)
	}
	if !changed && input.EndedAt == nil {
		return nil
	}
	target, err := workTurnDispatchTarget(ctx, tx, current.ID)
	if err != nil || target == "" {
		return err
	}
	if changed {
		return workFail("conflict", "the accepted session_seq belongs to this dispatch")
	}
	book, found, err := readTaskBook(ctx, tx, current.TaskID)
	if err != nil {
		return err
	}
	var sessions []workBookSession
	if found && book.sessions != "" {
		if err = json.Unmarshal([]byte(book.sessions), &sessions); err != nil {
			return workFail("conflict", "the worker collection record cannot be read")
		}
	}
	workerID := strings.TrimPrefix(target, "session/")
	worker := seq != nil || workerID != target
	if !worker {
		task, err := loadWorkTask(ctx, tx, current.TaskID)
		if err != nil {
			return err
		}
		worker = task.SessionID != nil && *task.SessionID == workerID
	}
	matchingEnd := false
	for _, session := range sessions {
		if session.ID != workerID {
			continue
		}
		worker = true
		if seq != nil && session.Seq != nil && session.EndSeq != nil && *seq == *session.Seq && *seq == *session.EndSeq {
			matchingEnd = true
		}
	}
	if !worker {
		return nil
	}
	response := current.Response
	if input.named("response") {
		response = input.Response
	}
	if !matchingEnd || response == nil || strings.TrimSpace(*response) == "" {
		return workFail("conflict", "collect the dispatched worker's final and matching session end before closing this turn")
	}
	return nil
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

// A receipt can return to the same outstanding review only when the official
// route still needs the person. Its observer supplies that fact independently
// of the question's wording. The caller handles retries at review separately.
func checkReviewAskSource(ctx context.Context, tx *sql.Tx, task workTask, turnID int64, asked *workReviewInput, needsPerson bool) error {
	_, latest, err := workTurnTail(ctx, tx, task.ID)
	if err != nil {
		return err
	}
	if latest == nil || latest.ID != turnID || latest.EndedAt != nil {
		return workFail("conflict", "ask on the current open turn")
	}
	if !needsPerson {
		return workFail("conflict", "no outstanding action needs a person")
	}
	if task.Status == workStatusRunning {
		return nil
	}
	if task.Status != workStatusPlanned {
		return workFail("conflict", "planned work has no pending decision to ask about")
	}
	details, err := readReviewDetails(ctx, tx, task.ID)
	if err != nil {
		return err
	}
	open, ok := openReviewOf(details)
	if !ok || !sameReviewSubject(open, asked) {
		return workFail("conflict", "the submitted review does not match the pending official action")
	}
	previous, ok := open["turn_id"].(float64)
	if !ok || previous < 1 || int64(previous) >= turnID {
		return workFail("conflict", "missing original review turn")
	}
	var received bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS (
       SELECT 1 FROM sp_work_turn_origin o
       JOIN sp_work_turns q ON q.task_id=? AND q.id=? AND q.question IS NOT NULL
       WHERE o.turn_id=? AND o.origin IN (?,?)
       AND o.turn_id=(SELECT min(t.id) FROM sp_work_turns t JOIN sp_work_turn_origin r ON r.turn_id=t.id
                      WHERE t.task_id=q.task_id AND t.id>q.id AND r.origin IN (?,?))
       AND EXISTS (
         SELECT 1 FROM sp_work_transition_intent i WHERE i.task_id=q.task_id
         AND i.to_version=(SELECT max(to_version) FROM sp_work_transition_intent
              WHERE task_id=q.task_id AND from_status IS NOT to_status)
         AND i.event=? AND i.to_status=?))`, task.ID, int64(previous), turnID, workTurnOriginAppRequest, workTurnOriginUserRequest, workTurnOriginAppRequest, workTurnOriginUserRequest, workEventReceiveRequest, workStatusPlanned).Scan(&received)
	if err != nil {
		return err
	}
	if !received {
		return workFail("conflict", "an official review needs its stored submission")
	}
	return nil
}
