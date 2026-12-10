package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Only the manager runner writes this bounded index, from its own main-thread
// tool events. It has no MCP or HTTP insertion route.
type workerReceiptIndex struct {
	mu       sync.Mutex
	order    []string
	rows     map[string]remoteReceipt
	intended map[string]string
}

type remoteReceipt struct {
	Target      string            `json:"target"`
	Ticket      string            `json:"ticket"`
	AcceptedSeq int               `json:"accepted_seq"`
	Turn        *turnTicketAnswer `json:"turn,omitempty"`
}

func assignmentKey(a workAssignment) string {
	return receiptDigest(assignmentIntent(a), a.Instruction)
}

func assignmentIntent(a workAssignment) string {
	return receiptDigest(a.TaskID, a.TurnID, a.ClaimToken, a.OperationKey, a.OperationTarget)
}

func receiptDigest(fields ...any) string {
	encoded, _ := json.Marshal(fields)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func (b *workerReceiptIndex) intend(target, key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.intended == nil {
		b.intended = make(map[string]string)
	}
	if prior, ok := b.intended[target]; ok && prior != key {
		// The write wire names a target, so competing intents for it cannot be distinguished.
		b.intended[target] = ""
		return
	}
	if len(b.intended) < turnTicketsKept {
		b.intended[target] = key
	}
}

func (b *workerReceiptIndex) takeIntent(target string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	key := b.intended[target]
	delete(b.intended, target)
	return key
}

func (b *workerReceiptIndex) accept(key string, receipt remoteReceipt) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.rows[key]; ok {
		return
	}
	if b.rows == nil {
		b.rows = make(map[string]remoteReceipt)
	}
	if len(b.order) == turnTicketsKept {
		delete(b.rows, b.order[0])
		b.order = b.order[1:]
	}
	b.order = append(b.order, key)
	b.rows[key] = receipt
}

func (b *workerReceiptIndex) collect(target string, turn turnTicketAnswer) {
	if turn.Ticket == "" || turn.Seq < 1 {
		return
	}
	if turn.State != turnTicketRunning && (turn.State != turnTicketDone || turn.Status != "ok" || turn.EndedAt == "" || strings.TrimSpace(turn.FinalAnswer) == "" || len(turn.FinalAnswer) > workTurnTextMax) {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for key, receipt := range b.rows {
		if receipt.Target == target && receipt.Ticket == turn.Ticket && receipt.AcceptedSeq == turn.Seq && (receipt.Turn == nil || receipt.Turn.State != turnTicketDone) {
			receipt.Turn = &turn
			b.rows[key] = receipt
		}
	}
}

func (b *workerReceiptIndex) lookup(key string) (remoteReceipt, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r, ok := b.rows[key]
	return r, ok
}

type workerToolPage struct {
	Session struct {
		ID string `json:"id"`
	} `json:"session"`
	Ticket      string             `json:"ticket"`
	AcceptedSeq int                `json:"accepted_seq"`
	Turn        *turnTicketAnswer  `json:"turn"`
	Turns       []turnTicketAnswer `json:"turns"`
}

func decodeToolResult(item codexStreamItem, out any) bool {
	var result struct {
		IsError    bool            `json:"isError"`
		Structured json.RawMessage `json:"structured_content"`
		Content    []struct {
			Type, Text string
			Resource   struct{ Text string }
		}
	}
	if jsonString(item.Status) != "completed" || errorMessage(item.Error) != "" || json.Unmarshal(item.Result, &result) != nil || result.IsError {
		return false
	}
	if len(result.Structured) > 0 && string(result.Structured) != "null" {
		return json.Unmarshal(result.Structured, out) == nil
	}
	var body string
	for _, part := range result.Content {
		if part.Type == "resource" && part.Resource.Text != "" {
			if body != "" {
				return false
			}
			body = part.Resource.Text
		}
	}
	if body == "" && len(result.Content) == 1 && result.Content[0].Type == "text" {
		body = result.Content[0].Text
	}
	return body != "" && json.Unmarshal([]byte(body), out) == nil
}

type writeInFlight struct {
	intent string
	target string
	key    string
}

func (p *codexStreamProjector) workerToolEvent(event string, item codexStreamItem) {
	if p.workerReceipts == nil {
		return
	}
	server, tool := jsonString(item.Server), jsonString(item.Tool)
	if server == codexManagerWorkDBServerName && tool == "turn_dispatch" && event == "item.completed" {
		var args workArgs
		var result struct {
			TurnID int64  `json:"turn_id"`
			Key    string `json:"operation_key"`
			Target string `json:"operation_target"`
			State  string `json:"dispatch_state"`
		}
		if !decodeToolResult(item, &result) || json.Unmarshal(item.Arguments, &args) != nil || args.TurnID == nil || *args.TurnID != result.TurnID || args.DispatchState != dispatchIntended || result.State != dispatchIntended || args.OperationKey != result.Key || args.OperationTarget != result.Target || args.ClaimToken == "" {
			return
		}
		a := workAssignment{TaskID: args.TaskID, TurnID: result.TurnID, ClaimToken: args.ClaimToken, OperationKey: result.Key, OperationTarget: result.Target}
		p.workerReceipts.intend(strings.TrimPrefix(result.Target, "session/"), assignmentIntent(a))
		return
	}
	if server != codexK3SServerName {
		return
	}
	var args struct{ ID, Payload string }
	if json.Unmarshal(item.Arguments, &args) != nil || args.ID == "" {
		return
	}
	if tool == "session_write" && event == "item.started" {
		intent := p.workerReceipts.takeIntent(args.ID)
		if intent == "" || item.ID == "" {
			return
		}
		if p.writing == nil {
			p.writing = make(map[string]writeInFlight)
		}
		for _, sent := range p.writing {
			if sent.intent == intent {
				return
			}
		}
		if len(p.writing) >= turnTicketsKept {
			return
		}
		p.writing[item.ID] = writeInFlight{target: args.ID, intent: intent, key: receiptDigest(intent, args.Payload)}
		return
	}
	if event != "item.completed" {
		return
	}
	if tool == "session_write" {
		sent, ok := p.writing[item.ID]
		if !ok {
			return
		}
		delete(p.writing, item.ID)
		var page workerToolPage
		if args.ID == sent.target && receiptDigest(sent.intent, args.Payload) == sent.key && decodeToolResult(item, &page) && page.Session.ID == args.ID && page.Ticket != "" && page.AcceptedSeq > 0 {
			p.workerReceipts.accept(sent.key, remoteReceipt{Target: args.ID, Ticket: page.Ticket, AcceptedSeq: page.AcceptedSeq})
		}
	} else if tool == "session_read" {
		var page workerToolPage
		if !decodeToolResult(item, &page) || page.Session.ID != args.ID {
			return
		}
		if page.Turn != nil {
			p.workerReceipts.collect(args.ID, *page.Turn)
		}
		for _, turn := range page.Turns {
			p.workerReceipts.collect(args.ID, turn)
		}
	}
}

type collectedRemote struct {
	assignment workAssignment
	receipt    remoteReceipt
}
type remoteEvidenceKey struct{}

func (s *managerWorkDB) remoteEvidence(ctx context.Context, caller workCaller, raw json.RawMessage) context.Context {
	if s.parentAgent == nil {
		return ctx
	}
	var patch struct {
		TaskID string `json:"task_id"`
		TurnID int64  `json:"turn_id"`
		Turn   map[string]json.RawMessage
	}
	if json.Unmarshal(raw, &patch) != nil || (patch.Turn["session_seq"] == nil && patch.Turn["ended_at"] == nil && patch.Turn["response"] == nil) {
		return ctx
	}
	db, err := s.handle(ctx)
	if err != nil {
		return ctx
	}
	var a workAssignment
	err = db.QueryRowContext(ctx, `SELECT t.task_id,t.id,k.version,coalesce(k.session_id,''),t.instruction,c.claim_token,a.operation_key,a.operation_target
 FROM sp_work_turns t JOIN sp_work_tasks k ON k.id=t.task_id JOIN sp_work_turn_claim c ON c.turn_id=t.id JOIN sp_work_turn_admin a ON a.turn_id=t.id
 WHERE t.task_id=? AND t.id=? AND t.ended_at IS NULL AND t.instruction IS NOT NULL AND
 (a.operation_target=k.session_id OR a.operation_target='session/'||k.session_id)`, patch.TaskID, patch.TurnID).Scan(&a.TaskID, &a.TurnID, &a.Version, &a.SessionID, &a.Instruction, &a.ClaimToken, &a.OperationKey, &a.OperationTarget)
	if err != nil {
		return ctx
	}
	endpoint := s.parentAgent.laneBase(caller.lane) + agentTurnPath + "?assignment=" + url.QueryEscape(assignmentKey(a))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ctx
	}
	resp, err := s.parentAgent.client.Do(req)
	if err != nil {
		return ctx
	}
	defer resp.Body.Close()
	var r remoteReceipt
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, workTurnTextMax*8)).Decode(&r) != nil || r.Target != a.SessionID || r.Ticket == "" || r.AcceptedSeq <= 0 {
		return ctx
	}
	return context.WithValue(ctx, remoteEvidenceKey{}, collectedRemote{a, r})
}

func (proof collectedRemote) record(ctx context.Context, tx *sql.Tx, input *workTurnInput) error {
	if input.named("session_seq") && (input.SessionSeq == nil || *input.SessionSeq != int64(proof.receipt.AcceptedSeq)) {
		return workFail("conflict", "session_seq differs from the worker's write receipt")
	}
	if proof.receipt.Turn == nil {
		return nil
	}
	f := proof.receipt.Turn
	if f.Ticket != proof.receipt.Ticket || f.Seq != proof.receipt.AcceptedSeq {
		return workFail("conflict", "worker read does not match its receipt")
	}
	outcome := *f
	outcome.Response = outcome.FinalAnswer
	return observeWorkIntake(ctx, tx, proof.assignment, outcome)
}
