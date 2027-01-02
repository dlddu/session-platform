// Platform tools MCP (docs/prd/codex-workload.md AC-J10): what a manager asks
// the control plane and PocketAide for, served by its loopback k3s-mcp-proxy
// sidecar. The sidecar calls both itself with projected ServiceAccount tokens,
// so neither the call nor a credential passes through the K3s MCP or the
// container the agent runs in.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// Keep in sync with control-plane/internal/adapter/k8s (platform_tools.go).
	sessionAPIURLEnv       = "SESSION_API_URL"
	sessionAPITokenFileEnv = "SESSION_API_TOKEN_FILE"
	pocketAideURLEnv       = "POCKET_AIDE_URL"
	pocketAideTokenFileEnv = "POCKET_AIDE_TOKEN_FILE"
	platformToolsMCPURLEnv = "PLATFORM_TOOLS_MCP_URL"
	platformToolsMCPPath   = "/platform-tools/mcp"
	platformToolsMCPName   = "session-platform-tools"

	toolApprovalsTool        = "session_tool_approvals"
	toolApprovalDecideTool   = "session_tool_approval_decide"
	githubInstallTool        = "session_github_credentials_install"
	chatPresenceTool         = "pocket_aide_chat_presence_get"
	chatDiagnosticsTool      = "pocket_aide_chat_diagnostics_get"
	maxPlatformResponseBytes = 4 << 20

	// The control plane may be scaled to zero behind its gateway, and the first
	// request then waits for it to start.
	platformRequestTimeout = 90 * time.Second
	// An install wakes an idle session and waits for that pod's own token.
	platformInstallTimeout = 5 * time.Minute
)

// platformAPI is one upstream the sidecar calls as this pod's ServiceAccount.
type platformAPI struct {
	name      string
	baseURL   string
	tokenFile string
	client    *http.Client
}

// newPlatformAPI returns nil for a deployment that names no address, whose
// tools are then not listed.
func newPlatformAPI(name, baseURL, tokenFile string) (*platformAPI, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, nil
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return nil, fmt.Errorf("%s address must be an http(s) URL", name)
	}
	if tokenFile = strings.TrimSpace(tokenFile); tokenFile == "" {
		// The control plane answers a request without a token as the operator,
		// who sees every tenant's sessions.
		return nil, fmt.Errorf("%s has an address but no token file", name)
	}
	return &platformAPI{name: name, baseURL: baseURL, tokenFile: tokenFile, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type platformAPIError struct {
	api     string
	status  int
	message string
}

func (e *platformAPIError) Error() string {
	kind := "API error"
	switch e.status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		kind = "invalid argument"
	case http.StatusUnauthorized, http.StatusForbidden:
		kind = "this session's service account was refused"
	case http.StatusNotFound:
		kind = "not found"
	case http.StatusConflict:
		kind = "conflict"
	}
	return fmt.Sprintf("%s: %s (HTTP %d): %s", e.api, kind, e.status, e.message)
}

func (a *platformAPI) call(ctx context.Context, method, path string, in, out any) error {
	raw, err := os.ReadFile(a.tokenFile)
	if err != nil {
		return fmt.Errorf("%s: service account token: %w", a.name, err)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return fmt.Errorf("%s: service account token is empty", a.name)
	}
	var body io.Reader
	if in != nil {
		encoded, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", a.name, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPlatformResponseBytes+1))
	if err != nil {
		return fmt.Errorf("%s: read response: %w", a.name, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &platformAPIError{api: a.name, status: resp.StatusCode, message: platformErrorMessage(data, resp.Status)}
	}
	if len(data) > maxPlatformResponseBytes {
		return fmt.Errorf("%s: response is over %d bytes", a.name, maxPlatformResponseBytes)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s: unreadable response: %w", a.name, err)
	}
	return nil
}

func platformErrorMessage(body []byte, status string) string {
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &parsed) == nil && parsed.Error != "" {
		return parsed.Error
	}
	return status
}

type waitingToolCall struct {
	ID        string          `json:"id"`
	Tool      string          `json:"tool"`
	Input     json.RawMessage `json:"input"`
	ArgsHash  string          `json:"argsHash"`
	ToolUseID string          `json:"toolUseId"`
	Epoch     string          `json:"epoch"`
	AskedAt   string          `json:"askedAt"`
	ExpiresAt string          `json:"expiresAt"`
}

type waitingToolCalls struct {
	Epoch     string            `json:"epoch"`
	Approvals []waitingToolCall `json:"approvals"`
}

type toolCallDecision struct {
	Decision string `json:"decision"`
	ArgsHash string `json:"argsHash"`
	Epoch    string `json:"epoch"`
	Reason   string `json:"reason,omitempty"`
}

type platformSession struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	WorkloadType     string   `json:"workloadType"`
	State            string   `json:"state"`
	Pod              string   `json:"pod,omitempty"`
	Plugins          []string `json:"plugins,omitempty"`
	MemoryMultiplier int      `json:"memoryMultiplier,omitempty"`
	CreatedAt        string   `json:"createdAt"`
	LastAccess       string   `json:"lastAccess"`
}

type githubInstallRequest struct {
	Repositories []string          `json:"repositories,omitempty"`
	Permissions  map[string]string `json:"permissions,omitempty"`
}

type githubInstallResult struct {
	Session             platformSession `json:"session"`
	Path                string          `json:"path"`
	ExpiresAt           string          `json:"expiresAt,omitempty"`
	RepositorySelection string          `json:"repositorySelection,omitempty"`
	Permissions         string          `json:"permissions,omitempty"`
	Files               []string        `json:"files"`
}

// chatPresence keeps last_seen_at present and null when PocketAide has not
// seen the screen: that is "unknown", and present=false with a time is "left".
type chatPresence struct {
	Present    bool   `json:"present"`
	LastSeenAt *int64 `json:"last_seen_at"`
	TTLSeconds int    `json:"ttl_seconds"`
}

// chatDiagnosticEvent lists the fields that may reach the model; one PocketAide
// adds later is dropped here until it is named.
type chatDiagnosticEvent struct {
	At           int64  `json:"at"`
	Kind         string `json:"kind"`
	Surface      string `json:"surface"`
	BubbleHeight string `json:"bubble_height,omitempty"`
	Zone         string `json:"zone,omitempty"`
	Travel       string `json:"travel,omitempty"`
	Duration     string `json:"duration,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Streaming    *bool  `json:"streaming,omitempty"`
	Scrolling    *bool  `json:"scrolling,omitempty"`
	OK           *bool  `json:"ok,omitempty"`
	Target       string `json:"target,omitempty"`
}

type chatDiagnostics struct {
	Events           []chatDiagnosticEvent `json:"events"`
	Count            int                   `json:"count"`
	Dropped          int                   `json:"dropped"`
	Capacity         int                   `json:"capacity"`
	RetentionSeconds int                   `json:"retention_seconds"`
}

type platformTools struct {
	sessions   *platformAPI
	pocketAide *platformAPI
}

// platformToolsFromEnv returns nil when neither upstream is configured.
func platformToolsFromEnv(getenv func(string) string) (*platformTools, error) {
	sessions, err := newPlatformAPI("session platform", getenv(sessionAPIURLEnv), getenv(sessionAPITokenFileEnv))
	if err != nil {
		return nil, err
	}
	pocketAide, err := newPlatformAPI("PocketAide", getenv(pocketAideURLEnv), getenv(pocketAideTokenFileEnv))
	if err != nil {
		return nil, err
	}
	if sessions == nil && pocketAide == nil {
		return nil, nil
	}
	return &platformTools{sessions: sessions, pocketAide: pocketAide}, nil
}

func platformToolsMCPURLFromEnv(getenv func(string) string) (string, error) {
	raw := strings.TrimSpace(getenv(platformToolsMCPURLEnv))
	if raw == "" {
		return "", nil
	}
	if !strings.HasPrefix(raw, "http://127.0.0.1:") || !strings.HasSuffix(raw, platformToolsMCPPath) {
		return "", fmt.Errorf("%s must be an http URL on 127.0.0.1 ending in %s", platformToolsMCPURLEnv, platformToolsMCPPath)
	}
	return raw, nil
}

func platformToolDefinition(name, description string, properties map[string]any, required []string, readOnly, destructive bool) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) != 0 {
		schema["required"] = required
	}
	return map[string]any{
		"name": name, "description": description, "inputSchema": schema,
		"annotations": map[string]any{"readOnlyHint": readOnly, "destructiveHint": destructive,
			"idempotentHint": readOnly, "openWorldHint": true},
	}
}

func (p *platformTools) definitions() []map[string]any {
	text := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	defs := []map[string]any{}
	if p.sessions != nil {
		defs = append(defs,
			platformToolDefinition(toolApprovalsTool,
				"List the tool calls a claude-code session's running turn waits on a decision for. Only a turn sent with tool approvals stops this way, and only calls the platform policy allows are listed; a call the policy denies is denied without being listed. Each entry has id, tool, input (the arguments the model asked for), argsHash, toolUseId, epoch, askedAt and expiresAt; the response also has epoch, the run of the session that put the calls up. Passive: it does not wake an idle session, restore a snapshot or count as an access, and a session without a live pod lists nothing. A call leaves the list once decided, once its turn ends, once a snapshot closes it or once its window passes. An unknown id is a not found error; a session of another workload type is an invalid argument error.",
				map[string]any{"id": text("Session id.")}, []string{"id"}, true, false),
			platformToolDefinition(toolApprovalDecideTool,
				"Approve or deny one tool call a claude-code session's running turn waits on. approve runs that call with the arguments the model made, unchanged; deny refuses it and the model receives note as the tool's result. The turn goes on with the decision. The decision is bound to the call by approvalId, argsHash and epoch as session_tool_approvals reported them: a conflict error means the arguments or the run changed since that list, and a not found error means the call no longer waits (decided, closed with its turn, or past its window). One call per decision. Deciding counts as an access, and the session records the deciding service account.",
				map[string]any{
					"id":         text("Session id."),
					"approvalId": text("The waiting call's id from session_tool_approvals."),
					"decision":   map[string]any{"type": "string", "enum": []string{"approve", "deny"}},
					"argsHash":   text("The call's argsHash from session_tool_approvals."),
					"epoch":      text("The epoch session_tool_approvals reported."),
					"note":       text("The reason, kept in the session's record and given to the model on a denial."),
				}, []string{"id", "approvalId", "decision", "argsHash", "epoch"}, false, true),
			platformToolDefinition(githubInstallTool,
				"Install a GitHub token (about one hour) for git and gh inside a claude-code or codex-task session. That session's own pod issues the token through its K3s MCP sidecar's github_app_installation_token, with repositories and permissions passed on unchanged, and writes it to ~/.git-credentials, ~/.gitconfig and gh's configuration in that session's HOME. The token is not in the result, which has expiresAt, repositorySelection, permissions, files, session and path. A repeated call replaces that session's github.com credentials. It wakes an idle session; an archived (snapshot) session is refused and nothing is sent to it. An unknown id is a not found error; another workload type is an invalid argument error; HTTP 503 means that session's sidecar has no K3s MCP token and HTTP 502 that the K3s MCP issued none, and nothing was written in either case.",
				map[string]any{
					"id": text("Session id of the claude-code or codex-task session."),
					"repositories": map[string]any{"type": "array", "items": map[string]any{"type": "string"},
						"description": "Repository names without the owner. Omitted, the token covers every repository the GitHub App is installed on."},
					"permissions": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"},
						"description": "Permission name to access level, such as {\"contents\": \"write\"}."},
				}, []string{"id"}, false, false))
	}
	if p.pocketAide != nil {
		defs = append(defs,
			platformToolDefinition(chatPresenceTool,
				"Report whether the owner's PocketAide chat screen was open within the last ttl_seconds. Returns present, last_seen_at (unix seconds of the screen's last read, or null when PocketAide has not seen it since it started, which is unknown rather than away) and ttl_seconds. It is about the chat screen, not whether the phone is unlocked. The owner is the person who registered this session's service account as a PocketAide caller. Reads only; the owner is not notified.",
				map[string]any{}, nil, true, false),
			platformToolDefinition(chatDiagnosticsTool,
				"Read the recent gesture events PocketAide's chat screen recorded for the owner, oldest first. Each event has at (unix milliseconds on the device), kind (pointer_down, pointer_up, pointer_cancel, selection_shown, selection_gone, link_handler, system_open, copy_handler) and surface (list, bubble, text, link, chip, my_bubble, queued_bubble, avatar, list_end_button) and, where they apply, bubble_height (le_1vp, 1_2vp, gt_2vp: the bubble against the list's viewport), zone (text, rule, chip, inside, below_8dp, below_24dp, outside: the press against that bubble), travel (le_8dp, 8_24dp, gt_24dp), duration (le_200ms, 200_600ms, gt_600ms), reason, streaming, scrolling, ok and target (a digest of the address, not the address). Also returns count, dropped (events pushed out before they were read; above 0 the beginning of the window is missing), capacity and retention_seconds. No message text, address or clipboard content is recorded. The owner is the person who registered this session's service account as a PocketAide caller. Reads only.",
				map[string]any{}, nil, true, false))
	}
	return defs
}

type invalidPlatformArgument string

func (e invalidPlatformArgument) Error() string { return string(e) }

func decodePlatformArguments(raw json.RawMessage, into any) error {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage(`{}`)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return invalidPlatformArgument("arguments: " + err.Error())
	}
	return nil
}

func platformSessionPath(id string) (string, error) {
	if !workID.MatchString(id) {
		return "", invalidPlatformArgument("id must be a session id")
	}
	return "/api/v1/sessions/" + url.PathEscape(id), nil
}

func (p *platformTools) toolApprovals(ctx context.Context, raw json.RawMessage) (any, error) {
	var args struct {
		ID string `json:"id"`
	}
	if err := decodePlatformArguments(raw, &args); err != nil {
		return nil, err
	}
	path, err := platformSessionPath(args.ID)
	if err != nil {
		return nil, err
	}
	page := waitingToolCalls{}
	if err := p.sessions.call(ctx, http.MethodGet, path+"/tool-approvals", nil, &page); err != nil {
		return nil, err
	}
	if page.Approvals == nil {
		page.Approvals = []waitingToolCall{}
	}
	return page, nil
}

func (p *platformTools) decideToolApproval(ctx context.Context, raw json.RawMessage) (any, error) {
	var args struct {
		ID         string `json:"id"`
		ApprovalID string `json:"approvalId"`
		Decision   string `json:"decision"`
		ArgsHash   string `json:"argsHash"`
		Epoch      string `json:"epoch"`
		Note       string `json:"note"`
	}
	if err := decodePlatformArguments(raw, &args); err != nil {
		return nil, err
	}
	path, err := platformSessionPath(args.ID)
	if err != nil {
		return nil, err
	}
	if args.Decision != "approve" && args.Decision != "deny" {
		return nil, invalidPlatformArgument(`decision must be "approve" or "deny"`)
	}
	if !workID.MatchString(args.ApprovalID) || args.ArgsHash == "" || args.Epoch == "" {
		return nil, invalidPlatformArgument("approvalId, argsHash and epoch are required: they name the call the decision was taken on")
	}
	var ignored json.RawMessage
	if err := p.sessions.call(ctx, http.MethodPost, path+"/tool-approvals/"+url.PathEscape(args.ApprovalID)+"/decide",
		toolCallDecision{Decision: args.Decision, ArgsHash: args.ArgsHash, Epoch: args.Epoch, Reason: args.Note}, &ignored); err != nil {
		return nil, err
	}
	return map[string]string{"id": args.ApprovalID, "decision": args.Decision}, nil
}

func (p *platformTools) installGitHub(ctx context.Context, raw json.RawMessage) (any, error) {
	var args struct {
		ID string `json:"id"`
		githubInstallRequest
	}
	if err := decodePlatformArguments(raw, &args); err != nil {
		return nil, err
	}
	path, err := platformSessionPath(args.ID)
	if err != nil {
		return nil, err
	}
	// The control plane would restore a snapshot inside this call, which can
	// outlast it and leave the caller not knowing whether a token was written.
	var target platformSession
	if err := p.sessions.call(ctx, http.MethodGet, path, nil, &target); err != nil {
		return nil, err
	}
	if target.State == "snapshot" {
		return nil, fmt.Errorf("session %s is archived (state snapshot) and this tool does not restore it; nothing was sent to it", args.ID)
	}
	var result githubInstallResult
	if err := p.sessions.call(ctx, http.MethodPost, path+"/github-credentials", args.githubInstallRequest, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (p *platformTools) chatPresence(ctx context.Context, raw json.RawMessage) (any, error) {
	if err := decodePlatformArguments(raw, &struct{}{}); err != nil {
		return nil, err
	}
	var presence chatPresence
	err := p.pocketAide.call(ctx, http.MethodGet, "/api/external/chat-presence", nil, &presence)
	return presence, err
}

func (p *platformTools) chatDiagnostics(ctx context.Context, raw json.RawMessage) (any, error) {
	if err := decodePlatformArguments(raw, &struct{}{}); err != nil {
		return nil, err
	}
	diagnostics := chatDiagnostics{}
	err := p.pocketAide.call(ctx, http.MethodGet, "/api/external/chat-diagnostics", nil, &diagnostics)
	if diagnostics.Events == nil {
		diagnostics.Events = []chatDiagnosticEvent{}
	}
	return diagnostics, err
}

func (p *platformTools) callTool(ctx context.Context, params json.RawMessage) (any, *jsonRPCError) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "malformed tools/call params"}
	}
	var run func(context.Context, json.RawMessage) (any, error)
	timeout := platformRequestTimeout
	if p.sessions != nil {
		switch call.Name {
		case toolApprovalsTool:
			run = p.toolApprovals
		case toolApprovalDecideTool:
			run = p.decideToolApproval
		case githubInstallTool:
			run, timeout = p.installGitHub, platformInstallTimeout
		}
	}
	if p.pocketAide != nil {
		switch call.Name {
		case chatPresenceTool:
			run = p.chatPresence
		case chatDiagnosticsTool:
			run = p.chatDiagnostics
		}
	}
	if run == nil {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: "unknown tool " + call.Name}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	result, err := run(ctx, call.Arguments)
	var invalid invalidPlatformArgument
	if errors.As(err, &invalid) {
		return nil, &jsonRPCError{Code: jsonRPCInvalidParams, Message: err.Error()}
	}
	if err != nil {
		return managerWorkDBToolResult(map[string]string{"error": err.Error()}, true), nil
	}
	return managerWorkDBToolResult(result, false), nil
}

func (p *platformTools) serveMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "platform tools MCP accepts POST", http.StatusMethodNotAllowed)
		return
	}
	var req jsonRPCRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSessionMCPRequestBytes)).Decode(&req); err != nil {
		writeJSONRPCError(w, nil, jsonRPCParseError, "malformed JSON-RPC request")
		return
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		writeJSONRPCError(w, req.ID, jsonRPCInvalidRequest, "not a JSON-RPC 2.0 request")
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	switch req.Method {
	case "initialize":
		writeJSONRPCResult(w, req.ID, map[string]any{
			"protocolVersion": sessionMCPProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": platformToolsMCPName, "version": sessionMCPServerVersion},
		})
	case "tools/list":
		writeJSONRPCResult(w, req.ID, map[string]any{"tools": p.definitions()})
	case "tools/call":
		result, rpcErr := p.callTool(r.Context(), req.Params)
		if rpcErr != nil {
			writeJSONRPCError(w, req.ID, rpcErr.Code, rpcErr.Message)
			return
		}
		writeJSONRPCResult(w, req.ID, result)
	case "ping":
		writeJSONRPCResult(w, req.ID, map[string]any{})
	default:
		writeJSONRPCError(w, req.ID, jsonRPCMethodNotFound, "platform tools MCP does not implement "+req.Method)
	}
}

func withPlatformTools(next http.Handler, tools *platformTools) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == platformToolsMCPPath {
			tools.serveMCP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
