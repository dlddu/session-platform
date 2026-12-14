// A regular round has one durable inventory in the manager slot. Taking a
// batch reads instructions; only the existing turn claim and dispatch ledger
// can authorize a worker handover. A lost batch reply can therefore be read
// again even after the monitor process changes.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	roundPrepare  = "monitor_round_prepare"
	roundNext     = "monitor_round_next"
	roundInspect  = "monitor_round_inspect"
	roundIntent   = "monitor_round_intent"
	roundBatchMax = 6
)
const workRoundDDL = `
CREATE TABLE IF NOT EXISTS sp_work_round_scope(id INTEGER PRIMARY KEY CHECK(id=1), scope TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_round_effect(task TEXT NOT NULL, turn INTEGER NOT NULL, action TEXT NOT NULL, target TEXT NOT NULL, operation_key TEXT NOT NULL, PRIMARY KEY(task,turn,action));
CREATE TABLE IF NOT EXISTS sp_work_round_permit (
 operation_key TEXT PRIMARY KEY, monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,
 monitor_version INTEGER NOT NULL,task_version INTEGER NOT NULL,book_version INTEGER NOT NULL,linked_turn INTEGER);
CREATE TABLE IF NOT EXISTS sp_work_round_retry(operation_key TEXT NOT NULL,proof_id TEXT NOT NULL,book_version INTEGER NOT NULL,PRIMARY KEY(operation_key,proof_id));
CREATE TABLE IF NOT EXISTS sp_work_round (
 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, version INTEGER NOT NULL,
 prepared TEXT NOT NULL, PRIMARY KEY(monitor,generation,run));
CREATE TABLE IF NOT EXISTS sp_work_round_item (
 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, task TEXT NOT NULL,
 turn INTEGER NOT NULL, position INTEGER NOT NULL, priority INTEGER NOT NULL,
 PRIMARY KEY(monitor,generation,run,task,turn));
CREATE INDEX IF NOT EXISTS sp_work_round_order ON sp_work_round_item(monitor,generation,run,position,priority,task);`

// A left join emits one registration item for a task without open requests.
// One transaction captures the entire set (including tasks beyond an API page).
// Position interleaves tasks before serving their second and later requests.
//
// A regular round reads the work that is under way or waiting to start, and
// nothing else. The filter is on the task's own status rather than on its
// turns: a task that has left those two statuses is out of the round even when
// an open request is still hanging off it, because what to do with that request
// is the question the task's status has already answered — review is waiting on
// the person, completed and cancelled are finished, and a status this image
// does not recognise needs a person to reconcile it rather than a round to act
// on it. Filtering the stored column is filtering the official status: every
// status this image knows reads as itself, and a word it does not know projects
// to unknown rather than to one of these two (projectUnknownWorkStatus).
//
// One constant carries the filter so the dry run, the real preparation and
// therefore every later read of the inventory cannot disagree about what the
// round's set is.
const roundSource = ` FROM sp_work_tasks t LEFT JOIN sp_work_turns u
 ON u.task_id=t.id AND u.request IS NOT NULL AND u.ended_at IS NULL
 WHERE t.status IN ('` + workStatusPlanned + `','` + workStatusRunning + `')`
const roundWhere = "monitor=? AND generation=? AND run=?"

func isRoundTool(name string) bool {
	return name == roundPrepare || name == roundNext || name == roundInspect || name == roundIntent
}
func roundDefinitions() []map[string]any {
	str := map[string]any{"type": "string"}
	integer := map[string]any{"type": "integer", "minimum": 0}
	var out []map[string]any
	for _, tool := range []struct{ name, description string }{
		{roundPrepare, "Snapshot every planned or running task, and their open requests, under the current monitor run. A task in review, completed, cancelled or an unrecognised status is left out even if an open request is hanging off it. dry_run counts without creating instructions."},
		{roundIntent, "Reserve a stable external action after checking the live monitor, task, direct owner and booking counters. Only a newly recorded intent may be attempted. Reconcile prior intents."},
		{roundNext, "Read one page of the inventory with current ownership, turn and bookkeeping. Pass the last item back as after_id and after_turn_id for the next page; no next_cursor means the last page. A returned item has no authority to send."},
		{roundInspect, "Read durable counts and a page of the inventory, including old generations during recovery."},
	} {
		props := map[string]any{"id": str, "run_id": str, "generation": integer}
		req := []string{"id", "generation", "run_id"}
		if tool.name != roundInspect {
			props["expected_version"] = integer
			req = append(req, "expected_version")
		}
		switch tool.name {
		case roundPrepare:
			props["dry_run"] = map[string]any{"type": "boolean"}
			req = append(req, "dry_run")
		case roundIntent:
			props["task_id"] = str
			props["turn_id"] = integer
			props["action"] = str
			props["operation_target"] = str
			props["claim_token"] = str
			props["proof_id"] = str
			props["task_version"] = integer
			props["expected_turn_version"] = integer
			props["expected_book_version"] = integer
			req = append(req, "task_id", "turn_id", "action", "operation_target", "task_version", "expected_turn_version", "expected_book_version")
		case roundNext:
			props["limit"] = map[string]any{"type": "integer", "minimum": 1, "maximum": roundBatchMax}
			props["after_id"] = str
			props["after_turn_id"] = integer
		case roundInspect:
			props["limit"] = integer
			props["after_id"] = str
			props["after_turn_id"] = integer
		}
		out = append(out, map[string]any{"name": tool.name, "description": tool.description, "inputSchema": map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}})
	}
	return out
}
func validateRound(name string, a workArgs) error {
	if !workID.MatchString(a.ID) || !workID.MatchString(a.RunID) || a.Generation < 1 || a.Generation > requestSafeInt {
		return workFail("invalid_argument", "invalid round identity")
	}
	if name != roundInspect && (a.ExpectedVersion == nil || *a.ExpectedVersion < 1) {
		return workFail("invalid_argument", "current monitor version required")
	}
	if a.Limit < 0 || a.Limit > workListLimitMax || (name == roundNext && a.Limit > roundBatchMax) {
		return workFail("invalid_argument", "invalid batch size")
	}
	// next and inspect page the same inventory with the same cursor: the two
	// ids of the item the previous page ended on.
	if (a.AfterID != "" && !workID.MatchString(a.AfterID)) || (a.AfterTurnID != nil && *a.AfterTurnID < 0) {
		return workFail("invalid_argument", "invalid page cursor")
	}
	if name == roundPrepare && a.DryRun == nil {
		return workFail("invalid_argument", "dry_run required")
	}
	if name == roundIntent {
		if !workID.MatchString(a.TaskID) || a.TurnID == nil || *a.TurnID < 0 || a.ExpectedTurnVersion == nil || a.ExpectedBookVersion == nil || a.TaskVersion <= 0 || strings.TrimSpace(a.OperationTarget) == "" || len(a.OperationTarget) > 512 || (a.Action != "assign" && a.Action != "cancel") {
			return workFail("invalid_argument", "action, target and current counters required")
		}
	}
	return nil
}
func runRound(ctx context.Context, tx *sql.Tx, caller workCaller, name string, a workArgs, now time.Time) (any, error) {
	if caller.lane != laneMonitor {
		return nil, workFail("conflict", "requires the monitor lane")
	}
	key := []any{a.ID, a.Generation, a.RunID}
	if name == roundInspect {
		return inspectRound(ctx, tx, a, key)
	}
	monitor, err := readMonitor(ctx, tx, a.ID)
	if err != nil {
		return nil, err
	}
	if monitor.State != monitorStateRunning || monitor.Version != *a.ExpectedVersion {
		return nil, workFail("conflict", "monitor stopped or version changed; reconcile the run")
	}
	if name != roundPrepare || !*a.DryRun {
		var claim struct {
			Mode       string `json:"dispatch_mode"`
			Generation int64  `json:"generation"`
			Run        struct {
				ID string `json:"id"`
			} `json:"run"`
		}
		if json.Unmarshal([]byte(monitor.Note), &claim) != nil || claim.Mode != "platform" || claim.Generation != a.Generation || claim.Run.ID != a.RunID {
			return nil, workFail("conflict", "monitor note does not select this platform run")
		}
	}
	var saved int64
	err = tx.QueryRowContext(ctx, "SELECT version FROM sp_work_round WHERE "+roundWhere, key...).Scan(&saved)
	exists := err == nil
	if !exists && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if exists && saved != monitor.Version {
		return nil, workFail("conflict", "round was superseded; inspect its receipts")
	}
	stamp := now.UTC().Format(time.RFC3339Nano)
	if name == roundPrepare {
		if *a.DryRun {
			return previewRound(ctx, tx)
		}
		if !exists {
			if _, err = tx.ExecContext(ctx, "INSERT INTO sp_work_round VALUES(?,?,?,?,?)", a.ID, a.Generation, a.RunID, monitor.Version, stamp); err != nil {
				return nil, err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority)
    SELECT ?,?,?,t.id,coalesce(u.id,0),row_number() OVER(PARTITION BY t.id ORDER BY u.id),
    CASE WHEN u.started_at IS NULL AND EXISTS(SELECT 1 FROM sp_work_turn_origin o WHERE o.turn_id=u.id AND o.origin=?) THEN 1 ELSE 2 END`+roundSource, append(key, workTurnOriginReviewAnswer)...)
			if err != nil {
				return nil, err
			}
		}
		return roundCounts(ctx, tx, key)
	}
	if !exists {
		return nil, workFail("not_found", "round not prepared")
	}
	if name == roundIntent {
		return reserveRoundEffect(ctx, tx, a, key)
	}
	return nextRoundBatch(ctx, tx, a, key)
}
func roundCounts(ctx context.Context, tx *sql.Tx, key []any) (map[string]any, error) {
	var tasks, items int64
	err := tx.QueryRowContext(ctx, "SELECT count(DISTINCT task),count(*) FROM sp_work_round_item WHERE "+roundWhere, key...).Scan(&tasks, &items)
	return map[string]any{"tasks": tasks, "items": items}, err
}

type roundItem struct {
	Task string `json:"task_id"`
	Turn int64  `json:"turn_id"`
}

// One page of the inventory, read in its stored order and never consumed: a
// task's position is what interleaves it, so every task's first open request
// is served before any task's second and no busy task can fill the early
// pages. The cursor is the two ids of the item the previous page ended on, so
// the round leaves no mark on its own items — a monitor that stops mid-round
// reads the pages again from the first one.
func nextRoundBatch(ctx context.Context, tx *sql.Tx, a workArgs, key []any) (any, error) {
	limit := a.Limit
	if limit == 0 {
		limit = 2
	}
	var position, priority int64
	var task string
	if a.AfterID != "" {
		var turn int64
		if a.AfterTurnID != nil {
			turn = *a.AfterTurnID
		}
		err := tx.QueryRowContext(ctx, "SELECT position,priority,task FROM sp_work_round_item WHERE "+roundWhere+" AND task=? AND turn=?",
			append(key, a.AfterID, turn)...).Scan(&position, &priority, &task)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, workFail("not_found", "this round has no such item to page from; read it from the first page")
		}
		if err != nil {
			return nil, err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT task,turn FROM sp_work_round_item WHERE "+roundWhere+
		" AND (position,priority,task)>(?,?,?) ORDER BY position,priority,task LIMIT ?", append(key, position, priority, task, limit+1)...)
	if err != nil {
		return nil, err
	}
	var ids []roundItem
	var cursor *roundItem
	for rows.Next() {
		if len(ids) == limit {
			last := ids[len(ids)-1]
			cursor = &last
			break
		}
		var item roundItem
		if err := rows.Scan(&item.Task, &item.Turn); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	batch := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		data, err := roundInstruction(ctx, tx, id)
		if err != nil {
			var known workError
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if !errors.As(err, &known) {
				known = workError{"storage_error", "could not read this item; reconcile at its task and turn"}
			}
			data = map[string]any{"action": "reconcile", "error": known}
		}
		data["task_id"] = id.Task
		data["turn_id"] = id.Turn
		batch = append(batch, data)
	}
	out := map[string]any{"items": batch}
	if cursor != nil {
		out["next_cursor"] = *cursor
	}
	return out, nil
}
func roundInstruction(ctx context.Context, tx *sql.Tx, item roundItem) (map[string]any, error) {
	task, err := loadWorkTask(ctx, tx, item.Task)
	if err != nil {
		return nil, err
	}
	answer, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	book, err := readWorkLegacy(ctx, tx, item.Task)
	if err != nil {
		return nil, err
	}
	turnVersion, _, err := workGuards(ctx, tx, item.Task)
	if err != nil {
		return nil, err
	}
	result := map[string]any{"task": answer, "book": book, "turn_version": turnVersion}
	action := "reconcile"
	switch answer.Status {
	case "planned":
		action = "assess_assignment"
	case "running":
		action = "observe"
	case "review":
		action = "await_submission"
	case "completed", "cancelled":
		action = "record_terminal"
	}
	if item.Turn != 0 {
		turn, err := loadWorkTurn(ctx, tx, item.Task, item.Turn)
		if err != nil {
			return nil, err
		}
		result["turn"] = turn
		var op, target, state string
		err = tx.QueryRowContext(ctx, "SELECT operation_key,operation_target,dispatch_state FROM sp_work_turn_admin WHERE turn_id=?", item.Turn).Scan(&op, &target, &state)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			result["dispatch"] = map[string]string{"operation_key": op, "operation_target": target, "state": state}
		}
		if answer.Status == "running" && turn.StartedAt == nil && turn.EndedAt == nil && op == "" {
			action = "assess_assignment"
		}
		if turn.StartedAt != nil || turn.EndedAt != nil || op != "" {
			action = "observe"
		}
	}
	direct, err := roundDirectOwner(ctx, tx, item.Task)
	if err != nil {
		return nil, err
	}
	if direct != "" {
		action = "direct"
		result["direct"] = direct
	}
	if item.Turn == 0 && action == "assess_assignment" {
		booking := book.(workLegacyRecord)
		if booking.Details["review"] != nil || len(booking.ActionIntents) > 0 {
			action = "reconcile"
		}
	}
	result["action"] = action
	return result, nil
}
func inspectRound(ctx context.Context, tx *sql.Tx, a workArgs, key []any) (any, error) {
	var prepared string
	err := tx.QueryRowContext(ctx, "SELECT prepared FROM sp_work_round WHERE "+roundWhere, key...).Scan(&prepared)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("not_found", "unknown round")
	}
	if err != nil {
		return nil, err
	}
	counts, err := roundCounts(ctx, tx, key)
	if err != nil {
		return nil, err
	}
	limit := a.Limit
	if limit == 0 {
		limit = workListLimitDefault
	}
	var after int64
	if a.AfterTurnID != nil {
		after = *a.AfterTurnID
	}
	rows, err := tx.QueryContext(ctx, `SELECT task,turn,(SELECT json_group_array(json_object('action',e.action,'target',e.target,'operation_key',e.operation_key)) FROM sp_work_round_effect e WHERE e.task=i.task AND e.turn=i.turn) FROM sp_work_round_item i WHERE `+roundWhere+" AND (task,turn)>(?,?) ORDER BY task,turn LIMIT ?", append(key, a.AfterID, after, limit+1)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	var last roundItem
	for rows.Next() {
		if len(out) == limit {
			counts["next_cursor"] = last
			break
		}
		var effects string
		if err = rows.Scan(&last.Task, &last.Turn, &effects); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"task_id": last.Task, "turn_id": last.Turn, "action_intents": json.RawMessage(effects)})
	}
	counts["inventory"] = out
	counts["prepared_at"] = prepared
	return counts, rows.Err()
}

// The guard records an attempt before the network hop. Losing its reply can
// suppress a send, but can never grant another one. Both a held direct task
// and a change to the approval bookkeeping invalidate the read that chose it.
func reserveRoundEffect(ctx context.Context, tx *sql.Tx, a workArgs, key []any) (any, error) {
	var inventoried int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_round_item WHERE "+roundWhere+" AND task=? AND turn=?", append(key, a.TaskID, *a.TurnID)...).Scan(&inventoried)
	if err != nil {
		return nil, err
	}
	if inventoried != 1 {
		return nil, workFail("conflict", "this round did not inventory that item")
	}
	owner, err := roundDirectOwner(ctx, tx, a.TaskID)
	if owner != "" {
		return nil, workFail("conflict", "observe the task held for direct execution")
	}
	if err != nil {
		return nil, err
	}
	task, err := loadWorkTask(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	turn, book, err := workGuards(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if task.Version != a.TaskVersion || turn != *a.ExpectedTurnVersion || book != *a.ExpectedBookVersion {
		return nil, workFail("conflict", "task, approval or turn changed")
	}
	if task.Status != "planned" && !(task.Status == "running" && (a.Action == "cancel" || *a.TurnID != 0)) {
		return nil, workFail("conflict", "current task does not admit this action")
	}
	if *a.TurnID != 0 {
		actual, err := loadWorkTurn(ctx, tx, a.TaskID, *a.TurnID)
		if err != nil {
			return nil, err
		}
		if actual.Request == nil || actual.EndedAt != nil || (a.Action == "assign" && actual.SessionSeq != nil) {
			return nil, workFail("conflict", "observe the existing request")
		}
		var owned bool
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_turn_claim WHERE turn_id=? AND claim_token=?)", *a.TurnID, a.ClaimToken).Scan(&owned); err != nil {
			return nil, err
		}
		if !owned {
			return nil, workFail("conflict", "a live turn claim is required")
		}
		var recorded string
		err = tx.QueryRowContext(ctx, "SELECT operation_key FROM sp_work_turn_admin WHERE turn_id=?", *a.TurnID).Scan(&recorded)
		if err == nil && a.Action == "assign" && a.ProofID == "" {
			return map[string]any{"may_attempt": false, "operation_key": recorded}, nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	} else {
		var requests int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_turns WHERE task_id=? AND request IS NOT NULL AND ended_at IS NULL", a.TaskID).Scan(&requests); err != nil {
			return nil, err
		}
		if requests != 0 {
			return nil, workFail("conflict", "an open turn carrying a request is waiting on this task; use its turn_id")
		}
	}
	if a.ProofID != "" {
		key, n, err := consumeRoundRefusal(ctx, tx, a)
		if err != nil {
			return nil, err
		}
		return recordRoundPermit(ctx, tx, a, key, n)
	}

	if _, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_round_scope VALUES(1,hex(randomblob(16)))"); err != nil {
		return nil, err
	}
	var scope string
	if err = tx.QueryRowContext(ctx, "SELECT scope FROM sp_work_round_scope WHERE id=1").Scan(&scope); err != nil {
		return nil, err
	}
	op := receiptDigest(scope, a.TaskID, *a.TurnID, a.Action, a.OperationTarget)
	res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_round_effect VALUES(?,?,?,?,?)", a.TaskID, *a.TurnID, a.Action, a.OperationTarget, op)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		if err = tx.QueryRowContext(ctx, "SELECT operation_key FROM sp_work_round_effect WHERE task=? AND turn=? AND action=?", a.TaskID, *a.TurnID, a.Action).Scan(&op); err != nil {
			return nil, err
		}
	}
	return recordRoundPermit(ctx, tx, a, op, n)
}

type roundEffect struct {
	Turn   int64  `json:"turn_id"`
	Action string `json:"action"`
	Target string `json:"target"`
	Key    string `json:"operation_key"`
}

// A direct handover or a legacy sweep can begin after reservation but before
// turn_dispatch. They must see the reservation even in that crash window.
func roundEffects(ctx context.Context, tx *sql.Tx, task string) ([]roundEffect, error) {
	rows, err := tx.QueryContext(ctx, `SELECT turn,action,target,operation_key FROM sp_work_round_effect
 WHERE task=? AND (turn=0 OR EXISTS(SELECT 1 FROM sp_work_turns u WHERE u.id=turn AND u.ended_at IS NULL)) ORDER BY turn,action`, task)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []roundEffect
	for rows.Next() {
		var e roundEffect
		if err = rows.Scan(&e.Turn, &e.Action, &e.Target, &e.Key); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// The ordered digest lets an operator compare every key with a paged legacy
// walk without copying an unbounded inventory into a single model response.
func previewRound(ctx context.Context, tx *sql.Tx) (any, error) {
	rows, err := tx.QueryContext(ctx, "SELECT t.id,coalesce(u.id,0)"+roundSource+" ORDER BY t.id,u.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	digest := sha256.New()
	var tasks, items int
	var previous string
	for rows.Next() {
		var id string
		var turn int64
		if err := rows.Scan(&id, &turn); err != nil {
			return nil, err
		}
		if id != previous {
			tasks++
			previous = id
		}
		items++
		fmt.Fprintf(digest, "%s/%d\n", id, turn)
	}
	return map[string]any{"tasks": tasks, "items": items, "dry_run": true, "sha256": fmt.Sprintf("%x", digest.Sum(nil))}, rows.Err()
}

// A refused hop can be retried once per independently recorded receiver
// refusal. A timeout or a lost acknowledgement has no such receipt.
func consumeRoundRefusal(ctx context.Context, tx *sql.Tx, a workArgs) (string, int64, error) {
	if !workID.MatchString(a.ProofID) {
		return "", 0, workFail("invalid_argument", "invalid nonacceptance proof id")
	}
	var key string
	err := tx.QueryRowContext(ctx, `SELECT e.operation_key FROM sp_work_round_effect e JOIN sp_work_task_book b ON b.task_id=e.task
 WHERE e.task=? AND e.turn=? AND e.action=? AND e.target=?
 AND json_extract(b.details,'$.round_nonacceptance.operation_key')=e.operation_key
 AND json_extract(b.details,'$.round_nonacceptance.proof_id')=?
 AND json_extract(b.details,'$.round_nonacceptance.target')=e.target
 AND json_extract(b.details,'$.round_nonacceptance.outcome')='not_accepted'
 AND length(trim(json_extract(b.details,'$.round_nonacceptance.evidence')))>0
 AND NOT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
  WHERE t.task_id=e.task AND a.operation_key=e.operation_key AND coalesce(a.ticket,'')!='')`, a.TaskID, *a.TurnID, a.Action, a.OperationTarget, a.ProofID).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, workFail("conflict", "reconcile the exact receiver refusal and existing worker receipts first")
	}
	if err != nil {
		return "", 0, err
	}
	res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_round_retry VALUES(?,?,?)", key, a.ProofID, *a.ExpectedBookVersion)
	if err != nil {
		return "", 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", 0, err
	}
	return key, n, nil
}

func recordRoundPermit(ctx context.Context, tx *sql.Tx, a workArgs, key string, inserted int64) (any, error) {
	if inserted == 1 {
		_, err := tx.ExecContext(ctx, `INSERT INTO sp_work_round_permit(operation_key,monitor,generation,run,monitor_version,task_version,book_version) VALUES(?,?,?,?,?,?,?)
  ON CONFLICT(operation_key) DO UPDATE SET monitor=excluded.monitor,generation=excluded.generation,run=excluded.run,monitor_version=excluded.monitor_version,task_version=excluded.task_version,book_version=excluded.book_version`, key, a.ID, a.Generation, a.RunID, *a.ExpectedVersion, a.TaskVersion, *a.ExpectedBookVersion)
		if err != nil {
			return nil, err
		}
	}
	return map[string]any{"operation_key": key, "may_attempt": inserted == 1}, nil
}

// Bind registration-only work to its first real assignment turn, then check
// the slot's last permission snapshot again in the transaction that authorizes
// dispatch. Receipt collection after the send remains available on revocation.
func guardRoundDispatch(ctx context.Context, tx *sql.Tx, a workArgs, turn workTurn) error {
	if a.DispatchState != dispatchIntended {
		return nil
	}
	origin := turn.ID
	if turn.Request == nil {
		origin = 0
	}
	var key, target string
	var linked sql.NullInt64
	var permitted, legacy bool
	err := tx.QueryRowContext(ctx, `SELECT e.operation_key,e.target,p.linked_turn,coalesce(
  (m.state='running' AND m.version=p.monitor_version AND t.version=p.task_version AND g.book_version=p.book_version
   AND json_valid(m.note) AND json_extract(m.note,'$.dispatch_mode')='platform'
   AND json_extract(m.note,'$.generation')=p.generation AND json_extract(m.note,'$.run.id')=p.run),0),CASE WHEN json_valid(m.note) THEN coalesce(m.state='running' AND json_extract(m.note,'$.dispatch_mode')='legacy',0) ELSE 0 END
  FROM sp_work_round_effect e JOIN sp_work_round_permit p ON p.operation_key=e.operation_key
  LEFT JOIN sp_work_monitor m ON m.id=p.monitor JOIN sp_work_tasks t ON t.id=e.task
  JOIN sp_work_task_guard g ON g.task_id=e.task WHERE e.task=? AND e.turn=? AND e.action='assign'`, a.TaskID, origin).Scan(&key, &target, &linked, &permitted, &legacy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	owner, err := roundDirectOwner(ctx, tx, a.TaskID)
	if err != nil {
		return err
	}
	if owner != "" {
		return workFail("conflict", "reconcile the reserved operation with the direct owner")
	}
	if linked.Valid && linked.Int64 != turn.ID {
		if a.OperationKey == key {
			return workFail("conflict", "the registration was already bound to another turn")
		}
		// A later instruction-only follow-up is independent after the first one ended.
		var ended bool
		if err = tx.QueryRowContext(ctx, "SELECT ended_at IS NOT NULL FROM sp_work_turns WHERE id=?", linked.Int64).Scan(&ended); err != nil {
			return err
		}
		if ended {
			return nil
		}
		return workFail("conflict", "reconcile the registration's outstanding assignment")
	}
	if !permitted && legacy && a.Observed == "not_accepted" && a.ProofID != "" && a.ExpectedBookVersion != nil && key == a.OperationKey && target == a.OperationTarget {
		_, book, err := workGuards(ctx, tx, a.TaskID)
		if err != nil {
			return err
		}
		if book != *a.ExpectedBookVersion {
			return workFail("conflict", "legacy approval record changed")
		}
		a.Action = "assign"
		a.TurnID = &origin
		_, grant, err := consumeRoundRefusal(ctx, tx, a)
		if err != nil {
			return err
		}
		permitted = grant == 1
	}
	if key != a.OperationKey || target != a.OperationTarget || !permitted {
		return workFail("conflict", "round permission, owner or target changed; reconcile before dispatch")
	}
	_, err = tx.ExecContext(ctx, "UPDATE sp_work_round_permit SET linked_turn=? WHERE operation_key=?", turn.ID, key)
	return err
}

// Read the selection where its writer keeps it: #303's slot-wide ownership
// row when installed, and the direct_execution bookkeeping on earlier slots.
// A retained or unreadable handover needs reconciliation before another send.
func roundDirectOwner(ctx context.Context, tx *sql.Tx, id string) (string, error) {
	exists, err := workTableExists(ctx, tx, "sp_work_direct")
	if err != nil {
		return "", err
	}
	if exists {
		var owner, state string
		err = tx.QueryRowContext(ctx, "SELECT holder_lane,state FROM sp_work_direct WHERE task_id=? ORDER BY generation DESC LIMIT 1", id).Scan(&owner, &state)
		if err == nil {
			switch state {
			case "released":
				return "", nil
			case "held":
				return owner, nil
			}
			return "", workFail("conflict", "unknown direct owner state")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	var details string
	err = tx.QueryRowContext(ctx, "SELECT details FROM sp_work_task_book WHERE task_id=?", id).Scan(&details)
	if errors.Is(err, sql.ErrNoRows) || err == nil && details == "" {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var book map[string]json.RawMessage
	if err = json.Unmarshal([]byte(details), &book); err != nil {
		return "", workFail("conflict", "unreadable direct ownership bookkeeping")
	}
	raw, ok := book["direct_execution"]
	if !ok {
		return "", nil
	}
	var direct struct {
		State      string `json:"state"`
		SelectedBy string `json:"selected_by"`
	}
	if err = json.Unmarshal(raw, &direct); err != nil {
		return "", workFail("conflict", "unreadable direct handover")
	}
	if direct.State == "released" {
		return "", nil
	}
	if direct.State != "active" {
		return "", workFail("conflict", "direct owner handback requires reconciliation")
	}
	if direct.SelectedBy == "" {
		return "parent", nil
	}
	return direct.SelectedBy, nil
}
