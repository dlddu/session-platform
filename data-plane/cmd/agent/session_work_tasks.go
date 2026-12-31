package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// The task side of the work records. A task is replaced whole under its
// version, the way the ledger task was: a parent reads, changes what it means
// to change, and writes the version it read — so two parents cannot both
// believe they moved the same task.

const workTaskColumns = `id,session_id,title,description,completion_criteria,status,version,created_at,updated_at`

func scanWorkTask(row interface{ Scan(...any) error }) (workTask, error) {
	var task workTask
	var sessionID, description, criteria, createdAt, updatedAt sql.NullString
	err := row.Scan(&task.ID, &sessionID, &task.Title, &description, &criteria,
		&task.Status, &task.Version, &createdAt, &updatedAt)
	if err != nil {
		return task, err
	}
	task.SessionID = nullableString(sessionID)
	task.Description = nullableString(description)
	task.CompletionCriteria = nullableString(criteria)
	task.CreatedAt = nullableString(createdAt)
	task.UpdatedAt = nullableString(updatedAt)
	return task, nil
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func loadWorkTask(ctx context.Context, tx *sql.Tx, id string) (workTask, error) {
	row := tx.QueryRowContext(ctx, "SELECT "+workTaskColumns+" FROM sp_work_tasks WHERE id=?", id)
	task, err := scanWorkTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return task, workFail("not_found", "task not found")
	}
	return task, err
}

// readWorkTask answers one task with the two facts a reader would otherwise
// need a second call for: how many turns it has, and the last one — which is
// where an unanswered request or an open question sits.
func readWorkTask(ctx context.Context, tx *sql.Tx, id string) (any, error) {
	task, err := loadWorkTask(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	answer, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	delivery, err := readDelivery(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	total, latest, err := workDecisionTail(ctx, tx, answer)
	if err != nil {
		return nil, err
	}
	turnVersion, bookVersion, err := workGuards(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	// The counters travel with the task because a writer needs them before it
	// can write: they are the compare-and-swap values for turns and for the
	// parent's bookkeeping (session_work_guard.go).
	result := map[string]any{
		"delivery": delivery, "task": answer, "turns_total": total,
		"turn_version": turnVersion, "book_version": bookVersion,
	}
	review, err := readOpenReviewState(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if review != nil {
		result["open_review"] = review
	}
	// What a past approval still restricts, and what a session relation this
	// slot could not attribute still holds. Both are read here because this is
	// the call an authorized lane already makes before it assigns, redispatches,
	// collects or deletes — and neither is a permission: a restriction states a
	// limit and its provenance, and a held relation states that nothing
	// official accounts for it. A reader that cannot see them would act as
	// though the limit were never set.
	restrictions, err := readTaskRestrictions(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(restrictions) > 0 {
		result["restrictions"] = restrictions
	}
	preserved, err := readPreservedRecords(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(preserved) > 0 {
		result["preserved_records"] = preserved
	}
	duties, err := readPreservedObligations(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(duties) > 0 {
		result["preserved_obligations"] = duties
	}
	observed, err := readPreservedObservations(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(observed) > 0 {
		result["preserved_observations"] = observed
	}
	holds, err := readSessionHolds(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(holds) > 0 {
		result["session_holds"] = holds
	}
	cleanup, err := readSessionCleanup(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(cleanup) > 0 {
		result["session_cleanup"] = cleanup
	}
	effects, err := roundEffects(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if len(effects) > 0 {
		result["action_intents"] = effects
	}
	if latest != nil {
		result["latest_turn"] = *latest
		answers, err := readChatAnswers(ctx, tx, id, latest.ID, latest.ID)
		if err != nil {
			return nil, err
		}
		if len(answers) > 0 {
			result["chat_answers"] = answers
		}
	}
	// The title this task had before a one-off took a management prefix off it,
	// when there was one. Absent for every task whose title was never
	// decorated, which is most of them — an empty string on every other task
	// would read as "the title used to be nothing" (session_work_cancel.go).
	original, decorated, err := originalTitleOf(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if decorated {
		result["original_title"] = original
	}
	return result, nil
}

// listWorkTasks pages tasks by id. session_id="none" selects the unassigned
// ones: an empty filter cannot express "no session" because an empty string is
// also "no filter".
//
// The status filter selects on the status a reader *sees*, which for a row
// holding a word this image does not know is `unknown` (projectUnknownWorkStatus).
// That cannot be one SQL predicate without this file and that one drifting
// apart, so the page is built in two steps: the query selects every row that
// could resolve to the asked-for status, and the resolution happens over the
// rows that come back.
//
// Which means the page is cut *after* the resolution, never before. A post-pass
// that filtered an already-cut page would hand back short pages and, worse,
// quietly drop the rows it skipped — so this keeps reading until the page is
// full or the candidates run out. Nothing is lost: the cursor is still an id
// and still moves forward only, so resuming after it re-reads the skipped rows
// and skips them again rather than stepping over work.
//
// The statuses partition the tasks: every task answers to exactly one of them,
// a legacy row included, so paging one status after another sees every task
// once and no task twice.
func listWorkTasks(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	limit := a.Limit
	if limit == 0 {
		limit = workListLimitDefault
	}
	// Resolved by validateWork before this runs, so an unknown status never
	// reaches the query; re-resolving here keeps the sidecar view, which calls
	// this directly, on the same rule.
	want, known := workStatusFilter(a.Status)
	if !known {
		return nil, workFail("invalid_argument", "status must be "+strings.Join(workStatuses, ", "))
	}
	predicate, statusArgs := workStatusCandidates(want)
	cursor := a.AfterID
	tasks := []workTaskAnswer{}
	scanned := 0
	for len(tasks) < limit && scanned < workListScanMax {
		batch, batchErr := readWorkTaskBatch(ctx, tx, a, predicate, statusArgs, cursor, workListChunk)
		if batchErr != nil {
			return nil, batchErr
		}
		// A short run is the last one: there is no candidate after it. That is
		// only the end of the *answer* if the page did not fill up first —
		// filling it can leave rows of this very run unread.
		last := len(batch) < workListChunk
		for _, row := range batch {
			cursor = row.ID
			scanned++
			answer, resolveErr := resolveWorkTaskAnswer(ctx, tx, row)
			if resolveErr != nil {
				return nil, resolveErr
			}
			if want != "" && answer.Status != want {
				continue
			}
			tasks = append(tasks, answer)
			if len(tasks) == limit {
				break
			}
		}
		if last && len(tasks) < limit {
			// The candidates ran out before the page filled, so there is
			// nothing after it whatever happened to the ones that were skipped.
			return map[string]any{"tasks": tasks, "next_cursor": ""}, nil
		}
		if last {
			break
		}
	}
	// A full page says nothing about whether more exists, and a page cut short
	// by the scan bound says nothing either — so ask, rather than report an
	// empty cursor that would read as "that was everything".
	more, err := workTasksRemain(ctx, tx, a, predicate, statusArgs, cursor)
	if err != nil {
		return nil, err
	}
	next := ""
	if more {
		next = cursor
	}
	return map[string]any{"tasks": tasks, "next_cursor": next}, nil
}

const (
	// workListChunk is how many candidate rows one read takes. It is the page
	// cap rather than the caller's limit so that a status whose candidates are
	// mostly other statuses costs round trips in proportion to the table, not
	// to the page size.
	workListChunk = workListLimitMax
	// workListScanMax bounds the candidates one call resolves. A page cut short
	// by it comes back with a cursor rather than an empty one, so the caller
	// reads the next page instead of believing it has seen everything — the
	// bound costs a page, never a row.
	workListScanMax = 2000
)

// workStatusCandidates is the SQL for "could resolve to this status". A row
// holding a word outside the domain is a candidate for `unknown` and for no
// other bucket.
func workStatusCandidates(want string) (string, []any) {
	switch want {
	case "unknown":
		return unknownWorkCandidates()
	case "":
		return "1=1", nil
	default:
		return "status=?", []any{want}
	}
}

// readWorkTaskBatch reads one run of candidate rows after a cursor, in id
// order. The session filter is the caller's and is applied in SQL: it needs no
// resolution, so there is nothing to be gained by carrying those rows out here.
func readWorkTaskBatch(
	ctx context.Context, tx *sql.Tx, a workArgs, predicate string, statusArgs []any, cursor string, limit int,
) ([]workTask, error) {
	query := "SELECT " + workTaskColumns + ` FROM sp_work_tasks
		WHERE id>? AND (` + predicate + `)
		  AND (?='' OR (?='none' AND session_id IS NULL) OR session_id=?)
		ORDER BY id LIMIT ?`
	args := []any{cursor}
	args = append(args, statusArgs...)
	args = append(args, a.SessionID, a.SessionID, a.SessionID, limit)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	batch := []workTask{}
	for rows.Next() {
		task, scanErr := scanWorkTask(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		batch = append(batch, task)
	}
	return batch, rows.Err()
}

// workTasksRemain reports whether any candidate sits after the cursor. It
// answers about candidates rather than about rows that would survive the
// resolution, which is the honest answer to "is there another page": a page
// that turns out to hold nothing is still a page the caller has to read, and
// resolving the whole tail here to avoid it would cost the scan this bound
// exists to limit.
func workTasksRemain(
	ctx context.Context, tx *sql.Tx, a workArgs, predicate string, statusArgs []any, cursor string,
) (bool, error) {
	batch, err := readWorkTaskBatch(ctx, tx, a, predicate, statusArgs, cursor, 1)
	return len(batch) != 0, err
}

// putWorkTask creates or replaces one task. created_at is written once and then
// carried: a replacement is a new state of the same task, not a new task.
func putWorkTask(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	var current workTask
	existing := true
	row := tx.QueryRowContext(ctx, "SELECT "+workTaskColumns+" FROM sp_work_tasks WHERE id=?", a.ID)
	current, err := scanWorkTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		existing = false
	} else if err != nil {
		return nil, err
	}
	stamp := workNow(now)
	status := *a.Task.Status
	if !existing {
		if *a.ExpectedVersion != 0 {
			return nil, workFail("not_found", "task not found")
		}
		var retired int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sp_work_retired WHERE id=?", a.ID).Scan(&retired); err != nil {
			return nil, err
		}
		if retired != 0 {
			return nil, workFail("conflict", "deleted task ID cannot be reused")
		}
		if err := refuseToEnterReviewWithoutTheQuestion("", status); err != nil {
			return nil, err
		}
		if err := planDelivery(ctx, tx, a, workTask{}); err != nil {
			return nil, err
		}
		task := workTask{
			ID: a.ID, SessionID: a.Task.SessionID, Title: *a.Task.Title,
			Description: a.Task.Description, CompletionCriteria: a.Task.CompletionCriteria,
			Status: status, Version: 1, CreatedAt: &stamp, UpdatedAt: &stamp,
		}
		_, err := tx.ExecContext(ctx,
			"INSERT INTO sp_work_tasks ("+workTaskColumns+") VALUES (?,?,?,?,?,?,?,?,?)",
			task.ID, task.SessionID, task.Title, task.Description, task.CompletionCriteria,
			task.Status, task.Version, task.CreatedAt, task.UpdatedAt)
		if err != nil {
			return nil, err
		}
		return workTaskPutAnswer(task), nil
	}
	if *a.ExpectedVersion == 0 || *a.ExpectedVersion != current.Version {
		return nil, workFail("conflict", "expected_version does not match")
	}
	// The status is what this write says it is. Which moves to make is the
	// monitor's convention; the moves fenced here are leaving `review`, which
	// only the person's stored request does (AC-N7 7번), entering `review`,
	// which needs the question (AC-N13 14번), and entering `completed`, which
	// needs a completion verdict (AC-N19).
	if err := refuseToLeaveReviewWithoutTheAnswer(ctx, tx, current, status); err != nil {
		return nil, err
	}
	// A write that leaves the status where the reader saw it keeps the byte on
	// disk. A value this image cannot place is shown as unknown; writing the
	// shown word back
	// while correcting a title would erase the only record of what was stored.
	shown, err := workStatusAsShown(ctx, tx, current)
	if err != nil {
		return nil, err
	}
	if err := refuseToEnterReviewWithoutTheQuestion(shown, status); err != nil {
		return nil, err
	}
	if err := planDelivery(ctx, tx, a, current); err != nil {
		return nil, err
	}
	keepsStoredByte := status == shown && current.Status != shown
	if status == shown {
		status = current.Status
	}
	// Completed needs the monitor's completion verdict, quoting the criteria
	// this write leaves on the task.
	if status == workStatusCompleted && shown != workStatusCompleted {
		if err := requireCompletionVerdict(ctx, tx, a.ID, a.Task.CompletionCriteria); err != nil {
			return nil, err
		}
		if current.Title != *a.Task.Title || !equalDeliveryField(current.Description, a.Task.Description) || !equalDeliveryField(current.SessionID, a.Task.SessionID) {
			return nil, workFail("conflict", "complete the judged task without replacing its scope or assignment")
		}
	}
	task := workTask{
		ID: a.ID, SessionID: a.Task.SessionID, Title: *a.Task.Title,
		Description: a.Task.Description, CompletionCriteria: a.Task.CompletionCriteria,
		Status: status, Version: current.Version + 1,
		CreatedAt: current.CreatedAt, UpdatedAt: &stamp,
	}
	// The expected version is in the WHERE clause, so the test and the write
	// are one statement — and the row count is checked rather than assumed: an
	// UPDATE that matched nothing is a lost race, not a success.
	result, err := tx.ExecContext(ctx,
		`UPDATE sp_work_tasks SET session_id=?,title=?,description=?,completion_criteria=?,status=?,version=?,updated_at=?
		 WHERE id=? AND version=?`,
		task.SessionID, task.Title, task.Description, task.CompletionCriteria, task.Status,
		task.Version, task.UpdatedAt, a.ID, *a.ExpectedVersion)
	if err != nil {
		return nil, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed != 1 {
		return nil, workFail("conflict", "expected_version does not match")
	}
	answer := workTaskPutAnswer(task)
	if !keepsStoredByte {
		return answer, nil
	}
	view, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return nil, err
	}
	answer["task"] = view
	return answer, nil
}

// workTaskPutAnswer is what a put answers with.
func workTaskPutAnswer(task workTask) map[string]any {
	return map[string]any{"task": workTaskAnswer{workTask: task}}
}

// The status a task_put writes is the status it writes, under version CAS,
// with no table of allowed moves (AC-N15 retired). Three moves are fenced, each
// for what it would otherwise let a writer claim: leaving `review`, which would
// answer a person's question for them (refuseToLeaveReviewWithoutTheAnswer);
// entering `review`, which would say a person was asked when no question was
// recorded (refuseToEnterReviewWithoutTheQuestion); and entering `completed`,
// which would say the criteria were met when nobody judged that they were
// (requireCompletionVerdict, AC-N19).

// refuseToEnterReviewWithoutTheQuestion keeps task_review_open the one way into
// `review`: it stores the question, its choices and the review record in the
// transaction that moves the status, and this writer has no field for any of
// them. A task put there bare shows the person nothing to answer, and no tool
// call takes it out again (AC-N13 14번). shown is the status a reader sees now,
// empty for a task being created; a write that keeps a task at review corrects
// the task and is allowed.
func refuseToEnterReviewWithoutTheQuestion(shown, status string) error {
	if status != workStatusReview || shown == workStatusReview {
		return nil
	}
	return workFail("conflict", "task_put does not move a task to "+workStatusReview+
		" — it has no field for the question, so the person would be shown a review with nothing to answer. "+
		"Use "+taskReviewOpenTool+", which stores the question and its choices with the status. "+
		"If it refuses because an earlier review is still open, that review has to be settled first; "+
		"until then leave the status as it is")
}

// refuseToLeaveReviewWithoutTheAnswer is the review guard the ordinary task
// writer passes. It checks two things and writes nothing.
//
// **① A task shown as `review` is not left by this writer at all.** `review` is
// where the work stopped because somebody has to settle something, and the one
// thing that settles it is that person acting: a sentence they picked from the
// ones offered, or their own words, submitted and stored — which receives the
// task as `planned` in the transaction that stores it
// (session_work_views.go). That path does not come through here. So every other
// status this writer could put over a shown `review` is refused, **`planned`
// included**: an empty queue slot is not an answer, and a task moved there with
// no request stored says somebody replied when nobody did. `unknown` is refused
// for the same reason — "this slot cannot say" is not their answer either.
//
// It asks the **shown** status, computed from the persisted row by the same read
// path the receipt and the read views ask (`workStatusAsShown`), and compares it
// against the **resolved** target, after the legacy alias has been read. Two
// consequences, both deliberate: a row an older image wrote as the old word is
// covered because it is *shown* as review, and writing that same old word over
// such a task is **not** an exit — it resolves to `review`, so it is the
// meta-update case below. A guard that compared the raw input string would
// refuse exactly the old clients this branch exists to keep working.
//
// What is **not** refused by ①, on purpose: a write that keeps the shown status
// at `review` (correcting the title, the description, the completion criteria,
// the session, or writing the alias) — that is bookkeeping about the question
// rather than an answer to it; a task shown as anything else; and creating a
// task, which the caller above returns before reaching here because a task that
// does not exist has no question open on it.
//
// An earlier revision of this function only did ② and let `planned` and
// `unknown` through — measured on this branch's own binary: with zero
// submissions and zero request turns, `task_put(planned)` took a task from
// review v2 to planned v3 with the turn count unchanged. The comparison
// contract (dlddu/session-platform#289) fences the same writer from its own
// side, but a fence that only exists once the two are combined does not close
// the hole in this binary, which is what this one is for.
//
// **② A task already out of review does not have its open record orphaned.**
// This is the receipt state: the person's request moved the task to `planned`
// and the recorded decision is still open, so the monitor has something to
// settle. A bare write to a status that claims the work moved on would leave
// that record behind — the status filter would file the task with the work in
// flight while the only note that somebody is waiting sits in bookkeeping
// nothing on the read path shows. Settling it with the call that carries the
// evidence, or replacing the bookkeeping with task_book_put when there is
// genuinely nothing to settle, are both still open: what is refused is doing
// neither.
//
// Neither clause is a transition table and neither branches per status pair.
// ① is one comparison against the shown status; ② is one question about the
// record. Combining this with #289 double-checks but never double-writes, and
// the message a caller gets is whichever fence it meets first.
func refuseToLeaveReviewWithoutTheAnswer(
	ctx context.Context, tx *sql.Tx, current workTask, status string,
) error {
	shown, err := workStatusAsShown(ctx, tx, current)
	if err != nil {
		return err
	}
	if shown == workStatusReview {
		if status == workStatusReview {
			return nil
		}
		return workFail("conflict", "this task is at "+workStatusReview+
			", and the only thing that leaves it is the person it is waiting on submitting a review answer — "+
			"their pick or their own words, stored on the task, which receives it as "+
			workStatusPlanned+" in the same transaction. Writing "+status+
			" here would answer their question for them, and "+workStatusPlanned+
			" without a stored review answer is an empty queue slot rather than an answer. "+
			"An earlier application, a choice they drafted but did not send, an approval granted elsewhere, "+
			"a result somebody accepted and a version read before any of it are none of them that answer. "+
			"Correcting this task while the question stays open is allowed: write it with "+
			workStatusReview+" and change what else needs changing")
	}
	if workStatusKeepsAQuestionOpen(status) {
		return nil
	}
	open, hasOpen, err := readOpenReviewSubject(ctx, tx, current.ID)
	if err != nil {
		return err
	}
	if !hasOpen {
		return nil
	}
	return workFail("conflict", "this task carries an open review ("+reviewSubjectLine(open)+
		") and task_put would leave it behind at "+status+" — a task that reads as moved on while "+
		"somebody is still waiting hides the question from every reader. Settle it with "+
		taskReviewResumeTool+" (naming what confirmed the decision) or "+taskReviewCompleteTool)
}

// workStatusKeepsAQuestionOpen reports whether a task written at this status can
// still be waiting on somebody — the ones that do not claim the work moved on.
// It is phrased as the allow-list rather than as the list of statuses to refuse
// so that a status added beside the terminal ones is covered the day it lands
// rather than the day somebody remembers this function: a second name for
// "finished" would otherwise be a hole here, and the one in flight
// (dlddu/session-platform#274, `cancelled`) is exactly that shape.
//
// This is clause ②'s question only. Leaving a shown `review` is clause ①'s, and
// that one allows nothing but `review` itself.
func workStatusKeepsAQuestionOpen(status string) bool {
	switch status {
	case workStatusPlanned, workStatusReview, "unknown":
		return true
	}
	return false
}

// deleteWorkTask removes a task with its turns and retires the id. The parent's
// own decision records are left: they outlive the task row.
func deleteWorkTask(ctx context.Context, tx *sql.Tx, a workArgs) (any, error) {
	current, err := loadWorkTask(ctx, tx, a.ID)
	if err != nil {
		return nil, err
	}
	if current.Version != *a.ExpectedVersion {
		return nil, workFail("conflict", "expected_version does not match")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sp_work_turns WHERE task_id=?", a.ID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sp_work_delivery WHERE task_id=?", a.ID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sp_work_completion_verdict WHERE task_id=?", a.ID); err != nil {
		return nil, err
	}
	deleted, err := tx.ExecContext(ctx, "DELETE FROM sp_work_tasks WHERE id=? AND version=?", a.ID, current.Version)
	if err != nil {
		return nil, err
	}
	// Checked, not assumed: a delete that matched nothing means the version
	// moved under this caller, which is a lost race rather than a deletion.
	gone, err := deleted.RowsAffected()
	if err != nil {
		return nil, err
	}
	if gone != 1 {
		return nil, workFail("conflict", "expected_version does not match")
	}
	if err := dropWorkGuard(ctx, tx, a.ID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_retired VALUES (?)", a.ID); err != nil {
		return nil, err
	}
	return map[string]any{"id": a.ID, "version": current.Version, "deleted": true}, nil
}

// touchWorkTask moves a task's updated_at without moving its version. A turn is
// an event on the task rather than a new state of it, so a parent holding the
// version it read can still write the task it was working on.
func touchWorkTask(ctx context.Context, tx *sql.Tx, id string, now time.Time) error {
	_, err := tx.ExecContext(ctx, "UPDATE sp_work_tasks SET updated_at=? WHERE id=?", workNow(now), id)
	return err
}
