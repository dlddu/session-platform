package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

const parentReplyTool = "task_direct_reply_context"

type parentReplyContext struct {
	TaskID  string `json:"task_id"`
	TurnID  int64  `json:"turn_id"`
	Version int64  `json:"task_version"`
}

func parentReplyDefinition() map[string]any {
	return map[string]any{"name": parentReplyTool, "description": "Read the open request this parent utterance will answer. Its final reply can be collected after the parent turn ends. The request does not have to be the task's newest turn: one left open earlier is answered the same way.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"task_id": map[string]any{"type": "string"}, "turn_id": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"task_id", "turn_id"}, "additionalProperties": false}}
}

func (s *managerWorkDB) directReplyContext(ctx context.Context, caller workCaller, raw json.RawMessage) (any, *jsonRPCError) {
	var args struct {
		TaskID string `json:"task_id"`
		TurnID int64  `json:"turn_id"`
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if caller.lane == laneMonitor || dec.Decode(&args) != nil || !workID.MatchString(args.TaskID) || args.TurnID < 1 {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "a parent can read the direct reply context for one task and turn"}
	}
	binding := parentReplyContext{TaskID: args.TaskID, TurnID: args.TurnID}
	db, err := s.handle(ctx)
	if err == nil {
		err = s.workTx(ctx, db, func(tx *sql.Tx) error {
			return tx.QueryRowContext(ctx, `SELECT k.version FROM sp_work_tasks k JOIN sp_work_turns t ON t.task_id=k.id WHERE k.id=? AND t.id=? AND t.request IS NOT NULL AND t.ended_at IS NULL AND t.session_seq IS NULL AND NOT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=t.id)`, args.TaskID, args.TurnID).Scan(&binding.Version)
		})
	}
	if err != nil {
		return managerWorkDBToolResult(workError{"conflict", "this turn is not an open request that nobody was handed, so a reply cannot be bound to it"}, true), nil
	}
	return managerWorkDBToolResult(binding, false), nil
}

// Only the runner's completed call to the platform DB can associate the
// upcoming final with a request. Two different contexts in one utterance are ambiguous.
func (p *codexStreamProjector) readParentContext(item codexStreamItem) {
	var binding parentReplyContext
	if !decodeToolResult(item, &binding) || !workID.MatchString(binding.TaskID) || binding.TurnID < 1 || binding.Version < 1 {
		p.ambiguousReply = true
		return
	}
	if p.reply.TaskID != "" && p.reply != binding {
		p.ambiguousReply = true
	}
	p.reply = binding
}

func (b *turnTicketBook) parentTicket(binding parentReplyContext) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var newest uint64
	for n, t := range b.byNum {
		if t.reply == binding && n > newest {
			newest = n
		}
	}
	if newest == 0 {
		return ""
	}
	return formatTurnTicket(newest)
}

func directTicketQuery(q url.Values, book *turnTicketBook) (string, error) {
	turn, err := strconv.ParseInt(q.Get("turn_id"), 10, 64)
	version, e := strconv.ParseInt(q.Get("task_version"), 10, 64)
	if err != nil || e != nil || turn < 1 || version < 1 || !workID.MatchString(q.Get("task_id")) {
		return "", errors.New("invalid parent reply context")
	}
	return book.parentTicket(parentReplyContext{q.Get("task_id"), turn, version}), nil
}
