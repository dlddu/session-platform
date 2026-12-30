// The parent's own bookkeeping beside a task (AC-N9).
//
// The agreed task and turn carry what a person said, was told, answered and was
// explained. They deliberately do not carry the parent's bookkeeping — approval
// scope, the session relations with their cursors and seqs, preservation state,
// cancellation notes — so it lives in sp_work_task_book beside the task:
// task_book_get reads it and task_book_put replaces it, under the task's own
// book version. Deleting a task leaves its bookkeeping where it was, readable
// and no longer written.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// workLegacyInput is the preserved bookkeeping of one migrated task as a writer
// gives it. Every field is replaced, as a ledger put replaced the whole task:
// a partial update of a cursor set is how two parents lose each other's work.
type workLegacyInput struct {
	CompletionVerdict *workCompletionVerdict `json:"completion_verdict,omitempty"`
	CompletionCheck   *workCompletionVerdict `json:"completion_check,omitempty"`
	Stage             string                 `json:"stage"`
	Owner             string                 `json:"owner"`
	Sessions          []workBookSession      `json:"sessions"`
	Details           map[string]any         `json:"details"`
}

// workLegacyRecord is what a reader gets back: the input plus the facts that
// say what it belongs to and whether it is still a task.
type workLegacyRecord struct {
	ActionIntents     []roundEffect          `json:"action_intents,omitempty"`
	CompletionVerdict *workCompletionVerdict `json:"completion_verdict,omitempty"`
	TaskID            string                 `json:"task_id"`
	Stage             string                 `json:"stage"`
	Owner             string                 `json:"owner"`
	Sessions          []workBookSession      `json:"sessions"`
	Details           map[string]any         `json:"details"`
	// TaskVersion is the work task's version this bookkeeping hangs off. It is
	// shown so a parent can see the state its notes are about; it is *not* the
	// value a writer holds. Zero means no work task owns this row any more — the
	// task was deleted and its bookkeeping outlived it.
	TaskVersion int64 `json:"task_version"`
	// BookVersion is the compare-and-swap value for this lane: the writer names
	// it and the swap is atomic, so two parents that both read this record
	// cannot both replace it (session_work_guard.go). It moves only when the
	// bookkeeping is written, so advancing a cursor never invalidates the
	// choices a turn is offering.
	BookVersion int64 `json:"book_version"`
}

const (
	// taskBookGetTool/taskBookPutTool are the parent's own record beside a task,
	// named for what it is rather than for where it came from. The bookkeeping
	// is not residue — a parent writes it on tasks that never saw a ledger — so
	// it outlives the move. The names the cutover shipped (work_legacy_get and
	// work_legacy_put) are gone; a call to one is answered with the name here
	// (session_work.go, workRemovedToolSuccessor).
	taskBookGetTool = "task_book_get"
	taskBookPutTool = "task_book_put"

	// workLegacyGetTool/workLegacyPutTool are those removed names, kept only so
	// that a parent still calling one is told which call does the job.
	workLegacyGetTool = "work_legacy_get"
	workLegacyPutTool = "work_legacy_put"
)

func taskBookToolDefinitions() []map[string]any {
	str := func() map[string]any { return map[string]any{"type": "string"} }
	verdict := func(description string) map[string]any {
		return map[string]any{"type": "object", "description": description, "properties": map[string]any{"result_turn_id": map[string]any{"type": "integer", "minimum": 1}, "completion_criteria": str(), "evidence": str(), "checks": deliveryChecksSchema(), "task_version": map[string]any{"type": "integer", "minimum": 1}, "turn_version": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"result_turn_id", "completion_criteria", "evidence", "checks", "task_version", "turn_version"}, "additionalProperties": false}
	}
	record := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"stage": str(), "owner": str(),
			"completion_verdict": verdict("Your completion verdict: after reading a collected, closed result — and anything a person answered in review about it — record that it meets the task's completion criteria. Set details.criteria_met=true and details.remaining=[] in this book write. Completing the task (task_put or " + taskReviewCompleteTool + ") requires it. A review answer is something you judge from, not the verdict itself."),
			"completion_check":   verdict("Former name of completion_verdict, still read. Send completion_verdict."),
			"sessions":           map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
			"details":            map[string]any{"type": "object"},
		},
		"required": []string{"stage", "owner", "sessions", "details"}, "additionalProperties": false,
	}
	getDescription := "The parent's own bookkeeping beside one task: stage, owner, the session relations with their cursors and seqs, and the details JSON holding approval scope, preservation and cancellation state. It is not part of the agreed task, and nothing a person reads shows it. book_version is the compare-and-swap value " + taskBookPutTool + " must hold; task_version is the task state these notes are about, shown for reference. Reading changes nothing."
	putDescription := "Replaces that bookkeeping for one task the work records own — advance a session cursor after collecting a worker's result, record an approval scope, note preservation or a cancellation. Full replacement: every field is required, so read-modify-write rather than sending the one field that changed. expected_book_version must be the book_version the read returned, and the swap is atomic, so of two parents that both read this record exactly one can replace it and the other is told to read again. It is a counter of its own, so writing bookkeeping moves neither the task's version nor the turn lane's — advancing a cursor never invalidates the choices a turn is offering. request_id replays the original committed answer."
	getSchema := map[string]any{"type": "object", "properties": map[string]any{"task_id": str()},
		"required": []string{"task_id"}, "additionalProperties": false}
	putSchema := map[string]any{"type": "object", "properties": map[string]any{
		"task_id": str(), "request_id": str(),
		"expected_book_version": map[string]any{"type": "integer", "minimum": 1},
		"record":                record,
	}, "required": []string{"task_id", "request_id", "expected_book_version", "record"}, "additionalProperties": false}
	return []map[string]any{
		{"name": taskBookGetTool, "description": getDescription, "inputSchema": getSchema},
		{"name": taskBookPutTool, "description": putDescription, "inputSchema": putSchema},
	}
}

// readWorkLegacy answers one task's bookkeeping. A task that exists but has no
// bookkeeping answers an empty record rather than not_found: a new task simply
// has no bookkeeping yet, and saying "no
// such task" about one that is right there would send a parent looking for a
// bug.
func readWorkLegacy(ctx context.Context, tx *sql.Tx, taskID string) (any, error) {
	retired, err := workBookRetiredOnThisSlot(ctx, tx)
	if err != nil {
		return nil, err
	}
	if retired {
		return nil, refuseRetiredBookRead()
	}
	version, owned, err := workTaskVersionOf(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	record := workLegacyRecord{
		TaskID: taskID, Sessions: []workBookSession{}, Details: map[string]any{}, TaskVersion: version,
	}
	if owned {
		record.ActionIntents, err = roundEffects(ctx, tx, taskID)
		if err != nil {
			return nil, err
		}
		_, book, guardErr := workGuards(ctx, tx, taskID)
		if guardErr != nil {
			return nil, guardErr
		}
		record.BookVersion = book
		var verdict workCompletionVerdict
		err = tx.QueryRowContext(ctx, "SELECT result_turn_id,criteria,evidence FROM sp_work_completion_verdict WHERE task_id=?", taskID).Scan(&verdict.ResultTurnID, &verdict.Criteria, &verdict.Evidence)
		if err == nil {
			delivery, err := readDelivery(ctx, tx, taskID)
			if err != nil {
				return nil, err
			}
			if delivery != nil && delivery.Assessment != nil {
				verdict.Checks = delivery.Assessment.Checks
				verdict.TaskVersion, verdict.TurnVersion = delivery.TaskVersion, delivery.TurnVersion
			}
			record.CompletionVerdict = &verdict
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	book, found, err := readTaskBook(ctx, tx, taskID)
	if err != nil {
		return nil, err
	}
	if !found {
		if !owned {
			return nil, workFail("not_found", "this slot has no task or bookkeeping with that id")
		}
		return record, nil
	}
	stage, owner, sessions, details := book.stage, book.owner, book.sessions, book.details
	record.Stage, record.Owner = stage, owner
	if sessions != "" {
		var relations []workBookSession
		if err := json.Unmarshal([]byte(sessions), &relations); err == nil && relations != nil {
			record.Sessions = relations
		}
	}
	if details != "" {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(details), &decoded); err == nil && decoded != nil {
			record.Details = decoded
		}
	}
	return record, nil
}

// putWorkLegacy replaces one task's preserved bookkeeping under the work task's
// version.
func putWorkLegacy(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	retired, err := workBookRetiredOnThisSlot(ctx, tx)
	if err != nil {
		return nil, err
	}
	if retired {
		return nil, refuseRetiredBookWrite()
	}
	_, owned, err := workTaskVersionOf(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if !owned {
		// Either there is no such task, or it was deleted and its bookkeeping
		// outlived it. Saying which is more use than a bare not_found.
		_, kept, err := readTaskBook(ctx, tx, a.TaskID)
		if err != nil {
			return nil, err
		}
		if kept {
			return nil, workFail("conflict",
				"no work task owns that id — the task was deleted, and its bookkeeping is kept as it was and not written any more")
		}
		return nil, workFail("not_found", "task not found")
	}
	if a.ExpectedBookVersion == nil {
		return nil, workFail("invalid_argument", "expected_book_version is required")
	}
	if _, err = swapWorkGuard(ctx, tx, a.TaskID, workGuardBook, *a.ExpectedBookVersion); err != nil {
		// This write replaces the whole record, so the loser has to read the
		// record again and not only the counter task_get carries.
		var refused workError
		if errors.As(err, &refused) && refused.Code == "conflict" {
			return nil, workFail("conflict",
				"expected_book_version does not match: another parent has replaced this task's bookkeeping since you read it. "+
					"Read it again with "+taskBookGetTool+" and write against the book_version it carries")
		}
		return nil, err
	}
	if err := recordCompletionVerdict(ctx, tx, a); err != nil {
		return nil, err
	}
	sessions, err := json.Marshal(a.Legacy.Sessions)
	if err != nil {
		return nil, err
	}
	details, err := json.Marshal(a.Legacy.Details)
	if err != nil {
		return nil, err
	}
	// The bookkeeping is its own record, apart from where a task came from
	// (sp_work_task_origin): "has bookkeeping" and "came from the ledger" are
	// different facts, and a parent records an approval scope on new tasks too.
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO sp_work_task_book (task_id,stage,owner,sessions,details)
		 VALUES (?,?,?,?,?)
		 ON CONFLICT(task_id) DO UPDATE SET
		   stage=excluded.stage, owner=excluded.owner,
		   sessions=excluded.sessions, details=excluded.details`,
		a.TaskID, a.Legacy.Stage, a.Legacy.Owner, string(sessions), string(details)); err != nil {
		return nil, err
	}
	// The bookkeeping moved, so the task did something: its updated_at moves
	// with it, and its version deliberately does not.
	if err = touchWorkTask(ctx, tx, a.TaskID, now); err != nil {
		return nil, err
	}
	return readWorkLegacy(ctx, tx, a.TaskID)
}

// taskBook is one task's bookkeeping as the storage holds it.
type taskBook struct {
	stage, owner, sessions, details string
}

// readTaskBook answers one task's bookkeeping.
func readTaskBook(ctx context.Context, tx *sql.Tx, taskID string) (taskBook, bool, error) {
	var book taskBook
	err := tx.QueryRowContext(ctx,
		"SELECT stage,owner,sessions,details FROM sp_work_task_book WHERE task_id=?", taskID).
		Scan(&book.stage, &book.owner, &book.sessions, &book.details)
	if errors.Is(err, sql.ErrNoRows) {
		return taskBook{}, false, nil
	}
	if err != nil {
		return taskBook{}, false, err
	}
	return book, true, nil
}

// workTableExists reports whether a table is in this database. A schema step
// that renames or drops a table asks first, so it can run on a database that is
// already past it.
func workTableExists(ctx context.Context, tx *sql.Tx, name string) (bool, error) {
	var count int
	err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&count)
	return count != 0, err
}

// taskCameFromLedger reports whether a migration created this task, which is
// what a reader outside the session is told by `migrated`. It is deliberately
// not "has bookkeeping": a parent writes bookkeeping on tasks that were created
// here.
func taskCameFromLedger(ctx context.Context, tx *sql.Tx, taskID string) (bool, error) {
	var origin string
	err := tx.QueryRowContext(ctx,
		"SELECT origin FROM sp_work_task_origin WHERE task_id=?", taskID).Scan(&origin)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return origin == workOriginLedger, nil
}

// workOriginLedger is the one origin a task can have besides being written
// here: it came from this slot's ledger.
const workOriginLedger = "ledger"

// turnOrigin is where one turn came from, and the two facts that travel with
// that: the id it was stored under outside this table, and who a person's words
// were from. `origin` is on the read path a person sees, `source_id` is what
// keeps a stored request idempotent across a retry, and `author` is shown
// beside the words.
type turnOrigin struct {
	origin   string
	sourceID string
	author   string
}

const (
	// workTurnOriginUserRequest is a turn a migration made from a request the
	// ledger had stored, and workTurnOriginReviewAnswer one a person wrote
	// through the review answer route. workTurnOriginLegacyAppRequest is what
	// that route stored before it took only review answers (schema version 6):
	// those rows are kept as written, because some of them were words added to
	// a planned or running task and calling them review answers would rewrite
	// what happened. All three are on the read path a person sees.
	workTurnOriginUserRequest      = "user_request"
	workTurnOriginReviewAnswer     = "review_answer"
	workTurnOriginLegacyAppRequest = "app_request"
	// workTurnOriginExported is a turn this session wrote that a rollback export
	// copied into the ledger. It is bookkeeping for the way back, not where the
	// exchange came from, so it is not shown as an origin.
	workTurnOriginExported = "exported_turn"
)

// workPersonOriginsSQL is every origin of a turn a person wrote, as a SQL list.
// A query that asks "did the person answer" has to count the rows stored
// before the rename as well, or an answer given before the upgrade would read
// as missing and a review that was answered would refuse to close.
const workPersonOriginsSQL = "('" + workTurnOriginReviewAnswer + "','" +
	workTurnOriginLegacyAppRequest + "','" + workTurnOriginUserRequest + "')"

func turnOriginOf(ctx context.Context, tx *sql.Tx, turnID int64) (turnOrigin, bool, error) {
	var found turnOrigin
	err := tx.QueryRowContext(ctx,
		"SELECT origin,source_id,author FROM sp_work_turn_origin WHERE turn_id=?", turnID).
		Scan(&found.origin, &found.sourceID, &found.author)
	if errors.Is(err, sql.ErrNoRows) {
		return turnOrigin{}, false, nil
	}
	if err != nil {
		return turnOrigin{}, false, err
	}
	return found, true, nil
}

// turnOfOriginSource finds the turn one outside id already became.
func turnOfOriginSource(ctx context.Context, tx *sql.Tx, origin, sourceID string) (int64, bool, error) {
	var turnID int64
	err := tx.QueryRowContext(ctx,
		"SELECT turn_id FROM sp_work_turn_origin WHERE origin=? AND source_id=?", origin, sourceID).Scan(&turnID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return turnID, true, nil
}

func recordTurnOrigin(ctx context.Context, tx *sql.Tx, turnID int64, origin, sourceID, author string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_turn_origin (turn_id,origin,source_id,author) VALUES (?,?,?,?)
		 ON CONFLICT(turn_id) DO NOTHING`,
		turnID, origin, sourceID, author)
	return err
}

// workTaskVersionOf reports a task's current version and whether the work
// records own it at all.
func workTaskVersionOf(ctx context.Context, tx *sql.Tx, taskID string) (int64, bool, error) {
	var version int64
	err := tx.QueryRowContext(ctx, "SELECT version FROM sp_work_tasks WHERE id=?", taskID).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return version, true, nil
}
