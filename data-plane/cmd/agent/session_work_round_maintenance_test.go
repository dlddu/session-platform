package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// maintenanceSlot builds a sidecar whose routing is the real one — the
// maintenance path is a prefix on the same loopback handler the MCP lives on,
// so a test that called the method directly would not prove an operator can
// reach it.
func maintenanceSlot(t *testing.T) (*managerWorkDB, http.Handler) {
	t.Helper()
	db, _ := newTestManagerWorkDB(t)
	proxy := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "fell through to the k3s proxy", http.StatusTeapot)
	})
	return db, withManagerWorkDBMCP(proxy, db)
}

// maintenanceCall is one operator call, the way an exec into the pod makes it.
func maintenanceCall(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, "http://127.0.0.1:8093"+managerWorkDBMaintenancePath+path, reader)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	out := map[string]any{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			out = map[string]any{"raw": rec.Body.String()}
		}
	}
	return rec.Code, out
}

// awaitRun polls the run record the way an operator does: a later exec, reading
// the file the sidecar wrote. It is how the 30-second cap is survived.
func awaitRun(t *testing.T, h http.Handler, id string) map[string]any {
	t.Helper()
	for i := 0; i < 200; i++ {
		code, run := maintenanceCall(t, h, http.MethodGet, "/runs/"+id, "")
		if code != http.StatusOK {
			t.Fatalf("read run %s = %d %v", id, code, run)
		}
		switch run["phase"] {
		case workRoundPhaseVerified, workRoundPhaseFailed, workRoundPhaseApplied:
			return run
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("run %s never finished", id)
	return nil
}

// populateRetiredSlot fills a slot the way a representative live one looks: the
// agreed records with open and closed turns, parent bookkeeping, a reservation
// with its permit, and the retired roster of an earlier image with a header row
// and items — including one settlement-era column and index.
func populateRetiredSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	// A slot of the era this maintenance path is for still carries the retired
	// bookkeeping, so the backup is exercised with it present.
	unmigratedSlot(t, s)
	createRoundMonitor(t, s)
	for i := 0; i < 4; i++ {
		id := fmt.Sprintf("task-%d", i)
		newWorkTask(t, s, id, "make-"+id, nil)
		mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "ask-" + id, "turn": map[string]any{"request": "fixture"}})
	}
	newWorkTask(t, s, "done", "make-done", map[string]any{"status": workStatusCompleted})
	newWorkTask(t, s, "asked", "make-asked", map[string]any{"status": workStatusReview})

	// A reservation of the kind a restart has to find again.
	task := mustWork(t, s, "task_get", map[string]any{"id": "task-0"})
	turn := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='task-0' ORDER BY id LIMIT 1")["id"].(int64)
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "task-0", "turn_id": turn, "request_id": "take-0",
		"turn": map[string]any{"started_at": "2026-12-01T00:00:00Z", "instruction": "read fixture"}})
	fresh := mustWork(t, s, "task_get", map[string]any{"id": "task-0"})
	grant := callTestRound(t, s, roundIntent, map[string]any{
		"task_id": "task-0", "turn_id": turn, "action": "assign", "operation_target": "worker-0",
		"claim_token": claim["claim_token"], "task_version": task["task"].(map[string]any)["version"],
		"expected_turn_version": fresh["turn_version"], "expected_book_version": fresh["book_version"],
	})
	if grant["may_attempt"] != true {
		t.Fatalf("fixture reservation: %v", grant)
	}

	// The earlier image's roster, header and all.
	workExec(t, s, `CREATE TABLE sp_work_round_item(
	 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, task TEXT NOT NULL,
	 turn INTEGER NOT NULL, position INTEGER NOT NULL, priority INTEGER NOT NULL,
	 PRIMARY KEY(monitor,generation,run,task,turn))`)
	workExec(t, s, "ALTER TABLE sp_work_round_item ADD COLUMN settlement TEXT")
	workExec(t, s, "CREATE INDEX sp_work_round_order ON sp_work_round_item(monitor,generation,run,position,priority,task)")
	workExec(t, s, "CREATE INDEX sp_work_round_history ON sp_work_round_item(task,settlement)")
	workExec(t, s, "CREATE TABLE sp_work_round(monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,version INTEGER NOT NULL,prepared TEXT NOT NULL,PRIMARY KEY(monitor,generation,run))")
	workExec(t, s, "INSERT INTO sp_work_round VALUES('monitor',1,'old',1,'2026-12-01T00:00:00Z')")
	workExec(t, s, "INSERT INTO sp_work_round VALUES('monitor',1,'older',1,'2026-11-30T00:00:00Z')")
	for i := 0; i < 4; i++ {
		workExec(t, s, "INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority,settlement) VALUES('monitor',1,'old',?,0,1,2,?)",
			fmt.Sprintf("task-%d", i), `{"state":"unknown"}`)
	}
}

// The operator's path, end to end, on a representative slot: start a backup,
// come back later and read it, apply, and find the roster and its own indexes
// gone with the header, its rows and every other table untouched. Then a
// restart, because the shape after the drop is the shape the slot has to open
// in.
func TestOperatorBackupVerifyApplyOnARepresentativeSlot(t *testing.T) {
	s, h := maintenanceSlot(t)
	populateRetiredSlot(t, s)

	before := map[string]int64{}
	for _, table := range append(append([]string{}, workRoundCoreTables...), workRoundDroppedTable) {
		before[table] = workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"].(int64)
	}
	if before[workRoundDroppedTable] != 4 || before[workRoundPreservedHeader] != 2 {
		t.Fatalf("fixture did not populate the roster and header: %v", before)
	}

	// 1) start — answers at once with a run id, the copy keeps going
	code, started := maintenanceCall(t, h, http.MethodPost, "/backup", "")
	if code != http.StatusAccepted || started["phase"] != workRoundPhaseCopying {
		t.Fatalf("backup start = %d %v", code, started)
	}
	id, _ := started["run_id"].(string)
	if id == "" || started["slot"] != s.path {
		t.Fatalf("run does not name its slot: %v", started)
	}

	// 2) come back later and read it
	run := awaitRun(t, h, id)
	if run["phase"] != workRoundPhaseVerified {
		t.Fatalf("run = %v", run)
	}
	report := run["backup"].(map[string]any)
	if report["integrity_check"] != "ok" {
		t.Fatalf("integrity = %v", report)
	}
	copyPath, _ := report["path"].(string)
	if filepath.Dir(copyPath) != filepath.Join(filepath.Dir(s.path), workRoundMaintenanceDir, id) {
		t.Fatalf("the copy is not in the run's own directory: %q", copyPath)
	}
	if info, err := os.Stat(copyPath); err != nil || info.Size() == 0 {
		t.Fatalf("no copy on disk: %v", err)
	}
	rows := report["rows"].(map[string]any)
	if rows[workRoundDroppedTable] != float64(4) || rows[workRoundPreservedHeader] != float64(2) {
		t.Fatalf("the report did not compare the roster and the header: %v", rows)
	}

	// The copy restores independently and still holds what matters.
	restored, err := sql.Open("sqlite", "file:"+copyPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var check string
	if err := restored.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Fatalf("restored integrity = %q %v", check, err)
	}
	var settlement string
	if err := restored.QueryRow("SELECT settlement FROM sp_work_round_item WHERE task='task-0'").Scan(&settlement); err != nil {
		t.Fatalf("the copy lost the settlement-era value: %v", err)
	}
	for table, want := range before {
		var got int64
		if err := restored.QueryRow("SELECT count(*) FROM " + sqliteIdent(table)).Scan(&got); err != nil || got != want {
			t.Errorf("copy holds %d rows of %s, slot held %d (%v)", got, table, want, err)
		}
	}

	// 3) apply
	code, applied := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"`+id+`"}`)
	if code != http.StatusOK || applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("apply = %d %v", code, applied)
	}
	if applied["applied_at"] == nil {
		t.Fatalf("apply left no time on the record: %v", applied)
	}

	// The roster and its own indexes are gone.
	for _, name := range []string{workRoundDroppedTable, "sp_work_round_order", "sp_work_round_history"} {
		if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", name)["n"].(int64); n != 0 {
			t.Errorf("%s survived the apply", name)
		}
	}
	// The header kept its schema, both rows and their values.
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_round")["n"].(int64); n != 2 {
		t.Fatalf("the header lost rows")
	}
	header := workRow(t, s, "SELECT version,prepared FROM sp_work_round WHERE run='old'")
	if header["prepared"] != "2026-12-01T00:00:00Z" || header["version"].(int64) != 1 {
		t.Fatalf("the header's values changed: %v", header)
	}
	// Core data is untouched.
	for _, table := range workRoundCoreTables {
		if got := workRow(t, s, "SELECT count(*) AS n FROM "+table)["n"].(int64); got != before[table] {
			t.Errorf("%s went from %d to %d rows", table, before[table], got)
		}
	}

	// 4) retry is the same answer, not a second drop
	code, again := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"`+id+`"}`)
	if code != http.StatusOK || again["phase"] != workRoundPhaseApplied {
		t.Fatalf("retried apply = %d %v", code, again)
	}

	// 5) restart: the shape holds and the round still runs
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	mustWork(t, resumed, "task_list", map[string]any{})
	for _, name := range append([]string{workRoundDroppedTable}, workRoundDroppedIndexes...) {
		if n := workRow(t, resumed, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", name)["n"].(int64); n != 0 {
			t.Errorf("reopening the slot put %s back", name)
		}
	}
	if n := workRow(t, resumed, "SELECT count(*) AS n FROM sp_work_round")["n"].(int64); n != 2 {
		t.Fatal("reopening the slot lost the header")
	}
	// Four planned tasks, each holding one open request; the completed and the
	// review task are out of the walk's scope, and no task is left without an
	// open turn, so there is no registration case here.
	walked := roundWalk(t, resumed, 2)
	if len(walked) != 4 {
		t.Fatalf("the round walked %v after the drop, want the four open turns", walked)
	}
	// And the reservation a restart has to reconcile is still readable.
	if audit := callTestRound(t, resumed, roundInspect, nil); audit["reserved"] != float64(1) {
		t.Fatalf("the reservation ledger did not survive: %v", audit)
	}
}

// The apply re-checks its evidence against the slot as it is now. Each of these
// is a reason to stop rather than to widen the drop, and each leaves the roster
// exactly where it was.
func TestApplyStopsWhenTheEvidenceNoLongerMatches(t *testing.T) {
	for _, tc := range []struct {
		name   string
		break_ func(t *testing.T, s *managerWorkDB, run map[string]any)
		want   string
	}{
		{
			// An older image re-entered the slot and wrote the roster again.
			// Those rows are not in the copy, so the drop must not run.
			name: "an older writer added a roster row",
			break_: func(t *testing.T, s *managerWorkDB, _ map[string]any) {
				workExec(t, s, "INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority) VALUES('monitor',9,'reentered','task-1',0,1,2)")
			},
			want: "holds 5 rows",
		},
		{
			// Another image took the slot's schema over.
			name: "the schema version moved",
			break_: func(t *testing.T, s *managerWorkDB, _ map[string]any) {
				workExec(t, s, "UPDATE sp_work_meta SET version=version+1")
			},
			want: "schema version",
		},
		{
			// The copy the apply was authorized on is not there any more.
			name: "the copy was moved away",
			break_: func(t *testing.T, _ *managerWorkDB, run map[string]any) {
				path := run["backup"].(map[string]any)["path"].(string)
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			},
			want: "not readable",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, h := maintenanceSlot(t)
			populateRetiredSlot(t, s)
			_, started := maintenanceCall(t, h, http.MethodPost, "/backup", "")
			id := started["run_id"].(string)
			run := awaitRun(t, h, id)
			if run["phase"] != workRoundPhaseVerified {
				t.Fatalf("run = %v", run)
			}
			tc.break_(t, s, run)

			code, refused := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"`+id+`"}`)
			if code != http.StatusConflict {
				t.Fatalf("apply = %d %v, want a refusal", code, refused)
			}
			if msg, _ := refused["error"].(string); !strings.Contains(msg, tc.want) {
				t.Fatalf("refusal = %q, want it to name %q", msg, tc.want)
			}
			// Nothing was deleted.
			if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", workRoundDroppedTable)["n"].(int64); n != 1 {
				t.Fatal("a refused apply still dropped the roster")
			}
			if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_round")["n"].(int64); n != 2 {
				t.Fatal("a refused apply touched the header")
			}
			// The run says why, so an operator can read it later.
			stored := awaitRun(t, h, id)
			if stored["phase"] != workRoundPhaseFailed || stored["error"] == nil {
				t.Fatalf("the run does not carry the refusal: %v", stored)
			}
		})
	}
}

// The maintenance path refuses the things that would make it unsafe: a run of
// another slot, a run that never verified, an unknown run, and a second copy
// into a directory that already holds one.
func TestMaintenanceRefusesWhatWouldBeUnsafe(t *testing.T) {
	s, h := maintenanceSlot(t)
	populateRetiredSlot(t, s)

	if code, out := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"nope"}`); code != http.StatusNotFound {
		t.Fatalf("unknown run = %d %v", code, out)
	}
	if code, out := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"../../etc"}`); code != http.StatusNotFound {
		t.Fatalf("a path as a run id = %d %v", code, out)
	}

	_, started := maintenanceCall(t, h, http.MethodPost, "/backup", "")
	id := started["run_id"].(string)
	run := awaitRun(t, h, id)

	// A run whose record says it belongs to a different slot is refused even
	// though the record is otherwise valid: a worker tenant's database and any
	// other slot are never this path's business.
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(s.path), workRoundMaintenanceDir, id, workRoundRunRecordName))
	if err != nil {
		t.Fatal(err)
	}
	var foreign workRoundRun
	if err := json.Unmarshal(raw, &foreign); err != nil {
		t.Fatal(err)
	}
	foreign.Slot = "/some/other/slot/db/manager-work.db"
	rewritten, _ := json.Marshal(foreign)
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.path), workRoundMaintenanceDir, id, workRoundRunRecordName), rewritten, 0o600); err != nil {
		t.Fatal(err)
	}
	code, refused := maintenanceCall(t, h, http.MethodPost, "/apply", `{"run_id":"`+id+`"}`)
	if code != http.StatusConflict || !strings.Contains(refused["error"].(string), "not of this slot") {
		t.Fatalf("a foreign slot's run = %d %v", code, refused)
	}
	_ = run

	// A second backup into the same run directory does not overwrite the copy.
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(filepath.Dir(s.path), workRoundMaintenanceDir, id, workRoundBackupName)
	if _, err := workRoundBackup(ctx, db, s.path, dest, workClock()); err == nil {
		t.Fatal("a second copy overwrote the first")
	}
}

// Opening a database and serving it never reaches the drop. This is the test
// that an ordinary start or deploy cannot delete anything: the slot is opened,
// used and reopened, and the roster is still there every time.
func TestStartingAndServingNeverDropsTheRoster(t *testing.T) {
	s, h := maintenanceSlot(t)
	populateRetiredSlot(t, s)
	for i := 0; i < 2; i++ {
		mustWork(t, s, "task_list", map[string]any{})
		roundWalk(t, s, 2)
		callTestRound(t, s, roundInspect, nil)
		if _, err := s.workTasksView(context.Background(), workArgs{}); err != nil {
			t.Fatal(err)
		}
		path := filepath.Dir(s.path)
		s.Close()
		resumed, err := newManagerWorkDB(path, false, testLogger())
		if err != nil {
			t.Fatal(err)
		}
		s = resumed
		t.Cleanup(func() { resumed.Close() })
		mustWork(t, s, "task_list", map[string]any{})
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_round_item")["n"].(int64); n != 4 {
		t.Fatalf("serving the slot changed the roster: %d rows", n)
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_round")["n"].(int64); n != 2 {
		t.Fatalf("serving the slot changed the header: %d rows", n)
	}
	// And nothing on any tools/list reaches it.
	for _, caller := range []workCaller{{lane: laneMonitor, incarnation: "m1"}, {lane: laneParent, incarnation: "p1"}, {}} {
		for _, definition := range managerWorkDBToolDefinitions(true, caller) {
			name, _ := definition["name"].(string)
			if strings.Contains(name, "maintenance") || strings.Contains(name, "backup") || strings.Contains(name, "drop") {
				t.Fatalf("the maintenance path is offered as a tool: %s", name)
			}
		}
	}
	_ = h
}
