// What a person decided on a task, read back from the records the request
// route wrote: their latest stored request, the choice it carried, and what
// the open review was about.
//
// This file used to also hold the transition-event table (AC-N15): a named
// event per status move, the evidence each one needed, an intent row the
// database demanded before any status changed, and two triggers that aborted
// a move without one. That whole layer is gone. A status is again what a
// writer writes under version CAS, checked only for being a word in the
// domain; which moves to make is the monitor's convention. The guards that
// predate it stay where they live — a task leaves `review` only through the
// person's stored request (AC-N7·N13), and a finished task takes no requests
// and is not asked about again (AC-N7·N13 보완).
package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// workStatusCancelled is the terminal status #274 added: the work was called
// off.
const workStatusCancelled = "cancelled"

// openReviewTarget is what the open review on this task is about, so a decision
// is recorded against the thing it decided. Best-effort on purpose: a task with
// no readable review record still gets its decision stored, because *which*
// choice they took is the fact that matters and the target is context for a
// reader. Nothing downstream treats an empty target as permission.
func openReviewTarget(ctx context.Context, tx *sql.Tx, taskID string) any {
	details, err := readReviewDetails(ctx, tx, taskID)
	if err != nil {
		return nil
	}
	open, has := openReviewOf(details)
	if !has {
		return nil
	}
	target, _ := open["target"].(string)
	if strings.TrimSpace(target) == "" {
		return nil
	}
	return target
}

// latestRequestTurnOf is the person's most recent submitted request on this
// task: the turn the request route stored, identified by its origin rather than
// by its shape. "Most recent" is the point — an acceptance has to be read from
// what they said *last*, or a writer could keep pointing at an older message
// after they changed their mind.
func latestRequestTurnOf(ctx context.Context, tx *sql.Tx, taskID string) (int64, string, bool, error) {
	var id int64
	var author string
	err := tx.QueryRowContext(ctx,
		`SELECT t.id, o.author FROM sp_work_turns t
		   JOIN sp_work_turn_origin o ON o.turn_id = t.id
		  WHERE t.task_id=? AND o.origin IN (?,?)
		  ORDER BY t.id DESC LIMIT 1`,
		taskID, workTurnOriginAppRequest, workTurnOriginUserRequest).Scan(&id, &author)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, err
	}
	return id, author, true, nil
}

// workRequestDecision is what the person decided, as it was recorded in the
// transaction that stored their request.
type workRequestDecision struct {
	ChoiceTurnID int64
	ChoiceIndex  int
	Action       string
	Target       string
}

// decisionOfTurn reads one request turn's decision. Absent is the ordinary
// case and not an error: free text has no decision, and neither does a choice
// offered without an action. Both of those are requests to act on rather than
// results to finish on, which is why the caller refuses instead of guessing.
func decisionOfTurn(ctx context.Context, tx *sql.Tx, turnID int64) (workRequestDecision, bool, error) {
	var decision workRequestDecision
	var target sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT choice_turn_id,choice_index,action,target
		   FROM sp_work_request_decision WHERE turn_id=?`, turnID).
		Scan(&decision.ChoiceTurnID, &decision.ChoiceIndex, &decision.Action, &target)
	if errors.Is(err, sql.ErrNoRows) {
		return workRequestDecision{}, false, nil
	}
	if err != nil {
		return workRequestDecision{}, false, err
	}
	decision.Target = target.String
	return decision, true, nil
}
