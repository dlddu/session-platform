package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The lane addresses used throughout. The incarnation is this run of the lane,
// so it has to satisfy workID like a real one does.
const (
	k3sMonitorAddress = "/mcp/lane/monitor/run1"
	k3sParentAddress  = "/mcp/lane/parent/run1"
)

// k3sToolListAnswer is an upstream tools/list carrying one tool of each class:
// three that always need a person's approval, the two whose gate depends on
// the kind, and two that never do. Each schema differs so the filter can be
// shown to carry the survivors' bytes rather than re-rendering them.
const k3sToolListAnswer = `{"jsonrpc":"2.0","id":2,"result":{"tools":[` +
	`{"name":"resource_list","description":"list","inputSchema":{"type":"object","properties":{"kind":{"type":"string"}}}},` +
	`{"name":"resource_get","description":"get","inputSchema":{"type":"object","properties":{"subresource":{"enum":["log","scale","status"]}}}},` +
	`{"name":"resource_watch","description":"watch","inputSchema":{"type":"object","properties":{"watchSeconds":{"type":"integer"}}}},` +
	`{"name":"resource_create","description":"create","inputSchema":{"type":"object","properties":{"reason":{"type":"string"}}}},` +
	`{"name":"resource_exec","description":"exec","inputSchema":{"type":"object","properties":{"command":{"type":"array"}}}},` +
	`{"name":"resource_proxy","description":"proxy","inputSchema":{"type":"object","properties":{"method":{"type":"string"}}}},` +
	`{"name":"api_resources","description":"kinds","inputSchema":{"type":"object","properties":{}}}` +
	`]}}`

// resourceGetEntry is that answer's resource_get object, byte for byte. A
// survivor has to come back exactly like this: the proxy re-rendering an input
// schema is how a tool stops matching what the server actually accepts.
const resourceGetEntry = `{"name":"resource_get","description":"get","inputSchema":{"type":"object","properties":{"subresource":{"enum":["log","scale","status"]}}}}`

type k3sLaneUpstream struct {
	paths  []string
	bodies []string
}

// newLaneTestProxy builds the real proxy in front of a fake K3s MCP. policy is
// the deployment's tool policy: allow-all is what every codex and claude-code
// sidecar is actually given (AC-J6), so it is the honest default here.
func newLaneTestProxy(t *testing.T, paired bool, policy string, respond http.HandlerFunc) (http.Handler, *k3sLaneUpstream) {
	t.Helper()
	seen := &k3sLaneUpstream{}
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		seen.paths = append(seen.paths, r.URL.Path)
		seen.bodies = append(seen.bodies, string(data))
		if respond != nil {
			respond(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}`))
	}))
	t.Cleanup(upstream.Close)
	if paired {
		t.Setenv(managerMonitorLaneEnv, managerMonitorLaneOn)
	} else {
		t.Setenv(managerMonitorLaneEnv, "")
	}
	t.Setenv(k3sMCPToolPolicyEnv, policy)
	// The opt-in is read when the proxy is built, so it is set first.
	handler, err := newK3SMCPProxyWithTransport(upstream.URL+"/mcp", "k3s-token", "",
		slog.New(slog.NewTextHandler(io.Discard, nil)), upstream.Client().Transport)
	if err != nil {
		t.Fatalf("newK3SMCPProxyWithTransport: %v", err)
	}
	return handler, seen
}

func postK3SMCPAt(handler http.Handler, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func listedK3SToolNames(t *testing.T, body string) []string {
	t.Helper()
	var answer struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		t.Fatalf("tools/list answer is not JSON: %v (%s)", err, body)
	}
	names := make([]string, 0, len(answer.Result.Tools))
	for _, tool := range answer.Result.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func answerToolList(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(k3sToolListAnswer))
}

// What the monitor lane is offered: the always-approved tools are gone, and the
// two whose gate depends on the kind are still there — dropping those would
// take Pod status, logs and rollout watching with them.
func TestK3SMCPMonitorLaneListOmitsAlwaysApprovedTools(t *testing.T) {
	handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, answerToolList)
	recorder := postK3SMCPAt(handler, k3sMonitorAddress, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("tools/list = %d %q", recorder.Code, recorder.Body.String())
	}
	got := strings.Join(listedK3SToolNames(t, recorder.Body.String()), ",")
	if want := "resource_list,resource_get,resource_watch,api_resources"; got != want {
		t.Errorf("monitor lane tools = %q, want %q", got, want)
	}
	for _, gone := range k3sMCPMonitorDeniedTools {
		if strings.Contains(recorder.Body.String(), `"`+gone+`"`) {
			t.Errorf("monitor lane tools/list still names %s", gone)
		}
	}
	if !strings.Contains(recorder.Body.String(), resourceGetEntry) {
		t.Errorf("resource_get was re-rendered rather than carried through:\n%s", recorder.Body.String())
	}
}

// The parent lane and the plain address keep the surface they always had. The
// plain one is what claude-code, codex-task and an unpaired manager register,
// and they share this proxy container — so this is the regression that says
// narrowing the monitor narrowed nothing else.
func TestK3SMCPParentLaneAndPlainAddressKeepTheFullList(t *testing.T) {
	for _, path := range []string{k3sParentAddress, "/mcp"} {
		handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, answerToolList)
		recorder := postK3SMCPAt(handler, path, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s tools/list = %d %q", path, recorder.Code, recorder.Body.String())
		}
		if recorder.Body.String() != k3sToolListAnswer {
			t.Errorf("%s tools/list was rewritten:\ngot  %s\nwant %s", path, recorder.Body.String(), k3sToolListAnswer)
		}
	}
}

// A list is a hint and a guard is a guarantee: the call is refused even though
// the tool is no longer listed, for a client still holding an older list. The
// refusal is a tool result so the model reads it, and the call never reaches
// the upstream — the proxy holds the platform's bearer.
func TestK3SMCPMonitorLaneRefusesAlwaysApprovedCalls(t *testing.T) {
	for _, name := range k3sMCPMonitorDeniedTools {
		handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
		recorder := postK3SMCPAt(handler, k3sMonitorAddress,
			`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"`+name+`","arguments":{}}}`)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s = %d, want a tool result", name, recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), `"isError":true`) {
			t.Errorf("%s answer is not an error result: %s", name, recorder.Body.String())
		}
		if !strings.Contains(recorder.Body.String(), "unattended") {
			t.Errorf("%s refusal does not say why the monitor may not call it: %s", name, recorder.Body.String())
		}
		if len(seen.bodies) != 0 {
			t.Errorf("%s reached the upstream: %q", name, seen.bodies)
		}
	}
}

// 검증 AC: AC-N24
func TestK3SMCPMonitorLaneDoesNotDeleteSessionsDirectly(t *testing.T) {
	const list = `{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"session_list"},{"name":"session_delete"},{"name":"session_read"}]}}`
	const call = `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"session_delete","arguments":{"id":"s1"}}}`
	respond := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(list))
	}
	for path, want := range map[string]string{
		k3sMonitorAddress: "session_list,session_read",
		k3sParentAddress:  "session_list,session_delete,session_read",
		"/mcp":            "session_list,session_delete,session_read",
	} {
		handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, respond)
		recorder := postK3SMCPAt(handler, path, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
		if got := strings.Join(listedK3SToolNames(t, recorder.Body.String()), ","); got != want {
			t.Errorf("%s tools = %q, want %q", path, got, want)
		}
	}
	handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
	recorder := postK3SMCPAt(handler, k3sMonitorAddress, call)
	if !strings.Contains(recorder.Body.String(), `"isError":true`) || !strings.Contains(recorder.Body.String(), sessionCleanupDeleteTool) {
		t.Errorf("the refusal does not name the deletion to use instead: %s", recorder.Body.String())
	}
	if len(seen.bodies) != 0 {
		t.Errorf("a refused session_delete reached the upstream: %q", seen.bodies)
	}
	// The plain address is the one session_cleanup_delete itself calls.
	for _, path := range []string{k3sParentAddress, "/mcp"} {
		handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
		postK3SMCPAt(handler, path, call)
		if len(seen.bodies) != 1 {
			t.Errorf("%s: session_delete was not forwarded", path)
		}
	}
}

// General monitoring is what survives: Pod status, a container's log, a
// rollout's events, and plain listing. Each has to arrive upstream with its
// arguments untouched.
func TestK3SMCPMonitorLaneKeepsGeneralReads(t *testing.T) {
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_get","arguments":{"kind":"Pod","name":"p"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"resource_get","arguments":{"kind":"Pod","subresource":"log","tailLines":50}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"resource_watch","arguments":{"kind":"Deployment","watchSeconds":30}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"resource_list","arguments":{"kind":"Pod"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"api_resources","arguments":{}}}`,
	} {
		handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
		recorder := postK3SMCPAt(handler, k3sMonitorAddress, body)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s = %d %q", body, recorder.Code, recorder.Body.String())
		}
		if len(seen.bodies) != 1 || seen.bodies[0] != body {
			t.Errorf("forwarded = %q, want the call byte for byte: %s", seen.bodies, body)
		}
	}
}

// Only the gated argument is refused, and the refusal names the kind rather
// than the whole tool, so the model learns that the rest of the tool is open.
func TestK3SMCPMonitorLaneRefusesSensitiveKindReads(t *testing.T) {
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_get","arguments":{"kind":"Secret","name":"s"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"resource_watch","arguments":{"kind":"Secret"}}}`,
		// A kind the server would normalise must not slip past a case
		// comparison: the guard refuses more than the gate asks, never less.
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"resource_get","arguments":{"kind":"secret"}}}`,
	} {
		handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
		recorder := postK3SMCPAt(handler, k3sMonitorAddress, body)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s = %d", body, recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), `"isError":true`) {
			t.Errorf("%s was not refused: %s", body, recorder.Body.String())
		}
		if len(seen.bodies) != 0 {
			t.Errorf("%s reached the upstream: %q", body, seen.bodies)
		}
	}
}

// An argument this proxy cannot read is forwarded rather than guessed at. The
// server's gate is still behind it, which is what makes forwarding safe — the
// narrowing is a subset of that policy and never a replacement for it.
func TestK3SMCPMonitorLaneForwardsUnreadableArguments(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_get","arguments":"not-an-object"}}`
	handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
	if recorder := postK3SMCPAt(handler, k3sMonitorAddress, body); recorder.Code != http.StatusOK {
		t.Fatalf("unreadable arguments = %d %q", recorder.Code, recorder.Body.String())
	}
	if len(seen.bodies) != 1 {
		t.Errorf("forwarded = %q, want the call left to the server's gate", seen.bodies)
	}
}

// The narrowing must not live inside the tool policy switch: allow-all returns
// the upstream untouched, and every codex sidecar is given allow-all, so a rule
// placed in there would be skipped on exactly the pods that have lanes.
func TestK3SMCPMonitorNarrowingSurvivesEveryToolPolicy(t *testing.T) {
	for _, policy := range []string{k3sMCPToolPolicyAllowAll, k3sMCPToolPolicyDenyList, "", "nonsense"} {
		handler, seen := newLaneTestProxy(t, true, policy, nil)
		recorder := postK3SMCPAt(handler, k3sMonitorAddress,
			`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_exec","arguments":{}}}`)
		if !strings.Contains(recorder.Body.String(), `"isError":true`) {
			t.Errorf("policy %q let the monitor lane call resource_exec: %d %s",
				policy, recorder.Code, recorder.Body.String())
		}
		if len(seen.bodies) != 0 {
			t.Errorf("policy %q forwarded a narrowed call: %q", policy, seen.bodies)
		}
	}
}

// The lane segment is this proxy's own: the upstream K3s MCP is reached on its
// own path from either address, so the server never has to know about lanes.
func TestK3SMCPLaneAddressIsStrippedBeforeForwarding(t *testing.T) {
	for _, path := range []string{k3sMonitorAddress, k3sParentAddress, "/mcp"} {
		handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
		postK3SMCPAt(handler, path, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_list","arguments":{}}}`)
		if len(seen.paths) != 1 || seen.paths[0] != "/mcp" {
			t.Errorf("%s reached the upstream at %q, want /mcp", path, seen.paths)
		}
	}
}

// A pod with one conversation has no lane for the address to belong to, and a
// malformed lane address is refused by name. Neither falls through to the plain
// path: answering from the full surface is what the addresses exist to prevent.
func TestK3SMCPLaneAddressRefusedByNameRatherThanFallingThrough(t *testing.T) {
	unpaired, seen := newLaneTestProxy(t, false, k3sMCPToolPolicyAllowAll, nil)
	recorder := postK3SMCPAt(unpaired, k3sMonitorAddress, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if recorder.Code != http.StatusNotFound {
		t.Errorf("unpaired pod lane address = %d %q, want 404", recorder.Code, recorder.Body.String())
	}
	if len(seen.bodies) != 0 {
		t.Errorf("unpaired pod forwarded a lane call: %q", seen.bodies)
	}

	paired, pairedSeen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
	for _, path := range []string{
		"/mcp/lane",
		"/mcp/lane/monitor",
		"/mcp/lane/monitor/run1/extra",
		"/mcp/lane/bogus/run1",
		// Not an id: workID is letters, digits, _ and - only.
		"/mcp/lane/monitor/bad!id",
	} {
		recorder := postK3SMCPAt(paired, path, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
		if recorder.Code != http.StatusNotFound {
			t.Errorf("%s = %d %q, want a named 404", path, recorder.Code, recorder.Body.String())
		}
	}
	if len(pairedSeen.bodies) != 0 {
		t.Errorf("a malformed lane address reached the upstream: %q", pairedSeen.bodies)
	}
}

// MCP's Streamable HTTP may answer a POST with an SSE stream. The payload of a
// data line is filtered; the framing around it is passed through.
func TestK3SMCPMonitorLaneFiltersAnEventStreamList(t *testing.T) {
	handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("event: message\ndata: " + k3sToolListAnswer + "\n\n"))
	})
	recorder := postK3SMCPAt(handler, k3sMonitorAddress, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	body := recorder.Body.String()
	if !strings.HasPrefix(body, "event: message\ndata: ") || !strings.HasSuffix(body, "\n\n") {
		t.Errorf("SSE framing was not preserved: %q", body)
	}
	if strings.Contains(body, `"resource_exec"`) {
		t.Errorf("SSE list still names resource_exec: %s", body)
	}
	if !strings.Contains(body, `"resource_get"`) {
		t.Errorf("SSE list lost resource_get: %s", body)
	}
}

// An answer the filter does not understand is passed through untouched. An
// empty or broken list would read as "this server has no tools", which hides
// the whole surface instead of nine names of it — and the call guard is what
// actually holds either way.
func TestK3SMCPMonitorLaneForwardsAnUnparsableListAnswer(t *testing.T) {
	for _, answer := range []string{
		`not json at all`,
		`{"jsonrpc":"2.0","id":2,"result":{}}`,
		`{"jsonrpc":"2.0","id":2,"error":{"code":-32603,"message":"boom"}}`,
	} {
		handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(answer))
		})
		recorder := postK3SMCPAt(handler, k3sMonitorAddress, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
		if recorder.Body.String() != answer {
			t.Errorf("answer %q came back as %q, want it untouched", answer, recorder.Body.String())
		}
	}
}

// One HTTP answer cannot refuse one message of a batch and forward the rest.
func TestK3SMCPMonitorLaneRefusesABatchHoldingANarrowedTool(t *testing.T) {
	handler, seen := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, nil)
	recorder := postK3SMCPAt(handler, k3sMonitorAddress,
		`[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"resource_list","arguments":{}}},`+
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"resource_delete","arguments":{}}}]`)
	if recorder.Code != http.StatusForbidden {
		t.Errorf("batch = %d %q, want 403", recorder.Code, recorder.Body.String())
	}
	if len(seen.bodies) != 0 {
		t.Errorf("batch reached the upstream: %q", seen.bodies)
	}
}

// The address a lane registers, and the two values it refuses to build one
// from. Same shape and same validation as the database's and the scheduler's.
func TestK3SLaneMCPURLDerivesTheLaneAddress(t *testing.T) {
	got, err := k3sLaneMCPURL("http://127.0.0.1:8093/mcp", laneMonitor, "a1b2c3")
	if err != nil || got != "http://127.0.0.1:8093/mcp/lane/monitor/a1b2c3" {
		t.Errorf("k3sLaneMCPURL = %q, %v", got, err)
	}
	if got, err := k3sLaneMCPURL("", laneMonitor, "a1b2c3"); err != nil || got != "" {
		t.Errorf("an empty address = %q, %v, want it left empty", got, err)
	}
	if _, err := k3sLaneMCPURL("http://127.0.0.1:8093/mcp", "supervisor", "a1b2c3"); err == nil {
		t.Error("a role that is not a lane was accepted")
	}
	if _, err := k3sLaneMCPURL("http://127.0.0.1:8093/mcp", laneMonitor, "not valid"); err == nil {
		t.Error("an incarnation that is not an id was accepted")
	}
}

// The prefix follows the deployment's MCP path rather than a hard-coded /mcp,
// so a server that answers elsewhere still gets lane addresses.
func TestK3SMCPLanePathPrefixFollowsTheMCPPath(t *testing.T) {
	for path, want := range map[string]string{
		"/mcp":          "/mcp/lane",
		"/":             "/lane",
		"/api/v1/mcp/":  "/api/v1/mcp/lane",
		"/deep/nested/": "/deep/nested/lane",
	} {
		if got := k3sMCPLanePathPrefix(path); got != want {
			t.Errorf("k3sMCPLanePathPrefix(%q) = %q, want %q", path, got, want)
		}
	}
}

// Both of the monitor lane's runners reach the K3s MCP at the same lane
// address, and every other caller keeps the pod's plain one. The deployment
// picks the runner (MANAGER_MONITOR_RUNNER), so a narrowing that held for only
// one of them would hand the full surface to an unattended lane on the other —
// and the address would still look like a working one.
func TestBothMonitorRunnersRegisterTheSameLaneAddress(t *testing.T) {
	base := codexCLI{k3sProxyURL: "http://127.0.0.1:8093", logger: testLogger()}

	monitorBase := base
	monitorBase.lane, monitorBase.laneIncarnation = laneMonitor, "m1"
	codexMonitor, err := monitorBase.laneK3SMCPURL()
	if err != nil {
		t.Fatalf("codex monitor: %v", err)
	}
	claudeMonitor, err := (&claudeMonitorCLI{codexCLI: monitorBase}).laneK3SMCPURL()
	if err != nil {
		t.Fatalf("claude monitor: %v", err)
	}
	want := "http://127.0.0.1:8093/mcp/lane/monitor/m1"
	if codexMonitor != want || claudeMonitor != want {
		t.Errorf("monitor addresses = codex %q · claude %q, want both %q", codexMonitor, claudeMonitor, want)
	}

	// The narrowing is keyed on that address, so the same proxy answers the two
	// runners identically: nine gone from the list, the kind-gated reads kept.
	handler, _ := newLaneTestProxy(t, true, k3sMCPToolPolicyAllowAll, answerToolList)
	path := strings.TrimPrefix(want, "http://127.0.0.1:8093")
	recorder := postK3SMCPAt(handler, path, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if got := strings.Join(listedK3SToolNames(t, recorder.Body.String()), ","); got != "resource_list,resource_get,resource_watch,api_resources" {
		t.Errorf("tools at the monitor address = %q", got)
	}

	// The parent lane and every unpaired caller keep the pod's plain address.
	parentBase := base
	parentBase.lane, parentBase.laneIncarnation = laneParent, "p1"
	if got, err := parentBase.laneK3SMCPURL(); err != nil || got != "http://127.0.0.1:8093/mcp/lane/parent/p1" {
		t.Errorf("parent address = %q, %v", got, err)
	}
	if got, err := base.laneK3SMCPURL(); err != nil || got != "http://127.0.0.1:8093/mcp" {
		t.Errorf("a workload with no lane = %q, %v, want the plain address", got, err)
	}
}
