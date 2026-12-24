// Carrying what the retired bookkeeping held about review decisions onto the
// relations that hold them now.
//
// This runs once per slot, inside the caller's own migration transaction. It
// reads the two keys the parent's generic record used — the open decision and
// the settlements before it — and writes the facts each one states into the
// columns that mean those facts. Nothing else comes across: a key that is not a
// decision is not a decision, and the point of the move is that a column means
// one thing.
//
// A row whose details cannot be read at all is skipped rather than guessed at.
// The slot preflight names those rows (session_work_task_book_retire.go), and a
// person decides; this step refuses to invent a decision from bytes nobody can
// parse, because a decision invented here reads afterwards exactly like one
// somebody made.
package main

import (
	"context"
	"database/sql"
)

// carryReviewSubjects moves this slot's review decisions and settlements out of
// the retired record. It tolerates a slot that never had the table: nothing to
// carry is success.
//
// The settlements are carried in the order the record kept them, which is the
// order they happened; each one keeps its link to the decision it closed, so
// "which question did this settle?" still has an answer afterwards.
func carryReviewSubjects(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	// What past approvals still restrict is preserved first, and on its own
	// idempotence: a slot can have carried its decisions already and still be
	// carrying restrictions for the first time.
	if err := carryTaskRestrictions(ctx, tx); err != nil {
		return err
	}
	// And the relations nothing official accounts for, on the same footing: a
	// slot can have carried its decisions already and still be carrying these
	// for the first time.
	if err := carrySessionHolds(ctx, tx); err != nil {
		return err
	}
	if err := carryPreservedRecords(ctx, tx); err != nil {
		return err
	}
	if err := carryPreservedObligations(ctx, tx); err != nil {
		return err
	}
	// Idempotent: a slot already carried is left alone rather than doubled. The
	// whole step is in one transaction, so a crash leaves it un-run, not half.
	var carried int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_review_subject").Scan(&carried); err != nil {
		return err
	}
	if carried > 0 {
		return nil
	}
	if err := carryReviewSettlements(ctx, tx); err != nil {
		return err
	}
	// The open decision, last, so it takes the seq after the settled ones and
	// the order in the table is the order they happened.
	_, err = tx.ExecContext(ctx, `
INSERT INTO sp_work_review_subject (task_id,seq,turn_id,target,scope,route,question,basis,opened_at)
SELECT b.task_id,
 (SELECT coalesce(max(r.seq),0)+1 FROM sp_work_review_subject r WHERE r.task_id=b.task_id),
 coalesce(json_extract(b.details,'$.review.turn_id'),0),
 coalesce(json_extract(b.details,'$.review.target'),''),
 coalesce(json_extract(b.details,'$.review.scope'),''),
 coalesce(json_extract(b.details,'$.review.route'),''),
 coalesce(json_extract(b.details,'$.review.question'),''),
 coalesce(json_extract(b.details,'$.review.basis'),''),
 coalesce(json_extract(b.details,'$.review.opened_at'),'')
 FROM sp_work_task_book b
 JOIN sp_work_tasks k ON k.id=b.task_id
 WHERE json_valid(b.details)
 AND json_type(b.details,'$.review')='object'
 AND coalesce(json_extract(b.details,'$.review.applied'),0) IN (0,'false')`)
	return err
}

// carryReviewSettlements moves the settled entries. Each entry states where the
// task went and what it was settled on; the decision it closed, if the entry
// names one, is written beside it and linked.
func carryReviewSettlements(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `
SELECT b.task_id, j.key+1,
 coalesce(json_extract(j.value,'$.from_status'),''),
 coalesce(json_extract(j.value,'$.to_status'),''),
 coalesce(json_extract(j.value,'$.closed_at'),''),
 coalesce(json_extract(j.value,'$.evidence'),''),
 json_extract(j.value,'$.remaining'),
 json_extract(j.value,'$.accepted'),
 json_extract(j.value,'$.accepted_turn_id'),
 json_extract(j.value,'$.accepted_request'),
 json_type(j.value,'$.review.target'),
 coalesce(json_extract(j.value,'$.review.turn_id'),0),
 coalesce(json_extract(j.value,'$.review.target'),''),
 coalesce(json_extract(j.value,'$.review.scope'),''),
 coalesce(json_extract(j.value,'$.review.route'),''),
 coalesce(json_extract(j.value,'$.review.question'),''),
 coalesce(json_extract(j.value,'$.review.basis'),''),
 coalesce(json_extract(j.value,'$.review.opened_at'),'')
 FROM sp_work_task_book b
 JOIN sp_work_tasks k ON k.id=b.task_id, json_each(b.details,'$.review_history') j
 WHERE json_valid(b.details) AND json_type(b.details,'$.review_history')='array'
 ORDER BY b.task_id, j.key`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type settlement struct {
		task, from, to, at, evidence                    string
		seq                                             int64
		remaining, accepted, acceptedTurn, acceptedReq  any
		decided                                         any
		turnID                                          int64
		target, scope, route, question, basis, openedAt string
	}
	var carried []settlement
	for rows.Next() {
		var one settlement
		if err := rows.Scan(&one.task, &one.seq, &one.from, &one.to, &one.at, &one.evidence,
			&one.remaining, &one.accepted, &one.acceptedTurn, &one.acceptedReq,
			&one.decided, &one.turnID, &one.target, &one.scope, &one.route,
			&one.question, &one.basis, &one.openedAt); err != nil {
			return err
		}
		carried = append(carried, one)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, one := range carried {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_task_settlement
 (task_id,seq,from_status,to_status,settled_at,evidence,remaining,accepted,accepted_turn_id,accepted_request)
 VALUES (?,?,?,?,?,?,?,?,?,?)`,
			one.task, one.seq, one.from, one.to, one.at, one.evidence,
			one.remaining, one.accepted, one.acceptedTurn, one.acceptedReq); err != nil {
			return err
		}
		if one.decided == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_review_subject
 (task_id,seq,turn_id,target,scope,route,question,basis,opened_at,closed_at,settlement_seq)
 VALUES (?,(SELECT coalesce(max(seq),0)+1 FROM sp_work_review_subject WHERE task_id=?),?,?,?,?,?,?,?,?,?)`,
			one.task, one.task, one.turnID, one.target, one.scope, one.route,
			one.question, one.basis, one.openedAt, one.at, one.seq); err != nil {
			return err
		}
	}
	return nil
}
