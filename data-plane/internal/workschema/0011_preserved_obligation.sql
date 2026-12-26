-- 0011_preserved_obligation.sql
--
-- the preserved obligation table — the obligations a task keeps
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_preserved_obligation: the preserved obligations of a task — one row per (task, seq)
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
