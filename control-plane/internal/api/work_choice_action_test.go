package api_test

import (
	"net/http"
	"testing"
)

func TestWorkPagesCarryTypedChoice(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	stub.WorkRows[1].LatestTurn.Choices[0].Action = "correct"
	stub.WorkTurnRows["task-moved"][1].Choices[0].Action = "correct"
	_, owner := createRaw(t, srv.URL, map[string]any{"name": "typed-choice", "workloadType": "codex-chat"})
	status, tasks := getWorkTasks(t, srv, owner.ID, "")
	if status != http.StatusOK || tasks.Tasks[1].LatestTurn.Choices[0].Action != "correct" {
		t.Fatalf("tasks: %d %+v", status, tasks)
	}
	status, turns := getWorkTurns(t, srv, owner.ID, "task-moved", "")
	if status != http.StatusOK || turns.Turns[1].Choices[0].Action != "correct" {
		t.Fatalf("turns: %d %+v", status, turns)
	}
}
