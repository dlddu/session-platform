// The review answer notice: telling the monitor lane that a person has
// answered (AC-N14).
//
// A task in review is one the monitor stops looking at until the person acts,
// so without this a review answer sat in the records until the monitor's next
// standing round. The review answer route (session_work_http.go) stores the
// turn and then names the task and the turn to this pod's monitor lane over the
// hop the parent's own handover uses (session_work_lane.go).
//
// The notice is sent once and not recorded (2026-12-13). A hop that fails, a
// lane that restarts with the prompt still queued, or a sidecar that dies
// between the commit and the hop all fall back to the monitor's standing round,
// which rediscovers the open turn from the records regardless. That costs the
// delay this path exists to remove, never the answer itself — the turn is the
// record. What took the durable notice row, its claim lease and its
// re-delivery away is that this fallback was always there: they bought a faster
// recovery of a rare failure at the price of a table, a state machine and a
// view of its queue.
//
// The words are not in the prompt. They are in the turn, and a second copy
// could disagree with the record.
package main

import (
	"context"
	"strconv"
)

// hasMonitorLane reports whether this sidecar has a monitor lane to send a
// notice to. A manager running one lane has none, and that is not a degraded
// mode: the single lane is the one that reads the records, so there is nobody
// to notify — and sending it to the parent instead would put the platform's
// words into the person's own conversation.
func (s *managerWorkDB) hasMonitorLane() bool { return s.monitorLane != nil }

// sendAnswerNotice names one stored answer to the monitor lane, once. It runs
// after the storing transaction has committed: the hop is a network call, and
// holding the slot's single connection across one would stop every other reader
// of this database for its duration. It reports whether the lane took it.
func (s *managerWorkDB) sendAnswerNotice(ctx context.Context, taskID string, turnID int64) bool {
	if _, err := s.monitorLane.ask(ctx, answerNoticePrompt(taskID, turnID)); err != nil {
		s.logger.Info("the monitor lane did not take a review answer notice; its standing round will find the turn",
			"task", taskID, "turn", turnID, "err", err)
		return false
	}
	return true
}

// answerNoticePrompt is the whole of what the monitor lane is told.
//
// Keep this in step with the consuming contract in the plugin marketplace
// (skillset/task-lifecycle/references/review-answer-notice.md), which quotes
// it: a prompt the skill cannot recognise is a prompt that reads as a person
// speaking.
func answerNoticePrompt(taskID string, turnID int64) string {
	return "session-platform: a person has sent a review answer on a task that was waiting for their judgement.\n\n" +
		"task_id=" + taskID +
		" turn_id=" + strconv.FormatInt(turnID, 10) +
		" delivery=" + answerNoticeID(turnID) + "\n\n" +
		"Read that one task and that one turn out of the work records before you decide anything. " +
		"They are the only new fact, and the person's words are in the turn — they are not quoted here, " +
		"because the record is the one copy.\n" +
		"Take it once. If that turn has already been started or ended, it is already yours or already " +
		"settled: record nothing and start nothing.\n" +
		"This is not an approval, not a new task, and not permission to widen anything. Your own standing " +
		"round is unchanged and this does not replace it — do not add a schedule for it."
}

// answerNoticeID names the notice by its turn, so the monitor can tell this
// prompt and its own round reaching the same answer apart from two answers.
func answerNoticeID(turnID int64) string { return "notice-" + strconv.FormatInt(turnID, 10) }
