// What a turn of a lane did, in the few facts a person outside the session is
// allowed to see (AC-N16).
//
// The monitor lane's standing says whether a request is being worked on. What it
// could not say is *what the work looks like* — and the one thing a reader
// actually wanted, "it is running the tests now", was nowhere: the receipt
// carries the turn's final answer, so a turn still going had nothing to show and
// a finished one showed only its last paragraph.
//
// The scrollback does hold more. It is not what gets published, and the reason
// is the shape rather than the size: a transcript is one text stream, so a
// reader outside cannot tell an assistant's sentence from a tool line from an
// error, and whatever a future projector writes into it would be published with
// it. What travels instead is a **short list of classified events, written where
// the classification already happens** (codex_stream.go) — so publication can
// never be wider than what that code already decided to show the session's own
// owner.
//
// Two kinds, and nothing else:
//
//   - **A message** is an assistant sentence the lane already wrote into its own
//     conversation. Publishing it is not a new exposure: the owner can read that
//     conversation through the lane read today.
//   - **A tool** is a tool call's **display name** and whether it started or
//     failed. The name is the one the projector already writes — which is the
//     surface the session's managed config allows it to call (AC-J5) — so the
//     permission check that decided the tool is the one that decides the
//     publication.
//
// What is deliberately **not** here, and each for its own reason rather than for
// want of space:
//
//   - **Reasoning.** The projector already drops it, and it is the model's
//     private working rather than anything it said.
//   - **Tool arguments and results.** They carry whatever the caller passed and
//     whatever the service returned — repository contents, file bodies, another
//     system's rows. A display name says a tool ran; an argument says what it
//     ran on.
//   - **Error text.** A tool's failure message quotes the call often enough that
//     it is the arguments by another route. The status says it failed.
//   - **Command output, file diffs, credentials, anything of another session.**
//     None of them is this reader's, and none of them is reachable from here —
//     the only input is what the projector classified for this turn.
//
// It lives in memory with the run's receipts, for the same reason they do: an
// event belongs to a turn of a run, and a turn of a previous run is gone with
// its conversation. **Nothing is backfilled.** A turn that ran before this code
// has no list, and the answer says so (`collected: false`) rather than showing
// an empty one — "nothing was recorded" and "nothing happened" are the two
// readings this whole surface exists to keep apart.
package main

import "strings"

const (
	// turnPublicEventsKept bounds one turn's list. A turn's own conversation is
	// the complete account and is readable under its lane; this is the summary
	// a panel draws, and a panel that scrolled a thousand rows would not be a
	// summary. What is left out is counted and said rather than dropped quietly.
	turnPublicEventsKept = 50
	// turnPublicEventTextMax bounds one published message. The lane's own
	// conversation keeps the whole thing; a truncated line says so, because a
	// sentence cut mid-word and presented whole is a sentence the assistant did
	// not write.
	turnPublicEventTextMax = 2000
	// turnPublicEventTail marks a message this list cut.
	turnPublicEventTail = " …(줄임)"

	// The two kinds. They are separate rather than one "line" kind because a
	// reader shows them differently and must never show a tool name as
	// something the assistant said.
	turnPublicEventMessage = "message"
	turnPublicEventTool    = "tool"

	// A tool event's status. Only these two: a tool that completed without
	// failing is the ordinary case and the started event already said it ran.
	turnPublicToolStarted = "started"
	turnPublicToolFailed  = "failed"
)

// turnPublicEvent is one of those facts.
type turnPublicEvent struct {
	Kind string `json:"kind"`
	// Text is the assistant's sentence, on a message event only.
	Text string `json:"text,omitempty"`
	// Truncated says this list cut Text. The lane's conversation has it whole.
	Truncated bool `json:"truncated,omitempty"`
	// Tool is the display name, on a tool event only — `<server>.<tool>`, as
	// the projector writes it into the conversation.
	Tool string `json:"tool,omitempty"`
	// Status is turnPublicToolStarted or turnPublicToolFailed.
	Status string `json:"status,omitempty"`
	At     string `json:"at,omitempty"`
}

// turnPublicEventLog is one turn's list, with what it had to leave out.
type turnPublicEventLog struct {
	events  []turnPublicEvent
	dropped int
}

// publicEventSink is what the projector writes through. It is an interface so
// that the projector cannot reach anything else of the book: the only three
// things it can do are the three things this surface publishes.
type publicEventSink interface {
	publishMessage(text, at string)
	publishToolStarted(name, at string)
	publishToolFailed(name, at string)
}

// eventSink is a handle on one turn's list.
//
// It is bound to the ticket the turn was issued, not to "the current turn": the
// projector is created per turn and the book is shared, so a handle that meant
// "whatever is running" would write one turn's events onto another's the moment
// two turns overlapped at a boundary.
func (b *turnTicketBook) eventSink(n uint64) publicEventSink {
	return &ticketEventSink{book: b, n: n}
}

type ticketEventSink struct {
	book *turnTicketBook
	n    uint64
}

func (s *ticketEventSink) publishMessage(text, at string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	event := turnPublicEvent{Kind: turnPublicEventMessage, Text: text, At: at}
	if len(event.Text) > turnPublicEventTextMax {
		event.Text = event.Text[:turnPublicEventTextMax] + turnPublicEventTail
		event.Truncated = true
	}
	s.append(event)
}

func (s *ticketEventSink) publishToolStarted(name, at string) {
	s.publishTool(name, turnPublicToolStarted, at)
}

func (s *ticketEventSink) publishToolFailed(name, at string) {
	s.publishTool(name, turnPublicToolFailed, at)
}

func (s *ticketEventSink) publishTool(name, status, at string) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." {
		// A call the projector could not name is not published as an unnamed
		// tool: a row that says only "a tool ran" tells a reader nothing and
		// invites them to guess which.
		return
	}
	s.append(turnPublicEvent{Kind: turnPublicEventTool, Tool: name, Status: status, At: at})
}

func (s *ticketEventSink) append(event turnPublicEvent) {
	s.book.mu.Lock()
	defer s.book.mu.Unlock()
	ticket := s.book.byNum[s.n]
	if ticket == nil {
		// The turn is gone from the book — the run's bound dropped it while it
		// was still writing. Its events go with it rather than being parked
		// under a number that now means another turn.
		return
	}
	if len(ticket.public.events) == turnPublicEventsKept {
		ticket.public.dropped++
		return
	}
	ticket.public.events = append(ticket.public.events, event)
}

// publicEvents is one turn's list as a reader outside the session gets it.
//
// collected is false for a turn this run did not record — a receipt from a
// previous run, a receipt the book no longer has, or a lane that publishes
// nothing. The caller says "cannot be determined" for it, never "nothing
// happened".
func (b *turnTicketBook) publicEvents(n uint64) (events []turnPublicEvent, dropped int, collected bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	ticket := b.byNum[n]
	if ticket == nil || !ticket.publishes {
		return nil, 0, false
	}
	out := make([]turnPublicEvent, len(ticket.public.events))
	copy(out, ticket.public.events)
	return out, ticket.public.dropped, true
}

// markPublishing records that this turn's lane publishes events, which is what
// makes an empty list mean "this turn did nothing worth showing" rather than
// "nobody was writing any of this down".
func (b *turnTicketBook) markPublishing(n uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ticket := b.byNum[n]; ticket != nil {
		ticket.publishes = true
	}
}
