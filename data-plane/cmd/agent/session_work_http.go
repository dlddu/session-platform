// The work records outside the session: one page of this slot's tasks, one page
// of a task's turns, and the one write a reader out there has — a person's
// review answer, which becomes the next turn of a task.
//
// These are the whole surface now. The ledger-shaped views that used to sit
// beside them are gone with the ledger (AC-N10), and so is the projection that
// answered them from the work records: a shape with nowhere to put a task's
// description and completion criteria, or a turn's instruction, answer,
// explanation, question and artifacts, could only ever show that work existed.
//
// A task's history is its turns. There is no separate history route any more —
// a past management event was never a turn, and dressing one up as a turn would
// put words in a person's mouth, so the events the ledger kept were not carried
// (session_work_adopt.go).
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// managerWorkDBWorkTasksPath and managerWorkDBWorkTurnsPath are these views' paths
	// on the sidecar. Keep in sync with data-plane/cmd/agent (agentWorkTasksPath
	// derivation) and control-plane/internal/adapter/k8s.
	managerWorkDBWorkTasksPath = "/manager-work-db/work/tasks"
	managerWorkDBWorkTurnsPath = "/manager-work-db/work/turns"
	// managerWorkDBReviewAnswersPath is where a review answer from outside the
	// session is stored. It is the one write on this path, and what it writes
	// is a turn: a person's words are an exchange on the task, not a row
	// beside it. The agent beside this sidecar is the same image, so there is
	// no older name to keep here.
	managerWorkDBReviewAnswersPath = "/manager-work-db/work/review-answers"
)

// reviewAnswerBody is what the control plane sends. The author is the caller's
// own derivation from the boundary that authenticated the person — the app
// never gets to name it — and it is bookkeeping, exactly like a task's owner:
// no tool, approval or merge is granted on the strength of it.
type reviewAnswerBody struct {
	ID     string `json:"id"`
	TaskID string `json:"task_id"`
	Text   string `json:"text"`
	Author string `json:"author"`
	// ChoiceTurnID, when given, is the turn whose offered choices the person
	// picked from. The platform refuses a pick from a turn that is no longer
	// the latest, so a screen left open while the task moved on cannot act on
	// it. Free text omits it and is never refused for staleness.
	ChoiceTurnID *int64 `json:"choice_turn_id,omitempty"`
}

// serveReviewAnswers stores one person's review answer as the next turn of a
// task.
//
// It restores no snapshot and starts no turn of the *person's* conversation:
// the answer is a turn of the work, not a message in the chat. One thing it
// does do: the answer is handed to this manager's monitor lane at once, because
// that is the lane that stopped looking at the task precisely because it was
// waiting on the person (session_work_answer_notice.go). A task that is not in
// review is not waiting on anyone and is refused (not_in_review).
//
// Idempotency is the caller's own id — the same id with the same words answers
// with the turn already appended and sends no notice.
func (s *managerWorkDB) serveReviewAnswers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "the review answer view accepts POST", http.StatusMethodNotAllowed)
		return
	}
	if !fromLoopback(r) {
		http.Error(w, "the review answer view is only for this pod", http.StatusForbidden)
		return
	}
	var body reviewAnswerBody
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", "body must be {id, task_id, text, author}")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), managerWorkDBCallTimeout)
	defer cancel()
	stored, replayed, err := s.storeReviewAnswer(ctx, body, workClock())
	if err != nil {
		var known workError
		if errors.As(err, &known) {
			writeWorkViewError(w, workViewStatus(known.Code), known.Code, known.ErrorText)
			return
		}
		// A SQLite message can name the database file; the reader outside the
		// session gets the class only, and the detail stays in the log.
		s.logger.Info("review answer could not be stored", "err", err)
		writeWorkViewError(w, http.StatusInternalServerError, "storage_error", "the review answer could not be stored")
		return
	}
	// A replay of an answer already stored answers 200 with the same turn; a
	// first store answers 201. Either way the caller learns the answer is on
	// the slot, which is what it has to tell the person.
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	answer := map[string]any{"turn": stored, "replayed": replayed}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(answer); err != nil {
		s.logger.Info("review answer reply could not be written", "err", err)
	}
}

// storeReviewAnswer validates the answer and appends it in one transaction, so
// the turn and the record of where it came from commit together, then sends
// this manager's monitor lane one notice (session_work_answer_notice.go). A
// first store only succeeds on a task in review, so every one of them is an
// answer the monitor stopped to wait for; a replay sends nothing, because its
// first store already did or the monitor's round has the turn.
func (s *managerWorkDB) storeReviewAnswer(
	ctx context.Context, body reviewAnswerBody, now time.Time,
) (workTurnView, bool, error) {
	outcome, err := s.storeReviewAnswerFrom(ctx, body, nil, now)
	return outcome.turn, outcome.replayed, err
}

// Who continues after an answer is stored.
const (
	answerHandoffDirect   = "parent_direct"
	answerHandoffMonitor  = "monitor_notified"
	answerHandoffRound    = "monitor_next_round"
	answerHandoffThisLane = "this_lane"
	answerHandoffEarlier  = "already_handed_over"
)

type reviewAnswerOutcome struct {
	turn     workTurnView
	replayed bool
	// status is the task's, read in the storing transaction.
	status  string
	handoff string
	chat    *chatAnswerRecord
}

// storeReviewAnswerFrom is the store both ways in share. chat is nil for an
// answer the app sent.
func (s *managerWorkDB) storeReviewAnswerFrom(
	ctx context.Context, body reviewAnswerBody, chat *chatAnswer, now time.Time,
) (reviewAnswerOutcome, error) {
	if !workID.MatchString(body.ID) {
		return reviewAnswerOutcome{}, workFail("invalid_argument", "id must be 1..128 letters, digits, _ or -")
	}
	if !workID.MatchString(body.TaskID) {
		return reviewAnswerOutcome{}, workFail("invalid_argument", "task_id must be 1..128 letters, digits, _ or -")
	}
	text := strings.TrimSpace(body.Text)
	if text == "" || len(body.Text) > workTurnTextMax {
		return reviewAnswerOutcome{}, workFail("invalid_argument",
			"text must be a person's words, at most 65536 characters")
	}
	if len(body.Author) > workTitleMax {
		return reviewAnswerOutcome{}, workFail("invalid_argument", "author too long")
	}
	if body.ChoiceTurnID != nil && (*body.ChoiceTurnID < 1 || *body.ChoiceTurnID > requestSafeInt) {
		return reviewAnswerOutcome{}, workFail("invalid_argument", "choice_turn_id must be a turn id")
	}
	db, err := s.handle(ctx)
	if err != nil {
		return reviewAnswerOutcome{}, err
	}
	var out reviewAnswerOutcome
	direct := false
	s.answers.beginStore(body.TaskID)
	defer s.answers.endStore(body.TaskID)
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		var storeErr error
		out.turn, out.replayed, storeErr = storeReviewAnswerAsTurn(
			ctx, tx, body.ID, body.TaskID, body.Text, body.Author, body.ChoiceTurnID, chat, now)
		if storeErr != nil {
			return storeErr
		}
		if chat != nil {
			task, err := loadWorkTask(ctx, tx, body.TaskID)
			if err != nil {
				return err
			}
			records, err := readChatAnswers(ctx, tx, body.TaskID, out.turn.ID, out.turn.ID)
			if err != nil {
				return err
			}
			out.status = task.Status
			if len(records) == 1 {
				out.chat = &records[0]
			}
		}
		if out.replayed {
			return nil
		}
		hold, err := directOf(ctx, tx, body.TaskID)
		if err != nil {
			return err
		}
		direct = hold != nil && hold.State == directStateHeld
		if direct {
			return insertDirectEvent(ctx, tx, body.TaskID, hold.Generation, out.turn.ID, "review_answer", body.ID)
		}
		return nil
	})
	if err != nil {
		return reviewAnswerOutcome{}, err
	}
	switch {
	case out.replayed:
		out.handoff = answerHandoffEarlier
	case direct:
		out.handoff = answerHandoffDirect
		select {
		case s.directChanged <- struct{}{}:
		default:
		}
	case !s.hasMonitorLane():
		out.handoff = answerHandoffThisLane
	case s.sendAnswerNotice(ctx, body.TaskID, out.turn.ID):
		out.handoff = answerHandoffMonitor
	default:
		out.handoff = answerHandoffRound
	}
	return out, nil
}

// serveWorkTasks answers one keyset page of work tasks, reusing the same
// listWorkTasks the session's own `db` MCP calls — one implementation, so a
// reader outside the session can never see a different task than the session
// does. Each record carries the agreed task columns plus the two facts a
// reader would otherwise need a call per task for: how many turns it has and
// what its latest turn is.
func (s *managerWorkDB) serveWorkTasks(w http.ResponseWriter, r *http.Request) {
	if !workViewPreamble(w, r, "the work task view") {
		return
	}
	query := r.URL.Query()
	limit, err := workViewLimit(query.Get("limit"))
	if err != nil {
		writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), managerWorkDBCallTimeout)
	defer cancel()
	result, err := s.workTasksView(ctx, workArgs{
		Limit:     limit,
		AfterID:   strings.TrimSpace(query.Get("after_id")),
		Status:    strings.TrimSpace(query.Get("status")),
		SessionID: strings.TrimSpace(query.Get("session_id")),
	})
	writeWorkView(w, s, "work task view", result, err)
}

// serveWorkTurns answers one keyset page of one task's turns, with every agreed
// field on each turn. open=true narrows it to the turns that still need the
// parent, which is what a reader showing "waiting on somebody" asks for.
func (s *managerWorkDB) serveWorkTurns(w http.ResponseWriter, r *http.Request) {
	if !workViewPreamble(w, r, "the work turn view") {
		return
	}
	query := r.URL.Query()
	limit, err := workViewLimit(query.Get("limit"))
	if err != nil {
		writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", err.Error())
		return
	}
	args := workArgs{TaskID: strings.TrimSpace(query.Get("task_id")), Limit: limit}
	if args.TaskID == "" {
		writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", "task_id is required")
		return
	}
	if raw := strings.TrimSpace(query.Get("after_turn_id")); raw != "" {
		after, convErr := strconv.ParseInt(raw, 10, 64)
		if convErr != nil || after < 0 {
			writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", "after_turn_id must be a nonnegative number")
			return
		}
		args.AfterTurnID = &after
	}
	if query.Has("before_turn_id") {
		// Naming both bounds is refused rather than resolved: the two pick
		// opposite ends of the record, and guessing which one a caller meant
		// would hand back a page it did not ask for.
		if args.AfterTurnID != nil {
			writeWorkViewError(w, http.StatusBadRequest, "invalid_argument",
				"after_turn_id and before_turn_id cannot be used together")
			return
		}
		before := int64(0)
		if raw := strings.TrimSpace(query.Get("before_turn_id")); raw != "" {
			parsed, convErr := strconv.ParseInt(raw, 10, 64)
			if convErr != nil || parsed < 0 {
				writeWorkViewError(w, http.StatusBadRequest, "invalid_argument",
					"before_turn_id must be a nonnegative number")
				return
			}
			before = parsed
		}
		args.BeforeTurnID = &before
	}
	if raw := strings.TrimSpace(query.Get("open")); raw != "" {
		open, convErr := strconv.ParseBool(raw)
		if convErr != nil {
			writeWorkViewError(w, http.StatusBadRequest, "invalid_argument", "open must be true or false")
			return
		}
		args.Open = &open
	}
	ctx, cancel := context.WithTimeout(r.Context(), managerWorkDBCallTimeout)
	defer cancel()
	result, err := s.workTurnsView(ctx, args)
	writeWorkView(w, s, "work turn view", result, err)
}

// workViewPreamble is the method and origin check both views share. The sidecar
// binds loopback, so in this deployment every request already comes from inside
// the pod; the check is here so that a future wider bind cannot quietly turn the
// slot's work records into something the pod network can read.
func workViewPreamble(w http.ResponseWriter, r *http.Request, what string) bool {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, what+" accepts GET", http.StatusMethodNotAllowed)
		return false
	}
	if !fromLoopback(r) {
		http.Error(w, what+" is only for this pod", http.StatusForbidden)
		return false
	}
	return true
}

// writeWorkView is the one answer path for both views, so a work error is
// classified the same way the ledger view classifies its own.
func writeWorkView(w http.ResponseWriter, s *managerWorkDB, what string, result any, err error) {
	if err != nil {
		var known workError
		if errors.As(err, &known) {
			status := http.StatusBadRequest
			switch known.Code {
			case "not_found":
				status = http.StatusNotFound
			case "schema_version", "conflict":
				status = http.StatusConflict
			}
			writeWorkViewError(w, status, known.Code, known.ErrorText)
			return
		}
		// A SQLite message can name the database file; the reader outside the
		// session gets the class only, and the detail stays in the log.
		s.logger.Info(what+" failed", "err", err)
		writeWorkViewError(w, http.StatusInternalServerError, "storage_error", "the work records could not be read")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		s.logger.Info(what+" could not be written", "err", err)
	}
}
