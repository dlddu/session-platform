// What a preservation record states, preserved as its own facts.
//
// A preservation record says why something was kept: what it is about, where
// the statement came from, the grounds at the time, the state it was left in —
// and sometimes the substance of a result that exists nowhere else, because the
// work was called off before it became a turn.
//
// None of that was carried. Worse, a record counted as accounted for whenever
// its task happened to have *any* dispatch target, which says nothing about the
// record's own target, source or grounds and nothing whatever about a result
// text. So the official preflight answered ready, the apply dropped the table,
// and the only copy of those sentences went with it.
//
// Each stated fact is a row with named columns, and a result text is one row of
// its own keyed by where it sat in the record. Nothing here is a permission and
// nothing is an official receipt: a row says "this was stated then", which is
// what a person needs in order to decide anything about it now.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
)

const workPreservedRecordDDL = `
CREATE TABLE IF NOT EXISTS sp_work_preserved_record (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	state TEXT NOT NULL,
	target TEXT NOT NULL,
	source TEXT NOT NULL,
	basis TEXT NOT NULL,
	result_text TEXT,
	source_path TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);
`

// workPreservedRecord is one stated preservation fact as a reader gets it.
type workPreservedRecord struct {
	Task       string `json:"task_id"`
	Seq        int64  `json:"seq"`
	State      string `json:"state,omitempty"`
	Target     string `json:"target,omitempty"`
	Source     string `json:"source,omitempty"`
	Basis      string `json:"basis,omitempty"`
	ResultText string `json:"result_text,omitempty"`
	SourcePath string `json:"source_path"`
	RecordedAt string `json:"recorded_at"`
}

// readPreservedRecords answers what was stated about keeping this task's work.
func readPreservedRecords(ctx context.Context, tx *sql.Tx, taskID string) ([]workPreservedRecord, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,state,target,source,basis,coalesce(result_text,''),source_path,recorded_at
		   FROM sp_work_preserved_record WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workPreservedRecord
	for rows.Next() {
		var one workPreservedRecord
		if err := rows.Scan(&one.Task, &one.Seq, &one.State, &one.Target, &one.Source,
			&one.Basis, &one.ResultText, &one.SourcePath, &one.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

// statedPreservationOf reads the facts one preservation record states. A result
// text becomes a row of its own, keyed by where it sat, so five sentences stay
// five sentences in the order they were written.
func statedPreservationOf(taskID string, preservation any) []workPreservedRecord {
	record, ok := preservation.(map[string]any)
	if !ok {
		return nil
	}
	text := func(key string) string {
		value, _ := record[key].(string)
		return value
	}
	common := workPreservedRecord{
		Task: taskID, State: text("state"), Target: text("target"),
		Source: text("source"), Basis: text("basis"),
	}
	var out []workPreservedRecord
	// The record itself, whenever it states anything at all beyond its results.
	if common.State != "" || common.Target != "" || common.Source != "" || common.Basis != "" {
		stated := common
		stated.SourcePath = "preservation"
		out = append(out, stated)
	}
	for _, key := range []string{"results", "outcomes", "findings"} {
		listed, isList := record[key].([]any)
		if !isList {
			if single, isText := record[key].(string); isText && single != "" {
				stated := common
				stated.ResultText = single
				stated.SourcePath = "preservation." + key
				out = append(out, stated)
			}
			continue
		}
		for i, item := range listed {
			sentence, isText := item.(string)
			if !isText || sentence == "" {
				continue
			}
			stated := common
			stated.ResultText = sentence
			stated.SourcePath = fmt.Sprintf("preservation.%s[%d]", key, i)
			out = append(out, stated)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].SourcePath < out[j].SourcePath })
	return out
}

// carryPreservedRecords preserves what the records state. Idempotent, like the
// other carries: a slot already carried is left alone.
func carryPreservedRecords(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	var carried int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_preserved_record").Scan(&carried); err != nil {
		return err
	}
	if carried > 0 {
		return nil
	}
	return writePreservedRecords(ctx, tx, false)
}

// reconcilePreservedRecords re-derives from the record this run verified, for
// the reason the restrictions do: an earlier carry is not evidence about a
// newer original.
func reconcilePreservedRecords(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	return writePreservedRecords(ctx, tx, true)
}

func writePreservedRecords(ctx context.Context, tx *sql.Tx, replace bool) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT b.task_id, b.details FROM sp_work_task_book b
		   JOIN sp_work_tasks k ON k.id=b.task_id
		  WHERE json_valid(b.details) AND json_type(b.details,'$.preservation') IS NOT NULL
		  ORDER BY b.task_id`)
	if err != nil {
		return err
	}
	type carriedTask struct {
		id    string
		found []workPreservedRecord
	}
	var tasks []carriedTask
	for rows.Next() {
		var id, details string
		if err := rows.Scan(&id, &details); err != nil {
			rows.Close()
			return err
		}
		var decoded map[string]any
		if err := json.Unmarshal([]byte(details), &decoded); err != nil {
			continue
		}
		tasks = append(tasks, carriedTask{id: id, found: statedPreservationOf(id, decoded["preservation"])})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, task := range tasks {
		if replace {
			if _, err := tx.ExecContext(ctx,
				"DELETE FROM sp_work_preserved_record WHERE task_id=?", task.id); err != nil {
				return err
			}
		}
		for i, one := range task.found {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_preserved_record
 (task_id,seq,state,target,source,basis,result_text,source_path,recorded_at)
 VALUES (?,?,?,?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now'))`,
				task.id, i+1, one.State, one.Target, one.Source, one.Basis,
				nullableWorkText(one.ResultText), one.SourcePath); err != nil {
				return err
			}
		}
	}
	return nil
}

// workPreservationAccountedSQL is what accounts for a preservation record: its
// statements were carried.
//
// It is emphatically *not* "this task has a dispatch target somewhere". That
// was the earlier rule, and it let a record whose target, source, grounds and
// result sentences existed only here pass the preflight as ready — after which
// the apply dropped the table and took them with it.
const workPreservationAccountedSQL = `EXISTS(SELECT 1 FROM sp_work_preserved_record p
 WHERE p.task_id=b.task_id)`
