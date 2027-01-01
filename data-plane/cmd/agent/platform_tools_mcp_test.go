package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// platformUpstream records what the sidecar sent and answers by "METHOD path".
type platformUpstream struct {
	*httptest.Server
	replies map[string]string
	status  map[string]int
	seen    []string
	bodies  []string
	tokens  []string
}

func newPlatformUpstream(t *testing.T) *platformUpstream {
	t.Helper()
	up := &platformUpstream{replies: map[string]string{}, status: map[string]int{}}
	up.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		body, _ := io.ReadAll(r.Body)
		up.seen = append(up.seen, key)
		up.bodies = append(up.bodies, string(body))
		up.tokens = append(up.tokens, r.Header.Get("Authorization"))
		reply, ok := up.replies[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":"no such thing"}`)
			return
		}
		if code := up.status[key]; code != 0 {
			w.WriteHeader(code)
		}
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(up.Close)
	return up
}

type platformFixture struct {
	sessions, pocketAide *platformUpstream
	sessionsToken        string
	handler              http.Handler
}

func newPlatformFixture(t *testing.T) *platformFixture {
	t.Helper()
	dir := t.TempDir()
	f := &platformFixture{sessions: newPlatformUpstream(t), pocketAide: newPlatformUpstream(t),
		sessionsToken: filepath.Join(dir, "sessions")}
	pocketAideToken := filepath.Join(dir, "pocket-aide")
	for path, token := range map[string]string{f.sessionsToken: "sess-token\n", pocketAideToken: "aide-token\n"} {
		if err := os.WriteFile(path, []byte(token), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{
		sessionAPIURLEnv: f.sessions.URL + "/", sessionAPITokenFileEnv: f.sessionsToken,
		pocketAideURLEnv: f.pocketAide.URL, pocketAideTokenFileEnv: pocketAideToken,
	}
	tools, err := platformToolsFromEnv(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	f.handler = withPlatformTools(http.NotFoundHandler(), tools)
	return f
}

func platformRPC(t *testing.T, h http.Handler, method, params string) jsonRPCResponse {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, platformToolsMCPPath,
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`)))
	var resp jsonRPCResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%s: %v: %s", method, err, rec.Body)
	}
	return resp
}

// call returns the tool result's text and whether it is an error result; a
// JSON-RPC error comes back as "rpc: <message>".
func (f *platformFixture) call(t *testing.T, tool, args string) (string, bool) {
	t.Helper()
	resp := platformRPC(t, f.handler, "tools/call", `{"name":"`+tool+`","arguments":`+args+`}`)
	if resp.Error != nil {
		return "rpc: " + resp.Error.Message, true
	}
	raw, _ := json.Marshal(resp.Result)
	var result struct {
		Content []struct{ Text string }
		IsError bool
	}
	if err := json.Unmarshal(raw, &result); err != nil || len(result.Content) != 1 {
		t.Fatalf("result = %s, %v", raw, err)
	}
	return result.Content[0].Text, result.IsError
}

func platformToolNames(t *testing.T, h http.Handler) []string {
	t.Helper()
	raw, _ := json.Marshal(platformRPC(t, h, "tools/list", `{}`).Result)
	var list struct{ Tools []struct{ Name string } }
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestPlatformToolsListFollowsConfiguration(t *testing.T) {
	sessionTools := []string{toolApprovalsTool, toolApprovalDecideTool, githubInstallTool}
	aideTools := []string{chatPresenceTool, chatDiagnosticsTool}
	for _, tc := range []struct {
		env  map[string]string
		want []string
	}{
		{map[string]string{sessionAPIURLEnv: "http://cp", sessionAPITokenFileEnv: "/t"}, sessionTools},
		{map[string]string{pocketAideURLEnv: "http://pa", pocketAideTokenFileEnv: "/t"}, aideTools},
		{map[string]string{sessionAPIURLEnv: "http://cp", sessionAPITokenFileEnv: "/t", pocketAideURLEnv: "http://pa", pocketAideTokenFileEnv: "/t"},
			slices.Concat(sessionTools, aideTools)},
	} {
		tools, err := platformToolsFromEnv(func(k string) string { return tc.env[k] })
		if err != nil {
			t.Fatal(err)
		}
		h := withPlatformTools(http.NotFoundHandler(), tools)
		if got := platformToolNames(t, h); !slices.Equal(got, tc.want) {
			t.Errorf("tools for %v = %v, want %v", tc.env, got, tc.want)
		}
		if len(tc.want) == len(aideTools) {
			if resp := platformRPC(t, h, "tools/call", `{"name":"`+toolApprovalsTool+`","arguments":{"id":"s1"}}`); resp.Error == nil {
				t.Error("an unlisted tool can still be called")
			}
		}
	}
	if tools, err := platformToolsFromEnv(func(string) string { return "" }); tools != nil || err != nil {
		t.Errorf("unconfigured = %v, %v, want none", tools, err)
	}
}

// A request without a token is the operator's to the control plane, so an
// address without a token file must not start.
func TestPlatformToolsRefuseTokenlessUpstream(t *testing.T) {
	for _, env := range []map[string]string{
		{sessionAPIURLEnv: "http://cp"},
		{pocketAideURLEnv: "http://pa"},
		{sessionAPIURLEnv: "control-plane", sessionAPITokenFileEnv: "/t"},
	} {
		if _, err := platformToolsFromEnv(func(k string) string { return env[k] }); err == nil {
			t.Errorf("%v accepted", env)
		}
	}

	f := newPlatformFixture(t)
	for _, broken := range []func() error{
		func() error { return os.WriteFile(f.sessionsToken, []byte("\n"), 0o600) },
		func() error { return os.Remove(f.sessionsToken) },
	} {
		if err := broken(); err != nil {
			t.Fatal(err)
		}
		if text, isErr := f.call(t, toolApprovalsTool, `{"id":"s1"}`); !isErr || !strings.Contains(text, "token") {
			t.Errorf("result = %q, %v", text, isErr)
		}
	}
	if len(f.sessions.seen) != 0 {
		t.Errorf("requests left without a token: %v", f.sessions.seen)
	}
}

func TestPlatformToolApprovalsRoundTrip(t *testing.T) {
	f := newPlatformFixture(t)
	f.sessions.replies["GET /api/v1/sessions/s1/tool-approvals"] = `{"epoch":"e1","approvals":[{"id":"ap_1","tool":"Bash","input":{"command":"ls"},"argsHash":"h1","toolUseId":"tu","epoch":"e1","askedAt":"a","expiresAt":"b"}]}`
	f.sessions.replies["GET /api/v1/sessions/s2/tool-approvals"] = `{"epoch":"e2","approvals":null}`
	f.sessions.replies["POST /api/v1/sessions/s1/tool-approvals/ap_1/decide"] = `{"status":"denied"}`

	text, isErr := f.call(t, toolApprovalsTool, `{"id":"s1"}`)
	if isErr || !strings.Contains(text, `"input":{"command":"ls"}`) || !strings.Contains(text, `"argsHash":"h1"`) || !strings.Contains(text, `"epoch":"e1"`) {
		t.Fatalf("list = %q, %v", text, isErr)
	}
	if text, _ := f.call(t, toolApprovalsTool, `{"id":"s2"}`); !strings.Contains(text, `"approvals":[]`) {
		t.Errorf("empty list = %q", text)
	}
	text, isErr = f.call(t, toolApprovalDecideTool, `{"id":"s1","approvalId":"ap_1","decision":"deny","argsHash":"h1","epoch":"e1","note":"out of scope"}`)
	if isErr || text != `{"decision":"deny","id":"ap_1"}` {
		t.Fatalf("decide = %q, %v", text, isErr)
	}
	if got := f.sessions.bodies[2]; got != `{"decision":"deny","argsHash":"h1","epoch":"e1","reason":"out of scope"}` {
		t.Errorf("decision body = %s", got)
	}
	for _, token := range f.sessions.tokens {
		if token != "Bearer sess-token" {
			t.Errorf("authorization = %q", token)
		}
	}
}

func TestPlatformToolsRejectBadArgumentsBeforeSending(t *testing.T) {
	f := newPlatformFixture(t)
	for _, tc := range [][2]string{
		{toolApprovalsTool, `{}`},
		{toolApprovalsTool, `{"id":"../s1"}`},
		{toolApprovalsTool, `{"id":"s1","extra":1}`},
		{toolApprovalDecideTool, `{"id":"s1","approvalId":"ap_1","decision":"allow","argsHash":"h","epoch":"e"}`},
		{toolApprovalDecideTool, `{"id":"s1","approvalId":"ap_1","decision":"approve","epoch":"e"}`},
		{toolApprovalDecideTool, `{"id":"s1","approvalId":"ap_1","decision":"approve","argsHash":"h"}`},
		{toolApprovalDecideTool, `{"id":"s1","decision":"approve","argsHash":"h","epoch":"e"}`},
		{githubInstallTool, `{"id":"s1","repositories":"one"}`},
		{githubInstallTool, `{"id":"s1","permissions":{"contents":1}}`},
		{chatPresenceTool, `{"user":"someone"}`},
		{chatDiagnosticsTool, `{"user":"someone"}`},
	} {
		if text, _ := f.call(t, tc[0], tc[1]); !strings.HasPrefix(text, "rpc: ") {
			t.Errorf("%s %s = %q, want an argument error", tc[0], tc[1], text)
		}
	}
	if n := len(f.sessions.seen) + len(f.pocketAide.seen); n != 0 {
		t.Errorf("%d requests left for refused arguments", n)
	}
}

func TestPlatformGitHubInstall(t *testing.T) {
	f := newPlatformFixture(t)
	f.sessions.replies["GET /api/v1/sessions/s1"] = `{"id":"s1","state":"idle"}`
	f.sessions.replies["POST /api/v1/sessions/s1/github-credentials"] = `{"session":{"id":"s1","state":"active"},"path":"active","expiresAt":"2027-01-01T00:00:00Z","repositorySelection":"selected","permissions":"contents=write","files":["~/.git-credentials"],"token":"ghs_leak"}`
	f.sessions.replies["GET /api/v1/sessions/frozen"] = `{"id":"frozen","state":"snapshot"}`

	text, isErr := f.call(t, githubInstallTool, `{"id":"s1","repositories":["drop"],"permissions":{"contents":"write"}}`)
	if isErr || !strings.Contains(text, `"expiresAt":"2027-01-01T00:00:00Z"`) || strings.Contains(text, "ghs_leak") {
		t.Fatalf("install = %q, %v", text, isErr)
	}
	if got := f.sessions.bodies[1]; got != `{"repositories":["drop"],"permissions":{"contents":"write"}}` {
		t.Errorf("install body = %s", got)
	}
	if text, isErr := f.call(t, githubInstallTool, `{"id":"frozen"}`); !isErr || !strings.Contains(text, "archived") {
		t.Errorf("snapshot install = %q, %v", text, isErr)
	}
	if last := f.sessions.seen[len(f.sessions.seen)-1]; last != "GET /api/v1/sessions/frozen" {
		t.Errorf("last request = %s: an archived session was sent an install", last)
	}
}

func TestPlatformToolsDistinguishRefusals(t *testing.T) {
	f := newPlatformFixture(t)
	path := "GET /api/v1/sessions/s1/tool-approvals"
	f.sessions.replies[path] = `{"error":"because"}`
	for status, want := range map[int]string{
		400: "invalid argument", 422: "invalid argument", 403: "service account was refused",
		404: "not found", 409: "conflict", 502: "HTTP 502", 503: "HTTP 503", 302: "HTTP 302",
	} {
		f.sessions.status[path] = status
		text, isErr := f.call(t, toolApprovalsTool, `{"id":"s1"}`)
		if !isErr || !strings.Contains(text, want) || !strings.Contains(text, "because") || strings.Contains(text, "sess-token") {
			t.Errorf("HTTP %d = %q, %v, want %q", status, text, isErr, want)
		}
	}
}

func TestPlatformPocketAideReads(t *testing.T) {
	f := newPlatformFixture(t)
	presence, diagnostics := "GET /api/external/chat-presence", "GET /api/external/chat-diagnostics"
	f.pocketAide.replies[presence] = `{"present":false,"last_seen_at":null,"ttl_seconds":45}`
	if text, isErr := f.call(t, chatPresenceTool, `{}`); isErr || text != `{"present":false,"last_seen_at":null,"ttl_seconds":45}` {
		t.Errorf("unknown presence = %q, %v", text, isErr)
	}
	f.pocketAide.replies[presence] = `{"present":true,"last_seen_at":1800000000,"ttl_seconds":45}`
	if text, _ := f.call(t, chatPresenceTool, `{}`); !strings.Contains(text, `"last_seen_at":1800000000`) {
		t.Errorf("presence = %q", text)
	}
	f.pocketAide.replies[diagnostics] = `{"events":[{"at":1,"kind":"pointer_down","surface":"list","ok":false,"message":"secret text"}],"count":1,"dropped":2,"capacity":400,"retention_seconds":7200}`
	text, isErr := f.call(t, chatDiagnosticsTool, `{}`)
	if isErr || !strings.Contains(text, `"ok":false`) || !strings.Contains(text, `"dropped":2`) || strings.Contains(text, "secret text") {
		t.Errorf("diagnostics = %q, %v", text, isErr)
	}
	f.pocketAide.status[presence] = http.StatusUnauthorized
	if text, isErr := f.call(t, chatPresenceTool, `{}`); !isErr || strings.Contains(text, "present\":") {
		t.Errorf("refused presence = %q, %v", text, isErr)
	}
	for _, token := range f.pocketAide.tokens {
		if token != "Bearer aide-token" {
			t.Errorf("authorization = %q", token)
		}
	}
	if len(f.sessions.seen) != 0 {
		t.Errorf("a PocketAide read reached the control plane: %v", f.sessions.seen)
	}
}

func TestPlatformToolsRegistration(t *testing.T) {
	const url = "http://127.0.0.1:8093/platform-tools/mcp"
	doc := string(renderCodexConfig(codexConfig{agentBinary: "/agent", skillsDir: "/s", platformToolsURL: url}))
	if !strings.Contains(doc, "[mcp_servers.platform]\nurl = \""+url+"\"") {
		t.Errorf("config lacks the platform server:\n%s", doc)
	}
	if doc := string(renderCodexConfig(codexConfig{agentBinary: "/agent", skillsDir: "/s"})); strings.Contains(doc, "mcp_servers.platform") {
		t.Errorf("config registers a platform server it was not given:\n%s", doc)
	}
	for raw, ok := range map[string]bool{"": true, url: true, "http://10.0.0.1:8093/platform-tools/mcp": false, "http://127.0.0.1:8093/mcp": false} {
		if _, err := platformToolsMCPURLFromEnv(func(string) string { return raw }); (err == nil) != ok {
			t.Errorf("%q: %v", raw, err)
		}
	}
	rec := httptest.NewRecorder()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	withPlatformTools(next, &platformTools{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if rec.Code != http.StatusTeapot {
		t.Errorf("/mcp = %d, want the handler behind", rec.Code)
	}
}
