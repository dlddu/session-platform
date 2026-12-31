// Following a review answer until it is handed over (AC-N14).
//
// The notice (session_work_answer_notice.go) starts a monitor turn at once, and
// that was not the same as the work resuming. A worker whose session is a
// snapshot has to be restored first, session_restore answers `pending` after
// about twenty seconds, and the monitor's turn ends without waiting. Nothing
// told the monitor that the session had come up, so the answer sat in `planned`
// until the standing round. A worker that had to be created is the same, and
// its id is not known until the create is over.
//
// So the sidecar watches the answers whose hand-over is not on record, and
// tells the monitor lane again when the worker it needed comes up. A notice the
// lane never read — a refused hop, or a restart that emptied its queue — is
// sent again by the same loop.
//
// Nothing about this is stored. What is owed is read off the turns each time;
// what is kept in memory is only what this process saw, and a restart rebuilds
// it from the turns. It sends to the monitor lane and to nobody else: it does
// not restore a session, write to a worker or change a record.
package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	answerFollowPoll = 10 * time.Second
	// answerFollowWindow bounds what a restart picks up again. An older answer
	// that is still open is the standing round's.
	answerFollowWindow = 24 * time.Hour
	// answerCreateHorizon is when session_create calls a create that nobody
	// reports any more a failed one.
	answerCreateHorizon = 6 * time.Minute
)

// answerFollow is what this process knows about the answers it is following.
type answerFollow struct {
	mu sync.Mutex
	// storing counts the answers between their commit and their first notice,
	// by task, so the loop does not send a second one in that gap.
	storing map[string]int
	turns   map[int64]*followedAnswer
}

type followedAnswer struct {
	// receipt is the lane's ticket for the last prompt about this turn, until
	// that prompt's turn is over.
	receipt string
	// read says a prompt about this turn has run to its end.
	read bool
	// over is when the last prompt was seen to be over. A session created
	// after that was not asked for by its turn.
	over time.Time
	// down is the worker seen without a pod since the last prompt.
	down string
	// creates are the pending session creates seen since the answer was stored.
	// Nothing links a create to a task until it is over, so one that belongs to
	// other work can cost a prompt; the monitor tells them apart.
	creates map[string]*followedCreate
	// failureTold keeps a create that fails every time from asking for another
	// one until the round.
	failureTold bool
	// cut says a restart found the turn started with no worker named: it may
	// have ended before the create, or the create may be forgotten.
	cut bool
}

type followedCreate struct {
	started             time.Time
	ended, failed, told bool
}

type openAnswer struct {
	taskID, sessionID, requestedAt string
	turnID                         int64
	started                        bool
}

// sawCreates takes in what the list says about the creates since the answer.
func (one *followedAnswer) sawCreates(listed []sessionCreate, since string, now time.Time) {
	asked, err := time.Parse(time.RFC3339, since)
	if err != nil {
		return
	}
	reported := map[string]bool{}
	for _, create := range listed {
		started, err := time.Parse(time.RFC3339, create.StartedAt)
		if err != nil || started.Before(asked) {
			continue
		}
		key := create.Name + "\x00" + create.WorkloadType + "\x00" + create.StartedAt
		reported[key] = true
		if one.creates == nil {
			one.creates = map[string]*followedCreate{}
		}
		seen := one.creates[key]
		if seen == nil {
			seen = &followedCreate{started: started}
			one.creates[key] = seen
		}
		seen.ended, seen.failed = create.State != sessionCreateStarting, create.State == sessionCreateFailed
	}
	for key, seen := range one.creates {
		if !reported[key] && !seen.ended && now.Sub(seen.started) > answerCreateHorizon {
			seen.ended, seen.failed = true, true
		}
	}
}

// createOver says a create the last prompt's turn may have left behind is over
// and the monitor has not been told since.
func (one *followedAnswer) createOver() bool {
	starting := false
	for _, seen := range one.creates {
		starting = starting || !seen.ended
		if seen.ended && !seen.told && !seen.started.After(one.over) && !(seen.failed && one.failureTold) {
			return true
		}
	}
	return one.cut && !starting
}

// asked records that the lane took a prompt, which covers what was seen so far.
func (one *followedAnswer) asked(receipt string) {
	one.receipt, one.down, one.cut = receipt, "", false
	for _, seen := range one.creates {
		if seen.ended && !seen.told {
			seen.told, one.failureTold = true, one.failureTold || seen.failed
		}
	}
}

func (f *answerFollow) beginStore(taskID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.storing == nil {
		f.storing = map[string]int{}
	}
	f.storing[taskID]++
}

func (f *answerFollow) endStore(taskID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.storing[taskID]--; f.storing[taskID] <= 0 {
		delete(f.storing, taskID)
	}
}

// noticed records the first notice. An empty receipt is one the lane did not
// take, which the loop sends again.
func (f *answerFollow) noticed(turnID int64, receipt string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.turns == nil {
		f.turns = map[int64]*followedAnswer{}
	}
	f.turns[turnID] = &followedAnswer{receipt: receipt}
}

// adopt answers this process's state for one open turn, or nil while the store
// is still sending its first notice. A turn it has not seen was stored before a
// restart: one that was started had been read, and the worker may have come up
// while nobody was looking.
func (f *answerFollow) adopt(answer openAnswer) *followedAnswer {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.storing[answer.taskID] > 0 {
		return nil
	}
	if f.turns == nil {
		f.turns = map[int64]*followedAnswer{}
	}
	one := f.turns[answer.turnID]
	if one == nil {
		one = &followedAnswer{}
		if answer.started {
			one.read, one.over, one.down, one.cut = true, workClock(), answer.sessionID, answer.sessionID == ""
		}
		f.turns[answer.turnID] = one
	}
	return one
}

// known is the turns followed now. It is read before the records are, so that
// forget cannot drop an answer stored in between.
func (f *answerFollow) known() []int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]int64, 0, len(f.turns))
	for id := range f.turns {
		ids = append(ids, id)
	}
	return ids
}

// forget drops the known turns that no longer wait for a hand-over.
func (f *answerFollow) forget(known []int64, open []openAnswer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	waiting := make(map[int64]bool, len(open))
	for _, one := range open {
		waiting[one.turnID] = true
	}
	for _, id := range known {
		if !waiting[id] {
			delete(f.turns, id)
		}
	}
}

func (s *managerWorkDB) runAnswerFollow(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := s.followAnswers(ctx, workClock()); err != nil {
			s.logger.Warn("follow review answers", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// followAnswers is one pass over the answers that have not been handed over.
func (s *managerWorkDB) followAnswers(ctx context.Context, now time.Time) error {
	if !s.hasMonitorLane() {
		return nil
	}
	if _, err := os.Stat(s.path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	db, err := s.handle(ctx)
	if err != nil {
		return err
	}
	known := s.answers.known()
	open, err := openAnswers(ctx, db, now.Add(-answerFollowWindow))
	if err != nil {
		return err
	}
	s.answers.forget(known, open)
	if len(open) == 0 {
		return nil
	}
	// Without the list no worker is known to be up or down. A notice the lane
	// never read does not depend on it.
	var live map[string]liveSession
	var creates []sessionCreate
	var listErr error
	if s.workerEndpoint != "" {
		live, creates, listErr = s.listSessions(ctx)
	}
	for _, answer := range open {
		s.followAnswer(ctx, answer, live, creates, now)
	}
	return listErr
}

func (s *managerWorkDB) followAnswer(ctx context.Context, answer openAnswer, live map[string]liveSession, creates []sessionCreate, now time.Time) {
	one := s.answers.adopt(answer)
	if one == nil {
		return
	}
	up := false
	if live != nil {
		state := live[answer.sessionID].State
		up = state == "active" || state == "idle"
		if !up {
			one.down = answer.sessionID
		}
		one.sawCreates(creates, answer.requestedAt, now)
	}
	if one.receipt != "" {
		state, err := s.monitorLane.answer(ctx, one.receipt)
		if err != nil {
			return
		}
		switch state["state"] {
		case turnTicketDone, turnTicketExpired:
			one.receipt, one.read, one.over = "", true, workClock()
		case turnTicketUnknownRun, turnTicketAbsent:
			one.receipt, one.read = "", false
		default:
			return
		}
	}
	cameUp := up && one.down == answer.sessionID
	if one.read && !cameUp && !(live != nil && one.createOver()) {
		return
	}
	// The first notice says to leave a started turn alone, so a turn that was
	// started needs the other prompt whichever way it got here.
	prompt := answerNoticePrompt(answer.taskID, answer.turnID)
	if one.read || answer.started {
		prompt = answerResumePrompt(answer.taskID, answer.turnID)
	}
	// The pass read the records before its network calls. An answer handed over
	// since is not sent.
	if still, err := s.answerStillOpen(ctx, answer.turnID); err != nil || !still {
		return
	}
	receipt, err := s.monitorLane.ask(ctx, prompt)
	if err != nil {
		s.logger.Info("the monitor lane did not take a review answer prompt; it is sent again",
			"task", answer.taskID, "turn", answer.turnID, "err", err)
		return
	}
	one.asked(receipt)
	s.logger.Info("told the monitor lane about a review answer again",
		"task", answer.taskID, "turn", answer.turnID, "resume", one.read || answer.started)
}

// openAnswerSQL selects the answers that are the monitor's and have not been
// handed over. An answer that went to the parent as a direct event stays the
// parent's after the release too: the release leaves the task to the round.
// The hand-over can be on a later turn of the task, when the monitor puts the
// remaining work in a turn of its own.
const openAnswerSQL = `SELECT t.task_id,t.id,coalesce(k.session_id,''),t.started_at IS NOT NULL,t.requested_at
 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id JOIN sp_work_turn_origin o ON o.turn_id=t.id
 WHERE o.origin='` + workTurnOriginReviewAnswer + `' AND k.status IN ('planned','running') AND t.ended_at IS NULL
 AND NOT EXISTS (SELECT 1 FROM sp_work_turns y LEFT JOIN sp_work_turn_admin a ON a.turn_id=y.id
  WHERE y.task_id=t.task_id AND y.id>=t.id AND (y.session_seq IS NOT NULL OR a.ticket IS NOT NULL OR a.dispatch_state='` + workDispatchStateDispatched + `'))
 AND NOT EXISTS (SELECT 1 FROM sp_work_direct d WHERE d.task_id=t.task_id AND d.state='` + directStateHeld + `')
 AND NOT EXISTS (SELECT 1 FROM sp_work_direct_event e WHERE e.turn_id=t.id AND e.kind='review_answer')`

// openAnswers reads without the schema gate's migration, like openSentTurns: a
// slot nobody has called yet is left for its first caller to open.
func openAnswers(ctx context.Context, db *sql.DB, since time.Time) ([]openAnswer, error) {
	var tables int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table'
	 AND name IN ('sp_work_turn_origin','sp_work_turn_admin','sp_work_direct','sp_work_direct_event')`).Scan(&tables); err != nil || tables != 4 {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, openAnswerSQL+" AND t.requested_at>=? ORDER BY t.id", workNow(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var open []openAnswer
	for rows.Next() {
		var one openAnswer
		if err := rows.Scan(&one.taskID, &one.turnID, &one.sessionID, &one.started, &one.requestedAt); err != nil {
			return nil, err
		}
		open = append(open, one)
	}
	return open, rows.Err()
}

func (s *managerWorkDB) answerStillOpen(ctx context.Context, turnID int64) (bool, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return false, err
	}
	var open bool
	err = db.QueryRowContext(ctx, "SELECT EXISTS("+openAnswerSQL+" AND t.id=?)", turnID).Scan(&open)
	return open, err
}

// answerResumePrompt is what the monitor lane is told about an answer it has
// already read. The marketplace skill recognises it by its first line and
// delivery name; keep the two in step (see answerNoticePrompt).
func answerResumePrompt(taskID string, turnID int64) string {
	return "session-platform: a review answer you were already told about has no hand-over on record.\n\n" +
		"task_id=" + taskID +
		" turn_id=" + strconv.FormatInt(turnID, 10) +
		" delivery=" + answerResumeID(turnID) + "\n\n" +
		"Read that one task and that one turn out of the work records again, and the state of the task's own worker " +
		"session. It may have been restored since your last turn on this answer. If the task names no session, or you " +
		"asked for a new one, session_list and its pendingCreates say whether the one you asked for is up or failed: " +
		"link that one, and do not create another while it is starting.\n" +
		"That the turn is started is not a reason to stop: it was started and nothing went out. If approved work " +
		"remains, hand it to that session once, under the claim the turn already has. If a dispatch is recorded " +
		"without a receipt, settle that dispatch and do not issue another. If a hand-over is on record by now, or the " +
		"task is in review, finished or held by the parent, record nothing and start nothing. If it is waiting for " +
		"something else, leave it and say what.\n" +
		"This is not an approval, not a new answer, and not permission to widen anything. Your own standing round is " +
		"unchanged — do not add a schedule for this."
}

func answerResumeID(turnID int64) string { return "resume-" + strconv.FormatInt(turnID, 10) }
