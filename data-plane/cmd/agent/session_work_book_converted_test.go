package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// armBookTripwire makes the retired name unresolvable on a converted slot.
//
// A view onto a table that does not exist fails at name resolution, for reads
// and for writes alike, so any statement anywhere in the product that still
// mentions sp_work_task_book errors instead of quietly finding nothing. It is a
// real detector rather than an assertion about the source: a JOIN added
// tomorrow would trip it.
//
// It is armed only after the conversion, when the name is genuinely free — on a
// slot that still has the table this would be a lie.
func armBookTripwire(t *testing.T, s *managerWorkDB) {
	t.Helper()
	if workTableIsThere(t, s, "sp_work_task_book") {
		t.Fatal("the tripwire is only honest on a converted slot")
	}
	workExec(t, s, "CREATE VIEW sp_work_task_book AS SELECT 1 AS task_id FROM sp_work_tripwire_absent")
}

// The tripwire really does fire. Without this the pass below could be green
// because nothing was watching.
func TestTheBookTripwireFiresOnAnyMentionOfTheName(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	armBookTripwire(t, s)
	ctx := context.Background()
	db, err := s.handle(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"SELECT count(*) FROM sp_work_task_book",
		"INSERT INTO sp_work_task_book(task_id,stage,owner,sessions,details) VALUES ('a','','','[]','{}')",
	} {
		if _, err := db.ExecContext(ctx, statement); err == nil {
			t.Fatalf("the tripwire did not fire on %q", statement)
		}
	}
}

// A converted slot, driven through both lanes' real surfaces with the retired
// name armed: everything a person reads and everything a lane writes works, and
// nothing anywhere reaches for the old table.
func TestBothLanesWorkOnAConvertedSlotWithTheOldNameArmed(t *testing.T) {
	db, parent, monitor := newLaneTestDB(t)
	unmigratedSlot(t, db)
	// Until the owner converts it, the slot's bookkeeping is live and both
	// lanes are offered it.
	for lane, caller := range map[string]workCaller{"parent": parent, "monitor": monitor} {
		offered := laneNames(t, db, caller)
		if !containsString(offered, taskBookGetTool) || !containsString(offered, taskBookPutTool) {
			t.Fatalf("the %s lane of an unconverted slot is not offered its bookkeeping: %v", lane, offered)
		}
		if containsString(offered, taskCancelBackfillTool) != (lane == "monitor") {
			t.Fatalf("%s belongs to the monitor lane of an unconverted slot; the %s lane is offered %v", taskCancelBackfillTool, lane, offered)
		}
	}
	const id = "task-lanes"
	const body = "무엇을: 전환된 슬롯에서 양 레인을 돌린다\n\n왜: 사람이 읽는 본문이 그대로인지는 추론이 아니라 측정이다"

	newWorkTask(t, db, id, "seed-"+id, map[string]any{"description": body, "status": workStatusRunning})
	seedTaskBook(t, db, id, map[string]any{
		"approval": map[string]any{"scope": "merge", "restrictions": []any{"한 레포"}},
	})
	workExec(t, db, "UPDATE sp_work_task_book SET sessions=? WHERE task_id=?",
		`[{"id":"book-only-lanes","seq":7,"end_seq":9}]`, id)

	// Convert through the owner's own route, then arm the name.
	o := newBookOperator(t, db)
	_, run := o.backup()
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("the conversion did not finish: %d %v", code, applied)
	}
	armBookTripwire(t, db)

	// The retired pair leaves both lanes' lists with the conversion: a model
	// that is shown it calls it, and the only answer left is a refusal.
	for lane, caller := range map[string]workCaller{"parent": parent, "monitor": monitor} {
		offered := laneNames(t, db, caller)
		if !containsString(offered, taskCompletionVerdictTool) {
			t.Fatalf("the %s lane is not offered the verdict call: %v", lane, offered)
		}
		if containsString(offered, taskBookGetTool) || containsString(offered, taskBookPutTool) {
			t.Fatalf("the %s lane is still offered the retired pair: %v", lane, offered)
		}
		if containsString(offered, taskCancelBackfillTool) {
			t.Fatalf("the %s lane is still offered %s, which reads nothing but the retired bookkeeping: %v", lane, taskCancelBackfillTool, offered)
		}
	}

	// A caller holding an older list still gets an answer it can act on: the
	// refusal is the retirement's — not a missing table, and not a lane error.
	for lane, caller := range map[string]workCaller{"parent": parent, "monitor": monitor} {
		got, rpcError := laneTool(t, db, caller, taskBookGetTool, map[string]any{"task_id": id})
		if rpcError != "" {
			t.Fatalf("the %s lane answered an rpc error rather than the retirement: %s", lane, rpcError)
		}
		if got["code"] != "not_found" {
			t.Fatalf("the %s lane read the retired record: %v", lane, got)
		}
		if message, _ := got["error"].(string); !strings.Contains(message, "retired") {
			t.Fatalf("the %s lane's refusal is not the retirement's: %v", lane, got)
		}
	}

	// What a person reads: the list and the detail answer, and the body is
	// byte-for-byte what was written, newlines and all.
	page := mustWork(t, db, "task_list", map[string]any{"status": workStatusRunning})
	var listed string
	for _, row := range page["tasks"].([]any) {
		if entry := row.(map[string]any); entry["id"] == id {
			listed, _ = entry["description"].(string)
		}
	}
	if listed != body {
		t.Fatalf("the list's description differs:\n got %q\nwant %q", listed, body)
	}
	detail := mustWork(t, db, "task_get", map[string]any{"id": id})
	if got := detail["task"].(map[string]any)["description"]; got != body {
		t.Fatalf("the detail's description differs:\n got %q\nwant %q", got, body)
	}

	// The preserved facts are on that same authorized read, and neither is a
	// permission: the held relation says nothing official accounts for it, and
	// its retention and cursor marks stay marks.
	holds := detail["session_holds"].([]any)
	if len(holds) != 1 {
		t.Fatalf("the preserved relation is not readable: %v", detail["session_holds"])
	}
	held := holds[0].(map[string]any)
	if held["session_id"] != "book-only-lanes" || held["accounted_by_official_records"] != false ||
		held["had_cursor_mark"] != true {
		t.Fatalf("the preserved relation lost its marks: %v", held)
	}
	limits := detail["restrictions"].([]any)
	if len(limits) != 1 || limits[0].(map[string]any)["action"] != "merge" {
		t.Fatalf("the preserved limit is not readable: %v", detail["restrictions"])
	}

	// A real review: the question and the choices a person is shown land, are
	// read back, and are protected while the question is open.
	turn, result := takeWorkTurn(t, db, id, "ask")
	answerWorkTurn(t, db, id, "ask", turn, result)
	opened := openOneReview(t, db, id, "decide", repoApproval())
	if opened["already_open"] != false {
		t.Fatalf("the review did not open: %v", opened)
	}
	open, waiting, _ := reviewOpenOf(t, db, id)
	if !waiting || open["question"] == nil {
		t.Fatalf("the open decision is not readable: %v", open)
	}
	latest := mustWork(t, db, "task_get", map[string]any{"id": id})["latest_turn"].(map[string]any)
	if latest["question"] == nil || latest["choices"] == nil {
		t.Fatalf("the question and choices a person is shown are not on the turn: %v", latest)
	}
	// The stored trigger still protects them, from the official records.
	if _, code := workCall(t, db, "turn_patch", map[string]any{
		"task_id": id, "turn_id": int64(latest["id"].(float64)), "request_id": "rewrite-1",
		"expected_version": taskVersionOf(t, db, id), "expected_turn_version": turnVersionOfTask(t, db, id),
		"turn": map[string]any{"question": nil, "choices": nil}}); code == "" {
		t.Fatal("the outstanding question was cleared while somebody was waiting")
	}

	// Nothing in any of that reached for the old table.
	if workTableIsThere(t, db, "sp_work_task_book") {
		t.Fatal("something recreated the retired table")
	}
}

// An unmigrated slot and a converted one, side by side, each keeping its own
// contract: the old receipt replays identically, the same key with other
// arguments is refused, a new write is refused on the converted slot and still
// lands on the unmigrated one — across a restart of both.
func TestTwoSlotsKeepTheirOwnContractsAcrossARestart(t *testing.T) {
	ctx := context.Background()
	legacyDir, convertedDir := t.TempDir(), t.TempDir()
	legacy := aSlotOnDisk(t, legacyDir)
	converted := aSlotOnDisk(t, convertedDir)

	const id = "task-two"
	for _, s := range []*managerWorkDB{legacy, converted} {
		newWorkTask(t, s, id, "seed-"+id, nil)
		seedTaskBook(t, s, id, map[string]any{})
	}

	// One write committed on each while both still carried the table.
	committed := func(s *managerWorkDB) map[string]any {
		return map[string]any{
			"task_id": id, "request_id": "book-1",
			"expected_book_version": bookVersionFromTaskGet(t, s, id),
			"record": map[string]any{
				"stage": "진행", "owner": "silas", "sessions": []any{},
				"details": map[string]any{"note": "전환 전에 커밋됐다"},
			},
		}
	}
	legacyArgs, convertedArgs := committed(legacy), committed(converted)
	legacyFirst := mustWork(t, legacy, taskBookPutTool, legacyArgs)
	convertedFirst := mustWork(t, converted, taskBookPutTool, convertedArgs)

	// Only the second slot is converted.
	o := newBookOperator(t, converted)
	_, run := o.backup()
	if code, applied := o.apply(run["run_id"].(string)); code != http.StatusOK ||
		applied["phase"] != workRoundPhaseApplied {
		t.Fatalf("the second slot did not convert: %d %v", code, applied)
	}
	if !workTableIsThere(t, legacy, "sp_work_task_book") {
		t.Fatal("converting one slot took the other's table")
	}

	// Restart both, and check each contract on the reopened handles.
	legacy.Close()
	converted.Close()
	legacyAgain, err := newManagerWorkDB(legacyDir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer legacyAgain.Close()
	convertedAgain, err := newManagerWorkDB(convertedDir, false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer convertedAgain.Close()

	// The unmigrated slot: the committed record still reads back, and a brand
	// new write still lands.
	back := mustWork(t, legacyAgain, taskBookGetTool, map[string]any{"task_id": id})
	if note := back["details"].(map[string]any)["note"]; note != "전환 전에 커밋됐다" {
		t.Fatalf("the unmigrated slot lost its record across a restart: %v", back)
	}
	fresh := map[string]any{
		"task_id": id, "request_id": "book-2",
		"expected_book_version": back["book_version"],
		"record": map[string]any{
			"stage": "진행", "owner": "silas", "sessions": []any{},
			"details": map[string]any{"note": "재시작 뒤의 새 쓰기"},
		},
	}
	if _, code := workCall(t, legacyAgain, taskBookPutTool, fresh); code != "" {
		t.Fatalf("a new write on an unmigrated slot after a restart = %q", code)
	}

	// The converted slot: the identical past request replays its original
	// answer with no side effect.
	replayed := mustWork(t, convertedAgain, taskBookPutTool, convertedArgs)
	if replayed["task_id"] != convertedFirst["task_id"] {
		t.Fatalf("the replay answered differently: %v vs %v", replayed, convertedFirst)
	}
	if workTableIsThere(t, convertedAgain, "sp_work_task_book") {
		t.Fatal("a replay recreated the retired table")
	}
	// The same key with other arguments is not that request.
	altered := map[string]any{}
	for k, v := range convertedArgs {
		altered[k] = v
	}
	altered["record"] = map[string]any{
		"stage": "진행", "owner": "silas", "sessions": []any{},
		"details": map[string]any{"note": "다른 내용"},
	}
	if _, code := workCall(t, convertedAgain, taskBookPutTool, altered); code == "" {
		t.Fatal("the same request_id with other arguments succeeded on the converted slot")
	}
	// A request this slot never saw is a new write, and it is refused.
	if _, code := workCall(t, convertedAgain, taskBookPutTool, map[string]any{
		"task_id": id, "request_id": "book-new",
		"expected_book_version": bookVersionFromTaskGet(t, convertedAgain, id),
		"record": map[string]any{
			"stage": "진행", "owner": "silas", "sessions": []any{},
			"details": map[string]any{"note": "전환 뒤의 새 쓰기"},
		},
	}); code != "conflict" {
		t.Fatalf("a new write on the converted slot = %q, want conflict", code)
	}
	// Both slots still answer what a person reads.
	for name, s := range map[string]*managerWorkDB{"unmigrated": legacyAgain, "converted": convertedAgain} {
		if _, err := s.work(ctx, workCaller{}, "task_list", workArgs{}); err != nil {
			t.Fatalf("the %s slot stopped answering: %v", name, err)
		}
	}
	_ = legacyFirst
}
