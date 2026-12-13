package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// What one turn of a lane published, and — the point of every test here — what
// it did not. The projector sees the model's reasoning, every tool's arguments
// and results and every failure message; a reader outside the session sees the
// assistant's sentences and the tool names, and that boundary is what these
// tests hold.

// projectWithSink runs a codex stream through the projector with a sink on it,
// and answers both the transcript and the published list — so a test can show
// that the two carry different things from the same stream.
func projectWithSink(t *testing.T, stream string) (string, []turnPublicEvent, int) {
	t.Helper()
	book := newTurnTicketBook()
	n := book.issue("2026-12-04T00:00:00Z")
	book.markPublishing(n)
	var out bytes.Buffer
	p := newCodexStreamProjector(&out)
	p.public = book.eventSink(n)
	p.now = func() string { return "2026-12-04T00:00:01Z" }
	if _, err := p.Write([]byte(stream)); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	events, dropped, collected := book.publicEvents(n)
	if !collected {
		t.Fatal("a turn of this run was reported as not collected")
	}
	return out.String(), events, dropped
}

// The same stream the projection test uses, so the two are talking about one
// set of items: reasoning, a tool with arguments and a result, a tool that
// failed with a message, a web search, a todo list.
const publicEventStream = `{"type":"item.completed","item":{"id":"r","type":"reasoning","text":"secret thoughts"}}
{"type":"item.completed","item":{"id":"m","type":"agent_message","text":"테스트를 돌리고 있어요"}}
{"type":"item.started","item":{"id":"c","type":"mcp_tool_call","server":"k3s","tool":"pod_list","arguments":{"ns":"prod-secrets"},"status":"in_progress"}}
{"type":"item.completed","item":{"id":"c","type":"mcp_tool_call","server":"k3s","tool":"pod_list","result":{"content":[{"type":"text","text":"TOOL OUTPUT ROWS"}]},"status":"completed"}}
{"type":"item.started","item":{"id":"d","type":"mcp_tool_call","server":"skills","tool":"read_skill","status":"in_progress"}}
{"type":"item.completed","item":{"id":"d","type":"mcp_tool_call","server":"skills","tool":"read_skill","error":{"message":"no skill named prod-secrets/x"},"status":"failed"}}
{"type":"item.completed","item":{"id":"w","type":"web_search","query":"어떻게 고치지"}}
{"type":"item.completed","item":{"id":"l","type":"todo_list","items":[{"text":"do","completed":false}]}}
{"type":"item.completed","item":{"id":"m2","type":"agent_message","text":"고쳤어요","phase":"final_answer"}}
`

// The whole publication policy in one test: the assistant's sentences and the
// tool display names with their status, in the order they happened — and none
// of the five things the same stream also carried.
func TestAPublishedTurnCarriesTheWordsAndTheToolNamesAndNothingElse(t *testing.T) {
	transcript, events, dropped := projectWithSink(t, publicEventStream)
	if dropped != 0 {
		t.Errorf("a short turn dropped %d events", dropped)
	}

	got := make([]string, 0, len(events))
	for _, event := range events {
		switch event.Kind {
		case turnPublicEventMessage:
			got = append(got, "message:"+event.Text)
		case turnPublicEventTool:
			got = append(got, "tool:"+event.Tool+":"+event.Status)
		default:
			t.Errorf("a published event of an unknown kind %q", event.Kind)
		}
	}
	want := []string{
		"message:테스트를 돌리고 있어요",
		"tool:k3s.pod_list:started",
		"tool:skills.read_skill:started",
		"tool:skills.read_skill:failed",
		"message:고쳤어요",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("published =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// The five things the projector saw and the published list must not carry.
	// Each is checked against the encoded answer, which is what actually leaves
	// the pod — a field added later that happened to carry one of these would
	// fail here rather than ship.
	encoded, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	for what, needle := range map[string]string{
		"the model's reasoning": "secret thoughts",
		"a tool's arguments":    "prod-secrets",
		"a tool's result":       "TOOL OUTPUT ROWS",
		"a failure's message":   "no skill named",
		"a web search's query":  "어떻게 고치지",
	} {
		if bytes.Contains(encoded, []byte(needle)) {
			t.Errorf("the published list carries %s: %s", what, encoded)
		}
	}
	// The conversation is unchanged — it still shows its owner the failure
	// message. What narrowed is the published list, not what the lane records.
	if !strings.Contains(transcript, "no skill named prod-secrets/x") {
		t.Errorf("the lane's own conversation lost the failure message:\n%s", transcript)
	}
	// Every event carries when it happened, so a reader can order a list it
	// received in two pieces.
	for _, event := range events {
		if event.At == "" {
			t.Errorf("a published event carries no time: %+v", event)
		}
	}
}

// A turn nobody recorded is not a quiet turn. Three ways to get there, and all
// three answer "not collected" rather than an empty list.
func TestATurnNobodyRecordedIsNotAQuietTurn(t *testing.T) {
	book := newTurnTicketBook()

	// A turn of a lane that publishes nothing — a claude-code lane, or any turn
	// from before this code existed.
	silent := book.issue("2026-12-04T00:00:00Z")
	if events, _, collected := book.publicEvents(silent); collected || events != nil {
		t.Errorf("a lane that publishes nothing = %v, collected=%v", events, collected)
	}

	// A receipt this book never issued.
	if _, _, collected := book.publicEvents(silent + 404); collected {
		t.Error("a receipt the book does not have was reported as collected")
	}

	// A turn this run did record, with nothing to show.
	quiet := book.issue("2026-12-04T00:00:02Z")
	book.markPublishing(quiet)
	events, dropped, collected := book.publicEvents(quiet)
	if !collected || len(events) != 0 || dropped != 0 {
		t.Errorf("a recorded turn with nothing to show = %v, %d, %v", events, dropped, collected)
	}
}

// One turn's events are that turn's. The sink is bound to a receipt rather than
// to "whatever is running", so two turns cannot pour into one list.
func TestTwoTurnsPublishedEventsNeverMix(t *testing.T) {
	book := newTurnTicketBook()
	first := book.issue("2026-12-04T00:00:00Z")
	second := book.issue("2026-12-04T00:00:01Z")
	book.markPublishing(first)
	book.markPublishing(second)
	book.eventSink(first).publishMessage("첫 회차", "t1")
	book.eventSink(second).publishToolStarted("k3s.pod_list", "t2")
	book.eventSink(first).publishMessage("첫 회차 둘째 줄", "t3")

	one, _, _ := book.publicEvents(first)
	two, _, _ := book.publicEvents(second)
	if len(one) != 2 || one[0].Text != "첫 회차" || one[1].Text != "첫 회차 둘째 줄" {
		t.Errorf("the first turn's list = %+v", one)
	}
	if len(two) != 1 || two[0].Tool != "k3s.pod_list" {
		t.Errorf("the second turn's list = %+v", two)
	}
}

// Both bounds are said out loud. A list that showed 50 of 90 rows without
// saying so would read as everything the turn did.
func TestThePublishedBoundsAreSaidRatherThanHidden(t *testing.T) {
	book := newTurnTicketBook()
	n := book.issue("2026-12-04T00:00:00Z")
	book.markPublishing(n)
	sink := book.eventSink(n)
	const extra = 7
	for i := 0; i < turnPublicEventsKept+extra; i++ {
		sink.publishMessage(fmt.Sprintf("줄 %d", i), "t")
	}
	events, dropped, _ := book.publicEvents(n)
	if len(events) != turnPublicEventsKept {
		t.Errorf("the list carried %d rows, want the bound %d", len(events), turnPublicEventsKept)
	}
	if dropped != extra {
		t.Errorf("%d rows were said to be left out, want %d", dropped, extra)
	}

	// A long message is cut and says so. The conversation keeps it whole.
	long := book.issue("2026-12-04T00:00:01Z")
	book.markPublishing(long)
	book.eventSink(long).publishMessage(strings.Repeat("가", turnPublicEventTextMax+10), "t")
	cut, _, _ := book.publicEvents(long)
	if len(cut) != 1 || !cut[0].Truncated || !strings.HasSuffix(cut[0].Text, turnPublicEventTail) {
		t.Fatalf("a long message = %+v, want it cut and said so", cut)
	}
}

// A call the projector could not name is not published as an unnamed tool, and
// an empty message is not published as a blank line: a row a reader cannot act
// on invites them to guess what it was.
func TestNothingIsPublishedForAnEventWithNothingToSay(t *testing.T) {
	book := newTurnTicketBook()
	n := book.issue("2026-12-04T00:00:00Z")
	book.markPublishing(n)
	sink := book.eventSink(n)
	sink.publishMessage("   ", "t")
	sink.publishToolStarted("", "t")
	sink.publishToolStarted(".", "t")
	if events, _, _ := book.publicEvents(n); len(events) != 0 {
		t.Fatalf("published %+v for events with nothing to say", events)
	}
}

// The read a person's screen makes carries the list; the sidecar's own hop does
// not, and a receipt from another run carries nothing. And the read is a read —
// it queues the lane nothing and starts no turn.
func TestOnlyTheNamedReceiptsReadCarriesThePublishedList(t *testing.T) {
	runner := newFakeClaudeRunner()
	runner.release = make(chan struct{})
	t.Cleanup(func() { close(runner.release) })
	c, srv := newClaudeTestServer(t, runner, platformDefaultModel, false, nil)
	ticket, err := c.enqueue("한 번 봐 주세요", false)
	if err != nil {
		t.Fatal(err)
	}
	n, _, err := parseTurnTicket(ticket)
	if err != nil {
		t.Fatal(err)
	}
	c.tickets.markPublishing(n)
	c.tickets.eventSink(n).publishMessage("테스트를 돌리고 있어요", "2026-12-04T00:00:01Z")
	c.tickets.eventSink(n).publishToolStarted("k3s.pod_list", "2026-12-04T00:00:02Z")
	// What a read must not do is give the lane work. The queue itself drains as
	// the turn starts, so the invariant is the receipts: a read issues none.
	c.tickets.mu.Lock()
	issuedBefore := c.tickets.next
	c.tickets.mu.Unlock()

	// The named-receipt read.
	page := readTurnPage(t, srv.URL, "/read?ticket="+ticket)
	if !page.Turn.EventsCollected {
		t.Fatalf("the read did not carry this turn's list: %+v", page.Turn)
	}
	if len(page.Turn.Events) != 2 || page.Turn.Events[0].Text != "테스트를 돌리고 있어요" ||
		page.Turn.Events[1].Tool != "k3s.pod_list" {
		t.Fatalf("the read's list = %+v", page.Turn.Events)
	}

	// A receipt from another run: gone with that conversation, and not
	// collected — never an empty list.
	other := readTurnPage(t, srv.URL, "/read?ticket=someotherrun-1")
	if other.Turn.EventsCollected || len(other.Turn.Events) != 0 {
		t.Fatalf("a previous run's receipt = %+v", other.Turn)
	}
	if other.Turn.State != turnTicketUnknownRun {
		t.Errorf("a previous run's receipt state = %q, want %q", other.Turn.State, turnTicketUnknownRun)
	}

	// The sidecar's own hop resolves receipts in bulk for the monitor view and
	// carries no list — a hot path that shipped these would pay for them per
	// row with nobody reading them.
	hop := turnAnswerOverHTTP(t, srv.URL, "/turn?ticket="+ticket)
	if len(hop.Events) != 0 || hop.EventsCollected {
		t.Fatalf("the sidecar's own hop carried a list: %+v", hop)
	}

	// Reading is reading.
	c.tickets.mu.Lock()
	issuedAfter := c.tickets.next
	c.tickets.mu.Unlock()
	if issuedAfter != issuedBefore {
		t.Errorf("three reads issued %d receipts, want none", issuedAfter-issuedBefore)
	}
}

// readTurnPage is the agent's own read, as the control plane makes it.
type agentReadPage struct {
	Payload string           `json:"payload"`
	Turn    turnTicketAnswer `json:"turn"`
}

func readTurnPage(t *testing.T, base, target string) agentReadPage {
	t.Helper()
	var page agentReadPage
	decodeAgentGet(t, base, target, &page)
	return page
}

func turnAnswerOverHTTP(t *testing.T, base, target string) turnTicketAnswer {
	t.Helper()
	var answer turnTicketAnswer
	decodeAgentGet(t, base, target, &answer)
	return answer
}

func decodeAgentGet(t *testing.T, base, target string, into any) {
	t.Helper()
	resp, err := http.Get(base + target)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET %s = %d: %s", target, resp.StatusCode, body)
	}
	if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
		t.Fatal(err)
	}
}
