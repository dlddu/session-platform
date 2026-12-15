// What a past approval still restricts, preserved without granting anything.
//
// A legacy approval row states some combination of an action, a target, the
// limits put on it, where the statement came from and whether it was later
// narrowed or withdrawn. Those are the facts, and each one is a column.
//
// What this relation deliberately is **not** is a permission. Nothing in the
// platform reads a row here and lets an act through; the only thing a row does
// is keep the past scope, its provenance and its limits legible, so that when
// an act on that task actually needs authority, the official review route is
// opened with the real target in front of a person instead of a permission
// being reconstructed from a record nobody can account for.
//
// The distinction matters because the alternative is worse in both directions.
// Treating "there is an approval key here" as authority invents a permission
// whose term may have ended. Discarding the key loses a restriction somebody
// put there on purpose. Preserving the statement as a restriction does neither,
// and it is what lets a slot convert at all.
//
// Provenance is carried as it was stated, never manufactured: a statement that
// quoted a person's words keeps the quote, one that pointed at the task's own
// description keeps the pointer, and one that stated only limits keeps only
// those. No row here is ever written from a turn this code synthesised, because
// a synthesised consent reads afterwards exactly like a real one.
package main

import (
	"context"
	"database/sql"
)

const workTaskRestrictionDDL = `
CREATE TABLE IF NOT EXISTS sp_work_task_restriction (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT NOT NULL,
	restrictions TEXT NOT NULL,
	source TEXT NOT NULL,
	quoted TEXT,
	describes_task TEXT,
	recorded_at TEXT NOT NULL,
	withdrawn_at TEXT,
	PRIMARY KEY (task_id, seq)
);
`

// workTaskRestriction is one preserved restriction as a reader gets it. The
// field names say what each one is; there is no field for "whatever else was in
// the record", which is the point.
type workTaskRestriction struct {
	Task          string `json:"task_id"`
	Seq           int64  `json:"seq"`
	Action        string `json:"action"`
	Target        string `json:"target"`
	Restrictions  string `json:"restrictions"`
	Source        string `json:"source"`
	Quoted        string `json:"quoted,omitempty"`
	DescribesTask string `json:"describes_task,omitempty"`
	RecordedAt    string `json:"recorded_at"`
	WithdrawnAt   string `json:"withdrawn_at,omitempty"`
}

// readTaskRestrictions answers what is still restricted on one task, oldest
// first. A withdrawn row is returned with its withdrawal rather than hidden:
// "this was allowed and then taken back" and "this was never allowed" are
// different answers, and a reader deciding whether to ask a person needs to
// tell them apart.
func readTaskRestrictions(ctx context.Context, tx *sql.Tx, taskID string) ([]workTaskRestriction, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,action,target,restrictions,source,
		        coalesce(quoted,''),coalesce(describes_task,''),recorded_at,coalesce(withdrawn_at,'')
		   FROM sp_work_task_restriction WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workTaskRestriction
	for rows.Next() {
		var one workTaskRestriction
		if err := rows.Scan(&one.Task, &one.Seq, &one.Action, &one.Target, &one.Restrictions,
			&one.Source, &one.Quoted, &one.DescribesTask, &one.RecordedAt, &one.WithdrawnAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

// carryTaskRestrictions preserves the approval statements this slot carries.
//
// Each shape the live slot actually holds is carried as what it states and
// nothing more: limits alone stay limits, a statement that quoted somebody
// keeps the quote and its source, and one that pointed at the task's own
// description keeps the pointer rather than a copy — the description is the
// task's and stays the task's.
//
// A statement with no action at all states no restriction that can be applied
// to anything, and is left for the preflight to put in front of a person.
func carryTaskRestrictions(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	// Idempotent for the same reason the decision carry is: a slot already
	// carried is left alone rather than doubled.
	var carried int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_task_restriction").Scan(&carried); err != nil {
		return err
	}
	if carried > 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO sp_work_task_restriction
 (task_id,seq,action,target,restrictions,source,quoted,describes_task,recorded_at,withdrawn_at)
SELECT b.task_id, 1,
 json_extract(b.details,'$.approval.scope'),
 coalesce(json_extract(b.details,'$.approval.target'),''),
 CASE json_type(b.details,'$.approval.restrictions')
   WHEN 'array' THEN json_extract(b.details,'$.approval.restrictions')
   WHEN 'text' THEN json_array(json_extract(b.details,'$.approval.restrictions'))
   ELSE json_array() END,
 coalesce(json_extract(b.details,'$.approval.source'),''),
 json_extract(b.details,'$.approval.user_text'),
 CASE WHEN json_extract(b.details,'$.approval.describes_task') IS NOT NULL
        THEN json_extract(b.details,'$.approval.describes_task')
      WHEN json_extract(b.details,'$.approval.description_ref') IS NOT NULL
        THEN b.task_id
      ELSE NULL END,
 strftime('%Y-%m-%dT%H:%M:%SZ','now'),
 json_extract(b.details,'$.approval.withdrawn_at')
 FROM sp_work_task_book b
 JOIN sp_work_tasks k ON k.id=b.task_id
 WHERE json_valid(b.details)
 AND json_type(b.details,'$.approval')='object'
 AND json_extract(b.details,'$.approval.scope') IS NOT NULL`)
	return err
}

// workRestrictionAccountedSQL is the only thing that counts as an official
// record already saying what a legacy approval says.
//
// It is deliberately an equality on every part of the statement — the same
// action, the same target, the same limits, the same source — and not the
// existence of some request on the same task. A person asking for one thing is
// not evidence about a different allowance that happens to sit beside it: the
// action can differ, the target can differ, the limits can be narrower than the
// ones the approval claims, and the statement can have been withdrawn since.
// Any of those makes the official record a different fact, and treating it as
// the same one is how a narrower or revoked permission silently widens.
//
// A carried restriction satisfies this by construction once it exists, which is
// what lets a slot convert: the statement is preserved verbatim as a limit
// rather than promoted to an authority.
const workRestrictionAccountedSQL = `EXISTS(SELECT 1 FROM sp_work_task_restriction r
 WHERE r.task_id=b.task_id
 AND r.action=json_extract(b.details,'$.approval.scope')
 AND r.target=coalesce(json_extract(b.details,'$.approval.target'),'')
 AND r.source=coalesce(json_extract(b.details,'$.approval.source'),'')
 AND coalesce(r.withdrawn_at,'')=coalesce(json_extract(b.details,'$.approval.withdrawn_at'),''))`
