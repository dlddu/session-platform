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
	"encoding/json"
	"sort"
	"strings"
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
	source_path TEXT NOT NULL DEFAULT '',
	applies_to TEXT NOT NULL DEFAULT '',
	explicit_denial INTEGER NOT NULL DEFAULT 0,
	statement_kind TEXT NOT NULL DEFAULT 'limit',
	qualifiers TEXT NOT NULL DEFAULT '{}',
	derived_from TEXT NOT NULL DEFAULT '',
	superseded INTEGER NOT NULL DEFAULT 0,
	standing TEXT NOT NULL DEFAULT 'current',
	supersedes TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (task_id, seq)
);
`

// workTaskRestrictionColumns are the columns a slot created before them does
// not have. CREATE TABLE IF NOT EXISTS leaves an existing table exactly as it
// is, so a slot that already carried restrictions keeps its old shape and the
// ordinary read fails on the first missing name — which is a converted slot
// answering nothing at all, not a degraded answer.
var workTaskRestrictionColumns = []struct{ Name, Type string }{
	{"source_path", "TEXT NOT NULL DEFAULT ''"},
	{"applies_to", "TEXT NOT NULL DEFAULT ''"},
	{"explicit_denial", "INTEGER NOT NULL DEFAULT 0"},
	{"statement_kind", "TEXT NOT NULL DEFAULT 'limit'"},
	{"qualifiers", "TEXT NOT NULL DEFAULT '{}'"},
	{"derived_from", "TEXT NOT NULL DEFAULT ''"},
	{"superseded", "INTEGER NOT NULL DEFAULT 0"},
	{"standing", "TEXT NOT NULL DEFAULT 'current'"},
	{"supersedes", "TEXT NOT NULL DEFAULT ''"},
}

// What a statement says. A record states two different things and they must not
// read as one: what was allowed, and what that allowance was bounded by.
// Collapsing them is how a list of gates somebody was permitted turns into a
// list of prohibitions, or the reverse.
const (
	workStatementLimit = "limit"
	workStatementScope = "scope"
)

// workDerivedFromBook marks a row this code produced by reading the retired
// record. It is the only kind of row a re-derivation may replace.
//
// A restriction can also have been recorded independently — its own action, its
// own target, its own source, and nothing in the retired record that describes
// it. Deleting every row of a task and rebuilding from the record destroyed
// exactly those, while the carried sentences made the conversion look complete.
// So a replacement now reaches only what it can prove it wrote.
const workDerivedFromBook = "legacy_book"

// How a row stands for ordinary judgement.
const (
	workStandingCurrent = "current"
	// workStandingPast is a row the old image left without provenance, which
	// the verified record no longer bears out. It is not deleted — the text and
	// the grounds somebody recorded are kept — but it is not an allowance or a
	// prohibition anybody may act on today.
	workStandingSuperseded = "past"
	workStandingPast       = "past_source_undetermined"
)

// There is deliberately no backfill by path. An earlier revision marked every
// row whose source path began `approval.` — or was empty — as this code's own,
// and then the re-derivation deleted on the strength of that mark. But a path
// prefix is not provenance: a restriction recorded independently may legitimately
// sit at `approval.<action>.limits`, and on a real slot every row shares that
// prefix. A name, a prefix, an empty path or a matching sentence cannot say who
// wrote a row.
//
// What can say it is the generator itself. A row counts as this code's only if
// the reader, run on the record as it stands, produces a statement identical to
// it on every fact that identifies one — path, action, target, source, the
// sentences and the withdrawal. That is adoption by proof rather than by guess,
// and it happens in the carry (workRestrictionIdentity).

// addWorkRestrictionColumns gives an existing table the columns the current
// read asks for. It runs ahead of workSchemaLive for the reason the receipt
// columns do: the statement that builds the table leaves one already there
// untouched, so the columns have to be added by name.
func addWorkRestrictionColumns(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_restriction")
	if err != nil || !present {
		return err
	}
	for _, column := range workTaskRestrictionColumns {
		var has int
		if err := tx.QueryRowContext(ctx,
			"SELECT count(*) FROM pragma_table_info('sp_work_task_restriction') WHERE name=?",
			column.Name).Scan(&has); err != nil {
			return err
		}
		if has != 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"ALTER TABLE sp_work_task_restriction ADD COLUMN "+column.Name+" "+column.Type); err != nil {
			return err
		}
	}
	return nil
}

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
	// SourcePath is where in the retired record this statement was written, so a
	// reader can tell `approval.merge.restrictions` from `approval.restrictions`
	// — they are different claims about different things.
	SourcePath string `json:"source_path"`
	// AppliesTo is the qualifier the path carried: the scope a nested exclusion
	// was written under, or `current` where the record said the limits were the
	// ones in force then. It is reported rather than resolved, because "the
	// limits as of then" is not the same claim as "the limits now".
	AppliesTo string `json:"applies_to,omitempty"`
	// ExplicitDenial is a statement that said false rather than listing limits.
	// Absent and false are different: an absent key produces no row at all, and
	// a false one produces a row saying it was refused.
	ExplicitDenial bool `json:"explicit_denial"`
	// StatementKind tells an allowance from a bound on one. Neither is a
	// permission here — a row still grants nothing — but a reader deciding
	// whether to ask a person has to know which of the two it is looking at.
	StatementKind string `json:"statement_kind"`
	// Qualifiers is what the statement was narrowed by, kept with its own
	// shape: the repository, the heads, the gates each repository needs, how
	// many targets were allowed, which head was reviewed and which was ruled
	// invalid. Reducing these to one string is how a gate on another
	// repository, or a different pull request on the same one, quietly became
	// the same claim.
	Qualifiers string `json:"qualifiers,omitempty"`
	// Superseded marks a boundary that applied before a correction. It is
	// history: a reader must not treat it as present authority, and the field
	// exists so that "this was once allowed" cannot be mistaken for "this is
	// allowed". Supersedes names what it was replaced by, where the record says.
	Superseded bool   `json:"superseded,omitempty"`
	Supersedes string `json:"supersedes,omitempty"`
	// Standing says whether a row may be used in ordinary judgement.
	//
	// `current` is a statement the verified record still makes. `past` is a row
	// whose provenance the old image never recorded and which the record no
	// longer bears out — its text and known grounds are kept, it reads as a
	// past observation of undetermined source, and it is excluded from
	// approval, present-prohibition and release decisions. It is still checked
	// against the original decision immediately before the one action it
	// touches, and it holds nothing else.
	Standing string `json:"standing"`
}

// readTaskRestrictions answers what is still restricted on one task, oldest
// first. A withdrawn row is returned with its withdrawal rather than hidden:
// "this was allowed and then taken back" and "this was never allowed" are
// different answers, and a reader deciding whether to ask a person needs to
// tell them apart.
func readTaskRestrictions(ctx context.Context, tx *sql.Tx, taskID string) ([]workTaskRestriction, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT task_id,seq,action,target,restrictions,source,
		        coalesce(quoted,''),coalesce(describes_task,''),recorded_at,coalesce(withdrawn_at,''),
		        source_path,applies_to,explicit_denial,statement_kind,qualifiers,superseded,supersedes,standing
		   FROM sp_work_task_restriction WHERE task_id=? ORDER BY seq`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workTaskRestriction
	for rows.Next() {
		var one workTaskRestriction
		if err := rows.Scan(&one.Task, &one.Seq, &one.Action, &one.Target, &one.Restrictions,
			&one.Source, &one.Quoted, &one.DescribesTask, &one.RecordedAt, &one.WithdrawnAt,
			&one.SourcePath, &one.AppliesTo, &one.ExplicitDenial, &one.StatementKind, &one.Qualifiers,
			&one.Superseded, &one.Supersedes, &one.Standing); err != nil {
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
	return writeTaskRestrictions(ctx, tx, false)
}

// reconcileTaskRestrictions re-derives this slot's restrictions from the record
// as it stands now, replacing what an earlier pass carried.
//
// The conversion needs this and the migration must not do it. A slot is carried
// once when it is opened, from whatever the record held then; if the record is
// edited afterwards and the owner takes a fresh copy, the apply has to preserve
// the limits of the original it actually verified — the earlier carry is not
// evidence about the newer one. Skipping because "something was carried" is how
// an apply reports success while answering the older note.
//
// Only tasks the record still carries are touched. A task whose legacy original
// is gone keeps the rows it has: there is nothing left to re-derive from, and
// inventing a fact for it would be worse than an old one.
func reconcileTaskRestrictions(ctx context.Context, tx *sql.Tx) error {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	if err != nil || !present {
		return err
	}
	return writeTaskRestrictions(ctx, tx, true)
}

func writeTaskRestrictions(ctx context.Context, tx *sql.Tx, replace bool) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT b.task_id, b.details FROM sp_work_task_book b
		   JOIN sp_work_tasks k ON k.id=b.task_id
		  WHERE json_valid(b.details) AND json_type(b.details,'$.approval') IS NOT NULL
		  ORDER BY b.task_id`)
	if err != nil {
		return err
	}
	type carriedTask struct {
		id       string
		approval map[string]any
		found    []workTaskRestriction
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
		approval, _ := decoded["approval"].(map[string]any)
		tasks = append(tasks, carriedTask{id: id, approval: approval,
			found: statedRestrictionsOf(id, decoded["approval"])})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, task := range tasks {
		// What this code can prove it wrote: the rows already marked as its
		// own. Those are the only ones a re-derivation may remove.
		if replace {
			if _, err := tx.ExecContext(ctx,
				"DELETE FROM sp_work_task_restriction WHERE task_id=? AND derived_from=?",
				task.id, workDerivedFromBook); err != nil {
				return err
			}
		}
		// Rows of unknown provenance are never deleted and never overwritten.
		// One is *adopted* only when the reader reproduces it exactly from the
		// record as it stands — then it is demonstrably what this code would
		// have written, and keeping a second copy beside it would be the
		// duplicate the conversion is accused of.
		type candidate struct {
			seq int64
			row workTaskRestriction
		}
		existing := map[string][]candidate{}
		rows, err := tx.QueryContext(ctx,
			`SELECT seq,source_path,action,applies_to,target,source,restrictions,
			        coalesce(withdrawn_at,''),statement_kind,
			        coalesce(quoted,''),coalesce(describes_task,''),explicit_denial,qualifiers
			   FROM sp_work_task_restriction WHERE task_id=? AND derived_from='' ORDER BY seq`, task.id)
		if err != nil {
			return err
		}
		for rows.Next() {
			var seq int64
			var one workTaskRestriction
			if err := rows.Scan(&seq, &one.SourcePath, &one.Action, &one.AppliesTo,
				&one.Target, &one.Source, &one.Restrictions, &one.WithdrawnAt,
				&one.StatementKind, &one.Quoted, &one.DescribesTask,
				&one.ExplicitDenial, &one.Qualifiers); err != nil {
				rows.Close()
				return err
			}
			key := workRestrictionIdentity(one)
			existing[key] = append(existing[key], candidate{seq: seq, row: one})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		var next int64
		if err := tx.QueryRowContext(ctx,
			"SELECT coalesce(max(seq),0) FROM sp_work_task_restriction WHERE task_id=?",
			task.id).Scan(&next); err != nil {
			return err
		}
		// Rows this code cannot prove it wrote, which the record either speaks
		// for and disagrees with, or cannot attribute at all, stop counting as
		// current. Their text and grounds stay exactly as they are.
		adopt := map[string]candidate{}
		for _, fresh := range task.found {
			key := workRestrictionIdentity(fresh)
			for _, old := range existing[key] {
				if len(existing[key]) > 1 && !corroboratedRestriction(old.row, fresh) {
					continue
				}
				if complete, ok := workRestrictionCompletion(old.row, fresh); ok {
					adopt[key] = candidate{seq: old.seq, row: complete}
					break
				}
			}
		}
		for key, matches := range existing {
			for _, match := range matches {
				if chosen, ok := adopt[key]; ok && chosen.seq == match.seq {
					continue
				}
				standing := previousRestrictionStanding(task.id, match.row, task.approval, len(matches) > 1)
				if standing == "" {
					continue
				}
				if _, err := tx.ExecContext(ctx,
					"UPDATE sp_work_task_restriction SET standing=? WHERE task_id=? AND seq=?",
					standing, task.id, match.seq); err != nil {
					return err
				}
			}
		}
		for _, one := range task.found {
			if match, ok := adopt[workRestrictionIdentity(one)]; ok {
				completion := match.row
				// The same statement, recorded by an image that had no
				// column for part of it. Completing it fills only what was
				// blank and never overwrites a value somebody stated.
				if _, err := tx.ExecContext(ctx,
					`UPDATE sp_work_task_restriction
						    SET derived_from=?,quoted=?,describes_task=?,explicit_denial=?,qualifiers=?,
						        standing='current'
						  WHERE task_id=? AND seq=?`,
					workDerivedFromBook, nullableWorkText(completion.Quoted),
					nullableWorkText(completion.DescribesTask), completion.ExplicitDenial,
					workRestrictionQualifiers(completion.Qualifiers), task.id, match.seq); err != nil {
					return err
				}
				continue
			}
			next++
			if _, err := tx.ExecContext(ctx, `INSERT INTO sp_work_task_restriction
 (task_id,seq,action,target,restrictions,source,quoted,describes_task,recorded_at,withdrawn_at,
  source_path,applies_to,explicit_denial,statement_kind,qualifiers,derived_from,superseded,supersedes,standing)
 VALUES (?,?,?,?,?,?,?,?,strftime('%Y-%m-%dT%H:%M:%SZ','now'),?,?,?,?,?,?,?,?,?,?)`,
				task.id, next, one.Action, one.Target, one.Restrictions, one.Source,
				nullableWorkText(one.Quoted), nullableWorkText(one.DescribesTask),
				nullableWorkText(one.WithdrawnAt), one.SourcePath, one.AppliesTo,
				one.ExplicitDenial, one.StatementKind, workRestrictionQualifiers(one.Qualifiers),
				workDerivedFromBook, one.Superseded, one.Supersedes, workStandingCurrent); err != nil {
				return err
			}
		}
	}
	return nil
}

// workRestrictionKeys are the names a statement of limits was written under.
// `restrictions` and the singular `restriction` are the same claim written two
// ways; `exclusions` and `excluded` say it by naming what is left out.
var workRestrictionKeys = []string{
	"restrictions", "restriction", "exclusions", "excluded", "limits",
	// The same decision written as an exclusion or as a constraint. These were
	// outside the list, so a record stating them passed the preflight and then
	// lost the decision in the ordinary read — the limit was simply not there.
	"excludes", "exclude", "constraints", "constraint",
}

// workScopeKeys are the names an allowance itself was written under. A
// publication or execution scope is read as the scope it is — what was
// permitted then — and never as a fresh permission or as a blanket
// prohibition: a scope says where something was allowed, not that anything
// outside it is forbidden now.
var workScopeKeys = []string{"scope", "publication_scope", "execution_scope"}

// workPriorBoundaryKeys name a boundary that applied *before* some correction.
// They are history: carried with what they superseded, never as a current
// allowance. An earlier, wider boundary must not make an assignment, a run, a
// publication or a merge possible today.
var workPriorBoundaryKeys = map[string]string{
	"prior_limits":                     "이전 경계",
	"scope_before_boundary_correction": "경계 정정 이전",
	"scope_before_proposal_gate":       "제안 관문 이전",
}

// workScopeKey is the name an allowance itself was written under. It is read
// apart from the bounds because it is the other half of the statement: a record
// can say "these gates were allowed" and "and only within these bounds", and a
// reader has to be able to tell which sentence it is holding.
const workScopeKey = "scope"

// statedRestrictionsOf reads every limit an approval record states, wherever it
// was written, and keeps each one attached to the path it came from.
//
// The retired record grew several shapes for the same idea: limits directly
// under `approval`, limits under the action they bound (`approval.merge.
// restrictions`), exclusions under the scope they narrowed
// (`approval.<scope>.excluded`), the set said to be in force then
// (`approval.current.exclusions`), and a bare `approval.<action>: false`.
//
// An earlier pass read only the first of those, so every other shape carried an
// empty list — the limit vanished while the row that should have stated it
// still looked like a preserved one, which is worse than losing the row. Each
// shape is read as what it says, and none of them is resolved into another: a
// nested limit is not a top-level limit, "as of then" is not "now", and an
// explicit false is not an absence.
func statedRestrictionsOf(taskID string, approval any) []workTaskRestriction {
	record, ok := approval.(map[string]any)
	if !ok {
		return nil
	}
	common := workTaskRestriction{
		Task:          taskID,
		Target:        workRestrictionText(record["target"]),
		Source:        workRestrictionText(record["source"]),
		Quoted:        workRestrictionText(record["user_text"]),
		DescribesTask: describesTaskOf(taskID, record),
		WithdrawnAt:   workRestrictionText(record["withdrawn_at"]),
	}
	// A scope written as one word is the action the bounds are about. A scope
	// written as a *list* is not an action at all — it is the set of things
	// that were allowed — so it is carried as its own statement rather than
	// being squeezed into the action column, where a list has nowhere to go and
	// used to be dropped on the floor.
	scope := workRestrictionText(record[workScopeKey])
	var out []workTaskRestriction
	// A repo named at the top level narrows this record's own statements and
	// nothing else. Singular `repo` and each `repositories[].repo` are the same
	// kind of fact; neither widens past the statement it was written on.
	narrowing := workRecordNarrowing(record)
	for _, key := range workScopeKeys {
		stated, written := record[key]
		if !written {
			continue
		}
		if listed, isList := stated.([]any); isList {
			one := common
			one.Restrictions = workRestrictionList(listed)
			one.SourcePath = "approval." + key
			one.StatementKind = workStatementScope
			one.Qualifiers = narrowing
			out = append(out, one)
			continue
		}
		if text := workRestrictionText(stated); text != "" && key != workScopeKey {
			// A single stated scope that is not the action word: it is an
			// allowance of its own, kept as the one-item list it states.
			one := common
			one.Action = scope
			one.Restrictions = workRestrictionList(text)
			one.SourcePath = "approval." + key
			one.StatementKind = workStatementScope
			one.Qualifiers = narrowing
			out = append(out, one)
		}
	}
	// Boundaries that applied before a correction. Carried as history, with
	// what replaced them where the record says so, and never as current.
	for key, note := range workPriorBoundaryKeys {
		stated, written := record[key]
		if !written {
			continue
		}
		one := common
		one.Action = scope
		one.Restrictions = workRestrictionList(stated)
		one.SourcePath = "approval." + key
		one.StatementKind = workStatementScope
		one.Superseded = true
		one.Supersedes = note
		one.Qualifiers = narrowing
		out = append(out, one)
	}

	// (1) Bounds written directly under approval, under any of their names.
	for _, key := range workRestrictionKeys {
		value, stated := record[key]
		if !stated {
			continue
		}
		one := common
		one.Action = scope
		one.Restrictions = workRestrictionList(value)
		one.SourcePath = "approval." + key
		one.StatementKind = workStatementLimit
		one.Qualifiers = narrowing
		out = append(out, one)
	}

	// (2) Everything nested one level down, keyed by what it is about. The key
	// is the action or the scope the statement was written under, and it is
	// kept as that rather than folded into the record's own scope.
	for key, nested := range record {
		switch key {
		case "target", "source", "user_text", "describes_task", "description_ref",
			"withdrawn_at", "repo", "repositories":
			continue
		}
		if containsString(workRestrictionKeys, key) || containsString(workScopeKeys, key) {
			continue
		}
		if _, prior := workPriorBoundaryKeys[key]; prior {
			continue
		}
		// (2a) `approval.<action>: false` — a refusal, not an absence.
		if denied, isBool := nested.(bool); isBool {
			if denied {
				continue
			}
			one := common
			one.Action = key
			one.Restrictions = "[]"
			one.SourcePath = "approval." + key
			one.ExplicitDenial = true
			one.StatementKind = workStatementLimit
			out = append(out, one)
			continue
		}
		inner, isObject := nested.(map[string]any)
		if !isObject {
			continue
		}
		// (2b) An allowance stated under the thing it qualifies, as a list or as
		// one word. Both are allowances, not bounds.
		if nestedScope, stated := inner[workScopeKey]; stated {
			one := common
			one.Action = key
			one.AppliesTo = key
			one.Restrictions = workRestrictionList(nestedScope)
			one.SourcePath = "approval." + key + "." + workScopeKey
			one.StatementKind = workStatementScope
			out = append(out, workRestrictionInherit(one, inner))
		}
		// (2c) `approval.<action>.restrictions`, `approval.<scope>.excluded`,
		// `approval.current.exclusions`, `approval.<action>.limits`.
		for _, innerKey := range workRestrictionKeys {
			value, stated := inner[innerKey]
			if !stated {
				continue
			}
			one := common
			one.Action = key
			one.AppliesTo = key
			one.Restrictions = workRestrictionList(value)
			one.SourcePath = "approval." + key + "." + innerKey
			one.StatementKind = workStatementLimit
			out = append(out, workRestrictionInherit(one, inner))
		}
	}
	// A record that states a scope and no limits at all still says something:
	// an approval of that scope existed. It is carried with an empty list and
	// the path it was read from, so the slot can convert without this code
	// inventing a limit nobody wrote.
	if len(out) == 0 && scope != "" {
		one := common
		one.Action = scope
		one.Restrictions = "[]"
		one.SourcePath = "approval." + workScopeKey
		one.StatementKind = workStatementScope
		out = append(out, one)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SourcePath < out[j].SourcePath })
	return out
}

// workRestrictionInherit lets a nested statement keep its own narrower target,
// source, quote and withdrawal where it states them, and fall back to the
// record's only where it does not.
func workRestrictionInherit(one workTaskRestriction, inner map[string]any) workTaskRestriction {
	// What the statement was narrowed by, kept whole. A scalar `target` still
	// fills the target column so the ordinary reading is unchanged, but a
	// nested object or a list is no longer thrown away on the way past.
	narrow := map[string]any{}
	for _, key := range workRestrictionQualifierKeys {
		if value, stated := inner[key]; stated {
			narrow[key] = value
		}
	}
	if len(narrow) > 0 {
		encoded, err := json.Marshal(narrow)
		if err == nil {
			one.Qualifiers = string(encoded)
		}
	}
	if target := workRestrictionText(inner["target"]); target != "" {
		one.Target = target
	}
	if source := workRestrictionText(inner["source"]); source != "" {
		one.Source = source
	}
	if quoted := workRestrictionText(inner["user_text"]); quoted != "" {
		one.Quoted = quoted
	}
	if withdrawn := workRestrictionText(inner["withdrawn_at"]); withdrawn != "" {
		one.WithdrawnAt = withdrawn
	}
	return one
}

// workRecordNarrowing reads the repositories a record names at its top level.
// Singular and plural are the same fact written two ways, and both narrow only
// the statements of this record — never a sibling action's, and never wider
// than what was written.
func workRecordNarrowing(record map[string]any) string {
	narrow := map[string]any{}
	if single := workRestrictionText(record["repo"]); single != "" {
		narrow["repo"] = single
	}
	if listed, isList := record["repositories"].([]any); isList {
		var repos []string
		for _, item := range listed {
			entry, isObject := item.(map[string]any)
			if !isObject {
				if text := workRestrictionText(item); text != "" {
					repos = append(repos, text)
				}
				continue
			}
			if text := workRestrictionText(entry["repo"]); text != "" {
				repos = append(repos, text)
			}
		}
		if len(repos) > 0 {
			narrow["repositories"] = repos
		}
	}
	if len(narrow) == 0 {
		return ""
	}
	encoded, err := json.Marshal(narrow)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// workRestrictionQualifierKeys are the names a statement's narrowing was
// written under. They are read as they were written — an object stays an
// object, a list stays a list — because "this pull request on that repository"
// and "that repository" are not the same claim, and a separate repository's
// gate is not this one's.
var workRestrictionQualifierKeys = []string{
	"targets", "target", "repository", "repo", "head", "heads",
	"normal_gates_required", "reviewed_head", "invalid_head",
	"separate_repository_gate", "prior_reviewed_head", "repository_gate",
	"max_target_count", "target_uid",
}

// workRestrictionIdentity is what makes two rows *candidates* for being the
// same statement. It is not the whole of a statement's meaning: the quotation,
// the pointer at the task's own description, an explicit refusal and the
// narrowing a statement was qualified by all sit outside it.
//
// So an identity match is a question, not an answer. The row may be the same
// statement recorded by an image that had no column for part of it — in which
// case completing it loses nothing — or it may be a different statement that
// happens to agree on these eight fields, in which case it is left alone and
// the new one is recorded beside it (workRestrictionCompletion).
func workRestrictionIdentity(one workTaskRestriction) string {
	return strings.Join([]string{
		one.SourcePath, one.Action, one.AppliesTo, one.Target, one.Source,
		one.Restrictions, one.WithdrawnAt, one.StatementKind,
	}, "\x1f")
}

// workRestrictionCompletion decides whether an existing row and a freshly read
// statement are the same thing, and if so what the complete row looks like.
//
// A field the old row left blank is filled from the new statement — that is the
// lossless half, and it is how a row written before the qualifiers column
// recovers the narrowing it always had. A field where both say something and
// they disagree means these are two statements, not one, and nothing is
// overwritten: a quotation, a description pointer, a refusal or a different
// narrowing each change what a row means.
func workRestrictionCompletion(old, fresh workTaskRestriction) (workTaskRestriction, bool) {
	complete := old
	for _, field := range []struct {
		oldValue, freshValue string
		assign               func(string)
	}{
		{old.Quoted, fresh.Quoted, func(v string) { complete.Quoted = v }},
		{old.DescribesTask, fresh.DescribesTask, func(v string) { complete.DescribesTask = v }},
	} {
		switch {
		case field.oldValue == "":
			field.assign(field.freshValue)
		case field.oldValue != field.freshValue:
			// The old row says something the record does not, or says it
			// differently. Either way it is not this statement.
			return workTaskRestriction{}, false
		}
	}
	// `{}` is what the column defaults to on a row that predates it, so it is
	// blank rather than a stated "no narrowing".
	oldQualifiers := strings.TrimSpace(old.Qualifiers)
	freshQualifiers := strings.TrimSpace(fresh.Qualifiers)
	switch {
	case oldQualifiers == "" || oldQualifiers == "{}":
		complete.Qualifiers = fresh.Qualifiers
	case freshQualifiers != "" && freshQualifiers != "{}" && oldQualifiers != freshQualifiers:
		return workTaskRestriction{}, false
	}
	if old.ExplicitDenial != fresh.ExplicitDenial {
		// A refusal and a statement of limits are not the same sentence.
		return workTaskRestriction{}, false
	}
	return complete, true
}

// A blank in a colliding row cannot be filled from its sibling. Compare the
// row's own quotation and stated qualifiers with the verified decision.
func corroboratedRestriction(row, decision workTaskRestriction) bool {
	if row.Quoted == "" || row.Quoted != decision.Quoted {
		return false
	}
	if row.Qualifiers != "" && row.Qualifiers != "{}" && row.Qualifiers != decision.Qualifiers {
		return false
	}
	_, ok := workRestrictionCompletion(row, decision)
	return ok
}

// An empty result leaves a separately sourced row's standing and times intact.
func previousRestrictionStanding(taskID string, row workTaskRestriction, approval map[string]any, collision bool) string {
	if row.Source == "" {
		return workStandingPast
	}
	if row.StatementKind != workStatementLimit {
		return ""
	}
	origin := workTaskRestriction{
		Source: workRestrictionText(approval["source"]), Target: workRestrictionText(approval["target"]),
		Quoted: workRestrictionText(approval["user_text"]), DescribesTask: describesTaskOf(taskID, approval),
	}
	prefix := "approval."
	if row.AppliesTo != "" {
		if row.AppliesTo != row.Action {
			return ""
		}
		inner, _ := approval[row.Action].(map[string]any)
		origin = workRestrictionInherit(origin, inner)
		prefix += row.Action + "."
	} else {
		if row.Action != workRestrictionText(approval["scope"]) {
			return ""
		}
		origin.Qualifiers = workRecordNarrowing(approval)
	}
	field, ok := strings.CutPrefix(row.SourcePath, prefix)
	if !ok || !containsString(workRestrictionKeys, field) || row.Source != origin.Source || row.Target != origin.Target {
		return ""
	}
	if collision && !corroboratedRestriction(row, origin) {
		return workStandingPast
	}
	return workStandingSuperseded
}

// workRestrictionQualifiers keeps the column non-null without inventing a
// narrowing where none was stated.
func workRestrictionQualifiers(stated string) string {
	if stated == "" {
		return "{}"
	}
	return stated
}

// workRestrictionList keeps a stated list as the list it was, and a single
// stated limit as a list of one. Anything else is recorded as the empty list
// *with its path*, so a reader sees that something was written there without
// this code inventing a reading of it.
func workRestrictionList(value any) string {
	switch stated := value.(type) {
	case []any:
		encoded, err := json.Marshal(stated)
		if err != nil {
			return "[]"
		}
		return string(encoded)
	case string:
		encoded, err := json.Marshal([]string{stated})
		if err != nil {
			return "[]"
		}
		return string(encoded)
	}
	return "[]"
}

func workRestrictionText(value any) string {
	text, _ := value.(string)
	return text
}

// describesTaskOf keeps the pointer a statement made at the task's own
// description, rather than a copy of it.
func describesTaskOf(taskID string, record map[string]any) string {
	if named := workRestrictionText(record["describes_task"]); named != "" {
		return named
	}
	if _, pointed := record["description_ref"]; pointed {
		return taskID
	}
	return ""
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
// What accounts for this task's approval is that its statements were carried.
// The carry is all-or-nothing inside the conversion's own transaction and reads
// every shape the record uses, each kept at the path it was written at
// (statedRestrictionsOf), so a row being there means this task's statements
// came across — and a record that states nothing readable at all carries no row
// and is still put in front of a person.
//
// Comparing a carried row against `approval.scope` is what an earlier pass did,
// and it was wrong twice over: a record whose limits are nested states no
// top-level scope, so it could never be accounted for, and a record whose
// nested limits were silently dropped looked accounted for anyway.
const workRestrictionAccountedSQL = `EXISTS(SELECT 1 FROM sp_work_task_restriction r
 WHERE r.task_id=b.task_id)`
