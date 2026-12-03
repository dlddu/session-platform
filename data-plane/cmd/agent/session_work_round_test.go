package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundDiscoveryParity(t *testing.T) {
	s, _ := newTestSessionDB(t)
	for i := 0; i < 27; i++ {
		id := fmt.Sprintf("item-%02d", i)
		newWorkTask(t, s, id, "create-"+id, nil)
		count := i % 3
		if i == 0 {
			count = 23
		}
		for j := 0; j < count; j++ {
			mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": fmt.Sprintf("request-%s-%d", id, j), "turn": map[string]any{"request": "fixture"}})
		}
	}
	calls := 0
	var ids []string
	cursor := ""
	for {
		page := mustWork(t, s, "task_list", map[string]any{"after_id": cursor})
		calls++
		for _, v := range page["tasks"].([]any) {
			ids = append(ids, v.(map[string]any)["id"].(string))
		}
		cursor = page["next_cursor"].(string)
		if cursor == "" {
			break
		}
	}
	start := time.Now()
	var first time.Duration
	want := map[string]bool{}
	for _, id := range ids {
		mustWork(t, s, "task_get", map[string]any{"id": id})
		mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
		calls += 2
		var after int64
		anyTurn := false
		for {
			page := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true, "after_turn_id": after})
			calls++
			for _, v := range page["turns"].([]any) {
				turn := int64(v.(map[string]any)["id"].(float64))
				want[fmt.Sprintf("%s/%d", id, turn)] = true
				anyTurn = true
			}
			next, ok := page["next_cursor"].(float64)
			if !ok {
				break
			}
			after = int64(next)
		}
		if !anyTurn {
			want[id+"/0"] = true
		}
		if first == 0 {
			first = time.Since(start)
		}
	}
	t.Logf("local SQLite fixture: tasks=%d entries=%d legacy read calls=%d after discovery first=%v last=%v", len(ids), len(want), calls, first, time.Since(start))
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	shadowStart := time.Now()
	rows, err := db.Query("SELECT t.id,coalesce(u.id,0) FROM sp_work_tasks t LEFT JOIN sp_work_turns u ON u.task_id=t.id AND u.request IS NOT NULL AND u.ended_at IS NULL")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for rows.Next() {
		var id string
		var turn int64
		if err := rows.Scan(&id, &turn); err != nil {
			t.Fatal(err)
		}
		key := fmt.Sprintf("%s/%d", id, turn)
		if !want[key] || seen[key] {
			t.Fatal(key)
		}
		seen[key] = true
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(seen) {
		t.Fatal("missing keys")
	}
	t.Logf("read-only SQL shadow %d keys, no missing or duplicate, elapsed %v", len(seen), time.Since(shadowStart))
	createRoundMonitor(t, s)
	shadow := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": true})
	if shadow["items"] != float64(len(want)) {
		t.Fatal(shadow)
	}
	if got := callTestRound(t, s, roundInspect, nil); got["code"] != "not_found" {
		t.Fatal("shadow created round", got)
	}
	now := time.Now()
	prepared := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	elapsed := time.Since(now)
	if prepared["items"] != float64(len(want)) || prepared["tasks"] != float64(len(ids)) {
		t.Fatal(prepared)
	}
	staged := map[string]bool{}
	pages := 0
	var lastTask string
	var lastTurn int64
	for {
		page := callTestRound(t, s, roundInspect, map[string]any{"limit": 7, "after_id": lastTask, "after_turn_id": lastTurn})
		pages++
		for _, v := range page["observations"].([]any) {
			row := v.(map[string]any)
			key := fmt.Sprintf("%s/%.0f", row["task_id"], row["turn_id"])
			if staged[key] || !want[key] {
				t.Fatal(key)
			}
			staged[key] = true
		}
		c, ok := page["next_cursor"].(map[string]any)
		if !ok {
			break
		}
		lastTask = c["task_id"].(string)
		lastTurn = int64(c["turn_id"].(float64))
	}
	if len(staged) != len(want) {
		t.Fatal("missing durable items", len(staged))
	}
	t.Logf("new preparation 1 tool call, atomic first/last %v, %d keys audited in %d pages, no missing or duplicate", elapsed, len(staged), pages)

}

func callTestRound(t *testing.T, s *sessionDB, name string, params map[string]any) map[string]any {
	t.Helper()
	args := map[string]any{"id": "monitor", "generation": 1, "run_id": "one"}
	if name != roundInspect {
		args["expected_version"] = 1
	}
	for k, v := range params {
		args[k] = v
	}
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	out, rpc := s.callWork(context.Background(), workCaller{lane: laneMonitor, incarnation: "test"}, name, raw)
	if rpc != nil {
		t.Fatal(rpc)
	}
	value := out.(map[string]any)["content"].([]map[string]any)[0]["text"].(string)
	var decoded map[string]any
	if err = json.Unmarshal([]byte(value), &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}
func createRoundMonitor(t *testing.T, s *sessionDB) {
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "request_id": "monitor-create", "expected_version": 0, "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"platform","generation":1,"run":{"id":"one"}}`}})
}
func TestRoundEffectRecoveryAndAuthority(t *testing.T) {
	s, _ := newTestSessionDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker-1", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	ctx := context.Background()
	parent := workCaller{lane: laneParent, incarnation: "direct-parent"}
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Mimic a direct claim landing after discovery, including the single-held index.
	_, err = db.Exec("INSERT INTO sp_work_focus VALUES('a',1,'selection','parent','direct-parent','user request',1,'held','now',NULL,NULL,NULL)")
	if err != nil {
		t.Fatal(err)
	}
	blocked := callTestRound(t, s, roundIntent, args)
	if blocked["code"] != "conflict" {
		t.Fatal(blocked)
	}
	batch := callTestRound(t, s, roundNext, nil)
	if batch["items"].([]any)[0].(map[string]any)["action"] != "direct" {
		t.Fatal(batch)
	}
	_, err = db.Exec("UPDATE sp_work_focus SET state='released' WHERE task_id='a'")
	if err != nil {
		t.Fatal(err)
	}
	args["expected_book_version"] = 2
	if got := callTestRound(t, s, roundIntent, args); got["code"] != "conflict" {
		t.Fatal(got)
	}
	args["expected_book_version"] = 1
	got := callTestRound(t, s, roundIntent, args)
	if got["may_attempt"] != true {
		t.Fatal(got)
	}
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newSessionDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	retry := callTestRound(t, resumed, roundIntent, args)
	if retry["may_attempt"] != false || retry["operation_key"] != got["operation_key"] {
		t.Fatal(retry)
	}
	stale := callTestRound(t, resumed, roundIntent, map[string]any{"expected_version": 2})
	if stale["code"] == nil {
		t.Fatal(stale)
	}
	evidence := map[string]any{"task_id": "a", "turn_id": 0, "settlement": map[string]any{"state": "unknown", "owner": "monitor", "evidence": "acknowledgement unavailable", "next": "read worker receipt"}}
	for i := 0; i < 2; i++ {
		if result := callTestRound(t, resumed, roundSettle, evidence); result["recorded"] != true {
			t.Fatal(result)
		}
	}
	observed := callTestRound(t, resumed, roundInspect, nil)
	if observed["unknown"] != float64(1) || observed["pending"] != float64(0) {
		t.Fatal(observed)
	}
	item := observed["observations"].([]any)[0].(map[string]any)
	if item["action_intents"].([]any)[0].(map[string]any)["operation_key"] != got["operation_key"] {
		t.Fatal(item)
	}
	// Neither the inventory nor its observation creates a user turn.
	if task := mustWork(t, resumed, "task_get", map[string]any{"id": "a"}); task["turns_total"] != float64(0) {
		t.Fatal(task)
	}
	var view *roundTaskView
	db, err = resumed.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = resumed.workTx(ctx, db, func(tx *sql.Tx) error { var err error; view, err = latestRoundObservation(ctx, tx, "a"); return err })
	if err != nil || view == nil || view.Evidence != "acknowledgement unavailable" || view.Requested != nil {
		t.Fatal(view, err)
	}
	version := int64(1)
	dry := false
	if _, err = resumed.work(ctx, parent, roundPrepare, workArgs{ID: "monitor", RunID: "one", Generation: 1, ExpectedVersion: &version, DryRun: &dry}); err == nil {
		t.Fatal("parent prepared monitor work")
	}
}
