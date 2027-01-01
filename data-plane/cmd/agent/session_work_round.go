// A regular round keeps no inventory of its own. The monitor walks the live
// records with the calls a reader already has — task_list for the planned and
// the running work, then turn_list(open) on each of them — and each walk ends
// on its own keyset cursor. Only the existing turn claim and dispatch ledger
// can authorize a worker handover, so a lost reply can be read again even after
// the monitor process changes: the round re-reads from the first page rather
// than resuming a stored one (2026-12-14, sp_work_round_item retired).
//
// What is durable here is the reservation ledger an earlier image wrote: the
// operation keys this slot handed out (sp_work_round_effect), the permission
// each was issued under (sp_work_round_permit) and the receipt the receiving
// turn recorded. That is what monitor_round_inspect reads back. Nothing adds to
// it any more: the call that reserved a key asked the monitor's own row whether
// its run was the selected one, and that row is gone
// (workSchemaVersionNoMonitorRow), so an assignment is authorized where every
// other one is — by the turn's claim, in turn_dispatch and turn_send.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

const roundInspect = "monitor_round_inspect"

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

// roundLedgerEmpty reports whether an earlier image left this slot no
// reservation to read. An unreadable slot is not empty: hiding the read there
// would hide a reservation a restart has to reconcile.
func (s *managerWorkDB) roundLedgerEmpty(ctx context.Context) bool {
	return s.listingFact(ctx, func(ctx context.Context, tx *sql.Tx) (bool, error) {
		present, err := workTableExists(ctx, tx, "sp_work_round_effect")
		if err != nil || !present {
			return !present, err
		}
		var empty bool
		err = tx.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT 1 FROM sp_work_round_effect)").Scan(&empty)
		return empty, err
	})
}

func isRoundTool(name string) bool { return name == roundInspect }

func roundDefinitions() []map[string]any {
	str := map[string]any{"type": "string"}
	integer := map[string]any{"type": "integer", "minimum": 0}
	return []map[string]any{{
		"name":        roundInspect,
		"description": "Read back the reservations an earlier image handed out on this slot and what became of each; no new ones are made: the operation key, the permission it was issued under, and whether the receiving turn recorded a receipt. Spans every run on purpose, which is what a restart reconciles against. Page with after_id and after_turn_id; no next_cursor means the last page.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"limit": integer, "after_id": str, "after_turn_id": integer,
		}, "required": []string{}, "additionalProperties": false},
	}}
}

func validateRound(a workArgs) error {
	if a.Limit < 0 || a.Limit > workListLimitMax {
		return workFail("invalid_argument", "invalid batch size")
	}
	// inspect pages the reservation ledger by the two ids of the row the
	// previous page ended on — the same cursor shape the record calls use.
	if (a.AfterID != "" && !workID.MatchString(a.AfterID)) || (a.AfterTurnID != nil && *a.AfterTurnID < 0) {
		return workFail("invalid_argument", "invalid page cursor")
	}
	return nil
}

// runRound serves the one call a round still has, which reads the reservation
// ledger and consults nothing else.
func runRound(ctx context.Context, tx *sql.Tx, caller workCaller, a workArgs) (any, error) {
	if caller.lane != laneMonitor {
		return nil, workFail("conflict", "requires the monitor lane")
	}
	return inspectRound(ctx, tx, a)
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
// collected, so filtering by a run would hide exactly the rows it exists to
// surface.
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
//
// The evidence is the slot's own records, not a note beside them: the key an
// earlier round reserved for exactly this task, turn and target
// (sp_work_round_effect), and the absence of a worker receipt on any turn that
// carries it (sp_work_turn_admin.ticket). A receipt is proof the hop did land,
// so a reservation that has one is never retried. The proof id is consumed once
// by the retry ledger below, which is what keeps one refusal from granting two
// sends.
func consumeRoundRefusal(ctx context.Context, tx *sql.Tx, a workArgs, origin int64) (bool, error) {
	if !workID.MatchString(a.ProofID) {
		return false, workFail("invalid_argument", "invalid nonacceptance proof id")
	}
	var key string
	err := tx.QueryRowContext(ctx, `SELECT e.operation_key FROM sp_work_round_effect e
 WHERE e.task=? AND e.turn=? AND e.action='assign' AND e.target=?
 AND NOT EXISTS(SELECT 1 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
  WHERE t.task_id=e.task AND a.operation_key=e.operation_key AND coalesce(a.ticket,'')!='')`,
		a.TaskID, origin, a.OperationTarget).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return false, workFail("conflict", "reconcile the exact reservation and existing worker receipts first")
	}
	if err != nil {
		return false, err
	}
	res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_round_retry VALUES(?,?,?)", key, a.ProofID, *a.ExpectedBookVersion)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// guardRoundDispatch stands between a reservation an earlier image left behind
// and a second send of the same assignment. Bind registration-only work to its
// first real assignment turn, and let the reserved key out again only on a
// recorded refusal.
//
// The permission itself can no longer be current. It named a run of the
// monitor's own row, and this image keeps no such row, so what remains is the
// path that never read it: the receiver refused, nothing carries a receipt, and
// one proof grants one send. A task with no reservation is not affected at all.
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
	err := tx.QueryRowContext(ctx, `SELECT e.operation_key,e.target,p.linked_turn
  FROM sp_work_round_effect e JOIN sp_work_round_permit p ON p.operation_key=e.operation_key
  WHERE e.task=? AND e.turn=? AND e.action='assign'`, a.TaskID, origin).Scan(&key, &target, &linked)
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
	granted := false
	if a.Observed == "not_accepted" && a.ProofID != "" && a.ExpectedBookVersion != nil && key == a.OperationKey && target == a.OperationTarget {
		_, book, err := workGuards(ctx, tx, a.TaskID)
		if err != nil {
			return err
		}
		if book != *a.ExpectedBookVersion {
			return workFail("conflict", "approval record changed")
		}
		if granted, err = consumeRoundRefusal(ctx, tx, a, origin); err != nil {
			return err
		}
	}
	if !granted {
		return workFail("conflict", "this assignment was already reserved; reconcile it with the worker before dispatch")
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
		// The selection row is the whole answer: no row for this task means no
		// parent holds it.
		return "", nil
	}
	// A slot without the selection table predates the direct writer. There is
	// no official record to read and the retired bookkeeping is not an
	// authority, so the answer is a refusal rather than "nobody holds it" —
	// guessing "free" here is exactly how a monitor would be handed a send on a
	// task a person is carrying.
	return "", workFail("conflict",
		"this slot has no direct-selection record ("+directClaimTool+" installs it); "+
			"reconcile the slot before a round acts on it")
}
