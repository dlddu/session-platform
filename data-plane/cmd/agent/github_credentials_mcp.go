package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The GitHub credentials MCP (docs/prd/claude-code-workload.md AC-E9,
// docs/prd/codex-task-workload.md AC-M5): a model in claude-code or codex-task
// that needs git or gh to reach GitHub used to call the K3s MCP's
// github_app_installation_token itself and copy the token from the tool result
// into a file. The token then sat in the conversation, the session output and
// the telemetry. This server, run as `/agent github-credentials-mcp` in the
// workload container, makes the same call through the loopback K3s MCP sidecar
// and writes the token straight into git's and gh's own files in HOME. The
// tool result carries what was issued — expiry, repositories, permissions —
// and the files written, never the token.
//
// The arguments are the K3s MCP tool's, passed through unchanged (2026-12-09
// user decision): what may be issued is the K3s MCP's call, as it is for a
// direct call to github_app_installation_token.
const (
	githubCredentialsMCPCommand    = "github-credentials-mcp"
	githubCredentialsMCPServerName = "session-platform-github"
	// githubCredentialsServerName is the name both CLIs register the server
	// under, so the tool is mcp__github__github_credentials_install in either.
	githubCredentialsServerName = "github"
	githubCredentialsToolName   = "github_credentials_install"

	githubCredentialsUser = "x-access-token"

	// githubCredentialsCallTimeout matches the K3s MCP tool timeout codex
	// gives the K3s server itself: the K3s MCP may hold a call for its own
	// approval.
	githubCredentialsCallTimeout = codexK3SToolTimeout
	maxGitHubCredentialsResponse = 1 << 20
)

// githubTokenPattern covers every GitHub token prefix (ghp_, gho_, ghu_, ghs_,
// ghr_, github_pat_). Anything from upstream that reaches the tool result is
// scrubbed with it, so an error text that echoed a token cannot carry it out.
var githubTokenPattern = regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9_]{16,}|github_pat_[A-Za-z0-9_]{20,})`)

func redactGitHubTokens(text string) string {
	return githubTokenPattern.ReplaceAllString(text, redactedLiteral)
}

type githubCredentialsServer struct {
	k3sMCPURL string
	home      string
	client    *http.Client
	// git runs `git config`; a field so tests can stand in for it.
	git    func(ctx context.Context, home string, args ...string) error
	logger *slog.Logger
}

// runGitHubCredentialsMCP parses `github-credentials-mcp --k3s-mcp-url <u>
// [--home <dir>]` and serves until stdin closes.
func runGitHubCredentialsMCP(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var k3sURL, home string
	for i := 0; i < len(args); i++ {
		if i+1 >= len(args) {
			fmt.Fprintf(stderr, "%s: %s needs a value\n", githubCredentialsMCPCommand, args[i])
			return 2
		}
		switch args[i] {
		case "--k3s-mcp-url":
			k3sURL = args[i+1]
		case "--home":
			home = args[i+1]
		default:
			fmt.Fprintf(stderr, "%s: unknown argument %q\n", githubCredentialsMCPCommand, args[i])
			return 2
		}
		i++
	}
	if err := validateLoopbackMCPURL(k3sURL); err != nil {
		fmt.Fprintf(stderr, "%s: --k3s-mcp-url %v\n", githubCredentialsMCPCommand, err)
		return 2
	}
	if home == "" {
		home = os.Getenv("HOME")
	}
	if !filepath.IsAbs(home) {
		fmt.Fprintf(stderr, "%s: HOME must be an absolute path\n", githubCredentialsMCPCommand)
		return 2
	}
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// The sidecar is on loopback; no ambient proxy may carry the call away.
	transport.Proxy = nil
	server := githubCredentialsServer{
		k3sMCPURL: k3sURL,
		home:      filepath.Clean(home),
		client:    &http.Client{Timeout: githubCredentialsCallTimeout, Transport: transport},
		git:       runGitConfig,
		logger:    logger,
	}
	if err := server.serve(stdin, stdout); err != nil {
		fmt.Fprintln(stderr, githubCredentialsMCPCommand+":", err)
		return 1
	}
	return 0
}

// validateLoopbackMCPURL accepts the sidecar's MCP endpoint only: plain http
// to a loopback IP on the K3s MCP proxy port, any path.
func validateLoopbackMCPURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || raw == "" {
		return errors.New("must be a URL")
	}
	base := url.URL{Scheme: parsed.Scheme, Host: parsed.Host, User: parsed.User}
	return validateLoopbackSidecarEndpoint(base.String(), k3sMCPProxyPort)
}

func (s githubCredentialsServer) serve(stdin io.Reader, stdout io.Writer) error {
	reader := bufio.NewReaderSize(stdin, 64<<10)
	out := bufio.NewWriter(stdout)
	for {
		line, err := readCodexMCPLine(reader)
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return out.Flush()
		}
		if errors.Is(err, errCodexMCPLineTooLong) {
			if err := writeCodexMCP(out, jsonRPCResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
				Error: &jsonRPCError{Code: jsonRPCInvalidRequest, Message: "request exceeds the frame limit"}}); err != nil {
				return err
			}
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if response, ok := s.handle(line); ok {
			if err := writeCodexMCP(out, response); err != nil {
				return err
			}
		}
		if errors.Is(err, io.EOF) {
			return out.Flush()
		}
	}
}

func (s githubCredentialsServer) handle(line []byte) (jsonRPCResponse, bool) {
	if len(bytes.TrimSpace(line)) == 0 {
		return jsonRPCResponse{}, false
	}
	var req jsonRPCRequest
	if err := json.Unmarshal(line, &req); err != nil {
		return jsonRPCResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &jsonRPCError{Code: jsonRPCParseError, Message: "malformed JSON-RPC request"}}, true
	}
	if len(req.ID) == 0 || string(req.ID) == "null" {
		return jsonRPCResponse{}, false
	}
	reply := func(result any) (jsonRPCResponse, bool) {
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: result}, true
	}
	fail := func(code int, message string) (jsonRPCResponse, bool) {
		return jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Error: &jsonRPCError{Code: code, Message: message}}, true
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return fail(jsonRPCInvalidRequest, "not a JSON-RPC 2.0 request")
	}
	switch req.Method {
	case "initialize":
		version := sessionMCPProtocolVersion
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(req.Params, &params) == nil && params.ProtocolVersion != "" {
			version = params.ProtocolVersion
		}
		return reply(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": githubCredentialsMCPServerName, "version": sessionMCPServerVersion},
		})
	case "ping":
		return reply(map[string]any{})
	case "tools/list":
		return reply(map[string]any{"tools": githubCredentialsToolDefinitions()})
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return fail(jsonRPCInvalidParams, "tools/call needs a name and arguments")
		}
		if params.Name != githubCredentialsToolName {
			return fail(jsonRPCInvalidParams, "unknown tool "+params.Name)
		}
		ctx, cancel := context.WithTimeout(context.Background(), githubCredentialsCallTimeout)
		defer cancel()
		text, err := s.install(ctx, params.Arguments)
		if err != nil {
			return reply(codexToolResult(redactGitHubTokens(err.Error()), true))
		}
		return reply(codexToolResult(text, false))
	default:
		return fail(jsonRPCMethodNotFound, "GitHub credentials MCP does not implement "+req.Method)
	}
}

func githubCredentialsToolDefinitions() []map[string]any {
	return []map[string]any{{
		"name": githubCredentialsToolName,
		"description": "Issue a short-lived (about one hour) GitHub App installation token and install it for git and gh " +
			"in this session's HOME: ~/.git-credentials (with a credential.https://github.com.helper=store entry in " +
			"~/.gitconfig) and the github.com entry of ~/.config/gh/hosts.yml (with version \"1\" in ~/.config/gh/config.yml). " +
			"The token itself is never returned. " +
			"Arguments are those of the K3s MCP tool github_app_installation_token and are passed to it unchanged: " +
			"`repositories` (repository names without the owner; omit for every repository the app is installed on) " +
			"and `permissions` (for example {\"contents\": \"write\", \"pull_requests\": \"write\"}). " +
			"Call it again after the token expires.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"repositories": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Repository names (without owner) to scope the token to.",
				},
				"permissions": map[string]any{
					"type":                 "object",
					"additionalProperties": map[string]any{"type": "string"},
					"description":          "GitHub App permissions, name to level (read or write).",
				},
			},
		},
	}}
}

// githubCredentialsResult is what the tool returns: the issued token's
// metadata as the K3s MCP reported it, and where it now lives.
type githubCredentialsResult struct {
	ExpiresAt           string   `json:"expiresAt,omitempty"`
	RepositorySelection string   `json:"repositorySelection,omitempty"`
	Permissions         string   `json:"permissions,omitempty"`
	Files               []string `json:"files"`
	Note                string   `json:"note"`
}

func (s githubCredentialsServer) install(ctx context.Context, arguments json.RawMessage) (string, error) {
	result, err := installGitHubCredentials(ctx, s.client, s.k3sMCPURL, s.home, arguments, s.git)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return redactGitHubTokens(string(encoded)), nil
}

// The three ways an install fails, kept apart so the agent's HTTP route can
// answer each with its own status (AC-E10).
var (
	// errGitHubCredentialsArgs: the arguments are not a JSON object.
	errGitHubCredentialsArgs = errors.New("arguments must be a JSON object")
	// errGitHubCredentialsUnavailable: no K3s MCP to ask — the sidecar holds
	// no token or cannot be reached.
	errGitHubCredentialsUnavailable = errors.New("the K3s MCP sidecar cannot issue GitHub tokens in this session")
	// errGitHubCredentialsIssue: the K3s MCP was reached and did not issue.
	errGitHubCredentialsIssue = errors.New("GitHub token was not issued")
)

// installGitHubCredentials is the whole install: ask the sidecar's K3s MCP for
// a token with the arguments as given, write it into home, and report what was
// issued. Both the in-session stdio server (AC-E9) and the agent route another
// session calls through the control plane (AC-E10) run it, so the token is
// issued and written in the pod that uses it and never leaves that pod.
func installGitHubCredentials(ctx context.Context, client *http.Client, k3sMCPURL, home string, arguments json.RawMessage,
	git func(context.Context, string, ...string) error) (githubCredentialsResult, error) {
	if len(bytes.TrimSpace(arguments)) == 0 || string(bytes.TrimSpace(arguments)) == "null" {
		arguments = json.RawMessage("{}")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(arguments, &object); err != nil {
		return githubCredentialsResult{}, errGitHubCredentialsArgs
	}
	issued, err := issueGitHubToken(ctx, client, k3sMCPURL, arguments)
	if err != nil {
		return githubCredentialsResult{}, err
	}
	files, err := installGitHubToken(ctx, home, issued.token, git)
	if err != nil {
		return githubCredentialsResult{}, err
	}
	return githubCredentialsResult{
		ExpiresAt:           issued.expiresAt,
		RepositorySelection: issued.repositorySelection,
		Permissions:         issued.permissions,
		Files:               files,
		Note:                "git and gh now authenticate to github.com with this token until it expires; the token is not shown.",
	}, nil
}

type issuedGitHubToken struct {
	token               string
	expiresAt           string
	repositorySelection string
	permissions         string
}

// issueGitHubToken calls github_app_installation_token on the sidecar. The
// sidecar adds the K3s MCP bearer; this process never holds it.
func issueGitHubToken(ctx context.Context, client *http.Client, k3sMCPURL string, arguments json.RawMessage) (issuedGitHubToken, error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": githubTokenTool, "arguments": arguments},
	})
	if err != nil {
		return issuedGitHubToken{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k3sMCPURL, bytes.NewReader(body))
	if err != nil {
		return issuedGitHubToken{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := client.Do(req)
	if err != nil {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP is not reachable through the sidecar", errGitHubCredentialsUnavailable)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxGitHubCredentialsResponse+1))
	if err != nil {
		return issuedGitHubToken{}, errors.New("K3s MCP response could not be read")
	}
	if len(raw) > maxGitHubCredentialsResponse {
		return issuedGitHubToken{}, errors.New("K3s MCP response is too large")
	}
	if resp.StatusCode == http.StatusServiceUnavailable {
		// The sidecar's own answer when it holds no token (k3s_mcp_proxy.go).
		return issuedGitHubToken{}, errGitHubCredentialsUnavailable
	}
	if resp.StatusCode != http.StatusOK {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP returned status %d", errGitHubCredentialsIssue, resp.StatusCode)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = lastSSEData(raw)
	}
	return parseIssuedGitHubToken(raw)
}

// lastSSEData is the last data payload of an event stream: a Streamable HTTP
// server may answer a single call as a one-event stream.
func lastSSEData(raw []byte) []byte {
	var last []byte
	for _, line := range bytes.Split(raw, []byte("\n")) {
		if data, ok := bytes.CutPrefix(bytes.TrimRight(line, "\r"), []byte("data:")); ok {
			last = bytes.TrimSpace(data)
		}
	}
	return last
}

func parseIssuedGitHubToken(body []byte) (issuedGitHubToken, error) {
	var resp struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				Resource struct {
					Text string `json:"text"`
				} `json:"resource"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP response is not JSON-RPC", errGitHubCredentialsIssue)
	}
	if resp.Error != nil {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP refused the call: %s", errGitHubCredentialsIssue, resp.Error.Message)
	}
	var texts []string
	for _, item := range resp.Result.Content {
		switch item.Type {
		case "resource":
			texts = append(texts, item.Resource.Text)
		case "text":
			texts = append(texts, item.Text)
		}
	}
	if resp.Result.IsError {
		return issuedGitHubToken{}, fmt.Errorf("%w: %s failed: %s", errGitHubCredentialsIssue, githubTokenTool, strings.TrimSpace(strings.Join(texts, "\n")))
	}
	var issued issuedGitHubToken
	for _, text := range texts {
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if token, ok := strings.CutPrefix(line, "GITHUB_TOKEN="); ok {
				issued.token = strings.TrimSpace(token)
			} else if v, ok := strings.CutPrefix(line, "# Expires at:"); ok {
				issued.expiresAt = strings.TrimSpace(v)
			} else if v, ok := strings.CutPrefix(line, "# Repository selection:"); ok {
				issued.repositorySelection = strings.TrimSpace(v)
			} else if v, ok := strings.CutPrefix(line, "# Permissions:"); ok {
				issued.permissions = strings.TrimSpace(v)
			}
		}
	}
	if issued.token == "" {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP response omitted GITHUB_TOKEN", errGitHubCredentialsIssue)
	}
	// The token goes into a URL userinfo and a YAML scalar: anything outside
	// the token alphabet would change what those files mean.
	if strings.ContainsFunc(issued.token, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.')
	}) {
		return issuedGitHubToken{}, fmt.Errorf("%w: K3s MCP returned a token with unexpected characters", errGitHubCredentialsIssue)
	}
	return issued, nil
}

// installGitHubToken writes the token into git's and gh's files under home and
// returns the paths it wrote, relative to home with a leading ~/.
func installGitHubToken(ctx context.Context, home, token string, git func(context.Context, string, ...string) error) ([]string, error) {
	credentials := filepath.Join(home, ".git-credentials")
	existing, err := readOptionalFile(credentials)
	if err != nil {
		return nil, fmt.Errorf("read ~/.git-credentials: %w", err)
	}
	if err := replaceFileAtomic(credentials, mergeGitCredentials(existing, token), 0o600); err != nil {
		return nil, fmt.Errorf("write ~/.git-credentials: %w", err)
	}
	// Scoped to github.com so a helper the person set for other hosts keeps
	// working, and replace-all so repeated calls leave one entry.
	if err := git(ctx, home, "config", "--file", filepath.Join(home, ".gitconfig"),
		"--replace-all", "credential.https://"+githubHost+".helper", "store"); err != nil {
		return nil, fmt.Errorf("configure git credential helper: %w", err)
	}
	ghDir := filepath.Join(home, ".config", "gh")
	if err := os.MkdirAll(ghDir, 0o700); err != nil {
		return nil, fmt.Errorf("create ~/.config/gh: %w", err)
	}
	hosts := filepath.Join(ghDir, "hosts.yml")
	existing, err = readOptionalFile(hosts)
	if err != nil {
		return nil, fmt.Errorf("read ~/.config/gh/hosts.yml: %w", err)
	}
	if err := replaceFileAtomic(hosts, mergeGHHosts(existing, token), 0o600); err != nil {
		return nil, fmt.Errorf("write ~/.config/gh/hosts.yml: %w", err)
	}
	// Without config.yml's version gh migrates hosts.yml to its multi-account
	// layout on first run, and that migration looks the user up — which an
	// installation token cannot do, so every gh command would fail.
	config := filepath.Join(ghDir, "config.yml")
	existing, err = readOptionalFile(config)
	if err != nil {
		return nil, fmt.Errorf("read ~/.config/gh/config.yml: %w", err)
	}
	if updated, changed := markGHConfigMigrated(existing); changed {
		if err := replaceFileAtomic(config, updated, 0o600); err != nil {
			return nil, fmt.Errorf("write ~/.config/gh/config.yml: %w", err)
		}
	}
	return []string{"~/.git-credentials", "~/.gitconfig", "~/.config/gh/hosts.yml", "~/.config/gh/config.yml"}, nil
}

func readOptionalFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// replaceFileAtomic replaces path with data. The rename replaces a symlink at
// path instead of writing through it.
func replaceFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// mergeGitCredentials keeps every line for another host and puts this token's
// line in place of any github.com line.
func mergeGitCredentials(existing []byte, token string) []byte {
	var out bytes.Buffer
	for _, line := range strings.Split(string(existing), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if parsed, err := url.Parse(trimmed); err == nil && strings.EqualFold(parsed.Hostname(), githubHost) {
			continue
		}
		out.WriteString(trimmed + "\n")
	}
	out.WriteString("https://" + githubCredentialsUser + ":" + token + "@" + githubHost + "\n")
	return out.Bytes()
}

// mergeGHHosts replaces the github.com block of gh's hosts.yml and keeps every
// other top-level host block as it was. gh writes this file with one host per
// unindented key, which is all this reads.
func mergeGHHosts(existing []byte, token string) []byte {
	var out bytes.Buffer
	skipping := false
	for _, line := range strings.Split(string(existing), "\n") {
		if line != "" && line[0] != ' ' && line[0] != '\t' && line[0] != '#' {
			key := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ":"))
			key = strings.Trim(key, `"'`)
			skipping = strings.EqualFold(key, githubHost)
		}
		if skipping || strings.TrimSpace(line) == "" {
			continue
		}
		out.WriteString(line + "\n")
	}
	fmt.Fprintf(&out, "%s:\n", githubHost)
	fmt.Fprintf(&out, "    users:\n        %s:\n            oauth_token: %s\n", githubCredentialsUser, token)
	fmt.Fprintf(&out, "    git_protocol: https\n")
	fmt.Fprintf(&out, "    oauth_token: %s\n", token)
	fmt.Fprintf(&out, "    user: %s\n", githubCredentialsUser)
	return out.Bytes()
}

// markGHConfigMigrated adds a top-level `version: "1"` to gh's config.yml
// when it has none. A version that is already there is left alone.
func markGHConfigMigrated(existing []byte) ([]byte, bool) {
	for _, line := range strings.Split(string(existing), "\n") {
		if strings.HasPrefix(line, "version:") {
			return existing, false
		}
	}
	out := string(existing)
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return []byte(out + "version: \"1\"\n"), true
}

func runGitConfig(ctx context.Context, home string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Env = append(os.Environ(), "HOME="+home, "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
