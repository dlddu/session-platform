// Reading and switching the monitor's regular round (AC-P5).
//
// Both go through workReadable, the same gate the work reads use: the session
// has to exist, be a session that keeps a monitoring lane, and be holding a pod
// right now. The last one matters more here than for a read — the schedules
// live in that pod's sidecar (AC-P1), so a snapshotted session has no round to
// report and nowhere to put one, and answering "off" for it would invite a
// switch that could not land.
package service

import (
	"context"
	"fmt"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// monitorRoundAgent is the capability behind the round. A deployment whose
// agent client predates it answers unsupported rather than "off", because an
// agent that cannot be asked and a round that is not running are different
// facts and only one of them offers a switch.
type monitorRoundAgent interface {
	WorkMonitorRound(ctx context.Context, pod string) (session.WorkMonitorRound, error)
	SetWorkMonitorRound(
		ctx context.Context, pod string, sw session.WorkMonitorRoundSwitch,
	) (session.WorkMonitorRound, error)
}

// WorkMonitorRound reads whether the session's regular monitoring round is on,
// how often it runs and when it next runs.
func (s *Service) WorkMonitorRound(ctx context.Context, id string) (session.WorkMonitorRound, error) {
	sess, _, err := s.workReadable(ctx, id)
	if err != nil {
		return session.WorkMonitorRound{}, err
	}
	agentR, ok := s.agent.(monitorRoundAgent)
	if !ok {
		return session.WorkMonitorRound{}, fmt.Errorf(
			"%w: this deployment's agent cannot be asked about the monitoring round",
			session.ErrWorkUnsupported)
	}
	return agentR.WorkMonitorRound(ctx, sess.Pod)
}

// SetWorkMonitorRound turns the round on at an interval, or off.
//
// It does not touch the session's conversations: no prompt is written here and
// no turn is started. What it changes is the schedule, and the first pass of a
// round just turned on is queued by the scheduler's own tick in the monitoring
// lane — so turning the round on never puts anything in the person's chat.
func (s *Service) SetWorkMonitorRound(
	ctx context.Context, id string, sw session.WorkMonitorRoundSwitch,
) (session.WorkMonitorRound, error) {
	sess, _, err := s.workReadable(ctx, id)
	if err != nil {
		return session.WorkMonitorRound{}, err
	}
	agentR, ok := s.agent.(monitorRoundAgent)
	if !ok {
		return session.WorkMonitorRound{}, fmt.Errorf(
			"%w: this deployment's agent cannot switch the monitoring round",
			session.ErrWorkUnsupported)
	}
	return agentR.SetWorkMonitorRound(ctx, sess.Pod, sw)
}
