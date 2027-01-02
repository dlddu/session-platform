// The agent's own loopback API, both halves: the queue state a lane reports
// (GET /queue) and the client a sidecar in the same pod uses to reach a lane —
// write a prompt to it, read its queue, resolve the receipts it issued
// (turn_ticket.go).
//
// It belongs to the workload rather than to any one caller. The session
// scheduler (scheduler.go) runs its rounds through it and the manager work
// database's result collection (session_work_collect.go) reads a worker's
// receipt through it; both are callers of the same agent, so neither of them
// owns the way to reach it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	agentQueuePath = "/queue"

	// agentLoopbackCall bounds one call to a lane. Every caller is a sidecar
	// in the same pod, so a lane that has not answered by then is not going to.
	agentLoopbackCall = 10 * time.Second
)

// agentQueueState is a lane's GET /queue.
type agentQueueState struct {
	Incarnation string `json:"incarnation,omitempty"`
	Idle        bool   `json:"idle"`
	Finished    uint64 `json:"finished"`
	Epoch       string `json:"epoch"`
}

// queueState is idle only when a new prompt would start a turn right away:
// nothing running or queued, and nothing holding the worker or admission.
func (c *claudeWorkload) queueState() agentQueueState {
	c.mu.Lock()
	defer c.mu.Unlock()
	idle := c.ready && c.accepting && !c.stopping && !c.active && !c.refreshing &&
		!c.checkpointing && !c.restoring && c.queue.Len() == 0
	return agentQueueState{Incarnation: c.incarnation, Idle: idle, Finished: c.finished, Epoch: agentEpoch}
}

func serveAgentQueue(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	if !fromLoopback(r) {
		http.Error(w, "the queue state is only for the session's own sidecar", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(c.queueState())
}

// agentLoopbackClient is this pod's lanes on loopback. One base address serves
// both, because the lanes are one listener and a path prefix (manager_lane.go)
// — so there is no second port to get wrong and nothing new reachable from
// outside the pod.
type agentLoopbackClient struct {
	base string
	// monitor is whether this pod runs the pair. Without it there is one
	// conversation to reach, and a monitor's schedule is refused rather than
	// quietly run in the person's chat.
	monitor bool
	client  *http.Client
}

var errAgentLoopbackURL = errors.New("the agent's loopback address must be an http URL on 127.0.0.1")

func newAgentLoopbackClient(raw string, monitor bool) (*agentLoopbackClient, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if !strings.HasPrefix(raw, "http://127.0.0.1:") {
		return nil, errAgentLoopbackURL
	}
	return &agentLoopbackClient{base: raw, monitor: monitor, client: &http.Client{Timeout: agentLoopbackCall}}, nil
}

func (a *agentLoopbackClient) reaches(lane string) bool {
	switch lane {
	case "", laneParent:
		return true
	case laneMonitor:
		return a.monitor
	default:
		return false
	}
}

// laneBase is where one lane answers. The parent lane keeps the agent's own
// paths, so a caller of a session that never heard of lanes reaches exactly
// what it reached before.
func (a *agentLoopbackClient) laneBase(lane string) string {
	if lane == laneMonitor {
		return a.base + managerLanePathPrefix
	}
	return a.base
}

func (a *agentLoopbackClient) queueState(ctx context.Context, lane string) (agentQueueState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.laneBase(lane)+agentQueuePath, nil)
	if err != nil {
		return agentQueueState{}, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return agentQueueState{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return agentQueueState{}, fmt.Errorf("agent queue: %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var state agentQueueState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return agentQueueState{}, fmt.Errorf("decode agent queue: %w", err)
	}
	return state, nil
}

func (a *agentLoopbackClient) write(ctx context.Context, lane, prompt string) (string, error) {
	return a.writePrompt(ctx, lane, "", prompt)
}

var errDirectParentBusy = errors.New("parent is processing input")

func (a *agentLoopbackClient) writeDirect(ctx context.Context, key, prompt string) (string, error) {
	receipt, err := a.writePrompt(ctx, laneParent, key, prompt)
	if err == nil && receipt == "" {
		return "", errors.New("direct event missing queue receipt")
	}
	return receipt, err
}
func (a *agentLoopbackClient) writePrompt(ctx context.Context, lane, key, prompt string) (string, error) {
	return a.postPrompt(ctx, lane, key, prompt, "")
}
func (a *agentLoopbackClient) writeResume(ctx context.Context, key, prompt string) (string, error) {
	ticket, err := a.postPrompt(ctx, laneParent, key, prompt, "?turnKey=resume_"+key)
	if err == nil && ticket == "" {
		err = errors.New("missing resume receipt")
	}
	return ticket, err
}
func (a *agentLoopbackClient) postPrompt(ctx context.Context, lane, key, prompt, query string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.laneBase(lane)+"/write"+query, strings.NewReader(prompt))
	if err != nil {
		return "", err
	}
	if key != "" {
		req.Header.Set("X-Direct-Event", key)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if key != "" && resp.StatusCode == http.StatusConflict {
		return "", errDirectParentBusy
	}
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("agent write: %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	// The receipt the lane issued for this prompt (turn_ticket.go). A lane too
	// old to issue one answers without it, and the caller then settles from the
	// queue state the way it always did.
	var queued struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&queued); err != nil {
		return "", nil
	}
	return strings.TrimSpace(queued.Ticket), nil
}

func (a *agentLoopbackClient) turnState(ctx context.Context, lane, ticket string) (string, error) {
	address := a.laneBase(lane) + agentTurnPath + "?state_only=1&ticket=" + url.QueryEscape(ticket)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("agent turn: %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	// Only the state is read: the turn's own output belongs to the lane's
	// conversation, and a sidecar has no business holding a copy of it.
	var answer struct {
		State string `json:"state"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&answer); err != nil {
		return "", fmt.Errorf("decode agent turn: %w", err)
	}
	if answer.State == "" {
		return "", errors.New("agent turn: no state")
	}
	return answer.State, nil
}
