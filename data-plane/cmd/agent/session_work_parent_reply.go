package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
	return map[string]any{"name": parentReplyTool, "description": "Read the open request this parent utterance will answer. Its final reply can be collected after the parent turn ends.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"task_id": map[string]any{"type": "string"}, "turn_id": map[string]any{"type": "integer", "minimum": 1}}, "required": []string{"task_id", "turn_id"}, "additionalProperties": false}}
}

func (s *sessionDB) directReplyContext(ctx context.Context, caller workCaller, raw json.RawMessage) (any, *jsonRPCError) {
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
			return tx.QueryRowContext(ctx, `SELECT k.version FROM sp_work_tasks k JOIN sp_work_turns t ON t.task_id=k.id WHERE k.id=? AND t.id=? AND t.id=(SELECT max(id) FROM sp_work_turns WHERE task_id=k.id) AND t.request IS NOT NULL AND t.ended_at IS NULL AND t.session_seq IS NULL AND NOT EXISTS(SELECT 1 FROM sp_work_turn_admin WHERE turn_id=t.id)`, args.TaskID, args.TurnID).Scan(&binding.Version)
		})
	}
	if err != nil {
		return sessionDBToolResult(workError{"conflict", "no current direct reply request"}, true), nil
	}
	return sessionDBToolResult(binding, false), nil
}

// Only the runner's completed call to the platform DB can associate the
// upcoming final with a request. Two different contexts in one utterance are ambiguous.
func (p *codexStreamProjector) readParentContext(item codexStreamItem) {
	var result struct{ Content []struct{ Type, Text string } }
	var binding parentReplyContext
	if jsonString(item.Status) != "completed" || errorMessage(item.Error) != "" || json.Unmarshal(item.Result, &result) != nil || len(result.Content) != 1 || result.Content[0].Type != "text" || json.Unmarshal([]byte(result.Content[0].Text), &binding) != nil || !workID.MatchString(binding.TaskID) || binding.TurnID < 1 || binding.Version < 1 {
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

type directEvidenceKey struct{}

func (s *sessionDB) parentEvidence(ctx context.Context, raw json.RawMessage) context.Context {
	if s.parentAgent == nil {
		return ctx
	}
	var patch struct {
		TaskID          string `json:"task_id"`
		TurnID          int64  `json:"turn_id"`
		ExpectedVersion int64  `json:"expected_version"`
		Turn            struct {
			EndedAt     *string `json:"ended_at"`
			Explanation *string `json:"explanation"`
		}
	}
	if json.Unmarshal(raw, &patch) != nil || patch.Turn.EndedAt == nil || patch.Turn.Explanation == nil {
		return ctx
	}
	q := url.Values{"task_id": {patch.TaskID}, "turn_id": {strconv.FormatInt(patch.TurnID, 10)}, "task_version": {strconv.FormatInt(patch.ExpectedVersion, 10)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.parentAgent.base+agentTurnPath+"?"+q.Encode(), nil)
	if err != nil {
		return ctx
	}
	resp, err := s.parentAgent.client.Do(req)
	if err != nil {
		return ctx
	}
	defer resp.Body.Close()
	var answer turnTicketAnswer
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, workTurnTextMax*8)).Decode(&answer) != nil || answer.FinalAnswer == "" {
		return ctx
	}
	answer.Response = answer.FinalAnswer
	return context.WithValue(ctx, directEvidenceKey{}, answer)
}

func directTicketQuery(q url.Values, book *turnTicketBook) (string, error) {
	turn, err := strconv.ParseInt(q.Get("turn_id"), 10, 64)
	version, e := strconv.ParseInt(q.Get("task_version"), 10, 64)
	if err != nil || e != nil || turn < 1 || version < 1 || !workID.MatchString(q.Get("task_id")) {
		return "", errors.New("invalid parent reply context")
	}
	return book.parentTicket(parentReplyContext{q.Get("task_id"), turn, version}), nil
}
