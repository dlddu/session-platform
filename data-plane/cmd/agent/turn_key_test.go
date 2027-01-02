package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func keyedWrite(t *testing.T, srv *httptest.Server, key, prompt string, want int) queuedTurnReceipt {
	t.Helper()
	resp, err := http.Post(srv.URL+"/write?turnKey="+url.QueryEscape(key), "text/plain", strings.NewReader(prompt))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		t.Fatalf("keyed write status=%d body=%s, want %d", resp.StatusCode, body, want)
	}
	var receipt queuedTurnReceipt
	if want == http.StatusOK {
		if err := json.Unmarshal(body, &receipt); err != nil {
			t.Fatal(err)
		}
	}
	return receipt
}

func keyedRead(t *testing.T, srv *httptest.Server, key string) turnTicketAnswer {
	t.Helper()
	resp, err := http.Get(srv.URL + "/read?offset=0&turnKey=" + url.QueryEscape(key))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var page struct{ Turn turnTicketAnswer }
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&page) != nil {
		t.Fatalf("keyed read status=%d", resp.StatusCode)
	}
	return page.Turn
}

func runCount(f *fakeClaudeRunner) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.runs)
}

func codexFinal(answer string) func(int, runnerOptions) {
	return func(_ int, opts runnerOptions) {
		line, _ := json.Marshal(map[string]any{"type": "item.completed", "item": map[string]any{"id": "m", "type": "agent_message", "text": answer, "phase": "final_answer"}})
		_, _ = opts.Stdout.Write(append(line, '\n'))
	}
}

func inAnotherRun(t *testing.T) {
	t.Helper()
	before := agentEpoch
	agentEpoch = before + "x"
	t.Cleanup(func() { agentEpoch = before })
}

func TestTurnKeyResendReturnsTheFirstTurn(t *testing.T) {
	runner := newFakeClaudeRunner()
	runner.release = make(chan struct{})
	runner.output = codexFinal("the answer")
	c, srv := newCodexTestServer(t, runner, platformDefaultModel, false, filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))

	if got := keyedRead(t, srv, "turn-1"); got.State != turnTicketAbsent {
		t.Fatalf("unknown key state=%q", got.State)
	}
	first := keyedWrite(t, srv, "turn-1", "do it", http.StatusOK)
	if first.TurnKey != "turn-1" || first.Replayed || first.Ticket == "" || first.AcceptedSeq != 1 {
		t.Fatalf("first receipt = %+v", first)
	}
	<-runner.started
	again := keyedWrite(t, srv, "turn-1", "do it", http.StatusOK)
	if !again.Replayed || again.Ticket != first.Ticket || again.AcceptedSeq != 1 {
		t.Fatalf("resend while running = %+v, want the first receipt", again)
	}
	keyedWrite(t, srv, "turn-1", "something else", http.StatusUnprocessableEntity)
	keyedWrite(t, srv, "not a key", "do it", http.StatusBadRequest)
	if got := keyedRead(t, srv, "turn-1"); got.State != turnTicketRunning || got.TurnKey != "turn-1" || got.Seq != 1 {
		t.Fatalf("running turn = %+v", got)
	}
	close(runner.release)
	waitClaudeIdle(t, c)
	if again = keyedWrite(t, srv, "turn-1", "do it", http.StatusOK); !again.Replayed || again.Ticket != first.Ticket {
		t.Fatalf("resend after the end = %+v", again)
	}
	if got := keyedRead(t, srv, "turn-1"); got.State != turnTicketDone || got.Status != "ok" || got.FinalAnswer != "the answer" || got.EndedAt == "" {
		t.Fatalf("finished turn = %+v", got)
	}
	if n := runCount(runner); n != 1 {
		t.Fatalf("the prompt ran %d times", n)
	}
}

func TestTurnKeySurvivesArchiveAndRestore(t *testing.T) {
	runner := newFakeClaudeRunner()
	runner.output = codexFinal("kept answer")
	c, srv := newCodexTestServer(t, runner, platformDefaultModel, false, filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))
	first := keyedWrite(t, srv, "turn-1", "do it", http.StatusOK)
	<-runner.started
	waitClaudeIdle(t, c)
	var archive bytes.Buffer
	if err := writeStateArchive(&archive, c.stateDir, c.tools.SharedDir, c.out.snapshot()); err != nil {
		t.Fatal(err)
	}

	inAnotherRun(t)
	runner2 := newFakeClaudeRunner()
	_, srv2 := newCodexTestServer(t, runner2, platformDefaultModel, true, filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))
	keyedWrite(t, srv2, "turn-1", "do it", http.StatusServiceUnavailable)
	resp, err := http.Post(srv2.URL+"/restore", "application/x-tar", &archive)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore status=%d", resp.StatusCode)
	}
	if got := keyedRead(t, srv2, "turn-1"); got.State != turnTicketDone || got.Status != "ok" || got.FinalAnswer != "kept answer" || got.Seq != 1 {
		t.Fatalf("restored turn = %+v", got)
	}
	if again := keyedWrite(t, srv2, "turn-1", "do it", http.StatusOK); !again.Replayed || again.Ticket != first.Ticket {
		t.Fatalf("resend after restore = %+v", again)
	}
	if n := runCount(runner2); n != 0 {
		t.Fatalf("a finished turn ran again (%d)", n)
	}
}

func TestTurnKeySettlesWhatTheLastRunLeftOpen(t *testing.T) {
	at := testTurnTime.UTC().Format(time.RFC3339)
	for _, tc := range []struct {
		name, state, scrollback, wantState, wantStatus string
		runsAgain                                      bool
	}{
		{"running, cut", turnTicketRunning, turnOpen(1, "do it") + "partial", turnTicketDone, "canceled", false},
		{"running, ended before the record", turnTicketRunning, turnOpen(1, "do it") + "x\n" + turnClose(1, "ok"), turnTicketDone, "ok", false},
		{"queued, started before the record", turnTicketQueued, turnOpen(1, "do it") + "partial", turnTicketDone, "canceled", false},
		{"queued, never started", turnTicketQueued, "", turnKeyNotStarted, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := filepath.Join(t.TempDir(), "state")
			book := &turnKeyBook{dir: filepath.Join(state, turnKeyDir)}
			record := turnKeyRecord{Key: "turn-1", PromptSHA256: promptDigest("do it"), Ticket: "earlier-1", Seq: 1, State: tc.state, QueuedAt: at}
			if err := book.save(record); err != nil {
				t.Fatal(err)
			}
			if err := book.settle([]byte(tc.scrollback), at); err != nil {
				t.Fatal(err)
			}
			runner := newFakeClaudeRunner()
			c, srv := newCodexTestServer(t, runner, platformDefaultModel, false, state, newCodexTestCLI(t, codexSidecar{}, nil))
			if got := keyedRead(t, srv, "turn-1"); got.State != tc.wantState || got.Status != tc.wantStatus {
				t.Fatalf("settled turn = %+v, want %s/%s", got, tc.wantState, tc.wantStatus)
			}
			again := keyedWrite(t, srv, "turn-1", "do it", http.StatusOK)
			if again.Replayed == tc.runsAgain {
				t.Fatalf("resend = %+v, want runsAgain=%v", again, tc.runsAgain)
			}
			waitClaudeIdle(t, c)
			if n := runCount(runner); (n == 1) != tc.runsAgain {
				t.Fatalf("runs=%d, want runsAgain=%v", n, tc.runsAgain)
			}
		})
	}
}

func TestTurnKeyRefusesAWriteItCannotRecord(t *testing.T) {
	runner := newFakeClaudeRunner()
	c, srv := newCodexTestServer(t, runner, platformDefaultModel, false, filepath.Join(t.TempDir(), "state"), newCodexTestCLI(t, codexSidecar{}, nil))
	if err := os.WriteFile(c.turnKeys.dir, []byte("in the way"), 0o600); err != nil {
		t.Fatal(err)
	}
	keyedWrite(t, srv, "turn-1", "do it", http.StatusInternalServerError)
	waitClaudeIdle(t, c)
	if n := runCount(runner); n != 0 {
		t.Fatalf("an unrecorded turn ran (%d)", n)
	}
	writeViaHTTP(t, srv, "no key", http.StatusOK)
	<-runner.started
	waitClaudeIdle(t, c)
}

func TestTurnKeyKeepsWhatTheTurnUsed(t *testing.T) {
	for name, tc := range map[string]struct {
		lines []string
		err   error
		want  *float64
	}{
		"the run's last total": {lines: []string{
			`{"type":"result","subtype":"success","is_error":false,"result":"started","total_cost_usd":0.25}`,
			`{"type":"result","subtype":"success","is_error":false,"result":"done","total_cost_usd":0.75}`,
		}, want: ptrTo(0.75)},
		"a failed turn": {
			lines: []string{`{"type":"result","subtype":"error_during_execution","is_error":true,"total_cost_usd":0.5}`},
			err:   errors.New("exit status 1"), want: ptrTo(0.5),
		},
		"a run that does not say": {lines: []string{`{"type":"result","subtype":"success","is_error":false,"result":"done"}`}},
	} {
		t.Run(name, func(t *testing.T) {
			runner := newFakeClaudeRunner()
			runner.runErr = func(int) error { return tc.err }
			runner.output = func(_ int, opts runnerOptions) {
				_, _ = io.WriteString(opts.Stdout, strings.Join(tc.lines, "\n")+"\n")
			}
			c, srv := newClaudeTestServer(t, runner, platformDefaultModel, false, nil)
			keyedWrite(t, srv, "turn-1", "do it", http.StatusOK)
			<-runner.started
			waitClaudeIdle(t, c)
			got := keyedRead(t, srv, "turn-1")
			if got.State != turnTicketDone || (got.CostUSD == nil) != (tc.want == nil) || (tc.want != nil && *got.CostUSD != *tc.want) {
				t.Fatalf("turn = %+v, cost %v", got, got.CostUSD)
			}
			if record, _, err := c.turnKeys.load("turn-1"); err != nil || (record.CostUSD == nil) != (tc.want == nil) {
				t.Errorf("record = %+v, %v", record, err)
			}
		})
	}
}

func ptrTo(v float64) *float64 { return &v }
