package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const testInstallToken = "ghs_TESTtokenTESTtokenTESTtoken0123"

// fakeK3sGitHubMCP answers github_app_installation_token the way the K3s MCP
// does, and records the arguments it was sent.
func fakeK3sGitHubMCP(t *testing.T, sse bool, reply func(args json.RawMessage) any) (*httptest.Server, *[]json.RawMessage) {
	t.Helper()
	var calls []json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
			Params struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode: %v", err)
		}
		if req.Method != "tools/call" || req.Params.Name != githubTokenTool {
			t.Errorf("call = %s %s", req.Method, req.Params.Name)
		}
		calls = append(calls, req.Params.Arguments)
		encoded, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "result": reply(req.Params.Arguments)})
		if sse {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "event: message\ndata: "+string(encoded)+"\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(encoded)
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func tokenResult(json.RawMessage) any {
	return map[string]any{"content": []map[string]any{{
		"type": "resource",
		"resource": map[string]any{"uri": "token://github", "text": "# Expires at: 2026-12-09T14:00:00Z\n" +
			"# Repository selection: selected\n# Permissions: contents=write, metadata=read\nGITHUB_TOKEN=" + testInstallToken + "\n"},
	}}}
}

func newTestGitHubServer(t *testing.T, url, home string) (githubCredentialsServer, *[][]string) {
	t.Helper()
	var gitCalls [][]string
	return githubCredentialsServer{
		k3sMCPURL: url,
		home:      home,
		client:    http.DefaultClient,
		git: func(_ context.Context, h string, args ...string) error {
			if h != home {
				t.Errorf("git ran with HOME %q, want %q", h, home)
			}
			gitCalls = append(gitCalls, args)
			return nil
		},
	}, &gitCalls
}

func callGitHubTool(t *testing.T, s githubCredentialsServer, args string) (string, bool) {
	t.Helper()
	line := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"` + githubCredentialsToolName + `","arguments":` + args + `}}`
	resp, ok := s.handle([]byte(line))
	if !ok || resp.Error != nil {
		t.Fatalf("response = %+v, %v", resp, ok)
	}
	result := resp.Result.(map[string]any)
	text := result["content"].([]map[string]any)[0]["text"].(string)
	return text, result["isError"].(bool)
}

// AC-E9/AC-M5: the token reaches git's and gh's files, the arguments reach the
// K3s MCP unchanged, and the tool result names the files but not the token.
func TestGitHubCredentialsInstallWritesFilesNotResult(t *testing.T) {
	for _, sse := range []bool{false, true} {
		home := t.TempDir()
		upstream, calls := fakeK3sGitHubMCP(t, sse, tokenResult)
		server, gitCalls := newTestGitHubServer(t, upstream.URL+"/mcp", home)

		args := `{"repositories":["session-platform"],"permissions":{"contents":"write","pull_requests":"write"}}`
		text, isError := callGitHubTool(t, server, args)
		if isError {
			t.Fatalf("sse=%v: tool error: %s", sse, text)
		}
		if strings.Contains(text, testInstallToken) || strings.Contains(text, "ghs_") {
			t.Fatalf("tool result carries the token: %s", text)
		}
		var result githubCredentialsResult
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			t.Fatal(err)
		}
		if result.ExpiresAt != "2026-12-09T14:00:00Z" || result.Permissions != "contents=write, metadata=read" ||
			result.RepositorySelection != "selected" {
			t.Errorf("metadata = %+v", result)
		}
		if len(*calls) != 1 || !jsonEqual(t, (*calls)[0], args) {
			t.Errorf("K3s MCP arguments = %s, want %s unchanged", *calls, args)
		}

		creds, err := os.ReadFile(filepath.Join(home, ".git-credentials"))
		if err != nil {
			t.Fatal(err)
		}
		if string(creds) != "https://x-access-token:"+testInstallToken+"@github.com\n" {
			t.Errorf(".git-credentials = %q", creds)
		}
		hosts, err := os.ReadFile(filepath.Join(home, ".config", "gh", "hosts.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(hosts), "    oauth_token: "+testInstallToken+"\n") ||
			!strings.Contains(string(hosts), "    user: x-access-token\n") {
			t.Errorf("hosts.yml = %q", hosts)
		}
		if config, err := os.ReadFile(filepath.Join(home, ".config", "gh", "config.yml")); err != nil || string(config) != "version: \"1\"\n" {
			t.Errorf("config.yml = %q, %v", config, err)
		}
		for _, name := range []string{".git-credentials", ".config/gh/hosts.yml"} {
			info, err := os.Stat(filepath.Join(home, name))
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("%s mode = %v, %v", name, info.Mode(), err)
			}
		}
		want := [][]string{{"config", "--file", filepath.Join(home, ".gitconfig"), "--replace-all",
			"credential.https://github.com.helper", "store"}}
		if !reflect.DeepEqual(*gitCalls, want) {
			t.Errorf("git calls = %v, want %v", *gitCalls, want)
		}
	}
}

func jsonEqual(t *testing.T, a json.RawMessage, b string) bool {
	t.Helper()
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// A repeat keeps other hosts' entries and leaves one github.com entry.
func TestGitHubCredentialsMergeKeepsOtherHosts(t *testing.T) {
	creds := mergeGitCredentials([]byte("https://u:p@gitlab.com\nhttps://x-access-token:ghs_old@github.com\n\n"), "ghs_new")
	if string(creds) != "https://u:p@gitlab.com\nhttps://x-access-token:ghs_new@github.com\n" {
		t.Errorf("credentials = %q", creds)
	}
	existing := "github.com:\n    oauth_token: ghs_old\n    user: x-access-token\nghe.example.com:\n    oauth_token: other\n    user: me\n"
	hosts := string(mergeGHHosts([]byte(existing), "ghs_new"))
	if strings.Contains(hosts, "ghs_old") {
		t.Errorf("old token survived: %q", hosts)
	}
	if !strings.Contains(hosts, "ghe.example.com:\n    oauth_token: other\n    user: me\n") {
		t.Errorf("other host lost: %q", hosts)
	}
	if strings.Count(hosts, "github.com:") != 1 {
		t.Errorf("github.com blocks: %q", hosts)
	}
}

// gh's own settings survive; a version already there is not touched.
func TestMarkGHConfigMigrated(t *testing.T) {
	got, changed := markGHConfigMigrated([]byte("git_protocol: ssh\neditor: vim"))
	if !changed || string(got) != "git_protocol: ssh\neditor: vim\nversion: \"1\"\n" {
		t.Errorf("got %q, %v", got, changed)
	}
	if _, changed := markGHConfigMigrated([]byte("version: \"1\"\n")); changed {
		t.Error("an existing version was rewritten")
	}
}

// A refusal comes back as a tool error, scrubbed of anything token-shaped, and
// nothing is written.
func TestGitHubCredentialsUpstreamErrorWritesNothing(t *testing.T) {
	home := t.TempDir()
	upstream, _ := fakeK3sGitHubMCP(t, false, func(json.RawMessage) any {
		return map[string]any{"isError": true, "content": []map[string]any{{"type": "text",
			"text": "installation not found (last token " + testInstallToken + ")"}}}
	})
	server, gitCalls := newTestGitHubServer(t, upstream.URL+"/mcp", home)
	text, isError := callGitHubTool(t, server, `{"repositories":["nope"]}`)
	if !isError || !strings.Contains(text, "installation not found") || strings.Contains(text, testInstallToken) {
		t.Fatalf("result = %q, isError %v", text, isError)
	}
	if _, err := os.Stat(filepath.Join(home, ".git-credentials")); !os.IsNotExist(err) {
		t.Errorf(".git-credentials written on failure: %v", err)
	}
	if len(*gitCalls) != 0 {
		t.Errorf("git configured on failure: %v", *gitCalls)
	}
}

func TestGitHubCredentialsRejectsOddTokens(t *testing.T) {
	for _, text := range []string{"# Expires at: x\n", "GITHUB_TOKEN=ghs_a@b\n", "GITHUB_TOKEN=ghs_a b\n"} {
		body, _ := json.Marshal(map[string]any{"result": map[string]any{"content": []map[string]any{
			{"type": "resource", "resource": map[string]any{"text": text}}}}})
		if _, err := parseIssuedGitHubToken(body); err == nil {
			t.Errorf("%q accepted", text)
		}
	}
}

func TestGitHubCredentialsListAndArgs(t *testing.T) {
	server, _ := newTestGitHubServer(t, "http://127.0.0.1:8093/mcp", t.TempDir())
	resp, _ := server.handle([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	tools := resp.Result.(map[string]any)["tools"].([]map[string]any)
	if len(tools) != 1 || tools[0]["name"] != githubCredentialsToolName {
		t.Fatalf("tools = %v", tools)
	}
	resp, _ = server.handle([]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"other","arguments":{}}}`))
	if resp.Error == nil || resp.Error.Code != jsonRPCInvalidParams {
		t.Errorf("unknown tool = %+v", resp)
	}
	text, isError := callGitHubTool(t, server, `[]`)
	if !isError || !strings.Contains(text, "JSON object") {
		t.Errorf("array arguments = %q, %v", text, isError)
	}

	var stderr bytes.Buffer
	for _, args := range [][]string{
		{},
		{"--k3s-mcp-url", "http://10.0.0.5:8093/mcp"},
		{"--k3s-mcp-url", "https://127.0.0.1:8093/mcp"},
		{"--k3s-mcp-url", "http://127.0.0.1:9999/mcp"},
		{"--k3s-mcp-url", "http://127.0.0.1:8093/mcp", "--home", "rel"},
		{"--k3s-mcp-url"},
		{"--bogus", "x"},
	} {
		if code := runGitHubCredentialsMCP(args, strings.NewReader(""), io.Discard, &stderr); code != 2 {
			t.Errorf("%v exit = %d, want 2", args, code)
		}
	}
	code := runGitHubCredentialsMCP([]string{"--k3s-mcp-url", "http://127.0.0.1:8093/mcp", "--home", t.TempDir()},
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`+"\n"), io.Discard, &stderr)
	if code != 0 {
		t.Errorf("serve exit = %d: %s", code, stderr.String())
	}
}

// The real git writes the scoped helper into the given HOME's .gitconfig, and
// a repeat leaves one entry.
func TestRunGitConfigScopedHelper(t *testing.T) {
	home := t.TempDir()
	for range 2 {
		if _, err := installGitHubToken(context.Background(), home, "ghs_abcdefghijklmnopqrstuvwxyz", runGitConfig); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(home, ".gitconfig"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "helper = store") != 1 || !strings.Contains(string(data), `[credential "https://github.com"]`) {
		t.Errorf(".gitconfig = %q", data)
	}
}

// AC-E9: the runner gets the agent binary only next to the K3s MCP.
func TestClaudeRunnerArgvGitHubCredentials(t *testing.T) {
	got := strings.Join(claudeRunnerArgv("/runner", platformDefaultModel, "", "http://127.0.0.1:8093/mcp", "/agent", "", "", "p", false), " ")
	if !strings.Contains(got, "--k3s-mcp-url http://127.0.0.1:8093/mcp --github-credentials-agent /agent --") {
		t.Errorf("argv = %s", got)
	}
	got = strings.Join(claudeRunnerArgv("/runner", platformDefaultModel, "", "", "/agent", "", "", "p", false), " ")
	if strings.Contains(got, "--github-credentials-agent") {
		t.Errorf("argv without K3s MCP = %s", got)
	}
}

// AC-M5: codex-task registers the server with this HOME; codex-manager, and a
// pod whose sidecar holds no token, do not.
func TestRenderCodexConfigGitHubCredentials(t *testing.T) {
	base := codexConfig{k3sMCPURL: "http://127.0.0.1:8093/mcp", agentBinary: "/agent", home: "/session/state/home", skillsDir: "/s"}
	task := base
	task.task = true
	doc := tomlCheck(t, string(renderCodexConfig(task)))
	if doc["mcp_servers.github.command"] != "/agent" ||
		!reflect.DeepEqual(doc["mcp_servers.github.args"], []string{"github-credentials-mcp", "--k3s-mcp-url",
			"http://127.0.0.1:8093/mcp", "--home", "/session/state/home"}) ||
		doc["mcp_servers.github.default_tools_approval_mode"] != "approve" {
		t.Errorf("github server = %v %v", doc["mcp_servers.github.command"], doc["mcp_servers.github.args"])
	}
	noSidecar := task
	noSidecar.k3sMCPURL = ""
	for name, cfg := range map[string]codexConfig{"manager": base, "no sidecar": noSidecar} {
		for key := range tomlCheck(t, string(renderCodexConfig(cfg))) {
			if strings.HasPrefix(key, "mcp_servers.github.") {
				t.Errorf("%s registers %s", name, key)
			}
		}
	}
}

func githubRoute(t *testing.T, cli agentCLI, body string) (*claudeWorkload, int, string) {
	t.Helper()
	c, _ := newClaudeTestServer(t, &fakeClaudeRunner{}, platformDefaultModel, false, nil)
	c.cli = cli
	handler := routes(testLogger(), &agent{claude: c})
	req := httptest.NewRequest(http.MethodPost, githubCredentialsPath, strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return c, rec.Code, rec.Body.String()
}

// AC-E10: the agent route issues through this pod's sidecar, writes this pod's
// HOME, and answers with the metadata alone.
func TestGitHubCredentialsRouteInstallsInThisPod(t *testing.T) {
	upstream, calls := fakeK3sGitHubMCP(t, false, tokenResult)
	cli := claudeCLI{platform: &claudePlatform{k3sMCPURL: upstream.URL + "/mcp"}}
	c, code, body := githubRoute(t, cli, `{"repositories":["session-platform"],"permissions":{"contents":"write"}}`)
	if code != http.StatusOK || strings.Contains(body, testInstallToken) {
		t.Fatalf("route = %d %s", code, body)
	}
	var result githubCredentialsResult
	if err := json.Unmarshal([]byte(body), &result); err != nil || result.ExpiresAt == "" || len(result.Files) == 0 {
		t.Fatalf("result = %s (%v)", body, err)
	}
	if len(*calls) != 1 || !jsonEqual(t, (*calls)[0], `{"repositories":["session-platform"],"permissions":{"contents":"write"}}`) {
		t.Errorf("K3s MCP arguments = %s", *calls)
	}
	creds, err := os.ReadFile(filepath.Join(c.homeDir, ".git-credentials"))
	if err != nil || !strings.Contains(string(creds), testInstallToken) {
		t.Errorf(".git-credentials = %q, %v", creds, err)
	}
}

func TestGitHubCredentialsRouteRefusals(t *testing.T) {
	failing, _ := fakeK3sGitHubMCP(t, false, func(json.RawMessage) any {
		return map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": "no installation " + testInstallToken}}}
	})
	unconfigured := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "k3s mcp proxy has no token configured", http.StatusServiceUnavailable)
	}))
	t.Cleanup(unconfigured.Close)
	for name, tc := range map[string]struct {
		cli  agentCLI
		body string
		want int
	}{
		"codex-manager":       {codexCLI{k3sProxyURL: "http://127.0.0.1:8093"}, `{}`, http.StatusNotFound},
		"no sidecar token":    {claudeCLI{}, `{}`, http.StatusServiceUnavailable},
		"sidecar says no":     {claudeCLI{platform: &claudePlatform{k3sMCPURL: unconfigured.URL + "/mcp"}}, `{}`, http.StatusServiceUnavailable},
		"not an object":       {claudeCLI{platform: &claudePlatform{k3sMCPURL: failing.URL + "/mcp"}}, `[1]`, http.StatusBadRequest},
		"K3s MCP refuses":     {claudeCLI{platform: &claudePlatform{k3sMCPURL: failing.URL + "/mcp"}}, `{}`, http.StatusBadGateway},
		"codex-task no proxy": {codexCLI{task: true}, `{}`, http.StatusServiceUnavailable},
	} {
		c, code, body := githubRoute(t, tc.cli, tc.body)
		if code != tc.want || strings.Contains(body, testInstallToken) {
			t.Errorf("%s: %d %q, want %d", name, code, body, tc.want)
		}
		if _, err := os.Stat(filepath.Join(c.homeDir, ".git-credentials")); !os.IsNotExist(err) {
			t.Errorf("%s: credentials written", name)
		}
	}
}
