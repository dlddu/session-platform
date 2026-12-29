// Direct: the one task a manager's parent lane may write itself (AC-N17).
//
// AC-N11 put the records in one lane's hands. The parent reads them and hands
// work over with lane_ask; the monitor writes. That is right for the general
// case — the parent is a person's conversation and must not block — but it is
// wrong for the case a person asks for by name: "진행해줘, 끝까지 봐줘". There
// the person is sitting in front of the parent lane, the work is one task, and
// every step of it went through a second lane's queue: hand over, wait for a
// receipt, poll the receipt, read the record the other lane wrote. Each hop
// added a state nobody wanted ("accepted, outcome unknown") to a conversation
// that was supposed to be immediate.
//
// So one task at a time can be moved into the parent's own hands. Not by
// relaxing the boundary — by *moving* it:
//
//	task_direct_claim    takes the writer role for one named task, and answers
//	                     with everything already in flight on it so the parent
//	                     continues that work rather than starting it again.
//	task_direct_release  hands it back, and the monitor's own round picks it up.
//	task_direct_get      says who holds what. The monitor reads this to know
//	                     which task is not its to touch this round.
//
// Four properties are the whole point, and each is enforced rather than
// described:
//
//   - **One writer.** While a direct hold is in place, the task-scoped writes
//     it unlocks are refused *for that task* on the monitor lane and allowed
//     on the parent lane. The right moves; it is never held twice. Every other
//     task is exactly as it was: the monitor keeps writing them and the parent
//     still cannot.
//   - **One direct hold.** A partial unique index makes "at most one direct
//     hold on this slot" a database constraint, not a Go check — the same
//     two-layer discipline the transition fence uses
//     (session_work_transitions.go).
//   - **Inheritance, not restart.** A claim reissues the claim token of every
//     open turn on the task and answers with what each turn's dispatch record
//     already says. The parent inherits an assignment that has already left
//     rather than sending it twice; the dispatch itself is never rewound, so
//     the record keeps saying what happened.
//   - **Return is recorded.** Release is a compare-and-swap on the direct
//     hold's own version, it bumps the generation, and the released row stays
//     — so "who held this, from when, until when, and why they let go"
//     survives the next claim instead of being overwritten by it.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// workDirectDDL is additive on purpose, and there is no schema version bump
// with it. An image without this file simply has no sp_work_direct: it opens
// the database, ignores the table and keeps the AC-N11 boundary it already
// enforced — a parent lane with no write tools at all, which is the *closed*
// side of this change. So a rollback loses the direct path and cannot lose a
// record, which is why this one does not need the fence a status change needed
// (session_work.go, workSchemaVersionStatusFence).
//
// The released rows stay. A direct hold is a thing that happened to a task,
// and the generation only means something if the row it came from is still
// there — so the key is the pair, one row per episode, and claiming a task
// again appends the next generation rather than writing over the one that was
// handed back.
// "Who held this, from when, until when and why they let go" is readable for
// every generation a task has had (task_direct_get with a task_id).
const workDirectDDL = `
CREATE TABLE IF NOT EXISTS sp_work_direct (
  task_id TEXT NOT NULL,
  generation INTEGER NOT NULL,
  selection_id TEXT NOT NULL,
  holder_lane TEXT NOT NULL,
  holder_incarnation TEXT NOT NULL,
  basis TEXT NOT NULL,
  version INTEGER NOT NULL,
  state TEXT NOT NULL,
  opened_at TEXT NOT NULL,
  released_at TEXT,
  release_reason TEXT,
  release_next_action TEXT,
  PRIMARY KEY (task_id, generation)
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_direct_one_held ON sp_work_direct (state)
 WHERE state='held';`

const (
	directClaimTool   = "task_direct_claim"
	directReleaseTool = "task_direct_release"
	directGetTool     = "task_direct_get"

	// directStateHeld/Released are the two states a direct-hold row is in.
	// Held is the one the unique index counts, so there is never a second.
	directStateHeld     = "held"
	directStateReleased = "released"

	// directBasisMax bounds the person's own words for taking this task on. It
	// is a reason, not a transcript — the same bound the handover's request has
	// for the same reason (session_work_lane.go).
	directBasisMax = 4096
	// directNoteMax bounds the release's reason and next action.
	directNoteMax = 1024
)

// directUnlockedWrites are the record writes a direct hold moves from the
// monitor lane to the parent lane, for the directly held task only.
//
// They are exactly the calls the direct path needs and nothing adjacent:
// take a turn and record what was passed to the worker (turn_append,
// turn_patch), record the outside action before making it (turn_dispatch),
// move the task's own state and its metadata (task_put), and keep the cursors
// and approval scope beside it (task_book_put). Collecting the worker's result
// needs no new call at all — the receipt path already reads the *calling*
// lane's own turn (session_work_remote_receipt.go), so a parent that wrote to
// a worker inside its own turn is the lane that can prove what came back.
var directUnlockedWrites = []string{
	"task_put", "turn_append", "turn_patch", "turn_dispatch", turnSendTool, turnCollectTool, taskBookPutTool,
	taskCompletionVerdictTool, taskReviewOpenTool, taskReviewReturnTool, taskReviewResumeTool, taskReviewCompleteTool,
}

func isDirectUnlockedWrite(name string) bool { return containsString(directUnlockedWrites, name) }

func isDirectTool(name string) bool {
	switch name {
	case directClaimTool, directReleaseTool, directGetTool:
		return true
	}
	return false
}

// directMutates names the two direct calls that write. task_direct_get reads.
func directMutates(name string) bool {
	return name == directClaimTool || name == directReleaseTool
}

// workDirect is one direct-hold row as a caller reads it.
type workDirect struct {
	TaskID            string  `json:"task_id"`
	SelectionID       string  `json:"selection_id"`
	HolderLane        string  `json:"holder_lane"`
	HolderIncarnation string  `json:"holder_incarnation"`
	Basis             string  `json:"basis"`
	Generation        int64   `json:"generation"`
	Version           int64   `json:"version"`
	State             string  `json:"state"`
	OpenedAt          string  `json:"opened_at"`
	ReleasedAt        *string `json:"released_at"`
	ReleaseReason     *string `json:"release_reason"`
	ReleaseNextAction *string `json:"release_next_action"`
}

// directInflightTurn is one open turn the claim hands over: the turn, whether
// somebody had taken it, the reissued proof that it is now this lane's, and
// what its dispatch record already says went out.
//
// ClaimToken is the inheritance. Reissuing it is what makes the handover a
// single-writer transfer rather than two writers with one token each: the
// monitor's token stops working the moment the parent's is minted, and the
// turn keeps its started_at, so the time it was taken is not rewritten into
// the time it was taken over.
type directInflightTurn struct {
	TurnID          int64   `json:"turn_id"`
	Ticket          *string `json:"ticket"`
	SessionSeq      *int64  `json:"session_seq"`
	StartedAt       *string `json:"started_at"`
	HadClaim        bool    `json:"had_claim"`
	ClaimToken      string  `json:"claim_token,omitempty"`
	OperationKey    *string `json:"operation_key"`
	OperationTarget *string `json:"operation_target"`
	DispatchState   *string `json:"dispatch_state"`
}

func directToolDefinitions(lane string) []map[string]any {
	// The monitor is offered the read and nothing else: it has to know which
	// task is not its to write this round, and it is never the lane a person
	// selects. A manager running a single lane is offered none of the three —
	// it already writes every record, so a call whose only answer could be
	// "there is no other lane" is one the model should not be shown
	// (session_work_lane.go says the same about the handover).
	if lane == "" {
		return nil
	}
	str := func() map[string]any { return map[string]any{"type": "string"} }
	get := map[string]any{
		"name": directGetTool,
		"description": "Which task, if any, this manager's parent lane holds the writer role for, and the record of the last one it held. " +
			"Call it with no task_id for the direct hold that is in place now (state is absent when none is); call it with a task_id for that task's own direct-hold history, " +
			"held or released. The monitor reads this to know which task is not its to write this round — a refusal on a write says the same thing, " +
			"but reading it first means not having to be refused to find out. Reading changes nothing and grants nothing.",
		// The empty required list is not decoration: every definition's schema is
		// read for one (checkWorkFields, session_work.go), and the only call
		// here that requires nothing still has to say so.
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"task_id": str()},
			"required": []string{}, "additionalProperties": false},
	}
	if lane != laneParent {
		return []map[string]any{get}
	}
	return []map[string]any{
		{
			"name": directClaimTool,
			"description": "Takes the writer role for ONE task, because the person in front of you asked for that task to be carried through here rather than handed to the monitor. " +
				"While you hold it, " + fmt.Sprintf("%v", directUnlockedWrites) + " are yours for this task and refused for the monitor; every other task is unchanged — still the monitor's to write and not yours. " +
				"The answer is what is already in flight, so you continue that work instead of starting it again: each open turn comes back with a reissued claim_token (the monitor's stops working) " +
				"and with whatever its dispatch record already says left, so an assignment that has gone out is not sent twice. " +
				"expected_version is the task version you read (zero plus a planned task payload creates and selects it atomically), selection_id names this selection in your own bookkeeping, and basis is why the person chose it. " +
				"request_id replays the original answer, so a lost reply costs a repeated call and never a second generation. " +
				"One direct hold is in place at a time: claiming while another task is held is a conflict naming it. This grants no approval, no tool and no merge — it decides which lane writes one task's records.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(), "selection_id": str(),
				"expected_version": map[string]any{"type": "integer", "minimum": 0},
				"task":             directNewTaskSchema(),
				"basis": map[string]any{"type": "string",
					"description": fmt.Sprintf("Why this task is being carried here, in the person's words where they gave them (1..%d characters).", directBasisMax)},
			}, "required": []string{"task_id", "request_id", "selection_id", "expected_version", "basis"},
				"additionalProperties": false},
		},
		{
			"name": directReleaseTool,
			"description": "Hands the writer role for the directly held task back to the monitor lane, which picks it up on its own round. " +
				"Call it when the person's request is done, when they switch to something else, and when what is left needs a call a direct hold does not unlock — deleting the task, " +
				"or handing off on their explicit request. expected_direct_version is the version task_direct_claim or " + directGetTool + " returned, so of two calls holding the same value one succeeds. " +
				"reason and next_action are recorded on the row, which stays readable after the release: the next claim raises the generation rather than overwriting who held it before. " +
				"The answer carries open_turns — the turns still unfinished, with the seq and dispatch record of each — which is the handover note to put in your final report. " +
				"Releasing ends nothing else — an open turn stays open, a dispatch that went out stays recorded, and no request is cancelled by it.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(),
				"expected_direct_version": map[string]any{"type": "integer", "minimum": 1},
				"reason":                  str(), "next_action": str(),
			}, "required": []string{"task_id", "request_id", "expected_direct_version", "reason", "next_action"},
				"additionalProperties": false},
		},
		get,
	}
}

// heldDirect reads the one direct hold in place, if there is one.
func heldDirect(ctx context.Context, tx *sql.Tx) (*workDirect, error) {
	return scanDirect(tx.QueryRowContext(ctx, directSelect+" WHERE state=?", directStateHeld))
}

// directOf reads one task's current direct hold — its newest generation,
// whatever state that one is in. A task that has never been held directly has
// none, which is not an error. Older generations are history and are read by
// directHistory.
func directOf(ctx context.Context, tx *sql.Tx, taskID string) (*workDirect, error) {
	return scanDirect(tx.QueryRowContext(ctx,
		directSelect+" WHERE task_id=? ORDER BY generation DESC LIMIT 1", taskID))
}

// directHistory is every generation a task has been held under, oldest first.
// This is what makes a release a record rather than a step: the next claim is
// a new row beside it, so a person asking "who carried this, and what did each
// of them hand back" is answered from the rows themselves.
func directHistory(ctx context.Context, tx *sql.Tx, taskID string) ([]workDirect, error) {
	rows, err := tx.QueryContext(ctx, directSelect+" WHERE task_id=? ORDER BY generation", taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := []workDirect{}
	for rows.Next() {
		var hold workDirect
		if err := rows.Scan(&hold.TaskID, &hold.SelectionID, &hold.HolderLane, &hold.HolderIncarnation,
			&hold.Basis, &hold.Generation, &hold.Version, &hold.State, &hold.OpenedAt,
			&hold.ReleasedAt, &hold.ReleaseReason, &hold.ReleaseNextAction); err != nil {
			return nil, err
		}
		history = append(history, hold)
	}
	return history, rows.Err()
}

const directSelect = `SELECT task_id,selection_id,holder_lane,holder_incarnation,basis,generation,version,state,
 opened_at,released_at,release_reason,release_next_action FROM sp_work_direct`

func scanDirect(row *sql.Row) (*workDirect, error) {
	var hold workDirect
	err := row.Scan(&hold.TaskID, &hold.SelectionID, &hold.HolderLane, &hold.HolderIncarnation,
		&hold.Basis, &hold.Generation, &hold.Version, &hold.State, &hold.OpenedAt,
		&hold.ReleasedAt, &hold.ReleaseReason, &hold.ReleaseNextAction)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &hold, nil
}

// checkDirectWrite is the boundary itself, run inside the write's own
// transaction for every record write that names one task.
//
// It is in the transaction rather than in front of the arguments because,
// unlike the lane check it sits beside (manager_work_db_mcp.go), the answer depends
// on which task the call names and on what the database says about it — and a
// decision read outside the transaction that writes could be stale by the time
// the write landed. The lane check still runs first and still refuses the
// calls no direct hold unlocks, so an argument is only ever read once the
// lane could have made this call at all.
func checkDirectWrite(ctx context.Context, tx *sql.Tx, caller workCaller, name string, a workArgs) error {
	taskID := workNamedTask(name, a)
	if taskID == "" || caller.lane == "" {
		// A manager running a single lane owns every record; there is no other
		// lane for a direct hold to move anything to (directToolDefinitions).
		return nil
	}
	hold, err := directOf(ctx, tx, taskID)
	if err != nil {
		return err
	}
	held := hold != nil && hold.State == directStateHeld
	switch caller.lane {
	case laneParent:
		if !held && registersWorkTask(name, a) {
			if *a.Task.Status != workStatusPlanned {
				return workFail("invalid_argument", "a task this parent lane creates starts planned: "+
					"the monitor's round assigns it and moves it from there")
			}
			return nil
		}
		if !held {
			return workFail("conflict", name+" writes a work record, which is the monitor lane's by default: "+
				"this parent lane may create a planned task (task_put with expected_version 0) and write the one task a person has selected for it. "+
				"Take that selection with "+directClaimTool+" (it answers with what is already in flight so you continue it), "+
				"or hand this task to the monitor with "+laneAskTool)
		}
		if !isDirectUnlockedWrite(name) {
			return workFail("conflict", name+" is not one of the calls a direct hold unlocks ("+
				fmt.Sprintf("%v", directUnlockedWrites)+"): deleting a task retires its id for good. Hand the task back with "+directReleaseTool+" and the monitor's round takes it from there")
		}
	case laneMonitor:
		if held {
			return workFail("conflict", name+" is refused on this task while the parent lane holds it: "+
				"a person selected it to be carried through the conversation, so it has one writer and that is not you (selection_id "+
				hold.SelectionID+", generation "+fmt.Sprint(hold.Generation)+"). Every other task is yours as before — "+
				"read "+directGetTool+" to see which one this is, skip it this round, and do not re-send anything you already handed over on it")
		}
	}
	return nil
}

// registersWorkTask reports a task_put that can only create. expected_version 0
// never matches a stored task (putWorkTask), so letting the parent lane make
// this call without a direct hold gives it no way to change a task the monitor
// is already moving.
func registersWorkTask(name string, a workArgs) bool {
	return name == "task_put" && *a.ExpectedVersion == 0
}

// workNamedTask is the one task a call is about, or "" for a call that names
// none. A direct hold decides who writes one task, so a call that is not
// about one task is not something a direct hold can move — which is why the
// monitor's own rows and the cancellation scan are not in
// directUnlockedWrites.
func workNamedTask(name string, a workArgs) string {
	switch name {
	case "task_put", "task_delete":
		return a.ID
	case "turn_append", "turn_patch", "turn_dispatch", turnSendTool, turnCollectTool, taskBookPutTool,
		taskCompletionVerdictTool,
		taskReviewOpenTool, taskReviewReturnTool, taskReviewResumeTool, taskReviewCompleteTool,
		sessionCleanupDeleteTool, sessionCleanupRetainTool:
		return a.TaskID
	}
	return ""
}

func validateDirect(name string, a workArgs) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if !workID.MatchString(a.TaskID) && !(name == directGetTool && a.TaskID == "") {
		return bad("task_id must be 1..128 letters, digits, _ or -")
	}
	switch name {
	case directClaimTool:
		if !workID.MatchString(a.SelectionID) {
			return bad("selection_id must be 1..128 letters, digits, _ or -")
		}
		if a.ExpectedVersion == nil || *a.ExpectedVersion < 0 {
			return bad("expected_version must be the task version you read")
		}
		if *a.ExpectedVersion == 0 {
			if err := validateWorkTaskInput(a.Task); err != nil {
				return err
			}
			if *a.Task.Status != workStatusPlanned {
				return bad("a new direct task starts planned")
			}
		} else if a.Task != nil {
			return bad("task is only accepted when creating")
		}
		if l := len(a.Basis); l == 0 || l > directBasisMax {
			return bad(fmt.Sprintf("basis must be 1..%d characters", directBasisMax))
		}
	case directReleaseTool:
		if a.ExpectedDirectVersion == nil || *a.ExpectedDirectVersion < 1 {
			return bad("expected_direct_version must be the version the direct hold carries")
		}
		if l := len(a.Reason); l == 0 || l > directNoteMax {
			return bad(fmt.Sprintf("reason must be 1..%d characters", directNoteMax))
		}
		if l := len(a.NextAction); l == 0 || l > directNoteMax {
			return bad(fmt.Sprintf("next_action must be 1..%d characters", directNoteMax))
		}
	}
	return nil
}

// runDirectTool is the three calls. Only the parent lane reaches claim and
// release; the lane check in front of the arguments has already refused the
// monitor and a single-lane manager by name (manager_work_db_mcp.go).
func runDirectTool(ctx context.Context, tx *sql.Tx, caller workCaller, name string, a workArgs, now time.Time) (any, error) {
	switch name {
	case directGetTool:
		return readDirect(ctx, tx, a)
	case directClaimTool:
		return claimDirect(ctx, tx, caller, a, now)
	default:
		return releaseDirect(ctx, tx, a, now)
	}
}

func readDirect(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	// Asked with no task_id, this is the monitor's round-opening question: which
	// one task, if any, is not mine this round. Asked about a task, it is the
	// whole story of that task's selections — the current generation, and every
	// one before it with what its holder handed back.
	if a.TaskID == "" {
		hold, err := heldDirect(ctx, tx)
		if err != nil {
			return nil, err
		}
		// A read answers "nothing is held" rather than not_found: no direct hold
		// is the ordinary state of this slot, and reporting it as a missing record
		// would send a monitor looking for a bug every round.
		return map[string]any{"direct": hold, "unlocks": directUnlockedWrites}, nil
	}
	history, err := directHistory(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	var current *workDirect
	if len(history) > 0 {
		current = &history[len(history)-1]
	}
	reply := map[string]any{"direct": current, "history": history, "unlocks": directUnlockedWrites}
	if current != nil && current.State == directStateHeld {
		waits, err := directReceipts(ctx, tx)
		if err != nil {
			return nil, err
		}
		reply["waiting_for_worker"] = waits
		inflight, err := openDirectTurns(ctx, tx, current.TaskID)
		if err != nil {
			return nil, err
		}
		reply["inflight"] = inflight
		var kind, detail string
		var turn int64
		err = tx.QueryRowContext(ctx, "SELECT turn_id,kind,detail FROM sp_work_direct_event WHERE task_id=? AND generation=? ORDER BY rowid DESC LIMIT 1", current.TaskID, current.Generation).Scan(&turn, &kind, &detail)
		if err == nil {
			reply["last_event"] = map[string]any{"turn_id": turn, "kind": kind, "detail": detail}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return reply, nil
}

// claimDirect takes the writer role for one task and answers with what is
// already in flight on it.
func claimDirect(ctx context.Context, tx *sql.Tx, caller workCaller, a workArgs, now time.Time) (any, error) {
	version, owned, err := workTaskVersionOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if !owned && *a.ExpectedVersion == 0 {
		a.ID = a.TaskID
		if _, err := putWorkTask(ctx, tx, a, now); err != nil {
			return nil, err
		}
	} else if !owned {
		return nil, workFail("not_found", "this slot has no work task with that id")
	}
	if version != *a.ExpectedVersion {
		return nil, workFail("conflict", fmt.Sprintf(
			"expected_version does not match: this task is at version %d. Read it again with task_get — "+
				"a selection is made on the task the person is actually looking at", version))
	}
	existing, err := directOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if other, err := heldDirect(ctx, tx); err != nil {
		return nil, err
	} else if other != nil && other.TaskID != a.TaskID {
		return nil, workFail("conflict", "this parent lane already holds task "+other.TaskID+
			" (selection_id "+other.SelectionID+"): one task is carried at a time. Hand that one back with "+
			directReleaseTool+" first — releasing it ends nothing on it, and the monitor's round takes it from there")
	}
	if existing != nil && existing.State == directStateHeld {
		// Already held on this task. A re-claim under the same selection is the
		// same selection, and write idempotency above has already handled the
		// same request_id; a *different* selection on a task that is still held
		// is refused rather than quietly renamed, because the generation and the
		// release record are what say which selection did what.
		if existing.SelectionID != a.SelectionID {
			return nil, workFail("conflict", "this task is already held under selection_id "+existing.SelectionID+
				" at generation "+fmt.Sprint(existing.Generation)+". Hand it back with "+directReleaseTool+
				" before taking it again under another selection")
		}
		// A re-claim from a different incarnation is the restart: the parent lane
		// came back without the tokens it had minted, and the same selection is
		// being picked up where it was left. The row is made to name the holder
		// that is actually there — otherwise "who holds this" would keep naming
		// a pod that is gone — and its version moves with it, so a release held
		// over from before the restart is refused rather than applied to a
		// holder it was not read from. The generation does not move: the person
		// chose this task once, and a restart is not a second choice.
		if existing.HolderIncarnation != caller.incarnation {
			if _, err := tx.ExecContext(ctx,
				"UPDATE sp_work_direct SET holder_incarnation=?, version=version+1 WHERE task_id=? AND generation=? AND state=?",
				caller.incarnation, a.TaskID, existing.Generation, directStateHeld); err != nil {
				return nil, err
			}
			existing.HolderIncarnation = caller.incarnation
			existing.Version++
		}
		inflight, err := inheritDirectTurns(ctx, tx, a.TaskID, laneParent, now)
		if err != nil {
			return nil, err
		}
		return directAnswer(ctx, tx, existing, a.TaskID, inflight, true)
	}
	generation := int64(1)
	if existing != nil {
		generation = existing.Generation + 1
	}
	hold := &workDirect{
		TaskID: a.TaskID, SelectionID: a.SelectionID, HolderLane: caller.lane,
		HolderIncarnation: caller.incarnation, Basis: a.Basis, Generation: generation,
		Version: 1, State: directStateHeld, OpenedAt: workNow(now),
	}
	// A plain INSERT of the next generation, so the unique partial index is what
	// refuses a second direct hold even if the read above raced with another
	// writer on the same connection. The constraint is the guarantee; the read
	// is the message. Nothing is updated in place: the generation that was
	// handed back keeps its own row and its own release note.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_direct
		 (task_id,generation,selection_id,holder_lane,holder_incarnation,basis,version,state,opened_at,
		  released_at,release_reason,release_next_action)
		 VALUES (?,?,?,?,?,?,?,?,?,NULL,NULL,NULL)`,
		hold.TaskID, hold.Generation, hold.SelectionID, hold.HolderLane, hold.HolderIncarnation,
		hold.Basis, hold.Version, hold.State, hold.OpenedAt); err != nil {
		return nil, err
	}
	inflight, err := inheritDirectTurns(ctx, tx, a.TaskID, laneMonitor, now)
	if err != nil {
		return nil, err
	}
	return directAnswer(ctx, tx, hold, a.TaskID, inflight, false)
}

// inheritDirectTurns is the handover. Every open turn on the task comes back
// with what it already is — the seq it was accepted at, whether somebody had
// taken it, and what its dispatch record says went out — and a turn that was
// taken gets a fresh claim token so the lane that now holds the task is the
// lane that can act on it.
//
// started_at is not touched. It says when the turn was taken, and rewriting it
// to the time of the handover would turn an assignment already running into
// one that looks like it just started.
func inheritDirectTurns(ctx context.Context, tx *sql.Tx, taskID, previousLane string, now time.Time) ([]directInflightTurn, error) {
	if err := rememberDirectSources(ctx, tx, taskID, previousLane); err != nil {
		return nil, err
	}
	inflight, err := openDirectTurns(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	for i := range inflight {
		if !inflight[i].HadClaim {
			continue
		}
		token, err := newClaimToken()
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE sp_work_turn_claim SET claim_token=?, claimed_at=? WHERE turn_id=?",
			token, workNow(now), inflight[i].TurnID); err != nil {
			return nil, err
		}
		inflight[i].ClaimToken = token
	}
	return inflight, nil
}

// openDirectTurns reads the task's unfinished turns and what each one already
// is, minting nothing. It is what a claim inherits and what a release hands
// back, and the two differ only in whether a token follows — so a release can
// say which turns are still open without taking them.
func openDirectTurns(ctx context.Context, tx *sql.Tx, taskID string) ([]directInflightTurn, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT t.id,a.ticket,t.session_seq,t.started_at,c.turn_id IS NOT NULL,
		        a.operation_key,a.operation_target,a.dispatch_state
		 FROM sp_work_turns t
		 LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
		 LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id
		 WHERE t.task_id=? AND t.ended_at IS NULL ORDER BY t.id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	open := []directInflightTurn{}
	for rows.Next() {
		var turn directInflightTurn
		if err := rows.Scan(&turn.TurnID, &turn.Ticket, &turn.SessionSeq, &turn.StartedAt, &turn.HadClaim,
			&turn.OperationKey, &turn.OperationTarget, &turn.DispatchState); err != nil {
			return nil, err
		}
		open = append(open, turn)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return open, nil
}

// directAnswer is what a claim returns: the direct hold, the counters the
// parent has to hold for its first write, and the work already in flight.
func directAnswer(ctx context.Context, tx *sql.Tx, hold *workDirect, taskID string,
	inflight []directInflightTurn, replayedSelection bool) (any, error) {
	turnVersion, bookVersion, err := workGuards(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	task, err := readWorkTask(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"direct": hold, "task": task,
		"turn_version": turnVersion, "book_version": bookVersion,
		"inflight": inflight, "unlocks": directUnlockedWrites,
		"already_held": replayedSelection,
	}, nil
}

// releaseDirect hands the task back under a compare-and-swap on the direct
// hold's own version. The row stays, so the next claim raises the generation
// rather than erasing who held it before and why they let go.
func releaseDirect(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	hold, err := directOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if hold == nil {
		return nil, workFail("not_found", "no direct hold was ever taken on that task")
	}
	if hold.State != directStateHeld {
		return nil, workFail("conflict", "that direct hold was already released at "+
			derefOr(hold.ReleasedAt, "an unrecorded time")+" (generation "+fmt.Sprint(hold.Generation)+
			"); the monitor lane writes this task. Releasing twice would record a return that did not happen")
	}
	result, err := tx.ExecContext(ctx,
		`UPDATE sp_work_direct SET state=?, version=version+1, released_at=?, release_reason=?, release_next_action=?
		 WHERE task_id=? AND generation=? AND state=? AND version=?`,
		directStateReleased, workNow(now), a.Reason, a.NextAction, a.TaskID, hold.Generation,
		directStateHeld, *a.ExpectedDirectVersion)
	if err != nil {
		return nil, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed != 1 {
		return nil, workFail("conflict", fmt.Sprintf(
			"expected_direct_version does not match: this direct hold is at version %d. Read it again with %s — "+
				"the version moves when the selection does", hold.Version, directGetTool))
	}
	released, err := directOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	// What is still open goes back with the release, because the handover note
	// the parent owes is made of exactly this: which turns were left running,
	// at which seq, and what each one's dispatch record says already went out.
	// No token comes with it — releasing is not taking, and the lane that picks
	// this task up next takes the turns the way any lane takes a turn
	// (turn_patch, session_work_turns.go). Reading it here rather than making
	// the parent ask again is what keeps "I handed it back" and "here is what
	// was in flight when I did" from being two different answers.
	if err := rememberDirectSources(ctx, tx, a.TaskID, laneParent); err != nil {
		return nil, err
	}
	open, err := openDirectTurns(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"direct": released, "released": true, "open_turns": open}, nil
}

func derefOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

// directRefusesHandover reports why a named task may not also be handed to the
// monitor, or "" when it may. It is the other half of checkDirectWrite: that
// one keeps the monitor from writing a selected task, and this one keeps the
// parent from asking it to.
//
// It only answers about a task the caller named. A handover that names no task
// cannot be checked against one, and this does not guess — the skill contract
// is what asks for the id, and a request that withholds it is a request this
// code cannot tell apart from one about something else.
func (s *managerWorkDB) directRefusesHandover(ctx context.Context, taskID string) (string, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return "", err
	}
	var hold *workDirect
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		var readErr error
		hold, readErr = directOf(ctx, tx, taskID)
		return readErr
	}); err != nil {
		return "", err
	}
	if hold == nil || hold.State != directStateHeld {
		return "", nil
	}
	return "conflict: task " + taskID + " is the one you hold as selection_id " + hold.SelectionID +
		" (generation " + fmt.Sprint(hold.Generation) + "), so handing it to the monitor as well would put two lanes on one turn. " +
		"Write it here with " + fmt.Sprintf("%v", directUnlockedWrites) + ", or hand it back with " + directReleaseTool +
		" first and let the monitor's round take it", nil
}
