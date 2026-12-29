// The subject of a review decision, as its own relation.
//
// A review is somebody being asked to decide: about what (target), with what
// latitude (scope), by which route, on which real turn, on what basis — and
// once it is settled, from which status to which, on what evidence. Every one
// of those is a fact about the decision, so every one of them is a column.
//
// They used to be free keys inside the parent's generic bookkeeping, which is
// why "who allowed what, against which target, and was it withdrawn?" could
// only be answered by parsing a blob no writer validated and no reader could
// query. Nothing here copies that blob: a key that is not one of these facts
// does not come across, because a column that means "whatever the last writer
// put there" is the thing being retired.
//
// A row is open exactly while closed_at is NULL. The old record carried an
// `applied` flag beside the same truth, so two writers could disagree about
// whether a question was still open; here they cannot, and the partial unique
// index makes "two open decisions on one task" unrepresentable rather than
// merely refused.
package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const workReviewSubjectCreate = `
CREATE TABLE IF NOT EXISTS sp_work_review_subject (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	turn_id INTEGER NOT NULL,
	target TEXT NOT NULL,
	scope TEXT NOT NULL,
	route TEXT NOT NULL,
	question TEXT NOT NULL,
	basis TEXT NOT NULL,
	opened_at TEXT NOT NULL,
	closed_at TEXT,
	settlement_seq INTEGER,
	PRIMARY KEY (task_id, seq)
);
CREATE TABLE IF NOT EXISTS sp_work_task_settlement (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	from_status TEXT NOT NULL,
	to_status TEXT NOT NULL,
	settled_at TEXT NOT NULL,
	evidence TEXT NOT NULL,
	remaining TEXT,
	accepted INTEGER,
	accepted_turn_id INTEGER,
	accepted_request TEXT,
	PRIMARY KEY (task_id, seq)
);
`

// The index is what makes two open decisions on one task unrepresentable.
const workReviewSubjectDDL = workReviewSubjectCreate + `
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_review_subject_open
	ON sp_work_review_subject(task_id) WHERE closed_at IS NULL;
`

// readOpenReviewSubject answers the open decision on one task in the shape its
// readers already speak, so the question "what is open here?" has one answer
// whether it is asked by a status write, a decision record or the app.
//
// A task with nothing open answers false rather than not_found: having never
// been asked anything is an ordinary state, not a missing record.
func readOpenReviewSubject(ctx context.Context, tx *sql.Tx, taskID string) (map[string]any, bool, error) {
	var turnID int64
	var target, scope, route, question, basis, openedAt string
	err := tx.QueryRowContext(ctx,
		`SELECT turn_id,target,scope,route,question,basis,opened_at
		   FROM sp_work_review_subject WHERE task_id=? AND closed_at IS NULL`, taskID).
		Scan(&turnID, &target, &scope, &route, &question, &basis, &openedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return map[string]any{
		"target": target, "scope": scope, "route": route,
		"question": question, "basis": basis,
		"turn_id": turnID, "opened_at": openedAt, "applied": false,
	}, true, nil
}

// insertReviewSubject records a decision as opened. The seq is this task's own
// next one, so the closed rows stay in the order they happened without a clock
// being trusted to order them.
func insertReviewSubject(ctx context.Context, tx *sql.Tx, taskID string, turnID int64, in *workReviewInput, now time.Time) (map[string]any, error) {
	openedAt := workNow(now)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_review_subject
		   (task_id,seq,turn_id,target,scope,route,question,basis,opened_at)
		 VALUES (?,(SELECT coalesce(max(seq),0)+1 FROM sp_work_review_subject WHERE task_id=?),?,?,?,?,?,?,?)`,
		taskID, taskID, turnID, in.Target, in.Scope, in.Route, in.Question, in.Basis, openedAt); err != nil {
		return nil, err
	}
	return map[string]any{
		"target": in.Target, "scope": in.Scope, "route": in.Route,
		"question": in.Question, "basis": in.Basis,
		"turn_id": turnID, "opened_at": openedAt, "applied": false,
	}, nil
}

// closeReviewSubject settles a task: it records what the settlement was — from
// which status to which, on what evidence, with what the person accepted — and
// links this task's open decision to it, if one was open.
//
// The settlement is its own row because a settlement is its own fact. A
// completion of running work whose review was already resumed settles the task
// without closing any decision, and that is recorded here as exactly what it is
// rather than as a question nobody was asked.
func closeReviewSubject(ctx context.Context, tx *sql.Tx, taskID, fromStatus, to string, outcome *workReviewOutcome, now time.Time, hasOpen bool) (map[string]any, error) {
	settledAt := workNow(now)
	result, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_task_settlement
		   (task_id,seq,from_status,to_status,settled_at,evidence,remaining,accepted,accepted_turn_id,accepted_request)
		 VALUES (?,(SELECT coalesce(max(seq),0)+1 FROM sp_work_task_settlement WHERE task_id=?),?,?,?,?,?,?,?,?)`,
		taskID, taskID, fromStatus, to, settledAt, outcome.Evidence,
		nullableWorkText(outcome.Remaining), outcome.Accepted, outcome.AcceptedTurnID,
		nullableWorkText(outcome.AcceptedRequest))
	if err != nil {
		return nil, err
	}
	seq, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	var settlementSeq int64
	if err := tx.QueryRowContext(ctx,
		"SELECT seq FROM sp_work_task_settlement WHERE task_id=? AND rowid=?", taskID, seq).
		Scan(&settlementSeq); err != nil {
		return nil, err
	}
	entry := map[string]any{
		"closed_at": settledAt, "to_status": to, "from_status": fromStatus,
		"evidence": outcome.Evidence, "applied": true,
	}
	if outcome.Remaining != "" {
		entry["remaining"] = outcome.Remaining
	}
	if outcome.Accepted != nil {
		entry["accepted"] = *outcome.Accepted
	}
	if outcome.AcceptedTurnID != nil {
		entry["accepted_turn_id"] = *outcome.AcceptedTurnID
	}
	if outcome.AcceptedRequest != "" {
		entry["accepted_request"] = outcome.AcceptedRequest
	}
	if !hasOpen {
		entry["review"] = map[string]any{
			"from_status": fromStatus,
			"note":        "no review was open on this task when it was settled",
		}
		return entry, nil
	}
	open, _, err := readOpenReviewSubject(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	open["applied"] = true
	entry["review"] = open
	closed, err := tx.ExecContext(ctx,
		"UPDATE sp_work_review_subject SET closed_at=?,settlement_seq=? WHERE task_id=? AND closed_at IS NULL",
		settledAt, settlementSeq, taskID)
	if err != nil {
		return nil, err
	}
	// The read above and this write are in one transaction, so a zero here is
	// not a race — it is a caller settling a decision that is not open.
	if affected, err := closed.RowsAffected(); err != nil || affected == 0 {
		return nil, errors.Join(err, workFail("conflict", "this task carries no open review to settle"))
	}
	return entry, nil
}

// nullableWorkText keeps "they said nothing" apart from "they said the empty
// string" in the columns where a reader has to tell the two apart.
func nullableWorkText(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
