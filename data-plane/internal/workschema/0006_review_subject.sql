-- 0006_review_subject.sql
--
-- the review subject and settlement tables — the open decisions of a task and how each was settled
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_review_subject: the open decisions of a task — one row per (task, seq), with its settlement slot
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
-- sp_work_task_settlement: the settlement of a task status change — one row per (task, seq)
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

