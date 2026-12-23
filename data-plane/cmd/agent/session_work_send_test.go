package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sendBench is a manager work DB wired to one real worker server through the
// real sidecar proxy, with a gateway in between that can lose a reply.
type sendBench struct {
	t       *testing.T
	s       *managerWorkDB
	dir     string
	state   string
	runner  *fakeClaudeRunner
	worker  *claudeWorkload
	workers map[string]string
	gateway *httptest.Server
	// fail answers a call instead of, or after, passing it on.
	fail func(tool string) (forward, reply bool)
	// noKeys strips the key on the way, the way an image without keys ignores it.
	noKeys bool
	wrote  map[string]any
	token  any
	turn   any
}

func newSendBench(t *testing.T, answer string) *sendBench {
	t.Helper()
	b := &sendBench{t: t, dir: t.TempDir(), state: filepath.Join(t.TempDir(), "state"), workers: map[string]string{}}
	b.fail = func(string) (bool, bool) { return true, true }
	b.startWorker(answer)
	proxy := workerGateway(t, b.workers)
	b.gateway = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var call struct {
			Params struct {
				Name      string
				Arguments map[string]any
			}
			ID int
		}
		_ = json.Unmarshal(body, &call)
		forward, reply := b.fail(call.Params.Name)
		if call.Params.Name == "session_write" {
			b.wrote = call.Params.Arguments
		}
		if b.noKeys {
			delete(call.Params.Arguments, turnKeyParam)
			body, _ = json.Marshal(map[string]any{"id": call.ID, "method": "tools/call", "params": map[string]any{"name": call.Params.Name, "arguments": call.Params.Arguments}})
		}
		out := httptest.NewRecorder()
		if forward {
			req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			proxy.ServeHTTP(out, req)
		}
		if !reply {
			http.Error(w, "connection closed", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", out.Header().Get("Content-Type"))
		w.WriteHeader(out.Code)
		_, _ = w.Write(out.Body.Bytes())
	}))
	t.Cleanup(b.gateway.Close)
	b.openManager()
	newWorkTask(t, b.s, "task", "create", map[string]any{"session_id": "worker"})
	b.turn = b.call("turn_append", map[string]any{"task_id": "task", "request_id": "append", "turn": map[string]any{"instruction": "do it"}})["turn"].(map[string]any)["id"]
	b.token = b.call("turn_patch", map[string]any{"task_id": "task", "turn_id": b.turn, "request_id": "take", "turn": map[string]any{"started_at": "2026-12-17T00:00:00Z"}})["claim_token"]
	return b
}

func workRefusal(got map[string]any) string {
	raw, _ := json.Marshal(got)
	return string(raw)
}

func (b *sendBench) startWorker(answer string) {
	b.t.Helper()
	b.runner = newFakeClaudeRunner()
	b.runner.output = codexFinal(answer)
	worker, server := newCodexTestServer(b.t, b.runner, platformDefaultModel, false, b.state, newCodexTestCLI(b.t, codexSidecar{}, nil))
	b.worker, b.workers["worker"] = worker, server.URL
}

func (b *sendBench) openManager() {
	b.t.Helper()
	if b.s != nil {
		b.s.Close()
	}
	s, err := newManagerWorkDB(b.dir, false, testLogger())
	if err != nil {
		b.t.Fatal(err)
	}
	s.workerEndpoint = b.gateway.URL
	b.s = s
	b.t.Cleanup(func() { s.Close() })
}

func (b *sendBench) call(name string, args map[string]any) map[string]any {
	b.t.Helper()
	fillWorkCASArgs(b.t, b.s, name, args)
	return mustWork(b.t, b.s, name, args)
}

func (b *sendBench) intend(key string) {
	b.t.Helper()
	b.call("turn_dispatch", map[string]any{"task_id": "task", "turn_id": b.turn, "request_id": "dispatch-" + key, "dispatch_state": dispatchIntended,
		"operation_target": "worker", "operation_key": key, "claim_token": b.token})
}

func (b *sendBench) send() (map[string]any, string) {
	b.t.Helper()
	return workCall(b.t, b.s, turnSendTool, map[string]any{"task_id": "task", "turn_id": b.turn, "claim_token": b.token})
}

func (b *sendBench) mustSend() map[string]any {
	b.t.Helper()
	got, code := b.send()
	if code != "" {
		b.t.Fatalf("send: %s %v", code, got["error"])
	}
	return got
}

func (b *sendBench) collect(close bool) (map[string]any, string) {
	b.t.Helper()
	return workCall(b.t, b.s, turnCollectTool, map[string]any{"task_id": "task", "turn_id": b.turn, "close": close})
}

func (b *sendBench) finishRun() {
	b.t.Helper()
	<-b.runner.started
	waitClaudeIdle(b.t, b.worker)
}

func (b *sendBench) record() {
	b.t.Helper()
	if err := b.s.recordTurnResults(context.Background(), map[string]time.Time{}, time.Now()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *sendBench) row() map[string]any {
	b.t.Helper()
	return workRow(b.t, b.s, `SELECT t.session_seq,t.response,t.ended_at,a.ticket,a.turn_key,a.worker_ended_at,a.dispatch_state
	 FROM sp_work_turns t JOIN sp_work_turn_admin a ON a.turn_id=t.id WHERE t.id=?`, b.turn)
}

// The reply to the first write is lost after the worker took it: the failure
// that left turn 754 without a receipt.
func TestALostReplyLeavesTheTurnWithItsReceiptAndOneRun(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.intend("op")
	b.fail = func(tool string) (bool, bool) { return true, tool != "session_write" }
	got := b.mustSend()
	if got["collected"] != collectedAccepted || got["ticket"] == "" || got["replayed"] != true {
		t.Fatalf("send = %v, want the receipt the worker had issued", got)
	}
	b.fail = func(string) (bool, bool) { return true, true }
	if again := b.mustSend(); again["ticket"] != got["ticket"] || again["replayed"] != true {
		t.Fatalf("second send = %v, want the same receipt", again)
	}
	b.finishRun()
	if n := runCount(b.runner); n != 1 {
		t.Fatalf("the instruction ran %d times", n)
	}
	if row := b.row(); row["dispatch_state"] != workDispatchStateDispatched {
		t.Fatalf("dispatch record = %v", row)
	}
}

func TestASendThatNeverLandedIsSafeToRepeat(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.intend("op")
	b.fail = func(tool string) (bool, bool) { return tool != "session_write", tool != "session_write" }
	if got, code := b.send(); code != "conflict" || !strings.Contains(workRefusal(got), "has not taken the turn") {
		t.Fatalf("send = %v %v", code, got)
	}
	b.fail = func(string) (bool, bool) { return false, false }
	if got, code := b.send(); code != "conflict" || !strings.Contains(workRefusal(got), "runs only once") {
		t.Fatalf("send with the worker unreachable = %v %v", code, got)
	}
	b.fail = func(string) (bool, bool) { return true, true }
	if got := b.mustSend(); got["replayed"] != false {
		t.Fatalf("send = %v, want a first receipt", got)
	}
	b.finishRun()
}

// Either side restarting is what lost the receipts of 17 turns: the manager's
// index lived in memory, and a ticket is only good in the run that issued it.
func TestAResultIsRecordedAfterBothSidesRestart(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.intend("op")
	b.mustSend()
	b.finishRun()
	b.openManager()
	inAnotherRun(t)
	b.startWorker("must not run")

	sent := b.row()
	direct := directReceipt{Worker: "worker", Ticket: sent["ticket"].(string), Seq: 1, Key: sent["turn_key"].(string)}
	if answer, err := readDirectTicket(context.Background(), b.gateway.URL, direct); err != nil || answer.State != turnTicketDone || answer.FinalAnswer != "the answer" {
		t.Fatalf("direct read by key = %+v, %v", answer, err)
	}

	b.record()
	row := b.row()
	if row["response"] != "the answer" || row["worker_ended_at"] == nil || row["ended_at"] != nil {
		t.Fatalf("recorded turn = %v, want the answer on a turn still open", row)
	}
	b.fail = func(string) (bool, bool) { return false, false }
	got, code := b.collect(true)
	if code != "" || got["collected"] != collectedClosed || got["turn"].(map[string]any)["ended_at"] != row["worker_ended_at"] {
		t.Fatalf("collect = %v %v, want it closed from the record alone", code, got)
	}
	if n := runCount(b.runner); n != 0 {
		t.Fatalf("a finished turn ran again (%d)", n)
	}
}

func TestCollectReadsASentTurnByItsKey(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.runner.release = make(chan struct{})
	b.intend("op")
	b.mustSend()
	b.openManager()
	if _, code := b.collect(true); code != "conflict" {
		t.Fatalf("closing a running turn = %q", code)
	}
	if got, code := b.collect(false); code != "" || got["collected"] != collectedAccepted {
		t.Fatalf("collect while running = %v %v", code, got)
	}
	b.record()
	if row := b.row(); row["worker_ended_at"] != nil {
		t.Fatalf("a running turn was recorded as ended: %v", row)
	}
	close(b.runner.release)
	b.finishRun()
	if got, code := b.collect(true); code != "" || got["collected"] != collectedClosed || got["turn"].(map[string]any)["response"] != "the answer" {
		t.Fatalf("collect = %v %v", code, got)
	}
}

func TestAFailedTurnIsRecordedAndCanBeClosed(t *testing.T) {
	b := newSendBench(t, "")
	b.runner.output = nil
	b.runner.runErr = func(int) error { return errors.New("weekly limit") }
	b.intend("op")
	b.mustSend()
	b.finishRun()
	b.record()
	if row := b.row(); row["worker_ended_at"] == nil || row["response"] != nil || row["ended_at"] != nil {
		t.Fatalf("recorded failure = %v, want its end and no response", row)
	}
	got, code := b.collect(false)
	if code != "" || got["collected"] != collectedFailed || got["worker_status"] != "error" {
		t.Fatalf("collect = %v %v", code, got)
	}
	for range 2 {
		got, code = b.collect(true)
		turn, _ := got["turn"].(map[string]any)
		if code != "" || got["collected"] != collectedFailed || turn["ended_at"] == nil || turn["response"] != nil {
			t.Fatalf("close = %v %v, want it ended with no response", code, got)
		}
	}
}

func TestATurnDroppedBeforeItRanIsSentAgain(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.runner.release = make(chan struct{})
	if _, err := b.worker.enqueueWithReceipt("in front", false); err != nil {
		t.Fatal(err)
	}
	<-b.runner.started
	b.intend("op")
	first := b.mustSend()
	// The pod goes with the prompt still queued behind another one.
	inAnotherRun(t)
	b.startWorker("the answer")
	if got, code := b.collect(false); code != "conflict" || !strings.Contains(workRefusal(got), "nothing ran") {
		t.Fatalf("collect = %v %v", code, got)
	}
	again := b.mustSend()
	if again["replayed"] != false || again["ticket"] == first["ticket"] {
		t.Fatalf("send after the drop = %v, want a new receipt", again)
	}
	b.finishRun()
	if got, code := b.collect(true); code != "" || got["collected"] != collectedClosed {
		t.Fatalf("collect = %v %v", code, got)
	}
}

func TestATurnTheWorkerNoLongerHasIsClosedAsLost(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.intend("op")
	b.mustSend()
	b.finishRun()
	inAnotherRun(t)
	b.state = filepath.Join(t.TempDir(), "older")
	b.startWorker("must not run")

	b.record()
	if _, code := b.collect(false); code != "conflict" {
		t.Fatalf("collect = %q, want a conflict that names the loss", code)
	}
	if got := b.mustSend(); got["replayed"] != true {
		t.Fatalf("send = %v, want no second run", got)
	}
	got, code := b.collect(true)
	turn, _ := got["turn"].(map[string]any)
	if code != "" || got["collected"] != collectedLost || turn["ended_at"] == nil || turn["response"] != nil {
		t.Fatalf("close = %v %v", code, got)
	}
	if n := runCount(b.runner); n != 0 {
		t.Fatalf("a lost turn ran again (%d)", n)
	}
}

// Turns 882 and 958: the write was refused, another turn did the work, and the
// request stayed open because only sending it again could close it.
func TestATurnTheWorkerNeverTookIsClosedAsUndelivered(t *testing.T) {
	b := newSendBench(t, "must not run")
	b.call("turn_patch", map[string]any{"task_id": "task", "turn_id": b.turn, "request_id": "ask", "turn": map[string]any{"request": "merge it"}})
	b.intend("op")
	b.fail = func(tool string) (bool, bool) { return tool != "session_write", tool != "session_write" }
	if _, code := b.send(); code != "conflict" {
		t.Fatalf("send = %q, want the write refused", code)
	}
	b.fail = func(string) (bool, bool) { return true, true }

	if got, code := b.collect(false); code != "conflict" || !strings.Contains(workRefusal(got), "close=true") {
		t.Fatalf("collect = %v %v, want both ways on named", code, got)
	}
	if got, code := b.collect(true); code != "conflict" || !strings.Contains(workRefusal(got), "explanation") {
		t.Fatalf("closing an unexplained request = %v %v", code, got)
	}
	b.call("turn_patch", map[string]any{"task_id": "task", "turn_id": b.turn, "request_id": "why", "turn": map[string]any{"explanation": "turn 2 did it"}})

	var version any
	for i := range 2 {
		got, code := b.collect(true)
		turn, _ := got["turn"].(map[string]any)
		if code != "" || got["collected"] != collectedUndelivered || got["ticket"] != "" || turn["ended_at"] == nil || turn["response"] != nil {
			t.Fatalf("close = %v %v, want it ended with no receipt and no response", code, got)
		}
		if i == 1 && got["turn_version"] != version {
			t.Fatalf("closing again moved turn_version from %v to %v", version, got["turn_version"])
		}
		version = got["turn_version"]
	}
	if open := workRow(t, b.s, "SELECT count(*) AS n FROM sp_work_turns WHERE request IS NOT NULL AND ended_at IS NULL"); open["n"] != int64(0) {
		t.Fatalf("open requests = %v, want none holding the task open", open)
	}
	if _, code := b.send(); code != "conflict" {
		t.Fatalf("send after the close = %q, want a refusal", code)
	}
	if n := runCount(b.runner); n != 0 {
		t.Fatalf("an undelivered turn ran (%d)", n)
	}
}

func TestAnUnconfirmedTurnStaysOpenUntilTheWorkerSaysItHasNone(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.intend("op")
	taken := false
	b.fail = func(tool string) (bool, bool) {
		forward := tool == "session_write" && !taken
		taken = taken || forward
		return forward, false
	}
	if _, code := b.send(); code != "conflict" {
		t.Fatalf("send = %q, want the reply lost", code)
	}
	if got, code := b.collect(true); code != "conflict" || !strings.Contains(workRefusal(got), "could not be asked") {
		t.Fatalf("close with the worker unreachable = %v %v", code, got)
	}
	b.fail = func(string) (bool, bool) { return true, true }
	if got, code := b.collect(true); code != "conflict" || !strings.Contains(workRefusal(got), "has this turn") {
		t.Fatalf("close of a turn the worker took = %v %v", code, got)
	}
	if row := b.row(); row["ended_at"] != nil {
		t.Fatalf("turn = %v, want it still open", row)
	}
	if got := b.mustSend(); got["replayed"] != true {
		t.Fatalf("send = %v, want the first receipt", got)
	}
	b.finishRun()
	if n := runCount(b.runner); n != 1 {
		t.Fatalf("the instruction ran %d times", n)
	}
}

func TestAWorkerWithoutKeysIsNotSentToTwice(t *testing.T) {
	b := newSendBench(t, "the answer")
	b.noKeys = true
	b.intend("op")
	b.fail = func(tool string) (bool, bool) { return true, tool != "session_write" }
	got, code := b.send()
	if code != "conflict" || !strings.Contains(workRefusal(got), "could run it twice") {
		t.Fatalf("lost reply from an old image = %v %v", code, got)
	}
	b.finishRun()

	b = newSendBench(t, "the answer")
	b.noKeys = true
	b.intend("op")
	if got := b.mustSend(); got["turn_key"] != nil || got["ticket"] == "" {
		t.Fatalf("send to an old image = %v, want a receipt and no key", got)
	}
	if _, code := b.send(); code != "conflict" {
		t.Fatalf("second send to an old image = %q, want a refusal", code)
	}
	b.finishRun()
	if n := runCount(b.runner); n != 1 {
		t.Fatalf("the instruction ran %d times", n)
	}
}

// A turn whose tool calls a person decides must not go out as one that runs
// them on its own.
func TestSendCarriesTheAskForToolApprovals(t *testing.T) {
	for _, ask := range []bool{true, false} {
		b := newSendBench(t, "the answer")
		b.intend("op")
		args := map[string]any{"task_id": "task", "turn_id": b.turn, "claim_token": b.token}
		if ask {
			args["tool_approvals"] = true
		}
		mustWork(t, b.s, turnSendTool, args)
		if got, named := b.wrote["toolApprovals"]; named != ask || (ask && got != true) {
			t.Fatalf("tool_approvals=%v wrote %v", ask, b.wrote)
		}
		b.finishRun()
	}
}

func TestSendRefusesWhatItCannotStandBehind(t *testing.T) {
	b := newSendBench(t, "the answer")
	if _, code := b.send(); code != "conflict" {
		t.Fatalf("send with nothing intended = %q", code)
	}
	b.intend("op")
	if _, code := workCall(t, b.s, turnSendTool, map[string]any{"task_id": "task", "turn_id": b.turn, "claim_token": "someone-else"}); code != "conflict" {
		t.Fatalf("send under another token = %q", code)
	}
	b.call("turn_dispatch", map[string]any{"task_id": "task", "turn_id": b.turn, "request_id": "by-hand", "dispatch_state": dispatchDispatched,
		"operation_target": "worker", "operation_key": "op", "claim_token": b.token})
	if got, code := b.send(); code != "conflict" || !strings.Contains(workRefusal(got), "session_write") {
		t.Fatalf("send after a session_write = %v %v", code, got)
	}
	if n := runCount(b.runner); n != 0 {
		t.Fatalf("a refused send ran (%d)", n)
	}

	lane, parent, monitor := newLaneTestDB(t)
	seedDirectTask(t, lane, monitor, "task-a")
	lane.workerEndpoint = b.gateway.URL
	if _, code := directWork(t, lane, parent, turnSendTool, map[string]any{"task_id": "task-a", "turn_id": 1, "claim_token": "x"}); code != "conflict" {
		t.Fatalf("the parent sending for an unselected task = %q", code)
	}
}
