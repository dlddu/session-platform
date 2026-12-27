-- 0004_core_tables.sql
--
-- the bookkeeping tables — retired ids, turn dispatch, turn claims, task guards, task and turn origin, the review decision and the original task title
--
-- The files are applied in name order; the whole set is one DDL string.
-- sp_work_retired: the ids that were retired
CREATE TABLE IF NOT EXISTS sp_work_retired (id TEXT PRIMARY KEY);
-- sp_work_turn_admin: the dispatch of a turn on the admin side — ticket, worker and dispatch state
CREATE TABLE IF NOT EXISTS sp_work_turn_admin (
	turn_id INTEGER PRIMARY KEY,
	operation_key TEXT NOT NULL,
	operation_target TEXT NOT NULL,
	dispatch_state TEXT NOT NULL,
	dispatched_at TEXT NOT NULL,
	ticket TEXT,
	worker_ended_at TEXT,
	turn_key TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_admin_ticket ON sp_work_turn_admin (operation_target, ticket) WHERE ticket IS NOT NULL;
-- sp_work_turn_claim: the claim token a turn is held under
CREATE TABLE IF NOT EXISTS sp_work_turn_claim (
	turn_id INTEGER PRIMARY KEY,
	claim_token TEXT NOT NULL,
	claimed_at TEXT NOT NULL
);
-- sp_work_task_guard: the guard versions of a task — task version and book version it was fenced at
CREATE TABLE IF NOT EXISTS sp_work_task_guard (
	task_id TEXT PRIMARY KEY,
	turn_version INTEGER NOT NULL,
	book_version INTEGER NOT NULL
);
-- sp_work_task_origin: where a task came from
CREATE TABLE IF NOT EXISTS sp_work_task_origin (task_id TEXT PRIMARY KEY, origin TEXT NOT NULL);
-- sp_work_task_title_original: the title a task was first given, kept next to the current one
CREATE TABLE IF NOT EXISTS sp_work_task_title_original (
	task_id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	recorded_at TEXT NOT NULL
);
-- sp_work_review_answer_decision: the choice a person made in a review — the turn, the choice and what it did
CREATE TABLE IF NOT EXISTS sp_work_review_answer_decision (
	turn_id INTEGER PRIMARY KEY,
	choice_turn_id INTEGER NOT NULL,
	choice_index INTEGER NOT NULL,
	action TEXT NOT NULL,
	target TEXT,
	recorded_at TEXT NOT NULL
);
-- sp_work_turn_origin: where a turn came from — origin, source id and author
CREATE TABLE IF NOT EXISTS sp_work_turn_origin (
	turn_id INTEGER PRIMARY KEY,
	origin TEXT NOT NULL,
	source_id TEXT NOT NULL,
	author TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS sp_work_turn_origin_source ON sp_work_turn_origin (origin, source_id);
