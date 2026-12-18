// The K3s MCP's lane addresses (AC-N11, AC-J6).
//
// A manager pod runs two conversations and one K3s MCP proxy sidecar
// (manager_lane.go). Both lanes reach that sidecar on the same loopback port,
// so on the plain MCP path the sidecar cannot tell the person's chat from the
// monitor that watches the work — and a tool surface that differed by lane
// would have to take the caller's word for which lane it is.
//
// So a lane calls the proxy on its own address, exactly as it calls the slot's
// database and the scheduler:
//
//	/mcp                            what a session with one conversation has
//	                                always registered, unchanged
//	/mcp/lane/<role>/<incarnation>  one lane of a manager pair
//
// That address is in the lane's managed config, which the platform rewrites on
// every boot (codex.go), so the role is configuration rather than an argument:
// a lane cannot call as the other one, and a restarted lane cannot call as an
// earlier run. The path is read with laneCallerFromPath — the same parser the
// database and the scheduler use — because the role a caller acts as is the
// address it arrived on, and two parsers that could disagree would be two
// answers to "which lane is this".
package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// k3sMCPLaneSegment is what a lane's address adds to the MCP path. The upstream
// K3s MCP never sees it: the segment is stripped before the request is
// forwarded, so the server is reached on its own path from either address.
const k3sMCPLaneSegment = "/lane"

// k3sMCPLanePathPrefix is where this proxy's lane addresses live. It is derived
// from the MCP path rather than fixed, because that path comes from the
// deployment's K3S_MCP_URL (k3sMCPPath) — a hard-coded "/mcp" would be wrong on
// a deployment whose server answers elsewhere, and wrong in the direction that
// looks like "this pod has no lanes".
func k3sMCPLanePathPrefix(mcpPath string) string {
	return strings.TrimRight(mcpPath, "/") + k3sMCPLaneSegment
}

// k3sLaneMCPURL is the address one lane registers for the K3s MCP: the proxy's
// own, with the lane and this run in the path. Same shape and same validation
// as sessionDBLaneMCPURL (manager_lane.go) and schedulerLaneMCPURL
// (scheduler.go); an empty address stays empty, which is a sidecar holding no
// token and therefore no K3s server to register at all (AC-J6).
func k3sLaneMCPURL(raw, lane, incarnation string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if !isLaneRole(lane) {
		return "", fmt.Errorf("a manager lane is %s", strings.Join(laneRoles, " or "))
	}
	if !workID.MatchString(incarnation) {
		return "", errors.New("an incarnation is 1..128 letters, digits, _ or -")
	}
	parsed.Path = laneMCPPath(k3sMCPLanePathPrefix(parsed.Path), lane, incarnation)
	return parsed.String(), nil
}

// laneK3SMCPURL is the K3s MCP address this workload registers: the pod's
// plain one, or — when the workload is a lane of a manager pair — that lane's
// own. A lane reaches the K3s MCP as itself for the reason it reaches the work
// database and the scheduler as itself: what a lane is offered follows the
// address it calls from, so the role has to be configuration the platform
// writes on every boot rather than anything the model could claim (AC-N11,
// AC-J6 monitor exception).
//
// Both of the monitor lane's runners go through this one method — Codex
// renders it into its managed config, Claude Code takes it as `--k3s-mcp-url`
// (manager_monitor_claude.go). That is deliberate: the deployment chooses the
// runner (`MANAGER_MONITOR_RUNNER`), and a narrowing that applied to one CLI
// and not the other would hand the full surface to an unattended lane on
// whichever runner was forgotten — silently, because the address would still
// look like a working one.
func (c codexCLI) laneK3SMCPURL() (string, error) {
	mcpURL, err := k3sProxyMCPURL(c.k3sProxyURL)
	if err != nil || c.lane == "" {
		return mcpURL, err
	}
	return k3sLaneMCPURL(mcpURL, c.lane, c.laneIncarnation)
}

// withK3SMCPLane routes a manager lane's calls to the K3s MCP.
//
// A request on the plain MCP path is passed through exactly as it was. That is
// the address every session with one conversation registers — claude-code,
// codex-task, and a manager that was never paired — and narrowing it would
// narrow sessions this has nothing to do with, through a proxy container those
// types share (control-plane/internal/adapter/k8s, loopbackK3SMCPProxy).
//
// Under the lane prefix the role is read from the address and the lane segment
// is stripped, so the upstream server is reached on its own path. A malformed
// lane address is refused by name rather than falling through to the plain
// path: answering it from the full surface is the one thing these addresses
// exist to prevent.
func withK3SMCPLane(next http.Handler, mcpPath string, paired bool, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	prefix := k3sMCPLanePathPrefix(mcpPath)
	// Built once rather than per request: the monitor's surface is a property
	// of the role, not of the call.
	monitor := narrowK3SMCPToMonitor(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, underPrefix, refusal := laneCallerFromPath(prefix, r.URL.Path)
		if !underPrefix {
			next.ServeHTTP(w, r)
			return
		}
		if refusal != "" {
			http.Error(w, refusal, http.StatusNotFound)
			return
		}
		// A pod with one conversation has no lane for this address to belong
		// to. It is refused by name for the reason the pair's opt-in refuses a
		// value it does not recognise (manager_lane.go): a lane address that
		// quietly answered from the only lane there is would look like a
		// monitor that is really the person's chat.
		if !paired {
			http.Error(w, "this pod runs one conversation: "+prefix+
				" is a manager pair's address, and this session's K3s MCP is "+mcpPath,
				http.StatusNotFound)
			return
		}
		scoped := r.Clone(r.Context())
		scoped.URL.Path = mcpPath
		logger.Debug("k3s mcp lane request", "lane", caller.lane, "incarnation", caller.incarnation)
		// Only the monitor is narrowed. The parent lane is the conversation a
		// person is reading, so it keeps the surface it always had — an
		// approval it raises has someone there to answer it
		// (k3s_mcp_monitor_surface.go).
		if caller.lane == laneMonitor {
			monitor.ServeHTTP(w, scoped)
			return
		}
		next.ServeHTTP(w, scoped)
	})
}
