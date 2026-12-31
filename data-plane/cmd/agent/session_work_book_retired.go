// Ending the generic bookkeeping calls on a slot that has been converted.
//
// Retirement is per slot, and the slot itself says which it is: a converted one
// has no sp_work_task_book. Nothing infers it from a flag somebody could set
// wrongly, and nothing has to be told twice.
//
// An unmigrated slot keeps the old contract exactly — the table is there, the
// two calls work, and a record written before a restart reads back the same
// after one. The live schema no longer builds that table, so a slot gets it
// only by having had it, and a fresh database never acquires one.
//
// On a converted slot the two calls part ways, because their contracts differ:
//
//   - task_book_put takes a request_id, so a caller that committed a write
//     before the conversion can still ask what happened to it. That replay is
//     served from the stored receipt before this refusal is ever reached
//     (replayWorkWrite), with no side effect; the same key sent with different
//     arguments is not that request and is refused there; and a request_id this
//     slot never saw is a new write, which is what this refusal is for.
//   - task_book_get takes no request_id and never did. There is no past answer
//     to replay and nothing left to read, so it is refused outright rather than
//     answered with an empty record — "there is nothing here" and "this is not
//     read this way any more" are different answers, and only one of them tells
//     a caller where its facts went.
package main

import (
	"context"
	"database/sql"
	"time"
)

// workRetiredBookDDL is the shape an unmigrated slot still carries. It is kept
// here, out of the live schema, so that the only database with this table is
// one that already had it.
const workRetiredBookDDL = `
CREATE TABLE IF NOT EXISTS sp_work_task_book (
	task_id TEXT PRIMARY KEY,
	stage TEXT NOT NULL,
	owner TEXT NOT NULL,
	sessions TEXT NOT NULL,
	details TEXT NOT NULL
);
`

// workRetiredBookTables is what a conversion removes, named once so the
// production schema and the checks cannot disagree about the scope.
var workRetiredBookTables = []string{"sp_work_task_book"}

// workBookRetiredOnThisSlot reports whether the generic calls are over here.
func workBookRetiredOnThisSlot(ctx context.Context, tx *sql.Tx) (bool, error) {
	present, err := workTableExists(ctx, tx, "sp_work_task_book")
	return !present, err
}

// bookListingWait bounds how long a tools/list waits for the one connection. A
// long maintenance transaction must not keep a runner from starting its turn.
const bookListingWait = 2 * time.Second

// bookkeepingRetired is the same question for tools/list. Anything short of a
// clear yes is no: a list that is too long costs a refused call, one that is
// too short hides a call an unconverted slot still needs.
func (s *managerWorkDB) bookkeepingRetired(ctx context.Context) bool {
	return s.listingFact(ctx, workBookRetiredOnThisSlot)
}

// listingFact answers one question about the slot for tools/list, false when it
// could not be read.
func (s *managerWorkDB) listingFact(ctx context.Context, ask func(context.Context, *sql.Tx) (bool, error)) bool {
	ctx, cancel := context.WithTimeout(ctx, bookListingWait)
	defer cancel()
	db, err := s.handle(ctx)
	if err != nil {
		return false
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false
	}
	defer func() { _ = tx.Rollback() }()
	answer, err := ask(ctx, tx)
	return err == nil && answer
}

// refuseRetiredBookRead is task_book_get's end. It names where each kind of
// fact went, because a caller being told "no" without being told "there
// instead" will either guess or stop.
func refuseRetiredBookRead() error {
	return workFail("not_found",
		"this slot's generic bookkeeping has been retired and "+taskBookGetTool+" no longer reads it. "+
			"The facts it used to carry have records of their own: the compare-and-swap counters and the task "+
			"state are on task_get (book_version, turn_version); an open decision and the settlements before it "+
			"are the review records; a completion verdict is recorded with "+taskCompletionVerdictTool+"; "+
			"which worker a task is tied to is the task's session_id and its turns' dispatch targets; "+
			"a parent's hold on one task is "+directGetTool+"; and what a past approval still restricts is "+
			"preserved as a restriction on the task. Nothing was discarded — it is read from the record that means it")
}

// refuseRetiredBookWrite is task_book_put's end for a request this slot has not
// already answered. A committed write from before the conversion is replayed
// upstream of this and never reaches it.
func refuseRetiredBookWrite() error {
	return workFail("conflict",
		"this slot's generic bookkeeping has been retired and "+taskBookPutTool+" no longer writes it. "+
			"A write committed before the conversion still replays under its original request_id; this request is "+
			"not one of those. Record the fact itself instead: a completion verdict with "+
			taskCompletionVerdictTool+", a decision with "+taskReviewOpenTool+" and its two settlements, a hold "+
			"with "+directClaimTool+", and the task's own fields with task_put")
}
