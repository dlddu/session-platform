package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// stubLane is a monitor lane as the sidecar's hop sees it: it takes prompts and
// answers about the receipts it issued. Both halves are real HTTP on the real
// paths, so what is stubbed is the conversation behind them and nothing else.
type stubLane struct {
	mu      sync.Mutex
	prompts []string
	// refusal, when set, is the status the write answers with instead of
	// taking the prompt.
	refusal int
	// ticketState is what /turn says about any receipt. The default is this
	// run still holding it; turnTicketUnknownRun is the lane having restarted.
	ticketState string
	// ticketSeq is the turn the receipt became, carried only when set — a
	// receipt that has not started has no turn number, and the two readings are
	// what a reader of the standing has to tell apart.
	ticketSeq int
	issued    int

	// The lane's own account of itself, which is the other half of where it
	// stands (session_work_monitor_view.go). The defaults are a lane that
	// answers: this run, resting, nothing finished, nothing to list.
	queueRefusal int
	epoch        string
	idle         bool
	finished     uint64
	turnsRefusal int
	turns        []map[string]any
	turnsKept    int
	turnsTrunc   bool
}

func (l *stubLane) took() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.prompts...)
}

func (l *stubLane) set(mutate func(*stubLane)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	mutate(l)
}

// newNoticeTestSlot is one slot's database behind the real sidecar routes, with a
// stub monitor lane wired to the real hop. The returned server is the sidecar:
// every request in these tests goes through it rather than calling the store
// path directly, because the route is what the control plane actually talks to.
func newNoticeTestSlot(t *testing.T) (*managerWorkDB, *httptest.Server, *stubLane) {
	t.Helper()
	db, err := newManagerWorkDB(t.TempDir(), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sidecar := httptest.NewServer(withManagerWorkDBMCP(http.NotFoundHandler(), db))
	t.Cleanup(sidecar.Close)

	lane := &stubLane{ticketState: turnTicketQueued, epoch: "run1", idle: true}
	mux := http.NewServeMux()
	mux.HandleFunc(managerLanePathPrefix+"/write", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lane.mu.Lock()
		defer lane.mu.Unlock()
		if lane.refusal != 0 {
			http.Error(w, "the lane is not taking prompts", lane.refusal)
			return
		}
		lane.prompts = append(lane.prompts, string(body))
		lane.issued++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "queued", "ticket": fmt.Sprintf("run1-%d", lane.issued),
		})
	})
	mux.HandleFunc(managerLanePathPrefix+agentTurnPath, func(w http.ResponseWriter, r *http.Request) {
		lane.mu.Lock()
		state, seq := lane.ticketState, lane.ticketSeq
		lane.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		answer := map[string]any{"ticket": r.URL.Query().Get("ticket"), "state": state}
		if seq != 0 {
			answer["seq"] = seq
		}
		_ = json.NewEncoder(w).Encode(answer)
	})
	// The two reads behind the lane's standing. Both are the real paths on the
	// real methods, so what is stubbed is the conversation and not the contract.
	mux.HandleFunc(managerLanePathPrefix+agentQueuePath, func(w http.ResponseWriter, _ *http.Request) {
		lane.mu.Lock()
		refusal, epoch, idle, finished := lane.queueRefusal, lane.epoch, lane.idle, lane.finished
		lane.mu.Unlock()
		if refusal != 0 {
			http.Error(w, "the lane is not answering about itself", refusal)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"idle": idle, "finished": finished, "epoch": epoch,
		})
	})
	mux.HandleFunc(managerLanePathPrefix+agentTurnsPath, func(w http.ResponseWriter, _ *http.Request) {
		lane.mu.Lock()
		refusal, epoch := lane.turnsRefusal, lane.epoch
		turns, kept, truncated := lane.turns, lane.turnsKept, lane.turnsTrunc
		lane.mu.Unlock()
		if refusal != 0 {
			http.Error(w, "the lane is not listing what it did", refusal)
			return
		}
		if turns == nil {
			turns = []map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"epoch": epoch, "turns": turns, "kept": kept, "truncated": truncated,
		})
	})
	laneSrv := httptest.NewServer(mux)
	t.Cleanup(laneSrv.Close)

	db.monitorLane = newMonitorLaneClient("http://127.0.0.1:1" + managerLanePathPrefix + "/write")
	db.monitorLane.writeURL = laneSrv.URL + managerLanePathPrefix + "/write"
	db.monitorLane.turnURL = laneSrv.URL + managerLanePathPrefix + agentTurnPath
	db.monitorLane.turnsURL = laneSrv.URL + managerLanePathPrefix + agentTurnsPath
	db.monitorLane.queueURL = laneSrv.URL + managerLanePathPrefix + agentQueuePath
	return db, sidecar, lane
}

// noticeTestTask puts one task in one status **by walking the real path to it**
// as the monitor lane would, because a task is created at `planned` and every
// move after that needs its event's evidence (AC-N15,
// session_work_transitions.go).
//
// It walks in the monitor lane rather than through the plain caller on purpose:
// this slot is the paired-lane manager, the records are the monitor's to write,
// and a fixture that reached around that would be setting up a state the lane
// it tests could not have produced.
func noticeTestTask(t *testing.T, db *managerWorkDB, id, status string) {
	t.Helper()
	monitor := laneCaller(laneMonitor, "monitor-run-1")
	fields := func(want string) map[string]any {
		return map[string]any{"session_id": nil, "title": "decide " + id,
			"description": "a task " + id, "delivery": fixtureDelivery(), "completion_criteria": "decided", "status": want}
	}
	call := func(tag, name string, args map[string]any) map[string]any {
		t.Helper()
		payload, refusal := laneTool(t, db, monitor, name, args)
		if refusal != "" {
			t.Fatalf("%s %s (%s): %s", name, id, tag, refusal)
		}
		if failure, _ := payload["error"].(string); failure != "" {
			t.Fatalf("%s %s (%s): %s", name, id, tag, failure)
		}
		return payload
	}
	// The cursors a writer has to hold, read the way the lane reads them.
	cursors := func() (int64, int64, int64) {
		t.Helper()
		got := call("read", "task_get", map[string]any{"id": id})
		return int64(got["task"].(map[string]any)["version"].(float64)),
			int64(got["turn_version"].(float64)), int64(got["book_version"].(float64))
	}
	put := func(tag, want string) {
		t.Helper()
		version, _, _ := cursors()
		call(tag, "task_put", map[string]any{
			"id": id, "request_id": "put-" + id + "-" + tag,
			"expected_version": version, "task": fields(want),
		})
	}
	// Somebody actually taking the work, the whole hand-over in the order it
	// happens: the instruction that went out, the ownership the platform mints
	// when that turn is picked up, the operation key recorded **before**
	// anything leaves, the other side's own position for the exchange, and only
	// then the hand-over as a fact. Each step is something a writer could not
	// have asserted by itself (AC-N15).
	claim := func() (int64, fixtureWorkerAnswer) {
		t.Helper()
		version, turnVersion, _ := cursors()
		turn := call("turn", "turn_append", map[string]any{
			"task_id": id, "request_id": "turn-" + id,
			"expected_version": version, "expected_turn_version": turnVersion,
			"turn": map[string]any{"instruction": "이 작업을 세션에 맡긴다"},
		})["turn"].(map[string]any)
		turnID := int64(turn["id"].(float64))

		answer := dispatchFixtureTurn(t, db, func(name string, args map[string]any) map[string]any {
			t.Helper()
			return call("dispatch", name, args)
		}, id, "dispatch-"+id, turnID, "이 작업을 세션에 맡긴다")

		put("run", workStatusRunning)
		return turnID, answer
	}

	call("create", "task_put", map[string]any{
		"id": id, "request_id": "put-" + id, "expected_version": 0,
		"task": fields(workStatusPlanned),
	})
	switch status {
	case workStatusPlanned:
		return
	case workStatusRunning:
		claim()
		return
	case workStatusReview:
		turnID, _ := claim()
		version, turnVersion, bookVersion := cursors()
		call("ask", taskReviewOpenTool, map[string]any{
			"task_id": id, "request_id": "ask-" + id, "turn_id": turnID,
			"expected_version": version, "expected_turn_version": turnVersion,
			"expected_book_version": bookVersion,
			// A real sentence to send, because the one way out of review is the
			// person's own submitted request and a question with nothing to
			// answer is not a question (AC-N15).
			"review": map[string]any{
				"target": "dlddu/session-platform", "scope": "이 작업 하나",
				"route": "review/manual-approval", "question": "decide " + id + "?",
				"basis": "필수 체크가 사람 승인입니다",
				"choices": []any{
					map[string]any{"label": "그렇게 해 주세요", "request_text": "그렇게 해 주세요"},
					map[string]any{"label": "지금은 보류", "request_text": "지금은 보류하겠습니다"},
				},
			},
		})
		return
	case workStatusCompleted:
		turnID, answer := claim()
		answer.recordEnd()
		// A completion stands on what the work produced and on that turn being
		// closed, so the fixture writes both the way the monitor would.
		answer.close()
		recordFixtureCompletion(t, func(name string, args map[string]any) map[string]any { return call("verify", name, args) }, id, "verify-"+id, turnID, answer.turnTicketAnswer)
		put("done", workStatusCompleted)
		return
	case workStatusCancelled:
		// Cancelling asks the person in review like any other decision; the
		// shared fixture walks that path and leaves the task running with the
		// cancellation recorded.
		claim()
		prepareRunningCancellation(t, db, id, "stop-"+id)
		put("off", workStatusCancelled)
		return

	}
	t.Fatalf("noticeTestTask cannot reach %q through any event the table allows", status)
}

// noticeCursors reads the cursors a lane writer has to hold. Fixtures read them
// rather than naming numbers: the task got where it is by walking real events,
// so its version and turn counter are whatever that walk produced.
func noticeCursors(t *testing.T, db *managerWorkDB, id string) (int64, int64, int64) {
	t.Helper()
	got, refusal := laneTool(t, db, laneCaller(laneMonitor, "monitor-run-1"), "task_get",
		map[string]any{"id": id})
	if refusal != "" {
		t.Fatalf("task_get %s: %s", id, refusal)
	}
	return int64(got["task"].(map[string]any)["version"].(float64)),
		int64(got["turn_version"].(float64)), int64(got["book_version"].(float64))
}

// storeReviewAnswerOverHTTP is one app request as the control plane sends it.
func storeReviewAnswerOverHTTP(
	t *testing.T, sidecar *httptest.Server, body map[string]any,
) (int, map[string]any) {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(sidecar.URL+managerWorkDBReviewAnswersPath, "application/json", bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var answer map[string]any
	raw, _ := io.ReadAll(resp.Body)
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &answer)
	}
	return resp.StatusCode, answer
}

func noticeStoredTurnID(t *testing.T, answer map[string]any) int64 {
	t.Helper()
	turn, ok := answer["turn"].(map[string]any)
	if !ok {
		t.Fatalf("the answer carried no turn: %v", answer)
	}
	id, ok := turn["id"].(float64)
	if !ok {
		t.Fatalf("the stored turn has no id: %v", turn)
	}
	return int64(id)
}

func noticeTakeTurn(t *testing.T, db *managerWorkDB, taskID string, turnID int64, requestID string) {
	t.Helper()
	monitor := laneCaller(laneMonitor, "monitor-run-1")
	task, refusal := laneTool(t, db, monitor, "task_get", map[string]any{"id": taskID})
	if refusal != "" {
		t.Fatalf("task_get %s: %s", taskID, refusal)
	}
	record, _ := task["task"].(map[string]any)
	version, _ := record["version"].(float64)
	turnVersion, _ := task["turn_version"].(float64)
	patched, refusal := laneTool(t, db, monitor, "turn_patch", map[string]any{
		"task_id": taskID, "turn_id": turnID, "request_id": requestID,
		"expected_version": int64(version), "expected_turn_version": int64(turnVersion),
		"turn": map[string]any{"started_at": "2026-11-28T00:00:00Z"},
	})
	if refusal != "" {
		t.Fatalf("turn_patch %s/%d: %s", taskID, turnID, refusal)
	}
	if failure, _ := patched["error"].(string); failure != "" {
		t.Fatalf("turn_patch %s/%d: %s", taskID, turnID, failure)
	}
}

// TestARequestOnATaskWaitingForAPersonReachesTheMonitorLaneAtOnce is the normal
// path end to end with nothing mocked between the pieces: a real lane pair
// behind one agent port, the real manager work database behind the real sidecar, and
// the real app review answer route.
//
// The monitor lane had stopped looking at this task because it was waiting on
// the person. The request tells it, in the same moment the words land, and what
// it is told is the two ids — which is enough for it to read the words and take
// the turn.
func TestARequestOnATaskWaitingForAPersonReachesTheMonitorLaneAtOnce(t *testing.T) {
	db, err := newManagerWorkDB(t.TempDir(), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sidecar := httptest.NewServer(withManagerWorkDBMCP(http.NotFoundHandler(), db))
	t.Cleanup(sidecar.Close)

	monitorMCP, err := managerWorkDBLaneMCPURL(sidecar.URL+managerWorkDBMCPPath, laneMonitor, "monitor-run-1")
	if err != nil {
		t.Fatal(err)
	}
	noticeTestTask(t, db, "permission", "review")

	const theWords = "읽기 권한을 더해 주세요 — contents:read 한 레포만."
	woken := make(chan string, 4)
	runner := &lanePairRunner{
		onMonitor: func(prompt string, opts runnerOptions) {
			woken <- prompt
			// What the monitor does with it: read the two ids out of the
			// records and take the turn. This is the consumption side of the
			// handover, and it is the proof that the ids are usable.
			page := mcpCall(t, monitorMCP, "turn_list", map[string]any{"task_id": "permission", "open": true})
			turns, _ := page["turns"].([]any)
			if len(turns) != 1 {
				t.Errorf("the woken monitor found %d open turns, want 1", len(turns))
				return
			}
			turn, _ := turns[0].(map[string]any)
			if request, _ := turn["request"].(string); request != theWords {
				t.Errorf("the open turn's words = %q, want the person's own", request)
			}
			task := mcpCall(t, monitorMCP, "task_get", map[string]any{"id": "permission"})
			record, _ := task["task"].(map[string]any)
			version, _ := record["version"].(float64)
			turnVersion, _ := task["turn_version"].(float64)
			taken := mcpCall(t, monitorMCP, "turn_patch", map[string]any{
				"task_id": "permission", "turn_id": turn["id"], "request_id": "monitor-take-1",
				"expected_version": int64(version), "expected_turn_version": int64(turnVersion),
				"turn": map[string]any{"started_at": "2026-11-28T00:00:00Z"},
			})
			if failure, _ := taken["error"].(string); failure != "" {
				t.Errorf("the woken monitor could not take the turn: %s", failure)
			}
			_, _ = io.WriteString(opts.Stdout, "took the person's answer on task permission\n")
		},
	}
	_, monitor, srv := newLanePairTestServer(t, runner)
	runner.monitorDir = monitor.stateDir
	db.monitorLane = newMonitorLaneClient("http://127.0.0.1:1" + managerLanePathPrefix + "/write")
	db.monitorLane.writeURL = srv.URL + managerLanePathPrefix + "/write"
	db.monitorLane.turnURL = srv.URL + managerLanePathPrefix + agentTurnPath

	status, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "app-req-1", "task_id": "permission", "text": theWords, "author": "user-1",
	})
	if status != http.StatusCreated {
		t.Fatalf("storing the request = %d: %v", status, answer)
	}
	turnID := noticeStoredTurnID(t, answer)
	if _, carried := answer["notice"]; carried {
		t.Errorf("the answer reported on the notice, which is not recorded: %v", answer)
	}

	var prompt string
	select {
	case prompt = <-woken:
	case <-time.After(20 * time.Second):
		t.Fatal("the monitor lane was never told a person had answered")
	}
	for _, want := range []string{
		"task_id=permission",
		fmt.Sprintf("turn_id=%d", turnID),
		"delivery=" + answerNoticeID(turnID),
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the delivery does not name %s:\n%s", want, prompt)
		}
	}
	// The words are not in the delivery. The record is the one copy, and a
	// second one in a prompt can disagree with it.
	if strings.Contains(prompt, theWords) {
		t.Errorf("the delivery quoted the person's words:\n%s", prompt)
	}
	// Nothing was sent into the person's own conversation: the only prompt
	// either lane was given in this test is the one the monitor got.
	runner.mu.Lock()
	seen := append([]string(nil), runner.seen...)
	runner.mu.Unlock()
	if len(seen) != 1 {
		t.Errorf("the lane pair was given %d prompts, want only the monitor's: %v", len(seen), seen)
	}
}

// TestNoNoticeIsSentForARequestNobodyWasWaitingOn: a task that is simply
// planned or running asked nobody anything, so words sent to it are refused
// rather than stored (not_in_review), and with nothing stored there is nothing
// to hand over. Waking the monitor for one would be the nagging the monitor's
// own policy exists to avoid.
func TestNoNoticeIsSentForARequestNobodyWasWaitingOn(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	seedStoredStatus(t, db, "task-unknown", "unknown")
	// A finished task is not here: it is refused as task_closed (AC-N7), which
	// TestTerminalCompletedResultIsNotReopened covers.
	for _, status := range []string{"planned", "running", "unknown"} {
		if status != "unknown" {
			noticeTestTask(t, db, "task-"+status, status)
		}
		code, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
			"id": "req-" + status, "task_id": "task-" + status, "text": "한 마디 더", "author": "user-1",
		})
		if code != http.StatusConflict || answer["code"] != "not_in_review" {
			t.Fatalf("%s: storing = %d: %v, want 409 not_in_review", status, code, answer)
		}
	}
	if took := lane.took(); len(took) != 0 {
		t.Errorf("the monitor lane was given %d prompts, want 0: %v", len(took), took)
	}
}

// TestNoNoticeIsSentByASingleLaneManager: a manager with one lane has
// nobody to tell. The request is not handed to the parent instead — that lane is
// the person's conversation, and putting the platform's words into it would be
// speaking to somebody who had not asked.
func TestNoNoticeIsSentByASingleLaneManager(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	db.monitorLane = nil
	noticeTestTask(t, db, "permission", "review")
	code, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "req-1", "task_id": "permission", "text": "네, 그렇게 해 주세요", "author": "user-1",
	})
	if code != http.StatusCreated {
		t.Fatalf("storing = %d: %v", code, answer)
	}
	if took := lane.took(); len(took) != 0 {
		t.Errorf("a lane that is not this pod's was given %v", took)
	}
}

// TestAStoreThatFailedSendsNoNotice covers the three refusals that must cost
// zero prompts: a task this slot does not have, a request that is not a
// person's words, and a pick from a turn the task has moved past. In each the
// ledger is left exactly as it was.
func TestAStoreThatFailedSendsNoNotice(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "running")

	// An earlier turn, so a pick naming it is one the task has moved past: the
	// only turn whose choices are current is the one the open review offered.
	version, turnVersion, _ := noticeCursors(t, db, "permission")
	first, refusal := laneTool(t, db, laneCaller(laneMonitor, "m1"), "turn_append", map[string]any{
		"task_id": "permission", "request_id": "ask-1",
		"expected_version": version, "expected_turn_version": turnVersion,
		"turn": map[string]any{"instruction": "Read the repository"},
	})
	if refusal != "" {
		t.Fatal(refusal)
	}
	choiceTurn, _ := first["turn"].(map[string]any)["id"].(float64)
	version, turnVersion, _ = noticeCursors(t, db, "permission")
	second, r := laneTool(t, db, laneCaller(laneMonitor, "m1"), "turn_append", map[string]any{
		"task_id": "permission", "request_id": "next-exchange", "expected_version": version, "expected_turn_version": turnVersion,
		"turn": map[string]any{"instruction": "Check repository access"},
	})
	if r != "" || second["turn"] == nil {
		t.Fatalf("new exchange: %v %s", second, r)
	}
	version, turnVersion, bookVersion := noticeCursors(t, db, "permission")
	opened, r := laneTool(t, db, laneCaller(laneMonitor, "m1"), taskReviewOpenTool, map[string]any{
		"task_id": "permission", "request_id": "ask-2", "expected_version": version, "expected_turn_version": turnVersion, "expected_book_version": bookVersion,
		"turn_id": second["turn"].(map[string]any)["id"], "review": repoApproval(),
	})
	if r != "" || opened["task"] == nil {
		t.Fatalf("open review: %v %s", opened, r)
	}

	for _, c := range []struct {
		name string
		body map[string]any
		want int
	}{
		{"a task this slot does not have", map[string]any{
			"id": "r-missing", "task_id": "nosuchtask", "text": "네", "author": "user-1"},
			http.StatusNotFound},
		{"words that are not words", map[string]any{
			"id": "r-empty", "task_id": "permission", "text": "   ", "author": "user-1"},
			http.StatusBadRequest},
		{"a pick the task has moved past", map[string]any{
			"id": "r-stale", "task_id": "permission", "text": "읽기 권한만 주세요",
			"author": "user-1", "choice_turn_id": int64(choiceTurn)},
			http.StatusConflict},
	} {
		code, answer := storeReviewAnswerOverHTTP(t, sidecar, c.body)
		if code != c.want {
			t.Errorf("%s = %d, want %d: %v", c.name, code, c.want, answer)
		}
	}
	if took := lane.took(); len(took) != 0 {
		t.Errorf("failed stores gave the monitor lane %d prompts, want 0: %v", len(took), took)
	}
}

// TestAResentRequestSendsOneNoticeRatherThanTwo: the app retrying an answer
// it never saw must not start a second turn on the monitor. The store replays,
// and a replay sends nothing.
func TestAResentRequestSendsOneNoticeRatherThanTwo(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	body := map[string]any{
		"id": "app-req-1", "task_id": "permission", "text": "네, 읽기만 주세요", "author": "user-1",
	}
	code, first := storeReviewAnswerOverHTTP(t, sidecar, body)
	if code != http.StatusCreated {
		t.Fatalf("the first store = %d: %v", code, first)
	}
	turnID := noticeStoredTurnID(t, first)

	code, again := storeReviewAnswerOverHTTP(t, sidecar, body)
	if code != http.StatusOK {
		t.Fatalf("the resend = %d, want a replay: %v", code, again)
	}
	if replayed, _ := again["replayed"].(bool); !replayed {
		t.Errorf("the resend was not reported as a replay: %v", again)
	}
	if noticeStoredTurnID(t, again) != turnID {
		t.Errorf("the resend became a second turn: %v", again)
	}
	if took := lane.took(); len(took) != 1 {
		t.Fatalf("the monitor lane was given %d prompts, want 1: %v", len(took), took)
	}
}

// TestANoticeTheLaneWouldNotTakeIsNotRetried: the lane can be full, stopping,
// or not yet restored. The answer is stored either way and nothing about the
// notice is recorded, so nothing carries it again — the monitor's standing round
// finds the open turn in the records. A later answer's notice names only its own turn.
func TestANoticeTheLaneWouldNotTakeIsNotRetried(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
	code, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "app-req-1", "task_id": "permission", "text": "네", "author": "user-1",
	})
	if code != http.StatusCreated {
		t.Fatalf("a refused notice must not fail the store: %d %v", code, answer)
	}
	refusedTurn := noticeStoredTurnID(t, answer)
	lane.set(func(l *stubLane) { l.refusal = 0 })

	noticeTestTask(t, db, "second", "review")
	code, next := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "app-req-2", "task_id": "second", "text": "또 하나", "author": "user-1",
	})
	if code != http.StatusCreated {
		t.Fatalf("the second store = %d: %v", code, next)
	}
	took := lane.took()
	if len(took) != 1 || !strings.Contains(took[0], "delivery="+answerNoticeID(noticeStoredTurnID(t, next))) {
		t.Fatalf("the lane was given %v, want only the second answer's notice", took)
	}
	if strings.Contains(took[0], "delivery="+answerNoticeID(refusedTurn)) {
		t.Errorf("a refused notice was carried again:\n%s", took[0])
	}
}

// TestAReplayAfterTheMonitorTookTheTurnStartsNothing: the app's own resend can
// arrive after the work has been picked up. It must answer about the turn that
// exists and hand nothing over — the monitor is already on it.
func TestAReplayAfterTheMonitorTookTheTurnStartsNothing(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	body := map[string]any{
		"id": "app-req-1", "task_id": "permission", "text": "네", "author": "user-1",
	}
	code, first := storeReviewAnswerOverHTTP(t, sidecar, body)
	if code != http.StatusCreated {
		t.Fatalf("storing = %d: %v", code, first)
	}
	turnID := noticeStoredTurnID(t, first)
	noticeTakeTurn(t, db, "permission", turnID, "take-1")
	before := len(lane.took())

	code, again := storeReviewAnswerOverHTTP(t, sidecar, body)
	if code != http.StatusOK {
		t.Fatalf("the resend = %d: %v", code, again)
	}
	if noticeStoredTurnID(t, again) != turnID {
		t.Errorf("the resend answered about a different turn: %v", again)
	}
	if after := len(lane.took()); after != before {
		t.Errorf("the resend gave the lane %d more prompts, want 0", after-before)
	}
}

// TestTheNoticeCanOnlyReachThisPodsOwnMonitorLane is the target check: these
// tools exist to reach the conversation next to this sidecar, so an address
// pointing anywhere else is refused at start rather than used. A sidecar that
// could be pointed at another pod would be one that starts turns in somebody
// else's session.
func TestTheNoticeCanOnlyReachThisPodsOwnMonitorLane(t *testing.T) {
	for _, c := range []struct{ name, raw string }{
		{"another pod by name", "http://sess-other.session-platform.svc:8093" + managerLanePathPrefix + "/write"},
		{"another host on loopback's port", "http://10.42.0.7:8093" + managerLanePathPrefix + "/write"},
		{"the parent lane's own write", "http://127.0.0.1:8093/write"},
		{"a path that is not a lane's write", "http://127.0.0.1:8093" + managerLanePathPrefix + "/read"},
	} {
		if _, err := monitorWriteURLFromEnv(func(string) string { return c.raw }); err == nil {
			t.Errorf("%s was accepted as this pod's monitor lane: %s", c.name, c.raw)
		}
	}
	// And the one address that is one.
	ok := "http://127.0.0.1:8093" + managerLanePathPrefix + "/write"
	if got, err := monitorWriteURLFromEnv(func(string) string { return ok }); err != nil || got != ok {
		t.Errorf("this pod's own lane address = %q, %v", got, err)
	}
}

// TestConcurrentRequestsOnOneTaskAreNeverLostAndNeverNoticedTwice is the
// overlap a person actually creates: two taps that land together, or an app
// retrying while the first store is still in flight.
//
// What must hold is that exactly one answer lands and the monitor is woken
// once: the first of a race receives the task off `review`, and since only a
// task in review takes an answer (not_in_review), the ones behind it are
// refused rather than stored — and a refused store sends no notice.
func TestConcurrentRequestsOnOneTaskAreNeverLostAndNeverNoticedTwice(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	turnsBefore := taskTurnCount(t, db, "permission")

	const senders = 4
	type outcome struct {
		code int
		body map[string]any
	}
	results := make([]outcome, senders)
	var wg sync.WaitGroup
	for i := 0; i < senders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Posted by hand rather than through the helper: that one fails the
			// test from inside the goroutine, which is not allowed. Everything
			// here is collected and asserted on the test's own goroutine.
			encoded, err := json.Marshal(map[string]any{
				"id": fmt.Sprintf("app-req-%d", i), "task_id": "permission",
				"text": fmt.Sprintf("동시 요청 %d", i), "author": "user-1",
			})
			if err != nil {
				results[i] = outcome{code: -1}
				return
			}
			resp, err := http.Post(
				sidecar.URL+managerWorkDBReviewAnswersPath, "application/json", bytes.NewReader(encoded))
			if err != nil {
				results[i] = outcome{code: -1}
				return
			}
			defer resp.Body.Close()
			var answer map[string]any
			raw, _ := io.ReadAll(resp.Body)
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &answer)
			}
			results[i] = outcome{code: resp.StatusCode, body: answer}
		}(i)
	}
	wg.Wait()

	// Exactly one answer lands: the first to commit receives the task off
	// `review`, and every one behind it finds a task nobody is waiting on any
	// more (not_in_review) — refused whole, so nothing is half stored.
	turns := map[int64]bool{}
	for i, got := range results {
		switch got.code {
		case http.StatusCreated:
			turns[noticeStoredTurnID(t, got.body)] = true
		case http.StatusConflict:
			if got.body["code"] != "not_in_review" && got.body["code"] != "conflict" {
				t.Fatalf("concurrent store %d refused as %v, want not_in_review or conflict", i, got.body)
			}
		default:
			t.Fatalf("concurrent store %d = %d: %v", i, got.code, got.body)
		}
	}
	if len(turns) != 1 {
		t.Fatalf("%d concurrent answers became %d turns, want exactly 1", senders, len(turns))
	}
	if n := taskTurnCount(t, db, "permission"); n != turnsBefore+1 {
		t.Fatalf("the task holds %d turns, want the one answer that landed", n)
	}

	took := lane.took()
	if len(took) != 1 {
		t.Fatalf("one landed answer gave the lane %d prompts, want 1: %v", len(took), took)
	}
	for turnID := range turns {
		if !strings.Contains(took[0], "delivery="+answerNoticeID(turnID)) {
			t.Errorf("the notice does not name the answer that landed:\n%s", took[0])
		}
	}
}

// A slot that still holds notice rows, under the name version 11 gave them or
// the one version 10 did, loses the table with its rows on open — a notice it
// had not carried is an open turn the monitor's round finds — and the version
// is left alone, so an image that knows 11 recreates the table empty.
func TestTheNoticeRecordIsDroppedOnOpen(t *testing.T) {
	for _, c := range []struct {
		table   string
		version int
	}{
		{"sp_work_review_answer_notice", workSchemaVersionAnswerNotice},
		{"sp_work_review_answer_wake", workSchemaVersionWriteReplies},
	} {
		s, _ := newTestManagerWorkDB(t)
		newWorkTask(t, s, "task-a", "seed-a", nil)
		workExec(t, s, `CREATE TABLE `+c.table+` (turn_id INTEGER PRIMARY KEY, task_id TEXT NOT NULL,
			source_id TEXT NOT NULL, state TEXT NOT NULL, attempts INTEGER NOT NULL, ticket TEXT NOT NULL,
			recorded_at TEXT NOT NULL, claimed_at TEXT NOT NULL)`)
		workExec(t, s, `INSERT INTO `+c.table+` VALUES (7,'task-a','answer-1','delivered',1,'run1-3','2026-12-13T00:00:00Z','')`)
		workExec(t, s, "UPDATE sp_work_meta SET version=?", c.version)

		mustWork(t, s, "task_list", map[string]any{})

		if workTableIsThere(t, s, c.table) {
			t.Errorf("%s survived opening a version %d slot", c.table, c.version)
		}
		if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionDelivery {
			t.Errorf("version = %d, want %d", v, workSchemaVersionDelivery)
		}
	}
}
