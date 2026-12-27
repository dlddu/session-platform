-- 0014_direct.sql
--
-- the direct tables — the direct episodes of a task and the lane binding of a direct turn
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_direct: the direct episodes of a task — one row per (task, generation), with the holder lane
CREATE TABLE IF NOT EXISTS sp_work_direct (
  task_id TEXT NOT NULL,
  generation INTEGER NOT NULL,
  selection_id TEXT NOT NULL,
  holder_lane TEXT NOT NULL,
  holder_incarnation TEXT NOT NULL,
  basis TEXT NOT NULL,
  version INTEGER NOT NULL,
  state TEXT NOT NULL,
  opened_at TEXT NOT NULL,
  released_at TEXT,
  release_reason TEXT,
  release_next_action TEXT,
  PRIMARY KEY (task_id, generation)
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_direct_one_held ON sp_work_direct (state)
 WHERE state='held';
