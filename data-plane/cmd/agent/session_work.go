// The work records of a chat slot: the tasks a person has, and the turns that
// carried each one. This is the schema the repository owner agreed on — a task
// row and a turn row, nothing else — and it is the only place work lives now.
//
// Nothing is smuggled into the two agreed entities: a reader of sp_work_tasks
// sees the agreed columns only. What a task and a turn deliberately do not
// carry — the parent's own bookkeeping, a turn's claim
// token and the outside action it recorded — sits in records of its own beside
// them, each named for what it is: sp_work_task_book
// (session_work_parent.go), sp_work_turn_claim and sp_work_turn_admin. sp_work_task_title_original is
// there for the same
// reason: the title a task had before a one-off took a management prefix off
// it is a record of that cleanup, not a second title column
// (session_work_cancel.go).
//
// The ledger these records came from is gone, and so is everything that moved
// it: the migration, the rollback export, the retirement, the snapshot tools
// and the state report they were read through (AC-N10). sp_work_meta carries
// one thing now — this namespace's version — because a slot has no transition
// to be in the middle of, and a "state" nothing can change is not a fact a
// caller should be able to branch on.
//
// What replaces that report is not another tool but the gate every work call
// already passes through: migrateWork decides whether this image can serve this
// database at all, and refuses it by name if it cannot. A caller learns where it
// stands from whether its own call is answered, which cannot drift from the
// truth the way a separate report can.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// workSchemaLive is what a slot keeps: the agreed records, the write replies,
// reclaim claims and retired ids, the internal management counters and claim tokens, the parent's
// own bookkeeping, and where a record came from. The tables a transition used to
// need are not here and must never be re-added — a CREATE TABLE IF NOT EXISTS
// over a database that is past the move would resurrect them as empty ones,
// which reads as "the transition is still here" to anything that checks.
const workSchemaLive = workRoundDDL + `CREATE TABLE IF NOT EXISTS sp_work_meta (version INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_tasks (
	id TEXT PRIMARY KEY,
	session_id TEXT,
	title TEXT NOT NULL,
	description TEXT,
	completion_criteria TEXT,
	status TEXT NOT NULL,
	version INTEGER NOT NULL,
	created_at TEXT,
	updated_at TEXT
);
CREATE TABLE IF NOT EXISTS sp_work_turns (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id TEXT NOT NULL REFERENCES sp_work_tasks(id),
	session_seq INTEGER,
	request TEXT,
	instruction TEXT,
	response TEXT,
	explanation TEXT,
	question TEXT,
	choices TEXT NOT NULL DEFAULT '[]',
	artifacts TEXT NOT NULL DEFAULT '[]',
	requested_at TEXT NOT NULL,
	started_at TEXT,
	ended_at TEXT
);
CREATE INDEX IF NOT EXISTS sp_work_turns_task ON sp_work_turns (task_id, id);
CREATE TABLE IF NOT EXISTS sp_work_write_replies (id TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, response TEXT NOT NULL);
` + workReclaimClaimDDL + `CREATE TABLE IF NOT EXISTS sp_work_retired (id TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS sp_work_turn_admin (
	turn_id INTEGER PRIMARY KEY,
	operation_key TEXT NOT NULL,
	operation_target TEXT NOT NULL,
	dispatch_state TEXT NOT NULL,
	dispatched_at TEXT NOT NULL,
	ticket TEXT,
	worker_ended_at TEXT,
	turn_key TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_admin_ticket ON sp_work_turn_admin (operation_target, ticket) WHERE ticket IS NOT NULL;
CREATE TABLE IF NOT EXISTS sp_work_turn_claim (
	turn_id INTEGER PRIMARY KEY,
	claim_token TEXT NOT NULL,
	claimed_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_task_guard (
	task_id TEXT PRIMARY KEY,
	turn_version INTEGER NOT NULL,
	book_version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_task_origin (task_id TEXT PRIMARY KEY, origin TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_task_title_original (
	task_id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	recorded_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_review_answer_decision (
	turn_id INTEGER PRIMARY KEY,
	choice_turn_id INTEGER NOT NULL,
	choice_index INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT,
	recorded_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_turn_origin (
	turn_id INTEGER PRIMARY KEY,
	origin TEXT NOT NULL,
	source_id TEXT NOT NULL,
	author TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_origin_source ON sp_work_turn_origin (origin, source_id);
` + workCompletionVerdictDDL + workReviewDecisionDDL + workReviewSubjectDDL + workReviewReturnDDL + workTaskRestrictionDDL + workPreservedRecordDDL + workPreservedObservationDDL + workPreservedObligationDDL + workSessionHoldDDL + workSessionCleanupDDL + workDirectDDL + directEventDDL + workChatAnswerDDL

// The records that existed only to manage the move onto the work records, and
// that this image removes once a slot is past it: the step logs of the
// migration and the retirement, and the verbatim copies the migration kept
// beside each moved row. None of them is anyone's work — they are a history of
// a transition, read by tools this image no longer has.
//
// They are dropped on the one-time step to workSchemaVersionFinal, which is
// only taken on a database whose records already *are* the work records. A
// database still holding the ledger never reaches that step, so this list never
// drops a row that is the only copy of something. A database already past that
// step is cleared of any of them on open as well (dropWorkTransitionLeftovers),
// which is what lets the readers assume they are gone.
var workTransitionTables = []string{
	"sp_work_migration", "sp_work_retirement",
	"sp_work_task_legacy", "sp_work_turn_legacy",
}

// The ledger itself, which an image with the retirement door dropped once its
// rows had been adopted. This image has no door, so it never drops these: their
// presence is what tells the schema gate that this slot's records were never
// moved, and dropping them would destroy the only copy.
var workLedgerTables = []string{
	"sp_ledger_task_choices", "sp_ledger_task_events", "sp_ledger_user_requests",
	"sp_ledger_requests", "sp_ledger_retired", "sp_ledger_tasks", "sp_ledger_meta",
}

const (
	// workSchemaVersion is the version a slot carries while it still has a
	// ledger behind it, and the lowest version this image reads. A database
	// written by a version this image does not know is refused rather than read
	// with the columns of this one.
	workSchemaVersion = 1
	// workSchemaVersionRetired is the version a slot carries once the ledger and
	// the move's leftovers are gone. A database at this version is one an image
	// that only knows version 1 must **not** serve: that image would recreate
	// the ledger tables it expects and serve an empty ledger as if the records
	// were lost. Writing the version makes it fail closed on the first call
	// (schema_version) instead. That is the one-way door retirement is: checked,
	// not assumed.
	workSchemaVersionRetired = 2
	// workSchemaVersionFinal is the version this image writes and reads: the
	// work records with no transition bookkeeping left beside them. The step up
	// from workSchemaVersionRetired drops the records only the move's own tools
	// read (workTransitionTables), and is taken once, on open.
	//
	// The bump is what keeps the removal honest in both directions. An image
	// that still has the retirement tools refuses a database at this version
	// rather than reporting a step log that is gone, and this image refuses
	// anything above it.
	//
	// It is also what the `state` column used to be read for. A version says
	// which shape this database is in, which is a fact about the file; a state
	// said where a move had got to, and no move can run here. So the column goes
	// with the rest of the transition's bookkeeping and the version is the whole
	// answer.
	workSchemaVersionFinal = 3
	// workSchemaVersionStatusFence and workSchemaVersionEnforced are the
	// versions an earlier image wrote: the work records with the transition
	// fence beside them (AC-N15, retired). That image's step up from
	// workSchemaVersionFinal added the intent table and the two triggers.
	//
	// That bump was the compatibility story, not an afterthought. The triggers
	// refuse a status change with no recorded event — which is every status
	// change an image without this file makes. Left at version 3 such an image
	// would keep writing and start failing on a constraint it has never heard
	// of, reporting a SQLite abort to a person who asked to move a task. With
	// the bump it fails on the schema gate instead, on the first call, with the
	// sentence the gate already has: serve this slot with the image that knows
	// this shape. Fail closed, early, and for a reason a reader can act on.
	workSchemaVersionStatusFence = 4
	workSchemaVersionEnforced    = 5
	// workSchemaVersionUnfenced is the version this image writes and reads: the
	// work records with the transition fence taken away again. The step up from
	// any of 3, 4 or 5 drops the intent table and its two triggers
	// (workTransitionFenceDrops) and is taken once, on open, in the caller's
	// transaction.
	//
	// The bump is the same compatibility story told the other way round. An
	// image that still has the fence would recreate the triggers on its next
	// open and then refuse every status move this image makes without an
	// intent row. At version 6 it fails on the schema gate instead, on the
	// first call, rather than half-way through somebody's write.
	workSchemaVersionUnfenced = 6
	// workSchemaVersionReviewAnswer is the version this image writes and reads:
	// the unfenced records with the person's write named for what it is, a
	// review answer (2026-12-12). The step up renames the two records beside
	// that write (sp_work_request_decision, sp_work_request_wake) and rebuilds
	// the two review triggers whose bodies name the origins, in the caller's
	// transaction.
	//
	// The bump is the same fail-closed story as the fence's: an image that
	// knows version 6 would look for tables that are no longer there and miss
	// every answer stored under the new origin, so it is refused by the schema
	// gate on its first call instead. Rolling back past this version means
	// serving the slot with an image that knows it, not an older one.
	workSchemaVersionReviewAnswer = 7
	// workSchemaVersionCollected is the version this image writes and reads:
	// the platform writes a collected result on the turn itself, and the
	// separate record of what it had observed is gone (2026-12-12). The step up
	// adds the worker's receipt to the dispatch record, carries what the
	// observed rows held onto the turns and the dispatch records, keeps each
	// task's latest completion check, and drops the observation tables and
	// the trigger that copied criteria into them (collapseWorkObservation).
	//
	// The bump is fail-closed again: an image that knows version 7 expects the
	// observed rows on every result it reads and would refuse every collected
	// turn, so it is stopped at the schema gate on its first call instead.
	workSchemaVersionCollected = 8
	// workSchemaVersionVerdict is the version this image writes and reads: the
	// monitor's completion verdict, kept under its name and required by every
	// write into completed (2026-12-12). The step up from 8 renames the table
	// that held it (upgradeToVerdict); older slots land here from
	// upgradeToCollected, which already writes the renamed table.
	//
	// The bump is fail-closed again: an image that knows version 8 would look
	// for the old table and complete tasks with no verdict, so it is stopped at
	// the schema gate on its first call instead.
	workSchemaVersionVerdict = 9
	// workSchemaVersionWriteReplies is the version this image writes and reads:
	// manager work DB write idempotency keeps its first answers under that name
	// (sp_work_write_replies), and the monitor's pod reclaim claims, which shared
	// the old table under a monitor-pod/ key, move to sp_work_reclaim_claims
	// (2026-12-13). The step up from any of 2 to 9 is splitWorkReceipts, ahead
	// of workSchemaLive so that statement does not create empty tables beside
	// the old one.
	//
	// The bump is fail-closed again: an image that knows version 9 would recreate
	// an empty sp_work_receipts and replay nothing, so it is stopped at the
	// schema gate on its first call instead.
	workSchemaVersionWriteReplies = 10
	// workSchemaVersionAnswerNotice is the version this image writes and reads:
	// the row that tells the monitor lane a review answer has arrived is kept
	// under the name of what it is, a review answer notice
	// (sp_work_review_answer_notice), where it used to be called a wake
	// (2026-12-13). The step up from any of 7 to 10 is renameAnswerNotices,
	// ahead of workSchemaLive so that statement does not create an empty table
	// beside the old one; older slots rename sp_work_request_wake straight onto
	// the new name (workReviewAnswerRenames).
	//
	// The bump is fail-closed again: an image that knows version 10 would
	// recreate an empty sp_work_review_answer_wake and tell the monitor about
	// nothing, so it is stopped at the schema gate on its first call instead.
	//
	// The same day the notice stopped being recorded at all, and the table went
	// without another bump (workAnswerNoticeDrops). The version still marks the
	// step from 10, which is all that is left of the rename.
	workSchemaVersionAnswerNotice = 11
	// workSchemaVersionReviewSubject is the version this image writes and reads:
	// a review decision and the settlement that closed it are each their own
	// relation (sp_work_review_subject, sp_work_task_settlement) instead of two
	// free keys inside the parent's generic bookkeeping. The step up from 11
	// carries whatever those keys hold on this slot — an open decision and the
	// settlements before it — so a question somebody is waiting on stays
	// visible to the status writers across the upgrade.
	//
	// The bump is fail-closed again: an image that knows version 11 would read
	// the carried decision from a key that no longer holds it and let a task be
	// written straight past an open question, so it is stopped at the schema
	// gate on its first call instead.
	workSchemaVersionReviewSubject = 12
	// workSchemaVersionNoMonitorRow is the version this image writes and reads:
	// the monitor keeps no row about its own loop (2026-12-17). The row was a
	// title, a state and a free note, and the note is where the monitor had
	// been writing settings of its own making and then obeying them — one of
	// them stopped it restoring the sessions its work was waiting on. What the
	// monitor needs is already recorded where it is a fact: the schedule is the
	// scheduler's, and the work is the tasks and their turns. The step up drops
	// the table (workMonitorRowDrop) and carries nothing over.
	//
	// The bump is fail-closed again: an image that knows version 12 would
	// recreate the table empty and hand the monitor a loop that looks as if it
	// had never been registered, so it is stopped at the schema gate on its
	// first call instead.
	workSchemaVersionNoMonitorRow = 13
)

// workMonitorRowDrop removes the monitor's own row. The rows are its notes
// about itself and never a person's work, so nothing is moved out of them.
const workMonitorRowDrop = "DROP TABLE IF EXISTS sp_work_monitor"

// workReclaimKeyPrefix is how a reclaim claim was keyed while it shared the
// old table with the write replies. A request_id never has a slash (workID),
// so the two key spaces never met.
const workReclaimKeyPrefix = "monitor-pod/"

// workObservationDrops removes what the observed-turn arrangement kept beside
// the turns once collapseWorkObservation has carried over what is still a
// fact. Children go before the parents their foreign keys name.
var workObservationDrops = []string{
	"DROP TRIGGER IF EXISTS sp_work_capture_result_criteria",
	"DROP TABLE IF EXISTS sp_work_check_source",
	"DROP TABLE IF EXISTS sp_work_result_check",
	"DROP TABLE IF EXISTS sp_work_result_offer",
	"DROP TABLE IF EXISTS sp_work_decided_basis",
	"DROP TABLE IF EXISTS sp_work_decided_result",
	"DROP TABLE IF EXISTS sp_work_completed_result",
	"DROP TABLE IF EXISTS sp_work_observed_turn",
}

// workReviewAnswerRenames are the records beside the review answer route, under
// the names images before workSchemaVersionReviewAnswer gave them.
var workReviewAnswerRenames = [][2]string{
	{"sp_work_request_decision", "sp_work_review_answer_decision"},
}

// workAnswerNoticeDrops removes the durable record of review answer notices,
// under every name it has had (2026-12-13). A notice is now one hop that is not
// recorded (session_work_answer_notice.go), and its rows were a queue of hops a
// standing round covers anyway, so nothing is carried over. No version bump: an
// image that knows version 11 recreates the table empty and serves on.
var workAnswerNoticeDrops = []string{
	"DROP TABLE IF EXISTS sp_work_request_wake",
	"DROP TABLE IF EXISTS sp_work_review_answer_wake",
	"DROP TABLE IF EXISTS sp_work_review_answer_notice",
}

// workTransitionFenceDrops removes what AC-N15 added to a slot: the two
// triggers that aborted a status change with no recorded event, and the intent
// table they read. The intent rows go with it — they were a record of moves
// checked by a rule that no longer exists, and nothing reads them.
var workTransitionFenceDrops = []string{
	"DROP TRIGGER IF EXISTS sp_work_tasks_insert_is_planned",
	"DROP TRIGGER IF EXISTS sp_work_tasks_status_needs_an_event",
	"DROP TABLE IF EXISTS sp_work_transition_intent",
}

const (
	// workTitleMax and the bounds below exist for the reason the ledger's do: a
	// slot's storage budget is shared with the session's own archive, so one
	// task cannot be an attachment.
	workTitleMax    = 512
	workTextMax     = 8192
	workTurnTextMax = 65536
	// workChoiceMax bounds one turn's offered choices. A person picks from a
	// short list or writes their own.
	workChoiceMax       = 6
	workChoiceLabelMax  = 80
	workChoiceTextMax   = 1000
	workArtifactMax     = 20
	workArtifactTextMax = 1024
	// workListLimitDefault/Max page tasks and turns the way the ledger pages.
	workListLimitDefault = 20
	workListLimitMax     = 100
	// workLegacySessionMax/BytesMax bound the parent's own bookkeeping beside a
	// task for the same reason the task's text is bounded.
	workLegacySessionMax = 64
	workLegacyBytesMax   = 64 << 10
	// workSnapshotNameTries bounds the search for a free snapshot name within
	// one second before the caller is asked to retry.
	workSnapshotNameTries = 50
)

// workStatuses is the task status domain. Two changes met here and neither is
// folded into the other, because they are about different words (AC-N13 for
// `review`, AC-N12 for `cancelled`).
//
// `review` is where a task sits when a person has to settle something. The
// older `blocked` said nothing `review` did not; it was folded into it and then
// retired (session_work_review.go), so it is refused on input like any word
// outside this list. No status is added in its place — a second name for one
// fact is what that removes.
//
// `cancelled` is a task that was called off and will not be finished. It *is*
// added, and that is additive rather than a rename for the same reason: every
// status a slot already holds still reads as itself. It is its own status rather
// than a flavour of completed because the two answer different questions —
// completed says the completion criteria were met, and a reader that cannot tell
// them apart counts abandoned work as delivered. Before it existed a parent had
// to write completed and say "cancelled" somewhere a person could see (in the
// title, and in its own bookkeeping), so the fact was recorded twice and in
// neither place the status filter reads.
var workStatuses = []string{workStatusPlanned, workStatusRunning, workStatusReview,
	workStatusCompleted, "cancelled", "unknown"}

// workTerminalStatuses are the statuses a task is finished at, whether or not
// its criteria were met. Named once so a reader that groups "done" one way
// cannot drift from one that groups it another.
//
// Kept verbatim from this branch through the merge: the backfill decides what it
// may touch from this list, so rewording it would quietly change which rows a
// one-off over existing work is allowed to write.
var workTerminalStatuses = []string{"completed", "cancelled"}

func isTerminalWorkStatus(s string) bool {
	for _, candidate := range workTerminalStatuses {
		if candidate == s {
			return true
		}
	}
	return false
}

func isWorkStatus(s string) bool {
	for _, candidate := range workStatuses {
		if candidate == s {
			return true
		}
	}
	return false
}

// workTask is one task: who has it, what it is, how it will be known to be
// done, where it stands, and the version a writer has to hold to change it.
//
// A nil SessionID is "not assigned to a session"; nil CreatedAt/UpdatedAt is
// "not recorded", which is what a row migrated from a ledger that never kept
// task timestamps honestly says. Nothing else is nullable, and no field is
// added here — the parent's own bookkeeping lives in sp_work_task_book.
type workTask struct {
	ID                 string  `json:"id"`
	SessionID          *string `json:"session_id"`
	Title              string  `json:"title"`
	Description        *string `json:"description"`
	CompletionCriteria *string `json:"completion_criteria"`
	Status             string  `json:"status"`
	Version            int64   `json:"version"`
	CreatedAt          *string `json:"created_at"`
	UpdatedAt          *string `json:"updated_at"`
}

// workChoice is one sentence the parent offers for the next request. There is no
// id: the app sends the chosen request_text back as the next turn's request, and
// which turn it answers is what decides whether the pick is still current
// (session_work_turns.go).
type workChoice struct {
	Label       string `json:"label"`
	RequestText string `json:"request_text"`
	// Action is what taking this choice *decides*, declared when it is offered.
	//
	// It exists because the words could not carry it. A completion used to be
	// allowed on the person's latest request if the writer quoted that request
	// verbatim — which a rejection satisfies as readily as an acceptance, since
	// the rejection is the latest turn and its text is right there to copy. The
	// server cannot read "이대로는 안 됩니다" and know it is a refusal without
	// guessing at natural language, and guessing is what put a terminal status
	// on a decision nobody made.
	//
	// So the monitor says it when it offers the choice, the platform records
	// which choice the person took, and a terminal call reads the recorded
	// decision rather than the sentence. Optional: a question that only needs
	// the person's words back offers choices with no action, and those settle
	// nothing on their own — which is the safe default for everything written
	// before this field existed.
	Action string `json:"action,omitempty"`
}

// The decisions a choice can stand for. Short, closed, and named for what the
// person is doing rather than for the status that follows — the same decision
// reaches different statuses depending on what is left to do.
const (
	// workDecisionAccept: this result is what I wanted. The only decision a
	// completion may stand on.
	workDecisionAccept = "accept"
	// workDecisionReject: this result is not what I wanted. Received like any
	// request, and settles nothing terminal.
	workDecisionReject = "reject"
	// workDecisionCancel: stop this work. What a cancellation stands on.
	workDecisionCancel = "cancel"
)

// workDecisions is every action a new choice may carry. `correct` was one
// until a finished task stopped being reopened: a correction is new work, so
// no choice stands for it. Choices an older image stored with it are still
// read back as history; they are just never offered again.
var workDecisions = []string{
	workDecisionAccept, workDecisionReject, workDecisionCancel,
}

// workDispatchStateDispatched is the dispatch_state that means the work went
// out. A row in sp_work_turn_admin on its own only means somebody recorded an
// intention — the state is what says it happened.
const workDispatchStateDispatched = "dispatched"

// workTurn is one exchange on a task: the person's own words, the instruction
// the parent passed to the session that does the work, that session's final
// answer verbatim, and the parent's explanation of it. Request/Instruction/
// Response/Explanation are nullable because a turn is written as it happens —
// a turn the app has just appended has a request and nothing else yet — and
// because a migrated turn must be able to say "not recorded" instead of
// borrowing a summary written for something else.
type workTurn struct {
	ID          int64        `json:"id"`
	TaskID      string       `json:"task_id"`
	SessionSeq  *int64       `json:"session_seq"`
	Request     *string      `json:"request"`
	Instruction *string      `json:"instruction"`
	Response    *string      `json:"response"`
	Explanation *string      `json:"explanation"`
	Question    *string      `json:"question"`
	Choices     []workChoice `json:"choices"`
	Artifacts   []string     `json:"artifacts"`
	RequestedAt string       `json:"requested_at"`
	StartedAt   *string      `json:"started_at"`
	EndedAt     *string      `json:"ended_at"`
}

// workTaskInput is a task as a writer gives it. The pointers distinguish "leave
// this as it is" from "set it to nothing" on a patch; task_put is a full
// replacement and requires all of them.
type workTaskInput struct {
	Delivery           *deliveryPlan `json:"delivery,omitempty"`
	SessionID          *string       `json:"session_id,omitempty"`
	Title              *string       `json:"title,omitempty"`
	Description        *string       `json:"description,omitempty"`
	CompletionCriteria *string       `json:"completion_criteria,omitempty"`
	Status             *string       `json:"status,omitempty"`
}

// workTurnInput is a turn as a writer gives it. Every field is optional: the
// app appends a request, and the parent fills the rest of the same turn as the
// work moves, so a patch that names one field leaves the others alone.
type workTurnInput struct {
	SessionSeq  *int64        `json:"session_seq,omitempty"`
	Request     *string       `json:"request,omitempty"`
	Instruction *string       `json:"instruction,omitempty"`
	Response    *string       `json:"response,omitempty"`
	Explanation *string       `json:"explanation,omitempty"`
	Question    *string       `json:"question,omitempty"`
	Choices     []workChoice  `json:"choices,omitempty"`
	Artifacts   []string      `json:"artifacts,omitempty"`
	RequestedAt *string       `json:"requested_at,omitempty"`
	StartedAt   *string       `json:"started_at,omitempty"`
	EndedAt     *string       `json:"ended_at,omitempty"`
	clear       []string      `json:"-"`
	rawFields   []string      `json:"-"`
	rawChoices  *[]workChoice `json:"-"`
}

type workArgs struct {
	TaskVersion int64  `json:"task_version,omitempty"`
	TurnVersion int64  `json:"turn_version,omitempty"`
	ProofID     string `json:"proof_id,omitempty"`

	ID              string `json:"id,omitempty"`
	TaskID          string `json:"task_id,omitempty"`
	TurnID          *int64 `json:"turn_id,omitempty"`
	RequestID       string `json:"request_id,omitempty"`
	ExpectedVersion *int64 `json:"expected_version,omitempty"`
	// ExpectedTurnVersion and ExpectedBookVersion are the compare-and-swap
	// values for the two lanes that are not the task's own state: writes to its
	// turns, and the parent's bookkeeping beside it (session_work_guard.go).
	// They are internal management counters, not fields of the agreed records.
	ExpectedTurnVersion *int64         `json:"expected_turn_version,omitempty"`
	ExpectedBookVersion *int64         `json:"expected_book_version,omitempty"`
	Task                *workTaskInput `json:"task,omitempty"`
	Turn                *workTurnInput `json:"turn,omitempty"`
	SessionID           string         `json:"session_id,omitempty"`
	Status              string         `json:"status,omitempty"`
	AfterID             string         `json:"after_id,omitempty"`
	AfterTurnID         *int64         `json:"after_turn_id,omitempty"`
	// BeforeTurnID set — even to zero — asks for the page from the other end:
	// the turns before it, newest first. Zero is "from the newest turn", so a
	// reader that wants the latest exchanges does not have to walk the record
	// to find where its last page starts. It is a pointer because its presence
	// is what picks the direction, and nil is the original oldest-first page.
	BeforeTurnID    *int64 `json:"before_turn_id,omitempty"`
	Open            *bool  `json:"open,omitempty"`
	Limit           int    `json:"limit,omitempty"`
	OperationKey    string `json:"operation_key,omitempty"`
	OperationTarget string `json:"operation_target,omitempty"`
	DispatchState   string `json:"dispatch_state,omitempty"`
	Observed        string `json:"observed,omitempty"`
	DryRun          *bool  `json:"dry_run,omitempty"`
	// Paths are the snapshot files a prune call names. They are the one
	// argument in this area that is not a record id: deleting a backup is a
	// file operation, and naming it exactly is what keeps it deliberate
	// (session_work_backups.go).
	Paths []string `json:"paths,omitempty"`
	// AllEligible deletes every snapshot the retention policy has released,
	// instead of naming them one by one (session_work_backups.go).
	AllEligible *bool `json:"all_eligible,omitempty"`
	// Legacy is the parent's own bookkeeping beside a task, not part of the
	// agreed task (session_work_parent.go).
	Legacy *workLegacyInput `json:"record,omitempty"`
	// ClaimToken proves the caller is the parent that took this turn. It is
	// internal management state, not a field of the agreed turn
	// (session_work_turns.go).
	ClaimToken string `json:"claim_token,omitempty"`
	// Review is the decision a person has to settle, as the monitor records it
	// when it moves a task into review; Outcome is how that review ends. Both
	// live in the parent's own bookkeeping beside the task rather than in the
	// agreed records (session_work_review.go).
	Review  *workReviewInput   `json:"review,omitempty"`
	Outcome *workReviewOutcome `json:"outcome,omitempty"`
	// The person's question that decided nothing, the turn that explains it and
	// what they still have to settle (session_work_review_return.go).
	InquiryTurnID     *int64 `json:"inquiry_turn_id,omitempty"`
	ExplanationTurnID *int64 `json:"explanation_turn_id,omitempty"`
	Undecided         string `json:"undecided,omitempty"`
	// The one task a person selected to be carried through the conversation:
	// which selection it is, why they chose it, the compare-and-swap value for
	// handing it back, and what the parent says on the way out (AC-N17,
	// session_work_direct.go). Like the two above, none of these is a field of
	// the agreed records.
	SelectionID           string `json:"selection_id,omitempty"`
	Basis                 string `json:"basis,omitempty"`
	ExpectedDirectVersion *int64 `json:"expected_direct_version,omitempty"`
	Reason                string `json:"reason,omitempty"`
	NextAction            string `json:"next_action,omitempty"`
	// Close asks turn_collect to end the turn with the end of the result it
	// collected (session_work_collect.go).
	Close           *bool  `json:"close,omitempty"`
	ReplyTicket     string `json:"reply_ticket,omitempty"`
	CarriedByTurnID *int64 `json:"carried_by_turn_id,omitempty"`
	ToolApprovals   bool   `json:"tool_approvals,omitempty"`
	// The completion verdict's own arguments (session_work_completion_record.go).
	// They are flat because they are the whole call: which collected result was
	// judged, the task's criteria quoted back, and what it was judged on. The
	// generic bookkeeping write still carries the same three inside Legacy while
	// both paths exist.
	Checks             []deliveryCheck `json:"checks,omitempty"`
	ResultTurnID       *int64          `json:"result_turn_id,omitempty"`
	CompletionCriteria string          `json:"completion_criteria,omitempty"`
	Evidence           string          `json:"evidence,omitempty"`

	AfterSessionID  string `json:"after_session_id,omitempty"`
	IncludeRetained bool   `json:"include_retained,omitempty"`
	IncludeUnlinked bool   `json:"include_unlinked,omitempty"`
	RecheckWhen     string `json:"recheck_when,omitempty"`
	RecheckAt       string `json:"recheck_at,omitempty"`
}

func (a workArgs) closes() bool { return a.Close != nil && *a.Close }

var workTools = []string{
	roundInspect,
	"task_get", "task_list", "task_put", "task_delete",
	"turn_append", "turn_patch", "turn_list", "turn_dispatch", turnSendTool,
	// The platform writing a collected result on its turn: the worker's
	// receipt and final, or the parent's own reply (session_work_collect.go).
	turnCollectTool,
	// The parent's own bookkeeping beside a task, which is not part of the
	// agreed model and has a record of its own (session_work_parent.go).
	taskBookGetTool, taskBookPutTool,
	// The monitor's judgement that one collected result meets the task's
	// completion criteria, which is the one condition every way into
	// `completed` shares (session_work_completion_record.go).
	taskCompletionVerdictTool,
	// The review calls: entering the one status a person's judgement puts a task
	// in, and the three that run after they have answered. They are their
	// own calls rather than a status a task_put could write, because the status
	// is the easy half — what makes a review real is the question, the route and
	// the evidence landing with it (session_work_review.go).
	taskReviewOpenTool, taskReviewReturnTool, taskReviewResumeTool, taskReviewCompleteTool,
	sessionCleanupListTool, sessionCleanupDeleteTool, sessionCleanupRetainTool,
	// The one-off that writes the cancelled status onto tasks whose cancellation
	// the parent had already recorded in its own bookkeeping, back when there was
	// no status to write it to (session_work_cancel.go).
	taskCancelBackfillTool,
	// The one task a person selected to be carried through the conversation,
	// and the calls that take and hand back the writer role for it (AC-N17,
	// session_work_direct.go). They are not a record of a person's work either;
	// they decide which lane writes five records about one task.
	directClaimTool, directReleaseTool, directGetTool,
}

// workLedgerWrites are the calls that change the work records a person reads —
// the records the monitor lane owns by default (AC-N11). They are not refused
// here but in front of the arguments (manager_work_db_mcp.go), so a parent lane
// learns that the records are not its to write rather than that its arguments
// were wrong.
// The one-off is one of them: it writes a task's status and title, which is
// exactly what a person reads, so it belongs to the lane that owns those rows
// even though it runs once (session_work_cancel.go).
//
// Five of them are no longer refused on the lane alone. A direct hold moves the
// writer role for ONE named task to the parent lane (AC-N17), and which task
// that is cannot be known in front of the arguments — so those five are
// refused in the write's own transaction instead, where the direct hold can be
// read atomically with the write it decides (session_work_direct.go,
// checkDirectWrite). The ones a direct hold never unlocks are still refused
// here, on the lane, before an argument is read: isLaneOnlyLedgerWrite.
func isWorkLedgerWrite(name string) bool {
	switch name {
	case "task_put", "task_delete", "turn_append", "turn_patch", "turn_dispatch", turnSendTool, turnCollectTool,
		taskBookPutTool, taskCompletionVerdictTool, taskCancelBackfillTool:
		return true
	}
	// The review moves write a task's status and the question on its turn,
	// which is exactly what a person reads, so they belong to the lane that
	// owns those rows (session_work_review.go).
	return isReviewTool(name) || isSessionCleanupWrite(name)
}

// isLaneOnlyLedgerWrite is the part of that set no direct hold can move, and
// so the part that is still refused on the lane in front of the arguments:
// deleting a task retires its id for good, and the cancellation scan is not
// about one task at all.
func isLaneOnlyLedgerWrite(name string) bool {
	return isWorkLedgerWrite(name) && !isDirectUnlockedWrite(name)
}

// workRemovedTools names what to call instead of a tool that is gone. The
// ledger tools, the migration, the rollback export and now the retirement and
// its snapshot tools are not in this image any more (AC-N10), and a parent that
// still calls one is told the name of the call that does the job rather than
// "unknown tool" — the same discipline the cutover's own refusals followed.
//
// A removed name is never reused for something else, so these entries stay for
// as long as a parent could still be holding an older tools/list.
const workNoMoveAnswer = "this image performs no migration; the work records are the records — " +
	"read them with task_list and turn_list"

var workRemovedTools = map[string]string{
	"ledger_get":               "task_get, task_list and turn_list",
	"ledger_list":              "task_get, task_list and turn_list",
	"ledger_put":               "task_put and task_delete",
	"ledger_delete":            "task_put and task_delete",
	"ledger_choices_put":       "turn_patch with choices",
	"ledger_choices_clear":     "turn_patch with choices",
	"ledger_requests_list":     "turn_list with open=true",
	"ledger_requests_claim":    "turn_patch",
	"ledger_requests_ack":      "turn_patch",
	"ledger_requests_dispatch": "turn_dispatch",
	"ledger_events_list":       "turn_list — a task's turns are its history",
	workLegacyGetTool:          taskBookGetTool,
	workLegacyPutTool:          taskBookPutTool,
	// The move, everything that managed it, and the report they were read
	// through. None of these has a successor call, and none is replaced under
	// another name: there is no move to make, no snapshot of one to keep, and no
	// transition state to be in. So the message says what is true instead of
	// naming a tool — pointing at a management call that no longer exists is how
	// a parent ends up looking for the next one.
	"work_migration_report": workNoMoveAnswer,
	"work_migrate":          workNoMoveAnswer,
	"work_rollback_export":  workNoMoveAnswer,
	workRetireTool:          workNoMoveAnswer,
	workStateTool: "nothing — this image keeps no transition state to report. " +
		"Whether this slot can be served is answered by your own call: " +
		"a refusal with code schema_version means it cannot, and says why",
	workBackupsTool:      "nothing — the snapshots the move left are no longer this image's to report",
	workBackupsPruneTool: "nothing — the snapshots the move left are no longer this image's to delete",
	// A round settled nothing a reader could not already see: the task's own
	// status, its turns and the worker receipt on them are what say where the
	// work stands. Recording the monitor's own reading of them beside the
	// inventory only added a second answer that could be left behind, so the
	// call is gone and nothing takes its name.
	roundSettleTool: "nothing — a round reads its inventory and records no observation of its own. " +
		"Where a task stands is its own status and turns (task_get, turn_list); " +
		"what the monitor is about to do outside this database is still turn_dispatch and " + turnSendTool,
	// The roster and the call that paged it. A round takes no roster now: the
	// monitor reads the live records with the calls everybody else uses, which
	// is why these two are answered with those calls rather than with a new
	// name. Nothing is re-offered — there is no second way to list the work.
	roundPrepareTool: roundWalkAnswer,
	roundNextTool:    roundWalkAnswer,
	// The reservation a round made before sending. Its gate was the monitor's
	// own row, and the claim and the dispatch record on the turn already keep
	// one assignment from going out twice.
	roundIntentTool: "turn_patch to take the turn, then turn_dispatch and " + turnSendTool,
	// The monitor's row about its own loop, under all four of its calls.
	monitorGetTool:    monitorRowAnswer,
	monitorListTool:   monitorRowAnswer,
	monitorPutTool:    monitorRowAnswer,
	monitorDeleteTool: monitorRowAnswer,
}

// monitorRowAnswer is what a lane still holding the older list is told. It
// names where each thing the row was read for really is, because a monitor that
// is only told "gone" would look for somewhere else to keep the same note.
const monitorRowAnswer = "nothing — this image keeps no row about a monitoring loop, and no settings of one. " +
	"Whether a loop is registered, how often it runs and when it runs next is the scheduler's schedule_list; " +
	"what there is to do is task_list with status=planned and status=running and turn_list with open=true"

// The monitor row's calls and the reservation that read it, kept only so a lane
// that calls one is told what to do instead of "unknown tool" (2026-12-17).
const (
	monitorGetTool    = "monitor_get"
	monitorListTool   = "monitor_list"
	monitorPutTool    = "monitor_put"
	monitorDeleteTool = "monitor_delete"
	roundIntentTool   = "monitor_round_intent"
)

// roundWalkAnswer is what a monitor still holding the older list is told. It
// names the two walks that replace the roster, in the order a round does them,
// because "the roster is gone" without them would leave the lane with no way to
// find its work (2026-12-14).
const roundWalkAnswer = "nothing — a round keeps no roster. Walk the live records instead: " +
	"task_list with status=planned and again with status=running, paging each on its own next_cursor as after_id, " +
	"then turn_list with open=true on each task it returned, paging that on its own next_cursor as after_turn_id. " +
	"A task with no open turn is the registration case. An interrupted walk starts again from the first page"

// roundPrepareTool and roundNextTool are the retired roster calls, kept only so
// a monitor that calls one is told what to do instead of "unknown tool".
const (
	roundPrepareTool = "monitor_round_prepare"
	roundNextTool    = "monitor_round_next"
)

// roundSettleTool is the per-item observation call a round used to end on. It
// is only here so a monitor holding an older tools/list is told that, rather
// than "unknown tool"; nothing in this image offers it (2026-12-14).
const roundSettleTool = "monitor_round_settle"

const (
	// The names the transition offered, kept only so a call to one is answered
	// with workRemovedTools rather than "unknown tool". None is in workTools, so
	// none is listed or callable, and none is re-added under another name.
	workRetireTool       = "work_retire"
	workStateTool        = "work_state"
	workBackupsTool      = "work_backups"
	workBackupsPruneTool = "work_backups_prune"
)

func isRemovedWorkTool(name string) bool { _, ok := workRemovedTools[name]; return ok }

func workRemovedToolSuccessor(name string) string { return workRemovedTools[name] }

func isWorkTool(name string) bool {
	for _, candidate := range workTools {
		if candidate == name {
			return true
		}
	}
	return false
}

// workMutations are the tools under manager work DB write idempotency: their
// answer is replayed from a write reply. A tool that is not here reads and is
// therefore safe to repeat.
func isWorkMutation(name string) bool {
	switch name {
	case "task_put", "task_delete", "turn_append", "turn_patch", "turn_dispatch",
		taskBookPutTool, taskCompletionVerdictTool, taskCancelBackfillTool:
		return true
	}
	// Taking and handing back a selection are writes, and they are replayed for
	// the reason every other mutation is: a lost reply must cost a repeated
	// call and never a second generation (session_work_direct.go).
	return isReviewTool(name) || directMutates(name)
}

// migrateWork creates this namespace transactionally on first use and refuses a
// version it was not written for. It never touches a user table, never changes
// PRAGMA user_version, and never repairs a collision destructively — a table
// named sp_work_* that this schema did not write is a refusal, not something to
// drop.
// A new slot is born with no ledger and nothing to adopt, so it is born at the
// final version. A database that still has ledger tables is refused instead:
// this image removed the door that adopted them, so serving it would mean
// answering "no work" about rows that are sitting right there. That refusal is
// the whole protection for a slot the move never reached — it is louder than an
// empty page and it loses nothing, because the ledger is left exactly as it is
// for an image that can still move it.
//
// This is also the only place a caller learns where it stands. There is no state
// report any more: every work call passes through here first, so a call that is
// answered is the statement that this database is servable, and a refusal
// carries the reason by name.
func migrateWork(ctx context.Context, tx *sql.Tx) error {
	// Any one of the ledger's tables is enough to refuse on. Checking only the
	// task table would let a slot whose tasks were adopted but whose requests
	// were not through, and the unanswered requests are the rows a person is
	// waiting on.
	for _, table := range workLedgerTables {
		present, err := workTableExists(ctx, tx, table)
		if err != nil {
			return err
		}
		if present {
			return workFail("schema_version",
				"this slot's records are still in the ledger ("+table+") and this image has no "+
					"migration; nothing was read or changed — serve this slot with the image that "+
					"still offers work_retire, which moves them, and deploy this image to it afterwards")
		}
	}
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name LIKE 'sp_work_%'").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO sp_work_meta (version) VALUES (?)", workSchemaVersionDelivery)
		return err
	}
	var version int
	if err := tx.QueryRowContext(ctx, "SELECT version FROM sp_work_meta").Scan(&version); err != nil {
		return workFail("schema_version", "work namespace collision or invalid schema; no tables changed")
	}
	// A database past the step that drops the transition's tables is cleared of
	// any it still carries, so nothing in this image reads around them. Only a
	// version this image serves is touched: a newer one is refused below before
	// anything changes.
	if version >= workSchemaVersionFinal && version <= workSchemaVersionDelivery {
		if err := dropWorkTransitionLeftovers(ctx, tx); err != nil {
			return err
		}
	}
	// Every older shape this image serves kept the write replies and the reclaim
	// claims in one table. Splitting it comes first, before any path below runs
	// workSchemaLive, and in the caller's transaction like the rest of the step.
	if version >= workSchemaVersionRetired && version < workSchemaVersionWriteReplies {
		if err := splitWorkReceipts(ctx, tx); err != nil {
			return err
		}
	}
	// A slot that already carried restrictions keeps its old table, so the
	// columns the current read asks for are added by name before anything runs
	// workSchemaLive — which would leave that table exactly as it is.
	if err := addWorkRestrictionColumns(ctx, tx); err != nil {
		return err
	}
	if err := addWorkTurnKeyColumn(ctx, tx); err != nil {
		return err
	}
	// The notice rows are gone under whichever name this slot gave them, and so
	// is the monitor's row about itself.
	if version >= workSchemaVersionRetired && version <= workSchemaVersionDelivery {
		if _, err := tx.ExecContext(ctx, workMonitorRowDrop); err != nil {
			return err
		}
		for _, statement := range workAnswerNoticeDrops {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
	}
	// Additive on purpose: a database created by an earlier version still gets
	// the tables a later additive change introduces, and CREATE TABLE IF NOT
	// EXISTS leaves the ones already there alone. The transition's own tables
	// are never in this statement, so the step below cannot be undone by the
	// next open recreating them as empty ones.
	switch version {
	case workSchemaVersionDelivery:
		_, err := tx.ExecContext(ctx, workSchemaLive)
		return err
	case workSchemaVersionNoMonitorRow, workSchemaVersionReviewSubject:
		if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE sp_work_meta SET version=?", workSchemaVersionDelivery)
		return err
	case workSchemaVersionAnswerNotice, workSchemaVersionWriteReplies, workSchemaVersionVerdict:
		if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
			return err
		}
		if err := carryReviewSubjects(ctx, tx); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE sp_work_meta SET version=?", workSchemaVersionDelivery)
		return err
	case workSchemaVersionCollected:
		return upgradeToVerdict(ctx, tx)
	case workSchemaVersionReviewAnswer:
		// The previous image's slot: results observed beside the turns rather
		// than written on them. Carrying them over and dropping the record is
		// one transaction with the caller's own work.
		return upgradeToCollected(ctx, tx)
	case workSchemaVersionUnfenced:
		// Unfenced, with the person's write still under its old names. Renaming
		// in the caller's transaction means a crash leaves either shape whole.
		if err := renameReviewAnswerRecords(ctx, tx); err != nil {
			return err
		}
		return upgradeToCollected(ctx, tx)
	case workSchemaVersionFinal, workSchemaVersionStatusFence, workSchemaVersionEnforced:
		// A slot this image's predecessors wrote: the records are already the
		// right shape, and from version 4 on they carry the transition fence
		// this image no longer has. Dropping it and writing the version is one
		// transaction with the caller's own work, so a crash leaves the fenced
		// shape or the unfenced one and never a database whose triggers demand
		// an intent table that is gone. The review answer names come in the
		// same step, ahead of workSchemaLive so it finds them already moved.
		if err := renameReviewAnswerRecords(ctx, tx); err != nil {
			return err
		}
		for _, statement := range workTransitionFenceDrops {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		return upgradeToCollected(ctx, tx)
	case workSchemaVersionRetired:
		// A slot an older image retired: its records are already the work
		// records, so the only thing left is the bookkeeping the move kept about
		// itself. Dropping it and writing the version is one transaction with
		// the caller's own work, so a crash leaves either the old shape or the
		// new one.
		if err := renameReviewAnswerRecords(ctx, tx); err != nil {
			return err
		}
		if err := addWorkReceiptColumn(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, workSchemaLive); err != nil {
			return err
		}
		return endWorkTransitionRecords(ctx, tx)
	case workSchemaVersion:
		// Version 1 with no ledger beside it: an older image was mid-move when
		// the ledger went, which this code cannot reconstruct. Refusing is the
		// only answer that does not invent a state.
		return workFail("schema_version",
			"this slot was left mid-migration and this image has no migration; "+
				"nothing was read or changed — restore it with the image that still offers work_retire")
	default:
		return workFail("schema_version", "unsupported work schema; no downgrade performed")
	}
}

// renameReviewAnswerRecords moves the records beside the review answer route
// onto their names, and drops the two review triggers so that workSchemaLive
// recreates them with bodies that read the new origin and the renamed table.
// It never merges: a slot holding both an old and a new table was written by
// something this schema did not write, and that is a refusal rather than a
// guess about which rows win. Turn origins are not rewritten: the old route
// also stored words on planned and running tasks, and those were not answers
// (workTurnOriginLegacyAppRequest).
func renameReviewAnswerRecords(ctx context.Context, tx *sql.Tx) error {
	// The triggers go first: their bodies name the decision table, and a
	// rename would otherwise have to rewrite a body this step replaces anyway.
	for _, trigger := range []string{"sp_work_review_refuses_turn", "sp_work_review_preserves_offer"} {
		if _, err := tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS "+trigger); err != nil {
			return err
		}
	}
	for _, pair := range workReviewAnswerRenames {
		oldPresent, err := workTableExists(ctx, tx, pair[0])
		if err != nil {
			return err
		}
		if !oldPresent {
			continue
		}
		newPresent, err := workTableExists(ctx, tx, pair[1])
		if err != nil {
			return err
		}
		if newPresent {
			return workFail("schema_version",
				"both "+pair[0]+" and "+pair[1]+" exist; nothing was read or changed")
		}
		if _, err := tx.ExecContext(ctx, "ALTER TABLE "+pair[0]+" RENAME TO "+pair[1]); err != nil {
			return err
		}
	}
	return nil
}

// splitWorkReceipts is the step to workSchemaVersionWriteReplies: the reclaim
// claims leave sp_work_receipts for sp_work_reclaim_claims, and what stays is
// renamed sp_work_write_replies. A slot with no old table has nothing to split.
// A slot holding the old table beside either new one was written by something
// this schema did not write, and that is a refusal rather than a merge.
func splitWorkReceipts(ctx context.Context, tx *sql.Tx) error {
	oldPresent, err := workTableExists(ctx, tx, "sp_work_receipts")
	if err != nil || !oldPresent {
		return err
	}
	for _, table := range []string{"sp_work_write_replies", "sp_work_reclaim_claims"} {
		present, err := workTableExists(ctx, tx, table)
		if err != nil {
			return err
		}
		if present {
			return workFail("schema_version", "both sp_work_receipts and "+table+" exist; nothing was read or changed")
		}
	}
	prefix := strconv.Itoa(len(workReclaimKeyPrefix))
	for _, statement := range []string{
		workReclaimClaimDDL,
		"INSERT INTO sp_work_reclaim_claims (uid, fingerprint, outcome) SELECT substr(id, " + prefix + "+1), fingerprint, response FROM sp_work_receipts WHERE substr(id, 1, " + prefix + ") = '" + workReclaimKeyPrefix + "'",
		"DELETE FROM sp_work_receipts WHERE substr(id, 1, " + prefix + ") = '" + workReclaimKeyPrefix + "'",
		"ALTER TABLE sp_work_receipts RENAME TO sp_work_write_replies",
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

// workTx runs one read or write against the work records in its own
// transaction, with the schema gate ahead of it — so a caller can never reach
// the records of a database this image refuses to serve.
func (s *managerWorkDB) workTx(ctx context.Context, db *sql.DB, body func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := migrateWork(ctx, tx); err != nil {
		return err
	}
	if err := body(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// dropWorkTransitionLeftovers drops whichever transition tables a database past
// workSchemaVersionFinal still holds. Its records already are the work records,
// so these are copies and logs, never the last copy of anyone's work. It asks
// before dropping so an open with nothing to clear writes nothing.
func dropWorkTransitionLeftovers(ctx context.Context, tx *sql.Tx) error {
	for _, table := range workTransitionTables {
		present, err := workTableExists(ctx, tx, table)
		if err != nil {
			return err
		}
		if !present {
			continue
		}
		if _, err := tx.ExecContext(ctx, "DROP TABLE "+table); err != nil {
			return err
		}
	}
	return nil
}

// endWorkTransitionRecords is the one step that finishes the move for good: it
// drops the records only the move's own tools read, and replaces sp_work_meta
// with the single column that is still a fact.
//
// It is reached only from a database whose rows are already the work records, so
// each drop is of a copy or of a log, never of the last copy of anyone's work.
// Rebuilding the meta table rather than altering it keeps this independent of
// which SQLite build is underneath, and the whole step rides the caller's
// transaction — a crash leaves the old shape or the new one, never half.
func endWorkTransitionRecords(ctx context.Context, tx *sql.Tx) error {
	for _, table := range workTransitionTables {
		if _, err := tx.ExecContext(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		"CREATE TABLE sp_work_meta_final (version INTEGER NOT NULL)",
		"INSERT INTO sp_work_meta_final (version) VALUES (" + strconv.Itoa(workSchemaVersionFinal) + ")",
		"DROP TABLE sp_work_meta",
		"ALTER TABLE sp_work_meta_final RENAME TO sp_work_meta",
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

// replayWorkWrite is manager work DB write idempotency: the same request_id
// with the same arguments returns what was committed then, and the same id with
// different arguments is a conflict rather than a second action.
func replayWorkWrite(ctx context.Context, tx *sql.Tx, name string, a workArgs) (json.RawMessage, string, error) {
	payload, err := json.Marshal(a)
	if err != nil {
		return nil, "", err
	}
	fingerprint := fmt.Sprintf("%x", sha256.Sum256(append([]byte(name), payload...)))
	var stored, response string
	err = tx.QueryRowContext(ctx, "SELECT fingerprint,response FROM sp_work_write_replies WHERE id=?", a.RequestID).
		Scan(&stored, &response)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fingerprint, nil
	}
	if err != nil {
		return nil, "", err
	}
	if stored != fingerprint {
		return nil, "", workFail("conflict", "request_id already used with different arguments")
	}
	return json.RawMessage(response), fingerprint, nil
}

func storeWorkWriteReply(ctx context.Context, tx *sql.Tx, requestID, fingerprint string, result any) error {
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO sp_work_write_replies VALUES (?,?,?)", requestID, fingerprint, string(encoded))
	return err
}

// work runs one tool in its own transaction, so a record and the write reply
// that makes it replayable commit together or not at all.
//
// caller is which lane of this manager is calling and which incarnation of it.
// Both come from the lane's own MCP registration, which the platform renders and
// the model cannot change, so they are configuration rather than arguments — a
// lane cannot claim to be the other one, and an incarnation cannot claim to be
// an earlier one whose work it is recovering (manager_work_db_mcp.go).
func (s *managerWorkDB) work(ctx context.Context, caller workCaller, name string, a workArgs) (any, error) {
	if err := validateWork(name, a); err != nil {
		return nil, err
	}
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = migrateWork(ctx, tx); err != nil {
		return nil, err
	}
	// There is no fence to check before a write any more. The fence existed for
	// the window in which a move held the database, and migrateWork above
	// refuses every version a half-finished move could have left — so a write
	// that gets this far is on a database no move can touch.
	fingerprint := ""
	if isWorkMutation(name) {
		replay, print, replayErr := replayWorkWrite(ctx, tx, name, a)
		if replayErr != nil {
			return nil, replayErr
		}
		if replay != nil {
			return replay, tx.Commit()
		}
		fingerprint = print
	}
	// Which lane may write one task's records is read here, inside the
	// transaction that writes them, so the decision and the write cannot be
	// separated by another writer. The lane check in front of the arguments has
	// already refused the calls no selection can move (manager_work_db_mcp.go); this
	// is the one that knows *which* task was named (session_work_direct.go).
	if isWorkLedgerWrite(name) {
		if err = checkDirectWrite(ctx, tx, caller, name, a); err != nil {
			return nil, err
		}
	}
	now := workClock()
	var result any
	switch name {
	case roundInspect:
		result, err = runRound(ctx, tx, caller, a)
	case "task_get":
		result, err = readWorkTask(ctx, tx, a.ID)
	case "task_list":
		result, err = listWorkTasks(ctx, tx, a)
	case "task_put":
		result, err = putWorkTask(ctx, tx, a, now)
	case "task_delete":
		result, err = deleteWorkTask(ctx, tx, a)
	case "turn_append":
		result, err = appendWorkTurn(ctx, tx, a, now)
	case "turn_patch":
		result, err = patchWorkTurn(ctx, tx, a, now)
	case turnCollectTool:
		result, err = collectWorkTurn(ctx, tx, a, now)
	case "turn_list":
		result, err = listWorkTurns(ctx, tx, a)
	case "turn_dispatch":
		result, err = dispatchWorkTurn(ctx, tx, a, now)
	case turnSendTool:
		result, err = recordSentTurn(ctx, tx, a, now)
	case taskBookGetTool:
		result, err = readWorkLegacy(ctx, tx, a.TaskID)
	case taskBookPutTool:
		result, err = putWorkLegacy(ctx, tx, a, now)
	case taskCompletionVerdictTool:
		result, err = putCompletionVerdict(ctx, tx, a)
	case taskReviewOpenTool, taskReviewReturnTool, taskReviewResumeTool, taskReviewCompleteTool:
		result, err = runReviewTool(ctx, tx, name, a, now)
	case taskCancelBackfillTool:
		result, err = backfillCancelledTasks(ctx, tx, a, now)
	case sessionCleanupRetainTool:
		result, err = retainFinishedSession(ctx, tx, a, now)
	case directClaimTool, directReleaseTool, directGetTool:
		result, err = runDirectTool(ctx, tx, caller, name, a, now)
	default:
		return nil, workFail("invalid_argument", "unknown work tool")
	}
	if err != nil {
		return nil, err
	}
	if fingerprint != "" {
		if err = storeWorkWriteReply(ctx, tx, a.RequestID, fingerprint, result); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

// callWork is the tools/call entry. Unknown and null-valued fields are refused
// before anything runs, so a caller that misspells a field learns that rather
// than having it silently ignored.
func (s *managerWorkDB) callWork(ctx context.Context, caller workCaller, name string, raw json.RawMessage) (any, *jsonRPCError) {
	var fields map[string]json.RawMessage
	err := json.Unmarshal(raw, &fields)
	var a workArgs
	if err == nil {
		decoder := json.NewDecoder(strings.NewReader(string(raw)))
		decoder.DisallowUnknownFields()
		decoder.UseNumber()
		err = decoder.Decode(&a)
	}
	if err == nil {
		err = checkWorkFields(caller.lane, name, fields)
	}
	if err == nil && fields["review"] != nil {
		err = validateChoiceActions(fields["review"])
	}
	if err == nil && fields["turn"] != nil {
		err = validateChoiceActions(fields["turn"])
	}
	if err == nil && fields["turn"] != nil {
		err = readWorkTurnFields(&a, fields["turn"])
	}
	if err != nil {
		return managerWorkDBToolResult(workError{"invalid_argument", "invalid work arguments"}, true), nil
	}
	ctx, cancel := context.WithTimeout(ctx, managerWorkDBCallTimeout)
	defer cancel()
	// turn_collect reads the result from the agent that holds it before its
	// transaction opens: the read is a network call, and the transaction holds
	// the slot's only connection (session_work_collect.go).
	if name == turnCollectTool {
		ctx = s.readCollectEvidence(ctx, caller, raw)
	}
	var result any
	// turn_send writes to the worker ahead of its transaction for the same
	// reason (session_work_send.go).
	if name == turnSendTool {
		if err = validateWork(name, a); err == nil {
			ctx, err = s.sendTurn(ctx, caller, a)
		}
	}
	if name == sessionCleanupListTool || name == sessionCleanupDeleteTool {
		if err = validateWork(name, a); err == nil {
			result, err = s.runSessionCleanup(ctx, caller, name, a)
		}
	} else if err == nil {
		result, err = s.work(ctx, caller, name, a)
	}
	if err != nil {
		var known workError
		if !errors.As(err, &known) {
			known = workError{"storage_error", "work storage operation failed; whether it committed is unknown"}
		}
		return managerWorkDBToolResult(known, true), nil
	}
	if caller.lane == laneParent && (name == turnSendTool || name == turnCollectTool || name == directClaimTool) {
		select {
		case s.directChanged <- struct{}{}:
		default:
		}
	}
	return managerWorkDBToolResult(result, false), nil
}

func checkWorkFields(lane, name string, fields map[string]json.RawMessage) error {
	for _, definition := range workToolDefinitions(lane) {
		if definition["name"] != name {
			continue
		}
		schema := definition["inputSchema"].(map[string]any)
		properties := schema["properties"].(map[string]any)
		for key, value := range fields {
			if _, ok := properties[key]; !ok {
				return errors.New("unexpected field " + key)
			}
			if string(value) == "null" {
				return errors.New("field " + key + " must not be null")
			}
		}
		for _, key := range schema["required"].([]string) {
			if _, ok := fields[key]; !ok {
				return errors.New("missing required field " + key)
			}
		}
		return nil
	}
	return errors.New("unknown work tool")
}

// readWorkTurnFields records which turn fields the caller actually named, which
// is what tells a patch "set this to nothing" (an explicit empty string) from
// "leave it alone" (absent). Without it a patch that fills a response would
// erase the question beside it.
func readWorkTurnFields(a *workArgs, raw json.RawMessage) error {
	var named map[string]json.RawMessage
	if err := json.Unmarshal(raw, &named); err != nil {
		return err
	}
	if a.Turn == nil {
		a.Turn = &workTurnInput{}
	}
	allowed := map[string]bool{
		"session_seq": true, "request": true, "instruction": true, "response": true,
		"explanation": true, "question": true, "choices": true, "artifacts": true,
		"requested_at": true, "started_at": true, "ended_at": true,
	}
	for key, value := range named {
		if !allowed[key] {
			return errors.New("unexpected turn field " + key)
		}
		a.Turn.rawFields = append(a.Turn.rawFields, key)
		if string(value) == "null" {
			a.Turn.clear = append(a.Turn.clear, key)
		}
	}
	if raw, ok := named["choices"]; ok && string(raw) != "null" {
		var choices []workChoice
		if err := json.Unmarshal(raw, &choices); err != nil {
			return err
		}
		a.Turn.rawChoices = &choices
	}
	return nil
}

func (t *workTurnInput) named(field string) bool {
	for _, candidate := range t.rawFields {
		if candidate == field {
			return true
		}
	}
	return false
}

func (t *workTurnInput) cleared(field string) bool {
	for _, candidate := range t.clear {
		if candidate == field {
			return true
		}
	}
	return false
}

func workNow(now time.Time) string { return now.UTC().Format(time.RFC3339) }

func recordWorkMigrationStep(ctx context.Context, tx *sql.Tx, step, state string, detail any, now time.Time) error {
	encoded, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		"INSERT INTO sp_work_migration (at,step,state,detail) VALUES (?,?,?,?)",
		workNow(now), step, state, string(encoded))
	return err
}
