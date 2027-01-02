package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestParentResumeThroughCheckpointAndLostReceipt(t *testing.T) {
	t.Setenv(sessionIDEnv, "own")
	proofPath := filepath.Join(t.TempDir(), "proof")
	t.Setenv("MONITOR_LANE_PROOF_FILE", proofPath)
	proof, err := newMonitorProof(proofPath + ".parent")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), monitorProofKey{}, "Bearer "+proof)
	db := &managerWorkDB{path: filepath.Join(t.TempDir(), "ledger")}
	pair := func(restoring bool) (*claudeWorkload, *claudeWorkload, *httptest.Server, *fakeClaudeRunner) {
		r := newFakeClaudeRunner()
		r.output = codexFinal("done")
		parent, _ := newCodexTestServer(t, r, platformDefaultModel, restoring, filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))
		monitor, _ := newCodexTestServer(t, newFakeClaudeRunner(), platformDefaultModel, false, filepath.Join(t.TempDir(), "monitor"), newCodexTestCLI(t, codexSidecar{}, nil))
		pairManagerLanes(parent, monitor)
		srv := httptest.NewServer(routes(testLogger(), &agent{claude: parent, monitor: monitor}))
		t.Cleanup(srv.Close)
		return parent, monitor, srv, r
	}
	parent, monitor, srv, _ := pair(false)
	setup := func(srv *httptest.Server) *parentCoordinator {
		a, err := newAgentLoopbackClient(srv.URL, true)
		if err != nil {
			t.Fatal(err)
		}
		db.resume = newParentCoordinator(db, newScheduler(a, testLogger()), a)
		return db.resume
	}
	p := setup(srv)
	var archive []byte
	checkpoints := 0
	p.control = func(ctx context.Context, start bool) (podGeneration, error) {
		if start {
			checkpoints++
			req, _ := http.NewRequest("POST", srv.URL+"/checkpoint", nil)
			req.Header.Set("X-Session-Idle-Pair", "required")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			archive, err = io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 200 {
				t.Fatalf("archive %d %s", resp.StatusCode, archive)
			}
		}
		return podGeneration{UID: "old"}, nil
	}
	caller := workCaller{laneParent, "parent"}
	raw := json.RawMessage(`{"name":"parent_chat_resume","arguments":{"action":"request","key":"once","confirmed":true,"handoff":"task-1"}}`)
	if _, e := db.callTool(context.Background(), caller, raw); e == nil {
		t.Fatal("missing proof")
	}
	if _, e := db.callTool(ctx, workCaller{laneMonitor, "monitor"}, raw); e == nil {
		t.Fatal("monitor")
	}
	if _, e := db.callTool(ctx, caller, json.RawMessage(`{"name":"parent_chat_resume","arguments":{"action":"request","session_id":"other"}}`)); e == nil {
		t.Fatal("other session")
	}
	round, err := p.s.setRound(roundRequest{Enabled: true, Interval: "PT10M"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.s.add(&schedule{kind: scheduleOnce, prompt: "aux", nextRun: time.Now().Add(time.Hour), owner: caller})
	if err != nil {
		t.Fatal(err)
	}
	keyedWrite(t, srv, "already", "original", 200)
	waitClaudeIdle(t, parent)
	for range 2 {
		if _, e := db.callTool(ctx, caller, raw); e != nil {
			t.Fatal(e)
		}
	}
	if !p.s.frozen {
		t.Fatal("request was not saved")
	}
	monitor.mu.Lock()
	monitor.refreshing = true
	monitor.mu.Unlock()
	if err = p.step(ctx); err != nil || checkpoints != 0 {
		t.Fatalf("busy monitor %v", err)
	}
	monitor.mu.Lock()
	monitor.refreshing = false
	monitor.mu.Unlock()
	if err = p.step(ctx); err != nil || checkpoints != 1 {
		t.Fatalf("snapshot %v", err)
	}
	if monitor.queueState().Idle {
		t.Fatal("monitor still accepting")
	}
	restored, _, next, runner := pair(true)
	p = setup(next)
	p.control = func(_ context.Context, start bool) (podGeneration, error) {
		if start {
			t.Fatal("recursive replacement")
		}
		return podGeneration{UID: "new", Last: "old"}, nil
	}
	if err = p.step(ctx); err != nil || runCount(runner) != 0 {
		t.Fatal("early delivery")
	}
	resp, err := http.Post(next.URL+"/restore", "application/x-tar", bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("restore %d", resp.StatusCode)
	}
	if got := keyedRead(t, next, "already"); got.State != turnTicketDone {
		t.Fatal(got)
	}
	if p.s.round() != round || len(p.s.schedules) != 2 {
		t.Fatalf("schedules %+v", p.s.round())
	}
	before := p.h
	if err = p.step(ctx); err != nil {
		t.Fatal(err)
	}
	waitClaudeIdle(t, restored)
	ticket := p.h.Ticket
	if ticket == "" || runCount(runner) != 1 {
		t.Fatalf("delivery %+v", p.h)
	}
	// Lose the acknowledgement after the agent accepted the keyed turn.
	if err = p.saveLocked(before); err != nil {
		t.Fatal(err)
	}
	control := p.control
	p = setup(next)
	p.control = control
	if err = p.step(ctx); err != nil || p.h.Ticket != ticket || runCount(runner) != 1 {
		t.Fatalf("duplicate %v %+v", err, p.h)
	}
	if err = p.step(ctx); err != nil || p.h.Phase != "done" || p.s.frozen {
		t.Fatalf("receipt %v %+v", err, p.h)
	}
}

func TestParentResumeRefusalCancelAndBoundedFailure(t *testing.T) {
	s := newScheduler(newFakeSchedulerAgent(laneParent, laneMonitor), testLogger())
	p := &parentCoordinator{s: s, path: filepath.Join(t.TempDir(), "journal"), control: func(_ context.Context, start bool) (podGeneration, error) {
		if start {
			return podGeneration{}, errors.New("archive failed")
		}
		return podGeneration{UID: "one"}, nil
	}}
	ctx := context.Background()
	a := resumeArgs{Action: "request", Confirmed: true, Key: "one", Handoff: "remaining"}
	if _, err := p.apply(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := p.apply(ctx, resumeArgs{Action: "cancel", Key: a.Key}); err != nil || s.frozen {
		t.Fatal(err)
	}
	a.Key = "two"
	if _, err := p.apply(ctx, a); err == nil {
		t.Fatal("cooldown")
	}
	s.now = func() time.Time { return time.Now().Add(time.Hour) }
	if _, err := p.apply(ctx, a); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if p.step(ctx) == nil {
			t.Fatal("expected archive error")
		}
	}
	if err := p.step(ctx); err != nil || s.frozen || p.h.Phase != "failed" || s.round().Enabled {
		t.Fatalf("unexpected retry %+v", p.h)
	}
}

func TestParentResumeScheduleReconciliation(t *testing.T) {
	agent := newFakeSchedulerAgent(laneParent, laneMonitor)
	s := newScheduler(agent, testLogger())
	now := s.now()
	s.now = func() time.Time { return now }
	due := now.Add(-time.Minute)
	saved := savedSchedule{ID: "aux", Prompt: "check progress", Lane: laneParent, Incarnation: "old", Kind: scheduleSelfPaced, Interval: 5 * time.Minute, Next: due, Expires: now.Add(time.Hour)}
	expired := saved
	expired.ID = "expired"
	expired.Expires = now
	p := &parentCoordinator{s: s, h: parentHandoff{Schedules: []savedSchedule{saved, expired}}}
	p.restoreLocked()
	p.restoreLocked()
	if len(s.schedules) != 1 || s.standingLocked() != nil {
		t.Fatal("expired or stopped schedule resurrected")
	}
	agent.at(laneParent).state.Incarnation = "new"
	s.tick(context.Background())
	if len(agent.at(laneParent).writes) != 1 {
		t.Fatal("missed run")
	}
	if _, err := s.loopNext(workCaller{laneParent, "new"}, loopNextArgs{ID: "aux", Delay: "PT2M"}); err != nil {
		t.Fatal(err)
	}
	s.tick(context.Background())
	if len(agent.at(laneParent).writes) != 1 {
		t.Fatal("duplicate run")
	}
}

func TestParentResumeAtomicIdleBarrier(t *testing.T) {
	parent, monitor, srv := newLanePairTestServer(t, newFakeClaudeRunner())
	pairManagerLanes(parent, monitor)
	ctx := context.WithValue(context.Background(), idlePairKey{}, true)
	monitor.mu.Lock()
	monitor.refreshing = true
	monitor.mu.Unlock()
	if _, _, err := parent.beginCheckpoint(ctx, ""); !errors.Is(err, errClaudeAdmissionClosed) {
		t.Fatal(err)
	}
	monitor.mu.Lock()
	monitor.refreshing = false
	monitor.mu.Unlock()
	_, id, err := parent.beginCheckpoint(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = monitor.enqueueWithReceipt("late", false); !errors.Is(err, errClaudeAdmissionClosed) {
		t.Fatal(err)
	}
	parent.completeCheckpointStream()
	abortClaudeCheckpoint(t, srv.URL, id, 200)
	if !parent.queueState().Idle || !monitor.queueState().Idle {
		t.Fatal("abort did not reopen both lanes")
	}
}
