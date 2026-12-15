package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// roundWalk is a regular round as the monitor does it now: task_list for the
// planned work and again for the running work, each paged on its own cursor,
// then turn_list(open) on every task those pages returned, paged the same way.
// A task whose open page is empty is the registration case and answers as
// turn 0. Nothing here is a round-specific call — these are the record reads
// every other reader has.
func roundWalk(t *testing.T, s *managerWorkDB, pageSize int) []string {
	t.Helper()
	var eligible []string
	for _, status := range []string{workStatusPlanned, workStatusRunning} {
		cursor := ""
		for {
			page := mustWork(t, s, "task_list", map[string]any{"status": status, "after_id": cursor, "limit": pageSize})
			for _, v := range page["tasks"].([]any) {
				eligible = append(eligible, v.(map[string]any)["id"].(string))
			}
			next, _ := page["next_cursor"].(string)
			if next == "" {
				break
			}
			cursor = next
		}
	}
	var items []string
	for _, id := range eligible {
		var after int64
		open := 0
		for {
			page := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true, "after_turn_id": after, "limit": pageSize})
			turns := page["turns"].([]any)
			for _, v := range turns {
				items = append(items, fmt.Sprintf("%s/%.0f", id, v.(map[string]any)["id"]))
				open++
			}
			next, ok := page["next_cursor"].(float64)
			if !ok {
				break
			}
			after = int64(next)
		}
		if open == 0 {
			items = append(items, id+"/0")
		}
	}
	sort.Strings(items)
	return items
}

// armRetiredRosterTripwire makes every read and every write of the named
// retired tables fail loudly while keeping their rows. Each table is moved
// aside and a view that selects from a table nobody creates is put in its
// place: a SELECT through it fails with "no such table", and an INSERT fails
// because a view cannot be written. That is the authorizer this driver does not
// expose, built out of SQL the database already enforces.
//
// Every rename happens before any view does, because ALTER TABLE RENAME
// re-parses the views the database already has and would trip on a tripwire
// that was armed first.
func armRetiredRosterTripwire(t *testing.T, s *managerWorkDB, tables ...string) {
	t.Helper()
	for _, table := range tables {
		workExec(t, s, "ALTER TABLE "+table+" RENAME TO "+table+"_kept")
	}
	for _, table := range tables {
		workExec(t, s, "CREATE VIEW "+table+" AS SELECT * FROM "+table+"_tripwire")
	}
}

// disarmRetiredRosterTripwire puts the rows back under their own name, so a
// test can prove afterwards that arming it changed nothing a person owns. The
// views all go before any rename, for the same reason.
func disarmRetiredRosterTripwire(t *testing.T, s *managerWorkDB, tables ...string) {
	t.Helper()
	for _, table := range tables {
		workExec(t, s, "DROP VIEW "+table)
	}
	for _, table := range tables {
		workExec(t, s, "ALTER TABLE "+table+"_kept RENAME TO "+table)
	}
}

// TestTheRosterTripwireActuallyTrips is the positive control for the two tests
// below. A tripwire that could not catch anything would make them pass by
// saying nothing, so this one reaches for the roster on purpose and insists
// that both a read and a write fail.
func TestTheRosterTripwireActuallyTrips(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	workExec(t, s, `CREATE TABLE sp_work_round_item(
	 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, task TEXT NOT NULL,
	 turn INTEGER NOT NULL, position INTEGER NOT NULL, priority INTEGER NOT NULL,
	 PRIMARY KEY(monitor,generation,run,task,turn))`)
	armRetiredRosterTripwire(t, s, "sp_work_round_item")
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := db.QueryRow("SELECT count(*) FROM sp_work_round_item").Scan(&n); err == nil {
		t.Fatal("a read of the armed roster succeeded; the tripwire proves nothing")
	}
	if _, err := db.Exec("INSERT INTO sp_work_round_item VALUES('m',1,'r','a',0,1,2)"); err == nil {
		t.Fatal("a write to the armed roster succeeded; the tripwire proves nothing")
	}
}

// A whole round runs against a slot that still carries the retired roster, and
// never reads or writes it. The walk, the reservation, the audit, the person's
// reads and a restart all happen with the tripwire armed; if any of them
// touched the roster the call would fail rather than quietly succeed.
func TestARoundTouchesNothingOfTheRetiredRoster(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "plan", "make-plan", nil)
	newWorkTask(t, s, "run", "make-run", map[string]any{"status": workStatusRunning})
	mustWork(t, s, "turn_append", map[string]any{"task_id": "run", "request_id": "ask-run", "turn": map[string]any{"request": "fixture"}})
	newWorkTask(t, s, "rev", "make-rev", map[string]any{"status": workStatusReview})

	// The slot carries the roster of an earlier image, rows and all.
	workExec(t, s, `CREATE TABLE sp_work_round_item(
	 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, task TEXT NOT NULL,
	 turn INTEGER NOT NULL, position INTEGER NOT NULL, priority INTEGER NOT NULL,
	 PRIMARY KEY(monitor,generation,run,task,turn))`)
	workExec(t, s, "CREATE TABLE sp_work_round(monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,version INTEGER NOT NULL,prepared TEXT NOT NULL,PRIMARY KEY(monitor,generation,run))")
	workExec(t, s, "INSERT INTO sp_work_round VALUES('monitor',1,'old',1,'2026-12-01T00:00:00Z')")
	workExec(t, s, "INSERT INTO sp_work_round_item VALUES('monitor',1,'old','plan',0,1,2)")
	workExec(t, s, "INSERT INTO sp_work_round_item VALUES('monitor',1,'old','gone-task',7,1,2)")

	armRetiredRosterTripwire(t, s, "sp_work_round_item", "sp_work_round")

	// The walk finds the eligible work without the roster.
	runTurn := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='run' AND request IS NOT NULL AND ended_at IS NULL ORDER BY id LIMIT 1")["id"].(int64)
	want := []string{"plan/0", fmt.Sprintf("run/%d", runTurn)}
	if got := roundWalk(t, s, 1); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("walk = %v, want %v", got, want)
	}

	// A reservation, its permission and its audit — still no roster.
	task := mustWork(t, s, "task_get", map[string]any{"id": "plan"})
	grant := callTestRound(t, s, roundIntent, map[string]any{
		"task_id": "plan", "turn_id": 0, "action": "assign", "operation_target": "worker-1",
		"task_version":          task["task"].(map[string]any)["version"],
		"expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"],
	})
	if grant["may_attempt"] != true {
		t.Fatalf("intent = %v", grant)
	}
	audit := callTestRound(t, s, roundInspect, nil)
	if audit["reserved"] != float64(1) || audit["uncollected"] != float64(1) {
		t.Fatalf("audit = %v", audit)
	}

	// The person's own reads and the work views.
	mustWork(t, s, "task_list", map[string]any{})
	mustWork(t, s, "turn_list", map[string]any{"task_id": "run", "open": true})
	mustWork(t, s, taskBookGetTool, map[string]any{"task_id": "plan"})
	if _, err := s.workTasksView(context.Background(), workArgs{}); err != nil {
		t.Fatalf("work view touched the roster: %v", err)
	}
	if _, err := s.workMonitorView(context.Background()); err != nil {
		t.Fatalf("monitor view touched the roster: %v", err)
	}

	// A restart opens the slot and does not put the roster back or read it.
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	mustWork(t, resumed, "task_list", map[string]any{})
	if got := roundWalk(t, resumed, 2); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("walk after restart = %v, want %v", got, want)
	}
	if again := callTestRound(t, resumed, roundIntent, map[string]any{
		"task_id": "plan", "turn_id": 0, "action": "assign", "operation_target": "worker-1",
		"task_version":          task["task"].(map[string]any)["version"],
		"expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"],
	}); again["may_attempt"] != false || again["operation_key"] != grant["operation_key"] {
		t.Fatalf("the reservation did not survive the restart: %v", again)
	}

	// Nothing a person owns moved: the rows are exactly as they were.
	disarmRetiredRosterTripwire(t, resumed, "sp_work_round_item", "sp_work_round")
	if n := workRow(t, resumed, "SELECT count(*) AS n FROM sp_work_round_item")["n"].(int64); n != 2 {
		t.Fatalf("the retired roster lost rows: %d", n)
	}
	if n := workRow(t, resumed, "SELECT count(*) AS n FROM sp_work_round")["n"].(int64); n != 1 {
		t.Fatalf("the retired header lost rows: %d", n)
	}
}

// With the tables gone entirely a round still runs, and a restart does not
// create them again. This is the state the gated drop leaves a slot in, so it
// is the state the image has to be able to open and work in.
func TestARoundRunsWithTheRetiredTablesGone(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "plan", "make-plan", nil)
	newWorkTask(t, s, "run", "make-run", map[string]any{"status": workStatusRunning})

	// A database this image created never had them; drop them anyway so the
	// test states the post-drop shape rather than assuming it.
	for _, name := range workRoundUntouchedTables {
		workExec(t, s, "DROP TABLE IF EXISTS "+name)
	}
	for _, name := range workRoundDroppedIndexes {
		workExec(t, s, "DROP INDEX IF EXISTS "+name)
	}

	runTurn := int64(0)
	if row := workRow(t, s, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id='run' AND request IS NOT NULL AND ended_at IS NULL"); row["n"].(int64) > 0 {
		runTurn = workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='run' AND request IS NOT NULL AND ended_at IS NULL ORDER BY id LIMIT 1")["id"].(int64)
	}
	want := []string{"plan/0", fmt.Sprintf("run/%d", runTurn)}
	if got := roundWalk(t, s, 20); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("walk = %v, want %v", got, want)
	}
	task := mustWork(t, s, "task_get", map[string]any{"id": "plan"})
	if grant := callTestRound(t, s, roundIntent, map[string]any{
		"task_id": "plan", "turn_id": 0, "action": "assign", "operation_target": "worker-1",
		"task_version":          task["task"].(map[string]any)["version"],
		"expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"],
	}); grant["may_attempt"] != true {
		t.Fatalf("intent = %v", grant)
	}
	if audit := callTestRound(t, s, roundInspect, nil); audit["reserved"] != float64(1) {
		t.Fatalf("audit = %v", audit)
	}

	// Reopening is where a recreation would happen, so it is checked after a
	// real restart rather than only after the drop.
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	mustWork(t, resumed, "task_list", map[string]any{})
	for _, name := range append(append([]string{}, workRoundUntouchedTables...), workRoundDroppedIndexes...) {
		if n := workRow(t, resumed, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", name)["n"].(int64); n != 0 {
			t.Errorf("reopening the slot put %s back", name)
		}
	}
	if got := roundWalk(t, resumed, 20); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("walk after restart = %v, want %v", got, want)
	}
}

// The two roster calls are gone from every lane's list and from the dispatch,
// and a monitor still holding the older list is told the two walks that replace
// them rather than "unknown tool".
func TestRetiredRosterCallsAreAnsweredWithTheWalk(t *testing.T) {
	db, h := newTestManagerWorkDB(t)
	for _, name := range []string{roundPrepareTool, roundNextTool} {
		if isWorkTool(name) || isRoundTool(name) {
			t.Fatalf("%s is still dispatched", name)
		}
		for _, caller := range []workCaller{{lane: laneMonitor, incarnation: "m1"}, {lane: laneParent, incarnation: "p1"}, {}} {
			for _, definition := range managerWorkDBToolDefinitions(true, caller) {
				if definition["name"] == name {
					t.Fatalf("the %q lane is still offered %s", caller.lane, name)
				}
			}
		}
		resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": name, "arguments": map[string]any{}})
		if resp.Error == nil || strings.Contains(resp.Error.Message, "unknown tool") {
			t.Fatalf("%s = %+v, want the real answer", name, resp.Error)
		}
		for _, want := range []string{"task_list", "turn_list", "status=planned", "status=running", "open=true"} {
			if !strings.Contains(resp.Error.Message, want) {
				t.Fatalf("the refusal for %s does not name %q: %s", name, want, resp.Error.Message)
			}
		}
	}
	// The two that remain are still there, on the monitor lane.
	names := laneNames(t, db, workCaller{lane: laneMonitor, incarnation: "m1"})
	for _, name := range []string{roundIntent, roundInspect} {
		if !containsString(names, name) {
			t.Fatalf("the monitor lane lost %s", name)
		}
	}
}

// The backup is what gates the drop. It has to be a whole, self-consistent copy
// of this very slot, it has to pass its own integrity check, and the rows the
// drop is about have to be in it — and until all of that holds, the drop
// refuses and the slot keeps its tables.
func TestWorkRoundBackupGatesTheDrop(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	// An existing slot still carries the retired bookkeeping until its
	// owner converts it; the live schema does not build it any more.
	unmigratedSlot(t, s)
	newWorkTask(t, s, "kept", "make-kept", nil)
	workExec(t, s, `CREATE TABLE sp_work_round_item(
	 monitor TEXT NOT NULL, generation INTEGER NOT NULL, run TEXT NOT NULL, task TEXT NOT NULL,
	 turn INTEGER NOT NULL, position INTEGER NOT NULL, priority INTEGER NOT NULL,
	 PRIMARY KEY(monitor,generation,run,task,turn))`)
	workExec(t, s, "ALTER TABLE sp_work_round_item ADD COLUMN settlement TEXT")
	workExec(t, s, "CREATE INDEX sp_work_round_order ON sp_work_round_item(monitor,generation,run,position,priority,task)")
	workExec(t, s, "CREATE INDEX sp_work_round_history ON sp_work_round_item(task,settlement)")
	workExec(t, s, "INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority,settlement) VALUES('monitor',1,'old','kept',0,1,2,'{\"state\":\"unknown\"}')")
	workExec(t, s, "CREATE TABLE sp_work_round(monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,version INTEGER NOT NULL,prepared TEXT NOT NULL,PRIMARY KEY(monitor,generation,run))")
	workExec(t, s, "INSERT INTO sp_work_round VALUES('monitor',1,'old',1,'2026-12-01T00:00:00Z')")

	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)

	// An unverified report authorizes nothing, and the tables stay.
	if err := workRoundDropRetired(ctx, db, s.path, workRoundBackupReport{}); err == nil {
		t.Fatal("the drop ran without a backup")
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_round_item")["n"].(int64); n != 1 {
		t.Fatalf("a refused drop still changed the slot: %d rows", n)
	}

	dest := filepath.Join(t.TempDir(), "slot-backup.db")
	report, err := workRoundBackup(ctx, db, s.path, dest, stamp)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if report.Integrity != "ok" {
		t.Fatalf("integrity = %q", report.Integrity)
	}
	if report.Rows["sp_work_round_item"] != 1 || report.Rows["sp_work_round"] != 1 || report.Rows["sp_work_tasks"] != 1 {
		t.Fatalf("report did not compare the rows it must: %+v", report.Rows)
	}
	if report.TakenAt != stamp.Format(time.RFC3339Nano) || report.Path != dest || report.Source != s.path {
		t.Fatalf("report does not say where and when: %+v", report)
	}
	if report.Bytes <= 0 {
		t.Fatalf("report has no size: %+v", report)
	}
	if info, statErr := os.Stat(dest); statErr != nil || info.Size() == 0 {
		t.Fatalf("no copy on disk: %v", statErr)
	}

	// A report about another slot cannot be pointed at this one.
	foreign := report
	foreign.Source = s.path + "-other"
	if err := workRoundDropRetired(ctx, db, s.path, foreign); err == nil {
		t.Fatal("a report from another slot authorized this drop")
	}

	// The copy is independently restorable: opened on its own it passes its own
	// integrity check and still holds the retired rows and the agreed records.
	restored, err := sql.Open("sqlite", "file:"+dest+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var check string
	if err := restored.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Fatalf("restored copy integrity = %q %v", check, err)
	}
	var settlement string
	if err := restored.QueryRow("SELECT settlement FROM sp_work_round_item WHERE task='kept'").Scan(&settlement); err != nil {
		t.Fatalf("the copy lost the settlement-era row: %v", err)
	}
	var tasks int64
	if err := restored.QueryRow("SELECT count(*) FROM sp_work_tasks").Scan(&tasks); err != nil || tasks != 1 {
		t.Fatalf("the copy lost the agreed records: %d %v", tasks, err)
	}

	// Only now does the drop run, and it takes the roster and the indexes that
	// roster alone carried — including the settlement-era one this image never
	// made — and nothing else.
	if err := workRoundDropRetired(ctx, db, s.path, report); err != nil {
		t.Fatalf("gated drop: %v", err)
	}
	for _, name := range append([]string{workRoundDroppedTable}, workRoundDroppedIndexes...) {
		if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", name)["n"].(int64); n != 0 {
			t.Errorf("%s survived the drop", name)
		}
	}
	// The header is preserved: its schema, its row and that row's values.
	header := workRow(t, s, "SELECT monitor,generation,run,version,prepared FROM sp_work_round")
	if header["monitor"] != "monitor" || header["run"] != "old" || header["prepared"] != "2026-12-01T00:00:00Z" {
		t.Fatalf("the drop changed the preserved header: %v", header)
	}
	// Everything else that matters is still there.
	if n := workRow(t, s, "SELECT count(*) AS n FROM sp_work_tasks")["n"].(int64); n != 1 {
		t.Fatalf("the drop took the agreed records with it: %d", n)
	}
	for _, name := range workRoundCoreTables {
		if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name=?", name)["n"].(int64); n != 1 {
			t.Errorf("the drop took %s", name)
		}
	}
	// A retried apply on an already-dropped slot is the same answer, not a
	// second drop and not an error.
	if err := workRoundDropRetired(ctx, db, s.path, report); err != nil {
		t.Fatalf("retried drop: %v", err)
	}
}
