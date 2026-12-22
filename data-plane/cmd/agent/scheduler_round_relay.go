// The workload agent's relay onto the monitor's regular round (AC-P5).
//
// Same reason as the work relay beside it (session_work_agent.go): the round
// lives in the sidecar, which binds loopback, and the agent is the one
// container on the pod network. The relay adds nothing — the sidecar's own
// answer goes back unchanged, and the one thing on the way in is the switch.
//
// Unlike the work reads this one is not passive: a PUT starts or ends a
// schedule. It still starts no turn of its own — the round's first pass is
// queued by the scheduler's own tick, on the lane the schedule names.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
)

// agentWorkMonitorRoundPath is where the monitor's regular round is read and
// switched. It sits under the monitor path because it is the same subject —
// where the monitoring lane stands — and a caller that can read one can read
// the other. Keep in sync with control-plane/internal/adapter/agent
// (WorkMonitorRound, SetWorkMonitorRound).
const agentWorkMonitorRoundPath = "/work/monitor/round"

// schedulerRoundURLFor is the sidecar's round route beside the scheduler state
// this pod already reads. It is derived from the scheduler MCP address the
// same way the state address is (schedulerStateURLFor): by replacing the path
// on that address's host, never by trimming a suffix, because a lane's address
// carries the lane after the MCP path (AC-P4).
func schedulerRoundURLFor(mcpURL string) string {
	if mcpURL == "" {
		return ""
	}
	parsed, err := url.Parse(mcpURL)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return (&url.URL{Scheme: parsed.Scheme, Host: parsed.Host, Path: schedulerRoundPath}).String()
}

// serveAgentMonitorRound relays the round read and the round switch. A session
// whose sidecar keeps no schedules says so with 501 rather than "off": a
// workload that never had a scheduler is a different answer from a round that
// is not running, and reporting the first as the second would offer a switch
// that could never do anything.
func serveAgentMonitorRound(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	target := ""
	if reporter, ok := c.cli.(schedulerReporter); ok {
		target = schedulerRoundURLFor(reporter.schedulerStateURL())
	}
	if target == "" {
		http.Error(w, "this session keeps no schedules", http.StatusNotImplemented)
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodPut:
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
		http.Error(w, "the monitoring round accepts GET and PUT", http.StatusMethodNotAllowed)
		return
	}
	var body io.Reader
	if r.Method == http.MethodPut {
		raw, err := io.ReadAll(io.LimitReader(r.Body, maxWorkViewBytes))
		if err != nil {
			http.Error(w, "the round switch could not be read", http.StatusBadRequest)
			return
		}
		body = bytes.NewReader(raw)
	}
	ctx, cancel := context.WithTimeout(r.Context(), workViewCall)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, r.Method, target, body)
	if err != nil {
		http.Error(w, "the monitoring round could not be reached", http.StatusBadGateway)
		return
	}
	if r.Method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "the monitoring round could not be reached", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, maxWorkViewBytes))
	if err != nil {
		http.Error(w, "the reply could not be read", http.StatusBadGateway)
		return
	}
	switch resp.StatusCode {
	case http.StatusOK, http.StatusBadRequest, http.StatusConflict, http.StatusMethodNotAllowed:
		// 400 (an interval the scheduler will not take) and 409 (a session with
		// no monitoring lane) are answers the caller acts on differently, so
		// they pass through rather than becoming one failure.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(answer)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code": "round_unavailable", "error": "the monitoring round could not be reached",
		})
	}
}
