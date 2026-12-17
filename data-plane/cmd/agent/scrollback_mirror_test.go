package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newMirroredClaudeServer is newClaudeTestServerAt with the scrollback mirror
// on, as every workload of a real pod has it. Two calls on the same stateDir
// are two containers of one pod: the second starts where the first left its
// state directory and its mirror.
func newMirroredClaudeServer(t *testing.T, runner commandRunner, restoreMode bool, stateDir string, limit int) (*claudeWorkload, *httptest.Server) {
	t.Helper()
	c, err := newClaudeWorkload(claudeConfig{
		StateDir:        stateDir,
		Model:           "claude-mirror",
		Binary:          defaultClaudeRunnerBinary,
		RestoreMode:     restoreMode,
		Runner:          runner,
		Logger:          testLogger(),
		ScrollbackLimit: limit,
		Tools:           toolSurface{Plugins: []string{testClaudePlugin}},
		ScrollbackFile:  scrollbackMirrorPath(stateDir),
	})
	if err != nil {
		t.Fatalf("new claude workload: %v", err)
	}
	c.now = func() time.Time { return testTurnTime }
	srv := httptest.NewServer(routes(testLogger(), &agent{claude: c}))
	t.Cleanup(func() {
		srv.Close()
		c.Close()
	})
	return c, srv
}

func answering(text string) *fakeClaudeRunner {
	runner := newFakeClaudeRunner()
	runner.output = func(_ int, opts runnerOptions) {
		_, _ = io.WriteString(opts.Stdout, text+"\n")
	}
	return runner
}

func mirrorBytes(t *testing.T, stateDir string) []byte {
	t.Helper()
	data, err := os.ReadFile(scrollbackMirrorPath(stateDir))
	if err != nil {
		t.Fatalf("read the scrollback mirror: %v", err)
	}
	return data
}

// The incident this exists for (2026-12-04): a codex chat container was
// OOM-killed and restarted inside its pod. The new process began with an empty
// scrollback and numbered its turns from 1 again, so the chat's reader, holding
// a cursor past the new end, never saw its next turn begin. With the mirror the
// restarted container comes back with the same bytes and carries the numbering
// on: the cursor it handed out still means the same place.
func TestClaudeScrollbackSurvivesAContainerRestart(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "state")
	c1, srv1 := newMirroredClaudeServer(t, answering("first answer"), false, stateDir, 0)
	writeViaHTTP(t, srv1, "first", http.StatusOK)
	waitClaudeIdle(t, c1)
	before, cursor := readViaHTTP(t, srv1, 0)
	if got := mirrorBytes(t, stateDir); string(got) != before {
		t.Fatalf("mirror = %q, want the scrollback %q", got, before)
	}
	srv1.Close()
	c1.Close()

	c2, srv2 := newMirroredClaudeServer(t, answering("second answer"), false, stateDir, 0)
	if after, next := readViaHTTP(t, srv2, 0); after != before || next != cursor {
		t.Fatalf("after the restart read(0) = %q next=%d, want %q next=%d", after, next, before, cursor)
	}
	writeViaHTTP(t, srv2, "second", http.StatusOK)
	waitClaudeIdle(t, c2)
	want := turnOpen(2, "second") + "second answer\n" + turnClose(2, "ok")
	if delta, _ := readViaHTTP(t, srv2, cursor); delta != want {
		t.Fatalf("read from the pre-restart cursor = %q, want the next turn numbered on %q", delta, want)
	}
	if got, full := mirrorBytes(t, stateDir), before+want; string(got) != full {
		t.Fatalf("mirror after the restart = %q, want %q", got, full)
	}
}

// The same restart after a restore — the incident's own order: the pod was
// restored from an archive, then its container restarted. The restore rewrote
// the mirror with the archive's scrollback, so the restart resumes that too.
func TestClaudeScrollbackSurvivesAContainerRestartAfterARestore(t *testing.T) {
	c0, srv0 := newClaudeTestServer(t, answering("archived answer"), "claude-mirror", false, nil)
	writeViaHTTP(t, srv0, "archived", http.StatusOK)
	waitClaudeIdle(t, c0)
	archived, _ := readViaHTTP(t, srv0, 0)
	var archive bytes.Buffer
	if err := writeStateArchive(&archive, c0.stateDir, c0.tools.SharedDir, []byte(archived)); err != nil {
		t.Fatal(err)
	}

	stateDir := filepath.Join(t.TempDir(), "restored-state")
	c1, srv1 := newMirroredClaudeServer(t, answering("restored answer"), true, stateDir, 0)
	resp, err := http.Post(srv1.URL+"/restore", "application/x-tar", &archive)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore status=%d", resp.StatusCode)
	}
	if got := mirrorBytes(t, stateDir); string(got) != archived {
		t.Fatalf("mirror after the restore = %q, want the archive's scrollback %q", got, archived)
	}
	writeViaHTTP(t, srv1, "restored", http.StatusOK)
	waitClaudeIdle(t, c1)
	before, cursor := readViaHTTP(t, srv1, 0)
	srv1.Close()
	c1.Close()

	_, srv2 := newMirroredClaudeServer(t, answering("unused"), true, stateDir, 0)
	if after, next := readViaHTTP(t, srv2, 0); after != before || next != cursor {
		t.Fatalf("after the restart read(0) = %q next=%d, want %q next=%d", after, next, before, cursor)
	}
}

// A container that died inside a turn leaves that turn open in the mirror.
// Nothing runs it any more, so the restart closes it as canceled — as a
// restore does with an archive cut mid-turn — and the next turn takes the
// number after it.
func TestClaudeScrollbackResumeClosesATurnTheContainerDiedIn(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "state")
	left := turnOpen(1, "first") + "first answer\n" + turnClose(1, "ok") + turnOpen(2, "second") + "partial"
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scrollbackMirrorPath(stateDir), []byte(left), 0o600); err != nil {
		t.Fatal(err)
	}

	c, srv := newMirroredClaudeServer(t, answering("third answer"), false, stateDir, 0)
	full, cursor := readViaHTTP(t, srv, 0)
	if !strings.HasPrefix(full, left+"\n") || !strings.Contains(full[len(left):], "end seq=2 status=canceled") {
		t.Fatalf("resumed scrollback = %q, want what was left with turn 2 closed as canceled", full)
	}
	writeViaHTTP(t, srv, "third", http.StatusOK)
	waitClaudeIdle(t, c)
	if delta, _ := readViaHTTP(t, srv, cursor); delta != turnOpen(3, "third")+"third answer\n"+turnClose(3, "ok") {
		t.Fatalf("next turn = %q, want seq 3", delta)
	}
}

// A mirror that cannot be trusted is not resumed: the container starts empty,
// as it did before there was a mirror, and the file starts over with it.
func TestClaudeScrollbackMirrorOverTheLimitStartsEmpty(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	limit := len(claudeOutputLimitMarker) + 64
	if err := os.WriteFile(scrollbackMirrorPath(stateDir), bytes.Repeat([]byte("x"), limit+1), 0o600); err != nil {
		t.Fatal(err)
	}

	_, srv := newMirroredClaudeServer(t, answering("unused"), false, stateDir, limit)
	if full, next := readViaHTTP(t, srv, 0); full != "" || next != 0 {
		t.Fatalf("scrollback = %q next=%d, want empty", full, next)
	}
	if got := mirrorBytes(t, stateDir); len(got) != 0 {
		t.Fatalf("mirror = %d bytes, want it started over empty", len(got))
	}
}

// A write the mirror could not take stops it and takes the file away: a
// restart then starts empty rather than resuming a copy that is missing bytes
// a reader was already given. The scrollback itself carries on.
func TestScrollbackMirrorThatFailsIsRemoved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state"+scrollbackMirrorSuffix)
	var b scrollback
	b.Append([]byte("before "))
	var failed error
	if err := b.mirrorTo(path, false, func(err error) { failed = err }); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "before " {
		t.Fatalf("mirror = %q, want what the scrollback held when mirroring began", got)
	}
	_ = b.mirror.file.Close() // the next write fails

	b.Append([]byte("after"))
	if failed == nil {
		t.Fatal("the failed write was not reported")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("mirror still on disk after a failed write: %v", err)
	}
	if got, _ := b.Since(0); string(got) != "before after" {
		t.Fatalf("scrollback = %q, want it to carry on without the mirror", got)
	}
	b.Append([]byte("!")) // no mirror left to write to, and nothing reported again
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a stopped mirror came back: %v", err)
	}
}
