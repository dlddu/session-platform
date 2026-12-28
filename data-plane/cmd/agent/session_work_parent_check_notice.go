// Telling a lane about a parent check: the parent that one was requested, the
// monitor that it was answered or that nobody answered it.
//
// It runs in the loop that already delivers direct events (runDirectEvents) and
// uses the same admission: a lane takes the prompt only between turns. A
// delivery is outstanding until the check moves on, so a lost queue, a busy
// lane or a recreated manager only delays it.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"
)

const (
	// parentCheckIgnoredMax bounds how often a lane that ended its turn without
	// acting is told again. The waits between them outlast a short model outage.
	parentCheckIgnoredMax = 3
	parentCheckRetryAfter = 2 * time.Minute
)

type parentCheckNotice struct {
	// Lane is who is being told, empty once telling them has stopped.
	Lane    string `json:"lane,omitempty"`
	State   string `json:"state"`
	Attempt int64  `json:"attempt"`
	Ignored int    `json:"turns_ended_without_action,omitempty"`
	Receipt string `json:"receipt,omitempty"`
	after   int64
}

func (n parentCheckNotice) described() *parentCheckNotice {
	switch {
	case n.Lane == "":
		n.State = "stopped"
	case n.Receipt != "":
		n.State = "delivered"
	default:
		n.State = "waiting"
	}
	return &n
}

func parentCheckPrompt(c parentCheck) string {
	head := fmt.Sprintf("session-platform parent check %d: task_id=%s turn_id=%d state=%s. "+
		"This is the platform's notice, not the person speaking, not an approval and not a review answer. ", c.ID, c.TaskID, c.TurnID, c.State)
	switch {
	case c.Notice.Lane == laneParent:
		return head + "The monitor needs facts only this conversation can see. Read the check with " + parentCheckListTool +
			" (task_id), verify each item within what you may already do, and return it in this turn with " + parentCheckAnswerTool +
			". Report what you cannot check as unverified. Do not take the task over and do not ask the person to pass anything on."
	case c.State == parentCheckAnswered:
		return head + "The parent answered. Read it with " + parentCheckListTool + " (task_id), take it once with " + parentCheckApplyTool +
			", and carry on with this one task."
	default:
		return head + fmt.Sprintf("The parent ended %d turns without answering. Read the check and decide: withdraw it and ask again if it was unclear, or open a review if the task cannot go on without a person's decision.", parentCheckIgnoredMax)
	}
}

func (s *managerWorkDB) parentCheckCycle(ctx context.Context) error {
	// As in directCycle, watching must not create or migrate a database.
	if _, err := os.Stat(s.path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	db, err := s.handle(ctx)
	if err != nil {
		return err
	}
	var present bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='sp_work_parent_check')").Scan(&present); err != nil || !present {
		return err
	}
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sp_work_parent_check WHERE state IN ('requested','answered'))").Scan(&present); err != nil || !present {
		return err
	}
	due := []parentCheck{}
	err = s.workTx(ctx, db, func(tx *sql.Tx) error {
		open, err := readParentChecks(ctx, tx, "state IN ('requested','answered') ORDER BY id")
		if err != nil {
			return err
		}
		now := workClock()
		for _, c := range open {
			stale, waits, err := parentCheckStanding(ctx, tx, c)
			if err != nil {
				return err
			}
			if stale != "" {
				if err := withdrawParentCheck(ctx, tx, c.ID, stale, now); err != nil {
					return err
				}
			} else if waits == "" && c.Notice.Lane != "" && c.Notice.after <= now.Unix() {
				due = append(due, c)
			}
		}
		return nil
	})
	for _, c := range due {
		err = errors.Join(err, s.tellParentCheck(ctx, db, c))
	}
	return err
}

// tellParentCheck makes one step for one check. Every write names the lane and
// attempt it read, so an answer that lands during the network call wins.
func (s *managerWorkDB) tellParentCheck(ctx context.Context, db *sql.DB, c parentCheck) error {
	n := c.Notice
	step := func(set string, args ...any) error {
		_, err := db.ExecContext(ctx, "UPDATE sp_work_parent_check SET "+set+" WHERE id=? AND notify_lane=? AND notify_attempt=?",
			append(args, c.ID, n.Lane, n.Attempt)...)
		return err
	}
	if n.Receipt == "" {
		// The key names the attempt, so a lost reply gets the same receipt back
		// and a new attempt is a new prompt.
		receipt, err := s.parentAgent.writePrompt(ctx, n.Lane, receiptDigest("parent_check", c.ID, n.Attempt), parentCheckPrompt(c))
		if errors.Is(err, errDirectParentBusy) {
			return nil
		}
		if err == nil && receipt == "" {
			err = errors.New("the lane took a parent check without a receipt")
		}
		if err != nil {
			return err
		}
		return step("notify_receipt=?", receipt)
	}
	state, err := s.parentAgent.turnState(ctx, n.Lane, n.Receipt)
	if err != nil {
		return err
	}
	switch state {
	case turnTicketQueued, turnTicketRunning:
		return nil
	case turnTicketDone:
		if n.Ignored+1 < parentCheckIgnoredMax {
			wait := parentCheckRetryAfter * time.Duration(n.Ignored+1)
			return step("notify_receipt='',notify_attempt=notify_attempt+1,notify_ignored=notify_ignored+1,notify_after=?", workClock().Add(wait).Unix())
		}
		next := ""
		if n.Lane == laneParent {
			next = laneMonitor
		}
		return step("notify_receipt='',notify_attempt=notify_attempt+1,notify_ignored=0,notify_after=0,notify_lane=?", next)
	default:
		// The lane restarted and lost its queue: nothing was ignored.
		return step("notify_receipt='',notify_attempt=notify_attempt+1")
	}
}
