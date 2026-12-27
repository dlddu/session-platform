-- 0015_direct_event.sql
--
-- the direct event table — the events of a direct episode
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_direct_source: the lane binding of a direct turn
CREATE TABLE IF NOT EXISTS sp_work_direct_source (
 turn_id INTEGER PRIMARY KEY, binding TEXT NOT NULL, lane TEXT NOT NULL, lookup_key TEXT NOT NULL
);
-- sp_work_direct_event: the events of a direct episode — one row per (task, generation, turn, kind, detail)
CREATE TABLE IF NOT EXISTS sp_work_direct_event (
 task_id TEXT NOT NULL, generation INTEGER NOT NULL, turn_id INTEGER NOT NULL,
 result_turn INTEGER NOT NULL, user_turn INTEGER NOT NULL,
 kind TEXT NOT NULL, detail TEXT NOT NULL, delivery TEXT NOT NULL DEFAULT '', settled INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY(task_id,generation,turn_id,kind,detail)
);
