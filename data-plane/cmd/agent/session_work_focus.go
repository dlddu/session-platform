// Focus: the one task a manager's parent lane may write itself (AC-N16).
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
//	focus_claim    takes the writer role for one named task, and answers with
//	               everything already in flight on it so the parent continues
//	               that work rather than starting it again.
//	focus_release  hands it back, and the monitor's own round picks it up.
//	focus_get      says who holds what. The monitor reads this to know which
//	               task is not its to touch this round.
//
// Four properties are the whole point, and each is enforced rather than
// described:
//
//   - **One writer.** While a focus is held, the five record writes it unlocks
//     are refused *for that task* on the monitor lane and allowed on the
//     parent lane. The right moves; it is never held twice. Every other task
//     is exactly as it was: the monitor keeps writing them and the parent
//     still cannot.
//   - **One focus.** A partial unique index makes "at most one held focus on
//     this slot" a database constraint, not a Go check — the same two-layer
//     discipline the transition fence uses (session_work_transitions.go).
//   - **Inheritance, not restart.** A claim reissues the claim token of every
//     open turn on the task and answers with what each turn's dispatch record
//     already says. The parent inherits an assignment that has already left
//     rather than sending it twice; the dispatch itself is never rewound, so
//     the record keeps saying what happened.
//   - **Return is recorded.** Release is a compare-and-swap on the focus's own
//     version, it bumps the generation, and the released row stays — so "who
//     held this, from when, until when, and why they let go" survives the next
//     claim instead of being overwritten by it.
//
// What this deliberately does not do. It unlocks five calls and no more
// (focusUnlockedWrites): deleting a task retires its id for good, the
// monitoring rows and the cancellation one-off are not one task's, and the
// three review calls are where a person's judgement is recorded, which AC-N15
// entitles to the monitor. A parent that needs one of those releases the focus
// and hands the task back. And focus grants nothing outside this database: no
// approval, no tool, no merge, no session command. It decides which lane may
// write five records about one task.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// workFocusDDL is additive on purpose, and there is no schema version bump
// with it. An image without this file simply has no sp_work_focus: it opens
// the database, ignores the table and keeps the AC-N11 boundary it already
// enforced — a parent lane with no write tools at all, which is the *closed*
// side of this change. So a rollback loses the focused path and cannot lose a
// record, which is why this one does not need the fence a status change needed
// (session_work.go, workSchemaVersionStatusFence).
//
// The released rows stay. A focus is a thing that happened to a task, and the
// generation only means something if the row it came from is still there — so
// the key is the pair, one row per episode, and claiming a task again appends
// the next generation rather than writing over the one that was handed back.
// "Who held this, from when, until when and why they let go" is readable for
// every generation a task has had (focus_get with a task_id).
const workFocusDDL = `
CREATE TABLE IF NOT EXISTS sp_work_focus (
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
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_focus_one_held ON sp_work_focus (state)
 WHERE state='held';`

const (
	focusClaimTool   = "focus_claim"
	focusReleaseTool = "focus_release"
	focusGetTool     = "focus_get"

	// focusStateHeld/Released are the two states a focus row is in. Held is the
	// one the unique index counts, so there is never a second.
	focusStateHeld     = "held"
	focusStateReleased = "released"

	// focusBasisMax bounds the person's own words for taking this task on. It
	// is a reason, not a transcript — the same bound the handover's request has
	// for the same reason (session_work_lane.go).
	focusBasisMax = 4096
	// focusNoteMax bounds the release's reason and next action.
	focusNoteMax = 1024
)

// focusUnlockedWrites are the record writes a held focus moves from the
// monitor lane to the parent lane, for the focused task only.
//
// They are exactly the calls the focused path needs and nothing adjacent:
// take a turn and record what was passed to the worker (turn_append,
// turn_patch), record the outside action before making it (turn_dispatch),
// move the task's own state and its metadata (task_put), and keep the cursors
// and approval scope beside it (task_book_put). Collecting the worker's result
// needs no new call at all — the receipt path already reads the *calling*
// lane's own turn (session_work_remote_receipt.go), so a parent that wrote to
// a worker inside its own turn is the lane that can prove what came back.
var focusUnlockedWrites = []string{
	"task_put", "turn_append", "turn_patch", "turn_dispatch", taskBookPutTool,
}

func isFocusUnlockedWrite(name string) bool { return containsString(focusUnlockedWrites, name) }

func isFocusTool(name string) bool {
	switch name {
	case focusClaimTool, focusReleaseTool, focusGetTool:
		return true
	}
	return false
}

// focusMutates names the two focus calls that write. focus_get reads.
func focusMutates(name string) bool {
	return name == focusClaimTool || name == focusReleaseTool
}

// workFocus is one focus row as a caller reads it.
type workFocus struct {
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

// focusInflightTurn is one open turn the claim hands over: the turn, whether
// somebody had taken it, the reissued proof that it is now this lane's, and
// what its dispatch record already says went out.
//
// ClaimToken is the inheritance. Reissuing it is what makes the handover a
// single-writer transfer rather than two writers with one token each: the
// monitor's token stops working the moment the parent's is minted, and the
// turn keeps its started_at, so the time it was taken is not rewritten into
// the time it was taken over.
type focusInflightTurn struct {
	TurnID          int64   `json:"turn_id"`
	SessionSeq      *int64  `json:"session_seq"`
	StartedAt       *string `json:"started_at"`
	HadClaim        bool    `json:"had_claim"`
	ClaimToken      string  `json:"claim_token,omitempty"`
	OperationKey    *string `json:"operation_key"`
	OperationTarget *string `json:"operation_target"`
	DispatchState   *string `json:"dispatch_state"`
}

func focusToolDefinitions(lane string) []map[string]any {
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
		"name": focusGetTool,
		"description": "Which task, if any, this manager's parent lane holds the writer role for, and the record of the last one it held. " +
			"Call it with no task_id for the focus that is held now (state is absent when none is); call it with a task_id for that task's own focus history, " +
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
			"name": focusClaimTool,
			"description": "Takes the writer role for ONE task, because the person in front of you asked for that task to be carried through here rather than handed to the monitor. " +
				"While you hold it, " + fmt.Sprintf("%v", focusUnlockedWrites) + " are yours for this task and refused for the monitor; every other task is unchanged — still the monitor's to write and not yours. " +
				"The answer is what is already in flight, so you continue that work instead of starting it again: each open turn comes back with a reissued claim_token (the monitor's stops working) " +
				"and with whatever its dispatch record already says left, so an assignment that has gone out is not sent twice. " +
				"expected_version is the task version you read, selection_id names this selection in your own bookkeeping, and basis is why the person chose it. " +
				"request_id replays the original answer, so a lost reply costs a repeated call and never a second generation. " +
				"One focus is held at a time: claiming while another task is held is a conflict naming it. This grants no approval, no tool and no merge — it decides which lane writes five records about one task.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(), "selection_id": str(),
				"expected_version": map[string]any{"type": "integer", "minimum": 1},
				"basis": map[string]any{"type": "string",
					"description": fmt.Sprintf("Why this task is being carried here, in the person's words where they gave them (1..%d characters).", focusBasisMax)},
			}, "required": []string{"task_id", "request_id", "selection_id", "expected_version", "basis"},
				"additionalProperties": false},
		},
		{
			"name": focusReleaseTool,
			"description": "Hands the writer role for the focused task back to the monitor lane, which picks it up on its own round. " +
				"Call it when the person's request is done, when they switch to something else, and when what is left needs a call focus does not unlock — deleting the task, " +
				"or recording a decision only they can make (the three review calls). expected_focus_version is the version focus_claim or " + focusGetTool + " returned, so of two calls holding the same value one succeeds. " +
				"reason and next_action are recorded on the row, which stays readable after the release: the next claim raises the generation rather than overwriting who held it before. " +
				"The answer carries open_turns — the turns still unfinished, with the seq and dispatch record of each — which is the handover note to put in your final report. " +
				"Releasing ends nothing else — an open turn stays open, a dispatch that went out stays recorded, and no request is cancelled by it.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
				"task_id": str(), "request_id": str(),
				"expected_focus_version": map[string]any{"type": "integer", "minimum": 1},
				"reason":                 str(), "next_action": str(),
			}, "required": []string{"task_id", "request_id", "expected_focus_version", "reason", "next_action"},
				"additionalProperties": false},
		},
		get,
	}
}

// heldFocus reads the one held focus, if there is one.
func heldFocus(ctx context.Context, tx *sql.Tx) (*workFocus, error) {
	return scanFocus(tx.QueryRowContext(ctx, focusSelect+" WHERE state=?", focusStateHeld))
}

// focusOf reads one task's current focus — its newest generation, whatever
// state that one is in. A task that has never been focused has none, which is
// not an error. Older generations are history and are read by focusHistory.
func focusOf(ctx context.Context, tx *sql.Tx, taskID string) (*workFocus, error) {
	return scanFocus(tx.QueryRowContext(ctx,
		focusSelect+" WHERE task_id=? ORDER BY generation DESC LIMIT 1", taskID))
}

// focusHistory is every generation a task has been held under, oldest first.
// This is what makes a release a record rather than a step: the next claim is
// a new row beside it, so a person asking "who carried this, and what did each
// of them hand back" is answered from the rows themselves.
func focusHistory(ctx context.Context, tx *sql.Tx, taskID string) ([]workFocus, error) {
	rows, err := tx.QueryContext(ctx, focusSelect+" WHERE task_id=? ORDER BY generation", taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := []workFocus{}
	for rows.Next() {
		var focus workFocus
		if err := rows.Scan(&focus.TaskID, &focus.SelectionID, &focus.HolderLane, &focus.HolderIncarnation,
			&focus.Basis, &focus.Generation, &focus.Version, &focus.State, &focus.OpenedAt,
			&focus.ReleasedAt, &focus.ReleaseReason, &focus.ReleaseNextAction); err != nil {
			return nil, err
		}
		history = append(history, focus)
	}
	return history, rows.Err()
}

const focusSelect = `SELECT task_id,selection_id,holder_lane,holder_incarnation,basis,generation,version,state,
 opened_at,released_at,release_reason,release_next_action FROM sp_work_focus`

func scanFocus(row *sql.Row) (*workFocus, error) {
	var focus workFocus
	err := row.Scan(&focus.TaskID, &focus.SelectionID, &focus.HolderLane, &focus.HolderIncarnation,
		&focus.Basis, &focus.Generation, &focus.Version, &focus.State, &focus.OpenedAt,
		&focus.ReleasedAt, &focus.ReleaseReason, &focus.ReleaseNextAction)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &focus, nil
}

// checkFocusWrite is the boundary itself, run inside the write's own
// transaction for every record write that names one task.
//
// It is in the transaction rather than in front of the arguments because,
// unlike the lane check it sits beside (session_db_mcp.go), the answer depends
// on which task the call names and on what the database says about it — and a
// decision read outside the transaction that writes could be stale by the time
// the write landed. The lane check still runs first and still refuses the
// calls no focus unlocks, so an argument is only ever read once the lane could
// have made this call at all.
func checkFocusWrite(ctx context.Context, tx *sql.Tx, caller workCaller, name string, taskID string) error {
	if taskID == "" || caller.lane == "" {
		// A manager running a single lane owns every record; there is no other
		// lane for a focus to move anything to (focusToolDefinitions).
		return nil
	}
	focus, err := focusOf(ctx, tx, taskID)
	if err != nil {
		return err
	}
	held := focus != nil && focus.State == focusStateHeld
	switch caller.lane {
	case laneParent:
		if !held {
			return workFail("conflict", name+" writes a work record, which is the monitor lane's by default: "+
				"this parent lane may write only the one task a person has selected for it. Take that selection with "+
				focusClaimTool+" (it answers with what is already in flight so you continue it), or hand this task to the monitor with "+
				laneAskTool)
		}
		if !isFocusUnlockedWrite(name) {
			return workFail("conflict", name+" is not one of the calls a focus unlocks ("+
				fmt.Sprintf("%v", focusUnlockedWrites)+"): deleting a task retires its id for good, and a decision only the person can make "+
				"is recorded by the monitor. Hand the task back with "+focusReleaseTool+" and the monitor's round takes it from there")
		}
	case laneMonitor:
		if held {
			return workFail("conflict", name+" is refused on this task while the parent lane holds it: "+
				"a person selected it to be carried through the conversation, so it has one writer and that is not you (selection_id "+
				focus.SelectionID+", generation "+fmt.Sprint(focus.Generation)+"). Every other task is yours as before — "+
				"read "+focusGetTool+" to see which one this is, skip it this round, and do not re-send anything you already handed over on it")
		}
	}
	return nil
}

// workNamedTask is the one task a call is about, or "" for a call that names
// none. A focus decides who writes one task, so a call that is not about one
// task is not something a focus can move — which is why the monitor's own rows
// and the cancellation scan are not in focusUnlockedWrites.
func workNamedTask(name string, a workArgs) string {
	switch name {
	case "task_put", "task_delete":
		return a.ID
	case "turn_append", "turn_patch", "turn_dispatch", taskBookPutTool,
		taskReviewOpenTool, taskReviewResumeTool, taskReviewCompleteTool:
		return a.TaskID
	}
	return ""
}

func validateFocus(name string, a workArgs) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if !workID.MatchString(a.TaskID) && !(name == focusGetTool && a.TaskID == "") {
		return bad("task_id must be 1..128 letters, digits, _ or -")
	}
	switch name {
	case focusClaimTool:
		if !workID.MatchString(a.SelectionID) {
			return bad("selection_id must be 1..128 letters, digits, _ or -")
		}
		if a.ExpectedVersion == nil || *a.ExpectedVersion < 1 {
			return bad("expected_version must be the task version you read")
		}
		if l := len(a.Basis); l == 0 || l > focusBasisMax {
			return bad(fmt.Sprintf("basis must be 1..%d characters", focusBasisMax))
		}
	case focusReleaseTool:
		if a.ExpectedFocusVersion == nil || *a.ExpectedFocusVersion < 1 {
			return bad("expected_focus_version must be the version the focus carries")
		}
		if l := len(a.Reason); l == 0 || l > focusNoteMax {
			return bad(fmt.Sprintf("reason must be 1..%d characters", focusNoteMax))
		}
		if l := len(a.NextAction); l == 0 || l > focusNoteMax {
			return bad(fmt.Sprintf("next_action must be 1..%d characters", focusNoteMax))
		}
	}
	return nil
}

// runFocusTool is the three calls. Only the parent lane reaches claim and
// release; the lane check in front of the arguments has already refused the
// monitor and a single-lane manager by name (session_db_mcp.go).
func runFocusTool(ctx context.Context, tx *sql.Tx, caller workCaller, name string, a workArgs, now time.Time) (any, error) {
	switch name {
	case focusGetTool:
		return readFocus(ctx, tx, a)
	case focusClaimTool:
		return claimFocus(ctx, tx, caller, a, now)
	default:
		return releaseFocus(ctx, tx, a, now)
	}
}

func readFocus(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	// Asked with no task_id, this is the monitor's round-opening question: which
	// one task, if any, is not mine this round. Asked about a task, it is the
	// whole story of that task's selections — the current generation, and every
	// one before it with what its holder handed back.
	if a.TaskID == "" {
		focus, err := heldFocus(ctx, tx)
		if err != nil {
			return nil, err
		}
		// A read answers "nothing is held" rather than not_found: no focus is the
		// ordinary state of this slot, and reporting it as a missing record would
		// send a monitor looking for a bug every round.
		return map[string]any{"focus": focus, "unlocks": focusUnlockedWrites}, nil
	}
	history, err := focusHistory(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	var current *workFocus
	if len(history) > 0 {
		current = &history[len(history)-1]
	}
	return map[string]any{"focus": current, "history": history, "unlocks": focusUnlockedWrites}, nil
}

// claimFocus takes the writer role for one task and answers with what is
// already in flight on it.
func claimFocus(ctx context.Context, tx *sql.Tx, caller workCaller, a workArgs, now time.Time) (any, error) {
	version, owned, err := workTaskVersionOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, workFail("not_found", "this slot has no work task with that id")
	}
	if version != *a.ExpectedVersion {
		return nil, workFail("conflict", fmt.Sprintf(
			"expected_version does not match: this task is at version %d. Read it again with task_get — "+
				"a selection is made on the task the person is actually looking at", version))
	}
	existing, err := focusOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if other, err := heldFocus(ctx, tx); err != nil {
		return nil, err
	} else if other != nil && other.TaskID != a.TaskID {
		return nil, workFail("conflict", "this parent lane already holds task "+other.TaskID+
			" (selection_id "+other.SelectionID+"): one task is carried at a time. Hand that one back with "+
			focusReleaseTool+" first — releasing it ends nothing on it, and the monitor's round takes it from there")
	}
	if existing != nil && existing.State == focusStateHeld {
		// Already held on this task. A re-claim under the same selection is the
		// same selection, and the receipt replay above has already handled the
		// same request_id; a *different* selection on a task that is still held
		// is refused rather than quietly renamed, because the generation and the
		// release record are what say which selection did what.
		if existing.SelectionID != a.SelectionID {
			return nil, workFail("conflict", "this task is already held under selection_id "+existing.SelectionID+
				" at generation "+fmt.Sprint(existing.Generation)+". Hand it back with "+focusReleaseTool+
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
				"UPDATE sp_work_focus SET holder_incarnation=?, version=version+1 WHERE task_id=? AND generation=? AND state=?",
				caller.incarnation, a.TaskID, existing.Generation, focusStateHeld); err != nil {
				return nil, err
			}
			existing.HolderIncarnation = caller.incarnation
			existing.Version++
		}
		inflight, err := inheritFocusTurns(ctx, tx, a.TaskID, now)
		if err != nil {
			return nil, err
		}
		return focusAnswer(ctx, tx, existing, a.TaskID, inflight, true)
	}
	generation := int64(1)
	if existing != nil {
		generation = existing.Generation + 1
	}
	focus := &workFocus{
		TaskID: a.TaskID, SelectionID: a.SelectionID, HolderLane: caller.lane,
		HolderIncarnation: caller.incarnation, Basis: a.Basis, Generation: generation,
		Version: 1, State: focusStateHeld, OpenedAt: workNow(now),
	}
	// A plain INSERT of the next generation, so the unique partial index is what
	// refuses a second held focus even if the read above raced with another
	// writer on the same connection. The constraint is the guarantee; the read
	// is the message. Nothing is updated in place: the generation that was
	// handed back keeps its own row and its own release note.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_focus
		 (task_id,generation,selection_id,holder_lane,holder_incarnation,basis,version,state,opened_at,
		  released_at,release_reason,release_next_action)
		 VALUES (?,?,?,?,?,?,?,?,?,NULL,NULL,NULL)`,
		focus.TaskID, focus.Generation, focus.SelectionID, focus.HolderLane, focus.HolderIncarnation,
		focus.Basis, focus.Version, focus.State, focus.OpenedAt); err != nil {
		return nil, err
	}
	inflight, err := inheritFocusTurns(ctx, tx, a.TaskID, now)
	if err != nil {
		return nil, err
	}
	return focusAnswer(ctx, tx, focus, a.TaskID, inflight, false)
}

// inheritFocusTurns is the handover. Every open turn on the task comes back
// with what it already is — the seq it was accepted at, whether somebody had
// taken it, and what its dispatch record says went out — and a turn that was
// taken gets a fresh claim token so the lane that now holds the task is the
// lane that can act on it.
//
// started_at is not touched. It says when the turn was taken, and rewriting it
// to the time of the handover would turn an assignment already running into
// one that looks like it just started.
func inheritFocusTurns(ctx context.Context, tx *sql.Tx, taskID string, now time.Time) ([]focusInflightTurn, error) {
	inflight, err := openFocusTurns(ctx, tx, taskID)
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

// openFocusTurns reads the task's unfinished turns and what each one already
// is, minting nothing. It is what a claim inherits and what a release hands
// back, and the two differ only in whether a token follows — so a release can
// say which turns are still open without taking them.
func openFocusTurns(ctx context.Context, tx *sql.Tx, taskID string) ([]focusInflightTurn, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT t.id,t.session_seq,t.started_at,c.turn_id IS NOT NULL,
		        a.operation_key,a.operation_target,a.dispatch_state
		 FROM sp_work_turns t
		 LEFT JOIN sp_work_turn_claim c ON c.turn_id=t.id
		 LEFT JOIN sp_work_turn_admin a ON a.turn_id=t.id
		 WHERE t.task_id=? AND t.ended_at IS NULL ORDER BY t.id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	open := []focusInflightTurn{}
	for rows.Next() {
		var turn focusInflightTurn
		if err := rows.Scan(&turn.TurnID, &turn.SessionSeq, &turn.StartedAt, &turn.HadClaim,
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

// focusAnswer is what a claim returns: the focus, the counters the parent has
// to hold for its first write, and the work already in flight.
func focusAnswer(ctx context.Context, tx *sql.Tx, focus *workFocus, taskID string,
	inflight []focusInflightTurn, replayedSelection bool) (any, error) {
	turnVersion, bookVersion, err := workGuards(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	task, err := readWorkTask(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	effects, err := roundEffects(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"action_intents": effects,
		"focus":          focus, "task": task,
		"turn_version": turnVersion, "book_version": bookVersion,
		"inflight": inflight, "unlocks": focusUnlockedWrites,
		"already_held": replayedSelection,
	}, nil
}

// releaseFocus hands the task back under a compare-and-swap on the focus's own
// version. The row stays, so the next claim raises the generation rather than
// erasing who held it before and why they let go.
func releaseFocus(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	focus, err := focusOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if focus == nil {
		return nil, workFail("not_found", "no focus was ever taken on that task")
	}
	if focus.State != focusStateHeld {
		return nil, workFail("conflict", "that focus was already released at "+
			derefOr(focus.ReleasedAt, "an unrecorded time")+" (generation "+fmt.Sprint(focus.Generation)+
			"); the monitor lane writes this task. Releasing twice would record a return that did not happen")
	}
	result, err := tx.ExecContext(ctx,
		`UPDATE sp_work_focus SET state=?, version=version+1, released_at=?, release_reason=?, release_next_action=?
		 WHERE task_id=? AND generation=? AND state=? AND version=?`,
		focusStateReleased, workNow(now), a.Reason, a.NextAction, a.TaskID, focus.Generation,
		focusStateHeld, *a.ExpectedFocusVersion)
	if err != nil {
		return nil, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed != 1 {
		return nil, workFail("conflict", fmt.Sprintf(
			"expected_focus_version does not match: this focus is at version %d. Read it again with %s — "+
				"the version moves when the selection does", focus.Version, focusGetTool))
	}
	released, err := focusOf(ctx, tx, a.TaskID)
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
	open, err := openFocusTurns(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"focus": released, "released": true, "open_turns": open}, nil
}

func derefOr(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

// focusRefusesHandover reports why a named task may not also be handed to the
// monitor, or "" when it may. It is the other half of checkFocusWrite: that
// one keeps the monitor from writing a selected task, and this one keeps the
// parent from asking it to.
//
// It only answers about a task the caller named. A handover that names no task
// cannot be checked against one, and this does not guess — the skill contract
// is what asks for the id, and a request that withholds it is a request this
// code cannot tell apart from one about something else.
func (s *sessionDB) focusRefusesHandover(ctx context.Context, taskID string) (string, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return "", err
	}
	var focus *workFocus
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		var readErr error
		focus, readErr = focusOf(ctx, tx, taskID)
		return readErr
	}); err != nil {
		return "", err
	}
	if focus == nil || focus.State != focusStateHeld {
		return "", nil
	}
	return "conflict: task " + taskID + " is the one you hold as selection_id " + focus.SelectionID +
		" (generation " + fmt.Sprint(focus.Generation) + "), so handing it to the monitor as well would put two lanes on one turn. " +
		"Write it here with " + fmt.Sprintf("%v", focusUnlockedWrites) + ", or hand it back with " + focusReleaseTool +
		" first and let the monitor's round take it", nil
}
