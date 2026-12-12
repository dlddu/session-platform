package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/agent"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func str(s string) *string { return &s }

// workFixture is the state the review asked to see end to end: a task created
// after the cutover with no turns, and a migrated task with two turns — the
// first finished, the second asking a question with choices.
func workFixture(stub *agent.StubClient) {
	stub.WorkRows = []session.WorkTaskRecord{
		{
			Task: session.WorkTask{
				ID: "task-fresh", SessionID: str("worker-1"), Title: "새 작업",
				Description: str("무엇을 why"), CompletionCriteria: str("머지되면 끝"),
				Status: "planned", Version: 1,
				CreatedAt: str("2026-11-19T00:00:00Z"), UpdatedAt: str("2026-11-19T00:00:00Z"),
			},
			TurnsTotal: 0,
		},
		{
			// A task a slot running an older image wrote as `blocked`. The slot
			// resolved it, and what it holds plus what decided travel with it so
			// that a reader out here can check the reading (AC-N13).
			Task: session.WorkTask{
				ID: "task-moved", SessionID: str("worker-now"), Title: "옮겨 온 작업",
				Status: "review", Version: 3,
				StoredStatus: session.WorkStatusBlockedLegacy, StatusBasis: "details.review",
			},
			Observation: &session.WorkMonitorObservation{State: "review", TurnID: 2, RequestedAt: str("2026-11-19T01:00:00Z"), ObservedAt: "2026-11-19T01:05:00Z", Owner: "monitor", Evidence: "검토 요청 저장", Next: "사용자 제출"},
			TurnsTotal:  2, Migrated: true,
			LatestTurn: &session.WorkTurn{
				ID: 2, TaskID: "task-moved", Request: str("리뷰 반영도 해 줘"),
				Question:    str("어디까지 반영할까요?"),
				Choices:     []session.WorkChoice{{Label: "전부", RequestText: "코멘트 전부 반영해 줘"}},
				RequestedAt: "2026-11-19T01:00:00Z",
			},
		},
	}
	stub.WorkTurnRows = map[string][]session.WorkTurn{
		"task-moved": {
			{
				ID: 1, TaskID: "task-moved", Request: str("이거 먼저 해 줘"),
				Instruction: str("저장소를 읽고 패치를 만들어라"),
				Response:    str("패치를 만들었습니다"),
				Explanation: str("요청한 변경을 PR 로 올렸어요"),
				Artifacts:   []string{"pull/42"},
				RequestedAt: "2026-11-19T00:30:00Z",
				StartedAt:   str("2026-11-19T00:31:00Z"), EndedAt: str("2026-11-19T00:40:00Z"),
				Origin: "user_request",
			},
			{
				ID: 2, TaskID: "task-moved", Request: str("리뷰 반영도 해 줘"),
				Question:    str("어디까지 반영할까요?"),
				Choices:     []session.WorkChoice{{Label: "전부", RequestText: "코멘트 전부 반영해 줘"}},
				RequestedAt: "2026-11-19T01:00:00Z",
				Origin:      "app_request",
			},
		},
	}
}

func getWorkTasks(t *testing.T, srv *httptest.Server, id, query string) (int, session.WorkTaskPage) {
	t.Helper()
	target := srv.URL + "/api/v1/sessions/" + id + "/work/tasks"
	if query != "" {
		target += "?" + query
	}
	resp, err := http.Get(target)
	if err != nil {
		t.Fatalf("get work tasks: %v", err)
	}
	defer resp.Body.Close()
	var page session.WorkTaskPage
	_ = json.NewDecoder(resp.Body).Decode(&page)
	return resp.StatusCode, page
}

func getWorkTurns(t *testing.T, srv *httptest.Server, id, taskID, query string) (int, session.WorkTurnPage) {
	t.Helper()
	target := srv.URL + "/api/v1/sessions/" + id + "/work/tasks/" + taskID + "/turns"
	if query != "" {
		target += "?" + query
	}
	resp, err := http.Get(target)
	if err != nil {
		t.Fatalf("get work turns: %v", err)
	}
	defer resp.Body.Close()
	var page session.WorkTurnPage
	_ = json.NewDecoder(resp.Body).Decode(&page)
	return resp.StatusCode, page
}

// AC-N9: the agreed model has to survive the whole path out to the app. The
// ledger routes cannot carry a description, a completion criterion or anything
// a turn holds, so this is the test that the app can show the work rather than
// only that work exists.
func TestWorkTasks_CarryTheAgreedModel(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "work", "workloadType": "codex-chat"})

	status, page := getWorkTasks(t, srv, s.ID, "")
	if status != http.StatusOK || len(page.Tasks) != 2 {
		t.Fatalf("work tasks = %d %+v", status, page)
	}
	fresh := page.Tasks[0]
	if fresh.Task.Description == nil || *fresh.Task.Description != "무엇을 why" {
		t.Fatalf("description lost: %+v", fresh.Task)
	}
	if fresh.Task.CompletionCriteria == nil || *fresh.Task.CompletionCriteria != "머지되면 끝" {
		t.Fatalf("completion_criteria lost: %+v", fresh.Task)
	}
	// A task with no turns is the ordinary case and is served, not an error.
	if fresh.TurnsTotal != 0 || fresh.LatestTurn != nil || fresh.Migrated {
		t.Fatalf("a fresh task is not plain: %+v", fresh)
	}
	moved := page.Tasks[1]
	if fresh.Observation != nil || moved.Observation == nil || moved.Observation.RequestedAt == nil || *moved.Observation.RequestedAt != "2026-11-19T01:00:00Z" || moved.Observation.Owner != "monitor" || moved.Observation.Evidence != "검토 요청 저장" || moved.Observation.Next != "사용자 제출" {
		t.Fatal("work API dropped or misattributed the monitor observation", page.Tasks)
	}
	if !moved.Migrated || moved.TurnsTotal != 2 || moved.LatestTurn == nil {
		t.Fatalf("migrated task lost its tail: %+v", moved)
	}
	// A migrated task that never recorded a description says so with null
	// rather than an empty string pretending to be the answer.
	if moved.Task.Description != nil || moved.Task.CompletionCriteria != nil {
		t.Fatalf("a migrated task invented fields: %+v", moved.Task)
	}
	if moved.LatestTurn.Question == nil || len(moved.LatestTurn.Choices) != 1 {
		t.Fatalf("latest turn lost its question: %+v", moved.LatestTurn)
	}
}

// Every field of a turn reaches the app, in the order the turns happened.
func TestWorkTurns_CarryEveryAgreedField(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "turns", "workloadType": "codex-chat"})

	status, page := getWorkTurns(t, srv, s.ID, "task-moved", "")
	if status != http.StatusOK || len(page.Turns) != 2 {
		t.Fatalf("turns = %d %+v", status, page)
	}
	if page.TaskID != "task-moved" || page.TaskVersion != 3 {
		t.Fatalf("page does not say what it was read against: %+v", page)
	}
	one := page.Turns[0]
	for field, got := range map[string]*string{
		"request": one.Request, "instruction": one.Instruction,
		"response": one.Response, "explanation": one.Explanation,
		"started_at": one.StartedAt, "ended_at": one.EndedAt,
	} {
		if got == nil || *got == "" {
			t.Fatalf("turn 1 lost %s: %+v", field, one)
		}
	}
	if len(one.Artifacts) != 1 || one.Artifacts[0] != "pull/42" {
		t.Fatalf("turn 1 lost its artifacts: %+v", one)
	}
	// Where a turn came from reaches the app, so a migrated exchange is not
	// shown as if the session had written it here.
	if one.Origin != "user_request" || page.Turns[1].Origin != "app_request" {
		t.Fatalf("origins lost: %q %q", one.Origin, page.Turns[1].Origin)
	}
	two := page.Turns[1]
	if two.Question == nil || len(two.Choices) != 1 || two.Choices[0].RequestText != "코멘트 전부 반영해 줘" {
		t.Fatalf("turn 2 lost its question or choices: %+v", two)
	}

	// open=true is the parent's queue: the finished turn drops out.
	status, open := getWorkTurns(t, srv, s.ID, "task-moved", "open=true")
	if status != http.StatusOK || len(open.Turns) != 1 || open.Turns[0].ID != 2 {
		t.Fatalf("open turns = %d %+v", status, open)
	}

	// The keyset cursor pages without repeating or skipping a turn.
	status, first := getWorkTurns(t, srv, s.ID, "task-moved", "limit=1")
	if status != http.StatusOK || len(first.Turns) != 1 || first.NextCursor != 1 {
		t.Fatalf("first page = %d %+v", status, first)
	}
	status, second := getWorkTurns(t, srv, s.ID, "task-moved", "limit=1&after_turn_id=1")
	if status != http.StatusOK || len(second.Turns) != 1 || second.Turns[0].ID != 2 {
		t.Fatalf("second page = %d %+v", status, second)
	}
}

// A task with no turns yet answers an empty page; a task the slot does not have
// is not found. An empty page for an unknown id would read as "nothing has
// happened yet" and hide a wrong id.
func TestWorkTurns_EmptyIsNotTheSameAsUnknown(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "empty", "workloadType": "codex-chat"})

	status, page := getWorkTurns(t, srv, s.ID, "task-fresh", "")
	if status != http.StatusOK || len(page.Turns) != 0 {
		t.Fatalf("a task with no turns = %d %+v", status, page)
	}
	if status, _ := getWorkTurns(t, srv, s.ID, "no-such-task", ""); status != http.StatusNotFound {
		t.Fatalf("unknown task = %d, want 404", status)
	}
}

// Scope and shape refusals: a page size out of range is refused rather than
// clamped, a status outside the domain is refused rather than answered with an
// empty page, a workload type that keeps no work records says so, and another
// tenant's session does not exist.
func TestWorkRoutes_RefusalsAndScope(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "refusals", "workloadType": "codex-chat"})

	for _, query := range []string{"limit=0", "limit=101", "limit=-5", "limit=lots"} {
		if status, _ := getWorkTasks(t, srv, s.ID, query); status != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", query, status)
		}
	}
	if status, _ := getWorkTasks(t, srv, s.ID, "status=nonsense"); status != http.StatusBadRequest {
		t.Fatalf("a status outside the domain was accepted")
	}
	if status, _ := getWorkTurns(t, srv, s.ID, "task-moved", "after_turn_id=-1"); status != http.StatusBadRequest {
		t.Fatalf("a negative cursor was accepted")
	}
	if status, _ := getWorkTurns(t, srv, s.ID, "task-moved", "open=maybe"); status != http.StatusBadRequest {
		t.Fatalf("open=maybe was accepted")
	}
	// status filters that are in the domain are answered, and the one status a
	// person's judgement puts a task in carries what the slot holds and what
	// read it that way.
	if status, page := getWorkTasks(t, srv, s.ID, "status=review"); status != http.StatusOK ||
		len(page.Tasks) != 1 || page.Tasks[0].Task.ID != "task-moved" {
		t.Fatalf("status filter = %d %+v", status, page)
	} else if page.Tasks[0].Task.StoredStatus != session.WorkStatusBlockedLegacy ||
		page.Tasks[0].Task.StatusBasis != "details.review" {
		t.Fatalf("the resolution did not reach the reader: %+v", page.Tasks[0].Task)
	}
	// The older word is a filter this API still accepts — a filter somebody
	// saved while it was a status is not answered with a 400 — and the caller's
	// own word is what travels, because a slot on an older image still has it as
	// a status of its own.
	if status, _ := getWorkTasks(t, srv, s.ID, "status="+session.WorkStatusBlockedLegacy); status != http.StatusOK {
		t.Fatalf("the legacy status filter = %d, want 200", status)
	}
	if session.IsWorkStatus(session.WorkStatusBlockedLegacy) {
		t.Fatalf("the folded word is still in the domain: %v", session.WorkStatuses)
	}
	// session_id="none" is how a caller asks for the unassigned ones.
	if status, page := getWorkTasks(t, srv, s.ID, "session_id=worker-1"); status != http.StatusOK ||
		len(page.Tasks) != 1 || page.Tasks[0].Task.ID != "task-fresh" {
		t.Fatalf("session filter = %d %+v", status, page)
	}

	// A session of a type that keeps no work records.
	_, shell := createRaw(t, srv.URL, map[string]any{"name": "shell", "workloadType": "shell"})
	if status, _ := getWorkTasks(t, srv, shell.ID, ""); status != http.StatusNotImplemented {
		t.Fatalf("a shell session = %d, want 501", status)
	}
	if status, _ := getWorkTasks(t, srv, "sess-does-not-exist", ""); status != http.StatusNotFound {
		t.Fatalf("an absent session = %d, want 404", status)
	}

	// Reading the work records is passive: it never became a write.
	if stub.WorkReads == 0 {
		t.Fatal("the stub served no work page")
	}
	if len(stub.ReviewAnswers) != 0 {
		t.Fatalf("reading work stored something: %+v", stub.ReviewAnswers)
	}
}

// before_turn_id reads the same record from the other end, which is what a
// screen that puts the latest exchange on top needs: its first page is the
// newest turns in one call, and paging back from that cursor reaches the oldest
// without repeating or skipping one.
func TestWorkTurns_NewestFirstPagesBackwardsWithoutWalkingTheRecord(t *testing.T) {
	srv, stub := workServer(t)
	workFixture(stub)
	_, s := createRaw(t, srv.URL, map[string]any{"name": "newest", "workloadType": "codex-chat"})

	// No bound at all is "from the newest turn" — the one call a screen makes
	// when it has no cursor yet. The page says it is newest-first, so a reader
	// cannot mistake it for the oldest-first page.
	status, newest := getWorkTurns(t, srv, s.ID, "task-moved", "before_turn_id=")
	if status != http.StatusOK || len(newest.Turns) != 2 {
		t.Fatalf("newest-first page = %d %+v", status, newest)
	}
	if newest.Order != "desc" {
		t.Fatalf("a newest-first page did not say so: %+v", newest)
	}
	if newest.Turns[0].ID != 2 || newest.Turns[1].ID != 1 {
		t.Fatalf("newest-first page is not newest first: %+v", newest.Turns)
	}

	// One at a time: the cursor is the page's *oldest* id and continues
	// backwards, so the pages read 2 then 1 and the last page offers no cursor.
	status, first := getWorkTurns(t, srv, s.ID, "task-moved", "limit=1&before_turn_id=0")
	if status != http.StatusOK || len(first.Turns) != 1 || first.Turns[0].ID != 2 {
		t.Fatalf("first newest-first page = %d %+v", status, first)
	}
	if first.NextCursor != 2 || first.Order != "desc" {
		t.Fatalf("backwards cursor = %+v", first)
	}
	status, second := getWorkTurns(t, srv, s.ID, "task-moved",
		"limit=1&before_turn_id="+strconv.FormatInt(first.NextCursor, 10))
	if status != http.StatusOK || len(second.Turns) != 1 || second.Turns[0].ID != 1 {
		t.Fatalf("second newest-first page = %d %+v", status, second)
	}
	if second.NextCursor != 0 {
		t.Fatalf("the oldest page still offered a cursor: %+v", second)
	}

	// The default is unchanged: without the parameter the page is oldest first
	// and says nothing about order, which is what a parent folding the record
	// walks.
	status, oldest := getWorkTurns(t, srv, s.ID, "task-moved", "")
	if status != http.StatusOK || oldest.Turns[0].ID != 1 || oldest.Order != "" {
		t.Fatalf("the oldest-first default moved: %d %+v", status, oldest)
	}

	// open=true still narrows a newest-first page to the parent's queue.
	status, open := getWorkTurns(t, srv, s.ID, "task-moved", "before_turn_id=&open=true")
	if status != http.StatusOK || len(open.Turns) != 1 || open.Turns[0].ID != 2 {
		t.Fatalf("open newest-first page = %d %+v", status, open)
	}

	// Naming both ends is refused rather than resolved, and a negative bound
	// is refused the way the forward one is.
	for _, query := range []string{
		"after_turn_id=1&before_turn_id=2", "before_turn_id=-1", "before_turn_id=lots",
	} {
		if status, _ := getWorkTurns(t, srv, s.ID, "task-moved", query); status != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", query, status)
		}
	}
}
