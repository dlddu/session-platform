// The review answer notice: telling the monitor lane that a person has
// answered (AC-N14).
//
// A task that is waiting on a person is, by the monitor's own policy, a task it
// stops looking at: there is nothing to observe until the person acts, so
// polling it would be nagging. The consequence was that when the person finally
// did act — picked one of the sentences the session offered, or wrote their own,
// and pressed 답변 보내기 — the words sat in the ledger until the monitor's next
// scheduled round came past. The work was already decided and nothing was
// running.
//
// So the slot sends a notice, once, at the moment the answer lands. The review answer
// route already writes the turn (session_work_views.go), and only on a task
// that was waiting for a person's judgement; this names the task and the turn
// to the monitor lane of this very pod over the hop the parent's own handover
// already uses (session_work_lane.go). If the lane is idle its worker starts
// immediately; if it is busy the prompt waits in that lane's queue. There is no
// second lane, no new worker, no new schedule and no timer: the monitor's one
// standing round is untouched and stays the backstop.
//
// What the notice carries is the two ids and nothing else. Not the person's words —
// they are in the turn, and the monitor reads the turn. A notification that
// quoted them would be a second copy that can disagree with the record, and the
// whole point of the record is that it is the one.
//
// # Why there is a durable row for something this immediate
//
// Four seams, and none of them is closed by remembering a request_id in memory
// the way the parent's handover does (session_work_lane.go's
// laneAskIdempotencyKept) — that table dies with the sidecar, which is one of
// the seams:
//
//   - **Between the commit and the hop.** The turn is committed before the hop
//     is attempted, because the opposite order would hand over a turn that may
//     not exist. So the notice row is written *inside* the same
//     transaction as the turn: either both are there or neither is.
//   - **Between the hop and its acknowledgement.** The lane can take the prompt
//     and the sidecar die before it records that it did. The claim is leased, so
//     the row becomes deliverable again — and the re-delivery says which attempt
//     it is, so the monitor can tell it may have seen this before.
//   - **A restart of either side.** The sidecar's restart is the lease above.
//     The *lane's* restart is worse: the prompt was queued and is gone with the
//     conversation, and a receipt from a previous run of a lane answers
//     `unknown_run` by design (turn_ticket.go). That answer is the evidence this
//     sweep acts on — it re-delivers exactly when the lane that took the prompt
//     is no longer there.
//   - **The same request sent twice.** The app's own id already makes the store
//     idempotent; this row is keyed by the *turn*, so a replay of that id finds
//     the notice that was already recorded instead of queueing a second turn.
//
// # Taking it once
//
// Two things can act on one request: this delivery and the monitor's standing
// round, which rediscovers the open turn from the ledger regardless. They must
// not both do the work. What makes that safe is not this file — it is the turn
// itself. A turn the monitor has taken has `started_at` written on it under the
// turn lane's own counter, and that is read here narrowly, by task and turn id,
// immediately before every hop: a turn that has been started is never delivered,
// and a row for one is dropped. The monitor's side of the same rule is in the
// delivered prompt and in its skill contract: re-read those two ids, and if the
// turn is already started or ended, do nothing.
//
// A row that has been delivered and whose turn has since been started is
// deleted rather than kept as a "done" row, for the reason a finished
// monitoring loop is deleted (session_work_monitor.go): a row nothing will read
// again is the stale copy this area exists to stop accumulating.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

const (
	// The states one notice row is in. `delivering` is a claim rather than a
	// state of the world: it says a hop is in flight, and it is leased because
	// the process holding it can die mid-hop.
	workNoticeRowPending    = "pending"
	workNoticeRowDelivering = "delivering"
	workNoticeRowDelivered  = "delivered"

	// workNoticeClaimLease is how long a claim is honoured before another pass
	// may take the row back. It is twice one hop's ceiling (laneCallTimeout),
	// so a hop that is merely slow is never raced by a second one; anything
	// longer than that is a sidecar that is no longer running the hop at all.
	workNoticeClaimLease = 2 * laneCallTimeout

	// workNoticeSweepMax bounds one pass. A person's requests arrive a human
	// round trip apart, so a backlog this size means the lane has been
	// unreachable for a while; the rest stay on the row and the next request —
	// or the monitor's own round, which reads the ledger anyway — picks them
	// up. What is left behind is logged rather than dropped silently.
	workNoticeSweepMax = 16

	// The states the review answer route reports back for one notice. `accepted` is
	// the lane having taken the prompt; `pending` is the row recorded and
	// the lane not reachable. Neither says the work is done — only the turn
	// ending says that.
	workNoticeAccepted = "accepted"
	workNoticePending  = "pending"
)

// workNoticeRow is one notice as the slot keeps it.
type workNoticeRow struct {
	TurnID int64
	TaskID string
	// SourceID is the app's own request id, kept so a reader of this row can
	// line it up with the request the person sent rather than only with the
	// turn it became.
	SourceID string
	State    string
	Attempts int64
	// Ticket is the receipt the lane issued for the prompt it took
	// (turn_ticket.go). It carries the lane's run, which is what lets a later
	// pass ask whether the lane that took this is still there.
	Ticket     string
	RecordedAt string
	ClaimedAt  string
}

// reviewAnswerNotice is what the review answer route says about the notice. It is
// deliberately not the receipt: a receipt names a run of a lane inside this pod,
// and the reader of this answer is an app outside the session.
type reviewAnswerNotice struct {
	State string `json:"state"`
	// Attempts is how many hops this notice has taken, so a reader can tell a
	// first delivery from a re-delivery after a lost acknowledgement.
	Attempts int64 `json:"attempts"`
}

// hasMonitorLane reports whether this sidecar has a monitor lane to send a
// notice to. A manager running one lane has none, and that is not a degraded
// mode: the single lane is the one that reads the records, so there is nobody to
// notify. Handing the request to the parent instead would be answering a
// question nobody asked, so nothing is recorded and nothing is reported.
func (s *managerWorkDB) hasMonitorLane() bool { return s.monitorLane != nil }

// taskAwaitsPersonsJudgement reports whether a task was waiting on the person
// who just wrote. Only then is there a monitor to unblock: a request on a task
// that is planned, running or completed is an ordinary exchange the monitor
// finds on its own round, and a notice for one would be the nagging this
// avoids. Keep this predicate the single place that decides.
func taskAwaitsPersonsJudgement(status string) bool {
	return status == workStatusReview
}

// reviewAnswerAwaitedPersonsJudgement answers whether the task a request is about to
// be stored on was, at that moment, one its person was being waited on — which
// is the only thing that makes a notice due.
//
// It must be asked **before** the request is stored, and that is the whole point
// of it being its own function. Storing a request is allowed to move the very
// status this question is about: a task shown as `review` is received as
// `planned` in the same transaction (session_work_views.go). Asking afterwards
// reads the receipt's own doing and concludes nobody was waiting — dropping
// exactly the request that proved somebody was.
//
// The question is put to the **read path**, not to the status byte. readWorkTask
// is what the `db` tool, the sidecar views and the control plane all answer
// with, so its `status` is the word the person was actually looking at when they
// pressed send, and a notice is owed for what they saw. A word this image
// does not know is shown as unknown there, and is not restated here.
//
// The status is read as the JSON the read path serves on purpose: which struct
// carries it is the status domain's business.
func reviewAnswerAwaitedPersonsJudgement(ctx context.Context, tx *sql.Tx, taskID string) (bool, error) {
	answered, err := readWorkTask(ctx, tx, taskID)
	if err != nil {
		return false, err
	}
	record, ok := answered.(map[string]any)
	if !ok {
		return false, errors.New("the work task read answered a shape the notice cannot read")
	}
	encoded, err := json.Marshal(record["task"])
	if err != nil {
		return false, err
	}
	var shown struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(encoded, &shown); err != nil {
		return false, err
	}
	if shown.Status == "" {
		return false, errors.New("the work task read answered no status")
	}
	return taskAwaitsPersonsJudgement(shown.Status), nil
}

// recordReviewAnswerNotice records the notice owed for one stored request, inside the
// transaction that stored it. It reports whether there is a notice to send.
//
// awaited is reviewAnswerAwaitedPersonsJudgement's answer from **before** the store,
// and this function does not second-guess it by re-reading the task: by the time
// it runs, the status it would read may be the receipt of this very request.
// That ordering is the fix for losing a request to its own receipt, and it is
// why the decision arrives as an argument rather than as a row to look up.
//
// Nothing is recorded for a request that needs no notice, which is what makes
// "no delivery" the default rather than a thing to remember to skip: no monitor
// lane, a task that was not waiting on anybody, or a turn that has already been
// dealt with.
func recordReviewAnswerNotice(
	ctx context.Context, tx *sql.Tx, sourceID, taskID string,
	awaited bool, turn workTurn, paired bool, now time.Time,
) (bool, error) {
	if !paired {
		return false, nil
	}
	if turn.StartedAt != nil || turn.EndedAt != nil {
		// A replay whose turn the monitor has since picked up. The notice has
		// served its purpose; saying so again would start a turn about work
		// already in hand.
		return false, nil
	}
	if !awaited {
		// Nobody was waiting, so none is owed — but a replay of the request
		// that *was* owed one must still be answered with it. The first store
		// of this id recorded the notice and, where a receipt moved the task,
		// left it no longer awaiting judgement; re-sending that id then reads
		// `planned` here and would otherwise answer as though there had never
		// been a notice at all. The row, not the status, is the record.
		_, found, err := readNoticeRow(ctx, tx, turn.ID)
		return found, err
	}
	stamp := workNow(now)
	// OR IGNORE, so a resend of the same request id finds the notice already
	// recorded with its own attempt count rather than resetting it to a first
	// delivery that never happened.
	_, err := tx.ExecContext(ctx,
		`INSERT INTO sp_work_review_answer_notice (turn_id,task_id,source_id,state,attempts,ticket,recorded_at,claimed_at)
		 VALUES (?,?,?,?,0,'',?,'') ON CONFLICT(turn_id) DO NOTHING`,
		turn.ID, taskID, sourceID, workNoticeRowPending, stamp)
	return err == nil, err
}

// sendReviewAnswerNotice sends what is waiting and reports what became of this
// request's own notice.
//
// It runs after the storing transaction has committed, never inside it: the hop
// is a network call, and holding the slot's single connection across one would
// stop every other reader of this database for its duration.
//
// Older rows are swept in the same pass. That is the whole recovery path, and it
// is deliberately not a loop of its own: a pass costs one hop per waiting row
// and happens only when a person has just acted, so there is no worker here to
// start a lane nobody asked for. A row left behind by a sidecar that died has to
// wait for the next request or for the monitor's own standing round, which reads
// the ledger and finds the open turn regardless.
func (s *managerWorkDB) sendReviewAnswerNotice(ctx context.Context, turnID int64) *reviewAnswerNotice {
	db, err := s.handle(ctx)
	if err != nil {
		s.logger.Info("the review answer notice could not reach the work records", "err", err)
		return &reviewAnswerNotice{State: workNoticePending}
	}
	var target workNoticeRow
	var found bool
	var others []workNoticeRow
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		var readErr error
		if target, found, readErr = readNoticeRow(ctx, tx, turnID); readErr != nil {
			return readErr
		}
		others, readErr = openNoticeRows(ctx, tx, turnID, workClock(), workNoticeSweepMax+1)
		return readErr
	}); err != nil {
		s.logger.Info("the waiting review answer notices could not be read", "err", err)
		return &reviewAnswerNotice{State: workNoticePending}
	}
	if !found {
		// The row only leaves when the turn it names has been taken or the task
		// it names is gone (deliverNoticeRow), so its absence here is the
		// notice having already served its purpose.
		return &reviewAnswerNotice{State: workNoticeAccepted}
	}
	// This request's own notice goes first: it is the one the person is
	// waiting on an answer about, and the pass is bounded.
	state, attempts := s.deliverNoticeRow(ctx, db, target)
	if len(others) > workNoticeSweepMax {
		// Said out loud rather than trimmed quietly: a bounded pass that looks
		// like a complete one is how a backlog stops being visible.
		s.logger.Info("more review answer notices are waiting than one pass carries",
			"carried", workNoticeSweepMax, "waiting", len(others))
		others = others[:workNoticeSweepMax]
	}
	for _, row := range others {
		s.deliverNoticeRow(ctx, db, row)
	}
	return &reviewAnswerNotice{State: state, Attempts: attempts}
}

// deliverNoticeRow carries one notice: narrow re-read, claim, hop,
// acknowledge. Each step is its own transaction, so the hop is never inside one.
func (s *managerWorkDB) deliverNoticeRow(ctx context.Context, db *sql.DB, row workNoticeRow) (string, int64) {
	attempt := row.Attempts
	pruned := false
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		// The target is re-read here, by this task and this turn alone, because
		// everything that would make the notice wrong has happened since the
		// row was written: the turn may have been started by the monitor's own
		// round, the task may have been deleted. This is the gate that makes the
		// work happen once.
		turn, loadErr := loadWorkTurn(ctx, tx, row.TaskID, row.TurnID)
		if loadErr != nil {
			var known workError
			if errors.As(loadErr, &known) && known.Code == "not_found" {
				pruned = true
				return dropNoticeRow(ctx, tx, row.TurnID)
			}
			return loadErr
		}
		if turn.StartedAt != nil || turn.EndedAt != nil {
			pruned = true
			return dropNoticeRow(ctx, tx, row.TurnID)
		}
		return nil
	}); err != nil {
		s.logger.Info("a review answer notice could not be re-read", "turn", row.TurnID, "err", err)
		return workNoticePending, attempt
	}
	if pruned {
		// The monitor has the turn, or there is no turn left to name.
		return workNoticeAccepted, attempt
	}
	// A row a lane already took is re-delivered only on the lane's own evidence
	// that the run holding it is gone. Age alone must never re-deliver it: every
	// later request would then queue another turn about the same answer.
	if row.State == workNoticeRowDelivered && !s.noticeLaneIsGone(ctx, row) {
		return workNoticeAccepted, attempt
	}
	var deliver bool
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		var claimErr error
		if row.State == workNoticeRowDelivered {
			deliver, attempt, claimErr = claimNoticeRowForRedelivery(
				ctx, tx, row.TurnID, row.Ticket, workClock())
			return claimErr
		}
		deliver, attempt, claimErr = claimNoticeRow(ctx, tx, row.TurnID, workClock())
		return claimErr
	}); err != nil {
		s.logger.Info("a review answer notice could not be claimed", "turn", row.TurnID, "err", err)
		return workNoticePending, attempt
	}
	if !deliver {
		// Another pass holds a live claim on this row, or it moved under this
		// one. Neither is a failure, and neither is a second hop.
		return workNoticeAccepted, attempt
	}
	ticket, err := s.monitorLane.ask(ctx, answerNoticePrompt(row, attempt))
	if err != nil {
		s.logger.Info("the monitor lane did not take a review answer notice", "turn", row.TurnID, "err", err)
		if releaseErr := s.workTx(ctx, db, func(tx *sql.Tx) error {
			return releaseNoticeRow(ctx, tx, row.TurnID)
		}); releaseErr != nil {
			s.logger.Info("a refused notice could not be put back", "turn", row.TurnID, "err", releaseErr)
		}
		return workNoticePending, attempt
	}
	if ackErr := s.workTx(ctx, db, func(tx *sql.Tx) error {
		return markNoticeDelivered(ctx, tx, row.TurnID, ticket, workClock())
	}); ackErr != nil {
		// The lane has the prompt and this did not get written down. Reporting
		// it as accepted is the truth about the hop; the lease is what makes the
		// row deliverable again, and the monitor is told which attempt it is.
		s.logger.Info("a delivered notice could not be acknowledged", "turn", row.TurnID, "err", ackErr)
	}
	return workNoticeAccepted, attempt
}

// answerNoticePrompt is the whole of what the monitor lane is told. It is the
// platform's own sentence rather than a wrapper around the person's — their
// words are the turn's, and this says where to read them.
//
// It names which attempt this is because the monitor may have seen it before: a
// delivery whose acknowledgement was lost, or whose lane restarted, arrives
// again under the same `delivery` id. The three refusals it ends with are the
// ones this path can actually produce, and each is a thing the monitor must not
// do on the strength of being told.
//
// Keep this in step with the consuming contract in the plugin marketplace
// (skillset/task-lifecycle/references/review-answer-notice.md), which
// quotes it: a prompt the skill cannot recognise is a prompt that reads as a
// person speaking.
func answerNoticePrompt(row workNoticeRow, attempt int64) string {
	return "session-platform: a person has sent a review answer on a task that was waiting for their judgement.\n\n" +
		"task_id=" + row.TaskID +
		" turn_id=" + strconv.FormatInt(row.TurnID, 10) +
		" delivery=" + answerNoticeID(row.TurnID) +
		" attempt=" + strconv.FormatInt(attempt, 10) + "\n\n" +
		"Read that one task and that one turn out of the work records before you decide anything. " +
		"They are the only new fact, and the person's words are in the turn — they are not quoted here, " +
		"because the record is the one copy.\n" +
		"Take it once. If that turn has already been started or ended, it is already yours or already " +
		"settled: record nothing and start nothing. An attempt above 1 means this was delivered before, " +
		"so check that before acting.\n" +
		"This is not an approval, not a new task, and not permission to widen anything. Your own standing " +
		"round is unchanged and this does not replace it — do not add a schedule for it."
}

// answerNoticeID names one notice across its re-deliveries. It is the turn,
// because the turn is what the notice is about: an id that changed per attempt
// would make two deliveries of one request look like two requests.
func answerNoticeID(turnID int64) string { return "notice-" + strconv.FormatInt(turnID, 10) }

// openNoticeRows is every other notice this pass may act on, oldest turn
// first: the ones waiting, the ones whose claim has expired, and the ones a lane
// took — the last because whether that lane is still running them is a question
// only the lane can answer, and it cannot be asked from inside a transaction.
//
// The turn the caller is answering about is excluded, because the caller carries
// that one itself and first.
func openNoticeRows(ctx context.Context, tx *sql.Tx, except int64, now time.Time, limit int) ([]workNoticeRow, error) {
	expired := workNow(now.Add(-workNoticeClaimLease))
	rows, err := tx.QueryContext(ctx,
		`SELECT turn_id,task_id,source_id,state,attempts,ticket,recorded_at,claimed_at
		   FROM sp_work_review_answer_notice
		  WHERE turn_id<>?
		    AND (state=? OR (state=? AND claimed_at<=?) OR state=?)
		  ORDER BY turn_id LIMIT ?`,
		except, workNoticeRowPending, workNoticeRowDelivering, expired, workNoticeRowDelivered, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []workNoticeRow{}
	for rows.Next() {
		var row workNoticeRow
		if err := rows.Scan(&row.TurnID, &row.TaskID, &row.SourceID, &row.State,
			&row.Attempts, &row.Ticket, &row.RecordedAt, &row.ClaimedAt); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// claimNoticeRow takes one waiting row for a hop and returns the attempt
// number that hop is. One conditional UPDATE, so two passes holding the same
// row cannot both get through: reading the state and then writing it would let
// them.
//
// The claim is honoured for workNoticeClaimLease and then it is not, because the
// alternative is a row that one dead process owns for ever. A row that was
// delivered is not reachable from here at any age — that needs the lane's own
// evidence (claimNoticeRowForRedelivery).
func claimNoticeRow(ctx context.Context, tx *sql.Tx, turnID int64, now time.Time) (bool, int64, error) {
	stamp := workNow(now)
	expired := workNow(now.Add(-workNoticeClaimLease))
	result, err := tx.ExecContext(ctx,
		`UPDATE sp_work_review_answer_notice
		    SET state=?, attempts=attempts+1, claimed_at=?
		  WHERE turn_id=? AND (state=? OR (state=? AND claimed_at<=?))`,
		workNoticeRowDelivering, stamp, turnID,
		workNoticeRowPending, workNoticeRowDelivering, expired)
	if err != nil {
		return false, 0, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed == 0 {
		return false, 0, err
	}
	attempts, err := noticeRowAttempts(ctx, tx, turnID)
	return true, attempts, err
}

// claimNoticeRowForRedelivery is the same claim for a row a lane already took,
// used once the lane has said that run of it is gone. It is separate so that a
// delivered row can never be re-claimed by the ordinary path on the strength of
// its age alone.
func claimNoticeRowForRedelivery(ctx context.Context, tx *sql.Tx, turnID int64, ticket string, now time.Time) (bool, int64, error) {
	result, err := tx.ExecContext(ctx,
		`UPDATE sp_work_review_answer_notice SET state=?, attempts=attempts+1, claimed_at=?
		  WHERE turn_id=? AND state=? AND ticket=?`,
		workNoticeRowDelivering, workNow(now), turnID, workNoticeRowDelivered, ticket)
	if err != nil {
		return false, 0, err
	}
	changed, err := result.RowsAffected()
	if err != nil || changed == 0 {
		return false, 0, err
	}
	attempts, err := noticeRowAttempts(ctx, tx, turnID)
	return true, attempts, err
}

func noticeRowAttempts(ctx context.Context, tx *sql.Tx, turnID int64) (int64, error) {
	var attempts int64
	err := tx.QueryRowContext(ctx,
		"SELECT attempts FROM sp_work_review_answer_notice WHERE turn_id=?", turnID).Scan(&attempts)
	return attempts, err
}

func markNoticeDelivered(ctx context.Context, tx *sql.Tx, turnID int64, ticket string, now time.Time) error {
	_, err := tx.ExecContext(ctx,
		"UPDATE sp_work_review_answer_notice SET state=?, ticket=?, claimed_at=? WHERE turn_id=?",
		workNoticeRowDelivered, ticket, workNow(now), turnID)
	return err
}

// releaseNoticeRow puts a row the lane would not take back where it was. The
// attempt count is not wound back: it counts hops, and a refused hop happened.
func releaseNoticeRow(ctx context.Context, tx *sql.Tx, turnID int64) error {
	_, err := tx.ExecContext(ctx,
		"UPDATE sp_work_review_answer_notice SET state=?, claimed_at='' WHERE turn_id=? AND state=?",
		workNoticeRowPending, turnID, workNoticeRowDelivering)
	return err
}

func dropNoticeRow(ctx context.Context, tx *sql.Tx, turnID int64) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM sp_work_review_answer_notice WHERE turn_id=?", turnID)
	return err
}

// readNoticeRow reads one row by the turn it names.
func readNoticeRow(ctx context.Context, tx *sql.Tx, turnID int64) (workNoticeRow, bool, error) {
	var row workNoticeRow
	err := tx.QueryRowContext(ctx,
		`SELECT turn_id,task_id,source_id,state,attempts,ticket,recorded_at,claimed_at
		   FROM sp_work_review_answer_notice WHERE turn_id=?`, turnID).
		Scan(&row.TurnID, &row.TaskID, &row.SourceID, &row.State,
			&row.Attempts, &row.Ticket, &row.RecordedAt, &row.ClaimedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return workNoticeRow{}, false, nil
	}
	if err != nil {
		return workNoticeRow{}, false, err
	}
	return row, true, nil
}

// noticeLaneIsGone asks the lane whether the run that took this prompt is
// still there. `unknown_run` is the lane's own answer for a receipt from a
// previous run of itself (turn_ticket.go), and it is the only answer that means
// the queued prompt went with the conversation.
//
// Anything else — queued, running, done, or a refusal this code cannot
// interpret — is treated as "still there". Being wrong in that direction costs
// the monitor's standing round finding the turn a little later; being wrong the
// other way queues a second turn about work in hand.
func (s *managerWorkDB) noticeLaneIsGone(ctx context.Context, row workNoticeRow) bool {
	if row.State != workNoticeRowDelivered || row.Ticket == "" {
		return false
	}
	answer, err := s.monitorLane.answer(ctx, row.Ticket)
	if err != nil {
		return false
	}
	state, _ := answer["state"].(string)
	return state == turnTicketUnknownRun
}
