// The messages a lane received from outside its pod, kept as they
// arrived so that a tool can store what was actually said rather than what the
// model reports was said (task_review_answer, session_work_chat_answer.go).
package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

const (
	agentPersonMessagesPath = "/person-messages"

	personMessagesKept = 64
)

type personMessage struct {
	ID          string `json:"id"`
	At          string `json:"at"`
	Text        string `json:"text"`
	Attachments int    `json:"attachments,omitempty"`
	// ticket is the prompt's own receipt number, 0 for a mid-turn message.
	ticket uint64
}

// personMessageLog lives as long as the agent process. After a restart an
// earlier message is no longer provable and is refused, not reconstructed.
type personMessageLog struct {
	mu    sync.Mutex
	next  uint64
	items []personMessage
}

func (l *personMessageLog) add(m personMessage) {
	if len(m.Text) > workTurnTextMax || strings.TrimSpace(m.Text) == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.next++
	m.ID = agentEpoch + "-m" + strconv.FormatUint(l.next, 10)
	l.items = append(l.items, m)
	if len(l.items) > personMessagesKept {
		l.items = append([]personMessage(nil), l.items[1:]...)
	}
}

// readPersonMessages leaves out a prompt that is still queued: the model has
// not seen it, so nothing it does now can be about that message.
func (c *claudeWorkload) readPersonMessages() []personMessage {
	c.personMessages.mu.Lock()
	defer c.personMessages.mu.Unlock()
	seen := make([]personMessage, 0, len(c.personMessages.items))
	for _, m := range c.personMessages.items {
		if m.ticket != 0 {
			if _, state := c.tickets.lookup(m.ticket); state == turnTicketQueued {
				continue
			}
		}
		seen = append(seen, m)
	}
	return seen
}

// fromOutsidePod reports a request another pod sent. Schedules and platform
// events are written over loopback, and a command in this container that calls
// the pod's own IP arrives from the address it called; neither is a message
// somebody sent to the chat.
func fromOutsidePod(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	remote := net.ParseIP(host)
	if remote == nil || remote.IsLoopback() {
		return false
	}
	if local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if own, _, err := net.SplitHostPort(local.String()); err == nil && remote.Equal(net.ParseIP(own)) {
			return false
		}
	}
	return true
}

func servePersonMessages(w http.ResponseWriter, r *http.Request, c *claudeWorkload) {
	if !fromLoopback(r) {
		http.Error(w, "a lane's received messages are only for the sidecar beside it", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"messages": c.readPersonMessages()})
}
