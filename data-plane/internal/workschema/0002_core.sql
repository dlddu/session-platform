-- 0002_core.sql
--
-- the core tables — the slot's meta row, its tasks, their turns and the cached write replies
--
-- The files are applied in name order; the whole set is one DDL string.
-- sp_work_meta: the schema version row of a slot
CREATE TABLE IF NOT EXISTS sp_work_meta (version INTEGER NOT NULL);
-- sp_work_tasks: the work tasks of a slot — title, status and versions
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
-- sp_work_turns: the turns of the work tasks — request, instruction, response and question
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
-- sp_work_write_replies: the cached answer of a write tool, keyed by fingerprint
CREATE TABLE IF NOT EXISTS sp_work_write_replies (id TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, response TEXT NOT NULL);
