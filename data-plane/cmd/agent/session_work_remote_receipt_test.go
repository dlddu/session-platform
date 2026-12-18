package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The external K3s gateway is represented by its two JSON-RPC calls. Both
// forward to actual agent routes and return their result as an MCP resource.
func turnKeyQuery(lead, key string) string {
	if key == "" {
		return ""
	}
	return lead + turnKeyParam + "=" + url.QueryEscape(key)
}

func workerGateway(t *testing.T, workers map[string]string) http.Handler {
	t.Helper()
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var call struct {
			ID     int
			Params struct {
				Name      string
				Arguments struct {
					ID, Payload, Ticket, TurnKey string
					Offset                       int
				}
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
			http.Error(w, "invalid call", 400)
			return
		}
		args := call.Params.Arguments
		base := workers[args.ID]
		if base == "" {
			http.Error(w, "unknown worker", 404)
			return
		}
		var resp *http.Response
		var err error
		switch call.Params.Name {
		case "session_write":
			resp, err = http.Post(base+"/write"+turnKeyQuery("?", args.TurnKey), "text/plain", strings.NewReader(args.Payload))
		case "session_read":
			resp, err = http.Get(base + "/read?offset=" + strconv.Itoa(args.Offset) + "&ticket=" + url.QueryEscape(args.Ticket) + turnKeyQuery("&", args.TurnKey))
		default:
			http.Error(w, "unrecognized tool", 400)
			return
		}
		if err != nil {
			http.Error(w, "worker unavailable", 503)
			return
		}
		defer resp.Body.Close()
		var body map[string]any
		if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&body) != nil {
			http.Error(w, "worker refusal", 502)
			return
		}
		body["session"] = map[string]any{"id": args.ID}
		data, _ := json.Marshal(body)
		resource := map[string]any{"type": "resource", "resource": map[string]any{"uri": "urn:session:" + args.ID, "mimeType": "application/json", "text": string(data)}}
		writeJSONRPCResult(w, json.RawMessage(strconv.Itoa(call.ID)), map[string]any{"content": []any{resource}})
	}))
	t.Cleanup(upstream.Close)
	// The codex-manager pod spec configures its sidecar with this policy.
	t.Setenv(k3sMCPToolPolicyEnv, k3sMCPToolPolicyAllowAll)
	proxy, err := newK3SMCPProxyWithTransport(upstream.URL+"/mcp", "test-only", "manager", testLogger(), upstream.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	return proxy
}

func remoteFixtureCalls(t *testing.T, s *managerWorkDB, k3s http.Handler) func(string, string, map[string]any) map[string]any {
	t.Helper()
	call, _, _ := remoteLaneFixture(t, s, k3s, workCaller{})
	return call
}
func remoteLaneFixture(t *testing.T, s *managerWorkDB, k3s http.Handler, caller workCaller, onTurn ...func(int, runnerOptions)) (func(string, string, map[string]any) map[string]any, func(), *fakeClaudeRunner) {
	t.Helper()
	managerRunner := newFakeClaudeRunner()
	output := make(chan io.Writer, 1)
	release := make(chan struct{})
	managerRunner.output = func(index int, opts runnerOptions) {
		if index == 0 {
			output <- opts.Stdout
			<-release
		} else if len(onTurn) > 0 {
			onTurn[0](index, opts)
		}
	}
	manager, managerServer := newCodexTestServer(t, managerRunner, platformDefaultModel, false, t.TempDir(), newCodexTestCLI(t, codexSidecar{}, nil))
	finish := sync.OnceFunc(func() { close(release) })
	t.Cleanup(finish)
	var err error
	s.parentAgent, err = newAgentLoopbackClient(managerServer.URL, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.enqueue("Manage the request.", false); err != nil {
		t.Fatal(err)
	}
	var enc *json.Encoder
	select {
	case out := <-output:
		enc = json.NewEncoder(out)
	case <-time.After(5 * time.Second):
		t.Fatal("manager did not start")
	}
	count := 0
	return func(server, tool string, args map[string]any) map[string]any {
		t.Helper()
		count++
		item := map[string]any{"id": strconv.Itoa(count), "type": "mcp_tool_call", "server": server, "tool": tool, "arguments": args, "status": "in_progress"}
		emit := func(phase string) {
			t.Helper()
			if err := enc.Encode(map[string]any{"type": phase, "item": item}); err != nil {
				t.Fatal(err)
			}
		}
		emit("item.started")
		params := map[string]any{"name": tool, "arguments": args}
		var result any
		if server == codexManagerWorkDBServerName {
			rpc := managerWorkDBCall(t, managerWorkDBLaneHandler(s, caller), "tools/call", params)
			if rpc.Error != nil {
				t.Fatal(rpc.Error)
			}
			result = rpc.Result
		} else {
			result = rpc(t, k3s, "tools/call", params)["result"]
		}
		if result == nil {
			t.Fatal("no MCP result", tool)
		}
		item["result"] = result
		item["status"] = "completed"
		emit("item.completed")
		raw, _ := json.Marshal(result)
		var decoded map[string]any
		if !decodeToolResult(codexStreamItem{Status: json.RawMessage(`"completed"`), Result: raw}, &decoded) {
			t.Fatalf("invalid result from %s: %s", tool, raw)
		}
		return decoded
	}, finish, managerRunner
}

func TestRemoteDispatchReceiptAtTurnPatch(t *testing.T) {
	const id = "remote-work"
	const target = "worker-one"
	const prompt = "Compare release dates."
	const final = "Monday."
	dir := t.TempDir()
	runnerPath := filepath.Join(dir, "runner")
	gate := filepath.Join(dir, "release")
	script := fmt.Sprintf(`#!/bin/sh
for prompt do :; done
printf '%%s\n' '{"type":"session_platform.notice","text":"Monday."}'
if [ "$prompt" = "Compare release dates." ]; then
  while [ ! -f %q ]; do sleep 0.02; done
fi
printf '%%s\n' '{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"Monday."}}'
`, gate)
	if err := os.WriteFile(runnerPath, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	cli.task = true
	worker, err := newClaudeWorkload(claudeConfig{StateDir: t.TempDir(), Model: platformDefaultModel, Binary: runnerPath, Runner: execCommandRunner{}, CLI: cli, Logger: testLogger()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(worker.Close)
	srv := httptest.NewServer(routes(testLogger(), &agent{claude: worker}))
	t.Cleanup(srv.Close)
	k3s := workerGateway(t, map[string]string{target: srv.URL, "other-worker": srv.URL})
	s, _ := newTestManagerWorkDB(t)
	caller := workCaller{}
	newWorkTask(t, s, id, "seed", map[string]any{"session_id": target})
	turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "instruction", "turn": map[string]any{"instruction": prompt}})["turn"].(map[string]any)
	taken := mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "request_id": "claim", "turn_id": turn["id"], "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z"}})
	call := remoteFixtureCalls(t, s, k3s)
	dispatch := func(state string) {
		t.Helper()
		args := map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": state, "dispatch_state": state, "operation_target": target, "operation_key": "compare", "claim_token": taken["claim_token"]}
		fillWorkCASArgs(t, s, "turn_dispatch", args)
		got := call("db", "turn_dispatch", args)
		if got["dispatch_state"] != state {
			t.Fatalf("dispatch: %v", got)
		}
	}
	prior := call("k3s", "session_write", map[string]any{"id": target, "payload": "Previous request."})
	waitForIdleLane(t, worker)
	priorPage := call("k3s", "session_read", map[string]any{"id": target, "offset": 0})
	priorTurn := priorPage["turns"].([]any)[0].(map[string]any)
	cursor := priorPage["nextOffset"]
	dispatch(dispatchIntended)
	queued := call("k3s", "session_write", map[string]any{"id": target, "payload": prompt})
	if queued["accepted_seq"] != float64(2) || queued["ticket"] == nil || queued["ticket"] == prior["ticket"] {
		t.Fatal(queued)
	}
	dispatch(dispatchDispatched)
	// The writer types nothing that came back: a seq, a final or an end in a
	// turn write is refused, and the record is left exactly as it was.
	refusePatch := func(key string, fields map[string]any) {
		t.Helper()
		args := map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": key, "turn": fields}
		fillWorkCASArgs(t, s, "turn_patch", args)
		before := mustWork(t, s, "task_get", map[string]any{"id": id})
		got, denied := laneTool(t, s, caller, "turn_patch", args)
		if denied != "" {
			t.Fatal(denied)
		}
		if got["code"] != "invalid_argument" || !reflect.DeepEqual(before, mustWork(t, s, "task_get", map[string]any{"id": id})) {
			t.Fatalf("expected atomic refusal for %s: %v", key, got)
		}
	}
	collect := func(close bool) map[string]any {
		t.Helper()
		args := map[string]any{"task_id": id, "turn_id": turn["id"]}
		if close {
			args["close"] = true
		}
		got, denied := laneTool(t, s, caller, turnCollectTool, args)
		if denied != "" {
			t.Fatal(denied)
		}
		return got
	}
	refusePatch("other-seq", map[string]any{"session_seq": prior["accepted_seq"]})
	refusePatch("accepted-seq", map[string]any{"session_seq": queued["accepted_seq"]})
	// The worker has taken the assignment but not finished: collecting records
	// its receipt and accepted seq, and there is no end to close with yet.
	accepted := collect(false)
	if accepted["collected"] != collectedAccepted || accepted["turn"].(map[string]any)["session_seq"] != queued["accepted_seq"] ||
		accepted["ticket"] != queued["ticket"] {
		t.Fatalf("collecting the accepted assignment: %v", accepted)
	}
	if early := collect(true); early["code"] != "conflict" {
		t.Fatalf("closing before the worker finished: %v", early)
	}
	var page map[string]any
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		page = call("k3s", "session_read", map[string]any{"id": target, "offset": cursor})
		if strings.Contains(fmt.Sprint(page["payload"]), final) {
			break
		}
		time.Sleep(time.Millisecond * 10)
	}
	if !strings.Contains(fmt.Sprint(page["payload"]), final) {
		t.Fatal("missing worker progress")
	}
	closeFields := func(end, words string) map[string]any { return map[string]any{"ended_at": end, "response": words} }
	call("k3s", "session_read", map[string]any{"id": target, "offset": 0})
	refusePatch("same-text-from-old-ticket", closeFields(priorTurn["ended_at"].(string), final))
	refusePatch("no-end", closeFields("2026-11-30T00:00:01Z", final))
	if err := os.WriteFile(gate, nil, 0600); err != nil {
		t.Fatal(err)
	}
	waitForIdleLane(t, worker)
	other := call("k3s", "session_read", map[string]any{"id": "other-worker", "offset": cursor})
	end := other["turns"].([]any)[0].(map[string]any)["ended_at"].(string)
	refusePatch("other-target", closeFields(end, final))
	page = call("k3s", "session_read", map[string]any{"id": target, "offset": cursor})
	actual := page["turns"].([]any)[0].(map[string]any)
	if actual["ticket"] != queued["ticket"] || actual["seq"] != queued["accepted_seq"] || actual["final_answer"] != final || actual["ended_at"] != end {
		t.Fatalf("worker outcome: %v", actual)
	}
	refusePatch("altered", closeFields(end, "Tuesday."))
	refusePatch("worker-final", closeFields(end, final))
	// Once the lane has read the worker's own turn, collecting writes its
	// final verbatim and, with close, its end.
	closed := collect(true)
	saved := closed["turn"].(map[string]any)
	if closed["collected"] != collectedClosed || saved["response"] != final || saved["ended_at"] != end || saved["session_seq"] != queued["accepted_seq"] {
		t.Fatalf("closing with the worker's own final and end: %v", closed)
	}
	if again := collect(true); again["collected"] != collectedClosed || !reflect.DeepEqual(again["turn"], closed["turn"]) {
		t.Fatalf("a repeated collection changed the turn: %v", again)
	}
}

func TestRemoteCollectionUsesTheOriginalTicket(t *testing.T) {
	const key = "assignment"
	var book workerReceiptIndex
	book.accept(key, remoteReceipt{Target: "worker", Ticket: "first-1", AcceptedSeq: 1})
	book.accept(key, remoteReceipt{Target: "worker", Ticket: "second-1", AcceptedSeq: 1})
	outcome := turnTicketAnswer{Ticket: "second-1", Seq: 1, FinalAnswer: "same final", State: turnTicketDone, Status: "ok", EndedAt: "2026-11-30T01:00:00Z"}
	book.collect("worker", outcome)
	receipt, ok := book.lookup(key)
	if !ok || receipt.Ticket != "first-1" || receipt.Turn != nil {
		t.Fatal("another run replaced the assigned ticket")
	}
	outcome.Ticket = "first-1"
	book.collect("worker", outcome)
	receipt, _ = book.lookup(key)
	if receipt.Turn == nil || receipt.Turn.FinalAnswer != outcome.FinalAnswer {
		t.Fatal("matching final was lost")
	}
}
