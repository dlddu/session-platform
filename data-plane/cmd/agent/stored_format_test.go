package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Constraint C2 (docs/constraints.md): an archive an earlier image wrote is
// still restored by this one, so a frozen session wakes up with its files.
// The fixtures under testdata/formats are archives main 83268d2 wrote on the
// day in their names. Never regenerate or delete a fixture: a new layout adds a
// new one beside it.
func TestStoredStateArchivesStillRestore(t *testing.T) {
	read := func(t *testing.T, path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	restore := func(t *testing.T, fixture, sharedDir string, validate func(string) error) (string, string) {
		t.Helper()
		f, err := os.Open(filepath.Join("testdata", "formats", fixture))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		stateDir := filepath.Join(t.TempDir(), "state")
		scrollback, err := restoreStateArchive(f, stateDir, sharedDir, validate)
		if err != nil {
			t.Fatalf("restore %s: %v", fixture, err)
		}
		return stateDir, string(scrollback)
	}

	// A shell archive: no shared volume, a private file, an empty directory
	// and a symlink inside the tree.
	t.Run("shell", func(t *testing.T) {
		state, scrollback := restore(t, "shell-state-2026-12-13.tar", "", validateRestoredShellState)
		if scrollback != "$ echo hi\nhi\n" {
			t.Errorf("scrollback = %q", scrollback)
		}
		if got := read(t, filepath.Join(state, "home", ".bashrc")); got != "export PS1='$ '\n" {
			t.Errorf(".bashrc = %q", got)
		}
		notes := filepath.Join(state, "home", "work", "notes.txt")
		if got := read(t, notes); got != "fixture notes\n" {
			t.Errorf("notes.txt = %q", got)
		}
		if info, err := os.Stat(notes); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("notes.txt mode = %v, %v; want 0600", info.Mode().Perm(), err)
		}
		if link, err := os.Readlink(filepath.Join(state, "home", "link")); err != nil || link != "work/notes.txt" {
			t.Errorf("link = %q, %v", link, err)
		}
		if info, err := os.Stat(filepath.Join(state, "home", "empty")); err != nil || !info.IsDir() {
			t.Errorf("empty dir: %v", err)
		}
	})

	// The same archive restored by a workload that now mounts a shared volume:
	// archives written before the shared root existed stay valid (AC-F5).
	t.Run("shell into a shared mount", func(t *testing.T) {
		shared := t.TempDir()
		restore(t, "shell-state-2026-12-13.tar", shared, validateRestoredShellState)
	})

	// An agent archive: workspace, home, the runtime state file and the
	// session's shared volume.
	t.Run("agent", func(t *testing.T) {
		shared := t.TempDir()
		state, scrollback := restore(t, "agent-state-2026-12-13.tar", shared, validateRestoredAgentState)
		if scrollback != "{\"type\":\"turn\"}\n" {
			t.Errorf("scrollback = %q", scrollback)
		}
		if got := read(t, filepath.Join(state, "workspace", "README.md")); got != "# fixture\n" {
			t.Errorf("README.md = %q", got)
		}
		if got := read(t, filepath.Join(state, "home", ".config", "tool.json")); got != "{\"a\":1}\n" {
			t.Errorf("tool.json = %q", got)
		}
		hasRun, err := loadRequiredClaudeRuntimeState(state)
		if err != nil || !hasRun {
			t.Errorf("runtime state = %v, %v; want hasRun", hasRun, err)
		}
		if got := read(t, filepath.Join(shared, "handoff.md")); got != "shared note\n" {
			t.Errorf("shared handoff.md = %q", got)
		}
	})
}

// Constraint C2: the manager work database an earlier image wrote on a slot is
// still served by this one. The slot outlives the image — it sits on a shared
// volume while sessions come and go — and migrateWork answers an unknown or
// colliding schema with a refusal, so a change that forgets the version it
// last wrote fails every work call on every slot that image touched. The
// fixture is the database file main 5a7a60c wrote at schema version 9 on the
// day in its name: a planned, a running and a completed task, the running one
// with its dispatched turn. Never regenerate or delete it; a new version adds a
// new fixture beside it.
func TestStoredManagerWorkDatabaseStillServes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "formats", "manager-work-2026-12-13.db"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, managerWorkDBFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	task := func(id, status, title, updated string, version float64) map[string]any {
		return map[string]any{
			"id": id, "status": status, "title": title, "version": version,
			"session_id": "worker-1", "description": "목적과 요구", "completion_criteria": "PR 이 머지되면 끝",
			"created_at": "2026-12-13T02:48:59Z", "updated_at": updated,
		}
	}
	list := mustWork(t, s, "task_list", map[string]any{})
	want := []any{
		task("task-completed", "completed", "끝난 작업", "2026-12-13T02:49:00Z", 3),
		task("task-planned", "planned", "계획된 작업", "2026-12-13T02:48:59Z", 1),
		task("task-running", "running", "진행 중 작업", "2026-12-13T02:48:59Z", 2),
	}
	if !reflect.DeepEqual(list["tasks"], want) {
		t.Errorf("task_list tasks =\n%v\nwant\n%v", list["tasks"], want)
	}

	turns := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-running"})
	if turns["turn_version"] != float64(6) {
		t.Errorf("turn_version = %v, want 6", turns["turn_version"])
	}
	got, _ := turns["turns"].([]any)
	if len(got) != 1 {
		t.Fatalf("turns = %v, want one", turns["turns"])
	}
	turn := got[0].(map[string]any)
	for field, value := range map[string]any{
		"id":           float64(1),
		"task_id":      "task-running",
		"session_seq":  float64(1),
		"instruction":  "이 작업을 세션에 맡긴다",
		"requested_at": "2026-12-13T02:48:59Z",
		"started_at":   "2026-11-30T00:00:00Z",
		"response":     "검증 결과: 이 작업을 세션에 맡긴다\nhttps://github.com/dlddu/session-platform/pull/290 merged at 2026-11-30T12:25:07Z, commit 14db6c3e447873620605c04579d8755ce16f2371",
	} {
		if !reflect.DeepEqual(turn[field], value) {
			t.Errorf("turn %s = %#v, want %#v", field, turn[field], value)
		}
	}

	// This file kept its write replies in sp_work_receipts (version 9). Opened
	// now, they are sp_work_write_replies and still answer: req-1 created
	// task-planned, so the same id with other arguments is a conflict rather
	// than a second write (manager work DB write idempotency).
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_write_replies")["n"]; n != int64(16) {
		t.Errorf("write replies = %v, want the 16 the file holds", n)
	}
	wantWorkCode(t, s, "task_delete", map[string]any{"id": "task-planned", "request_id": "req-1", "expected_version": 1}, "conflict")
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_tasks WHERE id='task-planned'")["n"]; n != int64(1) {
		t.Errorf("the replayed id deleted task-planned")
	}
}

// The same database at schema version 10, written by main db86df3 on the day in
// its name: a planned task, a task in review whose worker turn was dispatched
// and collected, the write replies of those writes under their version 10 name
// (sp_work_write_replies), and the monitor's reclaim of that worker's pod
// (sp_work_reclaim_claims). Never regenerate or delete it; a new version adds a
// new fixture beside it.
func TestStoredManagerWorkDatabaseV10StillServes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "formats", "manager-work-2026-12-13-v10.db"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, managerWorkDBFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	list := mustWork(t, s, "task_list", map[string]any{})
	tasks, _ := list["tasks"].([]any)
	got := map[string][2]any{}
	for _, item := range tasks {
		task := item.(map[string]any)
		got[task["id"].(string)] = [2]any{task["status"], task["version"]}
	}
	want := map[string][2]any{"task-planned": {"planned", float64(1)}, "task-review": {"review", float64(3)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("task_list = %v, want %v", got, want)
	}

	// The write replies still answer: req-planned created task-planned, so the
	// same id with other arguments is a conflict rather than a second write.
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_write_replies")["n"]; n != int64(9) {
		t.Errorf("write replies = %v, want the 9 the file holds", n)
	}
	wantWorkCode(t, s, "task_delete", map[string]any{"id": "task-planned", "request_id": "req-planned", "expected_version": 1}, "conflict")

	// The reclaim claim still stands: the same pod answers with its recorded
	// outcome and calls nothing (no control plane is configured here), and the
	// same UID under other coordinates is refused.
	t.Setenv(sessionIDEnv, "")
	target := monitorPodTarget{"worker-1", "sess-worker", "uid-1", "node-1"}
	if outcome, err := s.reclaimStoredWorker(context.Background(), target); err != nil || outcome != "accepted" {
		t.Errorf("reclaim of the recorded pod = %q, %v; want accepted", outcome, err)
	}
	target.Name = "replacement"
	if _, err := s.reclaimStoredWorker(context.Background(), target); err == nil {
		t.Error("the recorded UID was claimed again under other coordinates")
	}

	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"]; v != int64(workSchemaVersionReviewSubject) {
		t.Errorf("schema version = %v, want %d", v, workSchemaVersionReviewSubject)
	}
	// This file still carries the wake record, which later images stopped
	// keeping under any name (2026-12-13). Serving it drops the table.
	for _, table := range []string{"sp_work_review_answer_wake", "sp_work_review_answer_notice"} {
		if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", table)["n"]; n != int64(0) {
			t.Errorf("%s survived opening a version 10 file", table)
		}
	}
}

// The same database at schema version 11, written by main 926433a on the day in
// its name: a planned task, and a task whose review was answered through the
// sidecar route with a monitor lane beside it — so the answer turn and its
// origin, and the review answer notice row that image still kept
// (sp_work_review_answer_notice). Later images send the notice once and keep no
// record of it, so serving this file drops that table and moves the slot to the
// current version; the answer itself is the turn and must survive. Never
// regenerate or delete it; a new version adds a new fixture beside it.
func TestStoredManagerWorkDatabaseV11StillServes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "formats", "manager-work-2026-12-13-v11.db"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, managerWorkDBFileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newManagerWorkDB(dir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })

	list := mustWork(t, s, "task_list", map[string]any{})
	tasks, _ := list["tasks"].([]any)
	got := map[string][2]any{}
	for _, item := range tasks {
		task := item.(map[string]any)
		got[task["id"].(string)] = [2]any{task["status"], task["version"]}
	}
	want := map[string][2]any{"task-planned": {"planned", float64(1)}, "task-review": {"planned", float64(4)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("task_list = %v, want %v", got, want)
	}

	// The answer is the turn, and it is still there with the person's words.
	turns := mustWork(t, s, "turn_list", map[string]any{"task_id": "task-review"})
	list2, _ := turns["turns"].([]any)
	var words any
	for _, item := range list2 {
		if turn := item.(map[string]any); turn["id"] == float64(2) {
			words = turn["request"]
		}
	}
	if words != "승인합니다" {
		t.Errorf("answer turn words = %v, want the person's answer", words)
	}

	// The same answer id and words still replay to the turn they became.
	stored, replayed, err := s.storeReviewAnswer(context.Background(), reviewAnswerBody{
		ID: "app-answer-1", TaskID: "task-review", Text: "승인합니다", Author: "user-1",
	}, workClock())
	if err != nil || !replayed || stored.ID != 2 {
		t.Errorf("replayed answer = turn %d, replayed %v, %v; want turn 2 replayed", stored.ID, replayed, err)
	}
	wantWorkCode(t, s, "task_delete", map[string]any{"id": "task-planned", "request_id": "req-planned", "expected_version": 1}, "conflict")

	if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name='sp_work_review_answer_notice'")["n"]; n != int64(0) {
		t.Error("sp_work_review_answer_notice survived opening a version 11 file")
	}
	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"]; v != int64(workSchemaVersionReviewSubject) {
		t.Errorf("schema version = %v, want %d", v, workSchemaVersionReviewSubject)
	}
}
