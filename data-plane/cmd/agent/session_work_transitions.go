// Which status moves are allowed, what each one has to carry, and why the
// server is the one that decides (AC-N15).
//
// What this replaced. The status a `task_put` wrote was the status it wrote:
// the agreed contract said a task record is a full replacement under version
// CAS with **no transition constraint**, and the only move anything checked was
// the one the receipt owns (`review` → `planned`) plus the guard that keeps a
// writer from walking out of `review` without the person's request. Everything
// else was 운영 구성 — a convention the monitor followed, written down in the
// product's state diagram and enforced nowhere.
//
// That held while the monitor was the only writer. It stopped holding once the
// same records were reachable from the app's request route, a cancellation
// one-off, three review calls, the generic writer and raw SQL: five writers
// with five ideas of what a status means, and a reader that cannot tell which
// of them wrote. The failures that follow are not hypothetical — they are the
// ones the audits named:
//
//   - a status that moved with no event behind it (audit 358): `completed`
//     written over work nobody had finished, `running` over work nobody had
//     claimed. The value was well-formed, so nothing refused it.
//   - a status whose evidence belonged to a different task, turn or version
//     (audit 360): a stale pick replayed onto a task that had moved on, a
//     correction applied twice, an approval read from the wrong turn.
//   - a question that was not a question (audit 367): a status that said a
//     person was being asked, with nothing to answer — no sentence to send, or
//     a single "write your own" that offers nothing.
//   - a direct answer attributed to a worker that never ran (audit 368): a turn
//     with `response` NULL read as a finished exchange.
//
// So the transitions move into the server, as a table with one row per event
// rather than a graph of statuses. The difference matters: the question is never
// "may a task go from X to Y" but "did this event happen, did the person or
// process entitled to it do it, and is the evidence on *this* task, *this* turn
// and *this* version". A status is the answer to that, not the input.
//
// What is deliberately *not* changed:
//
//   - **The same-status update stays.** Correcting a title, a description, the
//     completion criteria or the session on a task that is not moving is
//     bookkeeping, not an event, and refusing it would make the records harder
//     to keep accurate. It is a row in the table like any other, with no
//     evidence required beyond the version the caller held.
//   - **The documented correction stays.** A task written `completed` when the
//     person had in fact decided nothing goes back to `review` on their stated
//     correction. The product's diagram draws no arrow for it on purpose — it is
//     a repair of a record rather than a normal move — and a table that refused
//     it would make the repair reachable only by inventing a `running` that
//     never happened.
//   - **The legacy word keeps working.** `blocked` is an alias on input and a
//     classification on output (session_work_review.go). The table is asked
//     about the status a task is **shown** at, resolved from the stored byte,
//     so a row an older image wrote is judged as what it actually is and the
//     byte on disk is left alone.
//   - **`unknown` is never written.** It is what a read answers about a value
//     this image cannot place, and no event produces it.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// workEvent is the thing that happened. Events are named for the act rather
// than the destination, because two events can land on the same status and mean
// different things — `claim` and `resume` both reach `running`, and only one of
// them is allowed to follow a person's request.
type workEvent string

const (
	// workEventCreate is a task coming into being. New tasks are `planned` and
	// nothing else: the app's request route leaves turns on tasks that already
	// exist, so a task is only ever written by somebody who has not started it
	// yet (product state diagram, 「→ planned」).
	workEventCreate workEvent = "create"
	// workEventAmend is a same-status update: the record is corrected and the
	// task is not moving. No evidence beyond the version.
	workEventAmend workEvent = "amend"
	// workEventClaim is `planned` → `running`: somebody actually took the work.
	// The product's table is explicit that a received request becomes `running`
	// only on a real follow-up assignment, so the evidence is an instruction on
	// one of this task's own turns.
	workEventClaim workEvent = "claim"
	// workEventHold is `running` → `running` with a technical wait recorded: a
	// policy-allowed retry or a CI run in flight. Nobody is being asked
	// anything, so it does not reach `review`.
	workEventHold workEvent = "hold"
	// workEventAsk is → `review`: a person has to settle something. It carries
	// the question and its basis on a turn of this task, in the transaction that
	// moves the status.
	workEventAsk workEvent = "ask"
	// workEventReceiveRequest is the one move a person's own action makes:
	// shown `review` → `planned`, in the transaction that stores their
	// submitted request (AC-N7 6번). The event belongs to the request route and
	// no tool may raise it.
	workEventReceiveRequest workEvent = "receive_request"
	// workEventResume is `planned` → `running` *after* a submission, with the
	// confirmation named and work left. Distinct from a claim because what it
	// has to be sure of is different: a claim needs an assignment, a resume
	// needs the person's stored request and the evidence the decision is in
	// force.
	workEventResume workEvent = "resume"
	// workEventComplete is → `completed`: the criteria were met and nothing is
	// left. Reachable from `running` (the ordinary pre-approved path) and from
	// the receipt state, where it closes the open review.
	workEventComplete workEvent = "complete"
	// workEventCorrect is `completed` → `review`: the person says the completion
	// was wrong and the monitor checked. The repair the product documents.
	workEventCorrect workEvent = "correct"
	// workEventCancel is → `cancelled`: the work was called off. Terminal.
	workEventCancel workEvent = "cancel"
	// workEventCancelBackfill is the one-off that writes `cancelled` over a task
	// that stopped at `completed` carrying a structured cancellation statement
	// (AC-N12). Separate from `cancel` because its entitlement is different: it
	// runs over records that already exist and may touch nothing live.
	workEventCancelBackfill workEvent = "cancel_backfill"
	// workEventAcceptAndComplete is task_review_complete's own event: a task
	// that was waiting on somebody, whose request they submitted and whose
	// result they accepted, finished with the acceptance named. Distinct from
	// workEventComplete because the generic completion may not run from the
	// receipt state at all — "the person accepted" and "the work is done" are
	// two claims, and only this event has a field for the first.
	workEventAcceptAndComplete workEvent = "accept_and_complete"
)

// workTransition is one row of the table: an event, where it may run from, what
// it lands on, and who is entitled to raise it.
type workTransition struct {
	event workEvent
	// from is the set of shown statuses this event may run from. Empty means
	// the task does not exist yet (create).
	from []string
	// to is the status the event lands on. Empty means "whatever it was" — the
	// same-status update.
	to string
	// actor names who the contract says raises this, for the refusal message. A
	// caller that reads "this is the request route's event" learns why its tool
	// cannot do it.
	actor string
}

// workTransitions is the whole table. One row per event; a status pair that no
// row covers is refused. Order is the order a reader meets a task's life.
var workTransitions = []workTransition{
	{workEventCreate, nil, workStatusPlanned, "the monitor, writing a task down"},
	{workEventAmend, []string{workStatusPlanned, workStatusRunning, workStatusReview, workStatusCompleted, workStatusCancelled, "unknown"}, "", "anyone holding the version"},
	{workEventClaim, []string{workStatusPlanned}, workStatusRunning, "the monitor, handing the work to a session"},
	{workEventHold, []string{workStatusRunning}, workStatusRunning, "the monitor, recording a technical wait"},
	{workEventAsk, []string{workStatusPlanned, workStatusRunning}, workStatusReview, "the monitor, putting a decision to a person"},
	{workEventReceiveRequest, []string{workStatusReview}, workStatusPlanned, "the person the task is waiting on, submitting a request"},
	{workEventResume, []string{workStatusPlanned}, workStatusRunning, "the monitor, having read what came back"},
	{workEventComplete, []string{workStatusRunning}, workStatusCompleted, "the monitor, having checked the criteria"},
	// The dedicated completion the review path owns, and the only event that
	// finishes a task from the receipt state. It is a separate row because its
	// entitlement is different and strictly larger than the generic one: the
	// person accepted the result, that acceptance was observed, and the task's
	// own criteria are echoed back verbatim (task_review_complete).
	//
	// Product basis: the state table says 「사용자의 수락이 완료를 보장하지
	// 않는다」 and routes the ordinary path planned → running → completed. So a
	// bare `planned` is not completed by anybody — but a task whose open review
	// the person answered and accepted is settled by the call that carries that
	// acceptance, which is what #284 established and what this row keeps.
	{workEventAcceptAndComplete, []string{workStatusRunning}, workStatusCompleted, "the monitor, on the person's accepted result"},
	{workEventCorrect, []string{workStatusCompleted}, workStatusReview, "the monitor, on the person's stated correction"},
	{workEventCancel, []string{workStatusPlanned, workStatusRunning, workStatusCompleted}, workStatusCancelled, "the monitor, calling the work off"},
	{workEventCancelBackfill, []string{workStatusCompleted}, workStatusCancelled, "the cancellation one-off, over records that already exist"},
}

// workStatusCancelled is the terminal status #274 added. Named here too because
// the table is the only place that says what may reach it.
const workStatusCancelled = "cancelled"

// workTransitionIntent is the row the database requires before a status moves.
// It is not bookkeeping for a reader — it is the thing that makes the rule hold
// against a writer that does not go through this file at all.
//
// Two triggers, two different jobs. The insert trigger asks both questions —
// is this `planned`, and is there an event — because "new tasks are planned"
// has to hold against a writer that never loads this binary, and an intent row
// a raw inserter wrote for itself would otherwise be enough. The status is
// spelled out as a literal rather than built from workStatusPlanned on purpose:
// this text is what the database keeps, and it must not change meaning because
// a constant moved.
//
// The update trigger aborts a status change with no matching intent,
// so raw SQL, a hand-written UPDATE in a debug session and a future writer that
// forgets to ask all fail closed rather than quietly landing a status nobody
// checked. The intent is inserted and the status written in one transaction, so
// there is no window where one exists without the other.
const workTransitionIntentDDL = `CREATE TABLE IF NOT EXISTS sp_work_transition_intent (
	task_id TEXT NOT NULL,
	from_status TEXT,
	to_status TEXT NOT NULL,
	to_version INTEGER NOT NULL,
	event TEXT NOT NULL,
	evidence TEXT,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, to_version)
);
CREATE TRIGGER IF NOT EXISTS sp_work_tasks_insert_is_planned
BEFORE INSERT ON sp_work_tasks
WHEN NEW.status <> 'planned' OR NOT EXISTS (
	SELECT 1 FROM sp_work_transition_intent
	 WHERE task_id = NEW.id AND to_version = NEW.version
	   AND to_status = NEW.status AND from_status IS NULL
)
BEGIN
	SELECT RAISE(ABORT, 'sp_work_tasks: a task is created at planned by an event, not by an insert');
END;
CREATE TRIGGER IF NOT EXISTS sp_work_tasks_status_needs_an_event
BEFORE UPDATE OF status ON sp_work_tasks
WHEN NEW.status IS NOT OLD.status AND NOT EXISTS (
	SELECT 1 FROM sp_work_transition_intent
	 WHERE task_id = NEW.id AND to_version = NEW.version
	   AND to_status = NEW.status AND from_status = OLD.status
)
BEGIN
	SELECT RAISE(ABORT, 'sp_work_tasks: a status moves on a recorded event, not on a bare update');
END;`

// workTransitionEvidence is what the caller says happened, so the refusal can
// name the missing half rather than "invalid". Every field is checked against
// the task the event is being raised on — a basis that belongs to another task,
// turn or version is not this task's basis (audit 360).
type workTransitionEvidence struct {
	// turnID, when set, is the turn the event is recorded on. It has to be a
	// turn of this task.
	turnID *int64
	// note is a one-line summary stored beside the intent. It is for a reader of
	// the history and is never read back as a decision.
	note string
}

// errWorkTransitionUnknownStatus is returned for a target this image does not
// place. `unknown` is a read-side answer and no event writes it.
var errWorkTransitionUnknownStatus = workFail("invalid_argument",
	"unknown is what a read answers about a value this image cannot place; no event writes it")

// recordWorkTransition is the one way a status moves. It checks the event
// against the table, checks the evidence belongs to this task, writes the
// intent the database requires, and leaves the caller to do its own versioned
// UPDATE in the same transaction.
//
// It is given the **shown** status rather than the stored byte, so a legacy
// `blocked` row is judged as the status it actually is.
func recordWorkTransition(
	ctx context.Context, tx *sql.Tx,
	task workTask, shown string, event workEvent, to string,
	toVersion int64, evidence workTransitionEvidence, now time.Time,
) error {
	if to == "unknown" && !(event == workEventAmend && shown == to) {
		return errWorkTransitionUnknownStatus
	}
	row, found := workTransitionFor(event)
	if !found {
		return workFail("invalid_argument", "no such event: "+string(event))
	}
	target := to
	if row.to != "" {
		if to != row.to {
			return workFail("conflict", fmt.Sprintf(
				"%s lands on %s, not on %s", event, row.to, to))
		}
		target = row.to
	} else if to != shown {
		// The same-status row is exactly that: it may not move anything.
		return workFail("conflict", fmt.Sprintf(
			"%s does not move a task; it is at %s and %s was asked for", event, shown, to))
	}
	if event == workEventCreate {
		if len(row.from) != 0 {
			return workFail("conflict", "create runs on a task that does not exist yet")
		}
	} else if !containsString(row.from, shown) {
		return workFail("conflict", fmt.Sprintf(
			"%s runs from %s, and this task is at %s — %s is what raises it",
			event, strings.Join(row.from, " or "), shown, row.actor)+
			workTransitionAdvice(shown, target))
	}
	if evidence.turnID != nil {
		belongs, err := turnBelongsToTask(ctx, tx, task.ID, *evidence.turnID)
		if err != nil {
			return err
		}
		if !belongs {
			return workFail("conflict", fmt.Sprintf(
				"turn %d is not a turn of task %s, so it is not this task's evidence",
				*evidence.turnID, task.ID))
		}
	}
	var turn any
	if evidence.turnID != nil {
		turn = *evidence.turnID
	}
	if event == workEventAmend {
		target = task.Status
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_transition_intent
		 (task_id,from_status,to_status,to_version,event,evidence,recorded_at)
		 VALUES (?,?,?,?,?,?,?)`,
		task.ID, workTransitionFromValue(event, task.Status), target, toVersion,
		string(event), workTransitionNote(evidence.note, turn), workNow(now))
	if err != nil {
		// A second intent for the same (task, version) is a duplicate write
		// racing the first. The version CAS below would refuse it too; saying so
		// here names the cause instead of reporting zero rows affected.
		if isWorkUniqueViolation(err) {
			return workFail("conflict",
				"another writer already recorded an event for this task at this version; read it again")
		}
		return err
	}
	return nil
}

// workTransitionFromValue is what the intent records as the status moved from.
// It is the **stored** byte rather than the shown one, because that is what the
// database trigger compares against OLD.status.
func workTransitionFromValue(event workEvent, stored string) any {
	if event == workEventCreate {
		return nil
	}
	return stored
}

func workTransitionNote(note string, turn any) string {
	if turn == nil {
		return note
	}
	return fmt.Sprintf("%s (turn %v)", note, turn)
}

func workTransitionFor(event workEvent) (workTransition, bool) {
	for _, row := range workTransitions {
		if row.event == event {
			return row, true
		}
	}
	return workTransition{}, false
}

// workTransitionAdvice points a refused caller at the move that *is* open from
// here, which is the question they actually have. The one case worth spelling
// out is review: every event that would leave it is refused, and the thing that
// does leave it is not a tool call at all.
func workTransitionAdvice(shown, target string) string {
	switch {
	case shown == workStatusReview && target != workStatusReview:
		return ". A task at " + workStatusReview + " is left by the person it is waiting on submitting " +
			"their request — their pick or their own words, stored on the task, which receives it as " +
			workStatusPlanned + " in the same transaction. A draft, a deferral, an approval granted " +
			"elsewhere and a result somebody accepted are none of them that request: record those " +
			"beside the question with " + taskBookPutTool + " or turn_patch and wait for it"
	case shown == workStatusCancelled:
		return ". " + workStatusCancelled + " is where a task stopped; nothing moves off it"
	case shown == workStatusCompleted && target == workStatusRunning:
		return ". A completion that was wrong is corrected back to " + workStatusReview +
			" with " + taskReviewOpenTool + " on the person's stated correction, not reopened as work"
	}
	return ""
}

// turnBelongsToTask is the "same task" half of "same task, same turn, same
// version". Asked as a question about the row rather than trusted from the
// argument, because a turn id read off another task's page is the commonest way
// evidence drifts.
func turnBelongsToTask(ctx context.Context, tx *sql.Tx, taskID string, turnID int64) (bool, error) {
	var found int
	err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_turns WHERE id=? AND task_id=?", turnID, taskID).Scan(&found)
	return found != 0, err
}

func isWorkUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	text := err.Error()
	return strings.Contains(text, "UNIQUE constraint failed") ||
		strings.Contains(text, "constraint failed: UNIQUE")
}

// workTransitionHistory is what a reader gets back about how a task got here:
// the events, in the order they happened, each with the version it landed on.
// It is read-only and additive — nothing depends on it to decide anything.
func workTransitionHistory(ctx context.Context, tx *sql.Tx, taskID string) ([]map[string]any, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT from_status,to_status,to_version,event,evidence,recorded_at
		   FROM sp_work_transition_intent WHERE task_id=? ORDER BY to_version`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var from sql.NullString
		var to, event, recorded string
		var evidence sql.NullString
		var version int64
		if err := rows.Scan(&from, &to, &version, &event, &evidence, &recorded); err != nil {
			return nil, err
		}
		entry := map[string]any{
			"to_status": to, "to_version": version, "event": event, "recorded_at": recorded,
		}
		if from.Valid {
			entry["from_status"] = from.String
		}
		if evidence.Valid && evidence.String != "" {
			entry["evidence"] = evidence.String
		}
		out = append(out, entry)
	}
	return out, rows.Err()
}

// errWorkIntentMissing is what the trigger's abort reads as. It is translated
// rather than passed through so a caller that hit the database's own fence gets
// the same sentence as one the Go check refused — the two must not disagree
// about what the rule is.
func translateWorkTransitionAbort(err error) error {
	if err == nil {
		return nil
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "a status moves on a recorded event"):
		return workFail("conflict",
			"this status move has no recorded event behind it, so the database refused it — "+
				"a status is written by an event this image knows, not by a bare update")
	case strings.Contains(text, "a task is created at planned by an event"):
		return workFail("conflict",
			"this task was inserted at a status no creation produces, or with no recorded event "+
				"behind it, so the database refused it — a task is created by "+
				string(workEventCreate)+", at "+workStatusPlanned)
	}
	var known workError
	if errors.As(err, &known) {
		return err
	}
	return err
}

// workEventForGenericWrite names the event a bare `task_put` is raising, from
// where the task is and where it is going. It answers "no event" for the moves
// that exist but are somebody else's to raise — asking a person something, and
// settling what they said — so the refusal can say which call carries them
// rather than pretending the move does not exist.
func workEventForGenericWrite(shown, target string) (workEvent, bool) {
	if shown == target {
		return workEventAmend, true
	}
	switch shown {
	case workStatusPlanned:
		switch target {
		case workStatusRunning:
			// A claim, or a resume after a submission. Both land here and both
			// are allowed through this call; which one it is depends on whether
			// the task carries an answered review, and requireGenericWriteEvidence
			// asks that question rather than guessing from the status.
			return workEventClaim, true
		case workStatusCancelled:
			return workEventCancel, true
		}
		// `completed` is deliberately absent. A task nobody has claimed has no
		// outcome to have met its criteria, and a completion written here would
		// say the work was done by reading the criteria text back — which is
		// the failure audit 358 named. The product's table routes it through
		// running, and a task whose review the person accepted is finished by
		// task_review_complete, which carries that acceptance.
	case workStatusRunning:
		switch target {
		case workStatusCompleted:
			return workEventComplete, true
		case workStatusCancelled:
			return workEventCancel, true
		}
	case workStatusCompleted:
		if target == workStatusCancelled {
			return workEventCancel, true
		}
	}
	return "", false
}

// requireGenericWriteEvidence is the payload half: the event is allowed by the
// table, and now it has to have actually happened. Each check asks about *this*
// task rather than taking the caller's word, because a status with no event
// behind it is the failure audit 358 named and a self-asserted flag is what it
// looked like.
func requireGenericWriteEvidence(ctx context.Context, tx *sql.Tx, task workTask, event workEvent) error {
	switch event {
	case workEventAmend:
		// Nothing to be sure of beyond the version the caller held. A record
		// corrected in place is bookkeeping, and refusing it would make the
		// records harder to keep true.
		return nil
	case workEventClaim:
		// "Only on a real follow-up assignment": the product's table is explicit
		// that a received request does not become `running` by arriving. An
		// instruction existing *somewhere* on the task is not that — a task that
		// has been round this loop before has old instructions on closed turns,
		// and reading one of those as today's assignment is exactly the stale
		// evidence audit 360 named.
		//
		// So the claim is bound to the task's **latest** turn, and that turn has
		// to be open: an instruction on a turn somebody already ended is an
		// assignment that has already been served. A replayed receipt moves
		// nothing, because the receipt leaves the request turn open and a claim
		// needs an instruction on it.
		claimed, why, err := taskLatestTurnWasActuallyTaken(ctx, tx, task.ID)
		if err != nil {
			return err
		}
		if !claimed {
			return workFail("conflict",
				"nothing on this task's current turn says the work was taken on ("+why+") — "+
					workStatusRunning+" is written once the task's latest, still-open turn has "+
					"actually been taken: the instruction that went out *and* the ownership the "+
					"platform issues when somebody picks it up (turn_patch started_at, which mints "+
					"the claim token). An instruction on its own is a sentence somebody typed; a "+
					"received request is not a claim by arriving; and an instruction on a turn "+
					"already ended is an assignment that was already served")
		}
		return nil
	case workEventComplete, workEventAcceptAndComplete:
		// The criteria the completion is measured against have to exist, and no
		// request may still be waiting for an answer. Both are the checks the
		// review path already makes; a completion through the generic writer is
		// the pre-approved path and is held to the same two.
		if task.CompletionCriteria == nil || strings.TrimSpace(*task.CompletionCriteria) == "" {
			return workFail("conflict",
				"this task records no completion criteria, so there is nothing to have met — "+
					"write them first and then complete it")
		}
		open, err := taskOpenRequestCount(ctx, tx, task.ID)
		if err != nil {
			return err
		}
		if open != 0 {
			return workFail("conflict", fmt.Sprintf(
				"%d request(s) on this task have no ended_at — a completion over an unanswered "+
					"request claims work nobody did. Close them with turn_patch, or say what is left",
				open))
		}
		// An outcome, not just the criteria read back. A completion says the
		// work produced something, and the turn the work ran on is where that
		// something is: a `response` the worker returned, or an `explanation`
		// the monitor wrote itself when it answered directly. Audit 368 is the
		// reason both count and neither is inferred — a turn with both NULL is
		// a worker result nobody collected, and reading it as a finished
		// exchange is how a completion comes to stand for work that never ran.
		produced, why, err := taskCarriesAnOutcome(ctx, tx, task.ID)
		if err != nil {
			return err
		}
		if !produced {
			return workFail("conflict",
				"no turn on this task carries what the work produced ("+why+") — a completion "+
					"needs the session's own answer (turn.response) or, where the monitor answered "+
					"without a worker, what it wrote and why (turn.explanation, with the turn ended). "+
					"A turn with neither is a result nobody collected, not a finished task")
		}
		if event == workEventComplete {
			if err := requireNoOutstandingAssignment(ctx, tx, task.ID); err != nil {
				return err
			}
			result, err := currentResultTurn(ctx, tx, task.ID, 0)
			if err != nil {
				return err
			}
			request, _, found, err := latestRequestTurnOf(ctx, tx, task.ID)
			if err != nil {
				return err
			}
			if found {
				_, decided, err := decisionOfTurn(ctx, tx, request)
				if err != nil {
					return err
				}
				if result < request || (decided && result == request) {
					return workFail("conflict", "a submitted decision is not the result of a new assignment")
				}
			}
			if err := rememberResultOffer(ctx, tx, task.ID, result); err != nil {
				return err
			}
			return rememberCompletedResult(ctx, tx, task.ID, result, task.Version+1)
		}
		return nil
	case workEventCancel:
		// Calling work off is a statement somebody made, not a status somebody
		// typed. The statement lives in the parent's own bookkeeping, in the one
		// shape the backfill also reads — so the two agree about what counts
		// (session_work_cancel.go).
		stated, err := taskCarriesACancellation(ctx, tx, task.ID)
		if err != nil {
			return err
		}
		if !stated {
			return workFail("conflict",
				"nothing on this task says it was called off — record the cancellation with "+
					taskBookPutTool+" (details.cancelled: true, or details.cancellation) and then "+
					"write the status. Prose is not a statement, and a status with no statement "+
					"behind it is a cancellation no reader can check")
		}
		_, err = terminalDecisionResult(ctx, tx, task.ID, workDecisionCancel)
		return err
	}
	return nil
}

// taskHasAnInstruction reports whether any turn of this task carries the
// instruction that went out. It is the evidence a claim happened: the monitor
// writes it when it hands the work over, and audit 368 is explicit that a turn
// with nothing written on it must not be read as an exchange that happened.
func taskHasAnInstruction(ctx context.Context, tx *sql.Tx, taskID string) (bool, error) {
	var found int
	err := tx.QueryRowContext(ctx,
		`SELECT count(*) FROM sp_work_turns
		  WHERE task_id=? AND instruction IS NOT NULL AND trim(instruction) <> ''`,
		taskID).Scan(&found)
	return found != 0, err
}

// taskCarriesACancellation reads the same structured statement the backfill
// reads, through the same function, so a cancellation written by hand and one
// found by the one-off mean the same thing.
func taskCarriesACancellation(ctx context.Context, tx *sql.Tx, taskID string) (bool, error) {
	statement, err := cancelStatementOf(ctx, tx, taskID)
	if err != nil {
		return false, err
	}
	return statement.Cancelled, nil
}

// taskLatestTurnCarriesAnAssignment asks the one question a claim turns on: is
// the task's own newest turn an open turn with an instruction on it. Returning
// the reason as well as the answer keeps the refusal specific — "there are no
// turns", "the newest turn is closed", "the newest turn carries no instruction"
// are three different mistakes and a caller can act on each.
func taskLatestTurnCarriesAnAssignment(ctx context.Context, tx *sql.Tx, taskID string) (bool, string, error) {
	var id int64
	var instruction, ended sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT id,instruction,ended_at FROM sp_work_turns
		  WHERE task_id=? ORDER BY id DESC LIMIT 1`, taskID).Scan(&id, &instruction, &ended)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "this task has no turns", nil
	}
	if err != nil {
		return false, "", err
	}
	if ended.Valid && strings.TrimSpace(ended.String) != "" {
		return false, fmt.Sprintf("turn %d is the newest and it is already ended", id), nil
	}
	if !instruction.Valid || strings.TrimSpace(instruction.String) == "" {
		return false, fmt.Sprintf("turn %d is the newest and carries no instruction", id), nil
	}
	return true, "", nil
}

// taskCarriesAnOutcome asks whether any turn of this task holds what the work
// produced. Two shapes count, and they are the two the records actually have:
// a `response` the session returned, and an `explanation` the monitor wrote on
// a turn it ended itself — the direct-answer case audit 368 is about. Neither
// is inferred from silence: a turn with both NULL is a turn whose result nobody
// collected, and `ended_at` alone does not make one.
func taskCarriesAnOutcome(ctx context.Context, tx *sql.Tx, taskID string) (bool, string, error) {
	var withResponse, directlyAnswered, turns int
	err := tx.QueryRowContext(ctx,
		// coalesce, because sum() over zero rows is NULL and a NULL into an int
		// is a Scan error — which is what made the "no turns" refusal below
		// unreachable: a completion on a task with no turns answered
		// storage_error ("whether it committed is unknown") instead of saying
		// what was missing. Same rule as session_work_views.go.
		`SELECT
		   count(*),
		   coalesce(sum(CASE WHEN response IS NOT NULL AND trim(response) <> '' THEN 1 ELSE 0 END), 0),
		   coalesce(sum(CASE WHEN explanation IS NOT NULL AND trim(explanation) <> ''
		             AND ended_at IS NOT NULL AND trim(ended_at) <> '' THEN 1 ELSE 0 END), 0)
		  FROM sp_work_turns WHERE task_id=?`, taskID).Scan(&turns, &withResponse, &directlyAnswered)
	if err != nil {
		return false, "", err
	}
	switch {
	case turns == 0:
		return false, "this task has no turns", nil
	case withResponse != 0 || directlyAnswered != 0:
		return true, "", nil
	}
	return false, fmt.Sprintf(
		"%d turn(s), none with a response and none with an explanation on an ended turn", turns), nil
}

// taskLatestTurnWasActuallyTaken is the claim's evidence, and it asks for two
// things on the task's own newest turn: the instruction that went out, and the
// ownership the platform issues when somebody picks that turn up.
//
// The second half is the one #150 found missing. An instruction is a sentence a
// writer typed — it says what *would* go to a session, not that anything did.
// What says a session took it is the claim: `started_at` on the turn, with the
// token the platform minted beside it in sp_work_turn_claim. That token is not
// something a writer can assert; it is issued by the write that takes the turn
// and destroyed by the write that hands it back. So a `running` status now
// stands on a record the writer could not have written by itself.
func taskLatestTurnWasActuallyTaken(ctx context.Context, tx *sql.Tx, taskID string) (bool, string, error) {
	var id int64
	var instruction, started, ended sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT id,instruction,started_at,ended_at FROM sp_work_turns
		  WHERE task_id=? ORDER BY id DESC LIMIT 1`, taskID).Scan(&id, &instruction, &started, &ended)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "this task has no turns", nil
	}
	if err != nil {
		return false, "", err
	}
	if ended.Valid && strings.TrimSpace(ended.String) != "" {
		return false, fmt.Sprintf("turn %d is the newest and it is already ended", id), nil
	}
	if !instruction.Valid || strings.TrimSpace(instruction.String) == "" {
		return false, fmt.Sprintf("turn %d is the newest and carries no instruction", id), nil
	}
	if !started.Valid || strings.TrimSpace(started.String) == "" {
		return false, fmt.Sprintf(
			"turn %d carries an instruction but nobody has taken it (no started_at)", id), nil
	}
	var claimed int
	if err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_turn_claim WHERE turn_id=?", id).Scan(&claimed); err != nil {
		return false, "", err
	}
	if claimed == 0 {
		return false, fmt.Sprintf(
			"turn %d says it was started but the platform issued no ownership for it", id), nil
	}
	// And the dispatch. `started_at` with a claim token is still only this
	// image talking to itself — a writer can take a turn it never handed to
	// anybody, which is what #150 measured: v1 → running v2 with no dispatch at
	// all. What says the work actually went somewhere is the record the
	// platform writes when the turn is handed to a target
	// (sp_work_turn_admin: operation key, target, dispatch state).
	var dispatched int
	var state, key, target sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT count(*), max(dispatch_state), max(operation_key), max(operation_target)
		   FROM sp_work_turn_admin WHERE turn_id=?`, id).
		Scan(&dispatched, &state, &key, &target); err != nil {
		return false, "", err
	}
	if dispatched == 0 {
		return false, fmt.Sprintf(
			"turn %d was taken but never dispatched — nothing says the work was handed to a "+
				"session (turn_dispatch writes the operation key, its target and the state)", id), nil
	}
	// The state, not the row. A row appears the moment anybody records an
	// *intention* to dispatch, and an intention is not work going out — which
	// is what #150 measured: v1 → running v2 on a turn nothing had left.
	if strings.TrimSpace(state.String) != workDispatchStateDispatched {
		return false, fmt.Sprintf(
			"turn %d's dispatch says %q, not %q — an intention to hand the work over is not the "+
				"work having gone out", id, strings.TrimSpace(state.String),
			workDispatchStateDispatched), nil
	}
	if strings.TrimSpace(key.String) == "" || strings.TrimSpace(target.String) == "" {
		return false, fmt.Sprintf(
			"turn %d's dispatch names no operation key or no target, so there is nothing that "+
				"says *what* went *where*", id), nil
	}
	var observed int
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+currentWorkObservation+" AND o.operation_target IS NOT NULL", taskID, id).Scan(&observed); err != nil {
		return false, "", err
	}
	if observed != 1 {
		return false, "no worker intake matches this dispatch and session_seq", nil
	}
	return true, "", nil
}

// openReviewTarget is what the open review on this task is about, so a decision
// is recorded against the thing it decided. Best-effort on purpose: a task with
// no readable review record still gets its decision stored, because *which*
// choice they took is the fact that matters and the target is context for a
// reader. Nothing downstream treats an empty target as permission.
func openReviewTarget(ctx context.Context, tx *sql.Tx, taskID string) any {
	details, err := readReviewDetails(ctx, tx, taskID)
	if err != nil {
		return nil
	}
	open, has := openReviewOf(details)
	if !has {
		return nil
	}
	target, _ := open["target"].(string)
	if strings.TrimSpace(target) == "" {
		return nil
	}
	return target
}

// storedRequestOfTurn is one turn's request as it is stored. Read back rather
// than taken from the caller, because the whole point of the echo is that the
// two are compared.
func storedRequestOfTurn(ctx context.Context, tx *sql.Tx, taskID string, turnID int64) (string, error) {
	var request sql.NullString
	err := tx.QueryRowContext(ctx,
		"SELECT request FROM sp_work_turns WHERE id=? AND task_id=?", turnID, taskID).Scan(&request)
	if errors.Is(err, sql.ErrNoRows) {
		return "", workFail("conflict", "that turn is not a turn of this task")
	}
	if err != nil {
		return "", err
	}
	return request.String, nil
}

// latestRequestTurnOf is the person's most recent submitted request on this
// task: the turn the request route stored, identified by its origin rather than
// by its shape. "Most recent" is the point — an acceptance has to be read from
// what they said *last*, or a writer could keep pointing at an older message
// after they changed their mind.
func latestRequestTurnOf(ctx context.Context, tx *sql.Tx, taskID string) (int64, string, bool, error) {
	var id int64
	var author string
	err := tx.QueryRowContext(ctx,
		`SELECT t.id, o.author FROM sp_work_turns t
		   JOIN sp_work_turn_origin o ON o.turn_id = t.id
		  WHERE t.task_id=? AND o.origin IN (?,?)
		  ORDER BY t.id DESC LIMIT 1`,
		taskID, workTurnOriginAppRequest, workTurnOriginUserRequest).Scan(&id, &author)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, err
	}
	return id, author, true, nil
}

// workRequestDecision is what the person decided, as it was recorded in the
// transaction that stored their request.
type workRequestDecision struct {
	ChoiceTurnID int64
	ChoiceIndex  int
	Action       string
	Target       string
}

// decisionOfTurn reads one request turn's decision. Absent is the ordinary
// case and not an error: free text has no decision, and neither does a choice
// offered without an action. Both of those are requests to act on rather than
// results to finish on, which is why the caller refuses instead of guessing.
func decisionOfTurn(ctx context.Context, tx *sql.Tx, turnID int64) (workRequestDecision, bool, error) {
	var decision workRequestDecision
	var target sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT choice_turn_id,choice_index,action,target
		   FROM sp_work_request_decision WHERE turn_id=?`, turnID).
		Scan(&decision.ChoiceTurnID, &decision.ChoiceIndex, &decision.Action, &target)
	if errors.Is(err, sql.ErrNoRows) {
		return workRequestDecision{}, false, nil
	}
	if err != nil {
		return workRequestDecision{}, false, err
	}
	decision.Target = target.String
	return decision, true, nil
}
