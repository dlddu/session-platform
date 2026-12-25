package main

import (
	"encoding/json"
	"io"
	"strings"
)

// claudeMonitorProjector is the Claude projector for a manager's monitor lane.
// The text is claudeStreamProjector's; on top of it this one does what the
// Codex projector does for the same lane — shows each tool call by name, and
// records the turn's events (AC-N16) and worker receipts (AC-N18). Without the
// receipts the monitor could hand work out and never collect a result.
type claudeMonitorProjector struct {
	*claudeStreamProjector
	turnEventRecorder
	steer *steerDesk
	// calls are this turn's tool calls still waiting for their result.
	calls map[string]claudeToolCall
}

type claudeToolCall struct {
	server, tool string
	arguments    json.RawMessage
}

func newClaudeToolCall(block claudeContentBlock) claudeToolCall {
	call := claudeToolCall{tool: block.Name, arguments: block.Input}
	if rest, ok := strings.CutPrefix(block.Name, "mcp__"); ok {
		if server, tool, ok := strings.Cut(rest, "__"); ok {
			call.server, call.tool = server, tool
		}
	}
	return call
}

var _ turnRecorder = (*claudeMonitorProjector)(nil)

func newClaudeMonitorProjector(dst io.Writer) *claudeMonitorProjector {
	p := &claudeMonitorProjector{claudeStreamProjector: newClaudeStreamProjector(dst), calls: map[string]claudeToolCall{}}
	p.observe = p.observeRecord
	return p
}

func (p *claudeMonitorProjector) hearSteerReplies(desk *steerDesk) { p.steer = desk }

// claudeMessageRecord is an SDK assistant or user message. ToolUseResult is the
// tool's own result before the CLI shortened it for the model, so a receipt is
// read from it when it is there.
type claudeMessageRecord struct {
	Parent  *string `json:"parent_tool_use_id"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	ToolUseResult json.RawMessage `json:"tool_use_result"`
}

type claudeContentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

func (p *claudeMonitorProjector) observeRecord(recordType string, line []byte) (bool, error) {
	switch recordType {
	case codexSteerType:
		// A protocol line for the platform, not a line of the conversation.
		routeSteerReply(p.steer, line)
		return true, nil
	case "assistant", "user":
	default:
		return false, nil
	}
	var record claudeMessageRecord
	var blocks []claudeContentBlock
	if json.Unmarshal(line, &record) != nil || record.Parent != nil || json.Unmarshal(record.Message.Content, &blocks) != nil {
		return true, nil
	}
	for _, block := range blocks {
		var err error
		switch {
		case recordType == "assistant" && block.Type == "text":
			// Its text already reached the conversation as it streamed.
			p.publishMessage(block.Text)
		case recordType == "assistant" && block.Type == "tool_use":
			err = p.toolStarted(block)
		case recordType == "user" && block.Type == "tool_result":
			raw := record.ToolUseResult
			if len(blocks) != 1 {
				raw = nil
			}
			err = p.toolFinished(block, raw)
		}
		if err != nil {
			return true, err
		}
	}
	return true, nil
}

func (p *claudeMonitorProjector) toolStarted(block claudeContentBlock) error {
	call := newClaudeToolCall(block)
	if block.ID != "" && len(p.calls) < turnTicketsKept {
		p.calls[block.ID] = call
	}
	p.workerToolEvent("item.started", call.item(block.ID, nil, false))
	p.publishTool(call.name(), turnPublicToolStarted)
	return p.writeToolLine("· " + call.name())
}

func (p *claudeMonitorProjector) toolFinished(block claudeContentBlock, raw json.RawMessage) error {
	call, ok := p.calls[block.ToolUseID]
	if !ok {
		return nil
	}
	delete(p.calls, block.ToolUseID)
	p.workerToolEvent("item.completed", call.item(block.ToolUseID, claudeToolResult(raw, block.Content, call.server), block.IsError))
	if !block.IsError {
		return nil
	}
	// The name and the status alone, for the reason the Codex projector gives:
	// an error's text can quote the call.
	p.publishTool(call.name(), turnPublicToolFailed)
	message := oneLine(claudeResultText(block.Content))
	if message == "" {
		message = "failed"
	}
	return p.writeToolLine("error: " + call.name() + ": " + message)
}

func (p *claudeMonitorProjector) writeToolLine(line string) error {
	if err := p.finishMessage(); err != nil {
		return err
	}
	_, err := io.WriteString(p.dst, line+"\n")
	return err
}

func (c claudeToolCall) name() string {
	if c.server == "" {
		return oneLine(c.tool)
	}
	return oneLine(c.server) + "." + oneLine(c.tool)
}

// item is the call in the shape the worker receipts are read from.
func (c claudeToolCall) item(id string, result json.RawMessage, failed bool) codexStreamItem {
	status := `"completed"`
	if failed {
		status = `"failed"`
	}
	server, _ := json.Marshal(c.server)
	tool, _ := json.Marshal(c.tool)
	return codexStreamItem{ID: id, Server: server, Tool: tool, Arguments: c.arguments, Result: result, Status: json.RawMessage(status)}
}

type claudeResultPart struct {
	Type     string                `json:"type"`
	Text     string                `json:"text,omitempty"`
	Resource *claudeResultResource `json:"resource,omitempty"`
}

type claudeResultResource struct {
	Text string `json:"text"`
}

// claudeToolResult rebuilds an MCP tool result from what the CLI reports: a
// list of text parts, or {content, structuredContent} when the server returned
// structured content. The CLI flattens an embedded resource into a text part
// behind a "[Resource from <server> at <uri>] " label; the K3s MCP returns its
// session pages that way, so the label is taken off and the part made a
// resource again.
func claudeToolResult(raw, shown json.RawMessage, server string) json.RawMessage {
	var structured struct {
		StructuredContent json.RawMessage `json:"structuredContent"`
	}
	result := struct {
		Structured json.RawMessage    `json:"structured_content,omitempty"`
		Content    []claudeResultPart `json:"content"`
	}{}
	if json.Unmarshal(raw, &structured) == nil && len(structured.StructuredContent) > 0 {
		result.Structured = structured.StructuredContent
	} else if json.Unmarshal(raw, &result.Content) != nil || len(result.Content) == 0 {
		result.Content = nil
		if json.Unmarshal(shown, &result.Content) != nil {
			result.Content = []claudeResultPart{{Type: "text", Text: jsonString(shown)}}
		}
	}
	for i, part := range result.Content {
		rest, ok := strings.CutPrefix(part.Text, "[Resource from "+server+" at ")
		if part.Type != "text" || !ok {
			continue
		}
		if _, body, ok := strings.Cut(rest, "] "); ok {
			result.Content[i] = claudeResultPart{Type: "resource", Resource: &claudeResultResource{Text: body}}
		}
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil
	}
	return encoded
}

func claudeResultText(content json.RawMessage) string {
	if text := jsonString(content); text != "" {
		return text
	}
	var parts []claudeResultPart
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	texts := make([]string, 0, len(parts))
	for _, part := range parts {
		texts = append(texts, part.Text)
	}
	return strings.Join(texts, " ")
}
