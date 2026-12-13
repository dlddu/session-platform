package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func getWorkMonitor(t *testing.T, srv *httptest.Server, id string) (int, session.WorkMonitorView) {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/v1/sessions/" + id + "/work/monitor")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var view session.WorkMonitorView
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&view); err != nil {
			t.Fatal(err)
		}
	}
	return resp.StatusCode, view
}

// A session running one conversation has no monitor to be behind, and says so.
// The alternative — an empty queue — reads as a monitor that is caught up, and
// there is no monitor at all.
func TestWorkMonitor_ASingleLaneSessionIsNotACaughtUpMonitor(t *testing.T) {
	srv, stub := workServer(t)
	stub.LanePaired(false)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "single", "workloadType": "codex-chat"})

	status, view := getWorkMonitor(t, srv, s.ID)
	if status != http.StatusOK {
		t.Fatalf("reading where the monitor stands = %d, want 200", status)
	}
	if view.Paired {
		t.Fatal("a single-lane session was reported as running a monitor lane")
	}
	if view.Lane != nil || view.Queue != nil || view.Activity != nil {
		t.Fatalf("a session with no monitor answered about one: %+v", view)
	}
}

// The distinctions the shape exists for reach a reader outside the session
// intact: a lane that did not answer, a prompt that went with a previous run,
// and an activity list that says it is only this run's.
func TestWorkMonitor_CarriesTheDistinctionsAReaderCannotRecover(t *testing.T) {
	srv, stub := workServer(t)
	stub.LanePaired(true)
	stub.MonitorView = session.WorkMonitorView{
		Lane: &session.WorkMonitorLane{
			Observed: true, Epoch: "e7", Working: true, Finished: 12,
		},
		Queue: &session.WorkMonitorQueue{
			Durable: true,
			Handovers: []session.WorkMonitorHandover{
				{
					TurnID: 41, TaskID: "task-moved", SourceID: "app-req-1",
					State: "delivered", Outcome: session.WorkMonitorOutcomeLost, Attempts: 2,
					RecordedAt: "2026-12-03T00:00:00Z",
				},
				{
					TurnID: 42, TaskID: "task-moved", SourceID: "app-req-2",
					State: "pending", Outcome: session.WorkMonitorOutcomeWaiting, Attempts: 1,
				},
				{
					TurnID: 43, TaskID: "task-fresh", SourceID: "app-req-3",
					State: "delivered", Outcome: session.WorkMonitorOutcomeUnobserved, Attempts: 1,
				},
			},
			Waiting: 1, Lost: 1, Total: 3, Truncated: true,
		},
		Activity: &session.WorkMonitorActivity{
			Scope: session.WorkMonitorActivityScope, Observed: true,
			Turns: []session.WorkMonitorTurn{
				{Ticket: "e7-9", State: "done", Seq: 9, Status: "error",
					QueuedAt: "2026-12-03T00:01:00Z", EndedAt: "2026-12-03T00:05:00Z"},
			},
			Kept: 4, Truncated: true,
		},
	}
	_, s := createRaw(t, srv.URL, map[string]any{"name": "paired", "workloadType": "codex-chat"})

	status, view := getWorkMonitor(t, srv, s.ID)
	if status != http.StatusOK || !view.Paired {
		t.Fatalf("reading a paired session = %d %+v", status, view)
	}
	if view.Lane == nil || !view.Lane.Observed || view.Lane.Epoch != "e7" ||
		!view.Lane.Working || view.Lane.Finished != 12 {
		t.Fatalf("the lane's own answer did not survive the hop: %+v", view.Lane)
	}
	if view.Queue == nil || !view.Queue.Durable || view.Queue.Total != 3 ||
		len(view.Queue.Handovers) != 3 {
		t.Fatalf("the queue did not survive the hop: %+v", view.Queue)
	}
	if !view.Queue.Truncated {
		t.Error("a queue shown as a window lost the fact that it is one")
	}
	if view.Queue.Waiting != 1 || view.Queue.Lost != 1 {
		t.Errorf("counts = waiting %d, lost %d; want 1 and 1",
			view.Queue.Waiting, view.Queue.Lost)
	}
	// The three outcomes a reader must be able to tell apart arrive as three
	// different words, not as one "not done".
	outcomes := map[string]string{}
	for _, row := range view.Queue.Handovers {
		outcomes[row.SourceID] = row.Outcome
	}
	for request, want := range map[string]string{
		"app-req-1": session.WorkMonitorOutcomeLost,
		"app-req-2": session.WorkMonitorOutcomeWaiting,
		"app-req-3": session.WorkMonitorOutcomeUnobserved,
	} {
		if outcomes[request] != want {
			t.Errorf("request %s = %q, want %q", request, outcomes[request], want)
		}
	}
	if view.Activity == nil || view.Activity.Scope != session.WorkMonitorActivityScope {
		t.Fatalf("the activity's scope = %+v, want %q — without it the list reads as the monitor's history",
			view.Activity, session.WorkMonitorActivityScope)
	}
	if len(view.Activity.Turns) != 1 || view.Activity.Turns[0].Status != "error" {
		t.Fatalf("the activity did not survive the hop: %+v", view.Activity)
	}
	if view.Activity.Kept != 4 || !view.Activity.Truncated {
		t.Errorf("the activity held %d and said truncated=%v, want 4 and true",
			view.Activity.Kept, view.Activity.Truncated)
	}
	// Nothing was asked of the lane and nothing was stored: the panel is a
	// reader, and a reader that could queue a prompt would be a second way to
	// do a thing that must happen once.
	if stub.MonitorReads == 0 {
		t.Error("the stub served no monitor view")
	}
	if len(stub.ReviewAnswers) != 0 {
		t.Fatalf("reading where the monitor stands stored something: %+v", stub.ReviewAnswers)
	}
	if writes := stub.LaneWrites(s.Pod, session.LaneMonitor); len(writes) != 0 {
		t.Fatalf("reading where the monitor stands wrote to the lane: %+v", writes)
	}
}

// An unreachable lane is reported as not observed, with the reason, rather than
// as a resting one. This is the reading the whole view exists to prevent, so it
// is asserted on the way out of the control plane and not only in the pod.
func TestWorkMonitor_AnUnreachableLaneIsNotARestingOne(t *testing.T) {
	srv, stub := workServer(t)
	stub.LanePaired(true)
	stub.MonitorView = session.WorkMonitorView{
		Lane: &session.WorkMonitorLane{
			Observed: false, Unobserved: "the monitor lane answered 503: not answering about itself",
		},
		Queue: &session.WorkMonitorQueue{Durable: true, Handovers: []session.WorkMonitorHandover{}},
		Activity: &session.WorkMonitorActivity{
			Scope: session.WorkMonitorActivityScope, Observed: false,
			Unobserved: "the monitor lane answered 503: not answering about itself",
			Turns:      []session.WorkMonitorTurn{},
		},
	}
	_, s := createRaw(t, srv.URL, map[string]any{"name": "unreachable", "workloadType": "codex-chat"})

	status, view := getWorkMonitor(t, srv, s.ID)
	if status != http.StatusOK {
		t.Fatalf("reading an unreachable lane = %d, want 200 — it is an answer, not a failure", status)
	}
	if view.Lane == nil || view.Lane.Observed {
		t.Fatalf("an unreachable lane was reported as observed: %+v", view.Lane)
	}
	if view.Lane.Working {
		t.Error("an unreachable lane was reported as working")
	}
	if view.Lane.Unobserved == "" {
		t.Error("the reason the lane was not observed did not reach the reader")
	}
	if view.Activity == nil || view.Activity.Observed || view.Activity.Unobserved == "" {
		t.Fatalf("the activity of an unreachable lane: %+v", view.Activity)
	}
	// Paired is still true. The pair exists; it is the observation that is
	// missing, and reporting the session as unpaired would hide a broken
	// monitor behind a session shape.
	if !view.Paired {
		t.Error("a paired session whose lane would not answer was reported as unpaired")
	}
}

// The route is scoped and classified like every other session-id read: a type
// that keeps no work records cannot be asked, an absent session is not found,
// and a session with no live pod is unavailable rather than unpaired.
func TestWorkMonitor_RefusalsAndScope(t *testing.T) {
	srv, stub := workServer(t)
	stub.LanePaired(true)

	_, shell := createRaw(t, srv.URL, map[string]any{"name": "shell", "workloadType": "shell"})
	if status, _ := getWorkMonitor(t, srv, shell.ID); status != http.StatusNotImplemented {
		t.Fatalf("a session type that keeps no work records = %d, want 501", status)
	}
	if status, _ := getWorkMonitor(t, srv, "sess-does-not-exist"); status != http.StatusNotFound {
		t.Fatalf("an absent session = %d, want 404", status)
	}

	// A read is a GET. A POST to the same path is not this route.
	_, s := createRaw(t, srv.URL, map[string]any{"name": "written", "workloadType": "codex-chat"})
	resp, err := http.Post(srv.URL+"/api/v1/sessions/"+s.ID+"/work/monitor", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("writing to where the monitor stands was answered as a read")
	}
}

// The view and the lane inventory answer about the same pairing. Two surfaces
// that could disagree about whether a session runs a monitor would make one of
// them the wrong one to look at, and a reader has no way to tell which.
func TestWorkMonitor_AgreesWithTheLaneInventoryAboutThePairing(t *testing.T) {
	srv, stub := workServer(t)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "pairing", "workloadType": "codex-chat"})

	for _, paired := range []bool{true, false} {
		stub.LanePaired(paired)
		_, view := getWorkMonitor(t, srv, s.ID)
		if view.Paired != paired {
			t.Errorf("the monitor view says paired=%v where the pod runs paired=%v",
				view.Paired, paired)
		}
	}
}
