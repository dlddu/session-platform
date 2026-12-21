package main

import (
	"context"
	"strings"
	"testing"
)

// The app's list and detail panes read task.description straight from
// sp_work_tasks. This walks the product path on a slot that has no
// sp_work_task_book at all and insists the original text — newlines and all —
// comes back byte for byte, because that is the '무엇을 · 왜' the pane shows.
func TestWorkViewsServeDescriptionWithoutTheBook(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	ctx := context.Background()
	const id = "app-task"
	const body = "무엇을: 기장 표를 걷는다\n\n왜: 범용 JSON 이 운영 사실의 마지막 거처가 되지 않게 한다\n- 줄바꿈 보존 확인"

	newWorkTask(t, s, id, "make-"+id, map[string]any{"description": body})
	mustWork(t, s, "turn_append", map[string]any{"task_id": id, "request_id": "ask-" + id,
		"turn": map[string]any{"request": "원문 유지 확인"}})

	before := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	if got := before["description"]; got != body {
		t.Fatalf("task_get description differs before conversion:\n got %q\nwant %q", got, body)
	}

	// The slot is converted: the table is simply not there.
	workExec(t, s, "DROP TABLE IF EXISTS sp_work_task_book")

	// List, detail and turns all answer, and the description is unchanged.
	list := mustWork(t, s, "task_list", map[string]any{"status": workStatusPlanned})
	var seen string
	for _, v := range list["tasks"].([]any) {
		row := v.(map[string]any)
		if row["id"] == id {
			seen, _ = row["description"].(string)
		}
	}
	if seen != body {
		t.Fatalf("task_list description differs after conversion:\n got %q\nwant %q", seen, body)
	}
	after := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
	if got := after["description"]; got != body {
		t.Fatalf("task_get description differs after conversion:\n got %q\nwant %q", got, body)
	}
	if !strings.Contains(after["description"].(string), "\n\n") {
		t.Fatal("the blank line between 무엇을 and 왜 was lost")
	}
	if turns := mustWork(t, s, "turn_list", map[string]any{"task_id": id, "open": true}); len(turns["turns"].([]any)) != 1 {
		t.Fatalf("turn_list did not answer on a converted slot: %v", turns)
	}

	// The sidecar views the control plane relays are the same path the app's
	// panes come through, so they are exercised rather than assumed.
	if _, err := s.workTasksView(ctx, workArgs{}); err != nil {
		t.Fatalf("work tasks view failed on a converted slot: %v", err)
	}
	if _, err := s.workTurnsView(ctx, workArgs{TaskID: id}); err != nil {
		t.Fatalf("work turns view failed on a converted slot: %v", err)
	}
	if _, err := s.workMonitorView(ctx); err != nil {
		t.Fatalf("monitor view failed on a converted slot: %v", err)
	}
}
