-- 0007_review_subject_open_index.sql
--
-- the open-decision index — it is what makes two open decisions on one task unrepresentable
--
-- The files are applied in name order; the whole set is one DDL string.
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_review_subject_open
	ON sp_work_review_subject(task_id) WHERE closed_at IS NULL;
