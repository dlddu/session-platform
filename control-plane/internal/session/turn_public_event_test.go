package session_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// The seam between the pod and this module. The pod classifies a turn's events
// and this module relays them; there is no shared code, so the only thing
// holding the two together is the wire shape — and a field this side spelled
// differently would arrive as a zero value rather than as an error.
//
// The bytes below are the agent's own answer for a named receipt
// (data-plane/cmd/agent/claude.go's read handler, turn_public_events.go's
// shapes). A test that built them from this module's structs would prove only
// that this module agrees with itself.
const agentReadPageWithEvents = `{
  "payload": "테스트를 돌리고 있어요\n· k3s.pod_list\n",
  "nextOffset": 64,
  "turn": {
    "ticket": "e7-9",
    "epoch": "e7",
    "seq": 9,
    "state": "running",
    "events": [
      {"kind": "message", "text": "테스트를 돌리고 있어요", "at": "2026-12-04T00:00:01Z"},
      {"kind": "tool", "tool": "k3s.pod_list", "status": "started", "at": "2026-12-04T00:00:02Z"},
      {"kind": "tool", "tool": "skills.read_skill", "status": "failed", "at": "2026-12-04T00:00:03Z"},
      {"kind": "message", "text": "앞부분만", "truncated": true, "at": "2026-12-04T00:00:04Z"}
    ],
    "events_dropped": 7,
    "events_collected": true
  }
}`

func TestATurnsPublishedEventsSurviveTheRelay(t *testing.T) {
	var page session.OutputPage
	if err := json.Unmarshal([]byte(agentReadPageWithEvents), &page); err != nil {
		t.Fatal(err)
	}
	if page.Turn == nil {
		t.Fatal("the agent's answer carried a turn and this module read none")
	}
	turn := page.Turn
	if !turn.EventsCollected {
		t.Fatal("a recorded turn arrived as not collected — the one reading that must not be lost")
	}
	if turn.EventsDropped != 7 {
		t.Errorf("rows left out = %d, want the pod's 7", turn.EventsDropped)
	}
	if len(turn.Events) != 4 {
		t.Fatalf("events = %+v, want the pod's four", turn.Events)
	}
	if turn.Events[0].Kind != session.TurnPublicEventMessage ||
		turn.Events[0].Text != "테스트를 돌리고 있어요" {
		t.Errorf("the assistant's sentence did not survive: %+v", turn.Events[0])
	}
	if turn.Events[1].Kind != session.TurnPublicEventTool ||
		turn.Events[1].Tool != "k3s.pod_list" ||
		turn.Events[1].Status != session.TurnPublicToolStarted {
		t.Errorf("a started tool did not survive: %+v", turn.Events[1])
	}
	if turn.Events[2].Status != session.TurnPublicToolFailed {
		t.Errorf("a failed tool did not survive: %+v", turn.Events[2])
	}
	if !turn.Events[3].Truncated {
		t.Errorf("a cut message arrived as a whole one: %+v", turn.Events[3])
	}
	for _, event := range turn.Events {
		if event.At == "" {
			t.Errorf("an event lost its time: %+v", event)
		}
	}
}

// A turn the pod never recorded arrives as not collected with no list. The two
// must not collapse: an empty list reads as a quiet turn, and this is a turn
// nobody was writing down.
func TestATurnThePodNeverRecordedArrivesAsNotCollected(t *testing.T) {
	var page session.OutputPage
	const answer = `{"payload":"","turn":{"ticket":"e6-3","epoch":"e7","state":"unknown_run"}}`
	if err := json.Unmarshal([]byte(answer), &page); err != nil {
		t.Fatal(err)
	}
	if page.Turn.EventsCollected {
		t.Error("a previous run's receipt arrived as collected")
	}
	if page.Turn.Events != nil {
		t.Errorf("a previous run's receipt carried a list: %+v", page.Turn.Events)
	}
}

// What leaves this module for a reader outside the session. The field names are
// the app's contract, and the three things the pod deliberately withholds have
// nowhere to live here either — a struct that grew a place for them would be
// the first half of a leak.
func TestTheRelayedEventShapeHasNoRoomForWhatIsWithheld(t *testing.T) {
	encoded, err := json.Marshal(session.TurnPublicEvent{
		Kind: session.TurnPublicEventTool, Tool: "k3s.pod_list",
		Status: session.TurnPublicToolFailed, At: "2026-12-04T00:00:03Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(encoded)
	for _, want := range []string{`"kind":"tool"`, `"tool":"k3s.pod_list"`, `"status":"failed"`} {
		if !strings.Contains(got, want) {
			t.Errorf("the encoded event = %s, want %s in it", got, want)
		}
	}
	// No field for arguments, results or a failure message. Checked on the
	// encoded form because that is what an app reads.
	for _, forbidden := range []string{"arguments", "result", "message", "reasoning", "error"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("the encoded event has a place for %q: %s", forbidden, got)
		}
	}
}
