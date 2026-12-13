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
	Queue *struct {
		Durable   bool `json:"durable"`
		Notices []struct {
			TurnID     int64  `json:"turn_id"`
			TaskID     string `json:"task_id"`
			SourceID   string `json:"source_id"`
			State      string `json:"state"`
			Outcome    string `json:"outcome"`
			Seq        int    `json:"seq"`
			Attempts   int64  `json:"attempts"`
			RecordedAt string `json:"recorded_at"`
		} `json:"notices"`
		Waiting   int  `json:"waiting"`
		InFlight  int  `json:"in_flight"`
		Lost      int  `json:"lost"`
		Total     int  `json:"total"`
		Truncated bool `json:"truncated"`
	} `json:"queue"`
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

// monitorOneHandover is one person's request on one task that was waiting for
// them, which is the only way a handover row comes to exist. It walks the real
// path so that the row these tests read is the row the product writes.
func monitorOneHandover(
	t *testing.T, db *managerWorkDB, sidecar *httptest.Server, taskID, requestID string,
) int64 {
	t.Helper()
	noticeTestTask(t, db, taskID, "review")
	status, answer := storeReviewAnswerOverHTTP(t, sidecar, map[string]any{
		"id": requestID, "task_id": taskID, "text": "한 번만 확인해 주세요", "author": "user-1",
	})
	if status != http.StatusCreated {
		t.Fatalf("storing the request on %s = %d: %v", taskID, status, answer)
	}
	return noticeStoredTurnID(t, answer)
}

// monitorOneQueueRow writes one handover row directly.
//
// Only the two bound tests use it. Their claim is about the shape of the answer
// when there are more rows than one read carries, and reaching that many rows
// through real requests would need that many tasks walked through their events
// — which would make them tests of the receipt path instead of the bound.
func monitorOneQueueRow(t *testing.T, db *managerWorkDB, turnID int64, state, ticket string) {
	t.Helper()
	workExec(t, db,
		`INSERT INTO sp_work_review_answer_notice
		   (turn_id,task_id,source_id,state,attempts,ticket,recorded_at,claimed_at)
		 VALUES (?,?,?,?,?,?,?,?)`,
		turnID, "permission", fmt.Sprintf("app-req-%d", turnID), state, 1, ticket,
		"2026-12-03T00:00:00Z", "")
}

func monitorOnlyHandover(t *testing.T, view monitorViewPage) struct {
	TurnID     int64  `json:"turn_id"`
	TaskID     string `json:"task_id"`
	SourceID   string `json:"source_id"`
	State      string `json:"state"`
	Outcome    string `json:"outcome"`
	Seq        int    `json:"seq"`
	Attempts   int64  `json:"attempts"`
	RecordedAt string `json:"recorded_at"`
} {
	t.Helper()
	if view.Queue == nil {
		t.Fatal("the answer carried no queue")
	}
	if len(view.Queue.Notices) != 1 {
		t.Fatalf("the queue carried %d notices, want exactly 1: %+v",
			len(view.Queue.Notices), view.Queue.Notices)
	}
	return view.Queue.Notices[0]
}

// A manager running one conversation has no monitor to be behind. It says so,
// rather than answering with an empty queue — which would read as a monitor
// that is caught up, and there is no monitor at all.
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
	if view.Lane != nil || view.Queue != nil || view.Activity != nil {
		t.Fatalf("a session with no monitor answered about one: %+v", view)
	}
}

// The distinction this whole view exists to make: a lane that will not answer
// is not a resting lane. Every part of the answer that depends on the lane says
// it was not observed, and the one row the slot holds is reported as an absent
// observation rather than as waiting or as lost.
func TestALaneThatWillNotAnswerIsUnobservedRatherThanIdle(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	turnID := monitorOneHandover(t, db, sidecar, "permission", "app-req-1")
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

	row := monitorOnlyHandover(t, view)
	if row.Outcome != monitorOutcomeUnobserved {
		t.Errorf("a row whose lane could not be asked = %q, want %q",
			row.Outcome, monitorOutcomeUnobserved)
	}
	if view.Queue.Waiting != 0 || view.Queue.Lost != 0 || view.Queue.InFlight != 0 {
		t.Errorf("an unobserved row was counted (waiting %d, lost %d, in flight %d), want none",
			view.Queue.Waiting, view.Queue.Lost, view.Queue.InFlight)
	}
	// The row itself is still the slot's, and still owed. The lane being
	// unreachable changed what is known about it, not what is recorded.
	if row.TurnID != turnID || row.State != workNoticeRowDelivered {
		t.Errorf("the recorded row = turn %d %q, want turn %d %q",
			row.TurnID, row.State, turnID, workNoticeRowDelivered)
	}
	if !view.Queue.Durable {
		t.Error("the queue did not say it survives a restart")
	}
}

// A prompt the lane took in a previous run went with that conversation. It is
// reported lost rather than in flight — and it is decided from the receipt and
// the run the lane just named, without asking the lane, which is why the lane
// here insists it is running that very receipt.
func TestAPromptThatWentWithAPreviousRunIsLostRatherThanInFlight(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	monitorOneHandover(t, db, sidecar, "permission", "app-req-1")
	lane.set(func(l *stubLane) {
		l.epoch = "run2"
		l.ticketState = turnTicketRunning
	})

	view := monitorViewOf(t, sidecar)
	row := monitorOnlyHandover(t, view)
	if row.Outcome != monitorOutcomeLost {
		t.Errorf("a prompt from a gone run = %q, want %q", row.Outcome, monitorOutcomeLost)
	}
	if view.Queue.Lost != 1 || view.Queue.InFlight != 0 {
		t.Errorf("counts = lost %d, in flight %d; want lost 1 and in flight 0",
			view.Queue.Lost, view.Queue.InFlight)
	}
	if view.Lane == nil || view.Lane.Epoch != "run2" {
		t.Errorf("the run the answer is about = %q, want run2", view.Lane.Epoch)
	}
}

// Nothing has taken it, so the lane has not got it. The database alone answers
// that, and the row is waiting rather than in flight.
func TestARowNobodyHasTakenIsWaitingRatherThanInFlight(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) { l.refusal = http.StatusServiceUnavailable })
	monitorOneHandover(t, db, sidecar, "permission", "app-req-1")
	lane.set(func(l *stubLane) { l.refusal = 0 })

	view := monitorViewOf(t, sidecar)
	row := monitorOnlyHandover(t, view)
	if row.State != workNoticeRowPending {
		t.Fatalf("the recorded row = %q, want %q", row.State, workNoticeRowPending)
	}
	if row.Outcome != monitorOutcomeWaiting {
		t.Errorf("a row nothing has taken = %q, want %q", row.Outcome, monitorOutcomeWaiting)
	}
	if view.Queue.Waiting != 1 || view.Queue.InFlight != 0 || view.Queue.Lost != 0 {
		t.Errorf("counts = waiting %d, in flight %d, lost %d; want waiting 1 and the rest 0",
			view.Queue.Waiting, view.Queue.InFlight, view.Queue.Lost)
	}
	if row.SourceID != "app-req-1" {
		t.Errorf("the row names request %q, want the one the person sent", row.SourceID)
	}
}

// A prompt the lane is running reports the lane's own word for it and the turn
// it became, so a reader of this and a reader of the lane's scrollback are
// talking about the same turn.
func TestAPromptTheLaneIsRunningCarriesTheTurnItBecame(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	lane.set(func(l *stubLane) {
		l.ticketState = turnTicketRunning
		l.ticketSeq = 7
		l.idle = false
		l.finished = 4
	})
	monitorOneHandover(t, db, sidecar, "permission", "app-req-1")

	view := monitorViewOf(t, sidecar)
	row := monitorOnlyHandover(t, view)
	if row.Outcome != turnTicketRunning {
		t.Errorf("a running prompt = %q, want the lane's own %q", row.Outcome, turnTicketRunning)
	}
	if row.Seq != 7 {
		t.Errorf("the turn it became = %d, want 7", row.Seq)
	}
	if view.Queue.InFlight != 1 || view.Queue.Waiting != 0 {
		t.Errorf("counts = in flight %d, waiting %d; want in flight 1 and waiting 0",
			view.Queue.InFlight, view.Queue.Waiting)
	}
	if view.Lane == nil || !view.Lane.Working {
		t.Error("a lane running a turn was not reported as working")
	}
	if view.Lane.Finished != 4 {
		t.Errorf("the turns this run finished = %d, want 4", view.Lane.Finished)
	}
}

// What survives a restart and what does not travel in separate fields, each
// saying which it is. A reader that mixed them would report a restart as work
// that vanished.
func TestWhatTheLaneRemembersTravelsApartFromWhatTheSlotHolds(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	monitorOneHandover(t, db, sidecar, "permission", "app-req-1")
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
	// The durable half is unaffected by any of that.
	if view.Queue == nil || !view.Queue.Durable || view.Queue.Total != 1 {
		t.Errorf("the queue = %+v, want the one durable row", view.Queue)
	}
}

// The lane's two reads are two questions. One failing does not take the other
// with it: a lane that will not list what it did still says whether it is
// working, and the rows it took are still resolved.
func TestALaneThatWillNotListWhatItDidStillSaysWhetherItIsWorking(t *testing.T) {
	db, sidecar, lane := newNoticeTestSlot(t)
	monitorOneHandover(t, db, sidecar, "permission", "app-req-1")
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
	if row := monitorOnlyHandover(t, view); row.Outcome != turnTicketQueued {
		t.Errorf("the row the lane took = %q, want the lane's own %q", row.Outcome, turnTicketQueued)
	}
}

// A queue shown as a window says so. A bounded page that reads as the whole is
// the one way a bound becomes a wrong answer.
func TestAQueueShownAsAWindowSaysSo(t *testing.T) {
	db, sidecar, _ := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	for turnID := 1; turnID <= monitorQueueReported+3; turnID++ {
		monitorOneQueueRow(t, db, int64(turnID), workNoticeRowPending, "")
	}

	view := monitorViewOf(t, sidecar)
	if view.Queue == nil {
		t.Fatal("the answer carried no queue")
	}
	if !view.Queue.Truncated {
		t.Error("a queue with more rows than one answer carries did not say so")
	}
	if view.Queue.Total != monitorQueueReported {
		t.Errorf("the page carried %d rows, want the bound %d",
			view.Queue.Total, monitorQueueReported)
	}
	if view.Queue.Waiting != monitorQueueReported {
		t.Errorf("the page counted %d waiting, want all %d of the rows it carries",
			view.Queue.Waiting, monitorQueueReported)
	}
	// Oldest turn first, which is the order they are owed in.
	if view.Queue.Notices[0].TurnID != 1 {
		t.Errorf("the first row carried = turn %d, want the oldest", view.Queue.Notices[0].TurnID)
	}
}

// Rows past the per-read hop bound keep the state the database holds and say
// the lane was not asked about them, rather than being guessed either way.
func TestTheLaneIsNotAskedAboutMoreRowsThanOneReadAllows(t *testing.T) {
	db, sidecar, _ := newNoticeTestSlot(t)
	noticeTestTask(t, db, "permission", "review")
	const extra = 2
	for turnID := 1; turnID <= monitorTicketResolveMax+extra; turnID++ {
		monitorOneQueueRow(t, db, int64(turnID), workNoticeRowDelivered, fmt.Sprintf("run1-%d", turnID))
	}

	view := monitorViewOf(t, sidecar)
	asked, unobserved := 0, 0
	for _, row := range view.Queue.Notices {
		switch row.Outcome {
		case turnTicketQueued:
			asked++
		case monitorOutcomeUnobserved:
			unobserved++
		default:
			t.Errorf("turn %d = %q, want either the lane's answer or %q",
				row.TurnID, row.Outcome, monitorOutcomeUnobserved)
		}
	}
	if asked != monitorTicketResolveMax {
		t.Errorf("the lane was asked about %d rows, want the bound %d",
			asked, monitorTicketResolveMax)
	}
	if unobserved != extra {
		t.Errorf("%d rows past the bound were reported unobserved, want %d", unobserved, extra)
	}
	if view.Queue.InFlight != monitorTicketResolveMax {
		t.Errorf("in flight = %d, want only the %d rows that were actually asked about",
			view.Queue.InFlight, monitorTicketResolveMax)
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
