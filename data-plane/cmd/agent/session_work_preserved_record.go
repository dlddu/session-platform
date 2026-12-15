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
	role TEXT NOT NULL DEFAULT '',
	derived_from TEXT NOT NULL DEFAULT '',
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
	// Role is the name the record filed a sentence under — which finding it is,
	// or that it records something deliberately not done, or a suggestion
	// somebody left. A suggestion is not an approval and a past observation is
	// not a present one, so the name travels with the sentence.
	Role       string `json:"role,omitempty"`
	SourcePath string `json:"source_path"`
	RecordedAt string `json:"recorded_at"`
}

// readPreservedRecords answers what was stated about keeping this task's work.
func readPreservedRecords(ctx context.Context, tx *sql.Tx, taskID string) ([]workPreservedRecord, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,state,target,source,basis,coalesce(result_text,''),role,source_path,recorded_at
		   FROM sp_work_preserved_record WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workPreservedRecord
	for rows.Next() {
		var one workPreservedRecord
		if err := rows.Scan(&one.Task, &one.Seq, &one.State, &one.Target, &one.Source,
			&one.Basis, &one.ResultText, &one.Role, &one.SourcePath, &one.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

// workPreservationFactKeys are the record's own facts: what it is about, where
// the statement came from, the grounds at the time, the state it was left in.
var workPreservationFactKeys = []string{"state", "target", "source", "basis"}

// workPreservationSentenceKeys are the keys under which a record filed prose
// that exists nowhere else — a report, a set of findings, the substance of work
// that was called off before it became a turn.
var workPreservationSentenceKeys = []string{
	"full_report", "key_findings", "results", "outcomes", "findings",
	"note",
}

// statedPreservationOf reads the facts one preservation record states, and says
// which keys it could not account for.
//
// A sentence becomes a row of its own, keyed by where it sat and by the name it
// was filed under, so five findings stay five findings with their roles. A key
// this code cannot place is *not* dropped and not copied either: it is returned
// as unaccounted, and the preflight and the apply both refuse the slot naming
// it. Carrying a key-by-key copy would be the generic ledger again; dropping it
// is the silent loss this whole file exists to stop.
func statedPreservationOf(taskID string, preservation any) ([]workPreservedRecord, []string) {
	record, ok := preservation.(map[string]any)
	if !ok {
		return nil, nil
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
	if common.State != "" || common.Target != "" || common.Source != "" || common.Basis != "" {
		stated := common
		stated.SourcePath = "preservation"
		out = append(out, stated)
	}
	sentence := func(path, role, body string) {
		if body == "" {
			return
		}
		stated := common
		stated.ResultText = body
		stated.Role = role
		stated.SourcePath = path
		out = append(out, stated)
	}
	for _, key := range workPreservationSentenceKeys {
		switch stated := record[key].(type) {
		case string:
			sentence("preservation."+key, key, stated)
		case []any:
			for i, item := range stated {
				if body, isText := item.(string); isText {
					sentence(fmt.Sprintf("preservation.%s[%d]", key, i), key, body)
				}
			}
		case map[string]any:
			// A set of findings filed under the name of each one. The names are
			// sorted so the reading is stable, and each keeps its own.
			names := make([]string, 0, len(stated))
			for name := range stated {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				if body, isText := stated[name].(string); isText {
					sentence("preservation."+key+"."+name, name, body)
				}
			}
		}
	}
	// Whatever is left is something this code cannot place. Naming it is the
	// whole point: the owner is told which key, on which task, before anything
	// is converted.
	// Everything that is not one of this record's own facts or a sentence it
	// filed is an observation of the time, and the observation reader places
	// it. Only what *it* cannot place stays unaccounted for.
	_, unaccounted := statedObservationsOf(taskID, preservation, func(field string) bool {
		return containsString(workPreservationFactKeys, field) ||
			containsString(workPreservationSentenceKeys, field)
	})
	sort.Strings(unaccounted)
	sort.SliceStable(out, func(i, j int) bool { return out[i].SourcePath < out[j].SourcePath })
	return out, unaccounted
}

// preservationUnaccountedKeys lists, per task, the preservation keys this slot
// cannot place. It is the preflight's own read and writes nothing.
func preservationUnaccountedKeys(ctx context.Context, db workBookQuerier) (map[string][]string, map[string]bool, error) {
	rows, err := db.QueryContext(ctx, workDutyInputsSQL)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	ready := map[string]bool{}
	for rows.Next() {
		in, err := readPreservationInput(rows)
		if err != nil {
			return nil, nil, err
		}
		id := in.id
		duties, ambiguous := in.obligations()
		if len(ambiguous) > 0 {
			out[id] = ambiguous
		} else if in.historicalField != "" && len(duties) > 0 {
			ready[id] = true
		}
		if _, unaccounted := statedPreservationOf(id, in.record); len(unaccounted) > 0 {
			out[id] = append(out[id], unaccounted...)
		}
	}
	return out, ready, rows.Err()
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
		found, unaccounted := statedPreservationOf(id, decoded["preservation"])
		if len(unaccounted) > 0 {
			rows.Close()
			return fmt.Errorf("%w: task %s states preservation keys this image cannot place (%v)",
				errBookNotReady, id, unaccounted)
		}
		tasks = append(tasks, carriedTask{id: id, found: found})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if err := writePreservedObservations(ctx, tx, replace); err != nil {
		return err
	}
	for _, task := range tasks {
		if replace {
			// Only the rows this code derived, for the reason the restrictions
			// give: an independently recorded preservation fact is not ours.
			if _, err := tx.ExecContext(ctx,
				"DELETE FROM sp_work_preserved_record WHERE task_id=? AND derived_from=?",
				task.id, workDerivedFromBook); err != nil {
				return err
			}
		}
		for i, one := range task.found {
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_preserved_record
 (task_id,seq,state,target,source,basis,result_text,role,source_path,derived_from,recorded_at)
 VALUES (?,?,?,?,?,?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now'))`,
				task.id, i+1, one.State, one.Target, one.Source, one.Basis,
				nullableWorkText(one.ResultText), one.Role, one.SourcePath,
				workDerivedFromBook); err != nil {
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
 WHERE p.task_id=b.task_id)
 OR EXISTS(SELECT 1 FROM sp_work_preserved_observation o WHERE o.task_id=b.task_id)
 OR EXISTS(SELECT 1 FROM sp_work_preserved_obligation d WHERE d.task_id=b.task_id)`

// writePreservedObservations carries the observations beside the record's own
// facts. It replaces only the rows it derived, for the reason every other carry
// does: a row recorded independently is not this code's to remove.
func writePreservedObservations(ctx context.Context, tx *sql.Tx, replace bool) error {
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
		found []workPreservedObservation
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
		found, _ := statedObservationsOf(id, decoded["preservation"], func(field string) bool {
			return containsString(workPreservationFactKeys, field) ||
				containsString(workPreservationSentenceKeys, field)
		})
		tasks = append(tasks, carriedTask{id: id, found: found})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, task := range tasks {
		if replace {
			if _, err := tx.ExecContext(ctx,
				"DELETE FROM sp_work_preserved_observation WHERE task_id=? AND derived_from=?",
				task.id, workDerivedFromBook); err != nil {
				return err
			}
		}
		var next int64
		if err := tx.QueryRowContext(ctx,
			"SELECT coalesce(max(seq),0) FROM sp_work_preserved_observation WHERE task_id=?",
			task.id).Scan(&next); err != nil {
			return err
		}
		for _, one := range task.found {
			next++
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_preserved_observation
 (task_id,seq,category,field,source_path,value_kind,text_value,bool_value,int_value,derived_from,recorded_at)
 VALUES (?,?,?,?,?,?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now'))`,
				task.id, next, one.Category, one.Field, one.SourcePath, one.ValueKind,
				nullableWorkText(one.Text), one.Bool, one.Int, workDerivedFromBook); err != nil {
				return err
			}
		}
	}
	return nil
}
