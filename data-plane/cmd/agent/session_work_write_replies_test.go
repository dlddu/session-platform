package main

import "testing"

// A slot version 9 served kept the write replies and the monitor's reclaim
// claims in one table, sp_work_receipts. Opening it splits that table: the
// reclaim claims move to sp_work_reclaim_claims under their bare UID, the
// replies stay under sp_work_write_replies and still replay, and the slot moves
// to the current version. A slot holding the old table beside a new one is refused with
// nothing changed.
func TestAVersionNineSlotSplitsItsReceipts(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	const id = "version-nine"
	created := newWorkTask(t, s, id, "nine-put", nil)
	workExec(t, s, "DROP TABLE sp_work_reclaim_claims")
	workExec(t, s, "ALTER TABLE sp_work_write_replies RENAME TO sp_work_receipts")
	workExec(t, s, "INSERT INTO sp_work_receipts (id, fingerprint, response) VALUES ('monitor-pod/uid-1', 'fp-1', 'deleted'), ('monitor-pod/uid-2', 'fp-2', 'pending')")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionVerdict)

	mustWork(t, s, "task_list", map[string]any{})

	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionDelivery {
		t.Fatalf("version = %d, want %d", v, workSchemaVersionDelivery)
	}
	if workTableIsThere(t, s, "sp_work_receipts") {
		t.Fatal("the old table survived the step")
	}
	if got := workRow(t, s, "SELECT count(*) AS n FROM sp_work_write_replies")["n"].(int64); got != 1 {
		t.Fatalf("write replies = %d, want only the task_put reply", got)
	}
	for uid, want := range map[string]string{"uid-1": "deleted", "uid-2": "pending"} {
		got := workRow(t, s, "SELECT fingerprint, outcome FROM sp_work_reclaim_claims WHERE uid=?", uid)
		if got == nil || got["outcome"] != want {
			t.Fatalf("reclaim claim %s = %v, want outcome %s", uid, got, want)
		}
	}

	// The reply written before the step still answers a retry.
	replayed := mustWork(t, s, "task_put", map[string]any{
		"id": id, "request_id": "nine-put", "expected_version": 0, "task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"delivery": fixtureDelivery(), "completion_criteria": "PR 이 머지되면 끝", "status": workStatusPlanned,
		},
	})["task"].(map[string]any)
	if replayed["version"] != created["version"] {
		t.Fatalf("replayed task = %v, want the first answer %v", replayed, created)
	}

	workExec(t, s, "CREATE TABLE sp_work_receipts (id TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, response TEXT NOT NULL)")
	workExec(t, s, "UPDATE sp_work_meta SET version=?", workSchemaVersionVerdict)
	wantWorkCode(t, s, "task_list", map[string]any{}, "schema_version")
	if v := workRow(t, s, "SELECT version AS v FROM sp_work_meta")["v"].(int64); v != workSchemaVersionVerdict {
		t.Fatalf("a refused step moved the version to %d", v)
	}
}

// A request_id is one per database, not one per tool: the tool's name is part
// of what the reply's fingerprint covers, so the same id on another write tool
// is a conflict rather than a second action.
func TestAWriteReplyIdIsOnePerDatabase(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	newWorkTask(t, s, "shared-id", "one-id", nil)
	wantWorkCode(t, s, "task_delete", map[string]any{"id": "shared-id", "request_id": "one-id", "expected_version": 1}, "conflict")
	if got := workRow(t, s, "SELECT count(*) AS n FROM sp_work_tasks WHERE id='shared-id'")["n"].(int64); got != 1 {
		t.Fatalf("the conflicting delete removed the task")
	}
}
