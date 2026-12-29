package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Real manager MCP, Codex stream projection, worker /write and /read,
// SQLite reopen, parent admission queue and commandRunner.Run boundary.
// The external gateway and model commands are isolated test doubles.
func TestDirectWorkerResumption(t *testing.T) {
	for _, mode := range []string{"running", "finished-before-registration", "handoff", "abnormal", "approval", "steering", "review", "sidecar-restore", "registration-race", "automatic-registration", "handoff-before-collect", "stop"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			workerRunner := newFakeClaudeRunner()
			workerRunner.release = make(chan struct{})
			workerRunner.output = func(_ int, opts runnerOptions) {
				fmt.Fprintln(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"isolated result\npublished_document | report.md | published revision 4\nread_document | report.md | retrieved revision 4"}}`)
			}
			if mode == "abnormal" {
				workerRunner.runErr = func(int) error { return fmt.Errorf("worker stopped") }
			}
			worker, workerServer := newCodexTestServer(t, workerRunner, platformDefaultModel, false, t.TempDir(), newCodexTestCLI(t, codexSidecar{}, nil))
			proxy := workerGateway(t, map[string]string{"worker": workerServer.URL})
			gateway := httptest.NewServer(proxy)
			defer gateway.Close()
			s, parent, monitor := newLaneTestDB(t)
			monitorRunner := newFakeClaudeRunner()
			_, monitorServer := newClaudeTestServer(t, monitorRunner, platformDefaultModel, false, nil)
			s.monitorLane = newMonitorLaneClient(monitorServer.URL + "/write")
			steering := make(chan struct{})
			steered := make(chan struct{})
			var restored *managerWorkDB
			call, finish, runner := remoteLaneFixture(t, s, proxy, parent, func(index int, opts runnerOptions) {
				if (mode == "steering" || mode == "stop") && index == 1 {
					close(steered)
					<-steering
					return
				}
				if mode != "review" || index != 2 {
					return
				}
				snap := mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				turn := snap["latest_turn"].(map[string]any)
				args := map[string]any{"task_id": "task", "turn_id": turn["id"]}
				reply := managerWorkDBCall(t, managerWorkDBLaneHandler(restored, parent), "tools/call", map[string]any{"name": parentReplyTool, "arguments": args})
				enc := json.NewEncoder(opts.Stdout)
				_ = enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"type": "mcp_tool_call", "server": "db", "tool": parentReplyTool, "arguments": args, "status": "completed", "result": reply.Result}})
				fmt.Fprintln(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"The collected result meets the requested criterion."}}`)
			})
			args := claimArgs("task", "select", "selected", 0)
			args["task"] = map[string]any{"session_id": "worker", "title": "Direct", "description": "Test", "delivery": fixtureDelivery(), "completion_criteria": "Result", "status": "planned"}
			call("db", directClaimTool, args)
			dbcall := func(name string, args map[string]any) map[string]any {
				fillWorkCASArgs(t, s, name, args)
				return call("db", name, args)
			}
			turn := dbcall("turn_append", map[string]any{"task_id": "task", "request_id": "append", "turn": map[string]any{"instruction": "work"}})["turn"].(map[string]any)["id"]
			token := dbcall("turn_patch", map[string]any{"task_id": "task", "turn_id": turn, "request_id": "take", "turn": map[string]any{"started_at": "2026-12-01T01:00:00Z"}})["claim_token"]
			dbcall("turn_dispatch", map[string]any{"task_id": "task", "turn_id": turn, "request_id": "dispatch", "dispatch_state": dispatchIntended, "operation_target": "worker", "operation_key": "op", "claim_token": token})
			receipt := call("k3s", "session_write", map[string]any{"id": "worker", "payload": "work"})
			<-workerRunner.started
			if mode == "finished-before-registration" {
				close(workerRunner.release)
				waitForIdleLane(t, worker)
			}
			collect := map[string]any{"task_id": "task", "turn_id": turn}
			// Projection finishes asynchronously, as it does in the runner.
			if mode == "registration-race" {
				go close(workerRunner.release)
			}
			if mode == "handoff-before-collect" {
				mustDirectWork(t, s, parent, directReleaseTool, map[string]any{"task_id": "task", "request_id": "release", "expected_direct_version": 1, "reason": "모니터에 맡겨", "next_action": "collect existing receipt"})
			}
			if mode != "automatic-registration" && mode != "handoff-before-collect" {
				var recorded map[string]any
				for limit := time.Now().Add(3 * time.Second); time.Now().Before(limit); {
					recorded, _ = laneTool(t, s, parent, turnCollectTool, collect)
					if recorded["ticket"] == receipt["ticket"] {
						break
					}
					time.Sleep(time.Millisecond)
				}
				if recorded["ticket"] != receipt["ticket"] {
					t.Fatal(recorded)
				}
			}
			finish()
			parentClient := s.parentAgent
			dir := filepath.Dir(s.path)
			s.Close()
			restored, err := newManagerWorkDB(dir, false, testLogger())
			if err != nil {
				t.Fatal(err)
			}
			defer restored.Close()
			restored.parentAgent, restored.monitorLane, restored.directEndpoint = parentClient, s.monitorLane, gateway.URL
			cycle := func() {
				t.Helper()
				if err := restored.directCycle(ctx, gateway.URL); err != nil {
					t.Fatal(err)
				}
			}
			checks := func(want int) {
				t.Helper()
				for limit := time.Now().Add(time.Second); time.Now().Before(limit); {
					runs, _ := runner.snapshot()
					if len(runs) >= want+1 {
						break
					}
					time.Sleep(time.Millisecond)
				}
				runs, _ := runner.snapshot()
				other, _ := monitorRunner.snapshot()
				if len(runs) != want+1 || len(other) != 0 {
					t.Fatalf("resumes %d, monitor %d", len(runs)-1, len(other))
				}
			}
			if mode == "sidecar-restore" {
				observed := make(chan struct{}, 8)
				tlsGateway := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					proxy.ServeHTTP(w, r)
					select {
					case observed <- struct{}{}:
					default:
					}
				}))
				defer tlsGateway.Close()
				trust := filepath.Join(t.TempDir(), "gateway.pem")
				if err := os.WriteFile(trust, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsGateway.Certificate().Raw}), 0600); err != nil {
					t.Fatal(err)
				}
				start := func() func() {
					listener, err := net.Listen("tcp", "127.0.0.1:0")
					if err != nil {
						t.Fatal(err)
					}
					addr := listener.Addr().String()
					listener.Close()
					procCtx, cancel := context.WithCancel(ctx)
					cmd := exec.CommandContext(procCtx, os.Args[0], "-test.run=^TestDirectSidecarProcess$")
					cmd.Env = []string{"DIRECT_EVENT_TEST_PROCESS=1", workloadEnv + "=" + workloadK3SMCPProxy, "DATA_PLANE_AGENT_ADDR=" + addr,
						managerMonitorLaneEnv + "=" + managerMonitorLaneOn, managerWorkDBDirEnv + "=" + dir, schedulerAgentURLEnv + "=" + parentClient.base,
						managerMonitorWriteURLEnv + "=" + monitorServer.URL + managerLanePathPrefix + "/write", k3sMCPURLEnv + "=" + tlsGateway.URL + "/mcp",
						k3sMCPTokenEnv + "=test-only", k3sMCPToolPolicyEnv + "=" + k3sMCPToolPolicyAllowAll, "SSL_CERT_FILE=" + trust}
					if err := cmd.Start(); err != nil {
						cancel()
						t.Fatal(err)
					}
					return func() { cancel(); _ = cmd.Wait() }
				}
				awaitRead := func() {
					select {
					case <-observed:
					case <-time.After(15 * time.Second):
						t.Fatal("sidecar has not observed the ticket")
					}
				}
				stop := start()
				func() { defer stop(); awaitRead(); awaitRead(); checks(0) }()
				stop = start()
				defer stop()
				awaitRead()
				checks(0)
				close(workerRunner.release)
				waitForIdleLane(t, worker)
				awaitRead()
				checks(1)
				t.Log("production sidecar restart: unchanged parent=0 monitor=0; terminal parent=1")
				return
			}
			extra := 0
			if mode != "finished-before-registration" && mode != "registration-race" {
				for i := 0; i < 3; i++ {
					cycle()
				}
				checks(0)
				t.Log("unchanged receipt: parent Run delta=0, monitor Run delta=0")
				if mode == "approval" {
					_, _, err := worker.toolApprovals.add(&pendingToolApproval{ID: "approval-1", Turn: 1, State: toolApprovalStatePending, ExpiresAt: time.Now().Add(time.Hour)}, time.Now())
					if err != nil {
						t.Fatal(err)
					}
					for i := 0; i < 3; i++ {
						cycle()
					}
					extra++
					checks(extra)
				}
				if mode == "steering" || mode == "stop" {
					// User input arrives before the worker end. Both travel through the same serial queue.
					input := "Change the result format to plain text."
					if mode == "stop" {
						input = "Stop this task."
					}
					if _, err := parentClient.write(ctx, laneParent, input); err != nil {
						t.Fatal(err)
					}
					extra++
					<-steered
				}
				if mode == "handoff" {
					mustDirectWork(t, restored, parent, directReleaseTool, map[string]any{"task_id": "task", "request_id": "release", "expected_direct_version": 1, "reason": "모니터에 맡겨", "next_action": "collect existing ticket"})
				}
				close(workerRunner.release)
				waitForIdleLane(t, worker)
			}
			if mode == "stop" {
				cycle()
				checks(1)
				snap := mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				args := putStatusArgs(snap["task"].(map[string]any), "task", "stop", "Direct")
				args["task"].(map[string]any)["status"] = workStatusCancelled
				mustDirectWork(t, restored, parent, "task_put", args)
				close(steering)
				for i := 0; i < 3; i++ {
					cycle()
				}
				checks(1)
				return
			}
			if mode == "steering" {
				cycle()
				checks(1)
				close(steering)
			}
			if mode == "registration-race" {
				waitForIdleLane(t, worker)
			}
			for i := 0; i < 3; i++ {
				cycle()
			}
			if mode == "handoff" || mode == "handoff-before-collect" {
				checks(0)
				collect["close"] = true
				result := mustDirectWork(t, restored, monitor, turnCollectTool, collect)
				if result["collected"] != collectedClosed {
					t.Fatal(result)
				}
				return
			}
			checks(extra + 1)
			db, _ := restored.handle(ctx)
			if err := restored.workTx(ctx, db, func(tx *sql.Tx) error {
				var count int
				if err := tx.QueryRow("SELECT count(*) FROM sp_work_direct_event WHERE kind='worker_end' AND delivery!=''").Scan(&count); err != nil {
					return err
				}
				if count != 1 {
					return fmt.Errorf("delivered %d", count)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if mode != "abnormal" {
				collect["close"] = mode != "review"
				result := mustDirectWork(t, restored, parent, turnCollectTool, collect)
				if result["turn"].(map[string]any)["response"] != "isolated result"+fixtureLines {
					t.Fatal(result)
				}
			}
			// Replaying an earlier running/approval observation after the end must not wake a model.
			err = restored.workTx(ctx, db, func(tx *sql.Tx) error {
				ticket := receipt["ticket"].(string)
				return observeDirect(ctx, tx, directReceipt{"task", 1, int64(turn.(float64)), "worker", ticket, 1, ""}, turnTicketAnswer{State: turnTicketRunning, Ticket: ticket, Seq: 1, PendingApprovalIDs: []string{"old"}})
			})
			if err != nil {
				t.Fatal(err)
			}
			cycle()
			checks(extra + 1)
			if mode == "steering" {
				runs, _ := runner.snapshot()
				if !strings.Contains(strings.Join(runs[1].argv, " "), "plain text") || !strings.Contains(strings.Join(runs[2].argv, " "), "kind=worker_end") {
					t.Fatal("input and event did not reach the same lane in order")
				}
			}
			if mode == "review" {
				snap := mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				args := putStatusArgs(snap["task"].(map[string]any), "task", "start", "Direct")
				args["task"].(map[string]any)["status"] = workStatusRunning
				mustDirectWork(t, restored, parent, "task_put", args)
				question := turn
				review := repoApproval()
				review["target"] = fmt.Sprintf("task/turn/%d", int64(turn.(float64)))
				review["scope"] = "isolated result"
				review["route"] = "task review"
				review["basis"] = "isolated result"
				review["question"] = "Accept this result?"
				review["choices"] = []map[string]any{{"label": "Accept result", "request_text": acceptResultText, "action": workDecisionAccept}}
				snap = mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				mustDirectWork(t, restored, parent, taskReviewOpenTool, map[string]any{"task_id": "task", "request_id": "open", "turn_id": question,
					"expected_version": snap["task"].(map[string]any)["version"], "expected_turn_version": snap["turn_version"], "expected_book_version": snap["book_version"], "review": review})
				collect["close"] = true
				mustDirectWork(t, restored, parent, turnCollectTool, collect)
				handler := workViewHandler(t, restored)
				choice := int64(turn.(float64))
				if submitReviewAnswer(t, handler, "submit", "task", acceptResultText, &choice) != 201 || submitReviewAnswer(t, handler, "submit", "task", acceptResultText, &choice) != 200 {
					t.Fatal("review submit/replay")
				}
				for limit := time.Now().Add(2 * time.Second); time.Now().Before(limit); {
					cycle()
					rs, _ := runner.snapshot()
					if len(rs) == 4 {
						break
					}
					time.Sleep(time.Millisecond)
				}
				checks(3)
				runs, _ := runner.snapshot()
				if !strings.Contains(strings.Join(runs[2].argv, " "), fmt.Sprintf("ticket=%q seq=1", receipt["ticket"])) || !strings.Contains(strings.Join(runs[2].argv, " "), "kind=review_answer") || !strings.Contains(strings.Join(runs[3].argv, " "), "kind=review_reply_collected") {
					t.Fatal("incorrect review follow-up")
				}
				cycle()
				checks(3)
				got := mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})["latest_turn"].(map[string]any)
				if got["request"] != acceptResultText || got["explanation"] != "The collected result meets the requested criterion." || got["ended_at"] == nil {
					t.Fatal(got)
				}
				snap = mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				verdict := mustDirectWork(t, restored, parent, taskCompletionVerdictTool, map[string]any{"task_id": "task", "request_id": "verdict", "task_version": snap["task"].(map[string]any)["version"], "turn_version": snap["turn_version"], "checks": fixtureChecks(int64(turn.(float64))), "result_turn_id": turn, "expected_book_version": snap["book_version"], "completion_criteria": "Result", "evidence": "Accepted the collected result"})
				complete := map[string]any{"task_id": "task", "request_id": "complete", "expected_book_version": verdict["book_version"], "expected_version": snap["task"].(map[string]any)["version"], "outcome": map[string]any{"evidence": "Accepted the collected result", "completion_criteria": "Result", "remaining": ""}}
				for i := 0; i < 2; i++ {
					done := mustDirectWork(t, restored, parent, taskReviewCompleteTool, complete)
					if done["task"].(map[string]any)["status"] != workStatusCompleted {
						t.Fatal(done)
					}
				}

			}
			t.Log("one terminal event: parent Run delta=1, monitor Run delta=0")
		})
	}
}

func TestDirectSidecarProcess(t *testing.T) {
	if os.Getenv("DIRECT_EVENT_TEST_PROCESS") == "1" {
		main()
	}
}

func TestDirectIdleWatcherLeavesNewSlotUntouched(t *testing.T) {
	db, _, _ := newLaneTestDB(t)
	if err := db.directCycle(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(db.path); !os.IsNotExist(err) {
		t.Fatal("idle watcher created a work database", err)
	}
}
