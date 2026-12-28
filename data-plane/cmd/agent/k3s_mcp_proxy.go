package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// The minimax-code workload reaches the homelab K3s MCP the way it reaches its
// model provider: through a helper pod container that holds the token (AC-G5,
// AC-G6). mcode expands no environment variable in a plugin's MCP headers, so a
// token the CLI could use would have to be written into HOME, which is
// archived. The proxy keeps that token out of the workload pod and out of every
// archive. It is not behind the session's approval gate: the K3s MCP gates its
// own writes, and a second gate would ask twice for the same action.
const (
	workloadK3SMCPProxy = "k3s-mcp-proxy"

	// Keep in sync with control-plane/internal/adapter/k8s (k3sMCPProxyPort).
	k3sMCPProxyPort     = 8093
	k3sMCPTokenEnv      = "K3S_MCP_TOKEN"
	k3sMCPURLEnv        = "K3S_MCP_URL"
	k3sMCPToolPolicyEnv = "K3S_MCP_TOOL_POLICY"
	defaultK3SMCPURL    = "https://homelab-k3s-mcp.llkm.nl/mcp"
	k3sMCPProxyHealthz  = "/healthz"

	// k3sMCPSessionIDHeader tells the K3s MCP which session-platform session a
	// call comes from, for display on its approval screen only (see
	// docs/prd/minimax-code-workload.md AC-G5).
	k3sMCPSessionIDHeader = "X-Session-Platform-Session-Id"
)

// k3sMCPProxyRequestHeaderAllowed is the MCP Streamable HTTP request surface.
// Anything else — above all a caller-supplied Authorization — is dropped before
// the proxy installs its own bearer.
func k3sMCPProxyRequestHeaderAllowed(name string) bool {
	switch http.CanonicalHeaderKey(name) {
	case "Accept",
		"Content-Type",
		"Last-Event-Id",
		"Mcp-Protocol-Version",
		"Mcp-Session-Id",
		"User-Agent":
		return true
	default:
		return false
	}
}

// newK3SMCPProxy serves the K3s MCP origin. An empty token is not a start
// failure: the Secret key is optional, and a deployment that has not set it
// keeps minimax-code sessions working without the K3s tools. The health route
// says which of the two it is, so the workload agent can leave the K3s server
// out rather than fail the pod.
func newK3SMCPProxy(rawURL, token, sessionID string, logger *slog.Logger) (*k3sMCPProxy, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// As for the provider proxy: no ambient HTTP(S)_PROXY may redirect the token.
	transport.Proxy = nil
	return newK3SMCPProxyWithTransport(rawURL, token, sessionID, logger, transport)
}

// k3sMCPFixedHeaders are the headers the proxy itself sets on every upstream
// request (docs/prd/minimax-code-workload.md AC-G5).
func k3sMCPFixedHeaders(sessionID string) map[string]string {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" || strings.ContainsFunc(sessionID, func(r rune) bool { return r < 0x21 || r == 0x7f }) {
		return nil
	}
	return map[string]string{k3sMCPSessionIDHeader: sessionID}
}

// k3sMCPProxy is the proxy's handler plus, when it holds a token and a
// marketplace directory, the marketplace bootstrap the caller starts
// (minimax_marketplace.go). minimax-code sets the directory; without one the
// proxy serves the session MCP's token mint alone (AC-H5).
type k3sMCPProxy struct {
	http.Handler
	seeder *miniMaxMarketplaceSeeder
}

func newK3SMCPProxyWithTransport(rawURL, token, sessionID string, logger *slog.Logger, transport http.RoundTripper) (*k3sMCPProxy, error) {
	origin, err := k3sMCPOrigin(rawURL)
	if err != nil {
		return nil, err
	}
	mcpPath, err := k3sMCPPath(rawURL)
	if err != nil {
		return nil, err
	}
	// Whether this pod runs a manager pair decides whether the lane addresses
	// mean anything here. It is read from the environment rather than carried
	// from main for the reason the scheduler reads it again (main.go): it
	// answers a different question in each place, and a misspelling has to fail
	// the start rather than read as "not paired".
	paired, err := managerPairOptIn()
	if err != nil {
		return nil, err
	}
	configured := token != ""
	var upstream http.Handler
	if configured {
		proxy, err := newHeaderScopedProxy(origin, token, logger, transport, k3sMCPProxyRequestHeaderAllowed, k3sMCPFixedHeaders(sessionID))
		if err != nil {
			return nil, err
		}
		upstream = proxy
	}
	health, err := json.Marshal(map[string]any{
		"status":     "ok",
		"workload":   workloadK3SMCPProxy,
		"configured": configured,
	})
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc(k3sMCPProxyHealthz, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(health)
	})
	result := &k3sMCPProxy{Handler: mux}
	if upstream != nil && strings.TrimSpace(os.Getenv(pluginSeedMarketplaceDirEnv)) != "" {
		result.seeder = newMiniMaxMarketplaceSeeder(upstream, mcpPath, logger)
		mux.HandleFunc(miniMaxPluginSeedPath, result.seeder.serveSeed)
		mux.HandleFunc(miniMaxPluginRefreshPath, result.seeder.serveRefresh)
	} else {
		mux.HandleFunc(miniMaxPluginSeedPath, serveUnconfiguredSeed)
		mux.HandleFunc(miniMaxPluginRefreshPath, serveUnconfiguredRefresh)
	}
	var sessionFacing http.Handler
	if upstream != nil {
		// Only what sessions send passes the deny filter; the seeder above
		// calls the upstream directly for its marketplace token.
		//
		// The lane routing wraps the tool policy rather than living inside it.
		// That placement is load-bearing: the policy's allow-all returns the
		// upstream untouched (AC-J6), and every codex and claude-code sidecar
		// is given allow-all — so a lane rule put inside that switch would be
		// skipped on exactly the deployments that have lanes.
		sessionFacing = withK3SMCPLane(
			k3sMCPSessionFacing(upstream, os.Getenv(k3sMCPToolPolicyEnv), logger),
			mcpPath, paired, logger)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if sessionFacing == nil {
			http.Error(w, "k3s mcp proxy has no token configured", http.StatusServiceUnavailable)
			return
		}
		sessionFacing.ServeHTTP(w, r)
	})
	return result, nil
}

// k3sMCPPath is the K3s MCP endpoint's path on its origin, which is where the
// marketplace bootstrap sends its own call.
func k3sMCPPath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		raw = defaultK3SMCPURL
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("k3s mcp URL is invalid")
	}
	if parsed.EscapedPath() == "" {
		return "/", nil
	}
	return parsed.EscapedPath(), nil
}

// k3sMCPOrigin reduces the configured MCP URL to its origin. The client keeps
// the path (the K3s MCP's own path, on the proxy's address), so forwarding to the
// full URL would double it.
func k3sMCPOrigin(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		raw = defaultK3SMCPURL
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("k3s mcp URL is invalid")
	}
	if parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return "", errors.New("k3s mcp URL must be an https URL without user info")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}
