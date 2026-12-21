package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The relay reaches the sidecar through a capability interface, which is a
// silent coupling: the check is a type assertion, so a workload that stops
// satisfying it does not fail to compile — every work read just answers 501.
// That is indistinguishable from the honest 501 a workload with no session
// database gives, so nothing downstream can tell the two apart. These tests
// pin both answers to the one input that decides between them.

// codexWorkReporter is the compile-time half: the concrete workload the relay
// is asked about has to be the interface the relay looks for.
var _ workReporter = codexCLI{}

// relayTestWorkload builds the agent the control plane talks to, with a codex
// workload whose manager work DB sidecar is at dbURL ("" = a slot that keeps none).
func relayTestWorkload(t *testing.T, dbURL string) *httptest.Server {
	t.Helper()
	cli := newCodexTestCLI(t, codexSidecar{}, nil)
	cli.managerWorkDBURL = dbURL
	_, srv := newCodexTestServer(t, newFakeClaudeRunner(), platformDefaultModel, false,
		filepath.Join(t.TempDir(), "state"), cli)
	return srv
}

// AC-N9/AC-N10 read path: a slot that keeps work records must serve them. The
// regression this pins is the capability gap — codexCLI carried the sidecar URL
// in a field but exposed no managerWorkDBMCPURL method, so the relay's assertion
// failed and both work reads and the request write answered 501 on every slot.
func TestWorkRelayServesASlotThatKeepsRecords(t *testing.T) {
	var got []string
	sidecar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case managerWorkDBWorkTasksPath:
			_, _ = w.Write([]byte(`{"tasks":[],"next_cursor":"c1"}`))
		case managerWorkDBWorkTurnsPath:
			_, _ = w.Write([]byte(`{"task_id":"t-1","turns":[]}`))
		case managerWorkDBReviewAnswersPath:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"turn":{"id":7}}`))
		default:
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	t.Cleanup(sidecar.Close)
	srv := relayTestWorkload(t, sidecar.URL+managerWorkDBMCPPath)

	resp, err := http.Get(srv.URL + agentWorkTasksPath + "?limit=10&after_id=a-1")
	if err != nil {
		t.Fatalf("work tasks: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("work tasks = %d, want the sidecar's page", resp.StatusCode)
	}
	var page struct {
		NextCursor string `json:"next_cursor"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		t.Fatalf("decode tasks page: %v", err)
	}
	if page.NextCursor != "c1" {
		t.Fatalf("next_cursor = %q, want the sidecar's own answer", page.NextCursor)
	}

	turns, err := http.Get(srv.URL + agentWorkTurnsPath + "?task_id=t-1")
	if err != nil {
		t.Fatalf("work turns: %v", err)
	}
	defer turns.Body.Close()
	if turns.StatusCode != http.StatusOK {
		t.Fatalf("work turns = %d, want the sidecar's page", turns.StatusCode)
	}

	made, err := http.Post(srv.URL+agentReviewAnswersPath, "application/json",
		strings.NewReader(`{"task_id":"t-1","request":"이거 해 줘"}`))
	if err != nil {
		t.Fatalf("work request: %v", err)
	}
	defer made.Body.Close()
	if made.StatusCode != http.StatusCreated {
		t.Fatalf("work request = %d, want the sidecar's 201", made.StatusCode)
	}

	// The relay forwards the caller's page arguments rather than inventing its
	// own, and reaches the work paths beside the MCP path it was given.
	want := []string{
		managerWorkDBWorkTasksPath + "?after_id=a-1&limit=10",
		managerWorkDBWorkTurnsPath + "?task_id=t-1",
		managerWorkDBReviewAnswersPath + "?",
	}
	if len(got) != len(want) {
		t.Fatalf("sidecar saw %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sidecar call %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// AC-N9 newest-first, through the relay the control plane actually calls: the
// sidecar's view already paged from the newest end, but the relay forwarded
// only an allowlist that lacked before_turn_id, so every newest-first read came
// back oldest first with no order and the reader refused it as a slot that
// "cannot read newest first yet". The parameter is forwarded by presence —
// before_turn_id= (empty) and before_turn_id=0 both mean "from the newest" —
// and the default oldest-first page is left as it was.
func TestWorkRelayForwardsNewestFirstToTheSidecar(t *testing.T) {
	s, _ := newTestManagerWorkDB(t)
	sidecar := httptest.NewServer(workViewHandler(t, s))
	t.Cleanup(sidecar.Close)
	newWorkTask(t, s, "task-relay", "e1", map[string]any{"title": "중계"})
	ids := make([]int64, 0, 3)
	for i := 1; i <= 3; i++ {
		turn := mustWork(t, s, "turn_append", map[string]any{
			"task_id": "task-relay", "request_id": "r" + strconv.Itoa(i), "expected_version": 1,
			"turn": map[string]any{"request": "요청 " + strconv.Itoa(i)},
		})["turn"].(map[string]any)
		ids = append(ids, int64(turn["id"].(float64)))
	}
	srv := relayTestWorkload(t, sidecar.URL+managerWorkDBMCPPath)

	read := func(query string) workTurnsPage {
		t.Helper()
		resp, err := http.Get(srv.URL + agentWorkTurnsPath + "?" + query)
		if err != nil {
			t.Fatalf("work turns %q: %v", query, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("work turns %q = %d, want the sidecar's page", query, resp.StatusCode)
		}
		var page workTurnsPage
		if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
			t.Fatalf("decode %q: %v", query, err)
		}
		return page
	}

	for _, query := range []string{
		"task_id=task-relay&before_turn_id=",
		"task_id=task-relay&before_turn_id=0&limit=20",
	} {
		page := read(query)
		if page.Order != "desc" {
			t.Fatalf("%q came back without its order: %+v", query, page)
		}
		if len(page.Turns) != 3 || page.Turns[0].ID != ids[2] {
			t.Fatalf("%q did not start at the newest turn: %+v", query, page.Turns)
		}
	}

	// A bound pages back from it, newest first.
	bounded := read("task_id=task-relay&before_turn_id=" + strconv.FormatInt(ids[2], 10))
	if bounded.Order != "desc" || len(bounded.Turns) != 2 || bounded.Turns[0].ID != ids[1] {
		t.Fatalf("a bounded newest-first page = %+v", bounded)
	}

	// Without the parameter the original oldest-first page is untouched.
	asc := read("task_id=task-relay")
	if asc.Order != "" || len(asc.Turns) != 3 || asc.Turns[0].ID != ids[0] {
		t.Fatalf("the oldest-first default moved: %+v", asc)
	}
}

// AC-N11: a parent lane registers the database at a lane address, and the
// relay still has to reach the slot's work paths rather than paths under it.
func TestWorkRelayFromALaneAddressReachesTheSlotPaths(t *testing.T) {
	var got []string
	sidecar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case managerWorkDBWorkTasksPath:
			_, _ = w.Write([]byte(`{"tasks":[]}`))
		case managerWorkDBWorkTurnsPath:
			_, _ = w.Write([]byte(`{"task_id":"t-1","turns":[]}`))
		case managerWorkDBReviewAnswersPath:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"turn":{"id":7}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(sidecar.Close)
	laneURL, err := managerWorkDBLaneMCPURL(sidecar.URL+managerWorkDBMCPPath, laneParent, "inc-1")
	if err != nil {
		t.Fatalf("lane url: %v", err)
	}
	srv := relayTestWorkload(t, laneURL)

	for _, path := range []string{agentWorkTasksPath, agentWorkTurnsPath + "?task_id=t-1"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s = %d, want the sidecar's page", path, resp.StatusCode)
		}
	}
	made, err := http.Post(srv.URL+agentReviewAnswersPath, "application/json",
		strings.NewReader(`{"task_id":"t-1","request":"이거 해 줘"}`))
	if err != nil {
		t.Fatalf("work request: %v", err)
	}
	made.Body.Close()
	if made.StatusCode != http.StatusCreated {
		t.Fatalf("work request = %d, want the sidecar's 201", made.StatusCode)
	}
	want := []string{managerWorkDBWorkTasksPath, managerWorkDBWorkTurnsPath, managerWorkDBReviewAnswersPath}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("sidecar saw %v, want %v", got, want)
	}
}

// The other side of the same decision: a slot whose type keeps no session
// database says so with 501 rather than an empty page, which would claim the
// session has no work.
func TestWorkRelayRefusesASlotThatKeepsNoRecords(t *testing.T) {
	srv := relayTestWorkload(t, "")

	for _, path := range []string{agentWorkTasksPath, agentWorkTurnsPath} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotImplemented {
			t.Fatalf("GET %s = %d, want 501", path, resp.StatusCode)
		}
	}
	resp, err := http.Post(srv.URL+agentReviewAnswersPath, "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST %s: %v", agentReviewAnswersPath, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("POST %s = %d, want 501", agentReviewAnswersPath, resp.StatusCode)
	}
}
