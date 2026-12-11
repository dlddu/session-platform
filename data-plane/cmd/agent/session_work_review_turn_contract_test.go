package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// A plain turn write never asks anything (AC-N13): every question and every
// choice it carries is refused, well-formed or not, and refusing costs no
// counter. Clearing is still a write it may make. The person's own words are
// unaffected — a free request still lands as the next turn.
func TestReviewTurnQuestions(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "review-questions"
	newWorkTask(t, s, id, "seed", nil)
	appendTurn := func(key string, turn map[string]any) float64 {
		return mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": key, "turn": turn})["turn"].(map[string]any)["id"].(float64)
	}
	options := []workChoice{{Label: "Compare schedules", RequestText: "Compare the two schedules."}}
	appendTurn("first", map[string]any{"instruction": "Compare the schedules"})
	second := appendTurn("second", map[string]any{"instruction": "Move the release"})
	for _, tc := range []struct {
		name, tool string
		fields     map[string]any
	}{
		{"well-formed", "turn_append", map[string]any{"question": "Which schedule should we compare?", "choices": options}},
		{"missing", "turn_append", map[string]any{"question": "Which result should we compare?"}},
		{"placeholder", "turn_append", map[string]any{"question": "Which result?", "choices": []workChoice{{Label: "직접 입력", RequestText: "직접 입력"}}}},
		{"partial", "turn_append", map[string]any{"question": "Which result?", "choices": []workChoice{options[0], {Label: "Compare tests"}}}},
		{"choices-only", "turn_append", map[string]any{"instruction": "Check", "choices": options}},
		{"without-label", "turn_patch", map[string]any{"choices": []workChoice{{RequestText: "Move the release."}}}},
		{"new-question", "turn_patch", map[string]any{"question": "Which test needs repair?", "choices": options}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := map[string]any{"task_id": id, "request_id": tc.name, "turn": tc.fields}
			if tc.tool == "turn_patch" {
				args["turn_id"] = second
			}
			before, _ := taskGuardsOf(t, s, id)
			wantWorkCode(t, s, tc.tool, args, "invalid_argument")
			after, _ := taskGuardsOf(t, s, id)
			if after != before {
				t.Fatalf("refusal moved turn_version %v to %v", before, after)
			}
		})
	}
	mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": second, "request_id": "clear", "turn": map[string]any{"question": nil, "choices": nil}})
	h := workViewHandler(t, s)
	const free = "Please explain the dates first."
	if got := submitRequest(t, h, "free", id, free, nil); got != http.StatusCreated {
		t.Fatalf("free submission: %d", got)
	}
	latest := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	if latest["request"] != free {
		t.Fatalf("submitted request: %v", latest["request"])
	}
}

func TestReviewTurnUnknownAcrossPagesAndAmend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	seedStoredStatus(t, s, "a", "old-paused")
	seedStoredStatus(t, s, "b", "awaiting-external")
	newWorkTask(t, s, "normal", "seed", nil)
	for _, tc := range []struct{ id, raw, after, next string }{{"a", "old-paused", "", "a"}, {"b", "awaiting-external", "a", ""}} {
		t.Run(tc.id+"/read", func(t *testing.T) {
			view := mustWork(t, s, "task_get", map[string]any{"id": tc.id})["task"].(map[string]any)
			if view["status"] != "unknown" || view["stored_status"] != tc.raw {
				t.Errorf("single: %v", view)
			}
			page := mustWork(t, s, "task_list", map[string]any{"status": "unknown", "limit": 1, "after_id": tc.after})
			rows := page["tasks"].([]any)
			if len(rows) != 1 || rows[0].(map[string]any)["id"] != tc.id || rows[0].(map[string]any)["status"] != "unknown" || rows[0].(map[string]any)["stored_status"] != tc.raw || page["next_cursor"] != tc.next {
				t.Errorf("filtered: %v", page)
			}
		})
		t.Run(tc.id+"/amend", func(t *testing.T) {
			mustWork(t, s, "task_put", map[string]any{"id": tc.id, "request_id": "amend-" + tc.id, "expected_version": 1, "task": map[string]any{"title": "corrected title", "description": "목적과 요구", "completion_criteria": "PR 이 머지되면 끝", "status": "unknown"}})
			if got := storedStatusOf(t, s, tc.id); got != tc.raw {
				t.Fatalf("amend changed %q to %q", tc.raw, got)
			}
		})
	}
}

func TestReviewTurnDispatchEvidence(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "dispatch-check"
	newWorkTask(t, s, id, "seed", nil)
	claimAndDispatch(t, s, id)
	turn := mustWork(t, s, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	patch := func(key string, fields map[string]any) map[string]any {
		return map[string]any{"task_id": id, "request_id": key, "turn_id": turn["id"], "turn": fields}
	}
	wantWorkCode(t, s, "turn_patch", patch("wrong-seq", map[string]any{"session_seq": 7}), "conflict")
	wantWorkCode(t, s, "turn_patch", patch("lost-seq", map[string]any{"session_seq": nil}), "conflict")
	got := mustWork(t, s, "task_get", map[string]any{"id": id})
	if got["latest_turn"].(map[string]any)["session_seq"] != turn["session_seq"] {
		t.Fatal("refused change replaced accepted seq")
	}
}

func TestReviewTurnPlannedAndRunningAsk(t *testing.T) {
	for _, running := range []bool{false, true} {
		s, _ := newTestManagerWorkDB(t)
		const id = "ask"
		newWorkTask(t, s, id, "seed", nil)
		if running {
			claimAndDispatch(t, s, id)
			mustWork(t, s, "task_put", map[string]any{"id": id, "expected_version": taskVersionOf(t, s, id), "request_id": "run", "task": map[string]any{"session_id": "worker-1", "title": "Question", "description": "compare result", "completion_criteria": "report", "status": "running"}})
		}
		turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "inspect", "turn": map[string]any{"instruction": "Compare the result"}})["turn"].(map[string]any)
		review := repoApproval()
		open := func(key string, turnID any) (map[string]any, string) {
			tv, bv := taskGuardsOf(t, s, id)
			return workCall(t, s, taskReviewOpenTool, map[string]any{"task_id": id, "turn_id": turnID, "request_id": key, "expected_version": taskVersionOf(t, s, id), "expected_book_version": bv, "expected_turn_version": tv, "review": review})
		}
		if running {
			ctx := context.Background()
			db, err := s.handle(ctx)
			if err != nil {
				t.Fatal(err)
			}
			err = s.workTx(ctx, db, func(tx *sql.Tx) error {
				task, err := loadWorkTask(ctx, tx, id)
				if err != nil {
					return err
				}
				turnID := int64(turn["id"].(float64))
				if checkReviewAskSource(ctx, tx, task, turnID, &workReviewInput{}, false) == nil {
					t.Error("running observation with no decision accepted")
				}
				return checkReviewAskSource(ctx, tx, task, turnID, &workReviewInput{}, true)
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		_, code := open("decision", turn["id"])
		if !running {
			if code != "conflict" {
				t.Errorf("ordinary planned ask: %q", code)
			}
			continue
		}
		if code != "" || taskStatusOf(t, s, id) != "review" {
			t.Fatalf("running decision: %q", code)
		}
		if got := submitRequest(t, workViewHandler(t, s), "submitted", id, "I requested access", nil); got != http.StatusCreated {
			t.Fatalf("submit: %d", got)
		}
		if got := taskStatusOf(t, s, id); got != "planned" {
			t.Fatalf("submitted: %s", got)
		}
		receipt := latestRequestTurn(t, s, id)
		ctx := context.Background()
		db, err := s.handle(ctx)
		if err != nil {
			t.Fatal(err)
		}
		err = s.workTx(ctx, db, func(tx *sql.Tx) error {
			task, err := loadWorkTask(ctx, tx, id)
			if err != nil {
				return err
			}
			asked := workReviewInput{Target: review["target"].(string), Scope: review["scope"].(string), Route: review["route"].(string)}
			if checkReviewAskSource(ctx, tx, task, receipt, &asked, false) == nil {
				t.Error("receipt alone reopened review")
			}
			if err = checkReviewAskSource(ctx, tx, task, receipt, &asked, true); err != nil {
				t.Errorf("official action pending: %v", err)
			}
			asked.Target = "different target"
			if checkReviewAskSource(ctx, tx, task, receipt, &asked, true) == nil {
				t.Error("another review subject reopened")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		_, code = open("unapplied", receipt)
		if code != "" || taskStatusOf(t, s, id) != "review" {
			t.Errorf("unapplied permission re-entry: %q %s", code, taskStatusOf(t, s, id))
		}
	}
}

func TestReviewTurnUnknownViewPages(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	seedStoredStatus(t, s, "a", "paused-v1")
	seedStoredStatus(t, s, "b", "owner-pending")
	newWorkTask(t, s, "known", "seed", nil)
	h := workViewHandler(t, s)
	for _, tc := range []struct{ id, raw, cursor, next string }{{"a", "paused-v1", "", "a"}, {"b", "owner-pending", "a", ""}} {
		single := workViewGet(t, h, managerWorkDBWorkTurnsPath, "task_id="+tc.id)
		var detail struct{ Task workTaskAnswer }
		if json.Unmarshal(single.Body.Bytes(), &detail) != nil || detail.Task.Status != "unknown" || detail.Task.StoredStatus != tc.raw {
			t.Errorf("detail %s: %s", tc.id, single.Body)
		}
		page := workViewGet(t, h, managerWorkDBWorkTasksPath, "status=unknown&limit=1&after_id="+tc.cursor)
		var items struct {
			Tasks []workTaskView
			Next  string `json:"next_cursor"`
		}
		if json.Unmarshal(page.Body.Bytes(), &items) != nil || len(items.Tasks) != 1 || items.Tasks[0].Task.ID != tc.id || items.Tasks[0].Task.StoredStatus != tc.raw || items.Next != tc.next {
			t.Errorf("page %s: %s", tc.id, page.Body)
		}
	}
}

// The transcript observer belongs to the session runtime. Supply its record
// here so a successful comparison cannot be mistaken for a live worker run.
func TestReviewTurnObservedOutcome(t *testing.T) {
	const body = "The comparison is complete."
	text := body
	stamp := "2026-11-30T00:01:00Z"
	seq := int64(7)
	turn := workTurn{TaskID: "task", ID: 3, SessionSeq: &seq, Response: &text, EndedAt: &stamp}
	witness := observedWorkAnswer{taskID: "task", turnID: 3, workerTarget: "worker-a", finalSeq: 7, endSeq: 7, text: body}
	if !matchesObservedWorkAnswer(turn, "worker-a", witness) {
		t.Fatal("matching worker final and end refused")
	}
	for _, change := range []func(*observedWorkAnswer){
		func(o *observedWorkAnswer) { o.endSeq++ }, func(o *observedWorkAnswer) { o.finalSeq++ },
		func(o *observedWorkAnswer) { o.workerTarget = "worker-b" }, func(o *observedWorkAnswer) { o.turnID++ },
		func(o *observedWorkAnswer) { o.taskID = "other" }, func(o *observedWorkAnswer) { o.text = "summary" },
	} {
		other := witness
		change(&other)
		if matchesObservedWorkAnswer(turn, "worker-a", other) {
			t.Fatalf("mismatched worker evidence: %+v", other)
		}
	}
	turn.Response = nil
	turn.Explanation = &text
	if matchesObservedWorkAnswer(turn, "worker-a", witness) {
		t.Fatal("explanation counted as worker final")
	}
	turn.SessionSeq = nil
	parent := observedWorkAnswer{taskID: "task", turnID: 3, parentAuthored: true, text: body}
	if matchesObservedWorkAnswer(turn, "worker-a", parent) {
		t.Fatal("parent explanation used on worker dispatch")
	}
	if matchesObservedWorkAnswer(turn, "", observedWorkAnswer{}) {
		t.Fatal("unattributed direct answer")
	}
	if !matchesObservedWorkAnswer(turn, "", parent) {
		t.Fatal("observed direct answer refused")
	}
	turn.EndedAt = nil
	if matchesObservedWorkAnswer(turn, "", parent) {
		t.Fatal("unfinished direct turn counted as complete")
	}
}

func TestReviewTurnCompletionWaitsForDispatchedResult(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "open-worker"
	newWorkTask(t, s, id, "seed", nil)
	claimAndDispatch(t, s, id)
	put := func(status string) (map[string]any, string) {
		return workCall(t, s, "task_put", map[string]any{"id": id, "request_id": "mark-" + status, "expected_version": taskVersionOf(t, s, id), "task": map[string]any{"session_id": "worker-1", "title": "Worker report", "description": "Collect output", "completion_criteria": "Worker report received", "status": status}})
	}
	if answer, code := put("running"); code != "" {
		t.Fatalf("worker accepted: %v", answer)
	}
	mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "note", "turn": map[string]any{"explanation": "The parent explained the delay.", "ended_at": "2026-11-30T00:01:00Z"}})
	if _, code := put("completed"); code != "conflict" || taskStatusOf(t, s, id) != "running" {
		t.Fatal("an unrelated closed explanation completed the worker's unfinished task")
	}
}

func TestReviewTurnDirectRecord(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "direct-record"
	newWorkTask(t, s, id, "seed", nil)
	if code := submitRequest(t, workViewHandler(t, s), "question", id, "Explain the release dates.", nil); code != http.StatusCreated {
		t.Fatalf("submission: %d", code)
	}
	latest := latestRequestTurn(t, s, id)
	const reply = "The dates are in the release report."
	wantWorkCode(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": latest, "request_id": "direct-reply", "turn": map[string]any{"explanation": reply, "ended_at": "2026-11-30T00:01:00Z"}}, "conflict")
}

// The runner supplies deterministic messages. The agent assigns the ticket,
// bounds the turn's output and ends it; the sidecar independently handles MCP.
func TestReviewTurnPatchUsesWorkerOutput(t *testing.T) {
	const prompt = "Compare the release dates."
	const final = "The release date is Monday."
	for _, tc := range []struct {
		name, text string
		accept     bool
	}{
		{"worker-final", final, true}, {"other-result", "The release date is Tuesday.", false},
		{"progress-only", "Comparing dates", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, parent, monitor := newLaneTestDB(t)
			const id = "worker-output"
			target := "session-worker-output"
			newWorkTask(t, s, id, "seed", map[string]any{"session_id": target})
			turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "instruct", "turn": map[string]any{"instruction": prompt}})["turn"].(map[string]any)
			claimed := mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z"}})
			dispatch := func(state string) {
				mustWork(t, s, "turn_dispatch", map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": state,
					"operation_key": "compare", "operation_target": target, "dispatch_state": state, "claim_token": claimed["claim_token"]})
			}
			runner := newFakeClaudeRunner()
			runner.release = make(chan struct{})
			runner.output = func(_ int, opts runnerOptions) {
				_, err := io.WriteString(opts.Stdout, `{"type":"session_platform.notice","text":"Comparing dates"}
{"type":"item.completed","item":{"type":"agent_message","phase":"final_answer","text":"The release date is Monday."}}
`)
				if err != nil {
					t.Error(err)
				}
			}
			cli := newCodexTestCLI(t, codexSidecar{}, nil)
			cli.task = true
			worker, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
			target = server.URL + "/write"
			s.monitorLane = newMonitorLaneClient(target)
			dispatch("intended")
			queued, denied := laneTool(t, s, parent, laneAskTool, map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "compare", "request": prompt})
			ticket, _ := queued["ticket"].(string)
			if denied != "" || ticket == "" || queued["accepted_seq"] != float64(1) {
				t.Fatalf("worker intake %v %s", queued, denied)
			}

			_ = receiveClaudeRun(t, runner.started)
			running, denied := laneTool(t, s, parent, laneAnswerTool, map[string]any{"ticket": ticket})
			if denied != "" || running["state"] != turnTicketRunning || running["seq"] != float64(1) {
				t.Fatalf("queued worker did not start: %v %v", running, denied)
			}
			close(runner.release)
			waitClaudeIdle(t, worker)
			done, denied := laneTool(t, s, parent, laneAnswerTool, map[string]any{"ticket": ticket})
			if denied != "" || done["ticket"] != ticket || done["state"] != turnTicketDone || done["seq"] != running["seq"] || done["status"] != "ok" {
				t.Fatalf("worker end: %v %v", done, denied)
			}
			scroll, _ := readViaHTTP(t, server, 0)
			if !strings.Contains(scroll, "end seq=1 status=ok") || !strings.Contains(scroll, final) {
				t.Fatalf("read did not return worker output and end: %q", scroll)
			}
			dispatch("dispatched")
			mustWork(t, s, "turn_patch", map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "seq", "turn": map[string]any{"session_seq": running["seq"]}})
			mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "cursor", "record": map[string]any{"owner": "manager", "stage": "collecting", "details": map[string]any{}, "sessions": []any{map[string]any{"id": target, "seq": running["seq"], "end_seq": done["seq"]}}}})
			args := map[string]any{"task_id": id, "turn_id": turn["id"], "request_id": "close", "turn": map[string]any{"ended_at": done["ended_at"], "response": tc.text}}
			fillWorkCASArgs(t, s, "turn_patch", args)
			before := mustWork(t, s, "task_get", map[string]any{"id": id})
			got, rpcError := laneTool(t, s, monitor, "turn_patch", args)
			if rpcError != "" {
				t.Fatal(rpcError)
			}
			after := mustWork(t, s, "task_get", map[string]any{"id": id})
			if tc.accept {
				saved := after["latest_turn"].(map[string]any)
				if got["code"] != nil || saved["response"] != final || saved["ended_at"] != done["ended_at"] {
					t.Fatalf("final/end: %v", got)
				}
			} else if got["code"] != "conflict" || !reflect.DeepEqual(before, after) {
				t.Fatalf("worker text differed; code=%v, record preserved=%v", got["code"], reflect.DeepEqual(before, after))
			}
		})
	}
}

func TestReviewTurnQuestionWritersRequireAnOffer(t *testing.T) {
	for _, tool := range []string{"turn_append", "turn_patch", taskReviewOpenTool} {
		t.Run(tool, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			const id = "decision"
			newWorkTask(t, s, id, "seed", nil)
			turn := mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "inspect", "turn": map[string]any{"instruction": "Compare schedules."}})["turn"].(map[string]any)
			choices := []workChoice{{Label: "직접 입력", RequestText: "자유 입력"}}
			fields := map[string]any{"question": "Which schedule should we use?", "choices": choices}
			args := map[string]any{"task_id": id, "request_id": "ask"}
			switch tool {
			case "turn_append":
				args["turn"] = fields
			case "turn_patch":
				args["turn_id"] = turn["id"]
				args["turn"] = fields
			case taskReviewOpenTool:
				review := repoApproval()
				review["choices"] = choices
				tv, bv := taskGuardsOf(t, s, id)
				args["review"] = review
				args["turn_id"] = turn["id"]
				args["expected_version"] = taskVersionOf(t, s, id)
				args["expected_turn_version"] = tv
				args["expected_book_version"] = bv
			}
			before := mustWork(t, s, "task_get", map[string]any{"id": id})
			wantWorkCode(t, s, tool, args, "invalid_argument")
			after := mustWork(t, s, "task_get", map[string]any{"id": id})
			if !reflect.DeepEqual(before, after) {
				t.Fatal("declined question changed the record")
			}
		})
	}
}

func TestReviewTurnDirectReplyWriterRole(t *testing.T) {
	s, parent, monitor := newLaneTestDB(t)
	const id = "direct-role"
	newWorkTask(t, s, id, "seed", nil)
	if code := submitRequest(t, workViewHandler(t, s), "request", id, "Explain the comparison.", nil); code != http.StatusCreated {
		t.Fatalf("submit: %d", code)
	}
	args := map[string]any{"task_id": id, "turn_id": latestRequestTurn(t, s, id), "request_id": "answer", "turn": map[string]any{"explanation": "The comparison uses Monday's release.", "ended_at": "2026-11-30T00:00:00Z"}}
	fillWorkCASArgs(t, s, "turn_patch", args)
	before := mustWork(t, s, "task_get", map[string]any{"id": id})
	// A selection could move turn_patch, so this lane is refused on the task
	// rather than in front of the arguments, and the refusal is the tool's own
	// (AC-N17, checkDirectWrite). Nothing is selected here, which is the default:
	// this parent writes no task's records.
	refused, denied := laneTool(t, s, parent, "turn_patch", args)
	if denied != "" {
		t.Fatalf("turn_patch was refused on the lane; a selection can move it: %s", denied)
	}
	if refused["code"] != "conflict" || !strings.Contains(refused["error"].(string), directClaimTool) {
		t.Fatalf("paired parent could write on the monitor's lane: %v", refused)
	}
	after := mustWork(t, s, "task_get", map[string]any{"id": id})
	if !reflect.DeepEqual(before, after) {
		t.Fatal("refused writer changed the turn")
	}
	missing, _ := laneTool(t, s, monitor, "turn_patch", args)
	if missing["code"] != "conflict" {
		t.Fatalf("writer's explanation was accepted: %v", missing)
	}
	runner := newFakeClaudeRunner()
	reply := "The comparison uses Monday's release."
	runner.output = func(_ int, opts runnerOptions) {
		binding, err := laneTool(t, s, parent, parentReplyTool, map[string]any{"task_id": id, "turn_id": args["turn_id"]})
		if err != "" || binding["task_id"] != id {
			t.Errorf("parent context %v %s", binding, err)
			return
		}
		event := map[string]any{"type": "item.completed", "item": map[string]any{"type": "mcp_tool_call", "server": "db", "tool": parentReplyTool, "status": "completed", "result": managerWorkDBToolResult(binding, false)}}
		enc := json.NewEncoder(opts.Stdout)
		if err := enc.Encode(event); err != nil {
			t.Error(err)
		}
		if err := enc.Encode(map[string]any{"type": "item.completed", "item": map[string]any{"type": "agent_message", "phase": "final_answer", "text": reply}}); err != nil {
			t.Error(err)
		}
	}
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	agent, server := newCodexTestServer(t, runner, platformDefaultModel, false, t.TempDir(), cli)
	s.parentAgent, _ = newHTTPSchedulerAgent(server.URL, false)
	queued, err := agent.enqueueWithReceipt("Explain the comparison.", false)
	if err != nil {
		t.Fatal(err)
	}
	waitForIdleLane(t, agent)
	final, err := agent.answerTurnTicket(queued.Ticket)
	if err != nil || final.FinalAnswer != reply {
		t.Fatalf("parent utterance %+v %v", final, err)
	}
	args["turn"].(map[string]any)["ended_at"] = final.EndedAt
	args["turn"].(map[string]any)["explanation"] = "Different reply"
	altered, _ := laneTool(t, s, monitor, "turn_patch", args)
	if altered["code"] != "conflict" || !reflect.DeepEqual(before, mustWork(t, s, "task_get", map[string]any{"id": id})) {
		t.Fatalf("altered reply %v", altered)
	}
	args["turn"].(map[string]any)["explanation"] = reply
	got, rpcErr := laneTool(t, s, monitor, "turn_patch", args)
	if rpcErr != "" || got["code"] != nil {
		t.Fatalf("monitor recording the direct reply: %v %v", got, rpcErr)
	}
	turn := got["turn"].(map[string]any)
	if turn["response"] != nil || turn["session_seq"] != nil || turn["explanation"] != "The comparison uses Monday's release." {
		t.Fatalf("recorded direct reply: %v", turn)
	}
}
