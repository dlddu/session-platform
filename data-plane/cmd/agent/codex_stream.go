package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// codexStreamProjector turns codex-runner's stdout — one JSON record per line,
// the main thread's events in `codex exec`'s format plus the runner's own
// notices (sub-agent progress among them, AC-J8) — into the
// user-facing text stream (AC-J2), the counterpart of claudeStreamProjector.
// What the user sees is the conversation and what happens around it: the
// runner's notices (the ChatGPT sign-in steps of AC-J3, the kill switch), each
// finished assistant message, one line per K3s MCP or skills call with its
// failure if it fails, and a failed turn. Reasoning, usage and every other
// record are dropped, since tool records carry tool output and could carry
// anything. A line that is not JSON at all is a diagnostic and is passed
// through, as the other projectors do.
type codexStreamProjector struct {
	dst io.Writer
	buf []byte
	// discarding is set while the rest of an oversized line is skipped.
	discarding bool
	// steer, when set, receives the runner's turn/steer replies (AC-J9).
	steer *steerDesk
	// turnSeq is the seq of the turn this projector is projecting, so an
	// applied mid-turn message can be recorded against the turn a reader of
	// the output is already following. Zero when the turn is not steerable.
	turnSeq        int
	finalAnswer    string
	reply          parentReplyContext
	ambiguousReply bool
	turnEventRecorder
}

// turnEventRecorder is what a lane's projector keeps about its turn besides the
// text: the worker receipts the platform collects results by (AC-N18) and the
// events a reader outside the session sees (AC-N16). The Codex and the Claude
// projector both embed it, so either runner's lane leaves the same record.
type turnEventRecorder struct {
	workerReceipts *workerReceiptIndex
	writing        map[string]writeInFlight
	// public, when set, receives this turn's published events (AC-N16,
	// turn_public_events.go). It is written at the same two places the
	// conversation is, so what a reader outside the session can see is never
	// wider than what the owner's own conversation already shows.
	public publicEventSink
	// now stamps those events. Injected so a test can read a fixed clock.
	now func() string
}

// recordTo binds the turn's record to the lane's receipt index and the turn's
// own event list.
func (r *turnEventRecorder) recordTo(receipts *workerReceiptIndex, public publicEventSink, now func() string) {
	r.workerReceipts, r.public, r.now = receipts, public, now
}

// turnRecorder is a projector that keeps that record and hears the runner's
// steering replies.
type turnRecorder interface {
	recordTo(receipts *workerReceiptIndex, public publicEventSink, now func() string)
	hearSteerReplies(desk *steerDesk)
}

var _ turnRecorder = (*codexStreamProjector)(nil)

const (
	// codexMaxRecordBytes bounds one buffered line. A record past it is
	// dropped whole rather than cut, because half a JSON record is not one.
	codexMaxRecordBytes      = 8 << 20
	codexOversizedRecordLine = "[session-platform: dropped an oversized codex record]\n"
	// codexMaxDetailBytes bounds an error message or tool name, which come
	// from a remote service and are shown on one line.
	codexMaxDetailBytes = 4 << 10

	codexNoticeType = "session_platform.notice"
)

func newCodexStreamProjector(dst io.Writer) *codexStreamProjector {
	return &codexStreamProjector{dst: dst}
}

// turnFinal reports the turn's final answer and, unless the turn read more
// than one parent reply context, the context it answered.
func (p *codexStreamProjector) turnFinal() (string, parentReplyContext, bool) {
	return p.finalAnswer, p.reply, !p.ambiguousReply
}

// withSteerDesk routes the runner's steer replies (AC-J9) to the desk. The
// reply line itself stays out of the session output either way; what does go
// into the output is a marker for the ones codex applied (recordTurnSeq).
func (p *codexStreamProjector) withSteerDesk(desk *steerDesk) *codexStreamProjector {
	p.steer = desk
	return p
}

func (p *codexStreamProjector) hearSteerReplies(desk *steerDesk) { p.withSteerDesk(desk) }

// recordTurnSeq names the turn being projected, which is what lets an applied
// mid-turn message be recorded in that turn's output (AC-J9).
//
// The marker is written here rather than by whoever accepted the HTTP request
// on purpose. This projector is the single writer of the turn's output, and it
// writes the marker at the point in its own stream where it learned codex had
// applied the message — so the marker falls between the output records it had
// already written and the ones it writes afterwards. Neither the time the
// request arrived, nor the order a client happened to receive bytes in, is
// used: the position is the one the session's own writer was at.
func (p *codexStreamProjector) recordTurnSeq(seq int) { p.turnSeq = seq }

func (p *codexStreamProjector) Write(chunk []byte) (int, error) {
	originalLen := len(chunk)
	for len(chunk) > 0 {
		newline := bytes.IndexByte(chunk, '\n')
		if p.discarding {
			if newline < 0 {
				return originalLen, nil
			}
			p.discarding = false
			chunk = chunk[newline+1:]
			continue
		}
		if newline < 0 {
			if len(p.buf)+len(chunk) > codexMaxRecordBytes {
				p.buf = nil
				p.discarding = true
				if _, err := io.WriteString(p.dst, codexOversizedRecordLine); err != nil {
					return 0, err
				}
				return originalLen, nil
			}
			p.buf = append(p.buf, chunk...)
			return originalLen, nil
		}
		if len(p.buf)+newline > codexMaxRecordBytes {
			p.buf = nil
			if _, err := io.WriteString(p.dst, codexOversizedRecordLine); err != nil {
				return 0, err
			}
			chunk = chunk[newline+1:]
			continue
		}
		line := append(p.buf, chunk[:newline]...)
		p.buf = nil
		chunk = chunk[newline+1:]
		if err := p.projectLine(line); err != nil {
			return 0, err
		}
	}
	return originalLen, nil
}

// Close projects a final line the runner did not terminate, which is what a
// killed runner leaves behind.
func (p *codexStreamProjector) Close() error {
	line := p.buf
	p.buf = nil
	p.discarding = false
	if len(line) == 0 {
		return nil
	}
	return p.projectLine(line)
}

type codexStreamRecord struct {
	Type    string          `json:"type"`
	Text    json.RawMessage `json:"text"`
	Message json.RawMessage `json:"message"`
	Error   json.RawMessage `json:"error"`
	Item    json.RawMessage `json:"item"`
}

type codexStreamItem struct {
	ID        string          `json:"id"`
	Arguments json.RawMessage `json:"arguments"`
	Result    json.RawMessage `json:"result"`
	Phase     string          `json:"phase"`
	Type      string          `json:"type"`
	Text      json.RawMessage `json:"text"`
	Server    json.RawMessage `json:"server"`
	Tool      json.RawMessage `json:"tool"`
	Status    json.RawMessage `json:"status"`
	Error     json.RawMessage `json:"error"`
}

func (p *codexStreamProjector) projectLine(line []byte) error {
	line = bytes.TrimSuffix(line, []byte{'\r'})
	if len(bytes.TrimSpace(line)) == 0 {
		return nil
	}
	if !json.Valid(line) {
		return p.writeLine(string(line))
	}
	var record codexStreamRecord
	if json.Unmarshal(line, &record) != nil {
		return nil
	}
	switch record.Type {
	case codexSteerType:
		// A protocol line for the platform, not a line of the conversation:
		// it is routed and never written to the session output.
		// The applied message's place goes into the output before the reply
		// is routed: routing is what tells the waiting request "applied", and a
		// caller that then reads the output must already be able to find it.
		if p.turnSeq > 0 {
			var reply steerReply
			if json.Unmarshal(line, &reply) == nil && reply.ID != "" && reply.Status == steerStatusApplied {
				// Written as a marker, not as a line of output: writeLine would
				// go out as model output, and the sink strips the sentinel from
				// that — the record would become a plain sentence in the middle
				// of the answer and would eat the answer's own byte budget. A
				// pipeline that cannot carry markers records nothing rather
				// than that (claude_stream.go, markerWriter).
				if sink, ok := p.dst.(markerWriter); ok {
					sink.WriteMarker(steerAppliedMarker(p.turnSeq, reply.ID) + "\n")
				}
			}
		}
		routeSteerReply(p.steer, line)
		return nil
	case codexNoticeType:
		if text := jsonString(record.Text); text != "" {
			return p.writeLine(text)
		}
	case "turn.failed":
		return p.writeError(errorMessage(record.Error))
	case "error":
		return p.writeError(jsonString(record.Message))
	case "item.started", "item.completed":
		var item codexStreamItem
		if len(record.Item) == 0 || json.Unmarshal(record.Item, &item) != nil {
			return nil
		}
		return p.projectItem(record.Type, item)
	}
	return nil
}

func (p *codexStreamProjector) projectItem(event string, item codexStreamItem) error {
	switch item.Type {
	case "agent_message":
		if event != "item.completed" {
			return nil
		}
		text := jsonString(item.Text)
		if item.Phase == "final_answer" {
			p.finalAnswer = ""
			if len(text) <= workTurnTextMax {
				p.finalAnswer = text
			}
		}
		if text != "" {
			p.publishMessage(text)
			return p.writeLine(text)
		}
	case "mcp_tool_call":
		p.workerToolEvent(event, item)
		if event == "item.completed" && jsonString(item.Server) == codexManagerWorkDBServerName && jsonString(item.Tool) == parentReplyTool {
			if p.finalAnswer != "" {
				p.ambiguousReply = true
			}
			p.readParentContext(item)
		}
		name := oneLine(jsonString(item.Server)) + "." + oneLine(jsonString(item.Tool))
		if event == "item.started" {
			p.publishTool(name, turnPublicToolStarted)
			return p.writeLine("· " + name)
		}
		message := errorMessage(item.Error)
		if message == "" && jsonString(item.Status) != "failed" {
			return nil
		}
		// The failure is published as the name and the status, without the
		// message: a tool's error text quotes the call often enough that
		// carrying it would be carrying the arguments by another route. The
		// conversation keeps the message for the owner.
		p.publishTool(name, turnPublicToolFailed)
		if message == "" {
			message = "failed"
		}
		return p.writeLine("error: " + name + ": " + oneLine(message))
	}
	return nil
}

// publishMessage and publishTool are the only two doors to the published list.
// A new kind of item the projector learns to show is not published until
// somebody adds a call here — which is the point: the default for a new item is
// "not published".
func (p *turnEventRecorder) publishMessage(text string) {
	if p.public == nil {
		return
	}
	p.public.publishMessage(text, p.stamp())
}

func (p *turnEventRecorder) publishTool(name, status string) {
	if p.public == nil {
		return
	}
	if status == turnPublicToolFailed {
		p.public.publishToolFailed(name, p.stamp())
		return
	}
	p.public.publishToolStarted(name, p.stamp())
}

func (p *turnEventRecorder) stamp() string {
	if p.now == nil {
		return ""
	}
	return p.now()
}

func (p *codexStreamProjector) writeError(message string) error {
	if message == "" {
		message = "codex reported an error"
	}
	return p.writeLine("error: " + oneLine(message))
}

// steerAppliedMarker is the output record for one mid-turn message codex took
// into the running turn (AC-J9, marker grammar in docs/prd/claude-code-workload.md
// AC-E3).
//
// It carries the turn it belongs to and the id the platform gave that message —
// the same id the desk routes the runner's reply by, so a retry or a replay of
// the same request is the same id and a reader can tell one applied message
// from the next without counting. It carries no text: the request's own words
// are the caller's record, and repeating them here would put a second copy of
// a person's words in the session output.
//
// A reader that does not know this kind skips it: the marker grammar's readers
// match on kind, and an unknown kind is consumed without joining the turn's
// answer. That is what keeps old consumers and stored history unchanged.
func steerAppliedMarker(seq int, id string) string {
	return strings.TrimSuffix(claudeTurnMarker("steer", seq, "id="+id), "\n")
}

func (p *codexStreamProjector) writeLine(text string) error {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	_, err := io.WriteString(p.dst, text)
	return err
}

// jsonString is raw's string value, or empty for anything that is not one.
func jsonString(raw json.RawMessage) string {
	var s string
	if len(raw) == 0 || json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// errorMessage reads the runner's {"message": ...} error shape, and a bare string
// as well.
func errorMessage(raw json.RawMessage) string {
	if s := jsonString(raw); s != "" {
		return s
	}
	var shaped struct {
		Message json.RawMessage `json:"message"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &shaped) != nil {
		return ""
	}
	return jsonString(shaped.Message)
}

// oneLine keeps a remote detail on its own line and within codexMaxDetailBytes,
// cutting only at a rune boundary.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)), " ")
	if len(s) <= codexMaxDetailBytes {
		return s
	}
	cut := validUTF8PrefixAtMost([]byte(s), codexMaxDetailBytes)
	return s[:cut] + "…"
}
