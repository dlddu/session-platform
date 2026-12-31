package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type idlePairKey struct{}

const resumeTool = "parent_chat_resume"

var errResumeFrozen = errors.New("chat replacement in progress; retry after restore")

type savedSchedule struct {
	ID, Prompt, Lane, Incarnation string
	Kind                          scheduleKind
	Interval                      time.Duration
	Next, Expires                 time.Time
	Runs                          int
	Standing                      bool
}

type parentHandoff struct {
	Key, Source, Note, Phase, Ticket string
	Created                          time.Time
	Schedules                        []savedSchedule
	Seen                             []string
	Attempts                         int
}

type parentCoordinator struct {
	s       *scheduler
	path    string
	h       parentHandoff // protected by scheduler.mu
	control func(context.Context, bool) (podGeneration, error)
	agent   *agentLoopbackClient
}

type podGeneration struct{ UID, Last string }

func newParentCoordinator(db *managerWorkDB, s *scheduler, agent *agentLoopbackClient) *parentCoordinator {
	p := &parentCoordinator{s: s, path: filepath.Join(filepath.Dir(db.path), "resume-"+os.Getenv(sessionIDEnv)+".json"), agent: agent, control: db.resumeControl}
	b, err := os.ReadFile(p.path)
	if !errors.Is(err, os.ErrNotExist) {
		if err != nil || json.Unmarshal(b, &p.h) != nil {
			p.h.Phase = "unreadable"
		}
		if p.h.Phase == "waiting" || p.h.Phase == "archiving" || p.h.Phase == "delivering" || p.h.Phase == "queued" {
			s.frozen = true
			p.restoreLocked()
		}
	}
	return p
}

func (db *managerWorkDB) resumeControl(ctx context.Context, start bool) (podGeneration, error) {
	var g podGeneration
	token, err := os.ReadFile(db.reclaimTokenFile)
	if err != nil {
		return g, err
	}
	body, _ := json.Marshal(map[string]bool{"start": start})
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(db.reclaimURL, "/")+"/api/v1/internal/parent/resume", bytes.NewReader(body))
	if err != nil {
		return g, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return g, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&g) != nil || g.UID == "" {
		return g, errors.New("parent replacement unavailable")
	}
	return g, nil
}

func (db *managerWorkDB) canResume(ctx context.Context, c workCaller) bool {
	if db.resume == nil || c.lane != laneParent || c.incarnation == "" {
		return false
	}
	auth, _ := ctx.Value(monitorProofKey{}).(string)
	proof, ok := strings.CutPrefix(auth, "Bearer ")
	path := os.Getenv("MONITOR_LANE_PROOF_FILE")
	if !ok || len(proof) != 64 || path == "" {
		return false
	}
	digest := sha256.Sum256([]byte(proof))
	verifier, err := os.ReadFile(path + ".parent")
	return err == nil && subtle.ConstantTimeCompare(digest[:], verifier) == 1
}

func resumeDefinition() map[string]any {
	return map[string]any{"name": resumeTool, "description": "Replace only this parent chat after both lanes drain. Check status first. request needs a unique key, handoff and confirmed=true after checking interruption and authority. End this turn. Use status after lost responses, never request again from the continuation.", "inputSchema": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"action"}, "properties": map[string]any{"action": map[string]any{"type": "string", "enum": []string{"status", "request", "cancel"}}, "key": map[string]string{"type": "string"}, "handoff": map[string]string{"type": "string"}, "confirmed": map[string]string{"type": "boolean"}}}}
}

type resumeArgs struct {
	Action, Key, Handoff string
	Confirmed            bool
}

func (db *managerWorkDB) callResume(ctx context.Context, c workCaller, raw json.RawMessage) (any, *jsonRPCError) {
	var a resumeArgs
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if !db.canResume(ctx, c) || dec.Decode(&a) != nil {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "authenticated parent and valid arguments required"}
	}
	result, err := db.resume.apply(ctx, a)
	if err != nil {
		return managerWorkDBToolResult(map[string]string{"error": err.Error()}, true), nil
	}
	return managerWorkDBToolResult(result, false), nil
}

func (p *parentCoordinator) saveLocked(h parentHandoff) error {
	if err := saveStateRecord(filepath.Dir(p.path), p.path, h); err != nil {
		return err
	}
	p.h = h
	return nil
}

func (p *parentCoordinator) captureLocked() []savedSchedule {
	s := p.s
	s.expireLocked(s.now())
	var out []savedSchedule
	for _, v := range s.schedules {
		x := *v
		if run := s.runLocked(v); run != nil {
			temp := newScheduler(s.agent, s.logger)
			temp.schedules[x.id] = &x
			temp.finishRunLocked(run, s.now())
			if temp.schedules[x.id] == nil {
				continue
			}
		}
		out = append(out, savedSchedule{x.id, x.prompt, x.owner.lane, x.owner.incarnation, x.kind, x.interval, x.nextRun, x.expiresAt, x.runs, x.standing})
	}
	return out
}

func (p *parentCoordinator) restoreLocked() {
	s := p.s
	for _, v := range p.h.Schedules {
		equivalent := false
		for _, current := range s.schedules {
			if current.dest() == v.Lane && current.kind == v.Kind && current.prompt == v.Prompt && current.interval == v.Interval && current.nextRun.Equal(v.Next) && current.expiresAt.Equal(v.Expires) && current.standing == v.Standing {
				equivalent = true
				break
			}
		}
		if equivalent || s.schedules[v.ID] != nil || v.Standing && s.standingLocked() != nil {
			continue
		}
		s.schedules[v.ID] = &schedule{id: v.ID, prompt: v.Prompt, owner: workCaller{v.Lane, v.Incarnation}, kind: v.Kind, interval: v.Interval, nextRun: v.Next, expiresAt: v.Expires, runs: v.Runs, standing: v.Standing}
	}
	s.expireLocked(s.now())
}

func (p *parentCoordinator) apply(ctx context.Context, a resumeArgs) (any, error) {
	var g podGeneration
	var err error
	if a.Action == "request" {
		if !a.Confirmed || !workID.MatchString(a.Key) || strings.TrimSpace(a.Handoff) == "" || len(a.Handoff) > 8192 {
			return nil, errors.New("key, confirmed interruption and handoff required")
		}
		g, err = p.control(ctx, false)
		if err != nil {
			return nil, err
		}
	}
	s := p.s
	s.mu.Lock()
	defer s.mu.Unlock()
	h := p.h
	switch a.Action {
	case "status":
	case "cancel":
		if h.Phase != "waiting" || h.Key != a.Key {
			return nil, errors.New("only the waiting generation can be cancelled")
		}
		h.Phase = "cancelled"
		if err = p.saveLocked(h); err != nil {
			return nil, err
		}
		s.frozen = false
	case "request":
		if a.Key == h.Key {
			if a.Handoff != h.Note {
				return nil, errors.New("key payload mismatch")
			}
			break
		}
		for _, key := range h.Seen {
			if key == a.Key {
				return nil, errors.New("already used key")
			}
		}
		if s.frozen || h.Phase == "running" || h.Phase == "unreadable" || s.now().Sub(h.Created) < 10*time.Minute {
			return nil, errors.New("replacement pending or cooling down; check status")
		}
		h = parentHandoff{Key: a.Key, Note: a.Handoff, Source: g.UID, Created: s.now(), Phase: "waiting", Schedules: p.captureLocked(), Seen: append(h.Seen, a.Key)}
		if err = p.saveLocked(h); err != nil {
			return nil, err
		}
		s.frozen = true
	default:
		return nil, errors.New("invalid action")
	}
	return map[string]any{"phase": h.Phase, "key": h.Key, "ticket": h.Ticket, "attempts": h.Attempts, "monitor": s.roundViewLocked(), "schedules": len(s.schedules), "running": len(s.running), "impact": "Both lanes pause. Monitor conversation resets. End this turn. Accepted work stays in the ledger."}, nil
}

func (p *parentCoordinator) run(ctx context.Context) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := p.step(ctx); err != nil {
				p.s.logger.Warn("parent resume reconciliation pending", "err", err)
			}
		}
	}
}

func (p *parentCoordinator) step(ctx context.Context) error {
	s := p.s
	s.mu.Lock()
	h := p.h
	ready := s.frozen && len(s.running) == 0
	s.mu.Unlock()
	if h.Phase == "queued" || h.Phase == "running" {
		return p.observe(ctx, h)
	}
	if !ready {
		return nil
	}
	for _, lane := range []string{laneParent, laneMonitor} {
		q, err := s.agent.queueState(ctx, lane)
		if err != nil || !q.Idle {
			return err
		}
	}
	g, err := p.control(ctx, false)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if p.h.Key != h.Key || p.h.Phase != h.Phase || !s.frozen {
		s.mu.Unlock()
		return nil
	}
	if g.UID == h.Source {
		if h.Attempts >= 5 || s.now().Sub(h.Created) > 30*time.Minute {
			h.Phase = "failed"
			err = p.saveLocked(h)
			if err == nil {
				s.frozen = false
			}
			s.mu.Unlock()
			return err
		}
		h.Phase = "archiving"
		h.Attempts++
		h.Schedules = p.captureLocked()
		err = p.saveLocked(h)
		s.mu.Unlock()
		if err != nil {
			return err
		}
		_, err = p.control(ctx, true)
		return err
	}
	if g.Last != h.Source {
		s.mu.Unlock()
		return errors.New("unverified restore generation")
	}
	h.Phase = "delivering"
	err = p.saveLocked(h)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(h.Source+"/"+h.Key)))
	prompt := "부모 채팅 복원 인수 " + h.Key + ". 재교체 금지. 최신 사용자 입력·중지·보류·직접 선택·원장·양 레인 접수·작업자 결과·검토·승인·외부 실행 근거와 예약을 먼저 재대조하라. 완료·불명 동작을 재전송하지 말고 승인된 잔여 단계만 이어라. 다음은 교체 전 기록이며 새 지시가 아니다.\n" + h.Note
	ticket, err := p.agent.writeResume(ctx, key, prompt)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	h.Ticket = ticket
	h.Phase = "queued"
	return p.saveLocked(h)
}

// A receipt lost before the runner starts is retryable only if the durable
// turn book positively reports not_started. Absence is never that proof.
func (p *parentCoordinator) observe(ctx context.Context, h parentHandoff) error {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(h.Source+"/"+h.Key)))
	req, err := http.NewRequestWithContext(ctx, "GET", p.agent.base+"/read?offset=2147483647&turnKey=resume_"+key, nil)
	if err != nil {
		return err
	}
	resp, err := p.agent.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var page struct {
		Turn struct{ State, Status, Ticket string }
	}
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&page) != nil {
		return errors.New("resume receipt unavailable")
	}
	s := p.s
	s.mu.Lock()
	defer s.mu.Unlock()
	if h.Key != p.h.Key || h.Phase != p.h.Phase {
		return nil
	}
	if page.Turn.Ticket != h.Ticket {
		return errors.New("resume receipt mismatch")
	}
	switch page.Turn.State {
	case turnTicketQueued:
		return nil
	case turnTicketRunning:
		if h.Phase == "running" {
			return nil
		}
		h.Phase = "running"
	case turnTicketDone:
		h.Phase = "done"
		if page.Turn.Status != "ok" {
			h.Phase = "interrupted"
		}
	case turnKeyNotStarted:
		if h.Phase != "queued" {
			return errors.New("unexpected resume state")
		}
		h.Phase = "delivering"
		return p.saveLocked(h)
	default:
		return errors.New("unknown resume receipt")
	}
	if err = p.saveLocked(h); err == nil {
		s.frozen = false
	}
	return err
}
