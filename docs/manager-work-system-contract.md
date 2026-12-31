# Manager work system contract

> **Read this first (2026-12-13).** The ledger is gone: its tables, its tools
> (`ledger_*`), its HTTP views (`/session-db/ledger/...`) and the move off it
> were removed at schema version 3 (AC-N10) — see
> [The ledger, and the move that is over](#the-ledger-and-the-move-that-is-over).
> The sections [API](#api), [Read-only HTTP view](#read-only-http-view),
> [User requests](#user-requests), [Offered choices](#offered-choices) and
> [Task history](#task-history) describe that ledger and are kept as the record
> of what it was, because code, tests and the PRD point at them. **None of them
> is the current contract.** The current contract starts at
> [Work records (tasks and turns)](#work-records-tasks-and-turns): the tool
> surface is under its [API](#api-1), what the app writes is the
> [review answer](#the-one-write-and-the-receipt-it-records), and what is read
> from outside is [Reading the work from outside the session](#reading-the-work-from-outside-the-session).

The `db` MCP on the codex-manager loopback sidecar offers the **work records** —
`task_*` and `turn_*`, and the parent's bookkeeping beside a task
(`task_book_get`/`task_book_put`, on a slot whose bookkeeping has not been
retired yet). There is no row about the monitor's own loop: `monitor_*` was
removed at schema version 13, and whether a loop is registered is the
scheduler's `schedule_list`. Once a slot is converted
the pair is left out of `tools/list`; a client that calls it from an older list
is still told where each fact went.
Which of them a lane may call is the lane's (AC-N11, AC-N17): a paired
manager's parent lane reads, registers new work (`task_put` with
`expected_version` 0 and status `planned`) and writes the one task a person
selected for it; every other write is the monitor's. `raw_query` and
`raw_exec` are debug tools, left out of `tools/list` and refused in
`tools/call` unless the deployment opted that sidecar in with
`MANAGER_WORK_DB_RAW_SQL=debug` (ConfigMap key `manager-work-db-raw-sql`). Even
then the pair is the parent lane's alone (or a single-lane manager's): a paired
manager's monitor lane is neither shown nor allowed it.
This is the chat slot's bookkeeping, not a global task service or authoritative
platform session inventory. No tool calls session create/delete, sends push,
starts turns, or schedules work. codex-task and Claude workers do not receive
this DB. The parent collects their final result and records it on return;
never pass a parent's token or DB access to a worker.

## Storage

The codex-manager slot PVC mounts `auth/` into the workload and `db/` into the
sidecar at `/var/run/session-platform/manager-work-db`. Only slot-init mounts the
whole PVC. The database belongs to the **slot**, not to a session: a chat
session that is deleted and recreated, and lands on the same slot, opens the
same `manager-work.db` and continues the same work records (AC-N6). The workload gets a
loopback endpoint, not a file mount; the existing pod/network boundary is the
authorization boundary. A task's `owner` is a bookkeeping field, not an
authorization claim, and records written by an earlier session on the slot
keep that session's ID as owner. Raw SQL, where a debug sidecar offers it, can
modify any table: these APIs are not a security boundary against the same
slot.

SQLite uses DELETE journaling (NFS/EFS cannot use WAL shared memory), a 5s busy
timeout and one pooled connection. Each ledger call has a 30s deadline and a
transaction; same-sidecar concurrent writers serialize, and expected_version
selects one winner. External SQLite writers are unsupported. Transactions
close/roll back on error and task mutations and their write replies commit
together. Raw SQL — on a debug sidecar — rolls back any still-open transaction
at call end, including after a statement failure. Use BEGIN/COMMIT within one raw_exec call;
transactions cannot span MCP calls. Autocommit statements before a later
multi-statement error can already be committed. raw_exec counters are SQLite
connection counters, **not committed totals**: ROLLBACK and DDL can report a
prior rowsAffected/lastInsertId. Query actual state when verifying raw writes.

codex-manager retains its slot lease while snapshotted, including recovery and failed restore; it is not eligible for stale frozen-holder reclaim. Explicit deletion releases it. Consequently frozen chats still consume pool capacity. Other workload types continue releasing login slots on snapshot.

DB data is outside the workload archive. Restart, restore and recreation on
the same slot reopen the same PVC path, not a snapshot of the DB. PVC loss or
moving to another slot (a pool with more than one codex-manager slot) is not
covered. Explicit session deletion releases the slot and keeps `db/` for the
next session on it; deleting data is an operator concern, never implicit
ledger CRUD.

**History:** PR #216 briefly scoped the directory to `db/<sessionID>/`, so a
recreated chat opened an empty DB. That was reverted to the slot-level `db/`.
Directories `db/<sessionID>/` left from that window are retained, not merged
automatically. Moving one into `db/manager-work.db` is an offline operation: the
source session must be gone (no sidecar has the file open), copy with the
SQLite backup API, check integrity and row counts, and keep the replaced file
as a backup.

**Rename (2026-12-10):** the file was `session.db`, with `SESSION_DB_*`
environment variables, ConfigMap key `session-db-raw-sql`, mount path
`/var/run/session-platform/session-db` and sidecar paths `/session-db/...`.
The first open on a slot that holds only `session.db` renames it — journal
first — to `manager-work.db`. Rolling the image back after that leaves the
older image with an empty `session.db`. Routes removed before the rename
(`/session-db/ledger/...`) keep their old spelling in this document.

## API

> **Retired (schema version 3, AC-N10).** The four `ledger_*` tools below no longer exist; calling one is answered with the name of the call that does the job. The current contract is in
> [Work records (tasks and turns)](#work-records-tasks-and-turns); this section is the record of the ledger.

IDs/request IDs use 1–128 ASCII letters, digits, `_` or `-`. Caller-generated
stable IDs let an ambiguous first response be retried. Deleted task IDs are
retired permanently to prevent stale version/ABA updates.

| Tool | Arguments | Result |
| --- | --- | --- |
| ledger_get | id | {id, version, task} |
| ledger_list | status?, stage?, owner?, session_id?, after_id?, limit? | {tasks, next_cursor} |
| ledger_put | id, request_id, expected_version, task | {id, version, task} |
| ledger_delete | id, request_id, expected_version | {id, version, deleted:true} |

put is full replacement. expected_version=0 creates; positive versions must
match the current record atomically. Get before updating and preserve unrelated
fields. Versions/cursors use safe JSON integers. A mutation's request_id is
unique across this DB: identical tool+arguments returns the original committed
response even after subsequent updates/deletion; changed arguments conflict.
Get again to learn current state after a replay. Failed mutations do not reserve
request IDs. Delete removes only the ledger task; write replies and
retired IDs remain. This is not secure erasure. Write replies currently have no TTL;
keep records compact and monitor the slot's storage budget.

list orders by ID, defaults to 20, caps at 100 and approximately 512KiB of task
JSON. Pass next_cursor unchanged as after_id; empty means done. Filters combine
with AND. Pages are not a snapshot: concurrent inserts before the cursor can
be missed; refresh for reconciliation before deletion. next_cursor is separate
from session_read's byte nextOffset.

Tool errors use isError with code invalid_argument, not_found, conflict,
schema_version, or storage_error. A missing update/delete target is not_found;
a stale version, reused ID or changed request payload is conflict. Unsupported
schema versions/collisions fail closed. Storage errors do not expose SQL or
payload. Reconcile ambiguous commit outcomes by retrying identical arguments.

A task has title (1–512 bytes), status
(planned/running/blocked/review/completed/unknown), stage (1–128 bytes), owner,
sessions, and details. Total task JSON is at most 64KiB; at most 100 related
sessions. Each relation has id, ownership (owned/reused/unknown), purpose,
nextOffset, optional seq/end_seq, cleanup (pending/retained/deleting/deleted),
and optional reason/next_action. Retention requires reason/next_action;
only owned relations may be recorded deleting/deleted. The API does not
validate real-world ownership, completion, preservation or deletion evidence.

Bounded details JSON carries approval scope/restrictions; result summaries and
PR/head links; validation and provenance/observed_at; notification assignee,
state and sent/devices; preservation links/state; external operation intent
and next action. Never store transcripts, credentials or login codes. Historical
information starts unknown with source/time; it is not imported as running.

`details.kind` names what a row is. The ledger schema has no column for it, so
it is a convention in `details`, and the one value readers outside the session
must honour is **`monitor`**: a row the parent's own monitoring loop keeps for
bookkeeping. Monitor rows are not the user's work, so a reader that presents the
ledger to a person (the app's task panel) leaves them out. A row with no
`details.kind` is ordinary work and is shown.

## Read-only HTTP view

> **Retired (schema version 3, AC-N10).** `/session-db/ledger/tasks` and its relays were removed; the work is read through `/api/v1/sessions/{id}/work/...`. The current contract is in
> [Work records (tasks and turns)](#work-records-tasks-and-turns); this section is the record of the ledger.

The ledger's own HTTP read view is **retired**. The sidecar no longer serves
`/session-db/ledger/tasks`, the workload agent no longer relays `/ledger/tasks`,
and the control plane exposes no `GET /api/v1/sessions/{id}/ledger/tasks`. What a
reader outside the session reads now is the **work records** -- the agreed task
and turn rows -- over their own path: sidecar `GET /manager-work-db/work/tasks`
and `GET /manager-work-db/work/turns?task_id=` (loopback only, GET only) -> the
agent's `/work/tasks` and `/work/turns` -> `GET /api/v1/sessions/{id}/work/tasks`
and `GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns`. See
[Reading the work from outside the session](#reading-the-work-from-outside-the-session)
for what a task row and a turn row carry and which answers a reader has to
distinguish.

The ledger itself stays: it is where the parent's own bookkeeping and a
migrated row's history keep living, and the four `ledger_*` tools the `db` MCP
offers are unchanged. What was removed is only the HTTP door onto it.

Reads are still **passive**, like `Questions` and `ToolApprovals`: they are not
an access and they do not restore a snapshot, so opening a task panel never
wakes a session or moves its idle clock. The routes are scoped like every
other session-id route, so another tenant's session answers exactly like a
missing one.

## User requests

> **Retired (schema version 3, AC-N10).** `sp_ledger_user_requests`, `ledger_requests_*` and the `/requests` routes are gone. What the app writes now is a **review answer**, accepted only on a task in `review` — see [The one write, and the receipt it records](#the-one-write-and-the-receipt-it-records) and PRD AC-N7. The current contract is in
> [Work records (tasks and turns)](#work-records-tasks-and-turns); this section is the record of the ledger.

A person outside the session can leave a request about one task: the words they
typed, stored on the slot until the parent picks it up. It is the chat app's
alternative to speaking into the conversation — nothing is sent as a message and
no turn starts, so a request survives a reply that is still being written, a
restart and a snapshot.

### Storage

Requests live in `sp_ledger_user_requests`, keyed by the caller's own id and
linked to a task by `task_id`. They are **not** part of the task document: a
request arriving while the parent is writing that task with `ledger_put` is a
single INSERT that touches no task row, so neither write loses the other and
`details`, approval and cursors stay exactly as the parent left them. The table
is additive — `sp_ledger_meta` stays at version 1, so an older sidecar image
still opens the database after a rollback and simply ignores the table.

Deleting a task does not delete what a person asked about it: the rows stay
readable by `task_id`. A *new* request about a deleted (retired) task is refused
instead, because nobody would look for it there.

Each row carries id, `task_id`, arrival `seq`, the text, the author, the time,
and then the whole answer to "has this been dealt with": `status`,
`operation_key`/`operation_target`/`dispatch_state` and, once settled, `result`
and `related_seq`. The author is the storing caller's own derivation from the
boundary that authenticated the person; like a task's `owner` it is bookkeeping,
and nothing in the ledger grants a tool, an approval or a merge on the strength
of it. A request's text is a person's input to weigh, not a widening of what the
session may do.

### Write path

The ledger's own write path is **retired**: the sidecar no longer serves
`/session-db/ledger/requests`, the workload agent no longer relays
`/ledger/requests`, and the control plane exposes no
`POST /api/v1/sessions/{id}/ledger/tasks/{taskID}/requests`.

What stores a person's words now is the **review answer** — the one write a
reader outside the session has. The sidecar serves
`POST /manager-work-db/work/review-answers` (loopback only), the agent relays
it, and the control plane exposes
`POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers` with
`{id, text, author, choice_turn_id?}`. The task is in the path, so a body
cannot aim an answer at another task. Storing is as passive as reading: it is
not an access, it restores no snapshot and it starts no turn of its own — the
answer becomes that task's **next turn**, whose origin is `review_answer`
(`app_request` is only what turns stored before the rename carry). The
current contract, with the answers it gives, is in
[The one write, and the receipt it records](#the-one-write-and-the-receipt-it-records).

### Lifecycle, and why listing is not taking

`ledger_requests_list` shows requests oldest `seq` first and changes nothing.
Taking one is `ledger_requests_claim` (CAS on `expected_version`, so exactly one
parent wins and the rest get `conflict`); it returns a `claim_token` that
`ledger_requests_dispatch` and `ledger_requests_ack` require. Only an ack
reaches `processed`/`failed`, with the result a person reads and the turn that
carries it — so a request that was looked at and dropped stays visibly open.

`ledger_requests_dispatch` records the intent **before** the outside action:
`operation_key` (the parent's own idempotency key for that action),
`operation_target`, and `dispatch_state` `intended` then `dispatched`. This is
the [external operation reconciliation](#external-operation-reconciliation)
discipline applied to requests, and it is what makes a crash survivable.

A claim that lapses is not a free retry:

- no dispatch recorded → nothing can have happened outside, so the request is
  claimable again as `claimed`;
- a dispatch recorded → the request becomes `reconciling`, and the claim reply
  says `reconcile: true` with the earlier `operation_key`/`operation_target`.
  On a reconciling request a *different* operation key is refused unless
  `observed=not_accepted` states the parent established the earlier dispatch
  never landed. The recorded key is accepted as a retry, but **the key is this
  ledger's own tracking handle, not platform idempotency**: it makes a resend
  safe only where the receiving system itself deduplicates on it. The platform's
  own `POST /sessions/{id}/write` takes no such key, so re-sending a prompt
  there starts another turn — when acceptance is unknown, establish what landed
  before writing again rather than relying on the key.

A lapsed holder's token is refused for both dispatch and ack, so a parent that
comes back late cannot report over the one that took the request meanwhile.

### Discovery, and the parent's order of work

Every `ledger_get`/`ledger_list` task record carries `requests` —
`{pending, claimed, reconciling, last_seq}` — when any request ever arrived. A
parent that only reads its task list still sees that someone asked something;
the counts and `last_seq` move when anything changes.

The order a parent applies, each step its own tool call:

1. On its ledger check, read `requests` on the tasks it owns; a non-zero
   `pending` or `reconciling` is work.
2. `ledger_requests_list` the task, oldest `seq` first.
3. `ledger_requests_claim` the oldest open one. A `reconcile: true` reply is
   handled before anything else: establish what the earlier dispatch did, then
   either ack the outcome found or re-dispatch under the recorded key.
4. Re-read the task (`ledger_get`): a request is new user input, so a `blocked`
   or `review` task is re-evaluated rather than skipped. The request does not
   change the task's status or approval by itself, and an unrelated block is not
   cleared because a request arrived.
5. `ledger_requests_dispatch` with `intended`, then act within the approval
   scope already in force (a tool approval, a human merge gate and a session
   command stay exactly where they were), then `dispatch` again with
   `dispatched`.
6. `ledger_requests_ack` with `processed` or `failed`, the result, and
   `related_seq`.
7. Record the task's own change with `ledger_put` as usual.

## Offered choices

> **Retired (schema version 3, AC-N10).** `ledger_choices_*` and `basis_version` are gone. Choices are a turn's `choices`, written only by `task_review_open` (PRD AC-N8, AC-N13). The current contract is in
> [Work records (tasks and turns)](#work-records-tasks-and-turns); this section is the record of the ledger.

What the app offers a person to say about one task is written **by the session**,
never by the app. `ledger_choices_put` replaces a task's set — up to 6 entries of
{`choice_id`, `label`, `request_text`} — and `expected_version` must be the
task's **current** version, which becomes each entry's `basis_version`.

Reads serve only the entries whose `basis_version` equals the task's current
version. So a task that moves leaves its choices behind automatically: nothing
has to be deleted, a stale sentence is never shown, and a request can never be
sent from one. Writing against a version that no longer holds is a conflict —
read the task again and write the sentences against the version that now holds.
`ledger_choices_clear` empties the set, which the app shows as "none offered"
while keeping free text.

Hiding a stale entry from the read is only half the rule: a screen opened before
the task moved still holds the old sentences, so **the store itself refuses the
pick**. A request carrying `choice_id` is accepted only when that choice is one
the task still offers (its `basis_version` equals the task's current version),
and when the `choice_basis_version` the caller saw agrees with it — which also
refuses a screen whose task re-published the same `choice_id` at a newer
version. The refusal is `stale_choice` (HTTP 409), distinct from a reused id, so
the app can say the screen is out of date, keep the words already typed, and
re-read the task. Free text carries no `choice_id` and is never refused this way.

A choice is a sentence to send, not a permission: it grants no tool approval and
no merge, and the request it fills in is stored like any other
([User requests](#user-requests)) with the `choice_id` beside it, so the session
can tell which of its own sentences came back.

## Task history

> **Retired (schema version 3, AC-N10).** `sp_ledger_task_events` and `ledger_events_list` are gone. A task's history is its turns (`turn_list`). The current contract is in
> [Work records (tasks and turns)](#work-records-tasks-and-turns); this section is the record of the ledger.

The ledger's own task history went with the ledger's tables in schema
version 3. The three-hop read that went with it is gone as well — the sidecar's
`GET /session-db/ledger/events?task_id=&after_seq=&limit=`, the agent's
`/ledger/events` and
`GET /api/v1/sessions/{id}/ledger/tasks/{taskID}/events` — and nothing takes
their place on the old path.

What a person reads as a task's history now is **that task's turns** (AC-N9
4-2): what was asked of it, what it was told to do and what came back are kept
as the turns themselves. They are read outside the session through the work
records' own path —
`GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns` — and no claim token,
operation key or dispatch state is on that path.

## Work records (tasks and turns)

The work records are the shape the repository owner agreed on: **a task row and
a turn row, nothing else**. New work is written in them. They live in the same
manager work DB and are reached through the same `db` MCP. They began beside the
ledger and replaced it at schema version 3 (AC-N10); the next paragraph is why
they began that way.

Why both, while the ledger stood: the ledger document carries the parent's own bookkeeping — approval
scope, session cursors and seqs, preservation state, monitor rows — and that
does not fit in a task and a turn. Reshaping `sp_ledger_tasks` to the agreed
shape would drop records the parent still acts on, so the ledger tables stay
exactly as they are and a migrated row's parts that have no column here are
preserved verbatim beside it.

### The agreed shape

`sp_work_tasks` — `id`, `session_id` (null means unassigned), `title`,
`description`, `completion_criteria`, `status`, `version`, `created_at`,
`updated_at` (null means never recorded). Status is `planned`, `running`,
`review`, `completed`, `cancelled`, `unknown` — the ledger's own domain with the
two statuses that said one thing folded into one, and one status genuinely
added. See
[The one status a person's judgement owns](#the-one-status-a-persons-judgement-owns)
for what happened to `blocked` (folded into `review`, then retired), and
[Cancelling a task](#cancelling-a-task) for why `cancelled` is its own status
rather than a flavour of `completed`.

### Cancelling a task

`cancelled` is a task that was called off and will not be finished. It is its
own status rather than a flavour of `completed` because the two answer different
questions — `completed` says the completion criteria were met — and a reader
that cannot tell them apart counts abandoned work as delivered.

Both are **terminal**: they are where a task stops rather than a step on the way
there. A reader that groups finished work groups the two together; a reader that
asks what was delivered asks for `completed` alone. The two groupings are named
once on each side so they cannot drift apart (`workTerminalStatuses` on the
slot).

**Cancelling says where a task stopped. It does not rewrite how it got there.**
A cancelled task keeps every turn it had, including one that is still open — a
request nobody answered is what actually happened, and closing it would write an
end nobody gave. It keeps what its turns' dispatch records say, too: an
operation the parent already handed to another system happened, and calling the
task off does not unhappen it. So the status carries no cleanup of its own.

#### The backfill, and what counts as evidence

Before this status existed, a parent that called a task off had two places to
put the fact and neither was the status: its own bookkeeping, which nothing a
person reads shows, and the title, where a `[취소]` prefix was the only way to
make it visible. So the fact was recorded twice, in neither place the status
filter reads, and the task went on counting as delivered.

`task_cancel_backfill({request_id, after_id?, limit?, dry_run?})` writes the
status onto those tasks. It names no task and holds no task version — it is not
a parent changing a task it read — and it finds its own candidates from what the
bookkeeping already says. A slot whose bookkeeping has been retired has nothing
for it to read, so the call is left out of `tools/list` there.

**Only a task that had already stopped is written.** The rows this exists for
are the ones sitting at `completed` while a status filter counted them as
delivered. A task that is still live — `planned`, `running`, `review`, or a
status this image does not know — is refused with its status in the reason,
however plainly its bookkeeping states the cancellation: what is recorded there
is a cancellation that was *asked for*, and whether it took effect is not
settled. A scan is the wrong thing to settle it with, because the cost of being
wrong is a task somebody is in the middle of, closed under them. Live work
reaches `cancelled` the ordinary way instead — a stored request moves `review` to
`planned`, and a parent then writes the status holding the version it read.
There is no path from `review` straight to `cancelled`.

**Only a structured, explicit statement counts**: `details.cancelled` as a JSON
boolean `true`, or `details.cancellation` as a JSON object. The object's presence
is the whole statement; what is inside it (when, by whom, why) is the parent's
own and is not read. Everything else is left alone or reported, never
interpreted:

| In the bookkeeping | What the backfill does |
| --- | --- |
| `"cancelled": true` / `"cancellation": {…}` | writes the status |
| `"cancelled": false` | nothing — an explicit no is a statement too |
| prose that says it was cancelled | nothing — a sentence is not a flag |
| a `[취소]` title prefix, with no statement | nothing — see below |
| `"cancelled": "true"` (not a boolean) | reports it as refused |
| `"cancelled": false` **and** `"cancellation": {…}` | reports it as refused |
| details that are not readable JSON | reports it as refused |

The title is deliberately not evidence. A title is written for a person to read,
and reading one as a machine-readable flag is how a task called
`[취소] 취소 흐름 점검` gets called off for being *about* cancellation. The
prefix is management decoration, so a task the backfill does write has the
prefix taken off its title — and the title it had is kept verbatim in
`sp_work_task_title_original` and answered by `task_get` as `original_title`,
because the cleanup happens once and nobody can check a one-off against an
original it threw away. A title that is nothing but the prefix keeps the title it
has, reported as `title_kept`: a task has to have a title.

The answer reports `scanned`, every task written with the status it came from
and the field that stated it, `already_cancelled`, `refused` with reasons, and
`counted_as_delivered` — how many of the written tasks had been sitting at
`completed`, which is the number this one-off exists for. `dry_run` reports all
of that and writes nothing. Rerunning writes nothing new: a task it already
wrote is simply already cancelled, and the first `original_title` recorded wins
so a second pass cannot record an already-cleaned title as the original.

`sp_work_turns` — `id`, `task_id`, `session_seq`, `request` (the person's words,
verbatim), `instruction` (what the parent passed to the session doing the work),
`response` (that session's final answer, verbatim), `explanation` (the parent's
own account of the result for the person), `question`, `choices`, `artifacts`,
`requested_at`, `started_at`, `ended_at`. The id is assigned by the database and
increases across the whole database, so it is also the order turns happened in;
a task's turns are indexed by `(task_id, id)`.

**Nothing else is added to the two entities** — a reader of `sp_work_tasks` sees
the agreed columns only. `response` is never a summary the parent wrote; that is
`explanation`. Omitted fields are null, because a turn is written as it happens
rather than all at once. Text bounds exist for the reason the ledger's do: a
slot's storage budget is shared with the session's own archive, so one task
cannot be an attachment.

### The one status a person's judgement owns

`review` is where a task sits when a person has to settle something. There used
to be two statuses for that — `blocked` and `review` — and they said the same
thing: the work has reached something only the person can decide. Two names for
one fact cost twice. A reader had to ask for both to see everything waiting on
them, and a writer had to guess which one the other side would filter on. So
there is one, and **no third name was introduced in its place**: no "waiting",
no "held", no second chip beside it.

> **Retired 2026-12-12 (user decision): the `blocked` alias.** What follows
> until the next note is how the fold worked while `blocked` was still accepted.
> It is no longer: a `status` filter, a `task_put`, the HTTP `?status=` query and
> the control plane's filter refuse `blocked` like any word outside the domain
> (`invalid_argument`, HTTP 400), and `task_put` answers no `alias_applied`. A
> row an older image stored under the word reads as `unknown`, with
> `stored_status: "blocked"` and the basis beside it — the same as any value
> this image does not know. No production slot held such a row when it was
> retired, and the app never sent the word.

Folding is not renaming, and no row on disk was rewritten. `blocked` became two
things:

- **An alias on input.** A `status` filter, a `task_put`, the HTTP `?status=`
  query and the control plane's own filter all accept it and read it as
  `review`. A writer running an older image keeps working and a filter somebody
  saved while that was a status still finds the work it was saved to find.
  Nothing is stored under the word — `task_put` answers with
  `alias_applied: "blocked"` so the writer knows what landed.
- **A classification on output.** A row an older image wrote as `blocked` keeps
  its byte, and its status is resolved on the way out from evidence that is
  already beside it. It is never answered as `blocked`, never answered as
  `unknown`, and never left out of a page. The stored word and what decided
  travel with it as `stored_status` and `status_basis`, so the resolution can be
  checked rather than taken on trust. There is no migration, no schema change
  and no new table.

**Every legacy row resolves to `review`.** Nothing is resumed on the strength
of an old row. The basis names what keeps it there, in order:

1. A recorded, unsettled decision (`details.review`).
2. A question on a turn nobody has closed. What the person was actually shown
   is plainer evidence than any bookkeeping.
3. Silence: no question is invented for the row, and the basis says there was
   none.

> **Retired 2026-12-12 (user decision): the technical wait.** A legacy row whose
> book stated `details.technical_wait` with an `owner`, a `due` and a `retry`
> condition used to resolve to `running`. That reading is gone: whether a failed
> check is worth running again is for the monitor to judge on the run it
> observes, and no production slot held a `blocked` row when it was retired. The
> key is neither read nor removed where a book still carries it. Slots whose
> turn trigger an earlier image created keep that trigger's exception for such a
> row.

**The status filter selects on the status a reader sees.** That cannot be one
SQL predicate without the query and the resolution drifting apart, so the query
selects every row that could resolve to the asked-for status and the resolution
runs over what comes back. Which means the page is cut *after* the resolution,
never before: a post-pass over an already-cut page would hand back short pages
and silently drop the rows it skipped, so the read keeps going until the page is
full or the candidates run out. The cursor is still an id and still moves
forward only, so resuming after it re-reads the skipped rows and skips them
again rather than stepping over work. A page cut short by the scan bound comes
back **with** a cursor, never with an empty one. The statuses partition the
tasks — every task, legacy rows included, answers to exactly one — so paging one
status after another sees every task once and no task twice, and the alias
selects exactly what `review` does.

**Leaving review at all is the person's own submitted request.** `review` is
where the work stopped because somebody has to settle something, and the one
thing that settles it is that person acting: a sentence they picked from the
ones offered, or their own words, stored through the request route, which
receives the task as `planned` in the transaction that stores it. **The ordinary
writer and the two closing calls are none of them that exit** — a task
shown as `review` refuses `task_put` at every status that leaves review,
`planned` and `unknown` included and whether or not a formal review record or
question is open (a task moved to `planned` with no request stored says somebody
replied when nobody did), and it refuses both closing calls, and a deferral, an approval granted somewhere else and a result
somebody accepted are things to record beside the question rather than answers
to it. After the receipt the monitor judges on the permission actually in force
and the work actually left, which is where `task_review_resume` and
`task_review_complete` come in. They ask positively that the request is stored
(a request-origin turn after the review's own), so a write that merely moved the
status off `review` does not open them. The question itself offers at least one
real sentence to send; free text is always available beside it.

After submission the recorded review stays open at `planned`. The writer takes the
submitted turn and uses `task_review_resume` to move it to `running`. The
review history retains the subject and confirmation. A generic status write
cannot orphan an open review. The review calls use the following evidence.

| Call | Transition | Evidence |
| --- | --- | --- |
| `task_review_open` | `→ review` | On the task's latest turn, which must still be open (an earlier or an ended turn is refused with `conflict`), record the target, scope, route, basis, full decision question and at least one sendable choice. A wait on a machine stays running. While a review is still open the same subject answers `already_open` and a different one conflicts. A `completed` or `cancelled` task is refused with `conflict` — a correction is new work. |
| `task_review_resume` | `planned → running` | A request stored after the review was opened. Record the applicable decision in `outcome.evidence` and the work left in `outcome.remaining`. |
| `task_review_complete` | `→ completed` | A task that still carries the open review (after the person's request), or running work whose review was already resumed. A completion verdict must be on record quoting the task's current criteria (AC-N19). Supply what the person's answer told you as `outcome.evidence`, the original completion criteria verbatim and empty remaining work; no request turn may still be open. `outcome.accepted`, `outcome.accepted_turn_id` and `outcome.accepted_request` are optional and recorded on the closed review for a reader; `accepted=false` is refused. Which choice the person picked is not read. |

Reopening the same active target, scope and route returns `already_open`.
A competing question conflicts. A refused transition rolls back its task,
turn and bookkeeping changes and creates no write reply.

**The ordinary pre-approved path needs no review** — a task that never needed
anybody's judgement goes planned → running → completed through `task_put`, with the
same completion verdict before `completed`,
with no extra go-ahead. Taking the turn and recording its dispatch still require
ownership (the turn's claim token and dispatch record). And registration
synthesizes nothing beside the task: one `task_put` writes the task row and its
write reply, and every other record in the namespace stays empty, so there is no
flag anywhere that could read as "this task may not start".

Three things stay separate: pressing an offered choice fills a draft (it is a
sentence, not a permission), submitting it becomes the next turn and receives a task shown in review as
`planned`, and the monitor reading what came back and confirming the
prerequisites is the call above. A wait on a machine — a CI run in flight, a
retry the policy already allows — stays `running`, because it is nobody's
question. Whether to run a failed check again is the monitor's judgement on the
run it observes; the platform keeps no statement of it (the
`details.technical_wait` reading was retired on 2026-12-12).

What a review replaces is kept rather than overwritten: the previous review goes
onto `details.review_history` with the confirmation beside it, and for a legacy
row the stored word and the field that read it go there too — otherwise the only
account of why the task was ever held would be erased by the move. No call here
touches a turn's `request`, `instruction`, `response`, `explanation` or
`ended_at`. Bookkeeping this image cannot parse as JSON is left exactly as it is
and a write through it is refused: it may be the only copy of something.

**What this does not claim.** The platform cannot see whether an approval was
really applied out there. What it does is require the confirmation to be named,
keep the named confirmation beside the task, and never move the task on a guess.
The control plane passes a status filter through as the caller wrote it, and
refuses a word outside the domain before it reaches the slot.

### Status writes (AC-N15 retired)

> **Retired 2026-12-12 (user decision).** AC-N15 made every status move a named
> event (`create`, `claim`, `ask`, `receive_request`, `resume`, `complete`,
> `accept_and_complete`, `cancel`, `cancel_backfill`, …) with its own evidence,
> recorded an intent row in `sp_work_transition_intent`, and had two SQLite
> triggers abort any status change without one. The whole layer is gone: the
> event table, the per-event evidence checks, the intent table and the triggers.
> A slot an AC-N15 image left at version 4 or 5 drops the triggers and the intent
> table on its next open and is written at version 6.

A status is what the writer writes, under version CAS. The server checks that it
is a word in the domain (`planned`, `running`, `review`, `completed`,
`cancelled`, `unknown`); which
move to make, and what has to have happened first, is the monitor's convention.
What still holds, because it is not about events:

- **Entering `review` is `task_review_open`.** `task_put` neither creates a task
  at `review` nor moves one there (`conflict`): it has no field for the question,
  so the person would be shown a review with nothing to answer. Correcting a task
  already shown as `review` is allowed (AC-N13 14번).
- **Leaving `review` is the person's request.** A task shown as `review` becomes
  `planned` in the transaction that stores their request (AC-N7 6번); no
  `task_put` and no review call takes it off `review` (AC-N7 7번·AC-N13).
- **An open review is not orphaned.** While a task carries an open review
  record, `task_put` will not move it to `running` or `completed`; the review
  calls settle it.
- **A finished task stays finished for the person.** A request on a `completed`
  or `cancelled` task is refused (`task_closed`, AC-N7 보완) and
  `task_review_open` refuses it (AC-N13 보완). `task_put` itself no longer fences
  terminal statuses.
- **A same-status write keeps the stored byte.** Writing back the status a
  reader was shown — a value this image cannot place, a legacy `blocked`
  included, shown as `unknown` — while correcting a title or
  the criteria leaves the stored status as it was.

What a completion means is the monitor's statement, and the platform requires it
to be on record (AC-N19, 2026-12-12): every write into `completed` — `task_put`
or `task_review_complete` — needs the monitor's **completion verdict** (below),
quoting the criteria the task will carry after the write. Without one, or with
one quoting other criteria, the write is a `conflict` that names
`record.completion_verdict`. A write that leaves an already completed task
completed (a corrected title) is not a way in and is not asked. A person's
review answer is what the monitor judges from; the platform does not read it
as a condition.

**The platform collects the result; the model types none of it (AC-N18,
2026-12-12).** What came back for a turn is written on the turn by
`turn_collect({task_id, turn_id, close?})`, from the platform's own reading:

- **A turn dispatched to a worker session.** The sidecar asks the lane that
  dispatched it for the worker's write receipt, indexed by the assignment
  (task, turn, claim token, operation key, target, instruction), and re-reads
  that assignment inside the transaction. It writes the receipt's `ticket`
  onto the dispatch record (settling `dispatch_state` as `dispatched` — a
  receipt is proof the work went out) and the accepted sequence as
  `turn.session_seq`. Once the lane has read the worker's own turn, it writes
  that turn's phase-qualified `final_answer` verbatim as `turn.response` and
  keeps the worker's `ended_at` beside the receipt (`worker_ended_at`).
- **A turn handed to the monitor lane.** `lane_answer` on the ticket does the
  same thing as it answers: receipt and accepted sequence once the monitor has
  taken it, the final as `response` once it is done.
- **A request the parent answered itself.** `task_direct_reply_context` binds
  the parent utterance to the request; once that utterance has ended,
  `turn_collect` writes its final verbatim as `turn.explanation` and closes the
  request with that utterance's end. The worker sequence and response stay
  empty. The request may be any open one nobody was handed, not only the
  task's newest turn.
- **A request the parent answered without binding it (AC-N18 16–18,
  2026-12-25).** When a parent utterance ends well, the agent keeps its final
  with the tasks its work record calls named, in the state tree, so a restart
  does not lose it. Naming a task is not answering a request, so nothing is
  closed from that alone: `turn_collect` refuses and lists the kept replies
  that could be the answer (ticket, end, opening words), and the writer that
  has read them calls again with `reply_ticket`. The words and the end are
  still the platform's own reading. A reply that ended before the request was
  made, that was bound to another request, or that never named the task is
  refused, and so is one that would replace an explanation already there.
- **A request a later turn carried.** `carried_by_turn_id` names a later turn
  of the same task whose instruction named this request by its turn number
  and whose result is collected and closed. The request ends with that turn's
  end, keeps its explanation (required), and answers `collected: handed_over`.
  It carries no result of its own: a completion verdict on it is refused and
  names the turn that carried it.
- **Closing.** `close: true` ends a dispatched turn with the worker's own end.
  Without it the turn stays open, so a review question about the result can
  still be asked on it; closing later reads the end kept beside the receipt,
  not the lane, so it survives the lane restarting.

`collected` answers `accepted` (receipt only), `answered` (the result is on the
turn) or `closed`. Calling it again reports what is there and rewrites
nothing; a different receipt, seq, final or end than the one recorded is a
`conflict`. It takes no versions — it writes what the platform read, not what a
caller decided — and moves `turn_version` when it changes the turn. A refusal
names why (no receipt yet, the lane restarted, the assignment changed, no reply
bound at the task's version) rather than leaving a later write to fail.

**The platform sends the instruction too (AC-N18 11–14, 2026-12-17).** After
`turn_dispatch(intended)`, `turn_send({task_id, turn_id, claim_token})` writes
the turn's instruction, exactly as stored, to the task's session and records
the receipt in the same call. It names the turn in the worker by a key made
from the assignment, kept on the dispatch record (`turn_key`) before the write
leaves. A lost reply is answered by the same call again: a turn the worker
already has runs once and answers with its first receipt (`replayed`). An
archived session is refused and nothing is sent. `tool_approvals: true` asks
for what `session_write`'s `toolApprovals` asks for.

- The sidecar asks every open sent turn by its key and, once the worker's turn
  has ended, writes the final as `response` and the end as `worker_ended_at`.
  The turn stays open for `turn_collect({close: true})`. Neither the manager's
  nor the worker's restart loses it.
- `collected: failed` is a worker turn that ended in error, was canceled or
  said nothing; `worker_status` names which. `collected: lost` is a turn the
  worker no longer has, because its session came back from an older state.
  `close: true` ends either with `response` empty.
- `collected: undelivered` is a turn the worker never took (AC-N18 15,
  2026-12-23): it has no receipt, and the worker, asked by its key, has no
  record of it or dropped it before running it. `close: true` ends it with
  `response` empty, so an instruction that should no longer go out does not
  have to be sent to be closed. A turn carrying a request needs its
  `explanation` first. If the worker cannot be asked, or has the turn, the
  close is a `conflict`: a write whose reply was lost looks the same from here.
- A worker whose image keeps no keys does not echo one. Its turn is recorded
  without `turn_key` and collected like one sent with `session_write`.

So `turn_patch` refuses to set `response` on any turn, and `session_seq` and
`ended_at` on a dispatched turn; it refuses to set `ended_at` on a request
(clearing it still reopens one). `turn_append` refuses a `response`. Each
refusal is `invalid_argument` and names `turn_collect`. A progress message, a
summary or a different turn's answer cannot reach `response` at all, because
nothing the writer types is taken for it.

This replaced a separate record of what the platform had observed
(`sp_work_observed_turn`), against which the model's copy of the same values
was compared on every write. With one writer there is nothing to compare.

**Record the completion verdict.** After judging a collected result, call
`task_book_put` with the current `expected_book_version`, preserving the rest of
the book. Set `record.completion_verdict.result_turn_id` to the result judged,
`completion_criteria` inside it to the task's criterion verbatim, and
`evidence` to what you judged on. In `record.details` set `criteria_met=true`
and `remaining=[]`. The verdict is validated when it is written — it has to
name a collected and closed result turn of this task, quote the task's
completion criteria **as they are now**, and carry `criteria_met=true` with
`remaining=[]`; it is refused while a person's request newer than the latest
result is unanswered. Which result meets the criteria is yours to judge: the
platform no longer limits it to the result a person's `accept` pick named. No
earlier copy of the criteria is kept, so a verdict quoting criteria the task
has since reworded is refused. One verdict per task is kept
(`sp_work_completion_verdict`), and it is dropped when the book says work
remains or when its result turn is reopened or handed back — completing then
needs a fresh one. `completion_check`, the former name, is still read on input;
sending both names with different values is `invalid_argument`, and
`task_book_get` answers `completion_verdict` only. Replaying the committed
request returns its original response.

**Provider handoff.** The control-plane write/read routes and the manager's
MCP provider must preserve the same structured receipt across their boundary.
On default `session_write`, the collector reads `session.id`, `ticket` and
`accepted_seq`. On `session_read` it reads `session.id` and `turn` or
`turns[]`, matching `ticket` and `seq` before using a successful
`final_answer` and `ended_at`. The older provider serializer omits receipt
fields from default replies. A successful HTTP relay alone therefore cannot
establish that a manager received the proof.
Verify the installed provider's default calls for both manager roles before
claiming deployment compatibility. A slot test or a provider stand-in can
exercise the server contract while that installation check is still pending.

**The submission still lands on `planned`.** A task shown as `review` becomes
`planned` in the transaction that stores the request, `planned` means
*received, nobody has picked it up yet*, and the monitor reads what came back
before writing `running`. A replayed submission answers with the turn it already
stored and moves nothing.

### The one task a parent lane may write itself (AC-N17)

AC-N11 put writing in one lane's hands. That is right for the general case — the
parent is a person's conversation and must not block — and wrong for the case a
person asks for by name: *"진행해줘, 끝까지 봐줘."* There the work is one task, the
person is sitting in front of the parent lane, and every step of it went through
a second lane's queue: hand over, take a receipt, poll the receipt, read the
record the other lane wrote. Each hop added a state nobody wanted — *accepted,
outcome unknown* — to a conversation whose whole point was immediacy.

So one task at a time moves into the parent's own hands. **Not by relaxing the
boundary — by moving it.** Three calls, and the parent lane is the only one
offered the first two:

| Call | Does |
| --- | --- |
| `task_direct_claim` | Takes the writer role for one named task, and answers with everything already in flight on it. |
| `task_direct_release` | Hands it back, under a compare-and-swap on the direct hold's own version. |
| `task_direct_get` | Says who holds what. The monitor reads this to know which task is not its this round. |

For a new selection, pass `expected_version=0` and the full planned
`task` payload to `task_direct_claim`. Creation and selection commit together.
For an existing task pass its current version and omit the payload.
The claim returns the task, counters, inflight dispatches and selected
writer's `unlocks`, including review open/resume/complete. The person
submits their judgement through the existing review-answer route.

On a paired manager, a successful `turn_collect` records the worker ticket
and accepted seq. For a held task that durable acceptance registers the
wait. The sidecar reads the exact ticket through its scoped session gateway.
It reconciles on registration, startup and while waiting. Running without
a pending approval produces no model prompt. An approval ID, terminal
outcome or submitted review answer adds a generation-scoped event. The
parent queue serializes its delivery with user inputs. Read
`task_direct_get(task_id)`, the original task and turns before acting.
The event is a notice to reconcile and confers no approval. The worker must
support ticketed reads; server-reported receipt loss is a distinct outcome.
On release, the receiving lane uses the stored ticket and seq to collect
from the worker. An unavailable gateway delays observation.

Four properties, each enforced rather than described:

- **One writer.** The right moves; it is never held twice. The calls a direct
  hold cannot move are refused on the lane, in front of the arguments. The writes
  it can move are refused inside the write's own transaction — the answer depends on
  which task was named and on a row that could change between reading it
  outside and writing it inside. The tool list offers those writes to both lanes,
  because the list does not read the selection and cannot know which task it is;
  hiding them would hide them from the lane that is supposed to use them the
  moment a person selects one. The boundary is the guard, not the menu.
- **One direct hold.** A partial unique index on `state='held'` makes "at most
  one direct hold" a database constraint rather than a Go check — the same
  two-layer discipline the transition fence uses. The read before it is the
  message; the constraint is the guarantee.
- **Inheritance, not restart.** A claim returns each open turn with the seq it
  was accepted at, whether somebody had taken it, and what its dispatch record
  already says went out — and **reissues the claim token** of every turn that
  was taken. Reissuing is what makes this a single-writer transfer rather than
  two writers holding a token each: the monitor's token stops working the
  moment the parent's is minted, and `turn_dispatch` requires the token, so of
  the two lanes exactly one can act for that assignment. `started_at` is not
  touched — rewriting it to the handover time would make an assignment already
  running look like one that just started. The dispatch itself is never
  rewound, so the record keeps saying what happened. A re-claim from a
  different incarnation is the parent restarting: same `selection_id`, the row
  renamed to the holder that is actually there, version moved, **generation
  unchanged** — a restart is not a second choice. A different `selection_id` on
  a held task is refused rather than quietly renamed.
- **Return is recorded.** Release is a compare-and-swap on the direct hold's
  version and the released row stays. The key is `(task_id, generation)`, so
  the next claim **appends** the next generation beside the one that was handed
  back instead of writing over it — "who held this, from when, until when and
  why they let go" is readable for every generation (`task_direct_get` with a
  `task_id` returns that history). The answer carries `open_turns`: what was
  still running, with each turn's seq and dispatch record, which is the
  handover note the parent owes. No token goes with it — releasing is not
  taking, and the lane that picks the task up next takes its turns the way any
  lane does. A release ends nothing else: an open turn stays open, a dispatch
  that went out stays recorded, and no request is cancelled by it.

**Registering new work needs no selection.** A new task handed over with
`lane_ask` exists only in the monitor lane's queue until the monitor writes it,
and a restart in between loses it. So the parent lane creates the task itself:
`task_put` with `expected_version` 0 and status `planned` is accepted without a
direct hold, and the monitor finds it on its next walk of the planned tasks.
That is a right to create and nothing more. Any other status is
`invalid_argument`, an id that exists or was deleted is a `conflict`, and
changing the task afterwards takes a selection or the monitor like any other.

**Selecting and handing over are mutually exclusive.** Doing both is the one way
to get the work done twice — the monitor would take the turn the parent is
holding, and neither side would know the other had started. So a `lane_ask` that
names a held task is refused before anything is sent, and the refusal names the
two ways forward: write it here, or release it and let the monitor's round take
it. A handover that names no task, or names another one, works exactly as
before.

`sp_work_direct` is additive and carries **no schema version bump**. An image
without this code simply has no such table: it opens the database and keeps the
AC-N11 boundary it already enforced — a parent lane with no write tools at all,
which is the *closed* side of this change. A rollback loses the direct path and
cannot lose a record. Forward, the table appears on existing slots the next time
they open. Nothing is backfilled: a direct hold records what happened from here
on.

### API

`task_get`, `task_list`, `task_put`, `task_delete`, `turn_append`, `turn_patch`,
`turn_list`, `turn_dispatch`, `turn_send`, `turn_collect`, the one-off `task_cancel_backfill`
(§「Cancelling a task」), the three selection calls `task_direct_claim`,
`task_direct_release` and `task_direct_get` (§「The one task a parent lane may
write itself」 — they write no record of a person's work, they decide which lane
writes one task's records under the selected task guard), the three session cleanup
calls `session_cleanup_list`, `session_cleanup_delete` and `session_cleanup_retain`
(§「Sessions of a finished task」), and the two migration tools below. Reads change
nothing; `task_get` carries `turns_total` and the latest turn, so a parent sees
at a glance whether a request is waiting, and `turn_list({open: true})` selects
the turns that still need it — a request arrived and the turn has no `ended_at`.
A turn is consumed when its result is collected and it is closed
(`turn_collect`), not by reading it.

Every mutation takes `request_id`, under **manager work DB write idempotency**
(write idempotency for short): the same id with the same arguments returns what
was committed then, and the same id with different arguments is a conflict
rather than a second action. The id is unique across the database, not per
tool — the fingerprint covers the tool's name, so the same id on another write
tool is a conflict. A retry is answered before the direct-hold check and the
version check (the role-based lane guard still comes first). The first answer is kept as one row of `sp_work_write_replies`, in the
same transaction as the write. Before schema version 10 this was called the
"idempotency receipt" and the table was `sp_work_receipts`. It applies to the
write tools of the manager work DB only: `lane_ask`'s resend (a ticket kept in
sidecar memory), a review answer's `id` (its turn origin) and `turn_collect`
(no `request_id`; the same values change nothing) keep their own rules. So do the
session cleanup calls, which take no `request_id`: deleting a session that is
already gone answers `done` again, and keeping one again replaces the reason.

**Exclusion is a compare-and-swap, in three separate lanes.** Comparing a
version without moving it is not a lock, and an earlier revision of this
document was wrong to claim otherwise — measured, two parents holding the same
task version both appended a turn, and both replaced the bookkeeping, with the
later write silently overwriting the earlier one's approval scope. The lanes:

| Write | Holds | Moves |
| --- | --- | --- |
| `task_put`, `task_delete` (task state) | `expected_version` | the task's `version` |
| `turn_append`, `turn_patch`, `turn_dispatch` | `expected_version` **and** `expected_turn_version` | `turn_version` only |
| `turn_collect` | nothing — it writes what the platform read | `turn_version` when the turn changed |
| `work_legacy_put` (parent bookkeeping) | `expected_book_version` | `book_version` only |

Each swap is a single conditional `UPDATE` whose row count is checked, so of two
parents holding the same counter exactly one succeeds and the other is told
which counter to read again. `turn_version` and `book_version` are internal
management counters — not columns of the agreed records — and they are returned
by `task_get`, `turn_list` and `work_legacy_get` so a writer has them before it
writes.

Keeping the lanes apart is the point: a turn write and a cursor advance leave
the task's `version` alone, and the app's offered choices are basis-versioned
against *that*, so routine parent bookkeeping never invalidates a screen nobody
touched. Only a real task change does. `expected_version` on a turn write still
has to match — it says "the task has not changed under me" — but it is the turn
lane's counter that does the excluding.

`task_put` is a full replacement: unnamed fields are not preserved. A deleted
task id is retired permanently, so a later create under it is a conflict rather
than a revival.

A turn's lifecycle is owned, and ownership is a token rather than a timestamp.
Writing `started_at` takes the turn and returns a `claim_token`; taking one that
is already taken is refused, and clearing `started_at` hands it back and
destroys the token. `turn_dispatch` requires that token, the turn to be taken,
and the turn not to have ended. An earlier revision checked only that
`started_at` was set, which is a time and not an identity — measured, a second
caller that merely re-read the counters was allowed to record an outside action
for a turn another parent was working. The token lives in internal management
(`sp_work_turn_claim`), not in the agreed turn, and never appears in a read
view.

Once a key is recorded it keeps naming the same action: the same
`operation_key` may be re-recorded (that is what an idempotency key is for) but
may **not** be pointed at a different `operation_target`, and `dispatched` may
not be rewound to `intended` — unsaying "it left" would let a later reader
believe nothing had. A replayed `request_id` returns the committed answer
**without** moving the counter.

**None of this is external exactly-once, and it is not claimed to be.** What the
slot guarantees is one recorded intent per turn, a single holder who may write
it, no rewind, and a key that cannot change its target. Making the outside
action happen once is the outside system's job, keyed on `operation_key`, which
is why the parent records the key *before* acting. Once a turn has ended, its `request`,
`instruction`, `response` and `explanation` are the record a person was shown
and are not rewritten; reopen a request by clearing `ended_at`, or append the
next turn. A dispatched turn's end is the worker's and is not cleared.

### Sessions of a finished task

Finishing a task and cleaning up its worker sessions are separate facts (AC-N24).
No status write waits for a cleanup, and no cleanup moves a status or a version.

A session of a `completed` or `cancelled` task is *pending* as soon as the task
finishes. That is derived, not registered: `session_cleanup_list` joins the
relations these records state — the task's `session_id`, its turns' dispatch
targets, the preserved relations — against the live `session_list`.
`sp_work_session_cleanup` holds a row only for a pair somebody acted on.

`session_cleanup_delete` refuses with `conflict` while the records say the session
is needed (an unfinished task uses it, another task keeps it, a turn sent to it
has not ended, a preservation duty or an old retention mark stands) or while it
is running a turn. Whether the work inside is preserved is the caller's to
establish and say in `evidence`. The state becomes `done` only when a deletion was
issued from here **and** the session is absent from the list; absence alone is not
evidence, because the list carries only the caller's tenant. A deletion that did
not remove the session stays `pending` and counts in `failed_attempts`.

`session_cleanup_retain` keeps a session with a reason until `recheck_at`, seven days
by default, when it returns to the list. Deleting and keeping are the monitor
lane's; the parent lane reads the list. Sessions no task names are only reported
(`include_unlinked`).

The monitor lane is not offered the K3s MCP's own `session_delete`, which deletes
without these checks. `session_cleanup_delete` calls it at the plain address.

### Reading GitHub

`github_pull_request_get` and `github_commit_get` (AC-N25) sit on this MCP because
both lanes judge work by them and neither has a shell. Every lane may call them.
Nothing is stored. Each call asks the K3s MCP, at the sidecar's plain address, for a
token for the one repository with read permissions only, reads GitHub with it and
drops it; no result, error or log line carries it.

`found: false` is answered only after the repository itself was read. Any other
failure is an error, and a part that could not be read is named in `unverified`:
callers delete sessions on these answers, so unread is never reported as absent. A
commit counts as kept only through `kept_by`. GitHub's list of a commit's pull
requests omits those closed without merging, so they are found by search and then
checked against their commits, because search also returns descriptions that quote
the SHA.

### Facts only the parent chat can see (AC-N26)

The monitor asks with `parent_check_request`: a task, the turn that raised the
question, and items that each say what to verify and what evidence settles it.
The parent returns `parent_check_answer` with one result per item. The monitor
takes it with `parent_check_apply`, once, recording its conclusion and next action.
`sp_work_parent_check` holds all of it. No call writes the task's status, version
or turns, so a check cannot stand in for a review answer, an approval or a claim.

Delivery reuses the direct events' loop and admission: a lane takes the prompt
only between turns, under a key made of the check, the lane and the attempt. A
receipt means the lane took the message, never that it verified anything. A lane
that lost its queue is told again. One that ended three turns without acting is
not: an unanswered check goes back to the monitor, and an unapplied answer stays
in `parent_check_list` for its round.

A check records a digest of the task's description, completion criteria, delivery
plan and the person's last request. When that changes, or the task ends or is deleted, the
check is withdrawn and a late answer is refused. While the task is in review or
held by the parent, nothing is delivered or applied.

### A worker's turn that ended (AC-N27)

The result loop records a worker's answer on its open turn, then names that turn
to the monitor lane: task, turn, worker, ticket, seq and how it ended, never the
answer. A task in review, finished or held by the parent is left out, and so is
everything while the monitor lane has no schedule, which is how a stopped monitor
looks. The prompt waits in the lane's own queue when the lane is busy.

Nothing about it is stored. An open turn whose worker has ended is what is owed,
so a refused or lost prompt is sent again from the records, and a restart can
repeat one for a turn that is still open. `turn_collect` with `close` is what makes
a second prompt, or the round, find nothing to do. The notice closes no turn and
moves no status.

### Reading the work from outside the session

The ledger-shaped views have nowhere to put what the agreed model carries, so a
reader that only had them could show that work exists but never the work. The
work records therefore have their own read path, the ledger view's path with the
work records behind it: sidecar `GET /manager-work-db/work/tasks` and
`GET /manager-work-db/work/turns?task_id=` (loopback only, GET only) → the agent's
`/work/tasks` and `/work/turns` → `GET /api/v1/sessions/{id}/work/tasks` and
`GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns`.

A task record carries the agreed columns, `turns_total`, the `latest_turn`, and
`migrated` — which says the task came from the ledger, so a reader knows the
ledger also holds history and parent bookkeeping about it. A turn carries every
agreed field and an `origin`: empty for a turn the session wrote, `user_request`
for one migrated from a ledger request, `review_answer` for a person's answer
to an open review, and `app_request` for one the same route stored before it
took only review answers (2026-12-12). **No claim token, operation key or
dispatch state is on this path** — what the parent handed to another system is
its own bookkeeping and has never been part of what a person reads.

While a task is shown as `review`, the card and `task_get.latest_turn`
identify the turn named by the open review. An older slot can contain a later
result or observation. Its chronological position and original content remain
available through the turns endpoint. A selected request names the open
decision's turn ID. A free-text request omits the ID. Both use the normal
request transaction and retain its replay semantics.

During review, record worker output, end evidence and monitor explanations
on their existing turns with `turn_patch`. Keep the question and choices
intact. Store other observations in the task book. The current review and
its history survive book updates that omit them. Append a new exchange after
the person's official submission. If the recorded decision is absent, invalid
or already answered, the card offers free input. The person can request a
scope check there. A monitor can then act on the stored request and open a
fresh review when the normal review-opening conditions hold.

The pages are keyset like the ledger's, a page size out of range is refused
rather than clamped, and a status outside the domain *and* the one accepted alias
is refused rather than answered with an empty page. A task record whose status
had to be resolved carries `stored_status` and `status_basis` on this path too,
so the reading can be checked from outside the session
([The one status a person's judgement owns](#the-one-status-a-persons-judgement-owns)). A task with no turns answers an empty page; a task
the slot does not have is **not found**, because an empty page reads as "nothing
has happened yet" and would hide a wrong id. A read while the migration holds
the database is a conflict rather than a half-copied page.

A task's turns page can be read from either end. By default it is oldest first:
`after_turn_id` is an exclusive lower bound and `next_cursor` is the page's
newest id, which is the order a parent folding the record walks. Passing
`before_turn_id` — **present even with no value** — asks for the same record
newest first instead, which is what a screen that shows the latest exchange on
top reads: the value is an exclusive *upper* bound, an empty or zero one means
"from this task's newest turn", and `next_cursor` is then the page's *oldest*
id to pass back as the next `before_turn_id`. Such a page carries
`order: "desc"`, so a reader can tell a newest-first page from an oldest-first
one it asked for and did not get — a deployment without the parameter ignores
it, and reading that page as if it were reversed would put the oldest exchange
where the latest belongs. Naming both bounds at once is refused rather than
resolved. Either direction orders by turn id, which is the order the turns
happened in: the id rises across the whole database, so there is no second sort
key for a page boundary to tie on.

New work's history **is** its turns: a task created after the cutover has no
ledger history and none is invented for it, and a past management event is not
dressed up as a turn. A migrated task keeps its ledger history on the ledger's
own `/ledger/events` route, which is where a reader goes for it.

#### Where the monitor lane stands (AC-N16)

The reads above answer about *tasks*. None of them is about the lane that writes
those records, so a person whose request was handed to a monitor could see the
task sitting in review and not whether anything was looking at it — the one
recourse was reading the monitor's own transcript and inferring. One more read
answers that, on the same shape of path: sidecar
`GET /manager-work-db/work/monitor` (loopback only, GET only) → the agent's
`/work/monitor` → `GET /api/v1/sessions/{id}/work/monitor`. It takes no
parameters: the answer is about that session's one monitor lane, so there is
nothing to page through and nothing a caller could point elsewhere.

Three distinctions are the whole reason for the shape, and in each the wrong
reading is the reassuring one:

- **Not paired, versus a resting monitor.** A manager running one conversation
  answers `paired: false` and nothing else, rather than a lane that reads as a
  monitor with nothing to do.
- **Idle, versus not observed.** Whether the lane is working is the lane's own
  answer, read from its `/queue`; when it does not give one, `observed: false`
  carries why. A zero value here would paint an unreachable lane as a resting
  one, which is the exact failure this read exists to catch.
- **This run, versus the monitor's history.** The recent activity is the lane's
  own in-memory receipts — the lane starts with an empty table and a new run id
  by design — so it carries `scope: "this_lane_run"`, because a reader that took
  it for the history would report a restart as work that vanished.

There is no queue of owed notices (2026-12-13). A review answer notice is one
hop to the monitor lane that is not recorded; an answer whose notice was refused
or lost with a restart is an open turn the monitor's standing round finds, and
the round takes an unstarted review answer turn ahead of other open turns. The
earlier shape carried the notice rows (`queue.notices`, with `waiting`,
`lost_with_lane_restart` and `unobserved`); they went with the rows.

What the answer does not carry is any turn's words or final answer. The record
is the one copy: a turn's words are in the lane's own conversation, already
readable under its lane parameter, and what the monitor decided is in the work
records it wrote. A third copy here could disagree with either. And the read
starts nothing, cancels nothing and re-sends nothing — every hop it makes is a
GET. Steering a request that
is already running, and assigning work, are other routes; a view that could do
either would be a second way to do a thing that must happen once.

##### What one turn did, in what may be published

A receipt carries that turn's **final answer**, so a turn still going had nothing
to show and a finished one showed only its last paragraph. The scrollback holds
more, and it is still not what gets published — the reason is the shape rather
than the size. A transcript is one text stream: a reader outside cannot tell an
assistant's sentence from a tool line from an error, and whatever a future
projector writes into it would go out with it.

So a turn carries a short list of **classified events, written where the
classification already happens** (`data-plane/cmd/agent/codex_stream.go`). Two
kinds and no others:

- **A message** is a sentence the lane already wrote into its own conversation.
  Publishing it is not a new exposure: the owner reads that conversation through
  the lane read today.
- **A tool** is a call's **display name** and whether it started or failed. The
  name is the one the projector already writes, and that is the surface the
  session's managed config allows it to call (AC-J5) — so the permission that
  decided the tool is the permission that decides the publication. This path
  makes no judgement of its own.

What is left out, each for its own reason: **reasoning** (already dropped by the
projector — it is what the model thought, not what it said), **tool arguments
and results** (a name says a tool ran; an argument says what it ran on),
**failure text** (it quotes the call often enough to be the arguments by another
route — the status says it failed), and **command output, file diffs,
credentials and anything of another session** (none of them is this reader's,
and the only input here is what the projector classified for this turn).

The list lives with the run's receipts and **nothing is backfilled**: a turn
from before this code, or from a previous run, has no list and the answer says
`events_collected: false`. "Nothing was recorded" and "nothing happened" are the
two readings this surface exists to keep apart, and both bounds — the list's
length and one message's length — are said rather than hidden.

It is read on the one path a person's screen uses: `POST /read` with a `lane`
and a `ticket`, where the session is the tenant's, the lane is named and the
turn is the receipt's. A receipt names the run that issued it, so a previous
run's number resolves to nothing. The sidecar's own `/turn` hop, which resolves
receipts in bulk for the monitor view, does **not** carry the list. And the read
gives the lane nothing: it issues no receipt and queues no prompt.

#### The one write, and the receipt it records

A reader outside the session has one write: a person's **review answer** — their
answer to the open review of one task — which becomes that task's **next
turn**. The sidecar serves
`POST /manager-work-db/work/review-answers` (loopback only), the agent relays it, and the
control plane exposes
`POST /api/v1/sessions/{id}/work/tasks/{taskID}/review-answers` with
`{id, text, author, choice_turn_id?}`. The task is in the path, so a body cannot
aim a request at another task; the author is the storing caller's own derivation
from the boundary that authenticated the person, and like a task's `session_id`
it is bookkeeping that grants nothing. The caller's id is the idempotency key:
the same id with the same words answers with the turn already appended (200),
and the same id with different words is a `conflict` rather than a second turn.
A pick carries the turn it was offered on, and a pick from a turn the task has
moved past is refused as `stale_choice` so the words the person typed are theirs
to keep.

A pick identifies the offered turn and one distinct `request_text`. The slot
records the selected index, declared action and target on the submitted
request. A terminal decision must bind the task, original result turn, its
ticket and criterion. The writer compares the latest actual request and
action at use. The review target for a result is `<task_id>/turn/<result_turn_id>`.
Free text, including the exact text of a button, and legacy choices without
an action remain ordinary requests. Only a task shown as `review` is received
as `planned` by submission.

**The parent chat is a second way in to the same write.** When a person answers
an open review in the parent chat, the parent lane's `task_review_answer` calls
the same store: one transaction, the same refusals, one hand-off. It works on any
task in review, held by the parent or not. Two things differ, because here a
model says which message answers which question. The stored words are the
platform's own copy of a message the lane received (`GET /person-messages`,
loopback only); a message it cannot find whole is refused with
`message_not_found`. And the message has to be provably the person's: the
control plane marks a write only when the caller's token proved an account in
`PERSON_CHAT_SERVICE_ACCOUNTS` (the app's chat account). Another session, a
schedule or a caller without a token is refused with `sender_not_proven`, and
the person answers on the review screen instead. The mark is not proof against
another pod that connects to the session pod's port directly: pods inside the
cluster are trusted, an accepted limit (2026-12-28) that the agent's
`/work/review-answers` relay shares. And the call names the review it read
(`review_turn_id`, `question`), so a replaced question, or a message older than
the review, is refused with `stale_review`. A message that is one offered choice
and nothing more records that choice's decision. A choice the person changed
records no decision: their words are the answer, and the choice they referred to,
the question and the parent's note stay beside the turn in `sp_work_chat_answer`,
read as `chat_answers` on `task_get` and `turn_list`. The result's `handoff` says
who continues. AC-N7 8번 is the full contract.

**Only a task in review takes an answer, and the write is named for it
(2026-12-12).** A task shown as `planned`, `running` or `unknown` asked nobody
anything, so an answer to it is refused with `not_in_review` (409) and leaves
no turn — what a person wants to add to such a task goes to the manager in
chat. A pick sent to a task no longer in review is refused as `stale_choice`,
because choices are offered only in review and the screen is out of date. The
write's names follow: the routes are `.../review-answers` (the old
`.../requests` and the agent's `/work/requests` were removed the same day once
no app build or pod still called them), the turn's origin is `review_answer`,
and the records
beside the write were `sp_work_review_answer_decision` and
`sp_work_review_answer_wake`. Schema version 7 is that rename: on open it
drops the two review triggers, renames the two records and rebuilds the
triggers. Turn origins already stored as `app_request` are left as written —
some were words on planned or running tasks — and every check that asks
whether a person answered counts `review_answer`, `app_request` and
`user_request` alike. An image that knows only version 6 refuses a slot at 7
on the schema gate.

**A person is asked only in review, and a finished task stays finished
(2026-12-11).** A question and its choices are written by `task_review_open`
alone, in the transaction that moves the task to `review`, on the task's latest
turn; a reader follows the turn the open review names, so a review an earlier
image opened on an older turn is still shown and answerable. `turn_append` and
`turn_patch` may only clear them, and refuse to set them with
`invalid_argument`. Reads offer choices only on a task shown as `review` — the
latest turn of any other task is projected without its question, which stays
in the turn list as history. A task shown as `completed` or `cancelled` is not
reopened: `task_review_open` refuses it with `conflict`, and a request stored
on it is refused with `task_closed` (409) and leaves no turn. A correction or a
follow-up is new work, written as a new task. The `correct` decision and
event, and the correction choice that used to be appended to a completed
result, are gone; rows an older image wrote with them remain as history. A
cancellation uses the bound `cancel` decision received from review and
cancellation bookkeeping, and runs from `planned` or `running`.

Storing starts no turn, mints no claim, wakes nothing and restores no snapshot.
It changes **one** thing beside the turn, and only for a task that was waiting
on the person: a task **shown as** `review` is moved to `planned` in the same
transaction that stored the request. Shown, not stored — the eligibility is read
from the answer the read path gives for that task (`readWorkTask`), which is the
status a person is actually looking at, and it is judged **before** the store
adds a turn of its own so that this transaction cannot be asking about a state
it has already moved. `planned` here means *received, nobody has picked it up
yet* — the request is an open turn, and the monitor still has to read what came
back, weigh it against what it asked and against the permission the person
actually holds, and only then assign the work. So:

- The new turn id and the new status **commit together or not at all**. There is
  no state in which a task was received but the request was not, and a refusal
  anywhere in the store leaves the task exactly where it was.
- `running` stays the monitor's to write, on a real hand-off. An acceptance, a
  hold, an explanation or an approval nobody applied moves nothing by itself and
  grants nothing on the strength of having been typed.
- **Nothing else about the task moves.** A task answered as `planned`,
  `running`, `completed` or `unknown` is left as it is, so a request stored on
  work that is already running or finished cannot send it backwards. A row an
  older image stored under a word this image does not write follows the same
  rule on the answer rather than on the byte: it is read as `review` and is
  received. **That reading is not decided here** — this path asks the read path
  and copies none of its classification. A replay of an id already stored answers from the
  turn that is there and never re-moves the status, which is what keeps a late
  retry of an answer the app never saw from pulling a task the monitor has since
  taken back into the queue.
- The question the person was asked, the choices offered beside it, the turn it
  was asked on and the task's own description and completion criteria are
  **untouched**, and so is the parent's own bookkeeping. Somebody sending a
  sentence settles no decision, so the account of what was asked and why has to
  survive into the monitor's own handling of the answer.
- The task's `version` moves with the status, because a status is a new state of
  the task rather than an event on it (a turn alone moves `updated_at` and the
  turn lane's counter, not the version). A monitor holding the version it read
  before the request landed is therefore told to read again instead of writing a
  status over the receipt.

Delivering "a request arrived" to the monitor's existing lane is a separate
concern that consumes this commit. It has to act on the stored turn rather than
re-test the task for `review`: by the time it runs the status is `planned`, and
a second test would drop exactly the request it was told about.

`turn_dispatch` records what the parent is about to do outside this database
before it does it (`operation_key`, `operation_target`, `dispatch_state`
`intended` → `dispatched`). It is bookkeeping beside the turn, not a turn field,
and it follows [External operation reconciliation](#external-operation-reconciliation):
a different operation key on a turn that already recorded a dispatch is refused
unless `observed=not_accepted` states the earlier one was established never to
have landed — and that statement is itself refused once a worker's receipt is
collected on the dispatch record, because the receipt is proof it landed
(AC-N18).

### The ledger, and the move that is over

The ledger these records came from is gone, and so is every tool around the
move: `work_migrate`, `work_migration_report` and `work_rollback_export` went
with the ledger itself (AC-N10), and `work_retire`, the snapshot pair
`work_backups`/`work_backups_prune` and the state report `work_state` are
removed now that no slot can be mid-move. **Nothing replaces them, under this
name or any other.** The surface is the agreed records and the parent's own
bookkeeping beside a task — and that is all it is.

A call to one of the removed names is still answered rather than met with
"unknown tool", so a parent holding an older `tools/list` learns the change on
its first call. What the answer says is what is true, not the name of the next
management call: there is no move to make, no snapshot of one to keep, and no
transition state to be in.

**Where a caller stands is answered by its own call.** Every work call passes
the schema gate first, so a call that is answered *is* the statement that this
database is servable, and a refusal carries the reason by name. That cannot
drift from the truth the way a separate report can, and it needs no tool of its
own.

The records that existed only to manage the move go with the tools: the
migration and retirement step logs, the verbatim copies the migration kept
beside each moved row, **and the transition state itself**. `sp_work_meta` keeps
one column — the version — because a version is a fact about the file's shape
while a state described where a move had got to, and no move can run here. All
of it is dropped on a one-time step to schema version 3, taken when the database
is opened, reachable only from a database whose rows already *are* the work
records, so it never drops the last copy of anything. "Where a task came from"
is **not** one of those records: it is owned (`sp_work_task_origin`,
`sp_work_turn_origin`) and it stays, which is what keeps `migrated` honest in
the pages a reader outside the session gets.

**Leftovers are cleared on open, and nothing reads them (2026-12-13).** A
database already at version 3 or later that still holds one of those tables —
an older image could write a later version without having dropped them — is
cleared of them when it is opened, without moving its version. So no reader
looks for them: `task_book_get` answers from the parent's own record alone
(its `kind` and `legacy_status`, which only the verbatim copy could fill, are
gone), and a turn's origin and a retried outside id are looked up in
`sp_work_turn_origin` alone. A task's bookkeeping still outlives `task_delete`;
it is read as it was and `task_book_put` refuses it with `conflict`.

**A slot whose ledger was never adopted is refused, not served.** This image
has no door to move it, so answering its reads would mean reporting "no work"
about rows that are sitting right there. Instead every work call on such a
database is refused with `schema_version`, and the refusal carries the upgrade
path: serve that slot with the image that still offers `work_retire`, which
moves the records, then deploy this image to it. **Any** of the ledger's tables
is enough to refuse on — checking only the task table would let a slot whose
tasks were adopted but whose unanswered requests were not through, and those
requests are rows a person is waiting on. The ledger is left byte for byte as it
is. A database left at version 1 with no ledger beside it — a move an older
image did not finish — is refused the same way, with the same path, rather than
being given an invented state.

The version is what keeps the removal honest in both directions: an image that
still has the retirement tools refuses a database at version 3 rather than
reporting a step log that is gone, and this image refuses anything above it.

**Versions 4 and 5 carried the transition fence (AC-N15, retired).** An image
with the fence wrote `sp_work_transition_intent` and two triggers on
`sp_work_tasks` that aborted any status change without an intent row.

**Version 6 takes the fence down.** A database created by this image is written
at 6 directly; a slot left at 3, 4 or 5 takes a one-time step on open that drops
the two triggers and the intent table (its rows with it — they recorded moves
checked by a rule that no longer exists, and nothing reads them) and writes the
new version, in one transaction with the caller's own work. The bump is the same
compatibility story told the other way round: an image that still has the fence
would recreate the triggers on its next open and then refuse every status move
this image makes. At version 6 it fails on the schema gate instead, on its first
call.

**Version 8 collects results onto the turns (AC-N18, 2026-12-12).** The
observed-turn record and what hung off it — `sp_work_observed_turn`,
`sp_work_result_offer`, `sp_work_decided_result`, `sp_work_decided_basis`,
`sp_work_completed_result`, `sp_work_result_check`, `sp_work_check_source` and
the trigger `sp_work_capture_result_criteria` — are dropped. The dispatch record
gains `ticket` and `worker_ended_at`, and the verifier's check moves to
`sp_work_completion_check` (one row per task). A slot at 7 (or older) takes a
one-time step on open, in the caller's transaction: each observed receipt goes
onto its dispatch record with the worker's end, an accepted sequence or final
that was observed for the assignment a turn still has but not yet copied onto
it is written on the turn (which is what `turn_collect` would do — the receipts
it would read are gone with the pod the image change restarted), open turns
stay open, and each task's latest check with evidence is kept. An image that
knows only version 7 would look for observed rows on every result and refuse
every collected turn, so it is stopped at the schema gate.

**Version 9 names the verdict and requires it (AC-N19, 2026-12-12).** A slot at
8 renames `sp_work_completion_check` to `sp_work_completion_verdict`, rows and
all, on open in the caller's transaction; a slot holding both tables is refused
with nothing changed. A slot at 7 or older lands on 9 directly, writing the
kept verdicts into the renamed table. An image that knows only version 8 would
complete tasks with no verdict, so it is stopped at the schema gate.

**Version 10 names write idempotency's table (2026-12-13).** A slot at 2 to 9
splits `sp_work_receipts` on open, in the caller's transaction, before any other
step: the monitor's pod reclaim claims, kept there under `monitor-pod/<UID>`,
move to `sp_work_reclaim_claims` keyed by the bare UID, and what stays is
renamed `sp_work_write_replies`, rows and all. A slot holding the old table
beside either new one is refused with nothing changed. A slot at 8 or older
lands on 10 directly. An image that knows only version 9 would recreate an
empty `sp_work_receipts` and replay nothing, so it is stopped at the schema
gate.

**Version 11 names the review answer notice (2026-12-13).** A slot at 2 to 10
renames `sp_work_review_answer_wake` to `sp_work_review_answer_notice`, rows and
all, on open in the caller's transaction; a slot holding both is refused with
nothing changed, and a slot at 6 or older moves `sp_work_request_wake` straight
onto the new name. The same day the answer to storing a review answer reports
the notice as `notice` (was `relay`), the monitor view lists its rows under
`queue.notices` (was `queue.handovers`), and the prompt names the delivery
`notice-<turn id>` (was `wake-<turn id>`). The control plane reads the old
fields from a pod that has not restarted onto this image, and the monitor skill
recognises both delivery names. An image that knows only version 10 would
recreate an empty `sp_work_review_answer_wake` and tell the monitor nothing, so
it is stopped at the schema gate.

**The notice is no longer recorded (2026-12-13).** Later the same day the notice
row went altogether: the sidecar sends the monitor lane one notice after the
store commits and keeps nothing — no row, lease, receipt, re-delivery or attempt
count — and a replay sends nothing. A slot at 2 to 11 loses
`sp_work_request_wake`, `sp_work_review_answer_wake` and
`sp_work_review_answer_notice` on open, rows and all, and stays at 11; the
rename step above is gone with it. The answer to storing a review answer
carries no `notice`, the monitor view carries no `queue`, and the control plane
no longer reads the old `relay` and `handovers` fields — a pod that has not
restarted may still send them, and they are ignored. The prompt drops
`attempt=`. An image that knows 11 recreates an empty notice table and serves
on, so no bump is needed.

## External operation reconciliation

Before create/write/delete, record operation key/kind/intent and approved scope.
The key is bookkeeping, not platform idempotency. After success, record actual
ID/response. If DB recording fails, preserve that response in the conversation;
do not repeat the external operation. A write acceptance ends the parent's turn
immediately, even if its receipt needs reconciliation.

On user return, read only the owned/authorized session at its saved nextOffset,
store the exact returned cursor, and require final plus matching end seq.
Worker push acceptance is not result collection or evidence of user readership.
For unknown create outcomes reconcile inventory/creation evidence before any
retry; names are not unique. For delete-response loss check passive inventory,
not session_read (which can restore a pod). Record deletion only after confirmed
absence, retaining unresolved state/reason/next action. Never delete while
unpreserved/unpushed work or a queued/running turn remains. Keep review sessions
only for actual follow-up. Merge requires an explicit request; skill refresh
and list/read verification follow a confirmed merge before parent cleanup.

## Verification and rollout boundary

Local tests exercise the default surface (ledger only, raw calls refused with
the opt-in named) and the debug surface, the read-only HTTP view (same pages as
`ledger_list`, GET only, no SQL reachable, `limit` refused rather than clamped,
non-loopback refused, proxy passthrough intact) and its control-plane route
(pages and cursor, ownership scoping, 501/409 distinguished from an empty
ledger, and a read leaving a snapshot untouched), preservation of user
tables/user_version, schema refusal,
transaction rollback on write-reply failure, single-winner CAS, replay and ID reuse,
validation, filtering/keyset pages, raw transaction cleanup and close/reopen.
Pod-spec tests cover the slot-level mount. These do not claim a deployed NFS restart/snapshot/restore test.

For the work records they cover the agreed columns being exactly those columns,
task and turn CRUD with version CAS and retirement, global turn ordering, the
open-turn queue, single-winner concurrent writes, replay, validation and schema
refusal. For the move being over they cover the one-time step to version 3
dropping the transition's own records *and its state column* while leaving the
carried work and the owned origins untouched, writes still working against the
rebuilt meta row, that step being idempotent across opens, a new slot being born
past the move, a slot still holding any ledger table refused with its rows left
intact and the upgrade path named, a slot left mid-move refused the same way, an
unknown version refused rather than read, and the removed names being neither
listed nor callable **nor re-offered under another name** — the listed surface is
asserted exactly, no listed tool's description reaches a removed call, and every
removed name answered through `tools/call` points at no other dead name.

The relay the control plane reads through is covered on the one input that
decides its answer: a slot that keeps a manager work database serves the sidecar's
own pages and forwards the caller's page arguments, and a slot whose type keeps
none answers 501 on both reads and on the request write. The capability the
relay asserts on is also pinned at compile time, because a workload that stops
satisfying it does not fail to build — it just answers 501 everywhere, which is
indistinguishable from the honest 501.

After authorized merge/deployment, verify tool discovery in the parent,
restart and snapshot/restore with the same slot, and that a deleted and
recreated chat session on the same slot reads the earlier session's rows.
Refresh parent skills, then list/read changed skills and references. A skill
refresh alone does not deploy runtime tools; before availability use the skill's
conversation-record fallback. This implementation session does not create test
cluster sessions, merge, deploy, or refresh the parent.
