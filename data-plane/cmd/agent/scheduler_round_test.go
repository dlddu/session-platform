// The monitor's regular round, switched by its owner rather than by a model
// (AC-P5).
//
// What these assert is the one property the whole shape exists for: the answer
// a screen shows is the scheduler's actual state. So every test here reads the
// round back through the same route a caller uses, and the positive cases also
// look at the schedule map behind it — an answer that agreed with itself while
// disagreeing with the scheduler would be exactly the failure being prevented.
package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// pairedRoundScheduler is a manager pod: a person's chat and a monitoring lane.
func pairedRoundScheduler(t *testing.T) (*scheduler, *fakeSchedulerAgent, *testClock) {
	t.Helper()
	s, _, clock := newTestScheduler(t)
	agent := newFakeSchedulerAgent(laneParent, laneMonitor)
	s.agent = agent
	return s, agent, clock
}

// roundThrough drives the round route the way the agent's relay does, so the
// tests exercise the handler and its statuses rather than the methods behind it.
func roundThrough(t *testing.T, s *scheduler, method, body string) (int, roundView) {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, schedulerRoundPath, reader)
	rec := httptest.NewRecorder()
	s.serveRound(rec, req)
	var view roundView
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
			t.Fatalf("decode round answer %q: %v", rec.Body.String(), err)
		}
	}
	return rec.Code, view
}

func TestTheRoundIsOffUntilSomebodyTurnsItOn(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)

	code, view := roundThrough(t, s, http.MethodGet, "")
	if code != http.StatusOK {
		t.Fatalf("read the round: status %d, want 200", code)
	}
	if !view.Paired {
		t.Error("a manager pod with a monitoring lane answered paired=false")
	}
	if view.Enabled {
		t.Error("the round is on before anybody turned it on")
	}
	// Off means off all the way down: an interval or a next run beside an off
	// switch reads as a round that is merely paused.
	if view.Interval != "" || view.NextRunAt != "" || view.ID != "" {
		t.Errorf("an off round carried interval=%q nextRunAt=%q id=%q; want all empty",
			view.Interval, view.NextRunAt, view.ID)
	}
	if len(s.schedules) != 0 {
		t.Errorf("the scheduler holds %d schedules for an off round; want 0", len(s.schedules))
	}
}

func TestTurningTheRoundOnRegistersItOnTheMonitoringLane(t *testing.T) {
	s, _, clock := pairedRoundScheduler(t)

	code, view := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT30M"}`)
	if code != http.StatusOK {
		t.Fatalf("turn the round on: status %d, want 200", code)
	}
	if !view.Enabled || view.Interval != "PT30M" {
		t.Errorf("the switch answered enabled=%v interval=%q; want true PT30M", view.Enabled, view.Interval)
	}
	// Now, not one interval from now: turning the round on should show a first
	// pass rather than half an hour of nothing.
	if want := formatScheduleTime(clock.now()); view.NextRunAt != want {
		t.Errorf("the first round is at %q; want %q (now)", view.NextRunAt, want)
	}

	// The answer has to be the scheduler's state, not an echo of the request.
	if len(s.schedules) != 1 {
		t.Fatalf("the scheduler holds %d schedules; want 1", len(s.schedules))
	}
	sched := s.standingLocked()
	if sched == nil {
		t.Fatal("the schedule the switch made is not marked as the standing round")
	}
	if sched.id != view.ID {
		t.Errorf("the answer names schedule %q; the scheduler holds %q", view.ID, sched.id)
	}
	if sched.owner.lane != laneMonitor {
		t.Errorf("the round runs in lane %q; want %q", sched.owner.lane, laneMonitor)
	}
	if sched.kind != scheduleFixed || sched.interval != 30*time.Minute {
		t.Errorf("the round is %q every %v; want a fixed loop every 30m", sched.kind, sched.interval)
	}
	if !sched.standing {
		t.Error("the round is not marked standing, so it would expire and the model could cancel it")
	}
	// A reading of the round is only as good as the prompt it will send: a
	// round the monitor cannot recognise reads to it as a person speaking.
	if !strings.Contains(sched.prompt, "delivery=round") {
		t.Errorf("the round prompt does not name itself a round: %q", sched.prompt)
	}
}

func TestTheRoundRunsOnTheMonitoringLaneAndNotInThePersonsChat(t *testing.T) {
	s, agent, clock := pairedRoundScheduler(t)
	if code, _ := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT30M"}`); code != http.StatusOK {
		t.Fatalf("turn the round on: status %d", code)
	}

	s.tick(context.Background())

	if got := agent.writeCount(laneMonitor); got != 1 {
		t.Errorf("the monitoring lane got %d rounds; want exactly 1", got)
	}
	if got := agent.writeCount(laneParent); got != 0 {
		t.Errorf("the person's chat got %d prompts; want 0", got)
	}
	if wrote := agent.wrote(laneMonitor); len(wrote) == 1 && !strings.Contains(wrote[0], "session-platform:") {
		t.Errorf("the round arrived without saying who sent it: %q", wrote[0])
	}
	// A round in flight is not the same fact as an enabled round, and the read
	// has to keep them apart.
	_, view := roundThrough(t, s, http.MethodGet, "")
	if !view.Enabled || !view.Running {
		t.Errorf("mid-round the read says enabled=%v running=%v; want both true", view.Enabled, view.Running)
	}

	// Once the round ends the loop keeps going, at its interval.
	agent.finishTurn(laneMonitor)
	clock.advance(time.Second)
	s.tick(context.Background())
	_, view = roundThrough(t, s, http.MethodGet, "")
	if !view.Enabled || view.Running {
		t.Errorf("after the round the read says enabled=%v running=%v; want enabled, not running", view.Enabled, view.Running)
	}
	if view.Runs != 1 {
		t.Errorf("the round has run %d times; want 1", view.Runs)
	}
}

func TestTurningTheRoundOffEndsTheSchedule(t *testing.T) {
	s, agent, clock := pairedRoundScheduler(t)
	if code, _ := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT1M"}`); code != http.StatusOK {
		t.Fatalf("turn the round on: status %d", code)
	}

	code, view := roundThrough(t, s, http.MethodPut, `{"enabled":false}`)
	if code != http.StatusOK {
		t.Fatalf("turn the round off: status %d, want 200", code)
	}
	if view.Enabled || view.Interval != "" || view.NextRunAt != "" {
		t.Errorf("after turning it off: enabled=%v interval=%q nextRunAt=%q; want off and empty",
			view.Enabled, view.Interval, view.NextRunAt)
	}
	if len(s.schedules) != 0 {
		t.Errorf("the scheduler still holds %d schedules; want 0", len(s.schedules))
	}

	// Off has to mean no more rounds, not just a different answer.
	clock.advance(time.Hour)
	s.tick(context.Background())
	if got := agent.writeCount(laneMonitor); got != 0 {
		t.Errorf("a round ran after the switch was turned off: %d prompts", got)
	}
}

func TestSwitchingTheRoundIsIdempotentInBothDirections(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)

	// Pressing "off" on an already-off round is not an error — a client
	// retrying a reply it never saw must not be told something went wrong.
	if code, view := roundThrough(t, s, http.MethodPut, `{"enabled":false}`); code != http.StatusOK || view.Enabled {
		t.Errorf("turning off an off round: status %d enabled=%v; want 200 and off", code, view.Enabled)
	}

	if code, _ := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT30M"}`); code != http.StatusOK {
		t.Fatal("turn the round on")
	}
	for i := 0; i < 3; i++ {
		if code, view := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT30M"}`); code != http.StatusOK || !view.Enabled {
			t.Fatalf("re-registering the round: status %d enabled=%v", code, view.Enabled)
		}
	}
	// Repeating the switch must not walk the session's schedule limit upward.
	if len(s.schedules) != 1 {
		t.Errorf("after four presses the scheduler holds %d schedules; want 1", len(s.schedules))
	}
}

func TestTheRoundDoesNotExpireTheWayAModelsLoopDoes(t *testing.T) {
	s, agent, clock := pairedRoundScheduler(t)
	if code, _ := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT1H"}`); code != http.StatusOK {
		t.Fatalf("turn the round on: status %d", code)
	}

	// A model's loop is capped at seven days. An "on" that silently became
	// "off" after a week would be the display disagreeing with the schedule,
	// which is the thing this must not do.
	clock.advance(schedulerMaxLifetime + 24*time.Hour)
	s.tick(context.Background())

	_, view := roundThrough(t, s, http.MethodGet, "")
	if !view.Enabled {
		t.Error("the round expired on its own; a round ends when somebody turns it off")
	}
	if got := agent.writeCount(laneMonitor); got == 0 {
		t.Error("the round stopped running after the model loop lifetime")
	}
}

func TestTheModelCannotCancelTheRoundItDoesNotOwn(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)
	if code, _ := roundThrough(t, s, http.MethodPut, `{"enabled":true,"interval":"PT30M"}`); code != http.StatusOK {
		t.Fatalf("turn the round on: status %d", code)
	}
	id := s.standingLocked().id

	// The monitoring lane itself — the round's own destination, so this is the
	// one caller that owns every other schedule there.
	_, err := s.cancel(workCaller{lane: laneMonitor}, scheduleIDArgs{ID: id})
	if err == nil {
		t.Fatal("the monitoring lane cancelled the round its owner turned on")
	}
	if !strings.Contains(err.Error(), "turned on and off by its owner") {
		t.Errorf("the refusal does not say where the switch is: %v", err)
	}
	if s.standingLocked() == nil {
		t.Error("the refusal still removed the round")
	}

	// And it is still the lane's own loops it can end.
	own, err := s.loopCreate(workCaller{lane: laneMonitor}, loopCreateArgs{Prompt: "watch", Interval: "PT5M"})
	if err != nil {
		t.Fatalf("the monitoring lane could not make its own loop: %v", err)
	}
	if _, err := s.cancel(workCaller{lane: laneMonitor}, scheduleIDArgs{ID: own.ID}); err != nil {
		t.Errorf("the monitoring lane could not cancel its own loop: %v", err)
	}
}

func TestASessionWithOneConversationHasNoRoundToSwitch(t *testing.T) {
	// The default test scheduler is a pod running one conversation.
	s, _, _ := newTestScheduler(t)

	code, view := roundThrough(t, s, http.MethodGet, "")
	if code != http.StatusOK {
		t.Fatalf("read the round: status %d, want 200", code)
	}
	if view.Paired || view.Enabled {
		t.Errorf("a single-conversation pod answered paired=%v enabled=%v; want both false", view.Paired, view.Enabled)
	}

	// Refused by name rather than quietly registered in the person's own chat,
	// which is the mix-up the lane address exists to prevent (AC-P4).
	rec := httptest.NewRecorder()
	s.serveRound(rec, httptest.NewRequest(http.MethodPut, schedulerRoundPath, strings.NewReader(`{"enabled":true}`)))
	if rec.Code != http.StatusConflict {
		t.Errorf("turning the round on without a monitoring lane: status %d, want 409", rec.Code)
	}
	if len(s.schedules) != 0 {
		t.Errorf("it registered %d schedules anyway", len(s.schedules))
	}
}

func TestTheRoundTakesOnlyIntervalsTheSchedulerWouldTake(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)

	for _, body := range []string{
		`{"enabled":true,"interval":"PT30S"}`,
		`{"enabled":true,"interval":"PT25H"}`,
		`{"enabled":true,"interval":"half an hour"}`,
		`{"enabled":true,"interval":"30m"}`,
	} {
		rec := httptest.NewRecorder()
		s.serveRound(rec, httptest.NewRequest(http.MethodPut, schedulerRoundPath, strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", body, rec.Code)
		}
		if len(s.schedules) != 0 {
			t.Fatalf("%s: it registered a round anyway", body)
		}
	}

	// No interval is the platform's default rather than a refusal.
	code, view := roundThrough(t, s, http.MethodPut, `{"enabled":true}`)
	if code != http.StatusOK || view.Interval != isoDuration(roundDefaultInterval) {
		t.Errorf("default interval: status %d interval=%q; want 200 and %s",
			code, view.Interval, isoDuration(roundDefaultInterval))
	}
}

func TestTheRoundRouteRefusesWhatItDoesNotAnswer(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)

	rec := httptest.NewRecorder()
	s.serveRound(rec, httptest.NewRequest(http.MethodDelete, schedulerRoundPath, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE on the round: status %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodPut) {
		t.Errorf("the refusal does not say what is allowed: %q", allow)
	}

	rec = httptest.NewRecorder()
	s.serveRound(rec, httptest.NewRequest(http.MethodPut, schedulerRoundPath, strings.NewReader("not json")))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("a malformed switch: status %d, want 400", rec.Code)
	}
}

// The round is reached on the sidecar's own paths, not under the MCP prefix a
// model's address lives on — which is what "not through the model" means in
// routing terms.
func TestTheRoundIsNotOnAnyModelFacingPath(t *testing.T) {
	s, _, _ := pairedRoundScheduler(t)
	behind := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	handler := withScheduler(behind, s)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, schedulerRoundPath, nil))
	if rec.Code != http.StatusOK {
		t.Errorf("the round route is not mounted: status %d", rec.Code)
	}

	// Under the lane prefix the same suffix is a lane address, and the
	// scheduler must read it as one (and refuse it) rather than as the round.
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, schedulerLanePathPrefix+"/monitor/e1/round", nil))
	if rec.Code == http.StatusOK {
		t.Error("a model-facing lane path reached the round route")
	}
}
