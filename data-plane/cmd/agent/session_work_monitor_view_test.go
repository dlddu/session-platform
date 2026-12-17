package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The page a reader outside the session decodes. Declared here rather than
// reused from the server so that a field quietly disappearing from the answer
// is a failing test rather than a shared struct change — the same reason the
// work views' tests declare their own shapes.
type monitorViewPage struct {
	Paired bool `json:"paired"`
	Lane   *struct {
		Observed   bool   `json:"observed"`
		Unobserved string `json:"unobserved"`
		Epoch      string `json:"epoch"`
		Working    bool   `json:"working"`
		Finished   uint64 `json:"finished"`
	} `json:"lane"`
	Activity *struct {
		Scope      string `json:"scope"`
		Observed   bool   `json:"observed"`
		Unobserved string `json:"unobserved"`
		Turns      []struct {
			Ticket string `json:"ticket"`
			State  string `json:"state"`
			Seq    int    `json:"seq"`
			Status string `json:"status"`
		} `json:"turns"`
		Kept      int  `json:"kept"`
		Truncated bool `json:"truncated"`
	} `json:"activity"`
}

func monitorViewOf(t *testing.T, sidecar *httptest.Server) monitorViewPage {
	t.Helper()
	resp, err := http.Get(sidecar.URL + managerWorkDBWorkMonitorPath)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reading where the monitor stands = %d", resp.StatusCode)
	}
	var page monitorViewPage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	return page
}

// A manager running one conversation has no monitor. It says so, rather than
// answering with a lane that reads as a resting monitor.
func TestAManagerWithOneLaneIsNotAMonitorThatIsCaughtUp(t *testing.T) {
	db, err := newManagerWorkDB(t.TempDir(), false, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sidecar := httptest.NewServer(withManagerWorkDBMCP(http.NotFoundHandler(), db))
	t.Cleanup(sidecar.Close)

	view := monitorViewOf(t, sidecar)
	if view.Paired {
		t.Fatal("a single-lane manager was reported as running a monitor lane")
	}
	if view.Lane != nil || view.Activity != nil {
		t.Fatalf("a session with no monitor answered about one: %+v", view)
	}
}

// The distinction this whole view exists to make: a lane that will not answer
// is not a resting lane. Every part of the answer that depends on the lane says
// it was not observed.
func TestALaneThatWillNotAnswerIsUnobservedRatherThanIdle(t *testing.T) {
	_, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) { l.queueRefusal = http.StatusServiceUnavailable })

	view := monitorViewOf(t, sidecar)
	if view.Lane == nil || view.Lane.Observed {
		t.Fatalf("an unreachable lane was reported as observed: %+v", view.Lane)
	}
	if view.Lane.Working {
		t.Fatal("an unreachable lane was reported as working")
	}
	if !strings.Contains(view.Lane.Unobserved, "503") {
		t.Errorf("the reason the lane was not observed = %q, want the refusal in it",
			view.Lane.Unobserved)
	}
	if view.Activity == nil || view.Activity.Observed {
		t.Fatalf("the activity of an unreachable lane was reported as observed: %+v", view.Activity)
	}
	if view.Activity.Unobserved != view.Lane.Unobserved {
		t.Errorf("the activity gave reason %q and the lane %q — one failed read, two stories",
			view.Activity.Unobserved, view.Lane.Unobserved)
	}

}

// A lane running a turn is working, and says how many this run has finished —
// the cheapest evidence that a lane which looks idle has in fact been busy.
func TestALaneRunningATurnIsWorking(t *testing.T) {
	_, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) {
		l.idle = false
		l.finished = 4
	})

	view := monitorViewOf(t, sidecar)
	if view.Lane == nil || !view.Lane.Observed || !view.Lane.Working {
		t.Fatalf("a lane running a turn was not reported as working: %+v", view.Lane)
	}
	if view.Lane.Finished != 4 {
		t.Errorf("the turns this run finished = %d, want 4", view.Lane.Finished)
	}
}

// A notice is one hop that is not recorded, so there is no queue of owed
// notices to show — not even an empty one, which would read as a monitor
// that is caught up on something the slot no longer tracks.
func TestTheMonitorViewCarriesNoQueueOfNotices(t *testing.T) {
	db, sidecar, _ := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	if status, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": "app-req-1", "task_id": "permission", "text": "한 번만 확인해 주세요", "author": "user-1",
	}); status != http.StatusCreated {
		t.Fatalf("storing the answer = %d: %v", status, answer)
	}
	resp, err := http.Get(sidecar.URL + managerWorkDBWorkMonitorPath)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if _, carried := raw["queue"]; carried {
		t.Fatalf("the monitor view carried a queue: %v", raw)
	}
}

// The activity is this run's only and says so. A reader that took it for the
// monitor's history would report a restart as work that vanished.
func TestThisRunsActivitySaysItIsOnlyThisRun(t *testing.T) {
	_, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) {
		l.turns = []map[string]any{
			{"ticket": "run1-1", "state": turnTicketDone, "seq": 3, "status": "ok"},
		}
		l.turnsKept = 1
		l.turnsTrunc = true
	})

	view := monitorViewOf(t, sidecar)
	if view.Activity == nil {
		t.Fatal("the answer carried no activity")
	}
	if view.Activity.Scope != monitorActivityScope {
		t.Errorf("the activity's scope = %q, want %q — a list without it reads as the monitor's history",
			view.Activity.Scope, monitorActivityScope)
	}
	if !view.Activity.Observed {
		t.Fatalf("the lane listed what it did and the answer says otherwise: %+v", view.Activity)
	}
	if len(view.Activity.Turns) != 1 || view.Activity.Turns[0].Status != "ok" {
		t.Fatalf("the activity = %+v, want the one finished turn", view.Activity.Turns)
	}
	if view.Activity.Turns[0].Seq != 3 {
		t.Errorf("the listed turn's number = %d, want 3", view.Activity.Turns[0].Seq)
	}
	if view.Activity.Kept != 1 || !view.Activity.Truncated {
		t.Errorf("the activity held %d and said truncated=%v, want 1 and true",
			view.Activity.Kept, view.Activity.Truncated)
	}
}

// The lane's two reads are two questions. One failing does not take the other
// with it: a lane that will not list what it did still says whether it is
// working.
func TestALaneThatWillNotListWhatItDidStillSaysWhetherItIsWorking(t *testing.T) {
	_, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) { l.turnsRefusal = http.StatusInternalServerError })

	view := monitorViewOf(t, sidecar)
	if view.Lane == nil || !view.Lane.Observed {
		t.Fatalf("the lane answered about itself and the view says otherwise: %+v", view.Lane)
	}
	if view.Activity == nil || view.Activity.Observed {
		t.Fatalf("an unread activity was reported as observed: %+v", view.Activity)
	}
	if view.Activity.Unobserved == "" {
		t.Error("the activity gave no reason it could not be listed")
	}
	if len(view.Activity.Turns) != 0 {
		t.Errorf("an unread activity carried %d turns, want none", len(view.Activity.Turns))
	}
}

// The lane's half of the activity (turn_ticket.go). It is tested here rather
// than beside the receipts because the page exists for this view: newest first,
// carrying the run it belongs to, and saying when it shows fewer than it holds.
func TestThisRunsRecentPromptsAreNewestFirstAndNameTheirRun(t *testing.T) {
	book := newTurnTicketBook()
	issued := make([]uint64, 0, 3)
	for minute := 0; minute < 3; minute++ {
		issued = append(issued, book.issue(fmt.Sprintf("2026-12-03T00:0%d:00Z", minute)))
	}
	book.begin(issued[0], 11, 0, "2026-12-03T00:10:00Z")

	page := book.recent(10)
	if page.Epoch != agentEpoch {
		t.Errorf("the page's run = %q, want this process's %q", page.Epoch, agentEpoch)
	}
	if page.Kept != 3 || page.Truncated {
		t.Errorf("the page held %d and said truncated=%v, want 3 and false",
			page.Kept, page.Truncated)
	}
	if len(page.Turns) != 3 {
		t.Fatalf("the page carried %d turns, want 3", len(page.Turns))
	}
	if page.Turns[0].Ticket != formatTurnTicket(issued[2]) {
		t.Errorf("the first turn carried = %q, want the newest %q",
			page.Turns[0].Ticket, formatTurnTicket(issued[2]))
	}
	// A turn that has not ended carries no end status, rather than a zero one
	// that would read as a turn which ended well.
	if page.Turns[0].Status != "" {
		t.Errorf("a turn still queued carried the end status %q, want none", page.Turns[0].Status)
	}
	if started := page.Turns[2]; started.State != turnTicketRunning || started.Seq != 11 {
		t.Errorf("the turn that started = %q seq %d, want %q seq 11",
			started.State, started.Seq, turnTicketRunning)
	}
	if windowed := book.recent(2); !windowed.Truncated ||
		len(windowed.Turns) != 2 || windowed.Kept != 3 {
		t.Errorf("a two-row window = %+v, want 2 of the 3 it holds and truncated", windowed)
	}
}

// The view starts nothing, sends nothing and is only for this pod. It is a
// person's screen reading a lane, and a screen that could queue a prompt would
// be a second way to do a thing that must happen once.
func TestTheMonitorViewStartsNothingAndIsOnlyForThisPod(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	before := len(lane.took())

	monitorViewOf(t, sidecar)
	monitorViewOf(t, sidecar)
	if sent := len(lane.took()); sent != before {
		t.Errorf("reading where the monitor stands queued %d prompts, want none", sent-before)
	}

	handler := withManagerWorkDBMCP(http.NotFoundHandler(), db)
	fromOutside := httptest.NewRequest(http.MethodGet, managerWorkDBWorkMonitorPath, nil)
	fromOutside.RemoteAddr = "10.4.5.6:51000"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, fromOutside)
	if rec.Code != http.StatusForbidden {
		t.Errorf("a read from outside the pod = %d, want %d", rec.Code, http.StatusForbidden)
	}

	written := httptest.NewRequest(http.MethodPost, managerWorkDBWorkMonitorPath, nil)
	written.RemoteAddr = "127.0.0.1:51000"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, written)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("writing to the view = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
