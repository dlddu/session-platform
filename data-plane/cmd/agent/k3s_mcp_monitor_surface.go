// What a manager's monitor lane is offered of the K3s MCP (AC-J6's monitor
// exception).
//
// The monitor lane runs unattended: it watches the work on its own clock while
// the parent lane is the conversation a person is actually reading (AC-N11).
// Every codex sidecar is given the allow-all tool policy, so the K3s MCP's own
// approval gate is the only place a person stands between this agent and the
// cluster (k3s_mcp_tool_deny.go, AC-J6) — and codex approves its own tool calls
// (`default_tools_approval_mode = "approve"`, codex_config.go). An unattended
// lane calling a gated tool therefore does not stop; it wakes the owner with an
// approval request nobody asked for.
//
// So the tools that always need that approval are taken off the monitor lane's
// surface. Two rules, and the difference between them is the whole point:
//
//   - A tool that always needs approval is dropped from tools/list and refused
//     in tools/call. Not being offered it is a better way to learn the rule
//     than being refused on every attempt, and the refusal stays for a client
//     holding an older list — a list is a hint and a guard is a guarantee
//     (session_db_mcp.go).
//   - A tool that needs approval only for some arguments stays on the surface
//     and only the gated arguments are refused. tools/list can hide a tool but
//     cannot hide one kind from it, so dropping these would take Pod status,
//     container logs and watching a rollout go Ready with them — which is most
//     of what monitoring is.
//
// This narrowing never widens anything. It is a subset of the server's own
// policy, never a superset: it can refuse more than the gate would ask about,
// never less, and it adds no second gate of its own (k3s_mcp_proxy.go). So an
// argument this code cannot read is forwarded rather than guessed at — the
// server still holds the line behind it.
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// k3sMCPMonitorDeniedTools are the K3s MCP tools whose every call needs a
// person's approval, as the server's own tool descriptions say ("필수 — 이
// 도구의 호출은 언제나 사람의 승인을 거친다"). resource_proxy is here rather
// than among the argument-gated tools because its gate covers every method,
// GET included.
var k3sMCPMonitorDeniedTools = []string{
	"resource_attach",
	"resource_create",
	"resource_delete",
	"resource_delete_collection",
	"resource_exec",
	"resource_patch",
	"resource_port_forward",
	"resource_proxy",
	"resource_update",
}

// k3sMCPSessionDeleteTool needs nobody's approval, and is off the monitor's
// surface for another reason: it deletes any session by id without asking
// whether another task uses it or a turn is running. The monitor has a deletion
// that asks (session_work_session_cleanup.go), and that one reaches the K3s MCP
// at the plain address, not through this lane.
const k3sMCPSessionDeleteTool = "session_delete"

// k3sMCPMonitorKindGatedTools are the reads whose gate depends on what is being
// read: the server asks for approval only for a sensitive kind. They stay on
// the monitor lane's surface, because they are how a monitor sees a Pod's
// status, reads a container's log (subresource=log) and waits for a rollout.
var k3sMCPMonitorKindGatedTools = []string{
	"resource_get",
	"resource_watch",
}

// k3sMCPMonitorSensitiveKinds is what the monitor lane does not read. It is
// written as this lane's own rule rather than as a copy of the server's
// sensitivity list, so that a kind the server starts gating later cannot make
// this line false: the worst case is a call forwarded to a gate that holds.
var k3sMCPMonitorSensitiveKinds = []string{"Secret"}

// maxK3SMCPListResponse bounds what the list filter buffers. A tools/list
// answer is one JSON-RPC response carrying every tool's input schema — tens of
// kilobytes — so anything near this cap is not a tool list, and the filter
// stops buffering and streams it through rather than growing.
const maxK3SMCPListResponse = 4 << 20

// narrowK3SMCPToMonitor is the monitor lane's view of the K3s MCP: the guard in
// front of tools/call, and the filter over what a tools/list answer says.
//
// A body that does not parse is refused rather than forwarded, as in the tool
// policy filter beside this (k3s_mcp_tool_deny.go): what the upstream would
// make of it is exactly what this code cannot see.
func narrowK3SMCPToMonitor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxK3SMCPRequestBody+1))
		if err != nil {
			http.Error(w, "k3s mcp request body could not be read", http.StatusBadRequest)
			return
		}
		if len(body) > maxK3SMCPRequestBody {
			http.Error(w, "k3s mcp request body is too large", http.StatusRequestEntityTooLarge)
			return
		}
		messages, batch, err := decodeK3SMCPRequest(body)
		if err != nil {
			http.Error(w, "k3s mcp request is not a JSON-RPC message", http.StatusBadRequest)
			return
		}
		listing := false
		for _, message := range messages {
			if message.Method == k3sMCPToolsListMethod {
				listing = true
			}
			name, arguments, err := k3sMCPCalledToolWithArguments(message)
			if err != nil {
				http.Error(w, "k3s mcp tools/call has malformed params", http.StatusBadRequest)
				return
			}
			refusal := k3sMCPMonitorRefusal(name, arguments)
			if refusal == "" {
				continue
			}
			if batch {
				// One HTTP answer cannot refuse one message of a batch and
				// forward the rest, so the batch is refused whole — the same
				// choice the tool policy filter makes.
				http.Error(w, refusal, http.StatusForbidden)
				return
			}
			writeK3SMCPDeniedReason(w, message.ID, refusal)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		if !listing || batch {
			next.ServeHTTP(w, r)
			return
		}
		filter := &k3sMCPListFilter{dst: w}
		next.ServeHTTP(filter, r)
		filter.finish()
	})
}

// k3sMCPMonitorRefusal is why the monitor lane may not make this call, or ""
// when it may. An empty name is not a tools/call at all.
func k3sMCPMonitorRefusal(name string, arguments json.RawMessage) string {
	if name == "" {
		return ""
	}
	if containsString(k3sMCPMonitorDeniedTools, name) {
		return name + " always needs a person's approval on the K3s MCP, and this manager's monitor lane runs " +
			"unattended — calling it would raise an approval request in front of someone who did not ask for one. " +
			"The monitor watches the work and owns the records; a change to the cluster belongs to the lane a " +
			"person is reading. Record what is needed and let the parent lane put it to them"
	}
	if name == k3sMCPSessionDeleteTool {
		return name + " deletes a session without checking who still uses it, so this manager's monitor lane does not " +
			"call it. Delete a finished task's session with " + sessionCleanupDeleteTool + " on the work database, which " +
			"checks first. A session no task names is for a person to decide: report it instead"
	}
	if !containsString(k3sMCPMonitorKindGatedTools, name) {
		return ""
	}
	kind, ok := k3sMCPCalledKind(arguments)
	if !ok || !k3sMCPMonitorSensitiveKind(kind) {
		// Everything else these two read stays open, which is the point of
		// keeping them on the surface: Pod status, container logs, the events
		// of a rollout going Ready. An argument this code could not read is
		// forwarded, because the server's gate is still behind it.
		return ""
	}
	return name + " on " + kind + " needs a person's approval on the K3s MCP, and this manager's monitor lane runs " +
		"unattended. This lane does not read " + kind + "; every other kind " + name + " reads — Pod status, " +
		"container logs, a rollout's events — is open to it"
}

func k3sMCPMonitorHides(name string) bool {
	return name == k3sMCPSessionDeleteTool || containsString(k3sMCPMonitorDeniedTools, name)
}

func k3sMCPMonitorSensitiveKind(kind string) bool {
	kind = strings.TrimSpace(kind)
	for _, sensitive := range k3sMCPMonitorSensitiveKinds {
		if strings.EqualFold(kind, sensitive) {
			return true
		}
	}
	return false
}

// k3sMCPCalledKind is the kind a tools/call names, and whether it could be
// read at all. Unreadable arguments are not treated as a missing kind: the
// caller forwards them, and conflating the two would turn a malformed call into
// a silent pass that looked deliberate.
func k3sMCPCalledKind(arguments json.RawMessage) (string, bool) {
	if len(arguments) == 0 {
		return "", false
	}
	var args struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(arguments, &args); err != nil {
		return "", false
	}
	return args.Kind, true
}

// k3sMCPListFilter buffers a tools/list answer so the narrowed names can be
// taken out of it before the lane sees it. It is deliberately not an
// http.Flusher pass-through and offers no Unwrap: a flush that reached the real
// writer would commit the unfiltered body, which is the one thing it must not
// do.
//
// Buffering is bounded. Past the cap the filter gives up, writes what it has
// and streams the rest, so a response that is not a tool list cannot grow in
// memory. Giving up means the lane sees the full list — which is safe, because
// the guard in front of tools/call is what actually holds.
type k3sMCPListFilter struct {
	dst         http.ResponseWriter
	status      int
	body        bytes.Buffer
	passthrough bool
	committed   bool
}

func (f *k3sMCPListFilter) Header() http.Header { return f.dst.Header() }

func (f *k3sMCPListFilter) WriteHeader(status int) { f.status = status }

func (f *k3sMCPListFilter) Write(p []byte) (int, error) {
	if f.passthrough {
		return f.dst.Write(p)
	}
	if f.body.Len()+len(p) > maxK3SMCPListResponse {
		f.commit()
		buffered := f.body.Bytes()
		f.passthrough = true
		if len(buffered) > 0 {
			if _, err := f.dst.Write(buffered); err != nil {
				return 0, err
			}
			f.body.Reset()
		}
		return f.dst.Write(p)
	}
	return f.body.Write(p)
}

// Flush is a no-op while the answer is being buffered. The interface is
// implemented so a streaming copy upstream of this writer behaves normally; it
// must not move bytes, or the filter would have nothing left to filter.
func (f *k3sMCPListFilter) Flush() {
	if !f.passthrough {
		return
	}
	if flusher, ok := f.dst.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (f *k3sMCPListFilter) commit() {
	if f.committed {
		return
	}
	f.committed = true
	status := f.status
	if status == 0 {
		status = http.StatusOK
	}
	f.dst.WriteHeader(status)
}

// finish writes the answer, filtered when it was one this filter understands.
// It is called once the handler behind the filter has returned.
func (f *k3sMCPListFilter) finish() {
	if f.passthrough {
		f.commit()
		return
	}
	body := f.body.Bytes()
	if f.status == 0 || f.status == http.StatusOK {
		if filtered, ok := filterK3SMCPToolList(body, k3sMCPEventStream(f.dst.Header())); ok {
			body = filtered
		}
	}
	// Only shrinking is possible here, but a stale Content-Length would make
	// the answer unreadable rather than merely longer than it says.
	if f.dst.Header().Get("Content-Length") != "" {
		f.dst.Header().Set("Content-Length", strconv.Itoa(len(body)))
	}
	f.commit()
	if len(body) > 0 {
		_, _ = f.dst.Write(body)
	}
}

func k3sMCPEventStream(header http.Header) bool {
	mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type"))
	return err == nil && strings.EqualFold(mediaType, "text/event-stream")
}

// filterK3SMCPToolList takes the narrowed tools out of a tools/list answer and
// reports whether it changed anything. An answer it does not understand is left
// alone: an empty or broken list reads as "this server has no tools", which
// hides the whole surface instead of nine names of it.
func filterK3SMCPToolList(body []byte, eventStream bool) ([]byte, bool) {
	if !eventStream {
		return filterK3SMCPToolListPayload(body)
	}
	// MCP's Streamable HTTP may answer a POST with an SSE stream. Only the
	// payload of a data line can hold the response; every other byte —
	// event/id lines, blank lines, the line endings themselves — is passed
	// through exactly as it arrived.
	lines := bytes.SplitAfter(body, []byte("\n"))
	out := make([]byte, 0, len(body))
	changed := false
	for _, line := range lines {
		payload, prefix, ending, ok := splitK3SMCPDataLine(line)
		if !ok {
			out = append(out, line...)
			continue
		}
		filtered, didFilter := filterK3SMCPToolListPayload(payload)
		if !didFilter {
			out = append(out, line...)
			continue
		}
		changed = true
		out = append(out, prefix...)
		out = append(out, filtered...)
		out = append(out, ending...)
	}
	if !changed {
		return nil, false
	}
	return out, true
}

// splitK3SMCPDataLine takes an SSE line apart into the `data:` prefix, the
// payload, and whatever ended the line, so a rewritten payload can be put back
// without changing the framing around it.
func splitK3SMCPDataLine(line []byte) (payload, prefix, ending []byte, ok bool) {
	const field = "data:"
	if !bytes.HasPrefix(line, []byte(field)) {
		return nil, nil, nil, false
	}
	ending = nil
	rest := line[len(field):]
	for _, terminator := range []string{"\r\n", "\n"} {
		if bytes.HasSuffix(rest, []byte(terminator)) {
			ending = rest[len(rest)-len(terminator):]
			rest = rest[:len(rest)-len(terminator)]
			break
		}
	}
	// A single optional space after the colon belongs to the framing, not to
	// the payload.
	prefix = line[:len(field)]
	if bytes.HasPrefix(rest, []byte(" ")) {
		prefix = line[:len(field)+1]
		rest = rest[1:]
	}
	return rest, prefix, ending, true
}

// filterK3SMCPToolListPayload rewrites one JSON-RPC response. Each surviving
// tool is carried over as the bytes it arrived as, so no input schema is
// re-rendered on the way through.
func filterK3SMCPToolListPayload(payload []byte) ([]byte, bool) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return nil, false
	}
	rawResult, ok := envelope["result"]
	if !ok {
		return nil, false
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(rawResult, &result); err != nil {
		return nil, false
	}
	rawTools, ok := result["tools"]
	if !ok {
		return nil, false
	}
	var tools []json.RawMessage
	if err := json.Unmarshal(rawTools, &tools); err != nil {
		return nil, false
	}
	kept := make([]json.RawMessage, 0, len(tools))
	dropped := false
	for _, tool := range tools {
		var named struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(tool, &named); err == nil && k3sMCPMonitorHides(named.Name) {
			dropped = true
			continue
		}
		kept = append(kept, tool)
	}
	if !dropped {
		return nil, false
	}
	keptTools, err := json.Marshal(kept)
	if err != nil {
		return nil, false
	}
	result["tools"] = keptTools
	newResult, err := json.Marshal(result)
	if err != nil {
		return nil, false
	}
	envelope["result"] = newResult
	filtered, err := json.Marshal(envelope)
	if err != nil {
		return nil, false
	}
	return filtered, true
}
