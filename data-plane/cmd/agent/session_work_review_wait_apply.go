// The run of the review-wait one-off: the checks each target passes before
// anything is written, and the single key written when it does. The tool's
// shape and the reasoning behind it are in
// session_work_review_wait_reconcile.go.
//
// A skip and a failure are kept strictly apart here, because they mean opposite
// things about what has already happened. A skip is a *fact this run read
// successfully*: the task moved, the counter moved, the pull request reads
// differently. The run goes on, and everything it wrote before stays written. A
// failure is a read or a write that did not happen — a database error, details
// that will not decode — and it is returned to the caller so its one transaction
// rolls the whole run back. Turning a failure into a skip would leave earlier
// writes committed on the strength of a check that never ran.
//
// On the three version lanes, deliberately treated differently:
//
// The task version and the turn-lane counter are *identity* — they say "this is
// the task I was reviewed against" — so they are pinned in the list and a
// mismatch skips.
//
// The bookkeeping counter is the lane this call writes, so it is a
// compare-and-swap, and under mode=apply the caller names the value it just
// read for each target. That is why mode=report answers with the current value:
// the caller reads, pins what it read, and applies. The monitor writes its own
// keys into this bookkeeping continuously — all ten of these tasks moved this
// counter by nine in under an hour while they were being read — so the pinned
// value is a statement about *when* the caller looked, and a run that finds it
// moved reports the drift instead of writing against a stale reading. Nothing
// is clobbered either way: writeReviewDetails reads the latest committed details
// inside this transaction and adds one key, so concurrent monitor keys survive.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

// reconcileReviewWaits is the one-off itself.
func reconcileReviewWaits(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	apply := a.Mode == reviewWaitModeApply
	result := reviewWaitReconcileResult{
		Mode: a.Mode, Allowlisted: len(reviewWaitTargets), Recorded: []reviewWaitWritten{},
		AlreadyHeld: []string{}, Conflicting: []reviewWaitSkip{}, Skipped: []reviewWaitSkip{},
	}
	skip := func(id, reason string) {
		result.Skipped = append(result.Skipped, reviewWaitSkip{ID: id, Reason: reason})
	}
	conflict := func(id, reason string) {
		result.Conflicting = append(result.Conflicting, reviewWaitSkip{ID: id, Reason: reason})
	}
	for _, target := range reviewWaitTargets {
		task, held, err := loadReviewWaitTask(ctx, tx, target.id)
		if err != nil {
			return nil, err
		}
		if !held {
			// The list is fixed in the image and a slot is entitled not to hold one
			// of them. Reported, so the absence is never silent.
			skip(target.id, "this slot does not hold that task")
			continue
		}
		turnVersion, bookVersion, err := workGuards(ctx, tx, target.id)
		if err != nil {
			return nil, err
		}
		if why := reviewWaitIdentityMismatch(target, task, turnVersion); why != "" {
			skip(target.id, why)
			continue
		}
		if why := reviewWaitPRMismatch(target, a.ObservedPullRequests[target.id]); why != "" {
			skip(target.id, why)
			continue
		}
		why, err := reviewWaitTurnMismatch(ctx, tx, target)
		if err != nil {
			return nil, err
		}
		if why != "" {
			skip(target.id, why)
			continue
		}
		// Unparseable bookkeeping is a failure, not a skip: this code cannot tell
		// what is in there, so it cannot tell whether writing would destroy the
		// only copy. It goes up and the run rolls back.
		details, err := readReviewDetails(ctx, tx, target.id)
		if err != nil {
			return nil, err
		}
		// An open review is the person already holding a question on this task. A
		// recorded wait beside it is the disagreement projectReviewWait reports,
		// not a reconciliation.
		if _, open := openReviewOf(details); open {
			conflict(target.id, "details."+workReviewKey+" is open, so the person already holds a "+
				"question here; it is left exactly as it is")
			continue
		}
		record := reviewWaitRecordFor(target, now)
		// Checked against the same reader the screen uses, before it is written: a
		// record this image would answer as unexplained explains nothing, and
		// writing it would trade a bare `review` for a bare `review` with a field
		// on it.
		probe := readReviewWaitRecord(map[string]any{workReviewWaitKey: record})
		if !probe.stated {
			skip(target.id, "the record for this target "+probe.why+
				", so it would not explain the wait it was written for")
			continue
		}
		if existing, carried := details[workReviewWaitKey]; carried {
			if sameReviewWaitRecord(existing, record) {
				result.AlreadyHeld = append(result.AlreadyHeld, target.id)
				continue
			}
			conflict(target.id, "details."+workReviewWaitKey+" already holds a different record, "+
				"which is left exactly as it is: something else recorded a wait here, and "+
				"overwriting it would destroy that account")
			continue
		}
		// A technical wait already beside the task is a second statement about the
		// same thing, and this image answers two of them as a disagreement for a
		// person to settle (session_work_review_wait.go). Writing anyway would
		// produce exactly the unexplained row this one-off exists to remove, so
		// the existing record is preserved and the clash is reported.
		if readTechnicalWait(details).present {
			conflict(target.id, "details."+workTechnicalWaitKey+" is already recorded, and a "+
				workReviewWaitKey+" beside it is a disagreement rather than a reconciliation; "+
				"the existing record is left exactly as it is")
			continue
		}
		written := reviewWaitWritten{
			ID: target.id, Status: task.Status, TaskVersion: task.Version,
			TurnVersion: turnVersion, BookVersionBefore: bookVersion, BookVersionAfter: bookVersion,
			Kind: probe.wait.Kind, NextOwner: probe.wait.NextOwner, Choices: len(probe.wait.Choices),
		}
		if !apply {
			result.Recorded = append(result.Recorded, written)
			continue
		}
		// A write needs the caller to have named this counter. Without it there is
		// no statement about when they looked, and a one-off over work a person
		// already has does not write on an unstated reading.
		pinned, named := a.ExpectedBookVersions[target.id]
		if !named {
			skip(target.id, "no expected_book_versions entry was given for it, and a write is "+
				"only applied against the counter the caller just read")
			continue
		}
		if pinned != bookVersion {
			skip(target.id, fmt.Sprintf("bookkeeping counter is %d, not the %d the caller pinned; "+
				"the bookkeeping was written since it was read, so read it again and judge it afresh",
				bookVersion, pinned))
			continue
		}
		next, err := swapWorkGuard(ctx, tx, target.id, workGuardBook, pinned)
		if err != nil {
			return nil, err
		}
		written.BookVersionAfter = next
		details[workReviewWaitKey] = record
		if err := writeReviewDetails(ctx, tx, target.id, details); err != nil {
			return nil, err
		}
		result.Recorded = append(result.Recorded, written)
	}
	return result, nil
}

// loadReviewWaitTask reads one allowlisted task, reporting absence as absence
// rather than as an error: a slot not holding one of a fixed list is an ordinary
// fact about that slot, while a failed read is not.
func loadReviewWaitTask(ctx context.Context, tx *sql.Tx, id string) (workTask, bool, error) {
	var count int
	if err := tx.QueryRowContext(ctx,
		"SELECT count(*) FROM sp_work_tasks WHERE id=?", id).Scan(&count); err != nil {
		return workTask{}, false, err
	}
	if count == 0 {
		return workTask{}, false, nil
	}
	task, err := loadWorkTask(ctx, tx, id)
	if err != nil {
		return workTask{}, false, err
	}
	return task, true, nil
}

// reviewWaitIdentityMismatch says why this is not the task the target was
// reviewed against, and "" when it is. Everything it compares was read
// successfully, so everything it returns is a skip.
func reviewWaitIdentityMismatch(target reviewWaitTarget, task workTask, turnVersion int64) string {
	stale := "; it moved since it was read, so read it again and judge it afresh"
	// The stored byte, not the shown status: a legacy `blocked` byte that merely
	// resolves to review is a different row than the one reviewed.
	if task.Status != workStatusReview {
		return "stored status is " + task.Status + ", not " + workStatusReview + stale
	}
	if task.Version != target.taskVersion {
		return fmt.Sprintf("task version is %d, not the %d it was reviewed at%s",
			task.Version, target.taskVersion, stale)
	}
	if turnVersion != target.turnVersion {
		return fmt.Sprintf("turn-lane counter is %d, not the %d it was reviewed at; a turn was "+
			"written since it was read, so read it again and judge it afresh",
			turnVersion, target.turnVersion)
	}
	return ""
}

// reviewWaitTurnMismatch says why the task's latest turn is not the one the
// target was reviewed against, "" when it is, and an error when the turn could
// not be read at all — which is a failure for the caller's transaction to roll
// back, not a target to pass over.
func reviewWaitTurnMismatch(
	ctx context.Context, tx *sql.Tx, target reviewWaitTarget,
) (string, error) {
	latest, found, err := latestReviewWaitTurn(ctx, tx, target.id)
	if err != nil {
		return "", err
	}
	id := strconv.FormatInt(target.latestTurnID, 10)
	if !found {
		return "the task has no turns, but it was reviewed with turn " + id, nil
	}
	if latest.ID != target.latestTurnID {
		return fmt.Sprintf("latest turn is %d, not the %s it was reviewed at; a turn arrived "+
			"since it was read, so read it again and judge it afresh", latest.ID, id), nil
	}
	if ended := latest.EndedAt != nil; ended != target.turnEnded {
		state := "open"
		if ended {
			state = "ended"
		}
		return "turn " + id + " is now " + state + ", which is not how it was reviewed; whether a " +
			"question can be put on the turn depends on it, so read it again and judge it afresh", nil
	}
	// A question or a list of choices on that turn means the person has already
	// been given something to answer here, and a recorded card would be a second,
	// quieter one.
	if latest.Question != nil {
		return "turn " + id + " now asks a question, so the person was already given " +
			"something to answer", nil
	}
	if len(latest.Choices) != 0 {
		return "turn " + id + " now offers choices, so the person was already given " +
			"something to send", nil
	}
	return "", nil
}

// reviewWaitPRMismatch says why a target resting on a pull request may not be
// applied against what the caller just read, and "" when the two agree.
//
// A target that rests on no pull request needs nothing passed, and passing
// something for it is not an error — a caller reading more than it had to is not
// a reason to refuse.
func reviewWaitPRMismatch(target reviewWaitTarget, observed *reviewWaitPREvidence) string {
	if target.pr == nil {
		return ""
	}
	if observed == nil {
		return fmt.Sprintf("its recorded reason rests on pull request #%d, whose state is "+
			"transient, so it is only applied against a freshly read observed_pull_requests entry",
			target.pr.Number)
	}
	// "Nobody looked" is not "there is nothing there". A target written against a
	// head that carries no approval status may only be applied by a caller that
	// actually looked and found none.
	if observed.Approval == reviewWaitApprovalUnchecked {
		return fmt.Sprintf("pull request #%d's review/manual-approval state was not read, and an "+
			"unread approval is not evidence that there is none", target.pr.Number)
	}
	for _, field := range []struct{ name, want, got string }{
		{"number", strconv.Itoa(target.pr.Number), strconv.Itoa(observed.Number)},
		{"head", target.pr.Head, observed.Head},
		{"ci_success", target.pr.CISuccess, observed.CISuccess},
		{"approval", target.pr.Approval, observed.Approval},
		{"mergeable", target.pr.Mergeable, observed.Mergeable},
	} {
		if field.want != field.got {
			return fmt.Sprintf("pull request #%d now reads %s=%q where the recorded reason was "+
				"written against %q; the reason is no longer true, so read it again and judge it afresh",
				target.pr.Number, field.name, field.got, field.want)
		}
	}
	return ""
}

// reviewWaitRecordFor is the record as it will be stored: the target's own
// statement, plus when it was written and by what.
func reviewWaitRecordFor(target reviewWaitTarget, now time.Time) map[string]any {
	record := map[string]any{
		"recorded_at": workNow(now), "recorded_by": taskReviewWaitReconcileTool,
	}
	for key, value := range target.wait {
		record[key] = value
	}
	return record
}

// sameReviewWaitRecord reports whether a record already on the task says the
// same thing as the one this run would write.
//
// The provenance fields are left out on purpose: a second run writes a later
// recorded_at, and treating that as a difference would turn every re-run into a
// conflict. Everything a reader acts on is compared. Both sides go through JSON
// so a value the database decoded is compared with the literal in the list by
// what it says rather than by its Go type.
func sameReviewWaitRecord(existing any, want map[string]any) bool {
	held, isObject := existing.(map[string]any)
	if !isObject {
		return false
	}
	normalize := func(record map[string]any) any {
		compared := map[string]any{}
		for key, value := range record {
			if key == "recorded_at" || key == "recorded_by" {
				continue
			}
			compared[key] = value
		}
		encoded, err := json.Marshal(compared)
		if err != nil {
			return nil
		}
		var decoded any
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			return nil
		}
		return decoded
	}
	left, right := normalize(held), normalize(want)
	return left != nil && reflect.DeepEqual(left, right)
}

// latestReviewWaitTurn reads the task's newest turn: its id, whether it is over,
// and whether it already puts something to the person. A row that will not
// decode is an error, not an empty turn.
func latestReviewWaitTurn(ctx context.Context, tx *sql.Tx, taskID string) (workTurn, bool, error) {
	var turn workTurn
	var choices string
	err := tx.QueryRowContext(ctx,
		"SELECT id,question,choices,ended_at FROM sp_work_turns WHERE task_id=? ORDER BY id DESC LIMIT 1",
		taskID).Scan(&turn.ID, &turn.Question, &choices, &turn.EndedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return workTurn{}, false, nil
	}
	if err != nil {
		return workTurn{}, false, err
	}
	if choices != "" {
		if err := json.Unmarshal([]byte(choices), &turn.Choices); err != nil {
			return workTurn{}, false, err
		}
	}
	return turn, true, nil
}
