// A session relation this slot could not attribute, preserved as exactly that.
//
// The retired bookkeeping carried a hand-maintained list of (task, session)
// relations, sometimes with an old cursor pair beside them and sometimes with a
// retention mark. None of those three is an official receipt: a retention mark
// is somebody's note that a session should be kept, an old seq/end_seq is where
// a cursor had got to, and a relation being on a terminal task says nothing
// about whether its result was ever collected.
//
// So a row here states one thing — this relation existed and nothing official
// accounts for it — together with the two marks it carried, each labelled as
// the mark it is. It authorizes nothing. Reading a row is how a lane learns
// that collecting, redispatching or deleting against this session needs real
// evidence it does not have, rather than discovering that only by finding no
// evidence at all.
//
// The pair is the fact, not the session: one session can be tied to more than
// one task, and each task's relation keeps its own provenance and its own
// obligations.
package main

import (
	"context"
	"database/sql"
)

const workSessionHoldDDL = `
CREATE TABLE IF NOT EXISTS sp_work_session_hold (
	task_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	task_status TEXT NOT NULL,
	retained INTEGER NOT NULL,
	had_cursor INTEGER NOT NULL,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, session_id)
);
`

// workSessionHold is one preserved relation as a reader gets it.
//
// Retained and HadCursor are reported as the marks they were, never collapsed
// into a verdict: a caller has to be able to say "this was marked to keep" and
// "a cursor had reached here" without either sentence turning into "its result
// was collected".
type workSessionHold struct {
	Task       string `json:"task_id"`
	Session    string `json:"session_id"`
	TaskStatus string `json:"task_status"`
	Retained   bool   `json:"retained_mark"`
	HadCursor  bool   `json:"had_cursor_mark"`
	RecordedAt string `json:"recorded_at"`
	// Accounted is always false. It is written out so that a reader cannot mistake
	// the row's presence for evidence pointing the other way.
	Accounted bool `json:"accounted_by_official_records"`
}

// readSessionHolds answers the relations held against one task.
func readSessionHolds(ctx context.Context, tx *sql.Tx, taskID string) ([]workSessionHold, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,session_id,task_status,retained,had_cursor,recorded_at
		   FROM sp_work_session_hold WHERE task_id=? ORDER BY session_id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workSessionHold
	for rows.Next() {
		var one workSessionHold
		if err := rows.Scan(&one.Task, &one.Session, &one.TaskStatus,
			&one.Retained, &one.HadCursor, &one.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

// carrySessionHolds preserves the relations no official record repeats.
//
// Only those: a relation the task's own session_id or one of its turns'
// dispatch targets already names is an official fact and is read from there.
// What comes across is what the retired list stated and nothing more — which
// task, which session, the status the task was at, and whether the list carried
// a retention mark or a cursor pair.
func carrySessionHolds(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	var carried int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_session_hold").Scan(&carried); err != nil {
		return err
	}
	if carried > 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx, `
INSERT OR IGNORE INTO sp_work_session_hold
 (task_id,session_id,task_status,retained,had_cursor,recorded_at)
SELECT b.task_id, json_extract(j.value,'$.id'), k.status,
 json_type(b.details,'$.preservation') IS NOT NULL,
 json_extract(j.value,'$.seq') IS NOT NULL OR json_extract(j.value,'$.end_seq') IS NOT NULL,
 strftime('%Y-%m-%dT%H:%M:%SZ','now')
 FROM sp_work_task_book b
 JOIN sp_work_tasks k ON k.id=b.task_id, json_each(b.sessions) j
 WHERE json_valid(b.sessions) AND json_extract(j.value,'$.id') IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM sp_work_tasks t WHERE t.id=b.task_id AND t.session_id=json_extract(j.value,'$.id'))
 AND NOT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
   WHERE t.task_id=b.task_id
   AND a.operation_target IN (json_extract(j.value,'$.id'),'session/'||json_extract(j.value,'$.id')))`)
	return err
}

// workSessionHoldAccountedSQL is what makes a listed relation no longer a
// blocker: this slot has preserved it as a hold. It is the same shape as the
// restriction's own check — the row carrying the fact is what accounts for it,
// and nothing is promoted to evidence on the way.
const workSessionHoldAccountedSQL = `EXISTS(SELECT 1 FROM sp_work_session_hold h
 WHERE h.task_id=b.task_id AND h.session_id=json_extract(j.value,'$.id'))`
