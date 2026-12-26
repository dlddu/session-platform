-- 0008_task_restriction.sql
--
-- the task restriction table — the standing restrictions of a task
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_task_restriction: the standing restrictions of a task — one row per (task, seq)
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
