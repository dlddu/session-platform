-- 0013_session_cleanup.sql
--
-- the session cleanup table — the cleanup state of a task session
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_session_cleanup: the cleanup state of a task session — one row per (task, session)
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
