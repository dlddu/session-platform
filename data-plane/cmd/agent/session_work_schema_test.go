package main

import (
	"database/sql"
	"fmt"
	"sort"
	"testing"

	_ "modernc.org/sqlite"
)

// legacyWorkSchemaLive is the DDL of a new database before it moved to
// data-plane/internal/workschema. It stays here so the move can be measured
// against what it replaced — the empty database must come out with the same
// sqlite_master entries, name by name and statement by statement.
const legacyWorkSchemaLive = `
CREATE TABLE IF NOT EXISTS sp_work_round_scope(id INTEGER PRIMARY KEY CHECK(id=1), scope TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_round_effect(task TEXT NOT NULL, turn INTEGER NOT NULL, action TEXT NOT NULL, target TEXT NOT NULL, operation_key TEXT NOT NULL, PRIMARY KEY(task,turn,action));
CREATE TABLE IF NOT EXISTS sp_work_round_permit (
 operation_key TEXT PRIMARY KEY, monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,
 monitor_version INTEGER NOT NULL,task_version INTEGER NOT NULL,book_version INTEGER NOT NULL,linked_turn INTEGER);
CREATE TABLE IF NOT EXISTS sp_work_round_retry(operation_key TEXT NOT NULL,proof_id TEXT NOT NULL,book_version INTEGER NOT NULL,PRIMARY KEY(operation_key,proof_id));CREATE TABLE IF NOT EXISTS sp_work_meta (version INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_tasks (
	id TEXT PRIMARY KEY,
	session_id TEXT,
	title TEXT NOT NULL,
	description TEXT,
	completion_criteria TEXT,
	status TEXT NOT NULL,
	version INTEGER NOT NULL,
	created_at TEXT,
	updated_at TEXT
);
CREATE TABLE IF NOT EXISTS sp_work_turns (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id TEXT NOT NULL REFERENCES sp_work_tasks(id),
	session_seq INTEGER,
	request TEXT,
	instruction TEXT,
	response TEXT,
	explanation TEXT,
	question TEXT,
	choices TEXT NOT NULL DEFAULT '[]',
	artifacts TEXT NOT NULL DEFAULT '[]',
	requested_at TEXT NOT NULL,
	started_at TEXT,
	ended_at TEXT
);
CREATE INDEX IF NOT EXISTS sp_work_turns_task ON sp_work_turns (task_id, id);
CREATE TABLE IF NOT EXISTS sp_work_write_replies (id TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, response TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_reclaim_claims (uid TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, outcome TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_retired (id TEXT PRIMARY KEY);
CREATE TABLE IF NOT EXISTS sp_work_turn_admin (
	turn_id INTEGER PRIMARY KEY,
	operation_key TEXT NOT NULL,
	operation_target TEXT NOT NULL,
	dispatch_state TEXT NOT NULL,
	dispatched_at TEXT NOT NULL,
	ticket TEXT,
	worker_ended_at TEXT,
	turn_key TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_admin_ticket ON sp_work_turn_admin (operation_target, ticket) WHERE ticket IS NOT NULL;
CREATE TABLE IF NOT EXISTS sp_work_turn_claim (
	turn_id INTEGER PRIMARY KEY,
	claim_token TEXT NOT NULL,
	claimed_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_task_guard (
	task_id TEXT PRIMARY KEY,
	turn_version INTEGER NOT NULL,
	book_version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_task_origin (task_id TEXT PRIMARY KEY, origin TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sp_work_task_title_original (
	task_id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	recorded_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_review_answer_decision (
	turn_id INTEGER PRIMARY KEY,
	choice_turn_id INTEGER NOT NULL,
	choice_index INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT,
	recorded_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_turn_origin (
	turn_id INTEGER PRIMARY KEY,
	origin TEXT NOT NULL,
	source_id TEXT NOT NULL,
	author TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_origin_source ON sp_work_turn_origin (origin, source_id);

CREATE TABLE IF NOT EXISTS sp_work_completion_verdict (
 task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, criteria TEXT NOT NULL, evidence TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS sp_work_review_refuses_turn
BEFORE INSERT ON sp_work_turns
WHEN EXISTS(SELECT 1 FROM sp_work_tasks w WHERE w.id=NEW.task_id
 AND w.status='review')
BEGIN SELECT RAISE(ABORT,'review requires a submitted review answer'); END;
CREATE TRIGGER IF NOT EXISTS sp_work_review_preserves_offer
BEFORE UPDATE OF question,choices ON sp_work_turns
WHEN (NEW.question IS NOT OLD.question OR NEW.choices IS NOT OLD.choices)
 AND EXISTS (SELECT 1 FROM sp_work_tasks w
 JOIN sp_work_turns t ON t.task_id=w.id
 WHERE w.status='review' AND t.id=OLD.id
 AND t.question IS NOT NULL
 AND t.id=(SELECT max(id) FROM sp_work_turns WHERE task_id=t.task_id)
 AND NOT EXISTS (SELECT 1 FROM sp_work_review_answer_decision WHERE choice_turn_id=t.id)
 AND NOT EXISTS (SELECT 1 FROM sp_work_turn_origin o JOIN sp_work_turns r ON r.id=o.turn_id
 WHERE r.task_id=t.task_id AND r.id>t.id AND o.origin IN ('review_answer','app_request','user_request')))
BEGIN SELECT RAISE(ABORT,'preserve the outstanding review question and choices'); END;

CREATE TABLE IF NOT EXISTS sp_work_review_subject (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	turn_id INTEGER NOT NULL,
	target TEXT NOT NULL,
	scope TEXT NOT NULL,
	route TEXT NOT NULL,
	question TEXT NOT NULL,
	basis TEXT NOT NULL,
	opened_at TEXT NOT NULL,
	closed_at TEXT,
	settlement_seq INTEGER,
	PRIMARY KEY (task_id, seq)
);
CREATE TABLE IF NOT EXISTS sp_work_task_settlement (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	from_status TEXT NOT NULL,
	to_status TEXT NOT NULL,
	settled_at TEXT NOT NULL,
	evidence TEXT NOT NULL,
	remaining TEXT,
	accepted INTEGER,
	accepted_turn_id INTEGER,
	accepted_request TEXT,
	PRIMARY KEY (task_id, seq)
);

CREATE UNIQUE INDEX IF NOT EXISTS sp_work_review_subject_open
	ON sp_work_review_subject(task_id) WHERE closed_at IS NULL;

CREATE TABLE IF NOT EXISTS sp_work_task_restriction (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT NOT NULL,
	restrictions TEXT NOT NULL,
	source TEXT NOT NULL,
	quoted TEXT,
	describes_task TEXT,
	recorded_at TEXT NOT NULL,
	withdrawn_at TEXT,
	source_path TEXT NOT NULL DEFAULT '',
	applies_to TEXT NOT NULL DEFAULT '',
	explicit_denial INTEGER NOT NULL DEFAULT 0,
	statement_kind TEXT NOT NULL DEFAULT 'limit',
	qualifiers TEXT NOT NULL DEFAULT '{}',
	derived_from TEXT NOT NULL DEFAULT '',
	superseded INTEGER NOT NULL DEFAULT 0,
	standing TEXT NOT NULL DEFAULT 'current',
	supersedes TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (task_id, seq)
);

CREATE TABLE IF NOT EXISTS sp_work_preserved_record (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	state TEXT NOT NULL,
	target TEXT NOT NULL,
	source TEXT NOT NULL,
	basis TEXT NOT NULL,
	result_text TEXT,
	role TEXT NOT NULL DEFAULT '',
	derived_from TEXT NOT NULL DEFAULT '',
	source_path TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);

CREATE TABLE IF NOT EXISTS sp_work_preserved_observation (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	category TEXT NOT NULL,
	field TEXT NOT NULL,
	source_path TEXT NOT NULL,
	value_kind TEXT NOT NULL,
	text_value TEXT,
	bool_value INTEGER,
	int_value INTEGER,
	derived_from TEXT NOT NULL DEFAULT '',
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);

CREATE TABLE IF NOT EXISTS sp_work_preserved_obligation (
	task_id TEXT NOT NULL,
	seq INTEGER NOT NULL,
	forbids TEXT NOT NULL,
	field TEXT NOT NULL,
	target TEXT NOT NULL,
	basis TEXT NOT NULL,
	source_path TEXT NOT NULL,
	derived_from TEXT NOT NULL DEFAULT '',
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, seq)
);

CREATE TABLE IF NOT EXISTS sp_work_session_hold (
	task_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	task_status TEXT NOT NULL,
	retained INTEGER NOT NULL,
	had_cursor INTEGER NOT NULL,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, session_id)
);

CREATE TABLE IF NOT EXISTS sp_work_session_cleanup (
	task_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	state TEXT NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	recheck_when TEXT NOT NULL DEFAULT '',
	recheck_at TEXT,
	evidence TEXT NOT NULL DEFAULT '',
	failed_attempts INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT '',
	delete_issued_at TEXT,
	deleted_at TEXT,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (task_id, session_id)
);

CREATE TABLE IF NOT EXISTS sp_work_direct (
  task_id TEXT NOT NULL,
  generation INTEGER NOT NULL,
  selection_id TEXT NOT NULL,
  holder_lane TEXT NOT NULL,
  holder_incarnation TEXT NOT NULL,
  basis TEXT NOT NULL,
  version INTEGER NOT NULL,
  state TEXT NOT NULL,
  opened_at TEXT NOT NULL,
  released_at TEXT,
  release_reason TEXT,
  release_next_action TEXT,
  PRIMARY KEY (task_id, generation)
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_direct_one_held ON sp_work_direct (state)
 WHERE state='held';
CREATE TABLE IF NOT EXISTS sp_work_direct_source (
 turn_id INTEGER PRIMARY KEY, binding TEXT NOT NULL, lane TEXT NOT NULL, lookup_key TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sp_work_direct_event (
 task_id TEXT NOT NULL, generation INTEGER NOT NULL, turn_id INTEGER NOT NULL,
 result_turn INTEGER NOT NULL, user_turn INTEGER NOT NULL,
 kind TEXT NOT NULL, detail TEXT NOT NULL, delivery TEXT NOT NULL DEFAULT '', settled INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(task_id,generation,turn_id,kind,detail)
);`

// TestWorkSchemaMoveKeepsTheSchema checks that moving the DDL into the
// migration directory did not change the schema of a new database.
func TestWorkSchemaMoveKeepsTheSchema(t *testing.T) {
	before := schemaOf(t, legacyWorkSchemaLive)
	after := schemaOf(t, workSchemaLive)
	if len(before) != len(after) {
		t.Fatalf("옮기기 전후로 스키마 원소 수가 다르다 — 전 %d, 후 %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("옮기기 전후로 스키마 원소가 다르다 — 전 %s, 후 %s", before[i], after[i])
		}
	}
}

// schemaOf applies a DDL to an empty database and returns its sqlite_master
// entries, sorted so the comparison does not depend on the order of creation.
func schemaOf(t *testing.T, ddl string) []string {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("빈 DB 를 열지 못했다 — %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(ddl); err != nil {
		t.Fatalf("DDL 을 적용하지 못했다 — %v", err)
	}
	rows, err := db.Query("SELECT type, name, sql FROM sqlite_master ORDER BY type, name")
	if err != nil {
		t.Fatalf("sqlite_master 를 읽지 못했다 — %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var typ, name string
		var stmt sql.NullString
		if err := rows.Scan(&typ, &name, &stmt); err != nil {
			t.Fatalf("sqlite_master 행을 읽지 못했다 — %v", err)
		}
		out = append(out, fmt.Sprintf("%s|%s|%s", typ, name, stmt.String))
	}
	sort.Strings(out)
	return out
}
