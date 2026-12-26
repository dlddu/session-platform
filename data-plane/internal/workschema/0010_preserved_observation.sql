-- 0010_preserved_observation.sql
--
-- the preserved observation table — the observations a task keeps
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_preserved_observation: the preserved observations of a task — one row per (task, seq)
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
