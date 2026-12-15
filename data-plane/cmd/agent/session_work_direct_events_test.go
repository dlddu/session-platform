package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Real manager MCP, Codex stream projection, worker /write and /read,
// SQLite reopen, parent admission queue and commandRunner.Run boundary.
// The external gateway and model commands are isolated test doubles.
func TestDirectWorkerResumption(t *testing.T) {
	for _, mode := range []string{"running", "finished-before-registration", "handoff", "abnormal", "approval", "steering", "review"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			workerRunner := newFakeClaudeRunner()
			workerRunner.release = make(chan struct{})
			workerRunner.output = func(_ int, opts runnerOptions) {
				fmt.Fprintln(opts.Stdout, `{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"isolated result"}}`)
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
			call, finish, runner := remoteLaneFixture(t, s, proxy, parent)
			args := claimArgs("task", "select", "selected", 0)
			args["task"] = map[string]any{"session_id": "worker", "title": "Direct", "description": "Test", "completion_criteria": "Result", "status": "planned"}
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
			extra := 0
			if mode != "finished-before-registration" {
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
				if mode == "steering" {
					// User input arrives before the worker end. Both travel through the same serial queue.
					if _, err := parentClient.write(ctx, laneParent, "Change the result format to plain text."); err != nil {
						t.Fatal(err)
					}
					extra++
				}
				if mode == "handoff" {
					mustDirectWork(t, restored, parent, directReleaseTool, map[string]any{"task_id": "task", "request_id": "release", "expected_direct_version": 1, "reason": "모니터에 맡겨", "next_action": "collect existing ticket"})
				}
				close(workerRunner.release)
				waitForIdleLane(t, worker)
			}
			for i := 0; i < 3; i++ {
				cycle()
			}
			if mode == "handoff" {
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
				collect["close"] = true
				result := mustDirectWork(t, restored, parent, turnCollectTool, collect)
				if result["turn"].(map[string]any)["response"] != "isolated result" {
					t.Fatal(result)
				}
			}
			// Replaying an earlier running/approval observation after the end must not wake a model.
			err = restored.workTx(ctx, db, func(tx *sql.Tx) error {
				ticket := receipt["ticket"].(string)
				return observeDirect(ctx, tx, directReceipt{"task", 1, int64(turn.(float64)), "worker", ticket, 1}, turnTicketAnswer{State: turnTicketRunning, Ticket: ticket, Seq: 1, PendingApprovalIDs: []string{"old"}})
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
				question := mustDirectWork(t, restored, parent, "turn_append", map[string]any{"task_id": "task", "request_id": "question", "turn": map[string]any{"instruction": "Review isolated result"}})["turn"].(map[string]any)["id"]
				snap = mustDirectWork(t, restored, parent, "task_get", map[string]any{"id": "task"})
				mustDirectWork(t, restored, parent, taskReviewOpenTool, map[string]any{"task_id": "task", "request_id": "open", "turn_id": question,
					"expected_version": snap["task"].(map[string]any)["version"], "expected_turn_version": snap["turn_version"], "expected_book_version": snap["book_version"], "review": repoApproval()})
				handler := workViewHandler(t, restored)
				if submitReviewAnswer(t, handler, "submit", "task", "Change the requested output", nil) != 201 || submitReviewAnswer(t, handler, "submit", "task", "Change the requested output", nil) != 200 {
					t.Fatal("review submit/replay")
				}
				for i := 0; i < 3; i++ {
					cycle()
				}
				checks(extra + 2)
				runs, _ := runner.snapshot()
				if !strings.Contains(strings.Join(runs[2].argv, " "), "kind=review_answer") {
					t.Fatal("missing review answer")
				}
			}
			t.Log("one terminal event: parent Run delta=1, monitor Run delta=0")
		})
	}
}
