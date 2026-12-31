package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// followWorkers is the session platform as the sidecar reaches it: a list of
// sessions with their states, and a write an archived session refuses.
type followWorkers struct {
	mu       sync.Mutex
	states   map[string]string
	listDown bool
	writes   []map[string]any
}

func newFollowWorkers(t *testing.T, db *managerWorkDB) *followWorkers {
	t.Helper()
	p := &followWorkers{states: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			ID     json.RawMessage
			Params struct {
				Name      string
				Arguments map[string]any
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
			http.Error(w, "invalid call", http.StatusBadRequest)
			return
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		answer := func(payload any, isError bool) {
			raw, _ := json.Marshal(payload)
			writeJSONRPCResult(w, call.ID, map[string]any{"content": []any{map[string]any{"type": "text", "text": string(raw)}}, "isError": isError})
		}
		id, _ := call.Params.Arguments["id"].(string)
		switch call.Params.Name {
		case "session_list":
			if p.listDown {
				answer("control plane unavailable", true)
				return
			}
			list := []any{}
			for sid, state := range p.states {
				list = append(list, map[string]any{"id": sid, "workloadType": "codex-task", "state": state})
			}
			answer(map[string]any{"sessions": list}, false)
		case "session_write":
			if p.states[id] != "active" {
				answer("session is a snapshot", true)
				return
			}
			p.writes = append(p.writes, call.Params.Arguments)
			answer(map[string]any{"session": map[string]any{"id": id}, "ticket": fmt.Sprintf("worker-%d", len(p.writes)),
				"accepted_seq": len(p.writes), "turn_key": call.Params.Arguments[turnKeyParam]}, false)
		default:
			t.Errorf("unexpected worker tool %s", call.Params.Name)
		}
	}))
	t.Cleanup(srv.Close)
	db.workerEndpoint = srv.URL
	return p
}

func (p *followWorkers) set(id, state string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.states[id] = state
}

func (p *followWorkers) state(id string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.states[id]
}

func (p *followWorkers) wrote() []map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]map[string]any(nil), p.writes...)
}

func followTask(t *testing.T, db *managerWorkDB, sidecar *httptest.Server, id, worker string) int64 {
	t.Helper()
	noticeTestTask(t, db, id, "review")
	workExec(t, db, "UPDATE sp_work_tasks SET session_id=? WHERE id=?", worker, id)
	code, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "answer-" + id, "task_id": id, "text": "진행해 주세요", "author": "user-1"})
	if code != http.StatusCreated {
		t.Fatalf("storing = %d: %v", code, answer)
	}
	return noticeStoredTurnID(t, answer)
}

func followPass(t *testing.T, db *managerWorkDB) {
	t.Helper()
	if err := db.followAnswers(context.Background(), workClock()); err != nil {
		t.Fatal(err)
	}
}

var promptTurn = regexp.MustCompile(`task_id=(\S+) turn_id=(\d+) delivery=(\S+)`)

// scriptedMonitor does what the skill says with each prompt: take the turn, ask
// for a restore when the worker is a snapshot and return, and hand the turn
// over once when the worker is up and nothing is on record.
type scriptedMonitor struct {
	t       *testing.T
	mcp     string
	workers *followWorkers
	restore time.Duration

	mu     sync.Mutex
	tokens map[int64]string
	seen   []string
}

func (m *scriptedMonitor) deliveries() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.seen...)
}

func (m *scriptedMonitor) write(name, request, task string, turn int64, more map[string]any) map[string]any {
	state := mcpCall(m.t, m.mcp, "task_get", map[string]any{"id": task})
	args := map[string]any{"task_id": task, "turn_id": turn, "request_id": request,
		"expected_version":      int64(state["task"].(map[string]any)["version"].(float64)),
		"expected_turn_version": int64(state["turn_version"].(float64))}
	for k, v := range more {
		args[k] = v
	}
	got := mcpCall(m.t, m.mcp, name, args)
	if failure, _ := got["error"].(string); failure != "" {
		m.t.Errorf("%s: %s", name, failure)
	}
	return got
}

func (m *scriptedMonitor) run(prompt string, opts runnerOptions) {
	defer func() { _, _ = io.WriteString(opts.Stdout, "pass over\n") }()
	var task, delivery string
	var turn int64
	if named := promptTurn.FindStringSubmatch(prompt); named != nil {
		task, delivery = named[1], named[3]
		turn, _ = strconv.ParseInt(named[2], 10, 64)
	} else {
		// The regular round finds the same turn in the records.
		task, delivery = "work", "round"
	}
	m.mu.Lock()
	m.seen = append(m.seen, delivery)
	m.mu.Unlock()
	page := mcpCall(m.t, m.mcp, "turn_list", map[string]any{"task_id": task, "open": true})
	var open map[string]any
	for _, one := range page["turns"].([]any) {
		one := one.(map[string]any)
		if one["request"] != nil && (turn == 0 || int64(one["id"].(float64)) == turn) {
			open, turn = one, int64(one["id"].(float64))
		}
	}
	if open == nil || open["session_seq"] != nil {
		return
	}
	if open["started_at"] == nil {
		taken := m.write("turn_patch", fmt.Sprintf("take-%d", turn), task, turn, map[string]any{
			"turn": map[string]any{"started_at": "2026-12-31T00:00:00Z", "instruction": "남은 일을 이어서 하라"}})
		m.mu.Lock()
		m.tokens[turn], _ = taken["claim_token"].(string)
		m.mu.Unlock()
	} else if strings.HasPrefix(delivery, "notice-") {
		return
	}
	if m.workers.state("worker") != "active" {
		// session_restore answered pending, and the turn does not wait for it.
		time.AfterFunc(m.restore, func() { m.workers.set("worker", "active") })
		return
	}
	m.mu.Lock()
	token := m.tokens[turn]
	m.mu.Unlock()
	m.write("turn_dispatch", fmt.Sprintf("intend-%d", turn), task, turn, map[string]any{
		"dispatch_state": dispatchIntended, "operation_target": "worker", "operation_key": fmt.Sprintf("resume-%d", turn), "claim_token": token})
	sent := mcpCall(m.t, m.mcp, turnSendTool, map[string]any{"task_id": task, "turn_id": turn, "claim_token": token})
	if failure, _ := sent["error"].(string); failure != "" {
		m.t.Errorf("turn_send: %s", failure)
	}
}

// followBench is a real lane pair, a real manager work DB and the real answer
// route and send path. No scheduler runs in it, so nothing here can be the
// standing round unless a test writes one.
func followBench(t *testing.T, worker string) (*managerWorkDB, *httptest.Server, *httptest.Server, *followWorkers, *scriptedMonitor) {
	t.Helper()
	db, err := newManagerWorkDB(t.TempDir(), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sidecar := httptest.NewServer(withManagerWorkDBMCP(http.NotFoundHandler(), db))
	t.Cleanup(sidecar.Close)
	mcp, err := managerWorkDBLaneMCPURL(sidecar.URL+managerWorkDBMCPPath, laneMonitor, "monitor-run-1")
	if err != nil {
		t.Fatal(err)
	}
	workers := newFollowWorkers(t, db)
	workers.set("worker", worker)
	script := &scriptedMonitor{t: t, mcp: mcp, workers: workers, restore: 300 * time.Millisecond, tokens: map[int64]string{}}
	runner := &lanePairRunner{onMonitor: script.run, onParent: func(runnerOptions) { t.Error("the parent lane was given a prompt") }}
	_, monitor, srv := newLanePairTestServer(t, runner)
	runner.monitorDir = monitor.stateDir
	db.monitorLane = newMonitorLaneClient(srv.URL + managerLanePathPrefix + "/write")
	return db, sidecar, srv, workers, script
}

func startFollow(t *testing.T, db *managerWorkDB) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); db.runAnswerFollow(ctx, 50*time.Millisecond) }()
	t.Cleanup(func() { stop(); <-done })
}

func followUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("never happened: " + what)
}

// TestWithoutTheFollowARestoredWorkersAnswerIsLeftBehind is the reported delay:
// the answer is stored, the notice is read, the restore finishes, and nothing
// reaches the worker until a round happens to run.
func TestWithoutTheFollowARestoredWorkersAnswerIsLeftBehind(t *testing.T) {
	db, sidecar, srv, workers, script := followBench(t, "snapshot")
	followTask(t, db, sidecar, "work", "worker")
	followUntil(t, "the restore", func() bool { return workers.state("worker") == "active" })
	time.Sleep(time.Second)
	if got := workers.wrote(); len(got) != 0 {
		t.Fatalf("the worker was given %v", got)
	}
	laneWrite(t, srv, managerLanePathPrefix, roundPrompt())
	followUntil(t, "the round's hand-over", func() bool { return len(workers.wrote()) == 1 })
	if got := script.deliveries(); len(got) != 2 || got[1] != "round" {
		t.Errorf("the monitor was given %v", got)
	}
}

// TestAnAnswerResumesWhenItsRestoredWorkerComesUp is the same case with the
// loop: the worker gets the turn once, with no round, and a round afterwards
// does not send it again.
func TestAnAnswerResumesWhenItsRestoredWorkerComesUp(t *testing.T) {
	db, sidecar, srv, workers, script := followBench(t, "snapshot")
	startFollow(t, db)
	turn := followTask(t, db, sidecar, "work", "worker")
	followUntil(t, "the hand-over", func() bool { return len(workers.wrote()) == 1 })
	laneWrite(t, srv, managerLanePathPrefix, roundPrompt())
	followUntil(t, "the round", func() bool { return len(script.deliveries()) >= 3 })
	time.Sleep(500 * time.Millisecond)
	if got := workers.wrote(); len(got) != 1 || got[0]["id"] != "worker" || !strings.HasPrefix(got[0][turnKeyParam].(string), fmt.Sprintf("turn-%d-", turn)) {
		t.Errorf("the worker was given %v, want this turn once", got)
	}
	if got, want := script.deliveries(), []string{answerNoticeID(turn), answerResumeID(turn), "round"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the monitor was given %v, want %v", got, want)
	}
}

// TestAnAnswerWhoseWorkerIsUpIsHandedOverByTheNotice: nothing is added to the
// case that already worked.
func TestAnAnswerWhoseWorkerIsUpIsHandedOverByTheNotice(t *testing.T) {
	db, sidecar, _, workers, script := followBench(t, "active")
	startFollow(t, db)
	followTask(t, db, sidecar, "work", "worker")
	followUntil(t, "the hand-over", func() bool { return len(workers.wrote()) == 1 })
	time.Sleep(500 * time.Millisecond)
	if got := script.deliveries(); len(got) != 1 || len(workers.wrote()) != 1 {
		t.Errorf("the monitor was given %v and the worker %v", got, workers.wrote())
	}
}

func followStub(t *testing.T) (*managerWorkDB, *httptest.Server, *stubLane, *followWorkers) {
	t.Helper()
	db, sidecar, lane := newNoticeTestSlot(t)
	return db, sidecar, lane, newFollowWorkers(t, db)
}

func wantPrompts(t *testing.T, lane *stubLane, want ...string) {
	t.Helper()
	got := []string{}
	for _, prompt := range lane.took() {
		named := promptTurn.FindStringSubmatch(prompt)
		if named == nil {
			t.Fatalf("a prompt names no turn:\n%s", prompt)
		}
		got = append(got, named[3])
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the lane was given %v, want %v", got, want)
	}
}

func laneSays(lane *stubLane, state string) { lane.set(func(l *stubLane) { l.ticketState = state }) }

// TestTheFollowWaitsForTheLaneAndTheWorker: nothing is sent while the notice is
// queued or running, nor while the worker is down, and one coming up is one
// prompt. A turn left waiting with its worker up all along is not asked about.
func TestTheFollowWaitsForTheLaneAndTheWorker(t *testing.T) {
	db, sidecar, lane, workers := followStub(t)
	workers.set("w1", "snapshot")
	workers.set("w2", "idle")
	down := followTask(t, db, sidecar, "down", "w1")
	up := followTask(t, db, sidecar, "up", "w2")
	first := []string{answerNoticeID(down), answerNoticeID(up)}
	for _, state := range []string{turnTicketQueued, turnTicketRunning, turnTicketDone} {
		laneSays(lane, state)
		followPass(t, db)
		wantPrompts(t, lane, first...)
	}
	workers.set("w1", "active")
	followPass(t, db)
	wantPrompts(t, lane, append(first, answerResumeID(down))...)
	for i := 0; i < 3; i++ {
		followPass(t, db)
	}
	wantPrompts(t, lane, append(first, answerResumeID(down))...)
}

// TestTheFollowQueuesBehindABusyLane: the worker came up while the notice's own
// turn was still running, and the prompt goes out on the first pass after it.
func TestTheFollowQueuesBehindABusyLane(t *testing.T) {
	db, sidecar, lane, workers := followStub(t)
	workers.set("w", "snapshot")
	turn := followTask(t, db, sidecar, "work", "w")
	laneSays(lane, turnTicketRunning)
	followPass(t, db)
	workers.set("w", "active")
	followPass(t, db)
	wantPrompts(t, lane, answerNoticeID(turn))
	laneSays(lane, turnTicketDone)
	followPass(t, db)
	wantPrompts(t, lane, answerNoticeID(turn), answerResumeID(turn))
}

func TestANoticeTheLaneNeverReadIsSentAgain(t *testing.T) {
	t.Run("refused", func(t *testing.T) {
		db, sidecar, lane, workers := followStub(t)
		workers.set("w", "active")
		lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
		turn := followTask(t, db, sidecar, "work", "w")
		followPass(t, db)
		wantPrompts(t, lane)
		lane.set(func(l *stubLane) { l.refusal = 0 })
		followPass(t, db)
		followPass(t, db)
		wantPrompts(t, lane, answerNoticeID(turn))
	})
	t.Run("the lane restarted with it queued", func(t *testing.T) {
		db, sidecar, lane, workers := followStub(t)
		workers.set("w", "active")
		turn := followTask(t, db, sidecar, "work", "w")
		laneSays(lane, turnTicketUnknownRun)
		followPass(t, db)
		laneSays(lane, turnTicketQueued)
		followPass(t, db)
		wantPrompts(t, lane, answerNoticeID(turn), answerNoticeID(turn))
	})
	t.Run("the lane restarted after taking the turn", func(t *testing.T) {
		db, sidecar, lane, workers := followStub(t)
		workers.set("w", "active")
		turn := followTask(t, db, sidecar, "work", "w")
		noticeTakeTurn(t, db, "work", turn, "take")
		laneSays(lane, turnTicketUnknownRun)
		followPass(t, db)
		wantPrompts(t, lane, answerNoticeID(turn), answerResumeID(turn))
	})
}

// TestARestartedSidecarFollowsWhatTheRecordsLeaveOpen: the new process has only
// the turns, and each open one is told once.
func TestARestartedSidecarFollowsWhatTheRecordsLeaveOpen(t *testing.T) {
	db, sidecar, lane, workers := followStub(t)
	workers.set("w", "active")
	unread := followTask(t, db, sidecar, "unread", "w")
	taken := followTask(t, db, sidecar, "taken", "w")
	noticeTakeTurn(t, db, "taken", taken, "take")
	old := followTask(t, db, sidecar, "old", "w")
	workExec(t, db, "UPDATE sp_work_turns SET requested_at='2026-01-01T00:00:00Z' WHERE id=?", old)
	before := len(lane.took())

	next, err := newManagerWorkDB(filepath.Dir(db.path), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { next.Close() })
	next.monitorLane, next.workerEndpoint = db.monitorLane, db.workerEndpoint
	laneSays(lane, turnTicketDone)
	for i := 0; i < 3; i++ {
		followPass(t, next)
	}
	got := lane.took()[before:]
	if len(got) != 2 || !strings.Contains(got[0], "delivery="+answerNoticeID(unread)) || !strings.Contains(got[1], "delivery="+answerResumeID(taken)) {
		t.Fatalf("the restarted sidecar sent %v", got)
	}
}

// TestTheFollowLeavesWhatIsNotTheMonitorsToResume: each row is a turn that must
// not be asked about even though its worker went down and came up.
func TestTheFollowLeavesWhatIsNotTheMonitorsToResume(t *testing.T) {
	cases := map[string]func(*testing.T, *managerWorkDB, int64){
		"back in review": func(t *testing.T, db *managerWorkDB, _ int64) {
			workExec(t, db, "UPDATE sp_work_tasks SET status='review' WHERE id='work'")
		},
		"ended": func(t *testing.T, db *managerWorkDB, turn int64) {
			workExec(t, db, "UPDATE sp_work_turns SET ended_at='2026-12-31T00:00:00Z' WHERE id=?", turn)
		},
		"already handed over": func(t *testing.T, db *managerWorkDB, turn int64) {
			workExec(t, db, "INSERT INTO sp_work_turn_admin (turn_id,operation_key,operation_target,dispatch_state,dispatched_at,ticket) VALUES (?,'k','w','intended','2026-12-31T00:00:00Z','t')", turn)
		},
		"handed over on a later turn": func(t *testing.T, db *managerWorkDB, _ int64) {
			workExec(t, db, "INSERT INTO sp_work_turns (task_id,instruction,requested_at,session_seq) VALUES ('work','rest','2026-12-31T00:00:00Z',3)")
		},
		"held by the parent": func(t *testing.T, db *managerWorkDB, _ int64) {
			workExec(t, db, `INSERT INTO sp_work_direct (task_id,selection_id,holder_lane,holder_incarnation,basis,generation,version,state,opened_at)
			 VALUES ('work','pick','parent','p1','{}',1,1,'held','2026-12-31T00:00:00Z')`)
		},
		"given to the parent as an event": func(t *testing.T, db *managerWorkDB, turn int64) {
			workExec(t, db, `INSERT INTO sp_work_direct_event (task_id,generation,turn_id,result_turn,user_turn,kind,detail)
			 VALUES ('work',1,?,0,0,'review_answer','answer-work')`, turn)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			db, sidecar, lane, workers := followStub(t)
			workers.set("w", "snapshot")
			turn := followTask(t, db, sidecar, "work", "w")
			laneSays(lane, turnTicketDone)
			followPass(t, db)
			change(t, db, turn)
			workers.set("w", "active")
			followPass(t, db)
			followPass(t, db)
			wantPrompts(t, lane, answerNoticeID(turn))
		})
	}
}

// TestTheFollowKeepsToItsGap: a store that has committed and not yet sent its
// own notice is not sent one from here, and an unreadable session list is not
// read as every worker being down.
func TestTheFollowKeepsToItsGap(t *testing.T) {
	db, sidecar, lane, workers := followStub(t)
	workers.set("w", "active")
	turn := followTask(t, db, sidecar, "work", "w")
	db.answers.forget(db.answers.known(), nil)
	db.answers.beginStore("work")
	followPass(t, db)
	wantPrompts(t, lane, answerNoticeID(turn))
	db.answers.noticed(turn, "run1-1")
	db.answers.endStore("work")

	laneSays(lane, turnTicketDone)
	workers.mu.Lock()
	workers.listDown = true
	workers.mu.Unlock()
	if err := db.followAnswers(context.Background(), workClock()); err == nil {
		t.Error("an unreadable session list was not reported")
	}
	workers.mu.Lock()
	workers.listDown = false
	workers.mu.Unlock()
	followPass(t, db)
	wantPrompts(t, lane, answerNoticeID(turn))
}

// TestTheFollowSendsNothingForWhatWasNotStored: words that never became an
// answer — a draft, a store that failed, a choice from a review the task has
// moved past — leave nothing to follow, and the app resending a stored one adds
// nothing.
func TestTheFollowSendsNothingForWhatWasNotStored(t *testing.T) {
	db, sidecar, lane, workers := followStub(t)
	workers.set("w", "active")
	noticeTestTask(t, db, "work", "review")
	workExec(t, db, "UPDATE sp_work_tasks SET session_id='w' WHERE id='work'")
	followPass(t, db)
	stale := int64(1 << 40)
	for name, body := range map[string]map[string]any{
		"empty":   {"id": "r1", "task_id": "work", "text": "  ", "author": "user-1"},
		"missing": {"id": "r2", "task_id": "nosuchtask", "text": "네", "author": "user-1"},
		"stale":   {"id": "r3", "task_id": "work", "text": "네", "author": "user-1", "choice_turn_id": stale},
	} {
		if code, answer := storeReviewAnswerOverHTTP(t, sidecar, body); code < 400 {
			t.Errorf("%s was stored: %d %v", name, code, answer)
		}
		followPass(t, db)
	}
	wantPrompts(t, lane)

	body := map[string]any{"id": "r4", "task_id": "work", "text": "네", "author": "user-1"}
	_, answer := storeReviewAnswerOverHTTP(t, sidecar, body)
	turn := noticeStoredTurnID(t, answer)
	laneSays(lane, turnTicketDone)
	for i := 0; i < 3; i++ {
		if code, _ := storeReviewAnswerOverHTTP(t, sidecar, body); code != http.StatusOK {
			t.Errorf("the resend = %d", code)
		}
		followPass(t, db)
	}
	wantPrompts(t, lane, answerNoticeID(turn))
}

// TestAChatAnswerIsFollowedLikeTheApps: an answer said in the parent chat has
// the same hand-over, and one on a task the parent holds stays the parent's.
func TestAChatAnswerIsFollowedLikeTheApps(t *testing.T) {
	for _, held := range []bool{false, true} {
		t.Run(fmt.Sprintf("held=%v", held), func(t *testing.T) {
			c := newChatSlot(t)
			workers := newFollowWorkers(t, c.db)
			workers.set("w", "snapshot")
			args := with(c.review("task-1"), "message", "2번", "choice", 2)
			workExec(t, c.db, "UPDATE sp_work_tasks SET session_id='w' WHERE id='task-1'")
			if held {
				version, _, _ := noticeCursors(t, c.db, "task-1")
				if _, refusal := laneTool(t, c.db, laneCaller(laneParent, "parent-run-1"), directClaimTool,
					claimArgs("task-1", "claim", "selection", version)); refusal != "" {
					t.Fatal(refusal)
				}
			}
			c.say("2번")
			c.lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
			got := mcpCall(t, c.mcp, chatAnswerTool, args)
			turn := noticeStoredTurnID(t, got)
			c.lane.set(func(l *stubLane) { l.refusal = 0; l.ticketState = turnTicketDone })
			followPass(t, c.db)
			followPass(t, c.db)
			workers.set("w", "active")
			followPass(t, c.db)
			mcpCall(t, c.mcp, chatAnswerTool, args)
			followPass(t, c.db)
			if held {
				wantPrompts(t, c.lane)
				return
			}
			wantPrompts(t, c.lane, answerNoticeID(turn), answerResumeID(turn))
		})
	}
}
