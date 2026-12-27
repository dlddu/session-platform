-- 0005_completion_verdict.sql
--
-- the completion verdict table — the monitor's latest verdict on a task
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_completion_verdict: the monitor's latest completion verdict on a task — one row per task
CREATE TABLE IF NOT EXISTS sp_work_completion_verdict (
 task_id TEXT PRIMARY KEY, result_turn_id INTEGER NOT NULL, criteria TEXT NOT NULL, evidence TEXT NOT NULL
);
