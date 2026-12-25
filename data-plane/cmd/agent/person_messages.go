// The messages a lane received, kept as they arrived with whether the person
// was proven to have sent them, so that a tool can store what was actually said
// rather than what the model reports was said (task_review_answer,
// session_work_chat_answer.go).
package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	agentPersonMessagesPath = "/person-messages"

	// personMessageHeader is set by the control plane on a message whose writer's
	// token proved the app's own chat account. Other sessions reach a chat
	// through another account, and a caller without a token proves nothing.
	personMessageHeader = "X-Session-Person-Message"

	personMessagesKept = 64
)

type personMessage struct {
	ID          string `json:"id"`
	At          string `json:"at"`
	Text        string `json:"text"`
	Attachments int    `json:"attachments,omitempty"`
	FromPerson  bool   `json:"from_person"`
	// ticket is the prompt's own receipt number, 0 for a mid-turn message.
	ticket uint64
}

// personMessageLog lives as long as the agent process. After a restart an
// earlier message is no longer provable and is refused, not reconstructed.
type personMessageLog struct {
	mu   sync.Mutex
	next uint64
	// items and others are apart so that a busy schedule cannot push out what
	// the person said.
	items  []personMessage
	others []personMessage
}

func (l *personMessageLog) add(m personMessage) {
	if len(m.Text) > workTurnTextMax || strings.TrimSpace(m.Text) == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.next++
	m.ID = agentEpoch + "-m" + strconv.FormatUint(l.next, 10)
	kept := &l.others
	if m.FromPerson {
		kept = &l.items
	}
	*kept = append(*kept, m)
	if len(*kept) > personMessagesKept {
		*kept = append([]personMessage(nil), (*kept)[1:]...)
	}
}

// readPersonMessages leaves out a prompt that is still queued: the model has
// not seen it, so nothing it does now can be about that message.
func (c *claudeWorkload) readPersonMessages() []personMessage {
	c.personMessages.mu.Lock()
	defer c.personMessages.mu.Unlock()
	kept := slices.Concat(c.personMessages.others, c.personMessages.items)
	seen := make([]personMessage, 0, len(kept))
	for _, m := range kept {
		if m.ticket != 0 {
			if _, state := c.tickets.lookup(m.ticket); state == turnTicketQueued {
				continue
			}
		}
		seen = append(seen, m)
	}
	return seen
}

// saidByPerson needs both halves: a command in this container can set the
// header, but it cannot arrive from another pod.
func saidByPerson(r *http.Request) bool {
	return r.Header.Get(personMessageHeader) == "true" && !fromThisPod(r)
}

func servePersonMessages(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	if !fromLoopback(r) {
		http.Error(w, "a lane's received messages are only for the sidecar beside it", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"messages": c.readPersonMessages()})
}
