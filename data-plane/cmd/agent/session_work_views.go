// The work records as a reader outside the session gets them, and the one write
// that reader has: a person's review answer becomes the next turn of a task.
//
// Why a view of its own rather than the records as a tool returns them: the
// three hops from the app to this slot (control plane -> workload agent ->
// sidecar) carry no SQL and no tool call, so what they can show is exactly what
// this file projects. It is the agreed task and turn plus the two facts a reader
// would otherwise need a call per task for — how many turns a task has and what
// its latest turn is — and nothing of the parent's own bookkeeping: a claim
// token, an operation key and a dispatch state are what the parent handed to
// another system, and were never part of what a person reads.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// reviewAnswerReviewStatus is the status a stored request moves a task out
	// of, and reviewAnswerReceiptStatus the one it moves it into. Both are
	// members of workStatuses (session_work.go) — this path invents no status
	// and renames none; it only moves a task between two that already exist.
	reviewAnswerReviewStatus  = "review"
	reviewAnswerReceiptStatus = "planned"
)

// workOpenTurns is what a reader showing "somebody is waiting" asks for:
// waiting is a request nobody has picked up, running is one a parent took and
// has not finished. A task with no turns is the ordinary case, so the counts
// come back zero rather than absent.
type workOpenTurns struct {
	Waiting int `json:"waiting"`
	Running int `json:"running"`
}

func workOpenTurnsOf(ctx context.Context, tx *sql.Tx, taskID string) (workOpenTurns, error) {
	var open workOpenTurns
	// coalesce, because sum() over zero rows is NULL and a NULL into an int
	// fails the scan: without it the page 500s for exactly the tasks a reader is
	// most likely to be looking at.
	err := tx.QueryRowContext(ctx,
		`SELECT
		   coalesce(sum(CASE WHEN request IS NOT NULL AND ended_at IS NULL AND started_at IS NULL THEN 1 ELSE 0 END), 0),
		   coalesce(sum(CASE WHEN request IS NOT NULL AND ended_at IS NULL AND started_at IS NOT NULL THEN 1 ELSE 0 END), 0)
		 FROM sp_work_turns WHERE task_id=?`, taskID).Scan(&open.Waiting, &open.Running)
	return open, err
}

// storeReviewAnswerAsTurn is the write side of the read path: a person's answer
// to a task's open review becomes the next turn of that task. No turn is
// started, and the monitor finds the answer through the notice or its own round.
//
// A task is answered only while it is shown as `review`: that is the one state
// in which somebody asked the person something. Any other live status is
// refused with not_in_review, and a finished one with task_closed. The same
// transaction moves the answered task to `planned` — shown, not stored, because
// the two differ for a row an older image wrote, and the eligibility is judged
// before this store adds a turn of its own.
//
// Idempotency is the caller's own id: the same id with the same words answers
// with the turn already appended, and the same id with different words is a
// conflict rather than a second turn. The replay answers from the turn that is
// already there and never reaches the checks or the status move below — a
// retry of an answer the app never saw cannot be refused because the task it
// moved has moved on, and cannot pull a task the parent has since taken back
// into the queue.
//
// choiceTurn, when given, is the turn whose choices the person picked from. The
// rule is the reader's own — only the choices the open review offers are current —
// so a screen left open while the task moved on is refused rather than acted
// on, and the words the person typed are theirs to keep.
func storeReviewAnswerAsTurn(
	ctx context.Context, tx *sql.Tx, id, taskID, text, author string, choiceTurn *int64, chat *chatAnswer, now time.Time,
) (workTurnView, bool, error) {
	turnID, mapped, err := turnOfOriginSource(ctx, tx, workTurnOriginReviewAnswer, id)
	if err != nil {
		return workTurnView{}, false, err
	}
	if !mapped {
		// A retry of an id the route stored before the rename is still that
		// store's retry, not a second answer.
		turnID, mapped, err = turnOfOriginSource(ctx, tx, workTurnOriginLegacyAppRequest, id)
		if err != nil {
			return workTurnView{}, false, err
		}
	}
	if mapped {
		turn, loadErr := loadWorkTurn(ctx, tx, taskID, turnID)
		if loadErr != nil {
			return workTurnView{}, false, workFail("conflict", "request id already used on another task")
		}
		if turn.Request == nil || *turn.Request != text {
			return workTurnView{}, false, workFail("conflict", "request id already used with different content")
		}
		view, viewErr := workTurnViewOf(ctx, tx, turn)
		return view, true, viewErr
	}
	task, err := loadWorkTask(ctx, tx, taskID)
	if err != nil {
		var known workError
		if errors.As(err, &known) && known.Code == "not_found" {
			var retired int
			if countErr := tx.QueryRowContext(ctx,
				"SELECT count(*) FROM sp_work_retired WHERE id=?", taskID).Scan(&retired); countErr != nil {
				return workTurnView{}, false, countErr
			}
			if retired != 0 {
				return workTurnView{}, false, workFail("conflict", "that task was deleted")
			}
		}
		return workTurnView{}, false, err
	}
	// A finished task takes no more requests (AC-N7). Its last state is what the
	// person was told, and nothing moves off it — a request stored here would be
	// a turn nobody acts on. A retry of a request stored before the task ended
	// was answered above, from its own turn.
	shownNow, err := workStatusAsShown(ctx, tx, task)
	if err != nil {
		return workTurnView{}, false, err
	}
	if isTerminalWorkStatus(shownNow) {
		return workTurnView{}, false, workFail("task_closed", "this task is "+shownNow+
			" and takes no more review answers — a correction or a follow-up is new work; ask the manager in chat to start it")
	}
	// Judged here, before a turn of this store's own exists: whether the task
	// is waiting on the person is a fact about the task they were looking at,
	// and the insert below changes that task's latest turn. A task that is not
	// in review asked nobody anything, so there is nothing to answer
	// (2026-12-12): words for a planned or running task go to the manager in
	// chat, where the parent can act on them, rather than onto a turn the
	// monitor would have to guess the meaning of.
	if shownNow != reviewAnswerReviewStatus {
		// A pick names the review it answered, and choices are offered only in
		// review, so a pick here is from a screen the task has moved past. It
		// gets the stale class so the app keeps what the person typed and
		// re-reads, rather than telling them the task takes no answers.
		if choiceTurn != nil {
			return workTurnView{}, false, workFail("stale_choice",
				"that choice is no longer offered — the task is "+shownNow+" now; read it again")
		}
		return workTurnView{}, false, workFail("not_in_review", "this task is "+shownNow+
			" and is not waiting on a review answer — to add to it, tell the manager in chat")
	}
	var picked *workChoice
	var pickedIndex int
	if choiceTurn != nil {
		index, offered, pickErr := checkReviewAnswerChoiceTurn(ctx, tx, task, *choiceTurn, text)
		if pickErr != nil {
			return workTurnView{}, false, pickErr
		}
		pickedIndex, picked = index, &offered
	}
	var said *chatAnswerRecord
	if chat != nil {
		var offered *workChoice
		if said, offered, err = resolveChatAnswer(ctx, tx, task, chat); err != nil {
			return workTurnView{}, false, err
		}
		if said.Decided {
			choiceTurn, pickedIndex, picked = &said.ReviewTurnID, *said.Choice-1, offered
		}
	}
	// Move under the receipt CAS before inserting. The SQLite turn fence has
	// no request-text exception. A failed insert, origin or decision rolls
	// back this move in the same transaction.
	if err = receiveReviewAnswerOnReviewTask(ctx, tx, task, now); err != nil {
		return workTurnView{}, false, err
	}
	request := text
	turn, err := insertWorkTurn(ctx, tx, taskID, &workTurnInput{Request: &request}, now)
	if err != nil {
		return workTurnView{}, false, err
	}
	// Where the turn came from is its own record: it is what keeps a retried
	// store from becoming a second turn, and what tells a reader this exchange
	// was written through the app rather than by the session. The sentence a
	// person picked travels as the turn's own request — there is no choice id on
	// a turn, because which turn a pick answers is what decides whether it is
	// still current.
	if err = recordTurnOrigin(ctx, tx, turn.ID, workTurnOriginReviewAnswer, id, author); err != nil {
		return workTurnView{}, false, err
	}
	if said != nil {
		if err = insertChatAnswer(ctx, tx, taskID, turn.ID, said); err != nil {
			return workTurnView{}, false, err
		}
	}
	// The decision, recorded in the transaction that stores the request. It is
	// written only for a pick with a declared action: free text is the person's
	// own words and decides nothing on its own, and a choice offered without an
	// action is a sentence to send rather than a decision. Both of those leave
	// no row here, which is what makes a terminal call refuse them.
	if picked != nil && picked.Action != "" {
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO sp_work_review_answer_decision
			 (turn_id,choice_turn_id,choice_index,action,target,recorded_at)
			 VALUES (?,?,?,?,?,?)`,
			turn.ID, *choiceTurn, pickedIndex, picked.Action,
			openReviewTarget(ctx, tx, taskID), workNow(now)); err != nil {
			return workTurnView{}, false, err
		}
	}
	if err = touchWorkTask(ctx, tx, taskID, now); err != nil {
		return workTurnView{}, false, err
	}
	// The turn set changed, so the turn lane's counter moves even though the
	// writer is a person's request rather than a parent. A parent holding the
	// value it read before this arrived has to read again — otherwise it would
	// write the next turn without having seen this one.
	if _, _, err = workGuards(ctx, tx, taskID); err != nil {
		return workTurnView{}, false, err
	}
	if _, err = tx.ExecContext(ctx,
		"UPDATE sp_work_task_guard SET turn_version=turn_version+1 WHERE task_id=?", taskID); err != nil {
		return workTurnView{}, false, err
	}
	view, err := workTurnViewOf(ctx, tx, turn)
	return view, false, err
}

// receiveReviewAnswerOnReviewTask writes the receipt its caller already decided on:
// a task that was waiting on a person leaves review for `planned` — "received,
// nobody has picked it up yet". Whether it applies is storeReviewAnswerAsTurn's
// question; this is only the write. The contract is docs/manager-work-system-contract.md,
// "The one write, and the receipt it records"; what is here is why it is in
// this transaction and what it leaves alone.
//
// The compare-and-swap is on the **stored** word and the version this
// transaction read, even when what it was shown as came from evidence: on disk
// is the only place another writer can have moved it.
//
// Why here rather than in the app: the request and the status are one fact. A
// second call from the app could store the request and then fail to move the
// task, and an app moving its own copy optimistically would be guessing about a
// row only this slot owns — a late answer to that guess could paint `review`
// back over a task the monitor had already taken. In one transaction neither is
// possible.
//
// It touches nothing else: not the open question and the choices offered beside
// it, not the task's description or completion criteria, not the parent's own
// bookkeeping, and no other status. Somebody sending a sentence settles no
// decision, so the account of what was asked has to survive into the monitor's
// own handling of the answer, and `running` stays the monitor's to write on a
// real hand-off.
//
// It also wakes nothing. Delivering "a request arrived" to the monitor's
// existing lane is a separate concern that consumes this commit, and it has to
// act on the stored turn rather than re-test for `review`: by then the status is
// `planned`, and a second test would drop exactly the request it was told of.
//
// The version moves with the status because a status is a new state of the task
// rather than an event on it — which is why touchWorkTask above leaves the
// version alone for the turn itself. A monitor holding what it read before the
// request landed is told to read again instead of writing over the receipt.
func receiveReviewAnswerOnReviewTask(ctx context.Context, tx *sql.Tx, task workTask, now time.Time) error {
	// The status this transaction read is in the WHERE clause beside the
	// version, and the row count is checked rather than assumed — the same
	// single-winner swap a task write is, so a move that matched nothing is
	// reported as a lost race instead of passing for a move.
	result, err := tx.ExecContext(ctx,
		"UPDATE sp_work_tasks SET status=?,version=?,updated_at=? WHERE id=? AND version=? AND status=?",
		reviewAnswerReceiptStatus, task.Version+1, workNow(now), task.ID, task.Version, task.Status)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return workFail("conflict", "this task moved while the review answer was being stored — read it again and send the answer once")
	}
	return nil
}

// workStatusAsShown answers the status this task is shown as, by asking the
// read path rather than by reading the byte or restating anybody's rules.
//
// readWorkTask is the answer the `db` tool, the sidecar views and the control
// plane all serve, so its `status` is the word a person is looking at — which
// is the only word a receipt may be decided on. Reusing it means this path
// cannot drift from the screen, and it means the fold of a status word this
// image does not write is read wherever that fold lives, with no copy of its
// classification here.
//
// It is read as the JSON the answer is served as, on purpose: which struct
// carries the status is the status domain's business — a tree that resolves an
// older word answers with a richer record than one that does not — and naming
// either of them here would tie this file to one of the two.
func workStatusAsShown(ctx context.Context, tx *sql.Tx, task workTask) (string, error) {
	answered, err := readWorkTask(ctx, tx, task.ID)
	if err != nil {
		return "", err
	}
	record, ok := answered.(map[string]any)
	if !ok {
		return "", errors.New("the work task read answered a shape this path cannot read")
	}
	encoded, err := json.Marshal(record["task"])
	if err != nil {
		return "", err
	}
	var shown struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(encoded, &shown); err != nil {
		return "", err
	}
	if shown.Status == "" {
		return "", errors.New("the work task read answered no status")
	}
	return shown.Status, nil
}

// checkReviewAnswerChoiceTurn refuses a pick from a screen the task has moved past.
func checkReviewAnswerChoiceTurn(
	ctx context.Context, tx *sql.Tx, task workTask, choiceTurn int64, text string,
) (int, workChoice, error) {
	shown, err := resolveWorkTaskAnswer(ctx, tx, task)
	if err != nil {
		return 0, workChoice{}, err
	}
	_, current, err := workDecisionTail(ctx, tx, shown)
	if err != nil {
		return 0, workChoice{}, err
	}
	turn := current
	if turn == nil || turn.ID != choiceTurn || len(turn.Choices) == 0 {
		return 0, workChoice{}, workFail("stale_choice", staleChoiceMessage)
	}
	// Which of the offered sentences this is. A pick says "I took one of the
	// things you put in front of me", so it has to *be* one of them — and the
	// index is what the decision is recorded against, rather than the text,
	// because two choices may legitimately read the same while meaning
	// different things.
	for index, offered := range turn.Choices {
		if offered.RequestText == text {
			return index, offered, nil
		}
	}
	return 0, workChoice{}, workFail("stale_choice",
		"this does not match any sentence turn "+fmt.Sprint(choiceTurn)+" offered, so it is not a "+
			"pick from it — send it as free text (omit choice_turn_id) and it is stored as the "+
			"person's own words, or read the turn again for the choices that are current")
}

// workTaskView is one work task as a reader outside the session gets it: the
// agreed columns, and the two facts a reader would otherwise need a call per
// task for. Migrated says this task came from the ledger, which is how a reader
// knows the ledger still holds history and parent bookkeeping about it — a task
// created after the cutover has neither and is not shown as if it did.
type workTaskView struct {
	Task       workTaskAnswer `json:"task"`
	TurnsTotal int64          `json:"turns_total"`
	LatestTurn *workTurnView  `json:"latest_turn,omitempty"`
	Migrated   bool           `json:"migrated,omitempty"`
}

// workTurnView is one turn with where it came from. Origin is empty for a turn
// the session wrote itself, "user_request" for one migrated from a ledger
// request, "review_answer" for a person's answer to an open review, and
// "app_request" for one the same route stored before it took only review
// answers (workTurnOriginLegacyAppRequest). It carries no claim token, operation key or dispatch
// state: what the parent handed to another system is its own bookkeeping and
// has never been part of what a person reads.
type workTurnView struct {
	workTurn
	Origin string `json:"origin,omitempty"`
}

func projectUnknownWorkStatus(answer workTaskAnswer) workTaskAnswer {
	if !isWorkStatus(answer.Status) {
		answer.StoredStatus = answer.Status
		answer.Status = "unknown"
		answer.StatusBasis = "unrecognized stored status"
	}
	return answer
}

func unknownWorkCandidates() (string, []any) {
	args := []any{}
	for _, s := range workStatuses {
		if s != "unknown" {
			args = append(args, s)
		}
	}
	return "status NOT IN (" + strings.TrimSuffix(strings.Repeat("?,", len(args)), ",") + ")", args
}

// workTasksView answers one page of this slot's work tasks. It refuses rather
// than answers while the migration holds the database: a page read mid-copy
// could show a task whose turns have not arrived yet.
func (s *managerWorkDB) workTasksView(ctx context.Context, a workArgs) (any, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	var page map[string]any
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		listed, listErr := listWorkTasks(ctx, tx, a)
		if listErr != nil {
			return listErr
		}
		decoded := listed.(map[string]any)
		tasks := decoded["tasks"].([]workTaskAnswer)
		views := make([]workTaskView, 0, len(tasks))
		for _, task := range tasks {
			view, viewErr := workTaskViewOf(ctx, tx, task)
			if viewErr != nil {
				return viewErr
			}
			views = append(views, view)
		}
		page = map[string]any{"tasks": views, "next_cursor": decoded["next_cursor"]}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}

func workTaskViewOf(ctx context.Context, tx *sql.Tx, task workTaskAnswer) (workTaskView, error) {
	total, latest, err := workDecisionTail(ctx, tx, task)
	if err != nil {
		return workTaskView{}, err
	}
	view := workTaskView{Task: task, TurnsTotal: total}
	if latest != nil {
		turnView, turnErr := workTurnViewOf(ctx, tx, *latest)
		if turnErr != nil {
			return workTaskView{}, turnErr
		}
		view.LatestTurn = &turnView
	}
	// Migrated says a migration created this task, which is what tells a reader
	// the ledger also holds history about it. It is not "this task has
	// bookkeeping": a parent records an approval scope on tasks created here,
	// and answering those as migrated sent a reader to a ledger history that
	// does not exist.
	migrated, err := taskCameFromLedger(ctx, tx, task.ID)
	if err != nil {
		return workTaskView{}, err
	}
	view.Migrated = migrated
	return view, nil
}

// workTurnsView answers one page of one task's turns. The task has to exist:
// an empty page for a task this slot does not have reads as "no turns yet",
// which is a different thing and would hide a caller's wrong id.
func (s *managerWorkDB) workTurnsView(ctx context.Context, a workArgs) (any, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	var page map[string]any
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		task, taskErr := loadWorkTask(ctx, tx, a.TaskID)
		if taskErr != nil {
			return taskErr
		}
		listed, listErr := listWorkTurns(ctx, tx, a)
		if listErr != nil {
			return listErr
		}
		decoded := listed.(map[string]any)
		turns := decoded["turns"].([]workTurn)
		views := make([]workTurnView, 0, len(turns))
		for _, turn := range turns {
			view, viewErr := workTurnViewOf(ctx, tx, turn)
			if viewErr != nil {
				return viewErr
			}
			views = append(views, view)
		}
		// The task travels with its turns: a reader showing one task needs its
		// description and completion criteria beside the exchanges, and a second
		// call for them could land on a different version than these turns were
		// read against.
		// The task travels resolved, the same way it does on the task page: a
		// reader showing one task's exchanges must not see a different status
		// than the list it came from.
		answer, answerErr := resolveWorkTaskAnswer(ctx, tx, task)
		if answerErr != nil {
			return answerErr
		}
		page = map[string]any{
			"task_id": task.ID, "task_version": task.Version, "task": answer, "turns": views,
		}
		if next, ok := decoded["next_cursor"]; ok {
			page["next_cursor"] = next
		}
		// The direction travels with the page for the same reason the cursor
		// does: it says which end this page came from, so a reader cannot take
		// an oldest-first page for the newest-first one it asked for.
		if order, ok := decoded["order"]; ok {
			page["order"] = order
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}

func workTurnViewOf(ctx context.Context, tx *sql.Tx, turn workTurn) (workTurnView, error) {
	view := workTurnView{workTurn: turn}
	origin, found, err := turnOriginOf(ctx, tx, turn.ID)
	if err != nil {
		return workTurnView{}, err
	}
	if !found {
		return view, nil
	}
	// A turn exported for a rollback and then imported again is a turn this
	// session wrote, which is what the empty origin says. Naming the export in
	// the read view would tell a person their exchange came from somewhere else.
	if origin.origin == workTurnOriginExported {
		return view, nil
	}
	view.Origin = origin.origin
	return view, nil
}
