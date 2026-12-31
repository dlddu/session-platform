// What becomes of a finished task's worker sessions (docs/test/manager-work-system.md
// AC-N24). Finishing a task and cleaning up its sessions are separate facts:
// nothing here moves a task's status, and no status write waits for a cleanup.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	sessionCleanupListTool   = "session_cleanup_list"
	sessionCleanupDeleteTool = "session_cleanup_delete"
	sessionCleanupRetainTool = "session_cleanup_retain"

	cleanupPending  = "pending"
	cleanupRetained = "retained"
	cleanupDone     = "done"

	// cleanupRecheckDefault is when a kept session comes back to the list if
	// the caller named no time, so that no session is kept for good by default.
	cleanupRecheckDefault = 7 * 24 * time.Hour
	cleanupTextMax        = 2048
	cleanupUnlinkedMax    = 100
	cleanupWriteWait      = 10 * time.Second
	workerDeleteCall      = 15 * time.Second
)

// A row exists only once somebody acted on the pair. A finished task's session
// with no row is pending, which is what puts every task finished before this
// table existed on the list without a migration.
const workSessionCleanupDDL = `
CREATE TABLE IF NOT EXISTS sp_work_session_cleanup (
	task_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	state TEXT NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	recheck_when TEXT NOT NULL DEFAULT '',
	recheck_at TEXT,
	evidence TEXT NOT NULL DEFAULT '',
	failed_attempts INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT '',
	delete_issued_at TEXT,
	deleted_at TEXT,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (task_id, session_id)
);
`

// workSessionRelationsSQL is every (task, session) pair these records state. A
// dispatch target can also name something that is not a session; such a pair
// never matches the live session list, which is the only place it is used
// against.
const workSessionRelationsSQL = `
SELECT id AS task_id, session_id AS sid FROM sp_work_tasks WHERE coalesce(session_id,'')<>''
UNION SELECT t.task_id, CASE WHEN a.operation_target LIKE 'session/%' THEN substr(a.operation_target,9) ELSE a.operation_target END
  FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE a.operation_target<>''
UNION SELECT task_id, session_id FROM sp_work_session_hold
UNION SELECT task_id, CASE WHEN target LIKE 'session/%' THEN substr(target,9) ELSE target END
  FROM sp_work_preserved_obligation WHERE target<>''`

type workSessionCleanup struct {
	Session        string  `json:"session_id"`
	State          string  `json:"state"`
	Reason         string  `json:"reason,omitempty"`
	RecheckWhen    string  `json:"recheck_when,omitempty"`
	RecheckAt      *string `json:"recheck_at,omitempty"`
	Evidence       string  `json:"evidence,omitempty"`
	FailedAttempts int     `json:"failed_attempts,omitempty"`
	LastError      string  `json:"last_error,omitempty"`
	DeletedAt      *string `json:"deleted_at,omitempty"`
}

type liveSession struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	WorkloadType string `json:"workloadType"`
	State        string `json:"state"`
	CreatedAt    string `json:"createdAt"`
	LastAccess   string `json:"lastAccess"`
}

// sessionCreate is a session_create that answered before it was over. The
// session has no id anywhere until it is created.
type sessionCreate struct {
	Name         string `json:"name"`
	WorkloadType string `json:"workloadType"`
	State        string `json:"state"`
	StartedAt    string `json:"startedAt"`
}

const (
	sessionCreateStarting = "starting"
	sessionCreateFailed   = "failed"
)

type sessionCleanupItem struct {
	Task         string `json:"task_id"`
	TaskStatus   string `json:"task_status"`
	SessionName  string `json:"session_name"`
	WorkloadType string `json:"workload_type"`
	SessionState string `json:"session_state"`
	workSessionCleanup
	// BlockedBy is why the records would refuse a deletion now.
	BlockedBy string `json:"blocked_by,omitempty"`
}

func isSessionCleanupTool(name string) bool {
	return name == sessionCleanupListTool || isSessionCleanupWrite(name)
}

func isSessionCleanupWrite(name string) bool {
	return name == sessionCleanupDeleteTool || name == sessionCleanupRetainTool
}

func sessionCleanupDefinitions() []map[string]any {
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	flag := func(description string) map[string]any {
		return map[string]any{"type": "boolean", "description": description}
	}
	return []map[string]any{{
		"name": sessionCleanupListTool,
		"description": "The worker sessions of finished tasks (completed or cancelled) that still exist and need a decision: delete each with " + sessionCleanupDeleteTool +
			", or keep it with " + sessionCleanupRetainTool + ". A session is listed from the moment its task finishes, tasks finished long ago included. " +
			"A kept session is left out until its recheck_at. blocked_by says why the records would refuse a deletion now; failed_attempts counts deletions in a row that did not remove the session. " +
			"Pass next_cursor's after_id and after_session_id back unchanged for the next page; no next_cursor means done.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"after_id": str("next_cursor.after_id"), "after_session_id": str("next_cursor.after_session_id"),
			"limit":            map[string]any{"type": "integer", "minimum": 1, "maximum": workListLimitMax, "default": workListLimitDefault},
			"include_retained": flag("Also list kept sessions whose recheck_at has not come."),
			"include_unlinked": flag("Also report sessions no task here names. They are for a person to decide: these tools do not delete them."),
		}, "required": []string{}, "additionalProperties": false},
	}, {
		"name": sessionCleanupDeleteTool,
		"description": "Deletes one finished task's worker session and confirms it left the session list. This cannot be undone. " +
			"Before calling, establish that everything worth keeping is outside the session — pushed commits, the PR, the collected result — and say where in evidence; the platform cannot see that. " +
			"The platform refuses while any task using the session is unfinished, another task keeps it, a turn sent to it has not ended, a preservation duty forbids it, or it is running a turn. " +
			"state=done means it is gone. state=pending means the deletion was accepted but its absence could not be read yet: " + sessionCleanupListTool + " settles it. Do not use session_delete for a task's session.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": str("A finished task that used the session."), "session_id": str("The session to delete."),
			"evidence": str("Where the work is preserved, or why there was nothing to preserve."),
		}, "required": []string{"task_id", "session_id", "evidence"}, "additionalProperties": false},
	}, {
		"name": sessionCleanupRetainTool,
		"description": "Keeps one finished task's worker session, with the reason. It comes back to " + sessionCleanupListTool +
			" at recheck_at, seven days from now when no time is given. Keep a session for something concrete — unpushed work, a named follow-up, a person's instruction — not in case it is useful later.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"task_id": str("The finished task."), "session_id": str("The session to keep."), "reason": str("What still needs this session."),
			"recheck_when": str("What would make it deletable, in words."), "recheck_at": str("RFC3339 time to look again."),
		}, "required": []string{"task_id", "session_id", "reason"}, "additionalProperties": false},
	}}
}

func validateSessionCleanup(name string, a workArgs) error {
	bad := func(s string) error { return workFail("invalid_argument", s) }
	if name == sessionCleanupListTool {
		if a.Limit < 0 || a.Limit > workListLimitMax {
			return bad("invalid pagination")
		}
		if a.AfterID != "" && !workID.MatchString(a.AfterID) {
			return bad("invalid after_id")
		}
		if len(a.AfterSessionID) > 512 {
			return bad("invalid after_session_id")
		}
		return nil
	}
	if !workID.MatchString(a.TaskID) || !workID.MatchString(a.SessionID) {
		return bad("task_id and session_id must be 1..128 letters, digits, _ or -")
	}
	text := func(field, value string, required bool) error {
		if (required && strings.TrimSpace(value) == "") || len(value) > cleanupTextMax {
			return bad(fmt.Sprintf("%s must be 1..%d bytes", field, cleanupTextMax))
		}
		return nil
	}
	if name == sessionCleanupDeleteTool {
		return text("evidence", a.Evidence, true)
	}
	if a.RecheckAt != "" {
		if _, err := time.Parse(time.RFC3339, a.RecheckAt); err != nil {
			return bad("recheck_at must be an RFC3339 time")
		}
	}
	return errors.Join(text("reason", a.Reason, true), text("recheck_when", a.RecheckWhen, false))
}

// runSessionCleanup serves the two calls that ask the control plane something.
// Those requests stay out of the caller's transaction, which holds the slot's
// only connection.
func (s *managerWorkDB) runSessionCleanup(ctx context.Context, caller workCaller, name string, a workArgs) (any, error) {
	if s.workerEndpoint == "" {
		return nil, workFail("conflict", "this sidecar has no route to worker sessions, so none can be listed or deleted from here")
	}
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	if name == sessionCleanupDeleteTool {
		return s.deleteFinishedSession(ctx, db, caller, a)
	}
	live, err := s.liveSessions(ctx)
	if err != nil {
		return nil, workFail("conflict", "the session list could not be read, so what is left to clean up is unknown: "+err.Error())
	}
	var result any
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		if err := settleDeletedSessions(ctx, tx, live, workClock()); err != nil {
			return err
		}
		result, err = listSessionCleanup(ctx, tx, a, live, workClock())
		return err
	})
	return result, err
}

func (s *managerWorkDB) liveSessions(ctx context.Context) (map[string]liveSession, error) {
	live, _, err := s.listSessions(ctx)
	return live, err
}

func (s *managerWorkDB) listSessions(ctx context.Context) (map[string]liveSession, []sessionCreate, error) {
	var page struct {
		Sessions *[]liveSession  `json:"sessions"`
		Creates  []sessionCreate `json:"pendingCreates"`
	}
	if err := callWorkerTool(ctx, s.workerEndpoint, agentLoopbackCall, "session_list", map[string]any{}, &page); err != nil {
		return nil, nil, err
	}
	// An answer without the field would otherwise read as "every session is gone".
	if page.Sessions == nil {
		return nil, nil, errors.New("session_list answered without a session list")
	}
	live := make(map[string]liveSession, len(*page.Sessions))
	for _, one := range *page.Sessions {
		live[one.ID] = one
	}
	return live, page.Creates, nil
}

// settleDeletedSessions marks a pair done when its deletion was issued here and
// the session is no longer listed. Absence alone is not enough: the list shows
// only this caller's tenant, so a session can be missing and still exist.
func settleDeletedSessions(ctx context.Context, tx *sql.Tx, live map[string]liveSession, now time.Time) error {
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT session_id FROM sp_work_session_cleanup WHERE state<>? AND delete_issued_at IS NOT NULL", cleanupDone)
	if err != nil {
		return err
	}
	gone, err := scanStrings(rows)
	if err != nil {
		return err
	}
	for _, sid := range gone {
		if _, listed := live[sid]; listed {
			continue
		}
		if err := markSessionDeleted(ctx, tx, sid, now); err != nil {
			return err
		}
	}
	return nil
}

func scanStrings(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	var out []string
	for rows.Next() {
		var one string
		if err := rows.Scan(&one); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}

func markSessionDeleted(ctx context.Context, tx *sql.Tx, sid string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE sp_work_session_cleanup
 SET state=?,recheck_at=NULL,failed_attempts=0,last_error='',deleted_at=?,updated_at=? WHERE session_id=?`,
		cleanupDone, workNow(now), workNow(now), sid)
	return err
}

func listSessionCleanup(ctx context.Context, tx *sql.Tx, a workArgs, live map[string]liveSession, now time.Time) (any, error) {
	limit := a.Limit
	if limit == 0 {
		limit = workListLimitDefault
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.task_id,k.status,r.sid,coalesce(c.state,?),coalesce(c.reason,''),coalesce(c.recheck_when,''),c.recheck_at,
 coalesce(c.evidence,''),coalesce(c.failed_attempts,0),coalesce(c.last_error,''),c.deleted_at
 FROM (`+workSessionRelationsSQL+`) r JOIN sp_work_tasks k ON k.id=r.task_id
 LEFT JOIN sp_work_session_cleanup c ON c.task_id=r.task_id AND c.session_id=r.sid
 WHERE k.status IN ('completed','cancelled') AND (r.task_id,r.sid)>(?,?) ORDER BY r.task_id,r.sid`, cleanupPending, a.AfterID, a.AfterSessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []sessionCleanupItem{}
	more := false
	for rows.Next() {
		var one sessionCleanupItem
		if err := rows.Scan(&one.Task, &one.TaskStatus, &one.Session, &one.State, &one.Reason, &one.RecheckWhen, &one.RecheckAt,
			&one.Evidence, &one.FailedAttempts, &one.LastError, &one.DeletedAt); err != nil {
			return nil, err
		}
		session, listed := live[one.Session]
		if !listed {
			continue
		}
		if one.State == cleanupRetained && !a.IncludeRetained && !recheckDue(one.RecheckAt, now) {
			continue
		}
		// A deleted session that is listed again was recovered under its old id.
		if one.State == cleanupDone {
			one.State = cleanupPending
		}
		if len(items) == limit {
			more = true
			break
		}
		one.SessionName, one.WorkloadType, one.SessionState = session.Name, session.WorkloadType, session.State
		items = append(items, one)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	for i := range items {
		err := requireDeletableSession(ctx, tx, items[i].Task, items[i].Session)
		var refusal workError
		if errors.As(err, &refusal) {
			items[i].BlockedBy = refusal.ErrorText
		} else if err != nil {
			return nil, err
		}
	}
	result := map[string]any{"sessions": items}
	if more {
		last := items[len(items)-1]
		result["next_cursor"] = map[string]any{"after_id": last.Task, "after_session_id": last.Session}
	}
	if a.IncludeUnlinked {
		unlinked, truncated, err := unlinkedSessions(ctx, tx, live)
		if err != nil {
			return nil, err
		}
		result["unlinked"], result["unlinked_truncated"] = unlinked, truncated
	}
	return result, nil
}

func recheckDue(at *string, now time.Time) bool {
	if at == nil {
		return true
	}
	due, err := time.Parse(time.RFC3339, *at)
	return err != nil || !now.Before(due)
}

func unlinkedSessions(ctx context.Context, tx *sql.Tx, live map[string]liveSession) ([]liveSession, bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT DISTINCT sid FROM ("+workSessionRelationsSQL+")")
	if err != nil {
		return nil, false, err
	}
	linked, err := scanStrings(rows)
	if err != nil {
		return nil, false, err
	}
	known := map[string]bool{os.Getenv(sessionIDEnv): true}
	for _, sid := range linked {
		known[sid] = true
	}
	out := []liveSession{}
	for sid, session := range live {
		if !known[sid] {
			out = append(out, session)
		}
	}
	slices.SortFunc(out, func(x, y liveSession) int { return strings.Compare(x.CreatedAt+x.ID, y.CreatedAt+y.ID) })
	if len(out) > cleanupUnlinkedMax {
		return out[:cleanupUnlinkedMax], true, nil
	}
	return out, false, nil
}

// requireDeletableSession is everything these records can say against deleting
// a session. Whether the work inside it is preserved is not among them.
func requireDeletableSession(ctx context.Context, tx *sql.Tx, taskID, sid string) error {
	if sid == os.Getenv(sessionIDEnv) {
		return workFail("conflict", "this is the manager's own session")
	}
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT r.task_id,coalesce(k.status,'') FROM (`+workSessionRelationsSQL+`) r
 LEFT JOIN sp_work_tasks k ON k.id=r.task_id WHERE r.sid=? ORDER BY r.task_id`, sid)
	if err != nil {
		return err
	}
	defer rows.Close()
	var tied []string
	for rows.Next() {
		var id, status string
		if err := rows.Scan(&id, &status); err != nil {
			return err
		}
		if status != "" && !isTerminalWorkStatus(status) {
			return workFail("conflict", "task "+id+" still uses this session ("+status+")")
		}
		tied = append(tied, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if !containsString(tied, taskID) {
		return workFail("not_found", "no record ties session "+sid+" to task "+taskID)
	}
	first := func(query string, args ...any) (string, error) {
		var found string
		err := tx.QueryRowContext(ctx, query, args...).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
		return found, err
	}
	if id, err := first("SELECT task_id FROM sp_work_session_hold WHERE session_id=? AND retained=1 ORDER BY task_id LIMIT 1", sid); err != nil {
		return err
	} else if id != "" {
		return workFail("conflict", "task "+id+" carries an old mark to keep this session; a person has to decide")
	}
	if id, err := first("SELECT task_id FROM sp_work_session_cleanup WHERE session_id=? AND task_id<>? AND state=? ORDER BY task_id LIMIT 1", sid, taskID, cleanupRetained); err != nil {
		return err
	} else if id != "" {
		return workFail("conflict", "task "+id+" keeps this session")
	}
	for _, id := range tied {
		duty, forbidden, err := workReclaimForbidden(ctx, tx, id, sid)
		if err != nil {
			return err
		}
		if forbidden {
			return workFail("conflict", "task "+id+" is under a preservation duty ("+duty.Field+" at "+duty.SourcePath+") that forbids "+duty.Forbids)
		}
	}
	turn, err := first(`SELECT t.task_id||' turn '||t.id FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id
 WHERE a.operation_target IN (?1,'session/'||?1) AND coalesce(t.ended_at,'')='' AND coalesce(a.worker_ended_at,'')='' ORDER BY t.id LIMIT 1`, sid)
	if err != nil {
		return err
	}
	if turn != "" {
		return workFail("conflict", "task "+turn+" was handed to this session and has not ended; settle it with "+turnCollectTool+" first")
	}
	return nil
}

// upsertSessionCleanup makes sure a pair has a row, so the updates that follow
// it are plain UPDATEs.
func upsertSessionCleanup(ctx context.Context, tx *sql.Tx, taskID, sid string, now time.Time) error {
	_, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO sp_work_session_cleanup (task_id,session_id,state,updated_at) VALUES (?,?,?,?)",
		taskID, sid, cleanupPending, workNow(now))
	return err
}

func (s *managerWorkDB) deleteFinishedSession(ctx context.Context, db *sql.DB, caller workCaller, a workArgs) (any, error) {
	permitted := func(ctx context.Context, tx *sql.Tx) error {
		if err := checkDirectWrite(ctx, tx, caller, sessionCleanupDeleteTool, a); err != nil {
			return err
		}
		return requireDeletableSession(ctx, tx, a.TaskID, a.SessionID)
	}
	if err := s.workTx(ctx, db, func(tx *sql.Tx) error { return permitted(ctx, tx) }); err != nil {
		return nil, err
	}
	live, err := s.liveSessions(ctx)
	if err != nil {
		return nil, workFail("conflict", "the session list could not be read, so nothing was deleted: "+err.Error())
	}
	session, listed := live[a.SessionID]
	if !listed {
		return s.answerUnlistedSession(ctx, db, a, live)
	}
	if err := s.requireRestingSession(ctx, session); err != nil {
		return nil, err
	}

	// From here the answer has to be recorded even when the caller stops waiting.
	recordCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), workerDeleteCall+agentLoopbackCall+2*cleanupWriteWait)
	defer cancel()
	var deleteErr error
	// The connection is held across the delete so that no turn can be handed to
	// this session between the check and the deletion.
	err = s.workTx(recordCtx, db, func(tx *sql.Tx) error {
		if err := permitted(recordCtx, tx); err != nil {
			return err
		}
		now := workClock()
		if err := upsertSessionCleanup(recordCtx, tx, a.TaskID, a.SessionID, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(recordCtx, `UPDATE sp_work_session_cleanup SET state=?,evidence=?,recheck_at=NULL,delete_issued_at=?,deleted_at=NULL,updated_at=?
 WHERE task_id=? AND session_id=?`, cleanupPending, a.Evidence, workNow(now), workNow(now), a.TaskID, a.SessionID); err != nil {
			return err
		}
		var receipt struct {
			Deleted bool `json:"deleted"`
		}
		deleteErr = callWorkerTool(recordCtx, s.workerEndpoint, workerDeleteCall, "session_delete", map[string]any{"id": a.SessionID}, &receipt)
		if deleteErr == nil && !receipt.Deleted {
			deleteErr = errors.New("session_delete answered without saying the session was deleted")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	live, listErr := s.liveSessions(recordCtx)
	_, listed = live[a.SessionID]
	failure := ""
	switch {
	case listErr != nil && deleteErr == nil:
		return cleanupAnswer(a, cleanupPending, "the deletion was accepted, but the session list could not be read to confirm it"), nil
	case listErr != nil:
		failure = deleteErr.Error() + "; whether the session is gone could not be read"
	case listed && deleteErr != nil:
		failure = deleteErr.Error()
	case listed:
		failure = "the deletion was accepted but the session is still listed"
	}
	var attempts int
	err = s.workTx(recordCtx, db, func(tx *sql.Tx) error {
		now := workClock()
		if failure == "" {
			return markSessionDeleted(recordCtx, tx, a.SessionID, now)
		}
		return tx.QueryRowContext(recordCtx, `UPDATE sp_work_session_cleanup SET failed_attempts=failed_attempts+1,last_error=?,updated_at=?
 WHERE task_id=? AND session_id=? RETURNING failed_attempts`, failure, workNow(now), a.TaskID, a.SessionID).Scan(&attempts)
	})
	if err != nil {
		return nil, err
	}
	if failure != "" {
		return nil, workFail("conflict", fmt.Sprintf("session %s was not deleted (%d in a row): %s. It stays pending; try again next round", a.SessionID, attempts, failure))
	}
	return cleanupAnswer(a, cleanupDone, ""), nil
}

func cleanupAnswer(a workArgs, state, note string) map[string]any {
	answer := map[string]any{"task_id": a.TaskID, "session_id": a.SessionID, "state": state}
	if note != "" {
		answer["note"] = note
	}
	return answer
}

// answerUnlistedSession is a deletion of a session the list does not show: one
// an earlier call deleted, or one this caller cannot see.
func (s *managerWorkDB) answerUnlistedSession(ctx context.Context, db *sql.DB, a workArgs, live map[string]liveSession) (any, error) {
	var state string
	err := s.workTx(ctx, db, func(tx *sql.Tx) error {
		if err := settleDeletedSessions(ctx, tx, live, workClock()); err != nil {
			return err
		}
		err := tx.QueryRowContext(ctx, "SELECT state FROM sp_work_session_cleanup WHERE session_id=? AND state=? LIMIT 1", a.SessionID, cleanupDone).Scan(&state)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if state != cleanupDone {
		return nil, workFail("not_found", "session "+a.SessionID+" is not in the session list and was not deleted from here; there is nothing to delete")
	}
	return cleanupAnswer(a, cleanupDone, ""), nil
}

// requireRestingSession refuses a session with a turn in flight, one these
// records do not know about included. A snapshot has no pod to run one in and
// is not read, because session_read refuses a snapshot.
func (s *managerWorkDB) requireRestingSession(ctx context.Context, session liveSession) error {
	if session.State == "snapshot" {
		return nil
	}
	if session.WorkloadType == "shell" {
		return workFail("conflict", "session "+session.ID+" is a shell that is still up, and a shell does not say whether it is busy; delete it once the platform has stored it as a snapshot")
	}
	var page workerToolPage
	err := callWorkerTool(ctx, s.workerEndpoint, agentLoopbackCall, "session_read", map[string]any{"id": session.ID, "offset": requestSafeInt}, &page)
	if err == nil && page.Session.ID != session.ID {
		err = errors.New("the read answered for another session")
	}
	if err != nil {
		return workFail("conflict", "whether session "+session.ID+" is running a turn could not be read, so nothing was deleted: "+err.Error())
	}
	for _, turn := range page.Turns {
		if turn.State == turnTicketRunning || turn.State == turnTicketQueued {
			return workFail("conflict", "session "+session.ID+" is running a turn; nothing was deleted")
		}
	}
	return nil
}

func retainFinishedSession(ctx context.Context, tx *sql.Tx, a workArgs, now time.Time) (any, error) {
	task, err := loadWorkTask(ctx, tx, a.TaskID)
	if err != nil {
		return nil, err
	}
	if !isTerminalWorkStatus(task.Status) {
		return nil, workFail("conflict", "this task is "+task.Status+"; an unfinished task's session is not up for cleanup, so there is nothing to keep it from")
	}
	var tied int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM ("+workSessionRelationsSQL+") WHERE task_id=? AND sid=?", a.TaskID, a.SessionID).Scan(&tied); err != nil {
		return nil, err
	}
	if tied == 0 {
		return nil, workFail("not_found", "no record ties session "+a.SessionID+" to task "+a.TaskID)
	}
	recheckAt := now.Add(cleanupRecheckDefault)
	if a.RecheckAt != "" {
		if recheckAt, err = time.Parse(time.RFC3339, a.RecheckAt); err != nil {
			return nil, workFail("invalid_argument", "recheck_at must be an RFC3339 time")
		}
		if !recheckAt.After(now) {
			return nil, workFail("invalid_argument", "recheck_at must be in the future")
		}
	}
	if err := upsertSessionCleanup(ctx, tx, a.TaskID, a.SessionID, now); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sp_work_session_cleanup SET state=?,reason=?,recheck_when=?,recheck_at=?,failed_attempts=0,last_error='',
 delete_issued_at=NULL,deleted_at=NULL,updated_at=? WHERE task_id=? AND session_id=?`,
		cleanupRetained, a.Reason, a.RecheckWhen, workNow(recheckAt), workNow(now), a.TaskID, a.SessionID); err != nil {
		return nil, err
	}
	answer := cleanupAnswer(a, cleanupRetained, "")
	answer["reason"], answer["recheck_at"] = a.Reason, workNow(recheckAt)
	return answer, nil
}

// readSessionCleanup is what task_get shows of a task's cleanup decisions.
func readSessionCleanup(ctx context.Context, tx *sql.Tx, taskID string) ([]workSessionCleanup, error) {
	rows, err := tx.QueryContext(ctx, `SELECT session_id,state,reason,recheck_when,recheck_at,evidence,failed_attempts,last_error,deleted_at
 FROM sp_work_session_cleanup WHERE task_id=? ORDER BY session_id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workSessionCleanup
	for rows.Next() {
		var one workSessionCleanup
		if err := rows.Scan(&one.Session, &one.State, &one.Reason, &one.RecheckWhen, &one.RecheckAt, &one.Evidence,
			&one.FailedAttempts, &one.LastError, &one.DeletedAt); err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, rows.Err()
}
