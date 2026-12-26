-- 0012_session_hold.sql
--
-- the session hold table — a session held open for a task
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_session_hold: a session held open for a task — one row per (task, session)
CREATE TABLE IF NOT EXISTS sp_work_session_hold (
	task_id TEXT NOT NULL,
	session_id TEXT NOT NULL,
	task_status TEXT NOT NULL,
	retained INTEGER NOT NULL,
	had_cursor INTEGER NOT NULL,
	recorded_at TEXT NOT NULL,
	PRIMARY KEY (task_id, session_id)
);
