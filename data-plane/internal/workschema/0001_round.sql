-- 0001_round.sql
--
-- the round tables — a monitor round's scope, effects, permits and retry proofs
--
-- The files are applied in name order; the whole set is one DDL string.

-- sp_work_round_scope: the round scope a monitor session runs under — one row, id = 1
CREATE TABLE IF NOT EXISTS sp_work_round_scope(id INTEGER PRIMARY KEY CHECK(id=1), scope TEXT NOT NULL);
-- sp_work_round_effect: what one round did to one task turn — one row per (task, turn, action, target, operation key)
CREATE TABLE IF NOT EXISTS sp_work_round_effect(task TEXT NOT NULL, turn INTEGER NOT NULL, action TEXT NOT NULL, target TEXT NOT NULL, operation_key TEXT NOT NULL, PRIMARY KEY(task,turn,action));
-- sp_work_round_permit: the permit a round holds for an operation key, with the versions it was taken against
CREATE TABLE IF NOT EXISTS sp_work_round_permit (
 operation_key TEXT PRIMARY KEY, monitor TEXT NOT NULL,generation INTEGER NOT NULL,run TEXT NOT NULL,
 monitor_version INTEGER NOT NULL,task_version INTEGER NOT NULL,book_version INTEGER NOT NULL,linked_turn INTEGER);
-- sp_work_round_retry: the retry proof of an operation key — one row per (operation key, proof id)
CREATE TABLE IF NOT EXISTS sp_work_round_retry(operation_key TEXT NOT NULL,proof_id TEXT NOT NULL,book_version INTEGER NOT NULL,PRIMARY KEY(operation_key,proof_id));
