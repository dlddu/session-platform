package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// roleSessionEnv marks a role session's workload container (AC-R1).
	// Keep in sync with control-plane/internal/adapter/k8s (RoleSessionEnvVar).
	roleSessionEnv = "ROLE_SESSION"
	// roleGetTool is the K3s MCP tool that answers a session with its own role.
	roleGetTool = "role_get"
	// roleFileFlag is how both runners take the role (claude-runner,
	// codex-runner).
	roleFileFlag = "--role-file"
	// roleFileName sits beside the state directory, not in it, so no archive
	// carries it: every pod reads the role anew.
	roleFileName = "role-instructions.md"

	maxRoleResponse = 256 << 10
	roleReadTimeout = 90 * time.Second
)

// roleSessionFromEnv is the role source of a role session, nil for any other.
// k3sMCPURL is asked at the first read, not here: claude-code learns its
// sidecar's endpoint only when the workload prepares its home, after the
// config that carries this source is built.
func roleSessionFromEnv(k3sMCPURL func() string, stateDir string) *roleInstructions {
	if os.Getenv(roleSessionEnv) != "1" {
		return nil
	}
	return &roleInstructions{
		mcpURL: k3sMCPURL,
		file:   filepath.Join(filepath.Dir(filepath.Clean(stateDir)), roleFileName),
		client: &http.Client{Timeout: roleReadTimeout},
	}
}

// roleInstructions reads a role session's role once per pod (AC-R1). The role
// is the version the session was bound to when it started, which never
// changes, so the first successful read serves every later turn — and every
// turn hands the model the same text, keeping the provider's prompt cache.
type roleInstructions struct {
	mcpURL func() string
	file   string
	client *http.Client

	mu    sync.Mutex
	ready bool
}

// path returns the file holding the role, reading it on the first call. A nil
// source (not a role session) returns "". A failed read is not remembered, so
// the next turn tries again.
func (r *roleInstructions) path(ctx context.Context) (string, error) {
	if r == nil {
		return "", nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ready {
		return r.file, nil
	}
	mcpURL := ""
	if r.mcpURL != nil {
		mcpURL = r.mcpURL()
	}
	if mcpURL == "" {
		return "", errors.New("this pod has no K3s MCP sidecar to read the role from")
	}
	text, err := readRole(ctx, r.client, mcpURL)
	if err != nil {
		return "", err
	}
	tmp := r.file + ".tmp"
	if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return "", fmt.Errorf("write the role: %w", err)
	}
	if err := os.Rename(tmp, r.file); err != nil {
		return "", fmt.Errorf("write the role: %w", err)
	}
	r.ready = true
	return r.file, nil
}

// readRole calls role_get on the sidecar, which adds the K3s MCP bearer and
// this session's id; the K3s MCP answers with the role bound to that id.
func readRole(ctx context.Context, client *http.Client, mcpURL string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": roleGetTool, "arguments": map[string]any{}},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, mcpURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("the K3s MCP is not reachable through the sidecar")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxRoleResponse+1))
	if err != nil {
		return "", errors.New("the K3s MCP response could not be read")
	}
	if len(raw) > maxRoleResponse {
		return "", errors.New("the K3s MCP response is too large")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the K3s MCP returned status %d", resp.StatusCode)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = lastSSEData(raw)
	}
	return parseRole(raw)
}

func parseRole(raw []byte) (string, error) {
	var resp struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			Structured struct {
				Content string `json:"content"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", errors.New("the K3s MCP response is not JSON-RPC")
	}
	if resp.Error != nil {
		return "", fmt.Errorf("the K3s MCP refused role_get: %s", resp.Error.Message)
	}
	if resp.Result.IsError {
		var texts []string
		for _, c := range resp.Result.Content {
			texts = append(texts, c.Text)
		}
		return "", fmt.Errorf("role_get: %s", strings.Join(texts, " "))
	}
	if strings.TrimSpace(resp.Result.Structured.Content) == "" {
		return "", errors.New("role_get answered without the role's content")
	}
	return resp.Result.Structured.Content, nil
}

// withRoleFile puts the role flag in front of the argv's option delimiter, so
// a prompt can never stand where the flag is read.
func withRoleFile(argv []string, file string) []string {
	cut := len(argv)
	for i := len(argv) - 1; i >= 0; i-- {
		if argv[i] == "--" {
			cut = i
			break
		}
	}
	out := make([]string, 0, len(argv)+2)
	out = append(out, argv[:cut]...)
	out = append(out, roleFileFlag, file)
	return append(out, argv[cut:]...)
}
