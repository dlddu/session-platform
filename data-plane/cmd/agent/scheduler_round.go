// The monitor's regular round, as something its owner can see and switch
// (AC-P5).
//
// Every other schedule in this process belongs to a model: the lane asked for
// it with loop_create and the lane ends it with schedule_cancel (AC-P1). That
// left the one schedule people actually ask about — "is the monitor still
// watching?" — with no answer outside the pod and no switch at all. A person
// could only be told what the lane was doing right now (AC-N16), which is a
// different question: a monitor between rounds and a monitor with no rounds
// left look the same from there.
//
// So this file gives the pod exactly one standing round, owned by the platform
// rather than by a model:
//
//   - GET  /scheduler/round  — on or off, how often, and when it next runs.
//   - PUT  /scheduler/round  — turn it on at an interval, or turn it off.
//
// Both are on the sidecar's loopback beside /scheduler/state, not under
// /scheduler/mcp, because the whole point is that turning the round on does not
// go through the model. The control plane reaches them through the agent's
// relay (scheduler_round_relay.go).
//
// What this deliberately does not do is keep the round across a new pod. The
// schedules live in this process (AC-P1), so a restart drops this one too — and
// the read then says "off", which is what is true. A switch that claimed "on"
// over a round that no longer exists would be the one failure the whole shape
// is meant to avoid, so the honest "off" is preferred to a remembered "on",
// and bringing the round back is the owner's call.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	// schedulerRoundPath is the sidecar's round route. Keep in sync with the
	// agent's relay (scheduler_round_relay.go agentWorkMonitorRoundPath) and
	// the control plane's client (adapter/agent/work.go).
	schedulerRoundPath = "/scheduler/round"

	// roundDefaultInterval is how often the round runs when the owner names no
	// interval. Half an hour is what the monitor's own loops have used.
	roundDefaultInterval = 30 * time.Minute
)

// errNoMonitorLane is a pod that runs one conversation. The round is the
// monitor's, so there is nothing to switch — and falling back to the person's
// own chat would put the platform's round in their conversation, which is the
// mix-up the lane address exists to prevent (AC-P4).
var errNoMonitorLane = errors.New(
	"this session runs one conversation, so it has no monitoring lane to run a regular round in")

// roundView is the whole answer about the standing round.
//
// Enabled is the fact the screen shows, and it is read from the schedule map
// rather than from anything remembered: if the round is not there, it is off.
// Interval and NextRunAt are absent when it is off — a stale "every 30 minutes"
// beside a switch that is off reads as a round that is merely paused.
type roundView struct {
	// Paired is whether this pod has a monitoring lane at all. False makes
	// Enabled meaningless rather than false, so the two are separate.
	Paired  bool `json:"paired"`
	Enabled bool `json:"enabled"`
	// ID is the schedule the round is, so this answer and the lane's own
	// schedule_list are visibly about the same thing.
	ID        string `json:"id,omitempty"`
	Interval  string `json:"interval,omitempty"`
	NextRunAt string `json:"nextRunAt,omitempty"`
	// Running is a round in flight right now. It is not the same as enabled:
	// an enabled round is usually between runs.
	Running bool `json:"running,omitempty"`
	// Runs is how many rounds this schedule has started since it was turned
	// on. It resets when the round is turned off and on again, because that is
	// a different schedule.
	Runs int `json:"runs,omitempty"`
}

// roundRequest is the switch. Interval is read only when Enabled is true;
// turning the round off has nothing to configure.
type roundRequest struct {
	Enabled  bool   `json:"enabled"`
	Interval string `json:"interval"`
}

// roundPrompt is the whole of what the monitor lane is told when a round comes
// due.
//
// It is a trigger, not instructions: what a round does belongs to the monitor's
// own skills, and restating it here would make the platform a second, divergent
// copy of a contract it does not own. What the platform does say is the two
// things only it knows — that this turn is the regular round rather than a
// person speaking, and that the round is expected to end rather than to hold
// the lane.
//
// Keep this in step with the consuming contract in the plugin marketplace
// (skillset/task-monitoring-lifecycle), which quotes it: a prompt the skill
// cannot recognise is a prompt that reads as a person speaking.
func roundPrompt() string {
	return "session-platform: this is the regular monitoring round, started by the schedule its owner turned on.\n\n" +
		"delivery=round\n\n" +
		"Nobody is speaking to you here. Follow your own monitoring role skills for what a round covers.\n" +
		"Make one pass and return. Work that is still in flight is for the next round — do not wait inside " +
		"this turn for a worker's turn, a restore, or CI.\n" +
		"Do not add, pace or cancel a schedule for this round: it is not yours to hold, and the next round " +
		"is already set."
}

// standingLocked is the pod's standing round, or nil when it is off.
func (s *scheduler) standingLocked() *schedule {
	for _, sched := range s.schedules {
		if sched.standing {
			return sched
		}
	}
	return nil
}

func (s *scheduler) roundViewLocked() roundView {
	paired := s.agent.reaches(laneMonitor)
	sched := s.standingLocked()
	if sched == nil {
		return roundView{Paired: paired}
	}
	return roundView{
		Paired:    paired,
		Enabled:   true,
		ID:        sched.id,
		Interval:  isoDuration(sched.interval),
		NextRunAt: formatScheduleTime(sched.nextRun),
		Running:   s.runLocked(sched) != nil,
		Runs:      sched.runs,
	}
}

// monitorOn is whether the monitor lane has a round coming, whoever set it. A
// scheduler that is frozen for a parent resume starts nothing, so it is not on.
func (s *scheduler) monitorOn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.frozen {
		return false
	}
	for _, sched := range s.schedules {
		if sched.dest() == laneMonitor {
			return true
		}
	}
	return false
}

func (s *scheduler) round() roundView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.roundViewLocked()
}

// setRound turns the round on at an interval, or off. It is idempotent in both
// directions: turning on an already-on round re-registers it at the interval
// given, and turning off a round that is already off is not an error.
//
// A re-registration replaces rather than adds, so repeating the call cannot
// walk the session's schedule limit upward — and the replacement is a new
// schedule with a new id, because its interval and therefore its whole future
// is different from the one it replaced.
func (s *scheduler) setRound(req roundRequest) (roundView, error) {
	interval := roundDefaultInterval
	if req.Enabled && req.Interval != "" {
		d, err := parseLoopDelay("interval", req.Interval)
		if err != nil {
			return roundView{}, err
		}
		interval = d
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.frozen {
		return roundView{}, errResumeFrozen
	}
	if !s.agent.reaches(laneMonitor) {
		return roundView{}, errNoMonitorLane
	}
	existing := s.standingLocked()
	if !req.Enabled {
		if existing != nil {
			delete(s.schedules, existing.id)
			s.logger.Info("scheduler: standing round turned off", "schedule", existing.id)
		}
		return s.roundViewLocked(), nil
	}
	// The limit is the session's (AC-P1). A replacement frees its own slot
	// first, so only a genuinely new round can be refused by it.
	if existing != nil {
		delete(s.schedules, existing.id)
	}
	if len(s.schedules) >= schedulerMaxSchedules {
		return roundView{}, fmt.Errorf(
			"this session already has %d schedules across its conversations; cancel one before turning the round on",
			schedulerMaxSchedules)
	}
	sched := &schedule{
		kind:     scheduleFixed,
		prompt:   roundPrompt(),
		interval: interval,
		// Now, so turning the round on shows its first pass rather than a wait
		// of one interval before anything happens.
		nextRun:  s.now(),
		owner:    workCaller{lane: laneMonitor},
		standing: true,
	}
	for {
		sched.id = s.newID()
		if _, taken := s.schedules[sched.id]; !taken {
			break
		}
	}
	s.schedules[sched.id] = sched
	s.logger.Info("scheduler: standing round turned on",
		"schedule", sched.id, "interval", isoDuration(interval))
	return s.roundViewLocked(), nil
}

// serveRound is the owner's read and switch. The refusals are told apart
// because the next move differs: a pod with no monitoring lane is a session
// shape the switch does not apply to (409), and an interval outside the
// scheduler's range is the caller's to fix (400).
func (s *scheduler) serveRound(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeRound(w, http.StatusOK, s.round())
	case http.MethodPut:
		var req roundRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
			roundError(w, http.StatusBadRequest, "the round switch could not be read as JSON")
			return
		}
		view, err := s.setRound(req)
		switch {
		case errors.Is(err, errNoMonitorLane):
			roundError(w, http.StatusConflict, err.Error())
		case err != nil:
			roundError(w, http.StatusBadRequest, err.Error())
		default:
			writeRound(w, http.StatusOK, view)
		}
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
		roundError(w, http.StatusMethodNotAllowed, "the monitoring round accepts GET and PUT")
	}
}

func writeRound(w http.ResponseWriter, status int, view roundView) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(view)
}

func roundError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
