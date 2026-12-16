package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// The agent side of AC-E10: another session — a codex-manager chat, through
// the K3s MCP's session tool and the control plane — asks this pod to install
// a GitHub token for its git and gh. The token is issued by this pod's own K3s
// MCP sidecar and written into this pod's HOME, exactly as the in-session tool
// does (AC-E9); the caller gets the same metadata and never the token.
const (
	githubCredentialsPath     = "/github-credentials"
	maxGitHubCredentialsInput = 64 << 10
)

// githubCredentialsSource is a CLI whose sessions take an installed GitHub
// token: the ones that have a shell to run git and gh in. supported false is a
// workload that never does (codex-manager, minimax-code); an empty url is one
// that does but whose sidecar holds no K3s MCP token.
type githubCredentialsSource interface {
	githubCredentialsMCPURL() (url string, supported bool)
}

func (c claudeCLI) githubCredentialsMCPURL() (string, bool) { return c.platform.mcpURL(), true }

func (c codexCLI) githubCredentialsMCPURL() (string, bool) {
	if !c.task {
		return "", false
	}
	if c.k3sProxyURL == "" {
		return "", true
	}
	url, err := k3sProxyMCPURL(c.k3sProxyURL)
	if err != nil {
		return "", true
	}
	return url, true
}

func registerGitHubCredentialsRoute(mux *http.ServeMux, c *claudeWorkload) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := &http.Client{Timeout: githubCredentialsCallTimeout, Transport: transport}
	mux.HandleFunc("POST "+githubCredentialsPath, func(w http.ResponseWriter, r *http.Request) {
		if !c.isReady() {
			http.Error(w, "workload is awaiting restore", http.StatusServiceUnavailable)
			return
		}
		source, ok := c.cli.(githubCredentialsSource)
		var url string
		if ok {
			url, ok = source.githubCredentialsMCPURL()
		}
		if !ok {
			http.Error(w, "this workload type does not take GitHub credentials", http.StatusNotFound)
			return
		}
		if url == "" {
			http.Error(w, errGitHubCredentialsUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxGitHubCredentialsInput+1))
		if err != nil || len(body) > maxGitHubCredentialsInput {
			http.Error(w, "request body is unreadable or too large", http.StatusRequestEntityTooLarge)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), githubCredentialsCallTimeout)
		defer cancel()
		result, err := installGitHubCredentials(ctx, client, url, c.homeDir, body, runGitConfig)
		if err != nil {
			message := redactGitHubTokens(c.redactString(err.Error()))
			http.Error(w, message, githubCredentialsStatus(err))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}

func githubCredentialsStatus(err error) int {
	switch {
	case errors.Is(err, errGitHubCredentialsArgs):
		return http.StatusBadRequest
	case errors.Is(err, errGitHubCredentialsUnavailable):
		return http.StatusServiceUnavailable
	case errors.Is(err, errGitHubCredentialsIssue):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}
