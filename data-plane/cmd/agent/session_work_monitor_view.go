// Where the monitor lane stands, as a reader outside the session gets it
// (AC-N16).
//
// A person's answer is named to the monitor lane once, the moment it lands
// (session_work_answer_notice.go), and the lane runs it in its own conversation.
// The work views answer about *tasks*; none of them is about the lane, so an
// operator's only recourse was reading the monitor's transcript and inferring.
//
// So this is one read that says whether the lane is working and what this run
// of it has been doing, and for each answer how far it can be trusted. Three
// distinctions are the whole point of the shape:
//
//   - **Not paired, versus a resting monitor.** A manager running a single lane
//     has no monitor; it answers `paired: false` and nothing else.
//   - **Idle, versus not observed.** Whether the lane is working is the lane's
//     own answer, and if it does not give one this says so (`observed: false`
//     with the reason). A zero value here would paint an unreachable lane as a
//     resting one — the exact failure an operator opens this to catch.
//   - **This run, versus the monitor's history.** The recent activity is the
//     lane's own in-memory receipts, which a restart empties (manager_lane.go),
//     so the answer says it is only this run's.
//
// There is no queue of owed notices: a notice is one hop that is not recorded,
// and an answer it missed is an open turn the monitor's round finds in the work
// records. What this is not: it starts nothing, cancels nothing and re-sends
// nothing — every hop it makes is a GET.
package main

import (
	"context"
	"net/http"
)

const (
	// managerWorkDBWorkMonitorPath is this view's path on the sidecar. Keep in sync
	// with data-plane/cmd/agent (agentWorkMonitorPath derivation) and
	// control-plane/internal/adapter/agent (WorkMonitor).
	managerWorkDBWorkMonitorPath = "/manager-work-db/work/monitor"
)

// monitorLaneStanding is the lane's own answer about itself.
type monitorLaneStanding struct {
	// Observed is whether the lane answered at all. Everything below it is
	// meaningless when this is false, which is why they are omitted rather than
	// zeroed.
	Observed bool `json:"observed"`
	// Unobserved is why there is no answer, in the lane's own words where it
	// gave them. Present only when Observed is false.
	Unobserved string `json:"unobserved,omitempty"`
	// Epoch is the run of the lane this answer is about. A reader that kept the
	// previous one can tell the lane restarted between two reads — which is the
	// only way to learn that from outside, because the lane's conversation and
	// its receipts both start again and neither says it used to be otherwise.
	Epoch string `json:"epoch,omitempty"`
	// Working is a lane that would not start a new prompt immediately: it is
	// running a turn, has one queued, or is held by a checkpoint, a restore or a
	// plugin refresh. It is the negation of the lane's own idle, so the two
	// cannot disagree.
	Working bool `json:"working,omitempty"`
	// Finished is how many turns this run of the lane has completed. It resets
	// with the run, like Epoch, and it is here because it is the cheapest
	// evidence that a lane which looks idle has in fact been doing things.
	Finished uint64 `json:"finished,omitempty"`
}

// monitorActivityView is what this run of the lane has been doing. It is the
// volatile half: the lane keeps its receipts in memory, so a restart empties
// this and Scope says so rather than letting an empty list read as a quiet
// monitor.
type monitorActivityView struct {
	// Scope is always "this_lane_run". It is a constant in the answer rather
	// than a sentence in a document because the one thing a reader must not do
	// is take this list for the monitor's history.
	Scope    string `json:"scope"`
	Observed bool   `json:"observed"`
	// Unobserved is why there is no list. Present only when Observed is false,
	// and distinct from an empty list for the usual reason.
	Unobserved string            `json:"unobserved,omitempty"`
	Turns      []laneTurnSummary `json:"turns"`
	Kept       int               `json:"kept,omitempty"`
	Truncated  bool              `json:"truncated,omitempty"`
}

// monitorLaneView is the whole answer.
type monitorLaneView struct {
	// Paired is whether this session runs a monitor lane at all. False is not a
	// degraded pair: it is a manager with one conversation, which is every
	// session created before the pair and every workload that is not a manager.
	// Everything below is absent for one, rather than empty.
	Paired   bool                 `json:"paired"`
	Lane     *monitorLaneStanding `json:"lane,omitempty"`
	Activity *monitorActivityView `json:"activity,omitempty"`
}

// monitorActivityScope is Scope's one value. Named so that the app and the
// tests cannot disagree with this file about the spelling.
const monitorActivityScope = "this_lane_run"

// serveWorkMonitor answers where the monitor lane stands.
func (s *managerWorkDB) serveWorkMonitor(w http.ResponseWriter, r *http.Request) {
	if !workViewPreamble(w, r, "the monitor lane view") {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), managerWorkDBCallTimeout)
	defer cancel()
	result, err := s.workMonitorView(ctx)
	writeWorkView(w, s, "monitor lane view", result, err)
}

// workMonitorView assembles the answer: the lane's own account of itself, then
// what this run of it has been doing.
func (s *managerWorkDB) workMonitorView(ctx context.Context) (monitorLaneView, error) {
	if !s.hasMonitorLane() {
		return monitorLaneView{Paired: false}, nil
	}
	view := monitorLaneView{Paired: true}
	standing := monitorLaneStanding{}
	state, laneErr := s.monitorLane.standing(ctx)
	if laneErr != nil {
		// The reason is carried, not swallowed: an operator looking at a stalled
		// monitor needs to know whether the lane is busy or unreachable, and
		// those read identically without it.
		standing.Unobserved = laneErr.Error()
		s.logger.Info("the monitor lane's standing could not be read", "err", laneErr)
	} else {
		standing.Observed = true
		standing.Epoch = state.Epoch
		standing.Working = !state.Idle
		standing.Finished = state.Finished
	}
	view.Lane = &standing

	activity := monitorActivityView{Scope: monitorActivityScope, Turns: []laneTurnSummary{}}
	if !standing.Observed {
		// Not asked at all. The lane that would not say whether it is working
		// will not list what it did either, and a second failed hop would only
		// restate the first.
		activity.Unobserved = standing.Unobserved
	} else if page, turnsErr := s.monitorLane.recentTurns(ctx); turnsErr != nil {
		activity.Unobserved = turnsErr.Error()
		s.logger.Info("the monitor lane's recent turns could not be read", "err", turnsErr)
	} else {
		activity.Observed = true
		activity.Turns = page.Turns
		activity.Kept = page.Kept
		activity.Truncated = page.Truncated
	}
	view.Activity = &activity
	return view, nil
}
