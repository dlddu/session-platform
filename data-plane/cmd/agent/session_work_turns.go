package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// The turn side of the work records.
//
// A turn's id comes from the database and rises across the whole database, so
// ordering turns by id is ordering them by when they happened — which is why
// there is no sequence column, no link to the previous turn and no per-turn
// status. "Still needs the parent" is not stored either: it is a request with
// no ended_at, so a turn cannot claim to be open while carrying a final answer.
//
// Choices live on the turn that offered them, which is what keeps an earlier
// turn's choices readable as history while the task view exposes the decision
// a current submission may address.

const workTurnColumns = `id,task_id,session_seq,request,instruction,response,explanation,question,choices,artifacts,requested_at,started_at,ended_at`

func scanWorkTurn(row interface{ Scan(...any) error }) (workTurn, error) {
	var turn workTurn
	var sessionSeq sql.NullInt64
	var request, instruction, response, explanation, question, startedAt, endedAt sql.NullString
	var choices, artifacts string
	err := row.Scan(&turn.ID, &turn.TaskID, &sessionSeq, &request, &instruction, &response,
		&explanation, &question, &choices, &artifacts, &turn.RequestedAt, &startedAt, &endedAt)
	if err != nil {
		return turn, err
	}
	if sessionSeq.Valid {
		seq := sessionSeq.Int64
		turn.SessionSeq = &seq
	}
	turn.Request = nullableString(request)
	turn.Instruction = nullableString(instruction)
	turn.Response = nullableString(response)
	turn.Explanation = nullableString(explanation)
	turn.Question = nullableString(question)
	turn.StartedAt = nullableString(startedAt)
	turn.EndedAt = nullableString(endedAt)
	turn.Choices = []workChoice{}
	if err := json.Unmarshal([]byte(choices), &turn.Choices); err != nil {
		return turn, err
	}
	turn.Artifacts = []string{}
	if err := json.Unmarshal([]byte(artifacts), &turn.Artifacts); err != nil {
		return turn, err
	}
	return turn, nil
}

func loadWorkTurn(ctx context.Context, tx *sql.Tx, taskID string, turnID int64) (workTurn, error) {
	row := tx.QueryRowContext(ctx, "SELECT "+workTurnColumns+" FROM sp_work_turns WHERE id=? AND task_id=?", turnID, taskID)
	turn, err := scanWorkTurn(row)
	if errors.Is(err, sql.ErrNoRows) {
		// Scoped to the task on purpose: a turn id that belongs to another task
		// is "not on this task", not someone else's row to edit.
		return turn, workFail("not_found", "turn not found on this task")
	}
	return turn, err
}

// workTurnTail is how many turns a task has and its last one.
func workTurnTail(ctx context.Context, tx *sql.Tx, taskID string) (int64, *workTurn, error) {
	var total int64
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_turns WHERE task_id=?", taskID).Scan(&total); err != nil {
		return 0, nil, err
	}
	if total == 0 {
		return 0, nil, nil
	}
	row := tx.QueryRowContext(ctx,
		"SELECT "+workTurnColumns+" FROM sp_work_turns WHERE task_id=? ORDER BY id DESC LIMIT 1", taskID)
	turn, err := scanWorkTurn(row)
	if err != nil {
		return total, nil, err
	}
	return total, &turn, nil
}

func encodeWorkChoices(choices []workChoice) string {
	if choices == nil {
		choices = []workChoice{}
	}
	encoded, err := json.Marshal(choices)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func encodeWorkArtifacts(artifacts []string) string {
	if artifacts == nil {
		artifacts = []string{}
	}
	encoded, err := json.Marshal(artifacts)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

// requireWorkTaskVersion is the fence on every turn write: the writer has to
// hold the task's current version, so a parent that has not seen the task move
// cannot write the turn that follows a state it never read.
// requireWorkTaskVersion checks that the writer is acting on the task state it
// read, and then takes the turn lane's compare-and-swap. Both are needed and
// they are different things: expected_version says "the task has not changed
// under me" and does not move (so a turn does not invalidate the choices a
// screen is showing), while expected_turn_version is the actual lock — a single
// conditional UPDATE, so two parents holding the same value cannot both write
// (session_work_guard.go).
func requireWorkTaskVersion(
	ctx context.Context, tx *sql.Tx, taskID string, expected int64, expectedTurn *int64,
) (workTask, int64, error) {
	task, err := loadWorkTask(ctx, tx, taskID)
	if err != nil {
		return task, 0, err
	}
	if task.Version != expected {
		return task, 0, workFail("conflict", "expected_version does not match the task's current version")
	}
	if expectedTurn == nil {
		return task, 0, workFail("invalid_argument", "expected_turn_version is required")
	}
	next, err := swapWorkGuard(ctx, tx, taskID, workGuardTurn, *expectedTurn)
	if err != nil {
		return task, 0, err
	}
	return task, next, nil
}

func appendWorkTurn(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	task, turnVersion, err := requireWorkTaskVersion(ctx, tx, a.TaskID, *a.ExpectedVersion, a.ExpectedTurnVersion)
	if err != nil {
		return nil, err
	}
	shown, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	if shown.Status == workStatusReview {
		return nil, workFail("conflict", "answer the open review through work/review-answers; record results on their existing turn")
	}
	if err := refuseQuestionOutsideReview(a.Turn); err != nil {
		return nil, err
	}
	// A new turn has not been handed to anyone, so there is no worker whose
	// final it could carry. The response arrives through turn_collect.
	if a.Turn.Response != nil {
		return nil, workFail("invalid_argument", "response is not written with turn_append: it is a worker's final answer verbatim, "+
			"and a new turn has no worker yet — dispatch it, then call "+turnCollectTool)
	}
	turn, err := insertWorkTurn(ctx, tx, a.TaskID, a.Turn, now)
	if err != nil {
		return nil, err
	}
	if err := touchWorkTask(ctx, tx, a.TaskID, now); err != nil {
		return nil, err
	}
	return map[string]any{"turn": turn, "turn_version": turnVersion}, nil
}

func insertWorkTurn(ctx context.Context, tx *sql.Tx, taskID string, input *workTurnInput, now time.Time) (workTurn, error) {
	requestedAt := workNow(now)
	if input.RequestedAt != nil {
		requestedAt = *input.RequestedAt
	}
	choices := []workChoice{}
	if input.rawChoices != nil {
		choices = *input.rawChoices
	}
	artifacts := input.Artifacts
	if artifacts == nil {
		artifacts = []string{}
	}
	result, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_turns
		 (task_id,session_seq,request,instruction,response,explanation,question,choices,artifacts,requested_at,started_at,ended_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		taskID, input.SessionSeq, input.Request, input.Instruction, input.Response, input.Explanation,
		input.Question, encodeWorkChoices(choices), encodeWorkArtifacts(artifacts),
		requestedAt, input.StartedAt, input.EndedAt)
	if err != nil {
		return workTurn{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return workTurn{}, err
	}
	return loadWorkTurn(ctx, tx, taskID, id)
}

// patchWorkTurn changes only the fields the caller named. An explicit null
// clears one; an absent field is left alone, so filling in a response does not
// erase the question that was asked on the same turn.
func patchWorkTurn(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	task, turnVersion, err := requireWorkTaskVersion(ctx, tx, a.TaskID, *a.ExpectedVersion, a.ExpectedTurnVersion)
	if err != nil {
		return nil, err
	}
	current, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
	if err != nil {
		return nil, err
	}
	if a.Turn.named("question") || a.Turn.named("choices") {
		shown, err := resolveWorkTaskAnswer(ctx, tx, task)
		if err != nil {
			return nil, err
		}
		if shown.Status == workStatusReview {
			return nil, workFail("conflict", "keep the offered decision intact until a request is submitted")
		}
		if err := refuseQuestionOutsideReview(a.Turn); err != nil {
			return nil, err
		}
		// An answered review is still open until it is settled, and an answer
		// that only asked something puts this same question back in front of the
		// person (session_work_review_return.go). The choices have no other copy.
		open, found, err := readOpenReviewSubject(ctx, tx, a.TaskID)
		if err != nil {
			return nil, err
		}
		if found && open["turn_id"] == current.ID && current.Question != nil {
			return nil, workFail("conflict", "this turn asks the task's open review — settle it with "+
				taskReviewResumeTool+" or "+taskReviewCompleteTool+" before clearing its question")
		}
	}
	if err := validateTurnQuestion(&current, a.Turn); err != nil {
		return nil, err
	}
	if err := refuseUncollectedFields(ctx, tx, current, a.Turn); err != nil {
		return nil, err
	}
	// Taking a turn is writing its started_at, so writing one over a turn that
	// already has one is a second parent claiming work somebody is already
	// doing. The counter alone cannot catch it: a parent that re-reads *after*
	// the first claim holds a current counter and would be admitted. Clearing
	// it is how a parent hands a turn back, and that stays allowed.
	if a.Turn.named("started_at") && !a.Turn.cleared("started_at") && current.StartedAt != nil {
		return nil, workFail("conflict",
			"this turn was already taken at "+*current.StartedAt+
				"; clear started_at to hand it back before taking it again")
	}
	// Taking the turn mints the claim token that turn_dispatch requires, and
	// handing it back destroys it. The counters cannot do this job: a second
	// parent that re-reads them holds current values, so without a token it
	// could record an outside action for work it does not hold.
	taking := a.Turn.named("started_at") && !a.Turn.cleared("started_at")
	handingBack := a.Turn.named("started_at") && a.Turn.cleared("started_at")
	issued := ""
	if taking {
		issued, err = newClaimToken()
		if err != nil {
			return nil, err
		}
	}
	// A turn that has ended is finished work, and what was said and answered on
	// it is what a person has already been shown. Those four fields are the
	// verbatim record, so they are not rewritten after the fact — reopen the
	// turn by clearing ended_at, or append the next one. Tidying the question,
	// its choices or the bookkeeping fields stays allowed: a stale question
	// that a finished turn is still offering is worth clearing.
	if current.EndedAt != nil && !a.Turn.cleared("ended_at") {
		for _, field := range []string{"request", "instruction", "response", "explanation"} {
			if a.Turn.named(field) {
				return nil, workFail("conflict",
					"this turn ended at "+*current.EndedAt+" and its "+field+
						" is the record a person was shown; clear ended_at to reopen it, or append the next turn")
			}
		}
	}
	assignments := []string{}
	values := []any{}
	set := func(column string, value any) {
		assignments = append(assignments, column+"=?")
		values = append(values, value)
	}
	input := a.Turn
	text := func(column string, value *string) {
		if !input.named(column) {
			return
		}
		if input.cleared(column) {
			set(column, nil)
			return
		}
		set(column, value)
	}
	text("request", input.Request)
	text("instruction", input.Instruction)
	text("response", input.Response)
	text("explanation", input.Explanation)
	text("question", input.Question)
	text("started_at", input.StartedAt)
	text("ended_at", input.EndedAt)
	if input.named("requested_at") && !input.cleared("requested_at") {
		set("requested_at", input.RequestedAt)
	}
	if input.named("session_seq") {
		if input.cleared("session_seq") {
			set("session_seq", nil)
		} else {
			set("session_seq", input.SessionSeq)
		}
	}
	if input.named("choices") {
		if input.cleared("choices") {
			set("choices", "[]")
		} else {
			set("choices", encodeWorkChoices(*input.rawChoices))
		}
	}
	if input.named("artifacts") {
		if input.cleared("artifacts") {
			set("artifacts", "[]")
		} else {
			set("artifacts", encodeWorkArtifacts(input.Artifacts))
		}
	}
	if len(assignments) == 0 {
		return nil, workFail("invalid_argument", "turn must name at least one field to change")
	}
	values = append(values, *a.TurnID, a.TaskID)
	if _, err := tx.ExecContext(ctx,
		"UPDATE sp_work_turns SET "+strings.Join(assignments, ",")+" WHERE id=? AND task_id=?", values...); err != nil {
		return nil, err
	}
	if err := touchWorkTask(ctx, tx, a.TaskID, now); err != nil {
		return nil, err
	}
	if taking {
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO sp_work_turn_claim (turn_id,claim_token,claimed_at) VALUES (?,?,?)
			 ON CONFLICT(turn_id) DO UPDATE SET claim_token=excluded.claim_token, claimed_at=excluded.claimed_at`,
			*a.TurnID, issued, workNow(now)); err != nil {
			return nil, err
		}
	}
	if handingBack {
		if _, err = tx.ExecContext(ctx,
			"DELETE FROM sp_work_turn_claim WHERE turn_id=?", *a.TurnID); err != nil {
			return nil, err
		}
	}
	turn, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
	if err != nil {
		return nil, err
	}
	// A judgement stands on a closed result. Reopening the turn it read, or
	// handing that turn back, takes the judgement with it.
	if input.cleared("ended_at") || handingBack {
		if _, err := tx.ExecContext(ctx, "DELETE FROM sp_work_completion_verdict WHERE task_id=? AND result_turn_id=?", turn.TaskID, turn.ID); err != nil {
			return nil, err
		}
	}
	result := map[string]any{"turn": turn, "turn_version": turnVersion}
	if issued != "" {
		// Returned once, to the parent that took the turn. It is not in any
		// read view: nothing a person reads carries it.
		result["claim_token"] = issued
	}
	return result, nil
}

// listWorkTurns pages a task's turns from one end or the other. open=true is
// the parent's work queue: a turn carrying a request that has not ended yet.
//
// Ascending (before_turn_id absent) is the original page and the one a parent
// folding a task's record walks: after_turn_id is an exclusive lower bound and
// next_cursor is the page's newest id, to pass back as the next after_turn_id.
//
// Descending (before_turn_id present) is the page a screen that puts the latest
// exchange on top needs. before_turn_id is an exclusive *upper* bound and zero
// means "from this task's newest turn", so the newest page is reachable without
// walking the whole record to find where it starts. next_cursor is then the
// page's *oldest* id, to pass back as the next before_turn_id. Either way a
// page is ordered by id, which is the order the turns happened in — the id
// rises across the whole database, so there is no second sort key to tie on.
func listWorkTurns(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	limit := a.Limit
	if limit == 0 {
		limit = workListLimitDefault
	}
	openOnly := 0
	if a.Open != nil && *a.Open {
		openOnly = 1
	}
	newest := a.BeforeTurnID != nil
	bound := int64(0)
	if newest {
		bound = *a.BeforeTurnID
	} else if a.AfterTurnID != nil {
		bound = *a.AfterTurnID
	}
	// The two directions are two statements rather than one with a flag: the
	// bound changes side and the order changes with it, and SQLite cannot take
	// ORDER BY from a parameter.
	query := "SELECT " + workTurnColumns + ` FROM sp_work_turns
		 WHERE task_id=? AND id>? AND (?=0 OR (request IS NOT NULL AND ended_at IS NULL))
		 ORDER BY id LIMIT ?`
	if newest {
		// A zero bound is "no upper bound": the newest page, which is where a
		// reader starts when it has no cursor yet.
		query = "SELECT " + workTurnColumns + ` FROM sp_work_turns
		 WHERE task_id=? AND (?=0 OR id<?) AND (?=0 OR (request IS NOT NULL AND ended_at IS NULL))
		 ORDER BY id DESC LIMIT ?`
	}
	args := []any{a.TaskID, bound, openOnly, limit + 1}
	if newest {
		args = []any{a.TaskID, bound, bound, openOnly, limit + 1}
	}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	turns := []workTurn{}
	var next int64
	for rows.Next() {
		turn, scanErr := scanWorkTurn(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		// The extra row the limit asked for is not part of the page: it only
		// says there is more, and the cursor is the last row that *is* in the
		// page — the newest id going up, the oldest going down.
		if len(turns) == limit {
			next = turns[len(turns)-1].ID
			break
		}
		turns = append(turns, turn)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// The turn lane's counter travels with the page: a parent that has just
	// read a task's turns needs it to write the next one, and reading it in a
	// second call would be reading it after somebody else moved it.
	turnVersion, _, err := workGuards(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"turns": turns, "turn_version": turnVersion}
	if len(turns) > 0 {
		first, last := turns[0].ID, turns[len(turns)-1].ID
		answers, err := readChatAnswers(ctx, tx, a.TaskID, min(first, last), max(first, last))
		if err != nil {
			return nil, err
		}
		if len(answers) > 0 {
			result["chat_answers"] = answers
		}
	}
	if next != 0 {
		result["next_cursor"] = next
	}
	if newest {
		// The direction is on the page, so a reader can tell a newest-first
		// page from an oldest-first one it asked for and did not get — a
		// deployment that predates this parameter ignores it, and a page read
		// top to bottom as if it were reversed would put the oldest exchange
		// where the latest belongs.
		result["order"] = "desc"
	}
	return result, nil
}

// dispatchWorkTurn records an outside action's key and intent beside the turn,
// before the action. It is deliberately not a turn field: what the parent has
// handed to another system is its own bookkeeping, and the agreed turn carries
// only what a person said, was told, answered and was explained.
//
// A second dispatch under a different key is refused: something may already
// have landed outside this database under the first one, and resending under a
// new key would do it twice. observed=not_accepted is the parent stating it
// established the first never landed.
func dispatchWorkTurn(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	_, turnVersion, err := requireWorkTaskVersion(ctx, tx, a.TaskID, *a.ExpectedVersion, a.ExpectedTurnVersion)
	if err != nil {
		return nil, err
	}
	turn, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
	if err != nil {
		return nil, err
	}
	var recordedKey, recordedTarget, recordedState string
	err = tx.QueryRowContext(ctx,
		"SELECT operation_key,operation_target,dispatch_state FROM sp_work_turn_admin WHERE turn_id=?", *a.TurnID).
		Scan(&recordedKey, &recordedTarget, &recordedState)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	// Recording an intent to act for a turn that has already ended would
	// authorise an action for work that is finished. Saying again that the
	// same action went out is not that: collecting a worker's receipt already
	// recorded it as dispatched, and the turn may have ended in the same
	// collection, so the restatement is answered with the record as it is.
	if turn.EndedAt != nil {
		if recordedKey == a.OperationKey && recordedTarget == a.OperationTarget &&
			recordedState == dispatchDispatched && a.DispatchState == dispatchDispatched {
			var stamp string
			if err := tx.QueryRowContext(ctx, "SELECT dispatched_at FROM sp_work_turn_admin WHERE turn_id=?", *a.TurnID).Scan(&stamp); err != nil {
				return nil, err
			}
			return map[string]any{
				"turn_id": *a.TurnID, "operation_key": recordedKey, "operation_target": recordedTarget,
				"dispatch_state": recordedState, "dispatched_at": stamp, "turn_version": turnVersion,
			}, nil
		}
		return nil, workFail("conflict",
			"this turn ended at "+*turn.EndedAt+"; it cannot dispatch anything further")
	}
	// Only the parent holding the turn may act for it. A turn nobody has taken
	// has nobody to act for it.
	if turn.StartedAt == nil {
		return nil, workFail("conflict",
			"this turn has not been taken: write started_at with turn_patch before dispatching for it")
	}
	// Holding it means holding its claim token. started_at alone is a
	// timestamp, not an identity — measured, a second caller that re-read the
	// counters could record an outside action for a turn the first parent was
	// working. The token is what the counters cannot provide.
	var heldToken string
	err = tx.QueryRowContext(ctx,
		"SELECT claim_token FROM sp_work_turn_claim WHERE turn_id=?", *a.TurnID).Scan(&heldToken)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("conflict",
			"this turn has no live claim: take it again with turn_patch(started_at) and use the claim_token it returns")
	}
	if err != nil {
		return nil, err
	}
	if a.ClaimToken == "" || a.ClaimToken != heldToken {
		return nil, workFail("conflict",
			"claim_token does not hold this turn; the parent that took it holds it. "+
				"Do not act outside on its behalf — read the turn again")
	}
	if err = guardRoundDispatch(ctx, tx, a, turn); err != nil {
		return nil, err
	}

	// A worker's receipt on the dispatch record is the proof that the earlier
	// dispatch landed, so "it never landed" cannot be said over one.
	if recordedKey != "" && recordedKey != a.OperationKey && a.Observed == "not_accepted" {
		var ticket sql.NullString
		if err := tx.QueryRowContext(ctx, "SELECT ticket FROM sp_work_turn_admin WHERE turn_id=?", *a.TurnID).Scan(&ticket); err != nil {
			return nil, err
		}
		if strings.TrimSpace(ticket.String) != "" {
			return nil, workFail("conflict", "operation_key "+recordedKey+" has a collected worker receipt ("+ticket.String+
				"), so it landed; observed=not_accepted cannot replace it")
		}
	}
	if recordedKey != "" && recordedKey != a.OperationKey && a.Observed != "not_accepted" {
		return nil, workFail("conflict",
			"this turn already recorded operation_key "+recordedKey+"; establish what it did before dispatching another")
	}
	if recordedKey != "" && recordedKey == a.OperationKey {
		// The key is what the outside system deduplicates on, so it has to keep
		// naming the same action. Letting the target move under it would make
		// the record say one thing was done while another was.
		if recordedTarget != a.OperationTarget {
			return nil, workFail("conflict",
				"operation_key "+recordedKey+" already names target "+recordedTarget+
					"; a key cannot be reused for a different target")
		}
		// dispatched means it was handed over. Rewinding to intended would
		// erase that, and a later reader would believe nothing had left.
		if recordedState == dispatchDispatched && a.DispatchState == dispatchIntended {
			return nil, workFail("conflict",
				"this turn already recorded dispatched; it cannot go back to intended")
		}
	}
	stamp := workNow(now)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_turn_admin (turn_id,operation_key,operation_target,dispatch_state,dispatched_at)
		 VALUES (?,?,?,?,?)
		 ON CONFLICT(turn_id) DO UPDATE SET
		   ticket=CASE WHEN sp_work_turn_admin.operation_key=excluded.operation_key THEN sp_work_turn_admin.ticket END,
		   worker_ended_at=CASE WHEN sp_work_turn_admin.operation_key=excluded.operation_key THEN sp_work_turn_admin.worker_ended_at END,
		   turn_key=CASE WHEN sp_work_turn_admin.operation_key=excluded.operation_key THEN sp_work_turn_admin.turn_key END,
		   operation_key=excluded.operation_key,operation_target=excluded.operation_target,
		   dispatch_state=excluded.dispatch_state,dispatched_at=excluded.dispatched_at`,
		*a.TurnID, a.OperationKey, a.OperationTarget, a.DispatchState, stamp); err != nil {
		return nil, err
	}
	return map[string]any{
		"turn_id": *a.TurnID, "operation_key": a.OperationKey, "operation_target": a.OperationTarget,
		"dispatch_state": a.DispatchState, "dispatched_at": stamp, "turn_version": turnVersion,
	}, nil
}

// refuseQuestionOutsideReview keeps the one way a person is asked anything:
// task_review_open, which writes the question and its choices on the turn and
// moves the task to review in the same transaction (AC-N13). A question written
// by a plain turn write would put a decision in front of a person while the
// task says nobody is waiting on them — and its choices would be offered on a
// task the review answer route does not receive. Clearing an old question is still
// allowed: it asks nobody anything.
func refuseQuestionOutsideReview(input *workTurnInput) error {
	asks := input.Question != nil && !input.cleared("question")
	offers := input.rawChoices != nil && len(*input.rawChoices) > 0
	if asks || offers {
		return workFail("invalid_argument", "a person is asked only in review — write the question and its "+
			"choices with "+taskReviewOpenTool+", which moves the task to "+workStatusReview+
			" in the same transaction; a turn write may only clear them")
	}
	return nil
}
