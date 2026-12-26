package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// monitorRowSlot puts a served slot back to the shape version 12 had it in: the
// monitor's row beside the records, holding a setting the monitor gave itself.
func monitorRowSlot(t *testing.T, s *managerWorkDB) {
	t.Helper()
	workExec(t, s, `CREATE TABLE sp_work_monitor (
	id TEXT PRIMARY KEY, title TEXT NOT NULL, state TEXT NOT NULL,
	note TEXT NOT NULL, version INTEGER NOT NULL, updated_at TEXT NOT NULL)`)
	workExec(t, s, "INSERT INTO sp_work_monitor VALUES('unified','fixture','running',?,7,'2026-12-17T00:00:00Z')",
		`{"dispatch_mode":"legacy","snapshot_resume_policy":{"enabled":false}}`)
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionReviewSubject)
}

func reopenWorkSlot(t *testing.T, s *managerWorkDB) *managerWorkDB {
	t.Helper()
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resumed.Close() })
	return resumed
}

func assertNoMonitorRow(t *testing.T, s *managerWorkDB) {
	t.Helper()
	if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name='sp_work_monitor'")["n"]; n != int64(0) {
		t.Error("the monitor's row is still in the slot")
	}
	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"]; v != int64(workSchemaVersionNoMonitorRow) {
		t.Errorf("schema version = %v, want %d", v, workSchemaVersionNoMonitorRow)
	}
}

// Opening a version 12 slot takes the monitor's row away and leaves the work as
// it was, and opening it again does not put the table back.
func TestOpeningASlotDropsTheMonitorRowAndKeepsTheWork(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "plan", "make-plan", nil)
	mustWork(t, s, "turn_append", map[string]any{"task_id": "plan", "request_id": "ask", "turn": map[string]any{"request": "원문"}})
	monitorRowSlot(t, s)

	for range 2 {
		s = reopenWorkSlot(t, s)
		turns := mustWork(t, s, "turn_list", map[string]any{"task_id": "plan", "open": true})["turns"].([]any)
		if len(turns) != 1 || turns[0].(map[string]any)["request"] != "원문" {
			t.Fatalf("the open turn did not survive: %v", turns)
		}
		if task := mustWork(t, s, "task_get", map[string]any{"id": "plan"})["task"].(map[string]any); task["version"] != float64(1) || task["status"] != workStatusPlanned {
			t.Fatalf("the task moved: %v", task)
		}
		assertNoMonitorRow(t, s)
	}
}

// Every stored file an earlier image wrote carries the row's table, and every
// one of them is served without it.
func TestEveryStoredSlotLosesTheMonitorRow(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "formats", "manager-work-*.db"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no stored slots: %v", err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			raw, err := os.ReadFile(file)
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
			if tasks := mustWork(t, s, "task_list", map[string]any{})["tasks"].([]any); len(tasks) == 0 {
				t.Fatal("the slot's tasks are gone")
			}
			assertNoMonitorRow(t, s)
		})
	}
}

// The row's calls, and the reservation that read it, are on no lane's list, no
// listed tool sends a lane to them, and a lane still holding the older list is
// told where the thing it wanted is.
func TestTheMonitorRowCallsAreAnsweredWithWhereThingsAre(t *testing.T) {
	_, h := newTestManagerWorkDB(t)
	gone := map[string][]string{
		monitorGetTool:    {"schedule_list", "task_list", "turn_list"},
		monitorListTool:   {"schedule_list", "task_list", "turn_list"},
		monitorPutTool:    {"schedule_list", "task_list", "turn_list"},
		monitorDeleteTool: {"schedule_list", "task_list", "turn_list"},
		roundIntentTool:   {"turn_patch", "turn_dispatch", turnSendTool},
	}
	for name, wants := range gone {
		if isWorkTool(name) || isRoundTool(name) {
			t.Errorf("%s is still dispatched", name)
		}
		for _, caller := range []workCaller{{lane: laneMonitor, incarnation: "m1"}, {lane: laneParent, incarnation: "p1"}, {}} {
			for _, definition := range managerWorkDBToolDefinitions(true, caller) {
				text, _ := definition["description"].(string)
				if definition["name"] == name || strings.Contains(text, name) {
					t.Errorf("the %q lane still meets %s in %v", caller.lane, name, definition["name"])
				}
			}
		}
		resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": name, "arguments": map[string]any{"id": "unified"}})
		if resp.Error == nil || strings.Contains(resp.Error.Message, "unknown tool") {
			t.Errorf("%s = %+v, want the real answer", name, resp.Error)
			continue
		}
		for _, want := range wants {
			if !strings.Contains(resp.Error.Message, want) {
				t.Errorf("the refusal for %s does not name %q: %s", name, want, resp.Error.Message)
			}
		}
	}
}

// An image that knows version 12 must not serve this slot: the gate refuses a
// version it has not heard of before it touches anything.
func TestALaterSlotIsRefusedUntouched(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "plan", "make-plan", nil)
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionNoMonitorRow+1)
	workExec(t, s, "CREATE TABLE sp_work_monitor (id TEXT)")
	if _, err := s.work(context.Background(), workCaller{}, "task_list", workArgs{}); err == nil || !strings.Contains(err.Error(), "unsupported work schema") {
		t.Fatalf("a later slot was served: %v", err)
	}
	if n := workRow(t, s, "SELECT count(*) AS n FROM sqlite_master WHERE name='sp_work_monitor'")["n"]; n != int64(1) {
		t.Error("a refused slot was changed")
	}
}
