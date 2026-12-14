package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRoundDiscoveryParity(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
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
	digest := sha256.New()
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
				fmt.Fprintf(digest, "%s/%d\n", id, turn)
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
			fmt.Fprintf(digest, "%s/0\n", id)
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
	// The shadow mirrors roundSource, status filter included, so the parity it
	// claims is parity with what a round actually reads. Every fixture above is
	// planned, so the filter changes nothing here — it keeps the mirror a mirror.
	rows, err := db.Query("SELECT t.id,coalesce(u.id,0) FROM sp_work_tasks t LEFT JOIN sp_work_turns u ON u.task_id=t.id AND u.request IS NOT NULL AND u.ended_at IS NULL WHERE t.status IN ('planned','running')")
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
	if shadow["items"] != float64(len(want)) || shadow["sha256"] != fmt.Sprintf("%x", digest.Sum(nil)) {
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
		for _, v := range page["inventory"].([]any) {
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

func callTestRound(t *testing.T, s *managerWorkDB, name string, params map[string]any) map[string]any {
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
func createRoundMonitor(t *testing.T, s *managerWorkDB) {
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "request_id": "monitor-create", "expected_version": 0, "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"platform","generation":1,"run":{"id":"one"}}`}})
}

// A round ends on its last page, not on a per-item write. The call that
// recorded one is not on any lane's list, no listed tool sends a monitor to it,
// nothing dispatches it, and a monitor still holding the older list is told
// what is true rather than "unknown tool".
func TestRoundSettlementIsNeitherOfferedNorCallable(t *testing.T) {
	db, h := newTestManagerWorkDB(t)
	for _, caller := range []workCaller{{lane: laneMonitor, incarnation: "m1"}, {lane: laneParent, incarnation: "p1"}, {}} {
		for _, definition := range managerWorkDBToolDefinitions(true, caller) {
			name, _ := definition["name"].(string)
			text, _ := definition["description"].(string)
			if name == roundSettleTool {
				t.Fatalf("the %q lane is still offered %s", caller.lane, roundSettleTool)
			}
			if strings.Contains(text, roundSettleTool) {
				t.Fatalf("%s's description still sends a monitor to %s", name, roundSettleTool)
			}
		}
	}
	if isWorkTool(roundSettleTool) || isRoundTool(roundSettleTool) {
		t.Fatalf("%s is still dispatched", roundSettleTool)
	}
	if !containsString(laneNames(t, db, workCaller{lane: laneMonitor, incarnation: "m1"}), roundNext) {
		t.Fatal("the monitor lane lost the round pages along with the settlement call")
	}
	resp := managerWorkDBCall(t, h, "tools/call", map[string]any{"name": roundSettleTool, "arguments": map[string]any{}})
	if resp.Error == nil {
		t.Fatalf("%s = %+v, want a refusal", roundSettleTool, resp.Result)
	}
	if strings.Contains(resp.Error.Message, "unknown tool") {
		t.Fatalf("%s = %q, want the real answer rather than \"unknown tool\"", roundSettleTool, resp.Error.Message)
	}
	if !strings.Contains(resp.Error.Message, workRemovedToolSuccessor(roundSettleTool)) {
		t.Fatalf("%s = %q, want it to carry the answer", roundSettleTool, resp.Error.Message)
	}
}

// roundInventory is the whole stored inventory of one round, read straight from
// the table so a test can say the round's own pages changed nothing.
func roundInventory(t *testing.T, s *managerWorkDB) []string {
	t.Helper()
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query("SELECT monitor,generation,run,task,turn,position,priority FROM sp_work_round_item ORDER BY task,turn")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var monitor, run, task string
		var generation, turn, position, priority int64
		if err := rows.Scan(&monitor, &generation, &run, &task, &turn, &position, &priority); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s/%d/%s/%s/%d/%d/%d", monitor, generation, run, task, turn, position, priority))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Walking every page of a round writes nothing: the pages run out on their own,
// the inventory is byte-for-byte what preparation committed, and the counts and
// the audit page carry no per-item verdict for a later round to inherit. An
// interrupted walk is simply read again from the first page.
func TestRoundNextWalksEveryPageAndWritesNothing(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	want := map[string]bool{}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		newWorkTask(t, s, id, "make-"+id, nil)
		want[id+"/0"] = true
	}
	// One task with several open requests: its later ones must not crowd the
	// first page, and they still have to be reached before the walk ends.
	for i := 0; i < 4; i++ {
		result := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "fixture"}, "request_id": fmt.Sprintf("turn-a-%d", i)})
		want[fmt.Sprintf("a/%.0f", result["turn"].(map[string]any)["id"])] = true
		delete(want, "a/0")
	}
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(len(want)) || got["tasks"] != float64(5) {
		t.Fatal(got)
	}
	for _, key := range []string{"pending", "unknown"} {
		if _, ok := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})[key]; ok {
			t.Fatalf("preparation still counts %q", key)
		}
	}
	before := roundInventory(t, s)
	seen := map[string]bool{}
	args := map[string]any{"limit": 2}
	pages := 0
	for {
		page := callTestRound(t, s, roundNext, args)
		pages++
		if pages > len(want)+2 {
			t.Fatal("the pages never ran out")
		}
		items := page["items"].([]any)
		for i, v := range items {
			item := v.(map[string]any)
			key := fmt.Sprintf("%s/%.0f", item["task_id"], item["turn_id"])
			if seen[key] || !want[key] {
				t.Fatalf("page %d item %d = %s", pages, i, key)
			}
			seen[key] = true
			// The first page is one item per task, so no task's second request
			// arrives before every task's first.
			if pages == 1 && item["turn_id"].(float64) != float64(1) && item["turn_id"].(float64) != float64(0) {
				t.Fatalf("a later request came first: %v", item)
			}
		}
		cursor, more := page["next_cursor"].(map[string]any)
		if !more {
			if len(items) == 2 {
				// The last page is allowed to be full; it just has no cursor.
				t.Logf("the walk ended on a full page of %d", len(items))
			}
			break
		}
		args["after_id"] = cursor["task_id"]
		args["after_turn_id"] = cursor["turn_id"]
	}
	if len(seen) != len(want) {
		t.Fatalf("the walk reached %d of %d items in %d pages", len(seen), len(want), pages)
	}
	// Nothing in the walk, the count or the audit touched a row.
	after := callTestRound(t, s, roundInspect, map[string]any{"limit": 50})
	if after["items"] != float64(len(want)) || after["tasks"] != float64(5) {
		t.Fatal(after)
	}
	for _, key := range []string{"pending", "unknown", "observations"} {
		if _, ok := after[key]; ok {
			t.Fatalf("the audit still reports %q", key)
		}
	}
	for _, v := range after["inventory"].([]any) {
		row := v.(map[string]any)
		if _, ok := row["settlement"]; ok {
			t.Fatalf("the audit still carries a settlement: %v", row)
		}
		if _, ok := row["settled_at"]; ok {
			t.Fatalf("the audit still carries a settlement time: %v", row)
		}
	}
	if got := roundInventory(t, s); fmt.Sprint(got) != fmt.Sprint(before) {
		t.Fatalf("the walk wrote to the inventory:\n%v\n%v", before, got)
	}
	// Reading the same round again starts at the first page and sees the same
	// first item — an interrupted walk has nothing to resume from and needs none.
	first := callTestRound(t, s, roundNext, map[string]any{"limit": 2})["items"].([]any)
	if len(first) != 2 || first[0].(map[string]any)["task_id"] != "a" {
		t.Fatal(first)
	}
	if got := callTestRound(t, s, roundNext, map[string]any{"limit": 2, "after_id": "no-such-task", "after_turn_id": 0}); got["code"] != "not_found" {
		t.Fatal(got)
	}
	if got := roundInventory(t, s); fmt.Sprint(got) != fmt.Sprint(before) {
		t.Fatal("re-reading the round wrote to the inventory")
	}
}

// A slot the previous image served carries its own round items, settlement
// columns and partial indexes included, and some of them never settled. This
// image opens it, leaves every one of those rows alone, and runs a round on top
// of them without reading or writing a verdict.
func TestARoundSlotWithUnsettledItemsOpensAndKeepsThem(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "kept", "seed-kept", nil)
	// Put the item table back the way the settling image left it.
	workExec(t, s, "ALTER TABLE sp_work_round_item ADD COLUMN settlement TEXT")
	workExec(t, s, "ALTER TABLE sp_work_round_item ADD COLUMN settled TEXT")
	workExec(t, s, "DROP INDEX IF EXISTS sp_work_round_order")
	workExec(t, s, "CREATE INDEX sp_work_round_pending ON sp_work_round_item(monitor,generation,run,position,priority,task) WHERE settled IS NULL")
	workExec(t, s, "CREATE INDEX sp_work_round_waiting ON sp_work_round_item(monitor,task,turn) WHERE settled IS NULL")
	workExec(t, s, "CREATE INDEX sp_work_round_history ON sp_work_round_item(task,settled DESC) WHERE settled IS NOT NULL")
	workExec(t, s, "INSERT INTO sp_work_round VALUES('monitor',1,'old',1,'2026-12-01T00:00:00Z')")
	const settlement = `{"state":"unknown","owner":"monitor","evidence":"acknowledgement unavailable","next":"read worker receipt"}`
	workExec(t, s, "INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority,settlement,settled) VALUES('monitor',1,'old','kept',0,1,2,?,'2026-12-01T00:01:00Z')", settlement)
	workExec(t, s, "INSERT INTO sp_work_round_item(monitor,generation,run,task,turn,position,priority) VALUES('monitor',1,'old','never-settled',0,1,2)")

	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	// The open itself is what has to be proved, so a call goes through the
	// schema gate first.
	if task := mustWork(t, resumed, "task_get", map[string]any{"id": "kept"}); task["task"] == nil {
		t.Fatal(task)
	}
	if v := workRow(t, resumed, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionAnswerNotice {
		t.Fatalf("version = %d, want %d", v, workSchemaVersionAnswerNotice)
	}
	// Both old rows are still there, with the verdict and the blank the old
	// image left on them.
	kept := workRow(t, resumed, "SELECT settlement,settled FROM sp_work_round_item WHERE run='old' AND task='kept'")
	if kept["settlement"] != settlement || kept["settled"] != "2026-12-01T00:01:00Z" {
		t.Fatalf("the stored observation changed: %v", kept)
	}
	open := workRow(t, resumed, "SELECT count(*) AS n FROM sp_work_round_item WHERE run='old' AND settled IS NULL")
	if open["n"].(int64) != 1 {
		t.Fatalf("the never-settled row is gone: %v", open)
	}
	for _, index := range []string{"sp_work_round_pending", "sp_work_round_waiting", "sp_work_round_history"} {
		if n := workRow(t, resumed, "SELECT count(*) AS n FROM sqlite_master WHERE type='index' AND name=?", index)["n"].(int64); n != 1 {
			t.Errorf("the open dropped %s", index)
		}
	}
	if n := workRow(t, resumed, "SELECT count(*) AS n FROM sqlite_master WHERE type='index' AND name='sp_work_round_order'")["n"].(int64); n != 1 {
		t.Error("the open did not add the page index to an older slot")
	}
	// And a new round on the same slot neither inherits nor repeats the blank:
	// the old run's unsettled row gives this one no priority and no pending count.
	createRoundMonitor(t, resumed)
	prepared := callTestRound(t, resumed, roundPrepare, map[string]any{"dry_run": false})
	if prepared["items"] != float64(1) || prepared["tasks"] != float64(1) {
		t.Fatal(prepared)
	}
	if _, ok := prepared["pending"]; ok {
		t.Fatal("the new round counts a carry-over", prepared)
	}
	if p := workRow(t, resumed, "SELECT priority AS p FROM sp_work_round_item WHERE run='one' AND task='kept'")["p"].(int64); p != 2 {
		t.Fatalf("priority = %d, want the ordinary 2: the previous run's blank is not a priority any more", p)
	}
	batch := callTestRound(t, resumed, roundNext, nil)["items"].([]any)
	if len(batch) != 1 || batch[0].(map[string]any)["task_id"] != "kept" {
		t.Fatal(batch)
	}
	if _, more := callTestRound(t, resumed, roundNext, nil)["next_cursor"]; more {
		t.Fatal("a one-item round asked for another page")
	}
	if n := workRow(t, resumed, "SELECT count(*) AS n FROM sp_work_round_item WHERE run='one' AND settled IS NOT NULL")["n"].(int64); n != 0 {
		t.Fatal("the new round settled an item")
	}
}
func TestRoundEffectRecoveryAndAuthority(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker-1", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	ctx := context.Background()
	parent := workCaller{lane: laneParent, incarnation: "direct-parent"}
	setDirect := func(version int, state string) {
		mustWork(t, s, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "direct-" + state, "expected_book_version": version, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"direct_execution": map[string]any{"state": state, "selected_by": "parent"}}}})
	}
	setDirect(1, "active")
	args["expected_book_version"] = 2
	blocked := callTestRound(t, s, roundIntent, args)
	if blocked["code"] != "conflict" {
		t.Fatal(blocked)
	}
	batch := callTestRound(t, s, roundNext, nil)
	if batch["items"].([]any)[0].(map[string]any)["action"] != "direct" {
		t.Fatal(batch)
	}
	setDirect(2, "released")
	args["expected_book_version"] = 2
	if got := callTestRound(t, s, roundIntent, args); got["code"] != "conflict" {
		t.Fatal(got)
	}
	args["expected_book_version"] = 3
	got := callTestRound(t, s, roundIntent, args)
	if got["may_attempt"] != true {
		t.Fatal(got)
	}
	path := filepath.Dir(s.path)
	s.Close()
	resumed, err := newManagerWorkDB(path, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	retry := callTestRound(t, resumed, roundIntent, args)
	if retry["may_attempt"] != false || retry["operation_key"] != got["operation_key"] {
		t.Fatal(retry)
	}
	args["expected_version"] = 2
	stale := callTestRound(t, resumed, roundIntent, args)
	if stale["code"] != "conflict" {
		t.Fatal(stale)
	}

	args["expected_version"] = 1
	args["proof_id"] = "receipt-1"
	if denied := callTestRound(t, resumed, roundIntent, args); denied["code"] != "conflict" {
		t.Fatal(denied)
	}
	mustWork(t, resumed, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "record-refusal", "expected_book_version": 3, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"round_nonacceptance": map[string]any{"proof_id": "receipt-1", "target": "worker-1", "operation_key": got["operation_key"], "outcome": "not_accepted", "evidence": "receiver refused before enqueue"}}}})
	args["expected_book_version"] = 4
	for _, expect := range []bool{true, false} {
		r := callTestRound(t, resumed, roundIntent, args)
		if r["may_attempt"] != expect || r["operation_key"] != got["operation_key"] {
			t.Fatal(r)
		}
	}
	// The reservation is what the audit page carries — the round records no
	// reading of its own beside it.
	observed := callTestRound(t, resumed, roundInspect, nil)
	item := observed["inventory"].([]any)[0].(map[string]any)
	if item["action_intents"].([]any)[0].(map[string]any)["operation_key"] != got["operation_key"] {
		t.Fatal(item)
	}
	// The inventory creates no user turn.
	if task := mustWork(t, resumed, "task_get", map[string]any{"id": "a"}); task["turns_total"] != float64(0) {
		t.Fatal(task)
	}
	page, err := resumed.workTasksView(ctx, workArgs{})
	if err != nil {
		t.Fatal(err)
	}
	// The work view is the task's own record. A round adds no second answer to
	// it, so a reader of the task cannot find a stale verdict beside it.
	raw, err := json.Marshal(page.(map[string]any)["tasks"].([]workTaskView)[0])
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("monitor_observation")) {
		t.Fatalf("the work view still carries a round's own observation: %s", raw)
	}
	version := int64(1)
	dry := false
	if _, err = resumed.work(ctx, parent, roundPrepare, workArgs{ID: "monitor", RunID: "one", Generation: 1, ExpectedVersion: &version, DryRun: &dry}); err == nil {
		t.Fatal("parent prepared monitor work")
	}
}

// Both arms use a real slot, loopback worker admission and matching final/end.
// The runner alone is local and synthetic, so these timings include neither
// remote queue pressure nor model inference.
func TestRoundWorkerWaitAndAdmission(t *testing.T) {
	for _, mode := range []string{"legacy", "platform"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := newTestManagerWorkDB(t)
			createRoundMonitor(t, s)
			ids := []string{"task-a", "task-b"}
			for _, id := range ids {
				newWorkTask(t, s, id, "create-"+id, nil)
				mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "request-" + id, "turn": map[string]any{"request": "read fixture"}})
			}
			start := time.Now()
			var first, last time.Duration
			var calls int
			if mode == "platform" {
				got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
				if got["items"] != float64(len(ids)) {
					t.Fatal(got)
				}
				first = time.Since(start)
				last = first
				calls++
			} else {
				page := mustWork(t, s, "task_list", nil)
				calls++
				if len(page["tasks"].([]any)) != 2 {
					t.Fatal(page)
				}
				for _, id := range ids {
					mustWork(t, s, "task_get", map[string]any{"id": id})
					book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
					turns := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true})
					selected := turns["turns"].([]any)[0].(map[string]any)["id"]
					mustWork(t, s, taskBookPutTool, map[string]any{"task_id": id, "request_id": "prepare-" + id, "expected_book_version": book["book_version"], "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"pending_turn": selected}}})
					calls += 4
					last = time.Since(start)
					if first == 0 {
						first = last
					}
				}
			}
			var waits []time.Duration
			for i, id := range ids {
				turnID := int64(i + 1)
				var key string
				if mode == "platform" {
					// The pages are a read, so the second task is reached with
					// the cursor the first page ended on rather than by taking
					// the first item out of the inventory.
					args := map[string]any{"limit": 1}
					if i > 0 {
						args["after_id"] = ids[i-1]
						args["after_turn_id"] = int64(i)
					}
					batch := callTestRound(t, s, roundNext, args)
					entry := batch["items"].([]any)[0].(map[string]any)
					if entry["task_id"] != id || int64(entry["turn_id"].(float64)) != turnID {
						t.Fatal(entry)
					}
				}
				call := func(name string, fields map[string]any) map[string]any {
					if mode == "platform" && name == "turn_dispatch" {
						if key == "" {
							book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
							intent := callTestRound(t, s, roundIntent, map[string]any{"task_id": id, "turn_id": turnID, "action": "assign", "operation_target": fields["operation_target"], "claim_token": fields["claim_token"], "task_version": fields["expected_version"], "expected_turn_version": fields["expected_turn_version"], "expected_book_version": book["book_version"]})
							if intent["may_attempt"] != true {
								t.Fatal(intent)
							}
							key = intent["operation_key"].(string)
						}
						fields["operation_key"] = key
					}
					return mustWork(t, s, name, fields)
				}
				answer := dispatchFixtureTurn(t, s, call, id, "dispatch-"+id, turnID, "read fixture")
				waits = append(waits, answer.acceptedAt.Sub(start))
				answerWorkTurn(t, s, id, "dispatch-"+id, turnID, answer)
				if mode == "platform" {
					// The worker's receipt on its own turn is what says the
					// instruction landed, and asking the round to send the same
					// assignment again is refused on that record.
					if ticket := workRow(t, s, "SELECT ticket FROM sp_work_turn_admin WHERE turn_id=?", turnID)["ticket"]; ticket == nil || ticket == "" {
						t.Fatalf("%s kept no worker receipt on turn %d", id, turnID)
					}
					book := mustWork(t, s, taskBookGetTool, map[string]any{"task_id": id})
					again := callTestRound(t, s, roundIntent, map[string]any{"task_id": id, "turn_id": turnID, "action": "assign", "operation_target": "worker-" + id, "task_version": 1, "expected_turn_version": 1, "expected_book_version": book["book_version"]})
					if again["may_attempt"] != false && again["code"] != "conflict" {
						t.Fatalf("%s was cleared to send its instruction a second time: %v", id, again)
					}
				}
			}
			t.Logf("%s preparation calls=%d, first/last durable intent=%v/%v, loopback worker receipt waits=%v longest=%v", mode, calls, first, last, waits, waits[len(waits)-1])
		})
	}
}

func TestRoundRollbackRefusesAnAmbiguousSend(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "a", "create-a", nil)
	appendResult := mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "original request"}, "request_id": "submit"})
	id := appendResult["turn"].(map[string]any)["id"]
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	claim := mustWork(t, s, "turn_patch", map[string]any{"task_id": "a", "turn_id": id, "request_id": "take", "turn": map[string]any{"started_at": "2026-11-30T00:00:00Z", "instruction": "read fixture"}})
	task := mustWork(t, s, "task_get", map[string]any{"id": "a"})
	grant := callTestRound(t, s, roundIntent, map[string]any{"task_id": "a", "turn_id": id, "task_version": 1, "expected_turn_version": task["turn_version"], "expected_book_version": task["book_version"], "claim_token": claim["claim_token"], "action": "assign", "operation_target": "worker-a"})
	if grant["may_attempt"] != true {
		t.Fatal(grant)
	}
	mustWork(t, s, monitorPutTool, map[string]any{"id": "monitor", "expected_version": 1, "request_id": "rollback", "monitor": map[string]any{"title": "fixture", "state": "running", "note": `{"dispatch_mode":"legacy","generation":2}`}})
	send := map[string]any{"task_id": "a", "turn_id": id, "request_id": "old-attempt", "claim_token": claim["claim_token"], "operation_key": grant["operation_key"], "operation_target": "worker-a", "dispatch_state": "intended"}
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
	if r := callTestRound(t, s, roundNext, nil); r["code"] != "conflict" {
		t.Fatal(r)
	}
	// The round is still readable during the rollback, and its item is still
	// exactly the one the reservation hangs off.
	if r := callTestRound(t, s, roundInspect, nil); r["items"] != float64(1) || len(r["inventory"].([]any)) != 1 {
		t.Fatal(r)
	}
	proof := map[string]any{"operation_key": grant["operation_key"], "target": "worker-a", "proof_id": "refusal", "outcome": "not_accepted", "evidence": "fixture receiver refused before enqueue"}
	mustWork(t, s, taskBookPutTool, map[string]any{"task_id": "a", "request_id": "audit", "expected_book_version": 1, "record": map[string]any{"stage": "planned", "owner": "monitor", "sessions": []any{}, "details": map[string]any{"round_nonacceptance": proof}}})
	send["observed"] = "not_accepted"
	send["proof_id"] = "refusal"
	send["expected_book_version"] = 2
	send["request_id"] = "recovered"
	got := mustWork(t, s, "turn_dispatch", send)
	if got["operation_key"] != grant["operation_key"] {
		t.Fatal(got)
	}
	send["request_id"] = "duplicate-proof"
	wantWorkCode(t, s, "turn_dispatch", send, "conflict")
}

func TestRoundPartialInventoryAndFairBatches(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	for _, id := range []string{"a", "b", "c"} {
		newWorkTask(t, s, id, "make-"+id, nil)
	}
	for i := 0; i < 3; i++ {
		mustWork(t, s, "turn_append", map[string]any{"task_id": "a", "turn": map[string]any{"request": "fixture"}, "request_id": fmt.Sprintf("turn-%d", i)})
	}
	db, err := s.handle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TEMP TRIGGER fail_inventory BEFORE INSERT ON sp_work_round_item WHEN NEW.task='b' BEGIN SELECT RAISE(ABORT,'fixture'); END")
	if err != nil {
		t.Fatal(err)
	}
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["code"] != "storage_error" {
		t.Fatal(got)
	}
	if got := callTestRound(t, s, roundInspect, nil); got["code"] != "not_found" {
		t.Fatal("partial inventory survived", got)
	}
	if _, err = db.Exec("DROP TRIGGER fail_inventory"); err != nil {
		t.Fatal(err)
	}
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(5) {
		t.Fatal(got)
	}
	mustWork(t, s, "task_delete", map[string]any{"id": "b", "request_id": "retire-b", "expected_version": 1})
	// Position is what interleaves the inventory, so the first page of three is
	// one item per task: the busy task's later requests wait behind them.
	first := callTestRound(t, s, roundNext, map[string]any{"limit": 3})
	batch := first["items"].([]any)
	if len(batch) != 3 {
		t.Fatal("a task monopolized the page", batch)
	}
	for i, v := range batch {
		item := v.(map[string]any)
		if item["task_id"] != []string{"a", "b", "c"}[i] {
			t.Fatal(item)
		}
		// A task deleted after preparation is reported on its own item rather
		// than taking the page down with it.
		if item["task_id"] == "b" && item["error"].(map[string]any)["code"] != "not_found" {
			t.Fatal(item)
		}
	}
	cursor := first["next_cursor"].(map[string]any)
	rest := callTestRound(t, s, roundNext, map[string]any{"limit": 6, "after_id": cursor["task_id"], "after_turn_id": cursor["turn_id"]})
	tail := rest["items"].([]any)
	if len(tail) != 2 || tail[0].(map[string]any)["turn_id"] != float64(2) || tail[1].(map[string]any)["turn_id"] != float64(3) {
		t.Fatal(tail)
	}
	if _, more := rest["next_cursor"]; more {
		t.Fatal("the walk asked for a page past the last item", rest)
	}
	audit := callTestRound(t, s, roundInspect, nil)
	if audit["items"] != float64(5) || audit["tasks"] != float64(3) {
		t.Fatal(audit)
	}
}

func TestRoundInheritsActualDirectHold(t *testing.T) {
	if !isWorkTool("task_direct_claim") {
		t.Skip("slot version predates the direct writer")
	}
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "a", "create-a", nil)
	createRoundMonitor(t, s)
	callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	args := map[string]any{"task_id": "a", "turn_id": 0, "action": "assign", "operation_target": "worker", "task_version": 1, "expected_turn_version": 1, "expected_book_version": 1}
	grant := callTestRound(t, s, roundIntent, args)
	if grant["may_attempt"] != true {
		t.Fatal(grant)
	}
	result, rpc := s.callWork(context.Background(), workCaller{lane: laneParent, incarnation: "direct-parent"}, "task_direct_claim", json.RawMessage(`{"task_id":"a","request_id":"claim-a","selection_id":"selection","expected_version":1,"basis":"user direct request"}`))
	if rpc != nil {
		t.Fatal(rpc)
	}
	var claim struct {
		Task struct {
			Intents []roundEffect `json:"action_intents"`
		} `json:"task"`
	}
	payload := result.(map[string]any)["content"].([]map[string]any)[0]["text"].(string)
	if err := json.Unmarshal([]byte(payload), &claim); err != nil || len(claim.Task.Intents) != 1 || claim.Task.Intents[0].Key != grant["operation_key"] {
		t.Fatal(payload, err)
	}
	if denied := callTestRound(t, s, roundIntent, args); denied["code"] != "conflict" {
		t.Fatal(denied)
	}
	batch := callTestRound(t, s, roundNext, nil)["items"].([]any)
	if batch[0].(map[string]any)["action"] != "direct" {
		t.Fatal(batch)
	}
}

// A person's unstarted review answer comes ahead of other open turns in a
// round. The turn's own origin says it is one, so this holds whether or not the
// wake reached the monitor lane — the case the round exists to catch.
func TestRoundPutsAnUnstartedReviewAnswerFirst(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	for _, id := range []string{"a", "b"} {
		newWorkTask(t, s, id, "make-"+id, nil)
		mustWork(t, s, "turn_append", map[string]any{"task_id": id, "turn": map[string]any{"request": "fixture"}, "request_id": "turn-" + id})
	}
	answered := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='b'")["id"].(int64)
	workExec(t, s, "INSERT INTO sp_work_turn_origin (turn_id,origin,source_id,author) VALUES (?,?,?,?)",
		answered, workTurnOriginReviewAnswer, "app-req-1", "user-1")

	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(2) {
		t.Fatal(got)
	}
	batch := callTestRound(t, s, roundNext, map[string]any{"limit": 1})["items"].([]any)
	if len(batch) != 1 || batch[0].(map[string]any)["task_id"] != "b" {
		t.Fatalf("the first item = %v, want the task holding the review answer", batch)
	}
}

// A regular round reads the work that is under way or waiting to start. A task
// that has left those two statuses is out of the round from the query onwards,
// and that removes two kinds of item the wider query produced: the registration
// row a task gets when it has no open request, and the request row of a task
// that does still hold one. The dry run and the real preparation agree about
// the set, and the person's own reads are untouched by the narrower round.
func TestRoundReadsOnlyPlannedAndRunningTasks(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)

	// In scope: one registration with no turn yet, and one running task.
	newWorkTask(t, s, "plan", "make-plan", nil)
	newWorkTask(t, s, "run", "make-run", map[string]any{"status": workStatusRunning})
	mustWork(t, s, "turn_append", map[string]any{"task_id": "run", "request_id": "ask-run", "turn": map[string]any{"request": "fixture"}})

	// Out of scope, reached the way the status table allows. The events leave
	// these with no open request, so what the wider query gave them was the
	// registration row — which is exactly what goes away.
	walked := []string{"rev", "done", "off"}
	newWorkTask(t, s, "rev", "make-rev", map[string]any{"status": workStatusReview})
	newWorkTask(t, s, "done", "make-done", map[string]any{"status": workStatusCompleted})
	newWorkTask(t, s, "off", "make-off", map[string]any{"status": workStatusCancelled})

	// Out of scope while still holding an open request. The request is appended
	// while the task is planned and the status is moved under it, which is the
	// only shape that carries one — including the old word this image does not
	// know, which reads as unknown rather than as itself.
	holding := map[string]string{
		"hold-rev":  workStatusReview,
		"hold-done": workStatusCompleted,
		"hold-off":  workStatusCancelled,
		"odd":       legacyBlockedWord,
	}
	for id, status := range holding {
		newWorkTask(t, s, id, "make-"+id, nil)
		mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "ask-" + id, "turn": map[string]any{"request": "fixture"}})
		workExec(t, s, "UPDATE sp_work_tasks SET status=? WHERE id=?", status, id)
	}
	// The exclusions have to be exclusions of real candidates: each of these
	// holds an open request the wider query would have inventoried.
	for id := range holding {
		open := workRow(t, s, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id=? AND request IS NOT NULL AND ended_at IS NULL", id)["n"].(int64)
		if open != 1 {
			t.Fatalf("fixture %s holds %d open requests, want 1", id, open)
		}
	}
	for _, id := range walked {
		open := workRow(t, s, "SELECT count(*) AS n FROM sp_work_turns WHERE task_id=? AND request IS NOT NULL AND ended_at IS NULL", id)["n"].(int64)
		if open != 0 {
			t.Fatalf("fixture %s unexpectedly holds an open request (%d); the registration case is no longer what it tests", id, open)
		}
	}

	// The person's own reads are unchanged: the narrower round is not a
	// narrower slot.
	listed := map[string]string{}
	for _, v := range mustWork(t, s, "task_list", map[string]any{})["tasks"].([]any) {
		row := v.(map[string]any)
		listed[row["id"].(string)], _ = row["status"].(string)
	}
	for id := range holding {
		if _, ok := listed[id]; !ok {
			t.Fatalf("task_list dropped %s: %v", id, listed)
		}
	}
	for _, id := range append([]string{"plan", "run"}, walked...) {
		if _, ok := listed[id]; !ok {
			t.Fatalf("task_list dropped %s: %v", id, listed)
		}
	}
	if listed["odd"] != "unknown" {
		t.Fatalf("the old word did not read as unknown: %q", listed["odd"])
	}
	// And each out-of-scope task's own request is still readable on the task.
	for id := range holding {
		if turns := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true})["turns"].([]any); len(turns) != 1 {
			t.Fatalf("turn_list lost %s's open request: %v", id, turns)
		}
	}

	runTurn := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='run' AND request IS NOT NULL AND ended_at IS NULL ORDER BY id LIMIT 1")["id"].(int64)
	order := []string{"plan/0", fmt.Sprintf("run/%d", runTurn)}
	want := map[string]bool{order[0]: true, order[1]: true}

	// The dry run counts the same set and fingerprints it in the agreed order
	// (task id ascending, then turn id ascending).
	digest := sha256.New()
	for _, key := range order {
		fmt.Fprintf(digest, "%s\n", key)
	}
	shadow := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": true})
	if shadow["items"] != float64(len(want)) || shadow["tasks"] != float64(2) {
		t.Fatalf("dry run = %v, want the two in-scope tasks", shadow)
	}
	if shadow["sha256"] != fmt.Sprintf("%x", digest.Sum(nil)) {
		t.Fatalf("dry run fingerprinted a different set: %v", shadow)
	}

	// The real preparation commits exactly what the dry run counted.
	prepared := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	if prepared["items"] != float64(len(want)) || prepared["tasks"] != float64(2) {
		t.Fatalf("prepared = %v, want the two in-scope tasks", prepared)
	}
	for _, row := range roundInventory(t, s) {
		parts := strings.Split(row, "/")
		if key := parts[3] + "/" + parts[4]; !want[key] {
			t.Fatalf("the inventory holds an out-of-scope item: %s", row)
		}
	}

	// Paging and the audit read the same set, and neither invents a page.
	seen := map[string]bool{}
	args := map[string]any{"limit": 1}
	for {
		page := callTestRound(t, s, roundNext, args)
		for _, v := range page["items"].([]any) {
			item := v.(map[string]any)
			seen[fmt.Sprintf("%s/%.0f", item["task_id"], item["turn_id"])] = true
		}
		cursor, more := page["next_cursor"].(map[string]any)
		if !more {
			break
		}
		args["after_id"], args["after_turn_id"] = cursor["task_id"], cursor["turn_id"]
	}
	if len(seen) != len(want) {
		t.Fatalf("the walk reached %v, want %v", seen, want)
	}
	audit := callTestRound(t, s, roundInspect, map[string]any{"limit": 50})
	if audit["items"] != float64(len(want)) || audit["tasks"] != float64(2) {
		t.Fatalf("audit = %v", audit)
	}
	for _, v := range audit["inventory"].([]any) {
		item := v.(map[string]any)
		if key := fmt.Sprintf("%s/%.0f", item["task_id"], item["turn_id"]); !want[key] {
			t.Fatalf("the audit holds an out-of-scope item: %s", key)
		}
	}
}

// A slot whose every task has left planned and running prepares an empty round
// and says so, rather than refusing or inventing an item to have something to
// return. The round is still a round: it is readable, it ends on its first
// page, and a second preparation of the same run returns the same empty set.
func TestRoundWithNothingPlannedOrRunningIsEmptyRatherThanAbsent(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "rev", "make-rev", map[string]any{"status": workStatusReview})
	newWorkTask(t, s, "done", "make-done", map[string]any{"status": workStatusCompleted})

	shadow := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": true})
	if shadow["items"] != float64(0) || shadow["tasks"] != float64(0) {
		t.Fatalf("dry run = %v, want an empty set", shadow)
	}
	// The empty fingerprint is the digest of nothing, not an absent field.
	if shadow["sha256"] != fmt.Sprintf("%x", sha256.New().Sum(nil)) {
		t.Fatalf("empty dry run fingerprint = %v", shadow["sha256"])
	}
	prepared := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	if prepared["items"] != float64(0) || prepared["tasks"] != float64(0) {
		t.Fatalf("prepared = %v, want an empty set", prepared)
	}
	// Prepared, not absent: the audit finds the round rather than not_found.
	audit := callTestRound(t, s, roundInspect, nil)
	if audit["items"] != float64(0) || audit["prepared_at"] == nil {
		t.Fatalf("audit = %v, want a prepared but empty round", audit)
	}
	if len(audit["inventory"].([]any)) != 0 {
		t.Fatal(audit)
	}
	batch := callTestRound(t, s, roundNext, nil)
	if len(batch["items"].([]any)) != 0 {
		t.Fatal(batch)
	}
	if _, more := batch["next_cursor"]; more {
		t.Fatal("an empty round asked for another page", batch)
	}
	// Calling the same run again returns the same empty set rather than
	// re-indexing or refusing.
	if again := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); again["items"] != float64(0) {
		t.Fatal(again)
	}
}

// A task that leaves planned or running after its round was prepared keeps its
// inventoried item — the round is a snapshot, and re-reading it is not
// re-deciding it. What stops the round acting on that item is the pre-send
// fence, which reads the task's status as it is now.
func TestRoundKeepsItsSnapshotButTheSendFenceStillReadsTheTaskNow(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	newWorkTask(t, s, "a", "make-a", nil)
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false}); got["items"] != float64(1) {
		t.Fatal(got)
	}
	// It leaves the round's scope after the snapshot was taken.
	walkWorkTaskTo(t, s, "a", "move-a", map[string]any{
		"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
		"completion_criteria": "PR 이 머지되면 끝",
	}, workStatusReview)
	if status := workRow(t, s, "SELECT status FROM sp_work_tasks WHERE id='a'")["status"]; status != workStatusReview {
		t.Fatalf("fixture did not reach review: %v", status)
	}
	// The snapshot is unchanged and still readable.
	if audit := callTestRound(t, s, roundInspect, nil); audit["items"] != float64(1) {
		t.Fatalf("the prepared round lost its item: %v", audit)
	}
	if len(callTestRound(t, s, roundNext, nil)["items"].([]any)) != 1 {
		t.Fatal("the page dropped the inventoried item")
	}
	// But nothing may be sent for it: the fence reads the task now.
	task := mustWork(t, s, "task_get", map[string]any{"id": "a"})
	turn := workRow(t, s, "SELECT id FROM sp_work_turns WHERE task_id='a' AND ended_at IS NULL ORDER BY id LIMIT 1")["id"].(int64)
	denied := callTestRound(t, s, roundIntent, map[string]any{
		"task_id": "a", "turn_id": turn, "action": "assign", "operation_target": "worker-a",
		"task_version": task["task"].(map[string]any)["version"], "expected_turn_version": task["turn_version"],
		"expected_book_version": task["book_version"],
	})
	if denied["code"] != "conflict" {
		t.Fatalf("a task out of planned and running was cleared to send: %v", denied)
	}
}

// The backstop survives the narrower round. A person's submitted review answer
// receives the task as planned in the transaction that stores their words, so
// the task the answer notice may have missed is in the next round's scope by
// the time the round looks — and its unstarted answer turn still comes first.
// This is the one path the planned/running filter could have cut, so it is
// asserted on the real review-answer write rather than on a hand-made origin row.
func TestARoundStillCatchesASubmittedReviewAnswer(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	createRoundMonitor(t, s)
	// Another planned task so "the answer comes first" is a real ordering
	// rather than the only item there was.
	newWorkTask(t, s, "other", "make-other", nil)
	mustWork(t, s, "turn_append", map[string]any{"task_id": "other", "request_id": "ask-other", "turn": map[string]any{"request": "fixture"}})

	newWorkTask(t, s, "asked", "make-asked", map[string]any{"status": workStatusReview})
	if status := workRow(t, s, "SELECT status FROM sp_work_tasks WHERE id='asked'")["status"]; status != workStatusReview {
		t.Fatalf("fixture did not reach review: %v", status)
	}
	// While it is at review it is out of the round's scope.
	if got := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": true}); got["tasks"] != float64(1) {
		t.Fatalf("a task at review was in scope: %v", got)
	}

	// The person submits. The same transaction takes the task out of review.
	if _, _, err := storeReviewAnswer(t, s, "app-answer-1", "asked", "권한이 붙었다", nil); err != nil {
		t.Fatal(err)
	}
	if status := workRow(t, s, "SELECT status FROM sp_work_tasks WHERE id='asked'")["status"]; status != workStatusPlanned {
		t.Fatalf("a submitted review answer left the task at %v, want %s", status, workStatusPlanned)
	}

	// So the next round sees it, and the unstarted answer turn is served first.
	prepared := callTestRound(t, s, roundPrepare, map[string]any{"dry_run": false})
	if prepared["tasks"] != float64(2) {
		t.Fatalf("the answered task is not in the round: %v", prepared)
	}
	batch := callTestRound(t, s, roundNext, map[string]any{"limit": 1})["items"].([]any)
	if len(batch) != 1 || batch[0].(map[string]any)["task_id"] != "asked" {
		t.Fatalf("the first item = %v, want the task holding the review answer", batch)
	}
}
