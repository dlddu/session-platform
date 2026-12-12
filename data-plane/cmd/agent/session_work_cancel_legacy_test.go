package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// This file is the merge increment between the fold (#284) and the one-off
// cancel status (#274). Both changes touch the same word from opposite ends:
// the fold stops `blocked` being a status and turns it into an input alias and
// an output classification, while the one-off adds a terminal status and a
// backfill that walks every existing row. The question they share is what a
// `blocked` byte on disk means to the backfill, and it has two answers that
// must not be mistaken for each other:
//
//   - a byte an older image wrote, which is read through the evidence and left
//     alone; and
//   - what the writer in this image does when it is handed the word today,
//     which is to store review and never the byte.
//
// One test each, because a single test over both would pass while either half
// was wrong.

// legacyBlockedFixture seeds the rows an older image would really have left:
// the status byte written straight to the table, the parent's own bookkeeping
// beside it, and the turns it had already taken. Nothing here goes through
// task_put, because task_put in this image cannot produce these rows.
func legacyBlockedFixture(t *testing.T, s *managerWorkDB) {
	t.Helper()
	// A live task first, so the work namespace and its tables exist before raw
	// SQL reaches for them.

	// Waiting on a person, with no basis recorded. The commonest old row.
	seedStoredStatus(t, s, "old-silent", workStatusBlockedLegacy)
	seedTaskBook(t, s, "old-silent", map[string]any{"note": "승인 기다리는 중"})

	// Waiting on a machine, said in the structured shape. The fold reads this
	// as running: there is no decision to put to anyone.
	seedStoredStatus(t, s, "old-wait", workStatusBlockedLegacy)
	seedTaskBook(t, s, "old-wait", map[string]any{
		workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "2026-11-28T10:00:00Z", "retry": true,
		},
	})

	// Waiting on a person *and* carrying a cancellation statement. This is the
	// row where the two changes actually collide: the statement is structured,
	// so the backfill can read it, and the task is live, so it must not act on
	// it.
	seedStoredStatus(t, s, "old-asked-off", workStatusBlockedLegacy)
	seedTaskBook(t, s, "old-asked-off", map[string]any{
		"cancelled": true,
		"note":      "사용자가 그만하자고 했는데 아직 확정은 아님",
	})

	// A machine wait that also carries the statement — refused for the same
	// reason, reported under the status it is shown at rather than the byte.
	// The retry condition is a sentence rather than `true`, because that is the
	// other shape a parent writes and it has to resolve the same way; `false`
	// is deliberately not used here, since a wait nobody may retry is one
	// somebody has to look at and so reads as review.
	seedStoredStatus(t, s, "old-wait-off", workStatusBlockedLegacy)
	seedTaskBook(t, s, "old-wait-off", map[string]any{
		"cancelled": true,
		workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "2026-11-28T10:00:00Z",
			"retry": "CI 재시도 정책에 따라 두 번까지",
		},
	})

	// Turns the old rows had already taken. The backfill has no business
	// touching any of them.
	//
	// Only the two person-waiting rows carry an unanswered question, and that is
	// deliberate: a question on an open turn is read ahead of a machine wait, so
	// hanging one on the machine-wait rows would quietly turn them into review
	// rows and this fixture would stop covering running at all.
	for _, id := range []string{"old-silent", "old-asked-off"} {
		workExec(t, s,
			`INSERT INTO sp_work_turns (task_id,request,question,choices,artifacts,requested_at)
			 VALUES (?,?,?,?,'[]','2026-11-01T00:00:00Z')`,
			id, "이거 해 줘", "어느 쪽으로 할까요?",
			`[{"label":"그대로","request_text":"그대로 진행해 줘"},`+
				`{"label":"중단","request_text":"여기서 멈춰 줘"}]`)
	}
	for _, id := range []string{"old-wait", "old-wait-off"} {
		workExec(t, s,
			`INSERT INTO sp_work_turns (task_id,request,response,choices,artifacts,requested_at,ended_at)
			 VALUES (?,?,?,'[]','[]','2026-11-01T00:00:00Z','2026-11-01T01:00:00Z')`,
			id, "이거 해 줘", "돌려 뒀고 CI 결과만 기다리는 중")
	}
	newWorkTask(t, s, "anchor", "seed-anchor", map[string]any{"status": "running"})
}

// TestLegacyStoredBlockedIsReadThroughItsEvidenceAndTheBackfillLeavesItAlone
// is the first half: the byte on disk. It asks what the reader sees, what the
// backfill decides, and whether anything at all moved — over the dry run, the
// real run, and a second real run.
func TestLegacyStoredBlockedIsReadThroughItsEvidenceAndTheBackfillLeavesItAlone(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	legacyBlockedFixture(t, s)

	// What the reader sees. The byte is answered beside the status rather than
	// as it, so neither the old word nor the resolved one is lost.
	shown := map[string]string{
		"old-silent":    workStatusReview,
		"old-wait":      workStatusRunning,
		"old-asked-off": workStatusReview,
		"old-wait-off":  workStatusRunning,
	}
	for id, want := range shown {
		task := mustWork(t, s, "task_get", map[string]any{"id": id})["task"].(map[string]any)
		if task["status"] != want {
			t.Fatalf("%s is shown at %v, want %s", id, task["status"], want)
		}
		if task["stored_status"] != workStatusBlockedLegacy {
			t.Fatalf("%s stored_status = %v, want the old byte reported", id, task["stored_status"])
		}
		if basis, _ := task["status_basis"].(string); basis == "" {
			t.Fatalf("%s was resolved with no basis given: %v", id, task)
		}
	}

	// What the rows looked like before the one-off ran, read the way a reader
	// would: through the tool, not around it.
	type snapshot struct {
		shownStatus string
		stored      string
		basis       string
		title       string
		version     float64
		turns       float64
		turnVersion float64
		bookVersion float64
		latestTurn  map[string]any
		book        map[string]any
	}
	read := func(id string) snapshot {
		answer := mustWork(t, s, "task_get", map[string]any{"id": id})
		task := answer["task"].(map[string]any)
		basis, _ := task["status_basis"].(string)
		latest, _ := answer["latest_turn"].(map[string]any)
		return snapshot{
			shownStatus: task["status"].(string),
			stored:      storedStatusOf(t, s, id),
			basis:       basis,
			title:       task["title"].(string),
			version:     task["version"].(float64),
			turns:       answer["turns_total"].(float64),
			turnVersion: answer["turn_version"].(float64),
			bookVersion: answer["book_version"].(float64),
			latestTurn:  latest,
			book:        taskBookDetails(t, s, id),
		}
	}
	before := map[string]snapshot{}
	for id := range shown {
		before[id] = read(id)
		if before[id].turns != 1 {
			t.Fatalf("%s was seeded with %v turns, want 1", id, before[id].turns)
		}
	}

	// Dry, live, and live again. A one-off that is not idempotent is not safe
	// to re-run after a timeout, and a timeout is how this one will end.
	runs := []map[string]any{
		mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "dry-1", "dry_run": true}),
		mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "live-1"}),
		mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "live-2"}),
	}
	for i, answer := range runs {
		if written := backfilled(t, answer, "cancelled"); len(written) != 0 {
			t.Fatalf("run %d wrote %v, want nothing: every seeded row is live", i, written)
		}
		refused := backfilled(t, answer, "refused")
		// Only the two carrying a structured statement are reportable. The
		// other two state nothing either way and are passed over in silence.
		if len(refused) != 2 || refused["old-asked-off"] == nil || refused["old-wait-off"] == nil {
			t.Fatalf("run %d refused %v, want the two rows carrying a statement", i, refused)
		}
		// The reason names the status the reader will see, and names the old
		// byte too, so they are not left looking for a status the task does not
		// report any more.
		for id, wantShown := range map[string]string{
			"old-asked-off": workStatusReview, "old-wait-off": workStatusRunning,
		} {
			reason := refused[id]["reason"].(string)
			if !strings.Contains(reason, wantShown) || !strings.Contains(reason, workStatusBlockedLegacy) {
				t.Fatalf("run %d refusal for %s = %q, want %s and the %s byte named",
					i, id, reason, wantShown, workStatusBlockedLegacy)
			}
		}
	}

	// Nothing moved: not the byte, not the status it is shown at, not the
	// title, not the version, not the turns, not the parent's bookkeeping. And
	// no original-title record was laid down for a row that was never retitled.
	for id, was := range before {
		answer := mustWork(t, s, "task_get", map[string]any{"id": id})
		now := read(id)
		if now.shownStatus != was.shownStatus || now.stored != was.stored ||
			now.basis != was.basis || now.title != was.title ||
			now.version != was.version || now.turns != was.turns ||
			now.turnVersion != was.turnVersion || now.bookVersion != was.bookVersion {
			t.Fatalf("%s moved: %+v -> %+v", id, was, now)
		}
		// The turn the person was actually shown, word for word. A backfill
		// that rewrote a question would be rewriting the history the status was
		// read from.
		for _, field := range []string{"request", "question", "response", "choices"} {
			if fmt.Sprint(now.latestTurn[field]) != fmt.Sprint(was.latestTurn[field]) {
				t.Fatalf("%s rewrote turn %s: %v -> %v", id, field,
					was.latestTurn[field], now.latestTurn[field])
			}
		}
		if len(now.book) != len(was.book) {
			t.Fatalf("%s bookkeeping changed: %v -> %v", id, was.book, now.book)
		}
		for key, value := range was.book {
			if _, still := now.book[key]; !still {
				t.Fatalf("%s lost details.%s: %v", id, key, now.book)
			}
			if key == "note" && now.book[key] != value {
				t.Fatalf("%s rewrote details.note: %v -> %v", id, value, now.book[key])
			}
		}
		if answer["original_title"] != nil {
			t.Fatalf("%s had an original title recorded: %v", id, answer)
		}
	}
}

// TestTheWriterInThisImageNeverStoresTheBlockedByte is the second half: the
// word handed to the writer today. It does not check that `blocked` is
// *accepted* — the fold's own tests do that — it checks what ends up on disk
// and what the reader is told, which is the part the one-off then has to read.
func TestTheWriterInThisImageNeverStoresTheBlockedByte(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)

	// Created with the old spelling: an alias on the way in, folded to review,
	// and the answer says so. Then amended with it again.
	created := mustWork(t, s, "task_put", map[string]any{"id": "fresh", "request_id": "create-fresh", "expected_version": 0,
		"task": map[string]any{"session_id": "worker-1", "title": "새 작업", "description": "목적과 요구", "completion_criteria": "PR 이 머지되면 끝", "status": workStatusBlockedLegacy}})
	if created["alias_applied"] != workStatusBlockedLegacy {
		t.Fatalf("create answer = %v, want the alias named", created)
	}
	if got := storedStatusOf(t, s, "fresh"); got != workStatusReview {
		t.Fatalf("stored %q at creation, want %q", got, workStatusReview)
	}
	created = mustWork(t, s, "task_put", map[string]any{
		"id": "fresh", "request_id": "amend-fresh", "expected_version": taskVersionOf(t, s, "fresh"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "새 작업", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusBlockedLegacy,
		},
	})
	if created["alias_applied"] != workStatusBlockedLegacy {
		t.Fatalf("create answer = %v, want the alias named", created)
	}
	if got := storedStatusOf(t, s, "fresh"); got != workStatusReview {
		t.Fatalf("stored %q, want %q: the byte must not reach the table", got, workStatusReview)
	}

	// The same alias is accepted on the review raised by a question on running work.

	newWorkTask(t, s, "moved", "create-moved", map[string]any{"status": workStatusRunning})
	openOneReview(t, s, "moved", "moved", repoApproval())
	put := mustWork(t, s, "task_put", map[string]any{
		"id": "moved", "request_id": "put-moved", "expected_version": taskVersionOf(t, s, "moved"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": workStatusBlockedLegacy,
		},
	})
	if put["alias_applied"] != workStatusBlockedLegacy {
		t.Fatalf("put answer = %v, want the alias named", put)
	}
	if got := storedStatusOf(t, s, "moved"); got != workStatusReview {
		t.Fatalf("stored %q after a put, want %q", got, workStatusReview)
	}

	// The evidence route is for old bytes only. A task the writer put at review
	// through the alias is shown at review and carries no stored byte and no
	// basis, *even with a machine wait written beside it* — because there is no
	// byte left to resolve. This is the line that would blur if the alias were
	// stored and resolved later instead of folded on the way in.
	seedTaskBook(t, s, "moved", map[string]any{
		workTechnicalWaitKey: map[string]any{
			"owner": "ci", "due": "2026-11-28T10:00:00Z", "retry": true,
		},
	})
	task := mustWork(t, s, "task_get", map[string]any{"id": "moved"})["task"].(map[string]any)
	if task["status"] != workStatusReview {
		t.Fatalf("moved is shown at %v, want review: the word was folded, not stored", task["status"])
	}
	if task["stored_status"] != nil || task["status_basis"] != nil {
		t.Fatalf("moved = %v, want no stored byte and no basis to resolve", task)
	}

	// And so the one-off sees review, not the byte: a row written today is a
	// live review row with nothing legacy about it. With a statement beside it
	// it is refused under review alone, with no older-image note, because no
	// older image was involved.
	bookWithDetails(t, s, "fresh", "book-fresh", map[string]any{"cancelled": true})
	answer := mustWork(t, s, taskCancelBackfillTool, map[string]any{"request_id": "live-1"})
	if written := backfilled(t, answer, "cancelled"); len(written) != 0 {
		t.Fatalf("wrote %v, want nothing: review is live", written)
	}
	reason := backfilled(t, answer, "refused")["fresh"]["reason"].(string)
	if !strings.Contains(reason, workStatusReview) {
		t.Fatalf("refusal = %q, want review named", reason)
	}
	if strings.Contains(reason, "older image") {
		t.Fatalf("refusal = %q, want no legacy note: the row was written by this image", reason)
	}
	if got := storedStatusOf(t, s, "fresh"); got != workStatusReview {
		t.Fatalf("stored %q after the backfill, want %q untouched", got, workStatusReview)
	}
}

// TestCancellingATaskAPersonIsWaitingOnGoesThroughTheirRequest is the third
// question the two changes share: how a task actually reaches `cancelled` when
// somebody is being waited on. The one-off cannot do it — it refuses live rows
// — so it goes through the ordinary path, and the fold fences that path on a
// submitted request. The two rules compose into one route, and this walks it.
func TestCancellingATaskAPersonIsWaitingOnGoesThroughTheirRequest(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	h := workViewHandler(t, s)
	newWorkTask(t, s, "asked", "seed-asked", map[string]any{"status": "running"})
	openOneReview(t, s, "asked", "asked", repoApproval())

	beforeVersion := taskVersionOf(t, s, "asked")
	beforeBook := taskBookDetails(t, s, "asked")

	// Before they have said anything, nothing leaves review — and `cancelled`
	// is not an exception just because it is terminal. A task called off
	// without the person who was asked having answered is the same mistake as
	// one resumed without them.
	for _, status := range []string{"cancelled", "completed", "planned", "running"} {
		answer, code := workCall(t, s, "task_put", map[string]any{
			"id": "asked", "request_id": "early-" + status,
			"expected_version": beforeVersion,
			"task": map[string]any{
				"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
				"completion_criteria": "PR 이 머지되면 끝", "status": status,
			},
		})
		if code != "conflict" {
			t.Fatalf("task_put(%s) before a request = %s %v, want conflict", status, code, answer)
		}
	}
	// And the refusals left the task exactly where it was, question and all.
	if taskStatusOf(t, s, "asked") != workStatusReview ||
		taskVersionOf(t, s, "asked") != beforeVersion {
		t.Fatalf("the refusals moved the task: %v at %v",
			taskStatusOf(t, s, "asked"), taskVersionOf(t, s, "asked"))
	}
	if len(taskBookDetails(t, s, "asked")) != len(beforeBook) {
		t.Fatalf("the refusals rewrote the bookkeeping: %v -> %v",
			beforeBook, taskBookDetails(t, s, "asked"))
	}

	// They answer, in their own words, asking for it to be called off. The
	// request receives the task: review becomes planned in that transaction.
	if code := submitReviewAnswer(t, h, "req-1", "asked", "그만하고 취소해 주세요", nil); code != http.StatusCreated {
		t.Fatalf("submitting the request = %d, want 201", code)
	}
	if got := taskStatusOf(t, s, "asked"); got != "planned" {
		t.Fatalf("after the submission = %q, want planned", got)
	}

	// Their request is stored, but the review they were asked under is still
	// open, so the task is not finished with — a direct jump to `cancelled`
	// here would drop the question on the floor rather than settle it.
	cancelled, code := workCall(t, s, "task_put", map[string]any{
		"id": "asked", "request_id": "straight-to-cancelled",
		"expected_version": taskVersionOf(t, s, "asked"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": "cancelled",
		},
	})
	if code != "conflict" {
		t.Fatalf("planned -> cancelled with the review still open = %s %v, want conflict", code, cancelled)
	}

	// The way through is the ordinary one: the monitor reads what came back,
	// closes the review it opened, and then writes the status with the version
	// it read.
	// `remaining` has to say what is left, and on this route what is left is
	// the cancellation itself — the resume is not the end, it is the step that
	// gets the writer a status to write.
	resumeOneReview(t, s, "asked", "asked",
		"본인이 중단을 요청했다", "요청대로 작업을 취소하고 닫는다")
	if got := taskStatusOf(t, s, "asked"); got != "running" {
		t.Fatalf("after the resume = %q, want running", got)
	}
	details := taskBookDetails(t, s, "asked")
	details["cancelled"] = true
	bookWithDetails(t, s, "asked", "record-cancellation", details)
	prepareRunningCancellation(t, s, "asked", "explicit-stop")
	done := mustWork(t, s, "task_put", map[string]any{
		"id": "asked", "request_id": "cancel-asked",
		"expected_version": taskVersionOf(t, s, "asked"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": "cancelled",
		},
	})["task"].(map[string]any)
	if done["status"] != "cancelled" {
		t.Fatalf("the cancel = %v, want cancelled", done)
	}
	if got := storedStatusOf(t, s, "asked"); got != "cancelled" {
		t.Fatalf("on disk = %q, want cancelled: it is a status, not a classification", got)
	}
	// Their words and the review they were asked under both survive the
	// cancellation. What a cancelled task is *for* is being read afterwards.
	if answer := mustWork(t, s, "task_get", map[string]any{"id": "asked"}); answer["turns_total"].(float64) < 2 {
		t.Fatalf("turns after the cancel = %v, want the question and the answer kept", answer["turns_total"])
	}
	if history := taskBookDetails(t, s, "asked")["review_history"]; history == nil {
		t.Fatalf("the review history was dropped: %v", taskBookDetails(t, s, "asked"))
	}
	// One request, one receipt. Re-sending it does not take a second turn.
	if code := submitReviewAnswer(t, h, "req-1", "asked", "그만하고 취소해 주세요", nil); code != http.StatusOK {
		t.Fatalf("re-sending the request = %d, want the stored receipt replayed", code)
	}
	if got := taskStatusOf(t, s, "asked"); got != "cancelled" {
		t.Fatalf("the replay moved a cancelled task to %q", got)
	}

	// With nobody waiting on anything, the same write is ordinary. There is no
	// gate on cancelling as such — only on leaving a question unanswered.
	newWorkTask(t, s, "quiet", "seed-quiet", map[string]any{"status": "running"})
	prepareRunningCancellation(t, s, "quiet", "quiet-stop")
	straight := mustWork(t, s, "task_put", map[string]any{
		"id": "quiet", "request_id": "cancel-quiet",
		"expected_version": taskVersionOf(t, s, "quiet"),
		"task": map[string]any{
			"session_id": "worker-1", "title": "작업 '하나'", "description": "목적과 요구",
			"completion_criteria": "PR 이 머지되면 끝", "status": "cancelled",
		},
	})["task"].(map[string]any)
	if straight["status"] != "cancelled" {
		t.Fatalf("cancelling a task nobody is waiting on = %v, want cancelled", straight)
	}
}
