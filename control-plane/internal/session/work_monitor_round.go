// The monitor's regular round as its owner sees and switches it (AC-P5).
//
// AC-N16 beside this answers where the monitor lane stands *right now* —
// working or resting, and what its recent turns did. That is a different
// question from the one people ask, which is whether the monitor is still
// coming back at all. A lane resting between rounds and a lane with no rounds
// left look identical from AC-N16, and the reassuring reading is the wrong one.
//
// So this is about the schedule rather than the lane: on or off, how often, and
// when it next runs. Interval and NextRunAt are empty when it is off, because a
// remembered "every 30 minutes" printed beside an off switch reads as a round
// that is merely paused.
//
// Keep in step with the sidecar's own shape
// (data-plane/cmd/agent/scheduler_round.go roundView).
package session

// WorkMonitorRound is the whole answer about the standing round.
type WorkMonitorRound struct {
	// Paired is whether the session has a monitoring lane at all. False makes
	// Enabled meaningless rather than false, which is why they are separate:
	// a session running one conversation has nothing to switch, and saying
	// "off" would invite somebody to turn on what cannot exist.
	Paired  bool `json:"paired"`
	Enabled bool `json:"enabled"`
	// ID is the schedule the round is, so this answer and the lane's own
	// schedule list are visibly about one thing.
	ID        string `json:"id,omitempty"`
	Interval  string `json:"interval,omitempty"`
	NextRunAt string `json:"nextRunAt,omitempty"`
	// Running is a round in flight at this moment, which is not what Enabled
	// means — an enabled round is usually between runs.
	Running bool `json:"running,omitempty"`
	// Runs counts the rounds this schedule has started. It restarts with the
	// schedule, because turning the round off and on again makes a new one.
	Runs int `json:"runs,omitempty"`
}

// WorkMonitorRoundSwitch turns the round on or off. Interval is read only when
// Enabled is true and may be empty for the platform's default; turning the
// round off has nothing to configure.
type WorkMonitorRoundSwitch struct {
	Enabled  bool   `json:"enabled"`
	Interval string `json:"interval,omitempty"`
}
