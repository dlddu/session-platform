// What one slot still carries in the retired parent bookkeeping, read before
// anything is converted.
//
// This is a read. It opens no transaction that writes, and it is the only thing
// in this file that runs on its own: converting a slot is a separate step the
// owner takes after reading this and after that slot has a verified copy
// (session_work_round_maintenance.go holds the same shape for the roster).
//
// The point is not a summary. It is to name, row by row, the facts that would
// lose their last home if the table went: a session relation that no official
// record repeats, and the skill-owned keys that this platform never reads and
// therefore cannot responsibly re-home on its own. A slot with any of those
// does not convert until a person has decided what happens to them.
package main

import (
	"context"
	"database/sql"
	"sort"
)

// workBookBlocker is one reason a slot is not ready, with enough of the row to
// act on. Value carries no record content — a key name or an id, never a
// person's words — because a preflight is evidence about shape, not a second
// copy of the work.
type workBookBlocker struct {
	Kind string `json:"kind"`
	Task string `json:"task_id,omitempty"`
	// Value is the key name or the session id — the identifier, never a
	// person's words.
	Value string `json:"value,omitempty"`
	// Grounds says what was looked for and not found, and Question is what the
	// owner has to answer before this row can move. A blocker without those two
	// is a number on a dashboard; with them it is a thing somebody can close.
	Grounds  string `json:"grounds,omitempty"`
	Question string `json:"question,omitempty"`
}

// Blocker kinds. Each one names a fact whose last home is the retired table.
const (
	// workBookBlockerSession is a (task, session) relation that neither the
	// task's own session_id nor any dispatch target on its turns repeats. The
	// reclaim check reads those two now, so this relation would simply vanish.
	workBookBlockerSession = "session_relation_not_in_official_records"
	// workBookBlockerApproval is a key the skill writes and this platform never
	// reads. It cannot be re-homed without knowing its consumer and field, so
	// it blocks rather than being dropped or copied somewhere generic.
	workBookBlockerApproval = "skill_owned_key"
	// workBookBlockerUnplaceable is a preservation key this image cannot place.
	// It is named rather than dropped: the whole failure this guards against is
	// a record whose other keys carried, which made the task look accounted for
	// while the rest of it went.
	workBookBlockerUnplaceable = "preservation_key_not_placed"
	// workBookBlockerUnparseable is details that is not JSON at all. Nothing can
	// classify it, so a person looks.
	workBookBlockerUnparseable = "details_not_json"
)

// workBookUnaccountedKeys are the keys whose business meaning belongs to the
// skill, each paired with the official evidence that would account for it and
// the question the owner answers when that evidence is not there.
//
// The presence of the key is not the problem and never was. An approval whose
// request is on the task as a real turn can be read from that turn and the
// decision recorded against it; what cannot be read is an approval on a task
// where nobody ever asked for anything, because there is no act, no asker and
// no target to recover — and a permission recovered from nothing is a new
// permission, which is the one thing a conversion must not create.
//
// Likewise a preservation duty on a task with a session relation the official
// records repeat can be read from that relation. One with no official relation
// at all states a duty about a target this slot cannot name.
var workBookUnaccountedKeys = []struct {
	Key, Accounted, Grounds, Question string
}{
	{
		Key:       "approval",
		Accounted: workRestrictionAccountedSQL,
		Grounds:   "this task carries an approval that states no action at all, so there is nothing to preserve as a limit and nothing to compare against an official record",
		Question:  "what was this allowing, against which target, and is any part of it still required? Nothing is granted either way — an answer here only decides what stays recorded as a restriction.",
	},
	{
		Key:       "preservation",
		Accounted: workPreservationAccountedSQL,
		Grounds:   "this task states a preservation duty whose facts have not been carried yet; the conversion carries them in its own transaction and re-checks before it drops anything",
		Question:  "what is being preserved, on whose decision, and on what grounds? A preservation record permits no deletion either way — an answer only decides what stays on record.",
	},
}

// workBookPreflight reports what one slot still carries. A slot with no
// blockers and no rows is ready; a slot with blockers is not, and the blockers
// say why one row at a time.
//
// It tolerates a slot that never had the table: nothing to carry is the ready
// answer, not an error.
// workBookPreflightTx is the same read inside a caller's transaction, for the
// conversion's own last check: the apply has to ask on the state it is about to
// commit, not on the state before it started carrying.
func workBookPreflightTx(ctx context.Context, tx *sql.Tx) (map[string]any, error) {
	return workBookPreflightOn(ctx, tx, true)
}

func workBookPreflight(ctx context.Context, db *sql.DB) (map[string]any, error) {
	return workBookPreflightOn(ctx, db, false)
}

// workBookQuerier is a handle or a transaction: the preflight reads the same
// way on either.
type workBookQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func workBookPreflightOn(ctx context.Context, db workBookQuerier, requireCarry bool) (map[string]any, error) {
	out := map[string]any{"table": "sp_work_task_book", "blockers": []workBookBlocker{}}
	present, err := workBookTableExists(ctx, db)
	if err != nil {
		return nil, err
	}
	out["present"] = present
	if !present {
		out["rows"] = int64(0)
		out["ready"] = true
		return out, nil
	}
	var rows int64
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_task_book").Scan(&rows); err != nil {
		return nil, err
	}
	out["rows"] = rows

	blockers := []workBookBlocker{}

	// (1) details that cannot be read at all.
	bad, err := workBookScanOne(ctx, db,
		"SELECT task_id FROM sp_work_task_book WHERE NOT json_valid(details)")
	if err != nil {
		return nil, err
	}
	for _, task := range bad {
		blockers = append(blockers, workBookBlocker{Kind: workBookBlockerUnparseable, Task: task})
	}

	// (2) session relations no official record repeats. json_each over a row
	// whose details is unreadable is skipped by the json_valid guard above, so
	// this walks only rows that can be read.
	orphans, err := workBookScanTwo(ctx, db, `SELECT b.task_id, json_extract(j.value,'$.id')
 FROM sp_work_task_book b, json_each(b.sessions) j
 WHERE json_valid(b.sessions) AND json_extract(j.value,'$.id') IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM sp_work_tasks k WHERE k.id=b.task_id AND k.session_id=json_extract(j.value,'$.id'))
 AND NOT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
   WHERE t.task_id=b.task_id AND a.operation_target IN (json_extract(j.value,'$.id'),'session/'||json_extract(j.value,'$.id')))
 AND NOT `+workSessionHoldAccountedSQL)
	if err != nil {
		return nil, err
	}
	for _, pair := range orphans {
		blockers = append(blockers, workBookBlocker{Kind: workBookBlockerSession, Task: pair[0], Value: pair[1]})
	}

	unplaceable, recoverable, err := preservationUnaccountedKeys(ctx, db)
	if err != nil {
		return nil, err
	}
	// (3) keys whose meaning is the skill's, and only where the official
	// records cannot account for them. The key name is reported, never its
	// value.
	for _, carried := range workBookUnaccountedKeys {
		held, err := workBookScanOne(ctx, db,
			`SELECT b.task_id FROM sp_work_task_book b
 WHERE json_valid(b.details) AND json_type(b.details,'$.'||?) IS NOT NULL
 AND NOT (`+carried.Accounted+`)`, carried.Key)
		if err != nil {
			return nil, err
		}
		for _, task := range held {
			if carried.Key == "preservation" && !requireCarry && recoverable[task] {
				continue
			}
			blockers = append(blockers, workBookBlocker{
				Kind: workBookBlockerApproval, Task: task, Value: carried.Key,
				Grounds: carried.Grounds, Question: carried.Question,
			})
		}
	}

	// (4) preservation keys nothing can place, one row and one key at a time.
	for task, keys := range unplaceable {
		for _, key := range keys {
			blockers = append(blockers, workBookBlocker{
				Kind: workBookBlockerUnplaceable, Task: task, Value: key,
				Grounds: "this preservation record states a key this image cannot place, so carrying the rest of " +
					"the record would leave it behind while the task read as accounted for",
				Question: "what does this key record, and is it an obligation, an observation of the time, or a " +
					"result that exists nowhere else? Nothing is granted either way.",
			})
		}
	}

	sort.Slice(blockers, func(i, j int) bool {
		if blockers[i].Kind != blockers[j].Kind {
			return blockers[i].Kind < blockers[j].Kind
		}
		if blockers[i].Task != blockers[j].Task {
			return blockers[i].Task < blockers[j].Task
		}
		return blockers[i].Value < blockers[j].Value
	})
	counts := map[string]int{}
	for _, b := range blockers {
		counts[b.Kind]++
	}
	out["blockers"] = blockers
	out["blocker_counts"] = counts
	out["ready"] = len(blockers) == 0
	return out, nil
}

// workBookTableExists is the table check on a handle rather than inside a
// caller's transaction, because the preflight is its own read.
func workBookTableExists(ctx context.Context, db workBookQuerier) (bool, error) {
	var n int
	if err := db.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name='sp_work_task_book'").Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func workBookScanOne(ctx context.Context, db workBookQuerier, query string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func workBookScanTwo(ctx context.Context, db workBookQuerier, query string, args ...any) ([][2]string, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		out = append(out, [2]string{a, b})
	}
	return out, rows.Err()
}
