// Package agent contains the control plane's workload I/O and archive client
// for a session pod's data plane agent, plus its HTTP implementation.
// It is deliberately separate from the k8s.PodOrchestrator port: the
// orchestrator owns the pod *lifecycle* (start/stop/reach), while this client
// moves workload input/output (AC-D2/D3, AC-E2/E3) once the session is active.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

const checkpointIDHeader = "X-Session-Checkpoint-ID"

// Client is the workload I/O port onto a session's data plane agent, addressed by
// pod name (the only pod handle sessions store).
//
// AC mapping:
//   - Write → AC-D2/AC-E2: shell stdin or an asynchronously accepted prompt.
//   - Read  → AC-D3/AC-E3: output after offset plus nextOffset; offset 0
//     replays the full history and reads are non-consuming.
//   - Stream → the same append-only output as resumable SSE events.
//   - RefreshPlugins → AC-J7: the agent fetches its platform plugins again.
type Client interface {
	Write(ctx context.Context, pod, payload string) error
	Read(ctx context.Context, pod string, offset int64) (payload string, nextOffset int64, err error)
	Stream(ctx context.Context, pod string, offset int64) (io.ReadCloser, error)
	RefreshPlugins(ctx context.Context, pod string) (session.PluginChanges, error)
}

// pluginRefreshTimeout bounds one refresh: the sidecar's clone timeout plus
// the agent's sync.
const pluginRefreshTimeout = 3 * time.Minute

// HTTPClient is the real Client: it resolves the pod's current IP through the
// Kubernetes API on every call (pod IPs are not stable across restore, and
// sessions store only the pod name) and talks plain HTTP to the agent.
type HTTPClient struct {
	client    kubernetes.Interface
	namespace string
	port      int
	http      *http.Client
	// stream is used for /checkpoint and /restore, whose bodies are whole
	// checkpoint archives — bounded by the request context, not the short shell
	// I/O timeout on http.
	stream *http.Client
}

var _ Client = (*HTTPClient)(nil)

// HTTPOption customises an HTTPClient.
type HTTPOption func(*HTTPClient)

// WithPort overrides the agent port (tests point it at a local httptest agent).
func WithPort(port int) HTTPOption {
	return func(c *HTTPClient) {
		if port > 0 {
			c.port = port
		}
	}
}

// NewHTTPClient builds a Client that resolves pods in the given namespace.
func NewHTTPClient(client kubernetes.Interface, namespace string, opts ...HTTPOption) *HTTPClient {
	c := &HTTPClient{
		client:    client,
		namespace: namespace,
		port:      k8s.AgentPort,
		http:      &http.Client{Timeout: 30 * time.Second},
		stream:    &http.Client{}, // no overall timeout: archive transfers are ctx-bounded
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// CheckpointWithGeneration starts an archive checkpoint under a control-plane
// owned generation. Persisting that generation before this call lets a restarted
// control plane abort the exact admission barrier without trusting a stale ID.
// See archive.AgentCheckpointClient.
func (c *HTTPClient) CheckpointWithGeneration(ctx context.Context, pod, generation string) (io.ReadCloser, string, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/checkpoint", nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set(checkpointIDHeader, generation)
	if ctx.Value(idlePairKey{}) != nil {
		req.Header.Set("X-Session-Idle-Pair", "required")
	}
	resp, err := c.stream.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("checkpoint session pod %s: %w", pod, err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		return nil, "", fmt.Errorf("checkpoint session pod %s: agent returned %d: %s", pod, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return resp.Body, resp.Header.Get(checkpointIDHeader), nil
}

// AbortCheckpoint reopens a session agent after its archive was streamed but
// durable storage or pod reclamation failed. The data plane endpoint is
// idempotent.
func (c *HTTPClient) AbortCheckpoint(ctx context.Context, pod, checkpointID string) error {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/checkpoint/abort", nil)
	if err != nil {
		return err
	}
	req.Header.Set(checkpointIDHeader, checkpointID)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("abort checkpoint for session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf(
			"abort checkpoint for session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)),
		)
	}
	return nil
}

// Restore streams a workload archive to a restore-target pod, whose agent
// unpacks the filesystem state for its workload type.
func (c *HTTPClient) Restore(ctx context.Context, pod string, archive io.Reader) error {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/restore", archive)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-tar")
	resp, err := c.stream.Do(req)
	if err != nil {
		return fmt.Errorf("restore into session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("restore into session pod %s: agent returned %d: %s", pod, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// resolve looks up the pod's current IP. A missing or IP-less pod is an
// internal inconsistency for an activated session (activate proved the shell
// reachable), so it surfaces as a plain error — not a domain not-found.
func (c *HTTPClient) resolve(ctx context.Context, pod string) (string, error) {
	// Spanned apart from the call it precedes: every hop onto a session pod
	// pays this apiserver read first, and folded into the hop it looks like the
	// session pod was slow to answer when the wait was for the pod's address.
	_, span := observability.StartSpan(ctx, "pod.resolve", observability.SpanKindClient)
	defer span.End()
	span.SetAttr("k8s.pod.name", pod)
	p, err := c.client.CoreV1().Pods(c.namespace).Get(ctx, pod, metav1.GetOptions{})
	if err != nil {
		span.Fail(err)
		return "", fmt.Errorf("resolve session pod %s/%s: %w", c.namespace, pod, err)
	}
	if uid, ok := ctx.Value(idlePairKey{}).(string); ok && uid != string(p.UID) {
		return "", fmt.Errorf("source pod changed before checkpoint")
	}
	if p.Status.Phase != corev1.PodRunning || p.Status.PodIP == "" {
		err := fmt.Errorf("session pod %s/%s is not running with an IP (phase=%s)", c.namespace, pod, p.Status.Phase)
		span.Fail(err)
		return "", err
	}
	return p.Status.PodIP, nil
}

func (c *HTTPClient) baseURL(ip string) string {
	return "http://" + net.JoinHostPort(ip, strconv.Itoa(c.port))
}

// Write forwards shell stdin or a Claude prompt to the agent (AC-D2/AC-E2).
func (c *HTTPClient) Write(ctx context.Context, pod, payload string) error {
	return c.write(ctx, pod, "", payload, nil)
}

// personMessageHeader tells the agent the message is the person's own (the
// agent's name for it is in data-plane/cmd/agent/person_messages.go).
const personMessageHeader = "X-Session-Person-Message"

// write is one /write call. The body is the raw payload either way; query
// carries what the caller chose for the turn it queues.
func (c *HTTPClient) write(ctx context.Context, pod, prefix, payload string, query url.Values) error {
	_, err := c.writeQueued(ctx, pod, prefix, payload, query, false)
	return err
}

func (c *HTTPClient) WriteQueued(ctx context.Context, pod, payload string, opts session.WriteOptions) (session.TurnAcceptance, error) {
	prefix, err := lanePathPrefix(opts.Lane)
	if err != nil {
		return session.TurnAcceptance{}, err
	}
	query := url.Values{}
	if opts.ToolApprovals {
		query.Set(ToolApprovalsParam, "true")
	}
	if opts.TurnKey != "" {
		query.Set(turnKeyParam, opts.TurnKey)
	}
	// Repeated rather than joined: a digest is 64 hex characters the pod minted,
	// and one parameter per attachment keeps any separator out of the value.
	for _, digest := range opts.Attachments {
		query.Add(attachmentParam, digest)
	}
	return c.writeQueued(ctx, pod, prefix, payload, query, opts.FromPerson)
}

func (c *HTTPClient) writeQueued(ctx context.Context, pod, prefix, payload string, query url.Values, fromPerson bool) (session.TurnAcceptance, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.TurnAcceptance{}, err
	}
	target := c.baseURL(ip) + prefix + "/write"
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(payload))
	if err != nil {
		return session.TurnAcceptance{}, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	if fromPerson {
		req.Header.Set(personMessageHeader, "true")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return session.TurnAcceptance{}, fmt.Errorf("write to session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		message := strings.TrimSpace(string(body))
		switch resp.StatusCode {
		case http.StatusUnprocessableEntity:
			return session.TurnAcceptance{}, fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
		case http.StatusTooManyRequests:
			return session.TurnAcceptance{}, fmt.Errorf("write to session pod %s: %w: %s", pod, session.ErrWorkloadQueueFull, message)
		case http.StatusRequestEntityTooLarge:
			return session.TurnAcceptance{}, fmt.Errorf("write to session pod %s: %w: %s", pod, session.ErrWorkloadPromptTooLarge, message)
		case http.StatusInsufficientStorage:
			return session.TurnAcceptance{}, fmt.Errorf("write to session pod %s: %w: %s", pod, session.ErrWorkloadOutputFull, message)
		default:
			return session.TurnAcceptance{}, fmt.Errorf("write to session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
		}
	}
	var receipt session.TurnAcceptance
	// Acceptance already succeeded. Older agents return no receipt.
	if err := json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&receipt); err != nil || receipt.Ticket == "" {
		return session.TurnAcceptance{}, nil
	}
	return receipt, nil
}

// RefreshPlugins asks the agent to fetch its platform plugins again (AC-J7).
func (c *HTTPClient) RefreshPlugins(ctx context.Context, pod string) (session.PluginChanges, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.PluginChanges{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, pluginRefreshTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/plugins/refresh", nil)
	if err != nil {
		return session.PluginChanges{}, err
	}
	resp, err := c.stream.Do(req)
	if err != nil {
		return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		message := strings.TrimSpace(string(body))
		switch resp.StatusCode {
		case http.StatusConflict:
			return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: %w: %s", pod, session.ErrWorkloadBusy, message)
		case http.StatusBadGateway:
			return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: %w: %s", pod, session.ErrPluginRefreshFailed, message)
		case http.StatusNotFound:
			return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: %w: %s", pod, session.ErrInvalidState, message)
		default:
			return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
		}
	}
	var changes session.PluginChanges
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&changes); err != nil {
		return session.PluginChanges{}, fmt.Errorf("refresh plugins in session pod %s: decode: %w", pod, err)
	}
	return changes, nil
}

// githubCredentialsTimeout outlasts the agent's own wait on the K3s MCP,
// which may hold the call for its own approval.
// attachmentTimeout bounds one image upload. It is generous because the bytes
// cross two hops (caller to control plane, control plane to pod) and a 10 MiB
// photo on a slow link is a normal case, not a stuck one.
const attachmentTimeout = 5 * time.Minute

// UploadAttachment streams one image to the session pod, which validates and
// stores it (AC-J5). The body is passed straight through: the control plane
// does not buffer the whole photo, and the answer is metadata only.
func (c *HTTPClient) UploadAttachment(ctx context.Context, pod string, body io.Reader) (session.Attachment, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.Attachment{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, attachmentTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/attachments", body)
	if err != nil {
		return session.Attachment{}, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := c.stream.Do(req)
	if err != nil {
		return session.Attachment{}, fmt.Errorf("upload an attachment to session pod %s: %w", pod, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return session.Attachment{}, attachmentError(resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	var out session.Attachment
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&out); err != nil {
		return session.Attachment{}, fmt.Errorf("decode the attachment answer: %w", err)
	}
	return out, nil
}

// attachmentError keeps the pod's reason and maps it to an error the API layer
// already knows how to answer with, so "unsupported format" and "too large"
// reach the caller as those and not as a bare 502.
func attachmentError(status int, detail string) error {
	if detail == "" {
		detail = http.StatusText(status)
	}
	switch status {
	case http.StatusUnsupportedMediaType, http.StatusRequestEntityTooLarge,
		http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusNotFound:
		return fmt.Errorf("%w: %s", session.ErrInvalidState, detail)
	case http.StatusServiceUnavailable:
		return fmt.Errorf("%w: %s", session.ErrAttachmentsUnsupported, detail)
	default:
		return fmt.Errorf("session pod refused the attachment (%d): %s", status, detail)
	}
}

const githubCredentialsTimeout = 16 * time.Minute

// InstallGitHubCredentials asks the agent to issue a GitHub token through its
// own K3s MCP sidecar and install it for the session's git and gh (AC-E10).
// The answer carries the token's metadata, never the token. Like
// PendingQuestions it is an optional capability, not part of Client.
func (c *HTTPClient) InstallGitHubCredentials(ctx context.Context, pod string, in session.GitHubCredentialsRequest) (session.GitHubCredentials, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.GitHubCredentials{}, err
	}
	body, err := json.Marshal(in)
	if err != nil {
		return session.GitHubCredentials{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, githubCredentialsTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+"/github-credentials", bytes.NewReader(body))
	if err != nil {
		return session.GitHubCredentials{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.stream.Do(req)
	if err != nil {
		return session.GitHubCredentials{}, fmt.Errorf("install GitHub credentials in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		message := strings.TrimSpace(string(raw))
		switch resp.StatusCode {
		case http.StatusBadRequest:
			return session.GitHubCredentials{}, fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
		case http.StatusNotFound:
			return session.GitHubCredentials{}, fmt.Errorf("%w: %s", session.ErrInvalidState, message)
		case http.StatusServiceUnavailable:
			return session.GitHubCredentials{}, fmt.Errorf("%w: %s", session.ErrGitHubCredentialsUnavailable, message)
		case http.StatusBadGateway:
			return session.GitHubCredentials{}, fmt.Errorf("%w: %s", session.ErrGitHubCredentialsFailed, message)
		default:
			return session.GitHubCredentials{}, fmt.Errorf("install GitHub credentials in session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
		}
	}
	var out session.GitHubCredentials
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return session.GitHubCredentials{}, fmt.Errorf("install GitHub credentials in session pod %s: decode: %w", pod, err)
	}
	return out, nil
}

// ToolApprovalsParam is the agent's /write query parameter for a turn whose
// tool calls wait for the session owner's decision (AC-E2). Keep in sync with
// data-plane/cmd/agent (claudeToolApprovalsParam).
const ToolApprovalsParam = "toolApprovals"

const turnKeyParam = "turnKey"

// attachmentParam is the agent's /write query parameter naming one image this
// turn shows the model (AC-J5). Keep in sync with data-plane/cmd/agent
// (the "attachment" parameter attachmentsChosen reads).
const attachmentParam = "attachment"

// WriteWithToolApprovals queues one prompt whose turn puts every tool call the
// platform policy allows to the session owner (AC-E2). Like PendingQuestions
// it is an optional capability, not part of the Client interface.
func (c *HTTPClient) WriteWithToolApprovals(ctx context.Context, pod, payload string) error {
	return c.write(ctx, pod, "", payload, url.Values{ToolApprovalsParam: {"true"}})
}

// PendingToolApprovals lists the tool calls a claude-code turn put to the
// session owner, with the epoch of the run that put them up (AC-E2).
func (c *HTTPClient) PendingToolApprovals(ctx context.Context, pod string) (session.ToolApprovalPage, error) {
	page := session.ToolApprovalPage{Approvals: []session.PendingToolApproval{}}
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return page, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/approvals", nil)
	if err != nil {
		return page, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return page, fmt.Errorf("list tool approvals in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return page, fmt.Errorf("list tool approvals in session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&page); err != nil {
		return session.ToolApprovalPage{Approvals: []session.PendingToolApproval{}},
			fmt.Errorf("list tool approvals in session pod %s: decode: %w", pod, err)
	}
	if page.Approvals == nil {
		page.Approvals = []session.PendingToolApproval{}
	}
	return page, nil
}

// DecideToolApproval relays the owner's decision to the turn waiting on it
// (AC-E2). The agent binds the decision to the call it names, so a refusal
// here is a decision that does not match what the turn is waiting on.
func (c *HTTPClient) DecideToolApproval(ctx context.Context, pod, approvalID string, decision session.ToolApprovalDecision) error {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return err
	}
	body, err := json.Marshal(decision)
	if err != nil {
		return err
	}
	target := c.baseURL(ip) + "/approvals/" + url.PathEscape(approvalID) + "/decide"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("decide tool approval in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	message := strings.TrimSpace(string(detail))
	switch resp.StatusCode {
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", session.ErrToolApprovalStale, message)
	case http.StatusForbidden, http.StatusNotFound:
		return fmt.Errorf("%w: %s", session.ErrToolApprovalNotFound, message)
	default:
		return fmt.Errorf("decide tool approval in session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
	}
}

// Steer hands a message to the session's running turn (AC-J9). It is an
// optional capability, not part of the Client interface: only the Codex
// workloads' agent takes it. The answer distinguishes a message the turn
// took (applied) from one that never reached it, so the caller can queue a
// rejected message behind the turn instead of calling it delivered.
func (c *HTTPClient) Steer(ctx context.Context, pod string, steer session.SteerRequest) (session.Steered, error) {
	// Which lane's /steer to reach. The parent lane is the agent's own path, so
	// a message that names no lane takes exactly the request it did before the
	// pair existed; the monitor lane is the same route under its prefix, which
	// the agent already serves (managerLanePaths).
	prefix, err := lanePathPrefix(steer.Lane)
	if err != nil {
		return session.Steered{}, err
	}
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.Steered{}, err
	}
	// The receipt travels only when there is one. An agent that predates
	// targeting ignores the field; one that has it refuses rather than reaching
	// a request the caller did not name.
	payload := map[string]any{"text": steer.Text}
	if steer.Targeted() {
		payload["ticket"] = steer.Ticket
		if steer.Seq != 0 {
			payload["seq"] = steer.Seq
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return session.Steered{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL(ip)+prefix+"/steer", strings.NewReader(string(body)))
	if err != nil {
		return session.Steered{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if steer.FromPerson {
		req.Header.Set(personMessageHeader, "true")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return session.Steered{}, fmt.Errorf("steer session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var wire steerWire
	switch resp.StatusCode {
	case http.StatusOK:
		if err := json.Unmarshal(raw, &wire); err != nil {
			return session.Steered{}, fmt.Errorf("steer session pod %s: decode: %w", pod, err)
		}
		return wire.steered(), nil
	case http.StatusConflict:
		// Either no turn is running, the request named is not the running turn,
		// or codex refused the message. All are rejections the caller acts on,
		// not transport errors. A pod too old to answer in JSON gives a line.
		if json.Unmarshal(raw, &wire) == nil && wire.Status != "" {
			return wire.steered(), nil
		}
		return session.Steered{Status: "rejected", Reason: strings.TrimSpace(string(raw))}, nil
	case http.StatusBadRequest:
		return session.Steered{}, fmt.Errorf("%w: %s", session.ErrInvalidInput, strings.TrimSpace(string(raw)))
	default:
		return session.Steered{}, fmt.Errorf("steer session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
}

// steerWire is the agent's own answer to a steer. It is spelt out rather than
// decoded straight into session.Steered because the two spellings differ — the
// agent writes the pod's snake_case, the API answers the SPA's camelCase — and
// a field that silently fails to decode is a field the caller is told nothing
// about (which is what happened to turn_id before targeting needed the rest).
type steerWire struct {
	Status   string `json:"status"`
	TurnID   string `json:"turn_id"`
	Reason   string `json:"reason"`
	Ticket   string `json:"ticket"`
	Replayed bool   `json:"replayed"`
	Target   *struct {
		Ticket    string `json:"ticket"`
		Epoch     string `json:"epoch"`
		Seq       int    `json:"seq"`
		State     string `json:"state"`
		EndStatus string `json:"end_status"`
	} `json:"target"`
}

func (w steerWire) steered() session.Steered {
	out := session.Steered{Status: w.Status, TurnID: w.TurnID, Reason: w.Reason, Ticket: w.Ticket, Replayed: w.Replayed}
	if w.Target != nil {
		out.Target = &session.SteerTarget{
			Ticket: w.Target.Ticket, Epoch: w.Target.Epoch, Seq: w.Target.Seq,
			State: w.Target.State, EndStatus: w.Target.EndStatus,
		}
	}
	return out
}

// PendingQuestions lists the AskUserQuestion calls a claude-code turn waits on
// (AC-E2). Like AwaitingApproval it is an optional capability, not part of
// the Client interface.
func (c *HTTPClient) PendingQuestions(ctx context.Context, pod string) ([]session.PendingQuestion, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/questions", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list questions in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("list questions in session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out struct {
		Questions []session.PendingQuestion `json:"questions"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("list questions in session pod %s: decode: %w", pod, err)
	}
	if out.Questions == nil {
		out.Questions = []session.PendingQuestion{}
	}
	return out.Questions, nil
}

// AnswerQuestion hands a person's answer to the turn waiting on it (AC-E2).
func (c *HTTPClient) AnswerQuestion(ctx context.Context, pod, questionID string, answers map[string]string) error {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"answers": answers})
	if err != nil {
		return err
	}
	target := c.baseURL(ip) + "/questions/" + url.PathEscape(questionID) + "/answer"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("answer question in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	detail, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	message := strings.TrimSpace(string(detail))
	switch resp.StatusCode {
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s", session.ErrQuestionNotFound, message)
	default:
		return fmt.Errorf("answer question in session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
	}
}

// Read fetches workload output after offset from the agent (AC-D3/AC-E3).
func (c *HTTPClient) Read(ctx context.Context, pod string, offset int64) (string, int64, error) {
	return c.readLane(ctx, pod, "", offset)
}

// readLane is Read on one lane of the pod. prefix is empty for the workload's
// own conversation — the person's chat on a manager — and the lane's path
// prefix for a second one (AC-N11, lane.go).
func (c *HTTPClient) readLane(ctx context.Context, pod, prefix string, offset int64) (string, int64, error) {
	page, err := c.readTurnPage(ctx, pod, prefix, offset, session.TurnRef{})
	return page.Payload, page.NextOffset, err
}
func (c *HTTPClient) ReadPage(ctx context.Context, pod string, lane session.Lane, offset int64, turn session.TurnRef) (session.OutputPage, error) {
	prefix, err := lanePathPrefix(lane)
	if err != nil {
		return session.OutputPage{}, err
	}
	return c.readTurnPage(ctx, pod, prefix, offset, turn)
}

func (c *HTTPClient) readTurnPage(ctx context.Context, pod, prefix string, offset int64, turn session.TurnRef) (session.OutputPage, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return session.OutputPage{}, err
	}
	address := fmt.Sprintf("%s%s/read?offset=%d", c.baseURL(ip), prefix, offset)
	if turn.Ticket != "" {
		address += "&ticket=" + url.QueryEscape(turn.Ticket)
	}
	if turn.Key != "" {
		address += "&" + turnKeyParam + "=" + url.QueryEscape(turn.Key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return session.OutputPage{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return session.OutputPage{}, fmt.Errorf("read from session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return session.OutputPage{}, fmt.Errorf("read from session pod %s: agent returned %d: %s", pod, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out session.OutputPage
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return session.OutputPage{}, fmt.Errorf("decode read response from session pod %s: %w", pod, err)
	}
	return out, nil
}

// AwaitingApproval reports whether the pod is blocked on a human decision right
// now (AC-F3). It is deliberately not on the Client interface — the service
// reaches it through an optional capability assertion, as it does
// CheckpointWithGeneration.
func (c *HTTPClient) AwaitingApproval(ctx context.Context, pod string) (bool, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/approval", nil)
	if err != nil {
		return false, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("read approval wait from session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, fmt.Errorf(
			"read approval wait from session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)),
		)
	}
	var out struct {
		Awaiting bool `json:"awaiting"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, fmt.Errorf("decode approval wait from session pod %s: %w", pod, err)
	}
	return out.Awaiting, nil
}

// ActiveSchedules reports how many schedules the pod's scheduler holds
// (docs/prd/session-scheduler.md AC-P3). Like AwaitingApproval it is an
// optional capability, asked only on the idle reaper path.
func (c *HTTPClient) ActiveSchedules(ctx context.Context, pod string) (int, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/scheduler", nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("read scheduler state from session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return 0, fmt.Errorf(
			"read scheduler state from session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)),
		)
	}
	var out struct {
		Active *int `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, fmt.Errorf("decode scheduler state from session pod %s: %w", pod, err)
	}
	if out.Active == nil {
		return 0, fmt.Errorf("decode scheduler state from session pod %s: no active count", pod)
	}
	return *out.Active, nil
}

// AuthSlotSignedIn reports whether the pod's auth pool slot holds a login
// (AC-N4). Like AwaitingApproval it is an optional capability, not part of
// Client: only the release path asks, and only to rank the slot for the next
// session.
func (c *HTTPClient) AuthSlotSignedIn(ctx context.Context, pod string) (bool, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/auth-slot", nil)
	if err != nil {
		return false, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("read auth slot from session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, fmt.Errorf(
			"read auth slot from session pod %s: agent returned %d: %s",
			pod, resp.StatusCode, strings.TrimSpace(string(body)),
		)
	}
	var out struct {
		SignedIn *bool `json:"signedIn"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, fmt.Errorf("decode auth slot from session pod %s: %w", pod, err)
	}
	if out.SignedIn == nil {
		return false, fmt.Errorf("decode auth slot from session pod %s: no signedIn", pod)
	}
	return *out.SignedIn, nil
}

// Stream opens the data plane's long-lived SSE output feed at offset, over the
// context-bounded streaming client rather than the short Read one.
func (c *HTTPClient) Stream(ctx context.Context, pod string, offset int64) (io.ReadCloser, error) {
	return c.streamLane(ctx, pod, "", offset)
}

// streamLane is Stream on one lane of the pod (AC-N11, lane.go).
func (c *HTTPClient) streamLane(ctx context.Context, pod, prefix string, offset int64) (io.ReadCloser, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s%s/stream?offset=%d", c.baseURL(ip), prefix, offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.stream.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stream from session pod %s: %w", pod, err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		message := strings.TrimSpace(string(body))
		if resp.StatusCode == http.StatusBadRequest {
			return nil, fmt.Errorf("stream from session pod %s: %w: %s", pod, session.ErrInvalidInput, message)
		}
		return nil, fmt.Errorf("stream from session pod %s: agent returned %d: %s", pod, resp.StatusCode, message)
	}
	if contentType := resp.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "text/event-stream") {
		resp.Body.Close()
		return nil, fmt.Errorf("stream from session pod %s: unexpected content type %q", pod, contentType)
	}
	return resp.Body, nil
}

// ledgerAnswered says whether a body came from the ledger itself: its errors
// are JSON carrying a code. A pod from before these routes answers with the
// mux's plain "404 page not found", which is a different fact.
func ledgerAnswered(raw []byte) bool {
	var answer struct {
		Code string `json:"code"`
	}
	return json.Unmarshal(raw, &answer) == nil && strings.TrimSpace(answer.Code) != ""
}

// ledgerCode is the ledger's own class for a refusal, empty when the body did
// not come from the ledger.
func ledgerCode(raw []byte) string {
	var answer struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(raw, &answer) != nil {
		return ""
	}
	return strings.TrimSpace(answer.Code)
}

// ledgerMessage is the sidecar's own sentence, which names the ledger's view of
// what went wrong without naming its database file.
func ledgerMessage(raw []byte) string {
	var answer struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &answer); err == nil && strings.TrimSpace(answer.Error) != "" {
		return answer.Error
	}
	return strings.TrimSpace(string(raw))
}

type idlePairKey struct{}

func WithIdlePair(ctx context.Context, uid string) context.Context {
	return context.WithValue(ctx, idlePairKey{}, uid)
}
