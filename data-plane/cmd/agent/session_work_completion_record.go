// Recording a completion verdict as its own call.
//
// The verdict is the monitor's judgement that one collected, closed result
// meets the task's completion criteria, and it is the one condition every way
// into `completed` shares (requireCompletionVerdict). It used to be a field
// inside the parent's generic bookkeeping write, which meant the act of judging
// work finished was indistinguishable — in arguments, in permissions and in the
// receipt — from advancing a cursor or noting a stage.
//
// It is its own call now, so what it needs is what it asks for: which result it
// judged, the task's own criteria quoted back, and what it judged on. The
// checks behind it are unchanged and deliberately so — the same collected-result
// requirement, the same "finish the latest submitted request first" rule, the
// same verbatim criteria comparison — because the point of the move is the
// surface, not a new idea of what completion means.
//
// The compare-and-swap value is still the task's book_version. That counter
// lives in sp_work_task_guard rather than in the retired record, so it survives
// the retirement untouched, and `task_get` already answers it beside the task —
// a caller needs no retired tool to learn what to send.
package main

import (
	"context"
	"database/sql"
	"strings"
)

// taskCompletionVerdictTool records the verdict. It replaces the
// `record.completion_verdict` field of the generic bookkeeping write.
const taskCompletionVerdictTool = "task_completion_verdict_put"

func taskCompletionVerdictDefinition() map[string]any {
	str := func() map[string]any { return map[string]any{"type": "string"} }
	return map[string]any{
		"name": taskCompletionVerdictTool,
		"description": "Your completion verdict on one task: after reading a collected, closed result — and anything a person answered in review about it — record that this result meets the task's completion criteria. " +
			"Completing the task (task_put with completed, or " + taskReviewCompleteTool + ") requires this on record first, and refuses a verdict that does not quote the task's current criteria. " +
			"result_turn_id must name a turn whose result was collected and ended; a verdict is refused while a person's submitted request is still unanswered, and it is dropped by the platform if a newer result lands on that turn. " +
			"completion_criteria must repeat the task's own completion_criteria verbatim — a mismatch is refused rather than taken as an update, because a verdict against criteria somebody edited since is a verdict about different work. " +
			"evidence is what you judged on. A review answer is something you judge from, not the verdict itself. " +
			"expected_book_version is the book_version task_get returns beside the task, and the swap is atomic, so of two monitors that both read it exactly one records a verdict and the other is told to read again. " +
			"It moves neither the task's version nor the turn lane's. request_id replays the original committed answer.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": str(), "request_id": str(),
			"expected_book_version": map[string]any{"type": "integer", "minimum": 1},
			"result_turn_id":        map[string]any{"type": "integer", "minimum": 1},
			"completion_criteria":   str(), "evidence": str(), "checks": deliveryChecksSchema(), "task_version": map[string]any{"type": "integer", "minimum": 1}, "turn_version": map[string]any{"type": "integer", "minimum": 1},
		}, "required": []string{"task_id", "request_id", "expected_book_version", "result_turn_id", "completion_criteria", "evidence", "checks", "task_version", "turn_version"},
			"additionalProperties": false},
	}
}

// putCompletionVerdict records one verdict under the task's book counter.
//
// Everything it is sure of, it is sure of through the checks that were already
// there. The swap comes first so that a refused verdict leaves the counter
// alone and a caller holding a stale one learns that before any of its
// arguments are weighed.
func putCompletionVerdict(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	if _, err := loadWorkTask(ctx, tx, a.TaskID); err != nil {
		return nil, err
	}
	version, err := swapWorkGuard(ctx, tx, a.TaskID, workGuardBook, *a.ExpectedBookVersion)
	if err != nil {
		return nil, err
	}
	verdict := workCompletionVerdict{TaskVersion: a.TaskVersion, TurnVersion: a.TurnVersion,
		Checks: a.Checks, ResultTurnID: *a.ResultTurnID,
		Criteria: a.CompletionCriteria,
		Evidence: a.Evidence,
	}
	if err := requireJudgeableResult(ctx, tx, a.TaskID, verdict); err != nil {
		return nil, err
	}
	if err := recordDelivery(ctx, tx, a.TaskID, verdict); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_completion_verdict(task_id,result_turn_id,criteria,evidence) VALUES (?,?,?,?)
		 ON CONFLICT(task_id) DO UPDATE SET
		   result_turn_id=excluded.result_turn_id,criteria=excluded.criteria,evidence=excluded.evidence`,
		a.TaskID, verdict.ResultTurnID, verdict.Criteria, verdict.Evidence); err != nil {
		return nil, err
	}
	return map[string]any{
		"task_id": a.TaskID, "verdict": verdict, "book_version": version,
	}, nil
}

// requireJudgeableResult is what a verdict has to be sure of, factored out of
// the bookkeeping writer so both paths cannot drift apart while both exist.
//
// Which collected result meets the criteria is the monitor's judgement, made
// from everything it read — a review answer included. The platform does not
// narrow it by what the person picked; it only refuses a verdict while
// somebody's request is still unanswered.
func requireJudgeableResult(ctx context.Context, tx *sql.Tx, taskID string, verdict workCompletionVerdict) error {
	if verdict.ResultTurnID < 1 || strings.TrimSpace(verdict.Criteria) == "" ||
		strings.TrimSpace(verdict.Evidence) == "" || len(verdict.Evidence) > workReviewTextMax {
		return workFail("invalid_argument",
			"record the result turn, the task's completion criteria and what you judged on")
	}
	if err := requireCollectedResult(ctx, tx, taskID, verdict.ResultTurnID, true); err != nil {
		return err
	}
	latest, err := currentResultTurn(ctx, tx, taskID, 0)
	if err != nil {
		return err
	}
	receipt, _, found, err := latestRequestTurnOf(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if found && receipt > latest {
		return workFail("conflict", "finish the latest submitted request before judging")
	}
	var criteria sql.NullString
	if err := tx.QueryRowContext(ctx,
		"SELECT completion_criteria FROM sp_work_tasks WHERE id=?", taskID).Scan(&criteria); err != nil {
		return err
	}
	if !criteria.Valid || criteria.String != verdict.Criteria {
		return workFail("conflict",
			"completion_criteria must quote this task's completion criteria verbatim — read the task again")
	}
	return nil
}
