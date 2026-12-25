// The workload agent's relay onto the sidecar's work records (AC-N9, AC-N10).
//
// Why a relay at all: the database belongs to the slot and is mounted only in
// the sidecar, which binds loopback, and the agent is the one container on the
// pod network. A reader outside the session reaches the work records through
// here.
//
// The relay adds nothing and decides nothing — a page size, a cursor and a task
// id on the way in, the sidecar's own answer on the way out, and no path to the
// model or to the session's SQL. The one write it carries is a person's
// request, which the sidecar turns into the next turn of a task.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// mountManagerWorkRoutes is the manager work system's one seam into an agent's
// HTTP server (claude.go claudeRoutes). The workload calls it once and names
// none of these handlers itself, so a route this domain adds or retires
// changes this function and not the workload's server. monitor is the second
// lane of a manager pod and nil everywhere else, as in claudeRoutes.
func mountManagerWorkRoutes(mux *http.ServeMux, c, monitor *claudeWorkload) {
	// Which conversations this pod runs. It is the pod's answer rather than a
	// lane's, and it is passive: asking changes nothing and wakes nothing.
	mux.HandleFunc("GET "+agentLanesPath, func(w http.ResponseWriter, _ *http.Request) {
		serveManagerLanes(w, c, monitor)
	})

	// The sidecar's schedule count, relayed to the control plane's idle reaper
	// (AC-P3, scheduler_agent.go).
	mux.HandleFunc("GET "+agentSchedulerPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentScheduler(w, r, c)
	})

	// AC-N9/AC-N10: the agreed work records, relayed from the sidecar that
	// mounts the slot's database. Read-only and passive — a read starts no turn,
	// counts as no access and restores no snapshot.
	mux.HandleFunc("GET "+agentWorkTasksPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentWorkTasks(w, r, c)
	})
	mux.HandleFunc("GET "+agentWorkTurnsPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentWorkTurns(w, r, c)
	})

	// AC-N16: where the monitor lane stands — what it is working on, what is
	// still owed to it, and what became of each request. Read-only and passive
	// like the two above, and it starts, cancels and re-sends nothing.
	mux.HandleFunc("GET "+agentWorkMonitorPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentWorkMonitor(w, r, c)
	})

	// AC-P5: the monitor's regular round, read and switched by its owner. It is
	// the one route in this group that is not passive — a PUT starts or ends
	// the schedule — but it still starts no turn of its own, and it reaches the
	// scheduler rather than the work database (scheduler_round_relay.go).
	mux.HandleFunc("GET "+agentWorkMonitorRoundPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentMonitorRound(w, r, c)
	})
	mux.HandleFunc("PUT "+agentWorkMonitorRoundPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentMonitorRound(w, r, c)
	})

	mux.HandleFunc("GET "+agentPersonMessagesPath, func(w http.ResponseWriter, r *http.Request) {
		servePersonMessages(w, r, c)
	})

	// The one write: a person's review answer becomes the next turn of a task.
	// It starts no turn of the session's own — the monitor picks it up from the
	// notice or its next round.
	mux.HandleFunc("POST "+agentReviewAnswersPath, func(w http.ResponseWriter, r *http.Request) {
		serveAgentReviewAnswers(w, r, c)
	})
}

const (
	// agentWorkTasksPath and agentWorkTurnsPath are the control plane's reads of
	// the agreed work records, and agentReviewAnswersPath its one write. Keep in
	// sync with control-plane/internal/adapter/agent (WorkTasks, WorkTurns,
	// CreateReviewAnswer).
	agentWorkTasksPath     = "/work/tasks"
	agentWorkTurnsPath     = "/work/turns"
	agentReviewAnswersPath = "/work/review-answers"
	// agentWorkMonitorPath is where the monitor lane's standing is read
	// (AC-N16). It sits beside the work reads because it is read-only and
	// passive in exactly the same way, and because the thing it is about — the
	// lane that writes those records — is only meaningful next to them.
	agentWorkMonitorPath = "/work/monitor"
)

func sessionWorkTasksURLFor(mcpURL string) string {
	return sessionWorkURLFor(mcpURL, managerWorkDBWorkTasksPath)
}

func sessionWorkTurnsURLFor(mcpURL string) string {
	return sessionWorkURLFor(mcpURL, managerWorkDBWorkTurnsPath)
}

func sessionReviewAnswersURLFor(mcpURL string) string {
	return sessionWorkURLFor(mcpURL, managerWorkDBReviewAnswersPath)
}

func sessionWorkMonitorURLFor(mcpURL string) string {
	return sessionWorkURLFor(mcpURL, managerWorkDBWorkMonitorPath)
}

// sessionWorkURLFor keeps only the sidecar's host: a manager lane's MCP address
// carries the lane in its path, and the work views are the slot's, not a lane's.
func sessionWorkURLFor(mcpURL, path string) string {
	if mcpURL == "" {
		return ""
	}
	parsed, err := url.Parse(mcpURL)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return (&url.URL{Scheme: parsed.Scheme, Host: parsed.Host, Path: path}).String()
}

// serveAgentReviewAnswers relays one stored request to the sidecar. It is a
// POST, and still passive: it starts no turn of the session's own and wakes
// nothing — the parent picks the request up when it next reads the task's open
// turns. The body is passed through unchanged and bounded, so the agent never
// becomes a place where a request can be rewritten.
func serveAgentReviewAnswers(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	target := ""
	if reporter, ok := c.cli.(workReporter); ok {
		target = sessionReviewAnswersURLFor(reporter.managerWorkDBMCPURL())
	}
	if target == "" {
		http.Error(w, "this session keeps no work records", http.StatusNotImplemented)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWorkViewBytes))
	if err != nil {
		http.Error(w, "the request could not be read", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), workViewCall)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "the work records could not be reached", http.StatusBadGateway)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "the work records could not be reached", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, maxWorkViewBytes))
	if err != nil {
		http.Error(w, "the reply could not be read", http.StatusBadGateway)
		return
	}
	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK, http.StatusBadRequest, http.StatusNotFound, http.StatusConflict:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(answer)
	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code": "work_unavailable", "error": "the request could not be stored",
		})
	}
}

// serveAgentWorkTasks relays one page of this slot's work tasks.
func serveAgentWorkTasks(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	relayWorkView(w, r, c, sessionWorkTasksURLFor,
		[]string{"limit", "after_id", "status", "session_id"}, nil, "the work task view")
}

// serveAgentWorkTurns relays one page of one task's turns.
//
// before_turn_id is forwarded by presence, not by value: on the sidecar's view
// the parameter being there at all — even empty — is what asks for the
// newest-first page. Leaving it out of the relay made every newest-first read
// silently come back oldest first without its order, which a reader rightly
// refuses as a slot that cannot serve that page.
func serveAgentWorkTurns(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	relayWorkView(w, r, c, sessionWorkTurnsURLFor,
		[]string{"task_id", "after_turn_id", "limit", "open"}, []string{"before_turn_id"},
		"the work turn view")
}

// serveAgentWorkMonitor relays where the monitor lane stands (AC-N16). It takes
// no parameters: the answer is about this pod's one monitor lane, and there is
// nothing for a caller to page through or point elsewhere.
func serveAgentWorkMonitor(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	relayWorkView(w, r, c, sessionWorkMonitorURLFor, nil, nil, "the monitor lane view")
}

// relayWorkView is the one relay both work reads use. A workload that keeps no
// manager work database says so with 501 rather than an empty page, which would
// claim the session has no work. The sidecar's own 200/400/404/409 pass
// through — "no such task" and "the migration holds the database" are answers a
// caller acts on differently — and anything else is reported as a bad gateway,
// so a sidecar fault is never read as work data.
func relayWorkView(
	w http.ResponseWriter, r *http.Request, c *claudeWorkload,
	targetOf func(string) string, forward, forwardByPresence []string, what string,
) {
	target := ""
	if reporter, ok := c.cli.(workReporter); ok {
		target = targetOf(reporter.managerWorkDBMCPURL())
	}
	if target == "" {
		http.Error(w, "this session keeps no work records", http.StatusNotImplemented)
		return
	}
	incoming := r.URL.Query()
	query := url.Values{}
	for _, name := range forward {
		if v := strings.TrimSpace(incoming.Get(name)); v != "" {
			query.Set(name, v)
		}
	}
	// A parameter whose presence carries the meaning goes on even when empty;
	// dropping an empty one would change which page the caller asked for.
	for _, name := range forwardByPresence {
		if incoming.Has(name) {
			query.Set(name, strings.TrimSpace(incoming.Get(name)))
		}
	}
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	ctx, cancel := context.WithTimeout(r.Context(), workViewCall)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		http.Error(w, what+" could not be reached", http.StatusBadGateway)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, what+" could not be reached", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWorkViewBytes))
	if err != nil {
		http.Error(w, what+" page could not be read", http.StatusBadGateway)
		return
	}
	switch resp.StatusCode {
	case http.StatusOK, http.StatusBadRequest, http.StatusNotFound, http.StatusConflict:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	default:
		// The sidecar's own message can name its database; the class is what
		// leaves the pod.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"code": "work_unavailable", "error": "the work records could not be read",
		})
	}
}
