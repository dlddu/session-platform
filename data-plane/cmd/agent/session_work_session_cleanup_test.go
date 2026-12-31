package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// cleanupPlane stands in for the control plane behind the K3s MCP: which
// sessions exist, what each is doing, and how a delete goes.
type cleanupPlane struct {
	t        *testing.T
	s        *managerWorkDB
	sessions map[string]string
	kinds    map[string]string
	running  map[string]string
	listDown bool
	noList   bool
	deletes  []string
	reads    []string
	onDelete func(id string) (gone bool, refusal string)
}

func newCleanupPlane(t *testing.T) *cleanupPlane {
	t.Helper()
	s, _ := newTestManagerWorkDB(t)
	p := &cleanupPlane{t: t, s: s, sessions: map[string]string{}, kinds: map[string]string{}, running: map[string]string{}}
	p.onDelete = func(string) (bool, string) { return true, "" }
	gateway := httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(gateway.Close)
	s.workerEndpoint = gateway.URL
	mustWork(t, s, "task_list", map[string]any{})
	return p
}

func (p *cleanupPlane) serve(w http.ResponseWriter, r *http.Request) {
	var call struct {
		ID     json.RawMessage
		Params struct {
			Name      string
			Arguments struct{ ID string }
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
		http.Error(w, "invalid call", http.StatusBadRequest)
		return
	}
	answer := func(payload any, isError bool) {
		text, ok := payload.(string)
		if !ok {
			raw, _ := json.Marshal(payload)
			text = string(raw)
		}
		writeJSONRPCResult(w, call.ID, map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}, "isError": isError})
	}
	id := call.Params.Arguments.ID
	switch call.Params.Name {
	case "session_list":
		if p.listDown {
			answer("control plane unavailable", true)
			return
		}
		if p.noList {
			answer(map[string]any{}, false)
			return
		}
		list := []any{}
		for sid, state := range p.sessions {
			kind := p.kinds[sid]
			if kind == "" {
				kind = "codex-task"
			}
			list = append(list, map[string]any{"id": sid, "name": "name-" + sid, "workloadType": kind, "state": state, "createdAt": "2026-12-01T00:00:00Z"})
		}
		answer(map[string]any{"sessions": list}, false)
	case "session_read":
		p.reads = append(p.reads, id)
		page := map[string]any{"session": map[string]any{"id": id}, "payload": ""}
		if state := p.running[id]; state != "" {
			page["turns"] = []any{map[string]any{"ticket": "t", "state": state}}
		}
		answer(page, false)
	case "session_delete":
		p.deletes = append(p.deletes, id)
		gone, refusal := p.onDelete(id)
		if gone {
			delete(p.sessions, id)
		}
		if refusal != "" {
			answer(refusal, true)
			return
		}
		answer(map[string]any{"id": id, "deleted": true}, false)
	default:
		p.t.Errorf("unexpected tool %s", call.Params.Name)
	}
}

func (p *cleanupPlane) task(id, status, sid string) {
	p.t.Helper()
	workExec(p.t, p.s, "INSERT INTO sp_work_tasks (id,session_id,title,status,version) VALUES (?,?,?,?,1)", id, sid, id, status)
}

func (p *cleanupPlane) turn(task, target string, ended any) {
	p.t.Helper()
	workExec(p.t, p.s, "INSERT INTO sp_work_turns (task_id,instruction,requested_at,ended_at) VALUES (?,'do it','2026-12-01T00:00:00Z',?)", task, ended)
	workExec(p.t, p.s, `INSERT INTO sp_work_turn_admin (turn_id,operation_key,operation_target,dispatch_state,dispatched_at)
 VALUES ((SELECT max(id) FROM sp_work_turns),'key',?,'dispatched','2026-12-01T00:00:00Z')`, target)
}

func (p *cleanupPlane) list(args map[string]any) (map[string]any, map[string]map[string]any) {
	p.t.Helper()
	got := mustWork(p.t, p.s, sessionCleanupListTool, args)
	byPair := map[string]map[string]any{}
	for _, raw := range got["sessions"].([]any) {
		one := raw.(map[string]any)
		byPair[one["task_id"].(string)+"/"+one["session_id"].(string)] = one
	}
	return got, byPair
}

func (p *cleanupPlane) remove(task, sid string) (map[string]any, string) {
	p.t.Helper()
	return workCall(p.t, p.s, sessionCleanupDeleteTool, map[string]any{"task_id": task, "session_id": sid, "evidence": "PR #1 에 푸시됨"})
}

func (p *cleanupPlane) refused(task, sid, why string) {
	p.t.Helper()
	before := len(p.deletes)
	got, code := p.remove(task, sid)
	if code != "conflict" || !strings.Contains(workRefusal(got), why) {
		p.t.Fatalf("delete %s/%s = %q %v, want a conflict saying %q", task, sid, code, got, why)
	}
	if len(p.deletes) != before {
		p.t.Fatalf("a refused deletion reached the control plane: %v", p.deletes)
	}
}

func setWorkClock(t *testing.T, now time.Time) {
	t.Helper()
	before := workClock
	workClock = func() time.Time { return now }
	t.Cleanup(func() { workClock = before })
}

// 검증 AC: AC-N24
func TestAFinishedTasksSessionsWaitForCleanup(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions = map[string]string{"first": "snapshot", "second": "snapshot", "live": "active", "cancelled": "snapshot", "stray": "snapshot"}
	newWorkTask(t, p.s, "stopped", "create", map[string]any{"session_id": "cancelled"})
	if _, got := p.list(map[string]any{}); len(got) != 0 {
		t.Fatalf("an unfinished task's session is listed: %v", got)
	}
	mustWork(t, p.s, "task_put", map[string]any{"id": "stopped", "request_id": "stop", "expected_version": taskVersionOf(t, p.s, "stopped"),
		"task": map[string]any{"session_id": "cancelled", "title": "t", "description": "d", "completion_criteria": "PR 이 머지되면 끝", "status": "cancelled"}})

	p.task("done", "completed", "second")
	p.turn("done", "session/first", "2026-12-01T01:00:00Z")
	p.turn("done", "https://example.com/pr/1", "2026-12-01T01:00:00Z")
	p.turn("done", "already-gone", "2026-12-01T01:00:00Z")
	p.task("busy", "running", "live")

	page, got := p.list(map[string]any{"include_unlinked": true})
	if len(got) != 3 || got["done/first"] == nil || got["done/second"] == nil || got["stopped/cancelled"] == nil {
		t.Fatalf("listed %v, want both sessions of the completed task and the cancelled task's", got)
	}
	for pair, one := range got {
		if one["state"] != cleanupPending || one["blocked_by"] != nil {
			t.Errorf("%s = %v, want pending with nothing in the way", pair, one)
		}
	}
	unlinked := page["unlinked"].([]any)
	if len(unlinked) != 1 || unlinked[0].(map[string]any)["id"] != "stray" {
		t.Fatalf("unlinked = %v, want the one session no task names", unlinked)
	}

	seen := map[string]bool{}
	args := map[string]any{"limit": 1}
	for range 4 {
		page, one := p.list(args)
		for pair := range one {
			seen[pair] = true
		}
		next, more := page["next_cursor"].(map[string]any)
		if !more {
			break
		}
		args = map[string]any{"limit": 1, "after_id": next["after_id"], "after_session_id": next["after_session_id"]}
	}
	if len(seen) != 3 {
		t.Fatalf("paging one at a time saw %v", seen)
	}
}

// 검증 AC: AC-N24
func TestDeletingAFinishedSessionIsConfirmedByTheList(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions["worker"] = "snapshot"
	p.task("done", "completed", "worker")
	got, code := p.remove("done", "worker")
	if code != "" || got["state"] != cleanupDone || len(p.deletes) != 1 {
		t.Fatalf("delete = %q %v (%v)", code, got, p.deletes)
	}
	if len(p.reads) != 0 {
		t.Fatalf("a snapshot was read: %v", p.reads)
	}
	task := mustWork(t, p.s, "task_get", map[string]any{"id": "done"})
	kept := task["session_cleanup"].([]any)[0].(map[string]any)
	if kept["state"] != cleanupDone || kept["evidence"] != "PR #1 에 푸시됨" || kept["deleted_at"] == nil {
		t.Fatalf("the task does not say what became of its session: %v", kept)
	}
	if status := task["task"].(map[string]any); status["status"] != "completed" || status["version"].(float64) != 1 {
		t.Fatalf("cleaning up moved the task: %v", status)
	}
	if got, code := p.remove("done", "worker"); code != "" || got["state"] != cleanupDone || len(p.deletes) != 1 {
		t.Fatalf("repeating a finished deletion = %q %v (%v)", code, got, p.deletes)
	}
	if _, got := p.list(map[string]any{}); len(got) != 0 {
		t.Fatalf("a deleted session is still listed: %v", got)
	}
	// session_recover brings a session back under its old id.
	p.sessions["worker"] = "snapshot"
	if _, got := p.list(map[string]any{}); got["done/worker"]["state"] != cleanupPending {
		t.Fatalf("a recovered session is not listed again: %v", got)
	}
}

// 검증 AC: AC-N24
func TestAFailedDeletionStaysPendingAndIsCounted(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions["worker"] = "snapshot"
	p.task("done", "completed", "worker")
	p.onDelete = func(string) (bool, string) { return false, "session is locked" }
	for want := 1; want <= 3; want++ {
		if got, code := p.remove("done", "worker"); code != "conflict" || !strings.Contains(workRefusal(got), "session is locked") {
			t.Fatalf("delete = %q %v", code, got)
		}
		_, got := p.list(map[string]any{})
		if one := got["done/worker"]; one["state"] != cleanupPending || one["failed_attempts"].(float64) != float64(want) || !strings.Contains(one["last_error"].(string), "session is locked") {
			t.Fatalf("after %d failures: %v", want, one)
		}
	}
	// The reply was lost, but the session is gone: the list decides.
	p.onDelete = func(string) (bool, string) { return true, "gateway timeout" }
	if got, code := p.remove("done", "worker"); code != "" || got["state"] != cleanupDone {
		t.Fatalf("delete with a lost reply = %q %v", code, got)
	}
	row := workRow(t, p.s, "SELECT failed_attempts AS n,last_error AS e FROM sp_work_session_cleanup")
	if row["n"].(int64) != 0 || row["e"] != "" {
		t.Fatalf("a finished cleanup keeps its failures: %v", row)
	}
}

// 검증 AC: AC-N24
func TestAnUnconfirmedDeletionIsSettledByTheNextList(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions["worker"] = "snapshot"
	p.task("done", "completed", "worker")
	p.onDelete = func(string) (bool, string) { p.listDown = true; return true, "" }
	if got, code := p.remove("done", "worker"); code != "" || got["state"] != cleanupPending {
		t.Fatalf("delete without a readable list = %q %v", code, got)
	}
	wantWorkCode(t, p.s, sessionCleanupListTool, map[string]any{}, "conflict")
	p.listDown, p.noList = false, true
	wantWorkCode(t, p.s, sessionCleanupListTool, map[string]any{}, "conflict")
	if row := workRow(t, p.s, "SELECT state AS s FROM sp_work_session_cleanup"); row["s"] != cleanupPending {
		t.Fatalf("an unreadable list settled a deletion: %v", row)
	}
	p.noList = false
	p.list(map[string]any{})
	if row := workRow(t, p.s, "SELECT state AS s FROM sp_work_session_cleanup"); row["s"] != cleanupDone {
		t.Fatalf("the list did not settle the deletion: %v", row)
	}
}

// 검증 AC: AC-N24
func TestASessionStillNeededIsNotDeleted(t *testing.T) {
	p := newCleanupPlane(t)
	for _, sid := range []string{"shared", "kept", "open", "marked", "bound"} {
		p.sessions[sid] = "snapshot"
	}
	p.task("a-live", "running", "other")
	p.turn("a-live", "shared", "2026-12-01T01:00:00Z")
	p.task("b-shared", "completed", "shared")
	p.refused("b-shared", "shared", "a-live still uses")
	if _, got := p.list(map[string]any{}); !strings.Contains(got["b-shared/shared"]["blocked_by"].(string), "a-live still uses") {
		t.Fatalf("the list does not say what is in the way: %v", got)
	}
	workExec(t, p.s, "UPDATE sp_work_tasks SET status='review' WHERE id='a-live'")
	p.refused("b-shared", "shared", "a-live still uses")

	p.task("c-keeps", "completed", "kept")
	p.task("d-shares", "completed", "kept")
	mustWork(t, p.s, sessionCleanupRetainTool, map[string]any{"task_id": "c-keeps", "session_id": "kept", "reason": "미푸시 커밋"})
	p.refused("d-shares", "kept", "c-keeps keeps this session")

	p.task("e-open", "cancelled", "open")
	p.turn("e-open", "session/open", nil)
	p.refused("e-open", "open", "has not ended")
	workExec(t, p.s, "UPDATE sp_work_turn_admin SET worker_ended_at='2026-12-01T01:00:00Z' WHERE operation_target='session/open'")
	if got, code := p.remove("e-open", "open"); code != "" || got["state"] != cleanupDone {
		t.Fatalf("a cancelled task's ended session = %q %v", code, got)
	}

	p.task("f-marked", "completed", "marked")
	workExec(t, p.s, "INSERT INTO sp_work_session_hold VALUES ('f-marked','marked','completed',1,0,'2026-12-01T00:00:00Z')")
	p.refused("f-marked", "marked", "old mark to keep")

	if got, code := p.remove("f-marked", "bound"); code != "not_found" {
		t.Fatalf("a session no record ties to the task = %q %v", code, got)
	}
	p.task("g-self", "completed", "manager")
	t.Setenv(sessionIDEnv, "manager")
	p.refused("g-self", "manager", "own session")
}

// 검증 AC: AC-N24
func TestARunningSessionIsNotDeleted(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions["worker"], p.sessions["shell"] = "active", "active"
	p.kinds["shell"] = "shell"
	p.task("done", "completed", "worker")
	p.task("shelled", "completed", "shell")
	p.running["worker"] = turnTicketRunning
	p.refused("done", "worker", "running a turn")
	p.refused("shelled", "shell", "does not say whether it is busy")
	p.running["worker"] = ""
	if got, code := p.remove("done", "worker"); code != "" || got["state"] != cleanupDone {
		t.Fatalf("a resting session = %q %v", code, got)
	}
}

// 검증 AC: AC-N24
func TestAKeptSessionComesBackToTheList(t *testing.T) {
	p := newCleanupPlane(t)
	now := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	setWorkClock(t, now)
	p.sessions["worker"], p.sessions["dated"] = "snapshot", "snapshot"
	p.task("done", "completed", "worker")
	p.task("later", "completed", "dated")
	p.task("busy", "running", "worker-2")
	keep := func(task, sid, at string) (map[string]any, string) {
		args := map[string]any{"task_id": task, "session_id": sid, "reason": "PR 후속", "recheck_when": "PR 머지"}
		if at != "" {
			args["recheck_at"] = at
		}
		return workCall(t, p.s, sessionCleanupRetainTool, args)
	}
	if got, code := keep("done", "worker", ""); code != "" || got["recheck_at"] != "2027-01-01T00:00:00Z" {
		t.Fatalf("keep without a time = %q %v, want seven days", code, got)
	}
	if got, code := keep("later", "dated", "2026-12-26T09:00:00+09:00"); code != "" || got["recheck_at"] != "2026-12-26T00:00:00Z" {
		t.Fatalf("keep until a time = %q %v", code, got)
	}
	if _, code := keep("later", "dated", "2026-12-24T00:00:00Z"); code != "invalid_argument" {
		t.Fatalf("a past recheck_at = %q", code)
	}
	if _, code := keep("busy", "worker-2", ""); code != "conflict" {
		t.Fatalf("keeping an unfinished task's session = %q", code)
	}
	if _, code := keep("done", "stranger", ""); code != "not_found" {
		t.Fatalf("keeping an unrelated session = %q", code)
	}
	if _, got := p.list(map[string]any{}); len(got) != 0 {
		t.Fatalf("kept sessions are listed before their time: %v", got)
	}
	if _, got := p.list(map[string]any{"include_retained": true}); len(got) != 2 || got["done/worker"]["reason"] != "PR 후속" {
		t.Fatalf("include_retained = %v", got)
	}
	setWorkClock(t, now.Add(24*time.Hour))
	if _, got := p.list(map[string]any{}); len(got) != 1 || got["later/dated"]["state"] != cleanupRetained {
		t.Fatalf("a day later = %v, want the dated one back", got)
	}
	setWorkClock(t, now.Add(7*24*time.Hour))
	if _, got := p.list(map[string]any{}); len(got) != 2 {
		t.Fatalf("a week later = %v, want both back", got)
	}
}

// 검증 AC: AC-N24
func TestSessionCleanupBelongsToTheMonitor(t *testing.T) {
	p := newCleanupPlane(t)
	p.sessions["worker"] = "snapshot"
	p.task("done", "completed", "worker")
	parent, monitor := laneCaller(laneParent, "parent-run"), laneCaller(laneMonitor, "monitor-run")
	parentTools, monitorTools := laneNames(t, p.s, parent), laneNames(t, p.s, monitor)
	if !containsString(parentTools, sessionCleanupListTool) {
		t.Error("the parent cannot read what is left to clean up")
	}
	for _, name := range []string{sessionCleanupDeleteTool, sessionCleanupRetainTool} {
		if containsString(parentTools, name) || !containsString(monitorTools, name) {
			t.Errorf("%s: offered to the parent %v, to the monitor %v", name, containsString(parentTools, name), containsString(monitorTools, name))
		}
	}
	args := map[string]any{"task_id": "done", "session_id": "worker", "evidence": "e"}
	resp := managerWorkDBCall(t, managerWorkDBLaneHandler(p.s, parent), "tools/call", map[string]any{"name": sessionCleanupDeleteTool, "arguments": args})
	if resp.Error == nil || len(p.deletes) != 0 {
		t.Fatalf("the parent lane deleted a session: %+v %v", resp, p.deletes)
	}
	workExec(t, p.s, `INSERT INTO sp_work_direct (task_id,generation,selection_id,holder_lane,holder_incarnation,basis,version,state,opened_at)
 VALUES ('done',1,'pick','parent','parent-run','b',1,'held','2026-12-01T00:00:00Z')`)
	if got, _ := laneTool(t, p.s, monitor, sessionCleanupDeleteTool, args); !strings.Contains(workRefusal(got), "parent lane holds it") || len(p.deletes) != 0 {
		t.Fatalf("the monitor deleted a session of the parent's task: %v %v", got, p.deletes)
	}
}
