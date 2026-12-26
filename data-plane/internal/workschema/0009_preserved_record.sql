-- 0009_preserved_record.sql
--
-- the preserved record table — the records a task keeps
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_preserved_record: the preserved records of a task — one row per (task, seq)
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
