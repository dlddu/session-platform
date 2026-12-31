package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"regexp"
	"strings"
)

const (
	toolLogResultBytes = 16 << 10

	// codexAgentItemType is codex-runner's record of a sub-agent's tool call.
	// The projector does not know the type, so the conversation never shows it.
	codexAgentItemType = "session_platform.agent_item"
)

// Tools such as the GitHub credentials MCP return tokens minted during the
// turn, which the literals known at startup cannot cover.
var mintedTokenPattern = regexp.MustCompile(
	`(?:gh[opsur]_|github_pat_|glc_|glsa_|sk-ant-|sk-proj-)[A-Za-z0-9_=-]{16,}` +
		`|eyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]+`)

// toolLogTap logs the tool calls in one turn's runner output. It reads the
// records before the projector reduces them to the text a person sees, and it
// never fails a write: losing a log record must not end the turn.
type toolLogTap struct {
	logger     *slog.Logger
	redact     func(string) string
	buf        []byte
	discarding bool
	// called holds the tool name of each call logged and not yet returned: a
	// Claude result names only the call's id.
	called map[string]string
}

func newToolLogTap(logger *slog.Logger, redact func(string) string) *toolLogTap {
	return &toolLogTap{logger: logger, redact: redact, called: map[string]string{}}
}

func (t *toolLogTap) Write(chunk []byte) (int, error) {
	written := len(chunk)
	for len(chunk) > 0 {
		part, rest, ended := bytes.Cut(chunk, []byte{'\n'})
		chunk = rest
		if !t.discarding && len(t.buf)+len(part) > codexMaxRecordBytes {
			t.buf, t.discarding = nil, true
			t.logger.Warn("session_tool record dropped", "limit_bytes", codexMaxRecordBytes)
		}
		if !t.discarding {
			t.buf = append(t.buf, part...)
		}
		if ended {
			t.observe(t.buf)
			t.buf, t.discarding = t.buf[:0], false
		}
	}
	return written, nil
}

// Close observes the unterminated line a killed runner leaves behind.
func (t *toolLogTap) Close() {
	t.observe(t.buf)
	t.buf = nil
}

type toolCallRecord struct {
	id, tool, agent, status string
	arguments, result       string
	done                    bool
}

func (t *toolLogTap) observe(line []byte) {
	var record struct {
		Type    string          `json:"type"`
		Event   string          `json:"event"`
		Agent   string          `json:"agent"`
		Item    json.RawMessage `json:"item"`
		Parent  string          `json:"parent_tool_use_id"`
		Message json.RawMessage `json:"message"`
	}
	if len(line) == 0 || json.Unmarshal(line, &record) != nil {
		return
	}
	event := record.Type
	if event == codexAgentItemType {
		event = record.Event
	}
	switch event {
	case "item.started", "item.updated", "item.completed":
		if call, ok := itemToolCall(record.Item); ok {
			call.agent, call.done = record.Agent, event == "item.completed"
			t.log(call)
		}
	case "assistant", "user":
		for _, call := range claudeToolCalls(record.Message) {
			call.agent = record.Parent
			t.log(call)
		}
	}
}

// log writes a call once, as soon as its arguments are known, so a call that
// never returns is still on record; and its result when it returns.
func (t *toolLogTap) log(call toolCallRecord) {
	key := call.agent + "\x00" + call.id
	tool, called := t.called[key]
	if !called && (call.arguments != "" || call.done && call.tool != "") {
		t.called[key] = call.tool
		t.write(call, "call", call.arguments, 0)
	}
	if call.done {
		delete(t.called, key)
		if call.tool == "" {
			call.tool = tool
		}
		if call.status == "" {
			call.status = "completed"
		}
		t.write(call, "result", call.result, toolLogResultBytes)
	}
}

func (t *toolLogTap) write(call toolCallRecord, phase, payload string, limit int) {
	payload = strings.ToValidUTF8(payload, "\uFFFD")
	payload = mintedTokenPattern.ReplaceAllLiteralString(t.redact(payload), redactedLiteral)
	total := len(payload)
	data := []byte(payload)
	if limit > 0 && total > limit {
		data = data[:validUTF8PrefixAtMost(data, limit)]
	}
	log := t.logger.With("call_id", call.id, "tool", call.tool, "phase", phase, "total_bytes", total, "truncated", len(data) < total)
	if call.agent != "" {
		log = log.With("agent", call.agent)
	}
	if phase == "result" {
		log = log.With("status", call.status)
	}
	for offset := 0; ; {
		chunk := logChunk(data[offset:])
		log.Info("session_tool", "offset", offset, "next_offset", offset+len(chunk), "payload", string(chunk))
		offset += len(chunk)
		if offset >= len(data) {
			return
		}
	}
}

// itemToolCall reads a tool call from a codex-runner or mcode item. The kinds
// that are not calls (messages, reasoning) are not ok.
func itemToolCall(raw json.RawMessage) (toolCallRecord, bool) {
	var item struct {
		ID        string          `json:"id"`
		Type      string          `json:"type"`
		Status    string          `json:"status"`
		Server    string          `json:"server"`
		Tool      string          `json:"tool"`
		Arguments json.RawMessage `json:"arguments"`
		Result    json.RawMessage `json:"result"`
		Error     json.RawMessage `json:"error"`
		Command   string          `json:"command"`
		Output    string          `json:"aggregated_output"`
		ExitCode  *int            `json:"exit_code"`
		Changes   json.RawMessage `json:"changes"`
		Query     string          `json:"query"`
		Prompt    string          `json:"prompt"`
		Agents    json.RawMessage `json:"agents_states"`
		ToolCall  struct {
			Name   string          `json:"name"`
			Input  json.RawMessage `json:"input"`
			Output json.RawMessage `json:"output"`
		} `json:"toolCall"`
	}
	if json.Unmarshal(raw, &item) != nil {
		return toolCallRecord{}, false
	}
	call := toolCallRecord{id: item.ID, tool: item.Type, status: item.Status}
	switch item.Type {
	case "mcp_tool_call":
		call.tool = oneLine(item.Server) + "." + oneLine(item.Tool)
		call.arguments = rawText(item.Arguments)
		if call.result = errorMessage(item.Error); call.result == "" {
			call.result = toolResultText(item.Result)
		}
	case "command_execution":
		call.arguments, call.result = item.Command, item.Output
		if item.ExitCode != nil && *item.ExitCode != 0 {
			call.status = "failed"
		}
	case "file_change":
		call.arguments = rawText(item.Changes)
	case "web_search":
		call.arguments = item.Query
	case "collab_tool_call":
		call.tool = oneLine(item.Tool)
		call.arguments, call.result = item.Prompt, rawText(item.Agents)
	case "tool_call":
		call.tool = oneLine(item.ToolCall.Name)
		call.arguments, call.result = rawText(item.ToolCall.Input), toolResultText(item.ToolCall.Output)
	default:
		return toolCallRecord{}, false
	}
	return call, true
}

// claudeToolCalls reads the calls and results in one SDK message. A result
// carries the call's id but not the tool's name.
func claudeToolCalls(message json.RawMessage) []toolCallRecord {
	var body struct {
		Content json.RawMessage `json:"content"`
	}
	var blocks []claudeContentBlock
	if json.Unmarshal(message, &body) != nil || json.Unmarshal(body.Content, &blocks) != nil {
		return nil
	}
	var calls []toolCallRecord
	for _, block := range blocks {
		switch block.Type {
		case "tool_use":
			calls = append(calls, toolCallRecord{id: block.ID, tool: newClaudeToolCall(block).name(), arguments: rawText(block.Input)})
		case "tool_result":
			status := "completed"
			if block.IsError {
				status = "failed"
			}
			calls = append(calls, toolCallRecord{id: block.ToolUseID, status: status, result: toolResultText(block.Content), done: true})
		}
	}
	return calls
}

// toolResultText is a tool result as text: the text parts joined, and every
// other part by its kind alone, so an image is not logged as base64.
func toolResultText(raw json.RawMessage) string {
	var wrapped struct {
		Content json.RawMessage `json:"content"`
	}
	content := raw
	if json.Unmarshal(raw, &wrapped) == nil && len(wrapped.Content) > 0 {
		content = wrapped.Content
	}
	var parts []claudeResultPart
	if json.Unmarshal(content, &parts) != nil {
		return rawText(content)
	}
	texts := make([]string, 0, len(parts))
	for _, part := range parts {
		switch {
		case part.Type == "text":
			texts = append(texts, part.Text)
		case part.Resource != nil && part.Resource.Text != "":
			texts = append(texts, part.Resource.Text)
		default:
			texts = append(texts, "["+oneLine(part.Type)+"]")
		}
	}
	return strings.Join(texts, "\n")
}

// rawText is a JSON string's value, nothing for null, and any other value as
// its own JSON.
func rawText(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	if raw[0] == '"' {
		return jsonString(raw)
	}
	return string(raw)
}

var _ io.Writer = (*toolLogTap)(nil)
