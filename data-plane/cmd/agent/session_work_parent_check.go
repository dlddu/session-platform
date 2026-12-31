// Parent checks: facts the monitor needs that only the parent chat can see
// (AC-N26). The monitor records what to check, the parent answers it with
// evidence, and the monitor applies the answer to the task once.
//
// A check never writes the task, its turns or its review. It is not a review
// answer and carries no approval, so neither lane can use one to speak for the
// person. The row is the record; the prompts that name it are only news
// (session_work_parent_check_notice.go).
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
	parentCheckRequestTool  = "parent_check_request"
	parentCheckListTool     = "parent_check_list"
	parentCheckAnswerTool   = "parent_check_answer"
	parentCheckApplyTool    = "parent_check_apply"
	parentCheckWithdrawTool = "parent_check_withdraw"

	parentCheckRequested = "requested"
	parentCheckAnswered  = "answered"
	parentCheckApplied   = "applied"
	parentCheckWithdrawn = "withdrawn"

	parentCheckConfirmed  = "confirmed"
	parentCheckRefuted    = "refuted"
	parentCheckUnverified = "unverified"

	parentCheckItemMax     = 10
	parentCheckTextMax     = 2000
	parentCheckEvidenceMax = 4000
	parentCheckPage        = 10
)

// Added without a schema version, as sp_work_direct was: an image that does not
// know this table keeps every record it does know. The index is what makes a
// repeated request find the outstanding one instead of adding a second.
const workParentCheckDDL = `
CREATE TABLE IF NOT EXISTS sp_work_parent_check (
 id INTEGER PRIMARY KEY AUTOINCREMENT, task_id TEXT NOT NULL, turn_id INTEGER NOT NULL,
 items TEXT NOT NULL, context TEXT NOT NULL, basis TEXT NOT NULL,
 state TEXT NOT NULL, results TEXT NOT NULL DEFAULT '[]',
 conclusion TEXT NOT NULL DEFAULT '', next_action TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '',
 requested_at TEXT NOT NULL, answered_at TEXT, closed_at TEXT,
 notify_lane TEXT NOT NULL, notify_attempt INTEGER NOT NULL DEFAULT 1, notify_ignored INTEGER NOT NULL DEFAULT 0,
 notify_receipt TEXT NOT NULL DEFAULT '', notify_after INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_parent_check_outstanding ON sp_work_parent_check (task_id)
 WHERE state IN ('requested','answered');`

type parentCheckItem struct {
	Check    string `json:"check"`
	Evidence string `json:"evidence_needed"`
}

type parentCheckResult struct {
	Item       int    `json:"item"`
	Outcome    string `json:"outcome"`
	Evidence   string `json:"evidence,omitempty"`
	Limit      string `json:"limit,omitempty"`
	ResumeWhen string `json:"resume_when,omitempty"`
}

type parentCheck struct {
	ID         int64               `json:"check_id"`
	TaskID     string              `json:"task_id"`
	TurnID     int64               `json:"turn_id"`
	Items      []parentCheckItem   `json:"items"`
	Context    string              `json:"context,omitempty"`
	State      string              `json:"state"`
	Results    []parentCheckResult `json:"results"`
	Unverified int                 `json:"unverified_items"`
	Conclusion string              `json:"conclusion,omitempty"`
	NextAction string              `json:"next_action,omitempty"`
	Reason     string              `json:"reason,omitempty"`
	RequestAt  string              `json:"requested_at"`
	AnsweredAt *string             `json:"answered_at,omitempty"`
	ClosedAt   *string             `json:"closed_at,omitempty"`
	Notice     *parentCheckNotice  `json:"notice,omitempty"`

	basis string
}

type parentCheckArgs struct {
	TaskID     string              `json:"task_id"`
	TurnID     int64               `json:"turn_id"`
	Items      []parentCheckItem   `json:"items"`
	Context    string              `json:"context"`
	CheckID    int64               `json:"check_id"`
	AfterID    int64               `json:"after_id"`
	Results    []parentCheckResult `json:"results"`
	Conclusion string              `json:"conclusion"`
	NextAction string              `json:"next_action"`
	Reason     string              `json:"reason"`
}

// parentCheckLanes says which lane may make each call.
var parentCheckLanes = map[string][]string{
	parentCheckRequestTool:  {laneMonitor},
	parentCheckListTool:     {laneMonitor, laneParent},
	parentCheckAnswerTool:   {laneParent},
	parentCheckApplyTool:    {laneMonitor},
	parentCheckWithdrawTool: {laneMonitor},
}

func isParentCheckTool(name string) bool { return parentCheckLanes[name] != nil }

// servesParentChecks is false for a manager with one lane: it can look at
// whatever it needs itself.
func (s *managerWorkDB) servesParentChecks() bool { return s.hasMonitorLane() && s.parentAgent != nil }

func parentCheckDefinitions(lane string) []map[string]any {
	str := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	id := map[string]any{"type": "integer", "minimum": 1}
	object := func(required []string, properties map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
	}
	all := []map[string]any{
		{
			"name": parentCheckRequestTool,
			"description": "Asks the parent chat to verify facts about one task that only it can see, such as what is installed or loaded in that conversation. Use it instead of asking the person to pass something on. " +
				"The request is recorded on the task and the platform wakes the parent as soon as it is free, then wakes you with the answer: end your round, and add no schedule for it. " +
				"One request per task is outstanding at a time. Asking the same thing again returns that request with replayed true. " +
				"It is only for facts. Narrowing what has to be verified, an approval or any other decision is the person's: use " + taskReviewOpenTool + ". The task must be planned or running, and this does not change its status.",
			"inputSchema": object([]string{"task_id", "turn_id", "items"}, map[string]any{
				"task_id": str("The task the facts are needed for."),
				"turn_id": map[string]any{"type": "integer", "minimum": 1, "description": "The turn of that task whose result or request raised the question."},
				"items": map[string]any{"type": "array", "minItems": 1, "maxItems": parentCheckItemMax, "items": object([]string{"check", "evidence_needed"}, map[string]any{
					"check":           str("One fact to verify, naming the exact target: the revision, head, path or skill it is about."),
					"evidence_needed": str("What would settle it, such as the installed revision string or the quoted sentence."),
				})},
				"context": str("What the parent needs to know to understand the request."),
			}),
		},
		{
			"name": parentCheckListTool,
			"description": "Reads parent checks. Without task_id: every check that is still outstanding. With task_id: all of that task's checks, applied and withdrawn ones included. " +
				"state requested means no result exists yet, and notice.state delivered only means the parent took the message, not that it verified anything. state answered carries results the monitor has not applied. " +
				"Pass next_cursor as after_id for the next page. Reading changes nothing.",
			"inputSchema": object([]string{}, map[string]any{"task_id": str("One task's checks."), "after_id": map[string]any{"type": "integer", "minimum": 0}}),
		},
		{
			"name": parentCheckAnswerTool,
			"description": "Returns what you verified for one parent check. Give exactly one result per item, numbered from 1. Verify only with what you may already read or run here: the request grants nothing. " +
				"Report what you observed, never what you expect. An item you could not check is unverified with its limit and what would make it checkable; do not leave the check waiting for it. " +
				"This is not a review answer or an approval, it says nothing for the person, and it does not take the task over: the monitor judges the result. Keep secrets out of the evidence. " +
				"The same answer sent again returns replayed true. A withdrawn check is refused, and then there is nothing left to do.",
			"inputSchema": object([]string{"check_id", "results"}, map[string]any{
				"check_id": id,
				"results": map[string]any{"type": "array", "minItems": 1, "maxItems": parentCheckItemMax, "items": object([]string{"item", "outcome"}, map[string]any{
					"item":        map[string]any{"type": "integer", "minimum": 1, "maximum": parentCheckItemMax},
					"outcome":     map[string]any{"type": "string", "enum": []string{parentCheckConfirmed, parentCheckRefuted, parentCheckUnverified}},
					"evidence":    str("What you observed and where. Required for confirmed and refuted."),
					"limit":       str("Why it could not be verified. Required for unverified."),
					"resume_when": str("What has to change before it can be verified. Required for unverified."),
				})},
			}),
		},
		{
			"name": parentCheckApplyTool,
			"description": "Takes an answered check into your judgement of its task, once. Record what the results mean for the completion criteria and what you do next, then do it with the usual calls. " +
				"The first call answers replayed false; a repeat answers replayed true, and then look for the follow-up you already made before making it again. " +
				"An answer to a request that has since changed or been cancelled is refused and withdrawn. It is also refused while the task is in review or held by the parent. " +
				"It does not complete the task, and unverified items stay unverified.",
			"inputSchema": object([]string{"check_id", "conclusion", "next_action"}, map[string]any{
				"check_id":    id,
				"conclusion":  str("What the results establish for this task, including what is still not verified."),
				"next_action": str("What you do next on this task."),
			}),
		},
		{
			"name":        parentCheckWithdrawTool,
			"description": "Withdraws an outstanding check that is no longer needed or is asking the wrong thing. A later answer to it is refused.",
			"inputSchema": object([]string{"check_id", "reason"}, map[string]any{"check_id": id, "reason": str("Why it is withdrawn.")}),
		},
	}
	offered := []map[string]any{}
	for _, definition := range all {
		if containsString(parentCheckLanes[definition["name"].(string)], lane) {
			offered = append(offered, definition)
		}
	}
	return offered
}

func (a parentCheckArgs) validate(name string) error {
	bad := func(format string, args ...any) error {
		return workFail("invalid_argument", fmt.Sprintf(format, args...))
	}
	filled := func(s string, limit int) bool { return strings.TrimSpace(s) != "" && len(s) <= limit }
	if name == parentCheckListTool {
		if a.TaskID != "" && !workID.MatchString(a.TaskID) || a.AfterID < 0 {
			return bad("task_id must be a task id and after_id a cursor this call returned")
		}
		return nil
	}
	if name == parentCheckRequestTool {
		if !workID.MatchString(a.TaskID) || a.TurnID < 1 {
			return bad("task_id and turn_id must name the task and its turn")
		}
		if len(a.Items) == 0 || len(a.Items) > parentCheckItemMax || len(a.Context) > parentCheckTextMax {
			return bad("name 1..%d items, and keep context within %d characters", parentCheckItemMax, parentCheckTextMax)
		}
		for i, item := range a.Items {
			if !filled(item.Check, parentCheckTextMax) || !filled(item.Evidence, parentCheckTextMax) {
				return bad("item %d needs check and evidence_needed, each 1..%d characters", i+1, parentCheckTextMax)
			}
		}
		return nil
	}
	if a.CheckID < 1 {
		return bad("check_id is required")
	}
	switch name {
	case parentCheckApplyTool:
		if !filled(a.Conclusion, parentCheckEvidenceMax) || !filled(a.NextAction, parentCheckTextMax) {
			return bad("conclusion and next_action are required")
		}
	case parentCheckWithdrawTool:
		if !filled(a.Reason, parentCheckTextMax) {
			return bad("reason is required")
		}
	case parentCheckAnswerTool:
		for _, r := range a.Results {
			if len(r.Evidence) > parentCheckEvidenceMax || len(r.Limit) > parentCheckTextMax || len(r.ResumeWhen) > parentCheckTextMax {
				return bad("item %d is too long: evidence is at most %d characters, limit and resume_when %d", r.Item, parentCheckEvidenceMax, parentCheckTextMax)
			}
			switch r.Outcome {
			case parentCheckConfirmed, parentCheckRefuted:
				if strings.TrimSpace(r.Evidence) == "" {
					return bad("item %d is %s without evidence", r.Item, r.Outcome)
				}
			case parentCheckUnverified:
				if strings.TrimSpace(r.Limit) == "" || strings.TrimSpace(r.ResumeWhen) == "" {
					return bad("item %d is unverified: say its limit and resume_when", r.Item)
				}
			default:
				return bad("item %d has no known outcome", r.Item)
			}
		}
	}
	return nil
}

func (s *managerWorkDB) callParentCheck(ctx context.Context, caller workCaller, name string, raw json.RawMessage) (any, *jsonRPCError) {
	if !s.servesParentChecks() || !containsString(parentCheckLanes[name], caller.lane) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: name + " is not this lane's: a paired manager's monitor requests, applies and withdraws a parent check, and its parent answers one"}
	}
	var args parentCheckArgs
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if len(raw) > 0 {
		if err := decoder.Decode(&args); err != nil {
			return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: name + ": " + err.Error()}
		}
	}
	err := args.validate(name)
	var result any
	if err == nil {
		ctx, cancel := context.WithTimeout(ctx, managerWorkDBCallTimeout)
		defer cancel()
		result, err = s.runParentCheck(ctx, name, args)
	}
	if err != nil {
		var known workError
		if !errors.As(err, &known) {
			s.logger.Info("parent check call failed", "tool", name, "err", err)
			known = workError{"storage_error", "the parent check could not be stored; whether it committed is unknown. Call again with the same arguments to find out"}
		}
		return managerWorkDBToolResult(known, true), nil
	}
	if name != parentCheckListTool {
		select {
		case s.directChanged <- struct{}{}:
		default:
		}
	}
	return managerWorkDBToolResult(result, false), nil
}

func (s *managerWorkDB) runParentCheck(ctx context.Context, name string, a parentCheckArgs) (any, error) {
	db, err := s.handle(ctx)
	if err != nil {
		return nil, err
	}
	var result any
	// A refusal can come with a withdrawal that has to stay, so it is carried
	// out of the transaction instead of rolling it back.
	var refusal error
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		var err error
		now := workClock()
		switch name {
		case parentCheckListTool:
			result, err = listParentChecks(ctx, tx, a)
		case parentCheckRequestTool:
			result, err = requestParentCheck(ctx, tx, a, now)
		default:
			result, refusal, err = settleParentCheck(ctx, tx, name, a, now)
		}
		return err
	})
	if err == nil {
		err = refusal
	}
	return result, err
}

const parentCheckSelect = `SELECT id,task_id,turn_id,items,context,basis,state,results,conclusion,next_action,reason,
 requested_at,answered_at,closed_at,notify_lane,notify_attempt,notify_ignored,notify_receipt,notify_after FROM sp_work_parent_check`

func readParentChecks(ctx context.Context, tx *sql.Tx, where string, args ...any) ([]parentCheck, error) {
	rows, err := tx.QueryContext(ctx, parentCheckSelect+" WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	checks := []parentCheck{}
	for rows.Next() {
		var c parentCheck
		var n parentCheckNotice
		var items, results string
		if err := rows.Scan(&c.ID, &c.TaskID, &c.TurnID, &items, &c.Context, &c.basis, &c.State, &results, &c.Conclusion, &c.NextAction, &c.Reason,
			&c.RequestAt, &c.AnsweredAt, &c.ClosedAt, &n.Lane, &n.Attempt, &n.Ignored, &n.Receipt, &n.after); err != nil {
			return nil, err
		}
		if err := errors.Join(json.Unmarshal([]byte(items), &c.Items), json.Unmarshal([]byte(results), &c.Results)); err != nil {
			return nil, err
		}
		for _, r := range c.Results {
			if r.Outcome == parentCheckUnverified {
				c.Unverified++
			}
		}
		if c.outstanding() {
			c.Notice = n.described()
		}
		checks = append(checks, c)
	}
	return checks, rows.Err()
}

func (c parentCheck) outstanding() bool {
	return c.State == parentCheckRequested || c.State == parentCheckAnswered
}

func parentCheckByID(ctx context.Context, tx *sql.Tx, id int64) (parentCheck, error) {
	found, err := readParentChecks(ctx, tx, "id=?", id)
	if err == nil && len(found) == 0 {
		err = workFail("not_found", "no parent check has that id")
	}
	if err != nil {
		return parentCheck{}, err
	}
	return found[0], nil
}

func listParentChecks(ctx context.Context, tx *sql.Tx, a parentCheckArgs) (any, error) {
	checks, err := readParentChecks(ctx, tx,
		"id>? AND (task_id=? OR (?='' AND state IN ('requested','answered'))) ORDER BY id LIMIT ?",
		a.AfterID, a.TaskID, a.TaskID, parentCheckPage+1)
	if err != nil {
		return nil, err
	}
	page := map[string]any{"checks": checks}
	if len(checks) > parentCheckPage {
		page["checks"], page["next_cursor"] = checks[:parentCheckPage], checks[parentCheckPage-1].ID
	}
	return page, nil
}

// parentCheckBasis is what the task asked for when the check was made: its
// text, its delivery plan and the last thing the person said on it. A different
// basis means the answer is about a request that no longer stands. The task version is not
// used, because the monitor's own status writes move it.
func parentCheckBasis(ctx context.Context, tx *sql.Tx, taskID string) (basis, status string, err error) {
	var description, criteria, plan sql.NullString
	err = tx.QueryRowContext(ctx, "SELECT description,completion_criteria,status,(SELECT plan FROM sp_work_delivery WHERE task_id=t.id) FROM sp_work_tasks t WHERE id=?", taskID).
		Scan(&description, &criteria, &status, &plan)
	if err != nil {
		return "", "", err
	}
	said, _, _, err := latestRequestTurnOf(ctx, tx, taskID)
	return receiptDigest(description.String, criteria.String, plan.String, said), status, err
}

// parentCheckStanding reports why a check is stale, or else why it has to wait.
func parentCheckStanding(ctx context.Context, tx *sql.Tx, c parentCheck) (stale, waits string, err error) {
	basis, status, err := parentCheckBasis(ctx, tx, c.TaskID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "the task was deleted", "", nil
	case err != nil:
		return "", "", err
	case isTerminalWorkStatus(status):
		return "the task is already " + status, "", nil
	case basis != c.basis:
		return "the task's request or completion criteria changed after this was asked", "", nil
	}
	waits, err = parentCheckWaits(ctx, tx, c.TaskID, status)
	return "", waits, err
}

func parentCheckWaits(ctx context.Context, tx *sql.Tx, taskID, status string) (string, error) {
	hold, err := directOf(ctx, tx, taskID)
	switch {
	case err != nil:
		return "", err
	case hold != nil && hold.State == directStateHeld:
		return "the parent lane holds this task and verifies for itself", nil
	case status != workStatusPlanned && status != workStatusRunning:
		return "the task is " + status + ", not planned or running; a review waits for the person's own answer", nil
	}
	return "", nil
}

func withdrawParentCheck(ctx context.Context, tx *sql.Tx, id int64, reason string, now time.Time) error {
	_, err := tx.ExecContext(ctx, "UPDATE sp_work_parent_check SET state=?,reason=?,closed_at=?,notify_lane='' WHERE id=? AND state IN ('requested','answered')",
		parentCheckWithdrawn, reason, workNow(now), id)
	return err
}

func requestParentCheck(ctx context.Context, tx *sql.Tx, a parentCheckArgs, now time.Time) (any, error) {
	basis, status, err := parentCheckBasis(ctx, tx, a.TaskID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, workFail("not_found", "task not found")
	}
	if err != nil {
		return nil, err
	}
	waits, err := parentCheckWaits(ctx, tx, a.TaskID, status)
	if err != nil {
		return nil, err
	}
	if waits != "" {
		return nil, workFail("conflict", "nothing was asked: "+waits)
	}
	var known bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_turns WHERE id=? AND task_id=?)", a.TurnID, a.TaskID).Scan(&known); err != nil {
		return nil, err
	}
	if !known {
		return nil, workFail("not_found", "that turn is not one of this task's")
	}
	open, err := readParentChecks(ctx, tx, "task_id=? AND state IN ('requested','answered')", a.TaskID)
	if err != nil {
		return nil, err
	}
	if len(open) > 0 {
		prior := open[0]
		switch {
		case prior.basis != basis:
			if err := withdrawParentCheck(ctx, tx, prior.ID, "the task's request or completion criteria changed after this was asked", now); err != nil {
				return nil, err
			}
		case receiptDigest(prior.TurnID, prior.Items, prior.Context) == receiptDigest(a.TurnID, a.Items, a.Context):
			return map[string]any{"check": prior, "replayed": true}, nil
		default:
			return nil, workFail("conflict", fmt.Sprintf("check %d is still %s on this task: apply it or withdraw it before asking something else", prior.ID, prior.State))
		}
	}
	items, err := json.Marshal(a.Items)
	if err != nil {
		return nil, err
	}
	inserted, err := tx.ExecContext(ctx, `INSERT INTO sp_work_parent_check(task_id,turn_id,items,context,basis,state,requested_at,notify_lane) VALUES(?,?,?,?,?,?,?,?)`,
		a.TaskID, a.TurnID, string(items), a.Context, basis, parentCheckRequested, workNow(now), laneParent)
	if err != nil {
		return nil, err
	}
	id, err := inserted.LastInsertId()
	if err != nil {
		return nil, err
	}
	if err := touchWorkTask(ctx, tx, a.TaskID, now); err != nil {
		return nil, err
	}
	check, err := parentCheckByID(ctx, tx, id)
	return map[string]any{"check": check, "replayed": false}, err
}

// settleParentCheck answers, applies or withdraws one check.
func settleParentCheck(ctx context.Context, tx *sql.Tx, name string, a parentCheckArgs, now time.Time) (result any, refusal, err error) {
	check, err := parentCheckByID(ctx, tx, a.CheckID)
	if err != nil {
		return nil, nil, err
	}
	refuse := func(format string, args ...any) (any, error, error) {
		return nil, workFail("conflict", fmt.Sprintf(format, args...)), nil
	}
	reply := func(replayed bool) (any, error, error) {
		current, err := parentCheckByID(ctx, tx, check.ID)
		return map[string]any{"check": current, "replayed": replayed}, nil, err
	}
	switch {
	case name == parentCheckAnswerTool && (check.State == parentCheckAnswered || check.State == parentCheckApplied):
		if receiptDigest(check.Results) == receiptDigest(a.Results) {
			return reply(true)
		}
		return refuse("check %d already has an answer, which was kept", check.ID)
	case name == parentCheckApplyTool && check.State == parentCheckApplied:
		if check.Conclusion == a.Conclusion && check.NextAction == a.NextAction {
			return reply(true)
		}
		return refuse("check %d was already applied to task %s: continue from its recorded next_action", check.ID, check.TaskID)
	case name == parentCheckWithdrawTool && check.State == parentCheckWithdrawn:
		return reply(true)
	case !check.outstanding():
		return refuse("check %d was %s (%s), so nothing was stored", check.ID, check.State, check.Reason)
	}
	stale, waits, err := parentCheckStanding(ctx, tx, check)
	if err != nil {
		return nil, nil, err
	}
	if stale != "" && name != parentCheckWithdrawTool {
		if err := withdrawParentCheck(ctx, tx, check.ID, stale, now); err != nil {
			return nil, nil, err
		}
		return refuse("check %d no longer applies and was withdrawn: %s", check.ID, stale)
	}
	switch name {
	case parentCheckWithdrawTool:
		err = withdrawParentCheck(ctx, tx, check.ID, a.Reason, now)
	case parentCheckAnswerTool:
		given := map[int]bool{}
		for _, r := range a.Results {
			given[r.Item] = r.Item >= 1 && r.Item <= len(check.Items)
		}
		if len(a.Results) != len(check.Items) || len(given) != len(check.Items) || containsFalse(given) {
			return nil, workFail("invalid_argument", fmt.Sprintf("give exactly one result for each of the %d items, numbered from 1", len(check.Items))), nil
		}
		var results []byte
		if results, err = json.Marshal(a.Results); err != nil {
			return nil, nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE sp_work_parent_check SET state=?,results=?,answered_at=?,
 notify_lane=?,notify_attempt=notify_attempt+1,notify_ignored=0,notify_receipt='',notify_after=0 WHERE id=?`,
			parentCheckAnswered, string(results), workNow(now), laneMonitor, check.ID)
	case parentCheckApplyTool:
		if check.State != parentCheckAnswered {
			return refuse("check %d has no answer yet; the parent taking the message is not a result", check.ID)
		}
		if waits != "" {
			return refuse("the answer to check %d is kept but not applied: %s", check.ID, waits)
		}
		_, err = tx.ExecContext(ctx, "UPDATE sp_work_parent_check SET state=?,conclusion=?,next_action=?,closed_at=?,notify_lane='' WHERE id=?",
			parentCheckApplied, a.Conclusion, a.NextAction, workNow(now), check.ID)
	}
	if err != nil {
		return nil, nil, err
	}
	if stale == "" {
		if err := touchWorkTask(ctx, tx, check.TaskID, now); err != nil {
			return nil, nil, err
		}
	}
	return reply(false)
}

func containsFalse(m map[int]bool) bool {
	for _, ok := range m {
		if !ok {
			return true
		}
	}
	return false
}
