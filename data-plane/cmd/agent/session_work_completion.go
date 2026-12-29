package main

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
)

// The monitor's latest completion verdict on a task, one row per task: which
// collected result it judged, the task's completion criteria it quoted, and
// what it judged on. The criteria are compared with the task's own when the
// verdict is written and again when the task is completed; nothing keeps an
// older copy of them.
const workCompletionVerdictDDL = deliveryDDL + `
CREATE TABLE IF NOT EXISTS sp_work_completion_verdict (
 task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, criteria TEXT NOT NULL, evidence TEXT NOT NULL
);`

// workCompletionVerdict is the optional part of a book write in which the
// monitor says one collected result meets the task's completion criteria.
// Completing the task requires it (requireCompletionVerdict).
type workCompletionVerdict struct {
	TaskVersion  int64           `json:"task_version,omitempty"`
	TurnVersion  int64           `json:"turn_version,omitempty"`
	Checks       []deliveryCheck `json:"checks,omitempty"`
	ResultTurnID int64           `json:"result_turn_id"`
	Criteria     string          `json:"completion_criteria"`
	Evidence     string          `json:"evidence"`
}

func noRemainingWork(details map[string]any) bool {
	met, _ := details["criteria_met"].(bool)
	remaining, ok := details["remaining"].([]any)
	return met && ok && len(remaining) == 0
}

// bookVerdict is the verdict a book write carries. `completion_check` is the
// name images before workSchemaVersionVerdict read, and a monitor running an
// older skill still sends it, so it is taken when the new name is absent.
func bookVerdict(input *workLegacyInput) (*workCompletionVerdict, error) {
	if input.CompletionVerdict != nil && input.CompletionCheck != nil && !reflect.DeepEqual(input.CompletionVerdict, input.CompletionCheck) {
		return nil, workFail("invalid_argument", "send the verdict once, as completion_verdict")
	}
	if input.CompletionVerdict != nil {
		return input.CompletionVerdict, nil
	}
	return input.CompletionCheck, nil
}

func recordCompletionVerdict(ctx context.Context, tx *sql.Tx, a workArgs) error {
	verdict, err := bookVerdict(a.Legacy)
	if err != nil {
		return err
	}
	if verdict == nil {
		if !noRemainingWork(a.Legacy.Details) {
			_, err := tx.ExecContext(ctx, "DELETE FROM sp_work_completion_verdict WHERE task_id=?", a.TaskID)
			return err
		}
		return nil
	}
	if !noRemainingWork(a.Legacy.Details) {
		return workFail("conflict", "record criteria_met=true and remaining=[] beside the verdict, or send it with "+taskCompletionVerdictTool)
	}
	if err := requireJudgeableResult(ctx, tx, a.TaskID, *verdict); err != nil {
		return err
	}
	// Which collected result meets the criteria is the monitor's judgement,
	// made from everything it read — a review answer included. The platform
	// does not narrow it by what the person picked (2026-12-12); it only
	// refuses a verdict while somebody's request is still unanswered.
	latest, err := currentResultTurn(ctx, tx, a.TaskID, 0)
	if err != nil {
		return err
	}
	receipt, _, found, err := latestRequestTurnOf(ctx, tx, a.TaskID)
	if err != nil {
		return err
	}
	if found && receipt > latest {
		return workFail("conflict", "finish the latest submitted request before judging")
	}
	var criteria sql.NullString
	if err := tx.QueryRowContext(ctx, "SELECT completion_criteria FROM sp_work_tasks WHERE id=?", a.TaskID).Scan(&criteria); err != nil {
		return err
	}
	if !criteria.Valid || criteria.String != verdict.Criteria {
		return workFail("conflict", "completion_criteria must quote this task's completion criteria verbatim — read the task again")
	}
	if err = recordDelivery(ctx, tx, a.TaskID, *verdict); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_completion_verdict(task_id,result_turn_id,criteria,evidence) VALUES (?,?,?,?)
	 ON CONFLICT(task_id) DO UPDATE SET result_turn_id=excluded.result_turn_id,criteria=excluded.criteria,evidence=excluded.evidence`,
		a.TaskID, verdict.ResultTurnID, verdict.Criteria, verdict.Evidence)
	return err
}

// requireCompletionVerdict is the one condition every way into `completed`
// shares: the monitor has recorded a completion verdict, and it quotes the
// criteria the task will carry once this write lands. A verdict is dropped when
// the book says work remains or when its result turn is reopened or returned,
// so a row that is still here is one nothing has taken back.
func requireCompletionVerdict(ctx context.Context, tx *sql.Tx, taskID string, criteria *string) error {
	var quoted string
	err := tx.QueryRowContext(ctx, "SELECT criteria FROM sp_work_completion_verdict WHERE task_id=?", taskID).Scan(&quoted)
	if errors.Is(err, sql.ErrNoRows) {
		return workFail("conflict", "this task has no completion verdict — judge a collected, closed result against the task's completion criteria and record it with "+
			taskCompletionVerdictTool+" before completing it")
	}
	if err != nil {
		return err
	}
	if criteria == nil || *criteria != quoted {
		return workFail("conflict", "the completion verdict quotes criteria this task will not carry — judge the result against the task's criteria as they are and record the verdict again")
	}
	return requireDelivery(ctx, tx, taskID)
}
