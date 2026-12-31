package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// turnEndBench is a sent turn on a real worker, with a stub monitor lane that
// keeps the prompts it is given. No scheduler runs in it.
type turnEndBench struct {
	*sendBench
	lane *stubLane
	slot *managerWorkDB
	on   bool
}

func newTurnEndBench(t *testing.T) *turnEndBench {
	t.Helper()
	slot, _, lane := newNoticeTestSlot(t)
	b := &turnEndBench{sendBench: newSendBench(t, "the answer"), lane: lane, slot: slot, on: true}
	b.wire()
	return b
}

func (b *turnEndBench) wire() {
	b.s.monitorLane = b.slot.monitorLane
	b.s.monitorOn = func() bool { return b.on }
}

// restart is the sidecar coming back: the records stay, its memory does not.
func (b *turnEndBench) restart() {
	b.openManager()
	b.wire()
}

func (b *turnEndBench) turnID() int64 { return int64(b.turn.(float64)) }

func (b *turnEndBench) sent() sentTurn {
	return sentTurn{workAssignment: workAssignment{TurnID: b.turnID()}, Ticket: b.row()["ticket"].(string)}
}

func (b *turnEndBench) want(outcomes ...string) {
	b.t.Helper()
	want := []string{}
	for _, outcome := range outcomes {
		want = append(want, turnEndID(b.sent(), outcome))
	}
	wantPrompts(b.t, b.lane, want...)
}

func TestAWorkersEndIsToldToTheMonitorOnce(t *testing.T) {
	b := newTurnEndBench(t)
	b.runner.release = make(chan struct{})
	b.intend("op")
	b.mustSend()
	b.record()
	b.want()
	close(b.runner.release)
	b.finishRun()
	b.record()
	b.want("ok")
	prompt, row := b.lane.took()[0], b.row()
	for _, part := range []string{"task_id=task ", fmt.Sprintf("turn_id=%d ", b.turnID()), "worker=worker ",
		"ticket=" + row["ticket"].(string) + " ", "seq=1 ", "outcome=ok\n", "delivery=turn-end-"} {
		if !strings.Contains(prompt, part) {
			t.Errorf("the prompt does not say %q:\n%s", part, prompt)
		}
	}
	if strings.Contains(prompt, "the answer") {
		t.Error("the prompt quotes the worker")
	}
	if row["ended_at"] != nil || row["response"] != "the answer" {
		t.Errorf("the notice settled the turn itself: %v", row)
	}
	// Queued, running and read: one notice through all of it.
	for _, state := range []string{turnTicketQueued, turnTicketRunning, turnTicketDone, turnTicketDone} {
		laneSays(b.lane, state)
		b.record()
	}
	b.want("ok")
}

func TestTheNoticeSaysHowTheTurnEnded(t *testing.T) {
	t.Run("error", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.runner.output = nil
		b.runner.runErr = func(int) error { return errors.New("weekly limit") }
		b.intend("op")
		b.mustSend()
		b.finishRun()
		b.record()
		b.want("error")
	})
	t.Run("canceled", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.runner.release = make(chan struct{})
		b.intend("op")
		b.mustSend()
		<-b.runner.started
		// The worker's container is killed in the middle of the turn.
		inAnotherRun(t)
		b.startWorker("must not run")
		b.record()
		b.want("canceled")
	})
	t.Run("lost", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.intend("op")
		b.mustSend()
		b.finishRun()
		inAnotherRun(t)
		b.state = filepath.Join(t.TempDir(), "older")
		b.startWorker("must not run")
		b.record()
		b.want(turnEndLost)
	})
}

func TestALostNoticeIsSentAgain(t *testing.T) {
	b := newTurnEndBench(t)
	b.lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
	b.intend("op")
	b.mustSend()
	b.finishRun()
	b.record()
	b.want()
	b.lane.set(func(l *stubLane) { l.refusal = 0 })
	b.record()
	b.want("ok")
	// The lane restarted with the prompt still in its queue.
	laneSays(b.lane, turnTicketUnknownRun)
	b.record()
	b.want("ok", "ok")
	laneSays(b.lane, turnTicketDone)
	b.record()
	b.want("ok", "ok")
}

// A sidecar that restarts tells again only while the turn is open.
func TestARestartTellsOnlyWhatIsStillOpen(t *testing.T) {
	b := newTurnEndBench(t)
	b.intend("op")
	b.mustSend()
	b.finishRun()
	b.restart()
	b.record()
	b.want("ok")
	b.restart()
	b.record()
	b.want("ok", "ok")
	if _, code := b.collect(true); code != "" {
		t.Fatal(code)
	}
	b.restart()
	b.record()
	b.want("ok", "ok")
}

// The round collected and closed the turn before the loop came to it.
func TestACollectedTurnIsNotTold(t *testing.T) {
	b := newTurnEndBench(t)
	b.intend("op")
	b.mustSend()
	b.finishRun()
	if _, code := b.collect(true); code != "" {
		t.Fatal(code)
	}
	b.record()
	b.want()
}

func TestTheNoticeLeavesWhatIsNotTheMonitorsToMove(t *testing.T) {
	t.Run("the person stopped the monitor", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.on = false
		b.intend("op")
		b.mustSend()
		b.finishRun()
		b.record()
		b.want()
		if b.row()["response"] != "the answer" {
			t.Error("a stopped monitor's result was not kept")
		}
		b.on = true
		b.record()
		b.want("ok")
	})
	t.Run("the parent holds the task", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.intend("op")
		b.mustSend()
		b.finishRun()
		task := workRow(t, b.s, "SELECT version FROM sp_work_tasks WHERE id='task'")
		version, err := strconv.ParseInt(fmt.Sprint(task["version"]), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		parent := laneCaller(laneParent, "parent-run")
		claim := mustDirectWork(t, b.s, parent, directClaimTool, claimArgs("task", "claim", "sel", version))
		b.record()
		b.want()
		if claim["direct"].(map[string]any)["state"] != directStateHeld {
			t.Fatalf("claim = %v", claim)
		}
		// Handed back with the turn still open, it is the monitor's again.
		workExec(t, b.s, "UPDATE sp_work_direct SET state='released' WHERE task_id='task'")
		b.record()
		b.want("ok")
	})
	for _, status := range []string{"review", "done", "cancelled"} {
		t.Run(status, func(t *testing.T) {
			b := newTurnEndBench(t)
			b.intend("op")
			b.mustSend()
			b.finishRun()
			workExec(t, b.s, "UPDATE sp_work_tasks SET status=? WHERE id='task'", status)
			b.record()
			b.want()
		})
	}
	t.Run("a turn past the window", func(t *testing.T) {
		b := newTurnEndBench(t)
		b.intend("op")
		b.mustSend()
		b.finishRun()
		b.on = false
		b.record()
		b.on = true
		workExec(t, b.s, "UPDATE sp_work_turn_admin SET worker_ended_at='2026-12-01T00:00:00Z' WHERE turn_id=?", b.turn)
		b.record()
		b.want()
	})
}

// TestAWrittenTurnIsFollowedFromTheLanesReceipt is a turn that went out with
// session_write, whose receipt the monitor's turn ended without collecting.
func TestAWrittenTurnIsFollowedFromTheLanesReceipt(t *testing.T) {
	b := newTurnEndBench(t)
	b.runner.release = make(chan struct{})
	b.intend("op")
	receipt, err := b.worker.enqueueWithReceipt("do it", false)
	if err != nil {
		t.Fatal(err)
	}
	<-b.runner.started
	known := false
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !known || r.URL.Query().Get("assignment") == "" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(remoteReceipt{Target: "worker", Ticket: receipt.Ticket, AcceptedSeq: 1})
	}))
	t.Cleanup(agent.Close)
	if b.s.parentAgent, err = newAgentLoopbackClient(agent.URL, false); err != nil {
		t.Fatal(err)
	}
	b.record()
	if row := b.row(); row["ticket"] != nil {
		t.Fatalf("a receipt nobody has was recorded: %v", row)
	}
	known = true
	b.record()
	if row := b.row(); row["ticket"] != receipt.Ticket || row["worker_ended_at"] != nil {
		t.Fatalf("recorded = %v, want the receipt of a running turn", row)
	}
	b.want()
	close(b.runner.release)
	waitClaudeIdle(t, b.worker)
	b.record()
	b.want("ok")
}

// turnEndMonitor does what the skill says with a prompt: collect the named turn
// if it is still open, then send the one next instruction.
type turnEndMonitor struct {
	b *sendBench

	mu        sync.Mutex
	seen      []string
	collected []string
	next      any
}

func (m *turnEndMonitor) run(prompt string, opts runnerOptions) {
	defer func() { _, _ = io.WriteString(opts.Stdout, "pass over\n") }()
	b := m.b
	delivery := "round"
	turn := b.turn
	if named := promptTurn.FindStringSubmatch(prompt); named != nil {
		delivery = named[3]
		id, _ := strconv.ParseInt(named[2], 10, 64)
		turn = float64(id)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seen = append(m.seen, delivery)
	if workRow(b.t, b.s, "SELECT ended_at FROM sp_work_turns WHERE id=?", turn)["ended_at"] != nil {
		return
	}
	got, code := workCall(b.t, b.s, turnCollectTool, map[string]any{"task_id": "task", "turn_id": turn, "close": true})
	if code != "" {
		// A round that comes while the turn runs has nothing to take yet.
		return
	}
	m.collected = append(m.collected, fmt.Sprint(got["collected"]))
	if m.next != nil {
		return
	}
	m.next = b.call("turn_append", map[string]any{"task_id": "task", "request_id": "next",
		"turn": map[string]any{"instruction": "the next step"}})["turn"].(map[string]any)["id"]
	token := b.call("turn_patch", map[string]any{"task_id": "task", "turn_id": m.next, "request_id": "take-next",
		"turn": map[string]any{"started_at": "2026-12-31T00:00:00Z"}})["claim_token"]
	b.call("turn_dispatch", map[string]any{"task_id": "task", "turn_id": m.next, "request_id": "dispatch-next",
		"dispatch_state": dispatchIntended, "operation_target": "worker", "operation_key": "next", "claim_token": token})
	if got, code := workCall(b.t, b.s, turnSendTool, map[string]any{"task_id": "task", "turn_id": m.next, "claim_token": token}); code != "" {
		b.t.Errorf("send the next step: %s %v", code, got)
	}
}

func (m *turnEndMonitor) state() (seen, collected []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.seen...), append([]string(nil), m.collected...)
}

// TestAMonitoredTaskMovesOnWithNoRound runs the real worker, the real monitor
// lane queue and the result loop, with no timer that starts a round.
func TestAMonitoredTaskMovesOnWithNoRound(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprintf("busy=%v", busy), func(t *testing.T) {
			b := newSendBench(t, "the answer")
			b.runner.release = make(chan struct{})
			script := &turnEndMonitor{b: b}
			inFront, front := make(chan struct{}), make(chan struct{})
			runner := &lanePairRunner{onParent: func(runnerOptions) { t.Error("the parent lane was given a prompt") }}
			runner.onMonitor = func(prompt string, opts runnerOptions) {
				if prompt == "other work" {
					close(inFront)
					<-front
					return
				}
				script.run(prompt, opts)
			}
			_, monitor, srv := newLanePairTestServer(t, runner)
			runner.monitorDir = monitor.stateDir
			b.s.monitorLane = newMonitorLaneClient(srv.URL + managerLanePathPrefix + "/write")
			b.s.monitorOn = func() bool { return true }
			b.intend("op")
			b.mustSend()

			ctx, stop := context.WithCancel(context.Background())
			done := make(chan struct{})
			go func() {
				defer close(done)
				for retryAt := map[string]time.Time{}; ctx.Err() == nil; time.Sleep(20 * time.Millisecond) {
					if err := b.s.recordTurnResults(ctx, retryAt, time.Now()); err != nil && ctx.Err() == nil {
						t.Error(err)
					}
				}
			}()
			t.Cleanup(func() { stop(); <-done })

			if busy {
				laneWrite(t, srv, managerLanePathPrefix, "other work")
				<-inFront
			}
			close(b.runner.release)
			if busy {
				followUntil(t, "the recorded end", func() bool { return b.row()["worker_ended_at"] != nil })
				time.Sleep(200 * time.Millisecond)
				if seen, _ := script.state(); len(seen) != 0 {
					t.Fatalf("the notice ran inside another turn: %v", seen)
				}
				close(front)
			}
			followUntil(t, "both turns collected", func() bool { _, got := script.state(); return len(got) == 2 })
			// A round that comes afterwards finds nothing left to take.
			laneWrite(t, srv, managerLanePathPrefix, roundPrompt())
			followUntil(t, "the round", func() bool { seen, _ := script.state(); return len(seen) == 3 })
			time.Sleep(200 * time.Millisecond)
			seen, collected := script.state()
			if len(seen) != 3 || !strings.HasPrefix(seen[0], "turn-end-") || !strings.HasPrefix(seen[1], "turn-end-") || seen[0] == seen[1] || seen[2] != "round" {
				t.Errorf("the monitor was given %v", seen)
			}
			if fmt.Sprint(collected) != fmt.Sprint([]string{collectedClosed, collectedClosed}) || runCount(b.runner) != 2 {
				t.Errorf("collected %v with %d worker runs, want each turn once", collected, runCount(b.runner))
			}
			if status := workRow(t, b.s, "SELECT status FROM sp_work_tasks WHERE id='task'")["status"]; status == "done" {
				t.Error("a worker's end finished the task")
			}
		})
	}
}

func TestTheMonitorIsOnWhileItsLaneHasASchedule(t *testing.T) {
	s := &scheduler{schedules: map[string]*schedule{}}
	if s.monitorOn() {
		t.Error("no schedule reads as on")
	}
	s.schedules["p"] = &schedule{id: "p"}
	if s.monitorOn() {
		t.Error("the parent's own schedule reads as the monitor's")
	}
	s.schedules["m"] = &schedule{id: "m", owner: workCaller{lane: laneMonitor}}
	if !s.monitorOn() {
		t.Error("a monitor schedule reads as off")
	}
	s.frozen = true
	if s.monitorOn() {
		t.Error("a frozen scheduler reads as on")
	}
}
