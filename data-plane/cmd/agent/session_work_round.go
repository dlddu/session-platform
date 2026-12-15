// A regular round keeps no inventory of its own. The monitor walks the live
// records with the calls a reader already has — task_list for the planned and
// the running work, then turn_list(open) on each of them — and each walk ends
// on its own keyset cursor. Only the existing turn claim and dispatch ledger
// can authorize a worker handover, so a lost reply can be read again even after
// the monitor process changes: the round re-reads from the first page rather
// than resuming a stored one (2026-12-14, sp_work_round_item retired).
//
// What is durable here is the reservation ledger, not a roster: the operation
// keys this slot handed out (sp_work_round_effect), the permission each was
// issued under (sp_work_round_permit) and the receipt the receiving turn
// recorded. That is what monitor_round_inspect reads back, and it is the only
// thing a restart needs to reconcile.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const (
	roundInspect = "monitor_round_inspect"
	roundIntent  = "monitor_round_intent"
)
const workRoundDDL = `
CREATE TABLE IF NOT EXISTS sp_work_round_scope(id INTEGER PRIMARY KEY CHECK(id=1), scope TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_round_effect(task TEXT NOT NULL, turn INTEGER NOT NULL, action TEXT NOT NULL, target TEXT NOT NULL, operation_key TEXT NOT NULL, PRIMARY KEY(task,turn,action));
CREATE TABLE IF NOT EXISTS sp_work_round_permit (
 operation_key TEXT PRIMARY KEY, monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,
 monitor_version INTEGER NOT NULL,task_version INTEGER NOT NULL,book_version INTEGER NOT NULL,linked_turn INTEGER);
CREATE TABLE IF NOT EXISTS sp_work_round_retry(operation_key TEXT NOT NULL,proof_id TEXT NOT NULL,book_version INTEGER NOT NULL,PRIMARY KEY(operation_key,proof_id));`

// workRoundUntouchedTables are the round's own roster and the header that said
// a roster had been taken. Nothing in this image creates, reads or writes
// either: the round walks the live records instead (see the file comment), so a
// slot that still carries them carries them untouched and a database created or
// reopened by this image never gets them back.
//
// "Untouched" and "deleted" are deliberately not the same list. Not reading a
// table is this image's own business and costs a person nothing; deleting one
// is irreversible, so only the roster is ever deleted and only through the
// gated maintenance path (session_work_round_retire.go). The header keeps its
// schema, its rows and their values — it is small, it is what an operator reads
// to see which runs a slot once prepared, and nothing is gained by taking it.
var workRoundUntouchedTables = []string{"sp_work_round_item", "sp_work_round"}

// workRoundDroppedTable is the one table the maintenance path removes, and
// workRoundDroppedIndexes are the indexes that table alone carried, under every
// name this slot could have given them: sp_work_round_order is this image's,
// and the three partial ones are from the settlement era. An index belonging to
// any other table is never in this list, and the drop also asks sqlite_master
// which indexes actually hang off the roster so a name this image never knew
// cannot be left pointing at a table that is gone.
const workRoundDroppedTable = "sp_work_round_item"

var workRoundDroppedIndexes = []string{
	"sp_work_round_order", "sp_work_round_pending", "sp_work_round_waiting", "sp_work_round_history",
}

// workRoundPreservedHeader is the header the drop must leave behind. It is
// named here so the drop can assert its survival rather than trusting that it
// simply was not mentioned.
const workRoundPreservedHeader = "sp_work_round"

// roundWhere scopes the permission rows to one monitor run. The reservation
// ledger beside them is deliberately not scoped that way — an operation key
// handed out by an older generation is exactly what a restart has to find.
const roundWhere = "monitor=? AND generation=? AND run=?"

func isRoundTool(name string) bool {
	return name == roundInspect || name == roundIntent
}
func roundDefinitions() []map[string]any {
	str := map[string]any{"type": "string"}
	integer := map[string]any{"type": "integer", "minimum": 0}
	var out []map[string]any
	for _, tool := range []struct{ name, description string }{
		{roundIntent, "Reserve a stable external action after checking the live monitor, task, direct owner and booking counters. Only a newly recorded intent may be attempted. Reconcile prior intents. The task is read as it is now: no round has to be prepared first, and only planned or running work admits an action."},
		{roundInspect, "Read back the reservations this slot has handed out and what became of each: the operation key, the permission it was issued under, and whether the receiving turn recorded a receipt. Spans generations on purpose, which is what a restart reconciles against. Page with after_id and after_turn_id; no next_cursor means the last page."},
	} {
		props := map[string]any{"id": str, "run_id": str, "generation": integer}
		req := []string{"id", "generation", "run_id"}
		if tool.name != roundInspect {
			props["expected_version"] = integer
			req = append(req, "expected_version")
		}
		switch tool.name {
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
	if a.Limit < 0 || a.Limit > workListLimitMax {
		return workFail("invalid_argument", "invalid batch size")
	}
	// inspect pages the reservation ledger by the two ids of the row the
	// previous page ended on — the same cursor shape the record calls use.
	if (a.AfterID != "" && !workID.MatchString(a.AfterID)) || (a.AfterTurnID != nil && *a.AfterTurnID < 0) {
		return workFail("invalid_argument", "invalid page cursor")
	}
	if name == roundIntent {
		if !workID.MatchString(a.TaskID) || a.TurnID == nil || *a.TurnID < 0 || a.ExpectedTurnVersion == nil || a.ExpectedBookVersion == nil || a.TaskVersion <= 0 || strings.TrimSpace(a.OperationTarget) == "" || len(a.OperationTarget) > 512 || (a.Action != "assign" && a.Action != "cancel") {
			return workFail("invalid_argument", "action, target and current counters required")
		}
	}
	return nil
}

// runRound serves the two calls a round still has. Neither consults a roster:
// inspect reads the reservation ledger, and intent checks the live monitor row,
// the live task and turn, and the permission counters the caller carried.
func runRound(ctx context.Context, tx *sql.Tx, caller workCaller, name string, a workArgs, now time.Time) (any, error) {
	if caller.lane != laneMonitor {
		return nil, workFail("conflict", "requires the monitor lane")
	}
	if name == roundInspect {
		return inspectRound(ctx, tx, a)
	}
	monitor, err := readMonitor(ctx, tx, a.ID)
	if err != nil {
		return nil, err
	}
	if monitor.State != monitorStateRunning || monitor.Version != *a.ExpectedVersion {
		return nil, workFail("conflict", "monitor stopped or version changed; reconcile the run")
	}
	// The run this call names has to be the run the monitor row selects. That
	// is what makes an operation key belong to a generation, and it is now the
	// whole of "is this round mine" — there is no prepared header to agree with.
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
	_ = now
	return reserveRoundEffect(ctx, tx, a, []any{a.ID, a.Generation, a.RunID})
}

// roundItem is the two ids that name a reservation's place in the ledger, and
// the cursor inspect pages with. It is the same pair the record calls use.
type roundItem struct {
	Task string `json:"task_id"`
	Turn int64  `json:"turn_id"`
}

// inspectRound reads the reservation ledger: for every task and turn this slot
// has handed an operation key out for, the keys, the permission each was issued
// under and whether the receiving turn has a worker receipt on it. A key whose
// turn carries no receipt is the one a restart has to chase, so it is counted
// separately rather than left for the reader to spot.
//
// It is not scoped to the calling run on purpose. The whole point of reading it
// after a restart is to find what an *earlier* generation reserved and never
// collected, so filtering by this run would hide exactly the rows it exists to
// surface. The run in the arguments names the caller, not the page.
//
// Rows are grouped by (task, turn) so one row carries every action reserved
// there — which keeps the cursor on the same two ids a page boundary can split
// cleanly, and keeps the field name the readers of task_book already know.
func inspectRound(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	limit := a.Limit
	if limit == 0 {
		limit = workListLimitDefault
	}
	var after int64
	if a.AfterTurnID != nil {
		after = *a.AfterTurnID
	}
	var reserved, uncollected int64
	err := tx.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE coalesce(adm.ticket,'')='')
 FROM sp_work_round_effect e
 LEFT JOIN sp_work_round_permit p ON p.operation_key=e.operation_key
 LEFT JOIN sp_work_turn_admin adm ON adm.turn_id=coalesce(p.linked_turn,nullif(e.turn,0))`).Scan(&reserved, &uncollected)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT g.task,g.turn,(
   SELECT json_group_array(json_object(
     'action',e.action,'target',e.target,'operation_key',e.operation_key,
     'permitted',p.operation_key IS NOT NULL,'generation',p.generation,'run',p.run,
     'monitor_version',p.monitor_version,'task_version',p.task_version,
     'book_version',p.book_version,'linked_turn',p.linked_turn,
     'dispatch_state',adm.dispatch_state,'collected',coalesce(adm.ticket,'')!=''))
   FROM sp_work_round_effect e
   LEFT JOIN sp_work_round_permit p ON p.operation_key=e.operation_key
   LEFT JOIN sp_work_turn_admin adm ON adm.turn_id=coalesce(p.linked_turn,nullif(e.turn,0))
   WHERE e.task=g.task AND e.turn=g.turn)
 FROM (SELECT DISTINCT task,turn FROM sp_work_round_effect) g
 WHERE (g.task,g.turn)>(?,?) ORDER BY g.task,g.turn LIMIT ?`, a.AfterID, after, limit+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	counts := map[string]any{"reserved": reserved, "uncollected": uncollected}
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
	counts["reservations"] = out
	return counts, rows.Err()
}

// The guard records an attempt before the network hop. Losing its reply can
// suppress a send, but can never grant another one. Both a held direct task
// and a change to the approval bookkeeping invalidate the read that chose it.
//
// Nothing here asks whether some roster listed this task. What bounds the call
// is the live record: the task's own status has to admit the action (below),
// the three version counters the caller carried have to still be current, a
// real turn needs its live claim, and the operation key is the slot's own
// idempotency key either way. A roster could only have repeated what those
// already say, one read earlier and therefore staler.
func reserveRoundEffect(ctx context.Context, tx *sql.Tx, a workArgs, key []any) (any, error) {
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
