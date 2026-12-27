-- 0003_reclaim_claim.sql
--
-- the reclaim claim table — one claim per reclaimed pod UID. The upgrade path executes this one file on its own, so it keeps a file of its own and both paths read it
--
-- The files are applied in name order; the whole set is one DDL string.
-- sp_work_reclaim_claims: one claim per reclaimed pod UID — the outcome of the reclaim, not a tool answer
CREATE TABLE IF NOT EXISTS sp_work_reclaim_claims (uid TEXT PRIMARY KEY, fingerprint TEXT NOT NULL, outcome TEXT NOT NULL);
