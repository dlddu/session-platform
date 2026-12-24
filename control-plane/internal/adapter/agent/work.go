// The control plane's hops onto the agreed work records (AC-N9, AC-N10),
// relayed by the session pod's agent from the sidecar that mounts the slot's
// database: two reads and the one write.
//
// The reads are GETs carrying only a page size, a cursor and a task id: there
// is no SQL on this path, and reading changes nothing in the session. A pod
// that predates these routes answers 404 for an unknown path, which is reported
// as unsupported rather than as empty work — an empty page would claim the slot
// has no work when the truth is that this image cannot be asked.
//
// The write is a POST of a person's words, which the slot turns into the next
// turn of a task. It restores no snapshot and sends nothing into the person's
// chat. What the slot also does, without saying so in its answer, is send the
// session's own monitor lane a notice naming the task and the turn — a hop
// inside that pod, which this client neither makes nor sees
// (data-plane/cmd/agent/session_work_answer_notice.go).
//
// Beside them is one more read, about the lane rather than the records: where
// the session's monitor stands (AC-N16). It is passive in exactly the same way,
// and it starts nothing, cancels nothing and re-sends nothing.
//
// Keep the paths in sync with data-plane/cmd/agent (agentWorkTasksPath,
// agentWorkTurnsPath, agentReviewAnswersPath, agentWorkMonitorPath).
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// WorkTasks reads one keyset page of the slot's work tasks.
func (c *HTTPClient) WorkTasks(
	ctx context.Context, pod string, limit int, afterID, status, sessionID string,
) (session.WorkTaskPage, error) {
	page := session.WorkTaskPage{Tasks: []session.WorkTaskRecord{}}
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	for name, value := range map[string]string{
		"after_id": afterID, "status": status, "session_id": sessionID,
	} {
		if value != "" {
			query.Set(name, value)
		}
	}
	if err := c.readWork(ctx, pod, "/work/tasks", query, "work tasks", &page); err != nil {
		return session.WorkTaskPage{Tasks: []session.WorkTaskRecord{}}, err
	}
	if page.Tasks == nil {
		page.Tasks = []session.WorkTaskRecord{}
	}
	return page, nil
}

// WorkMonitor reads where the session's monitor lane stands (AC-N16): whether
// it is working, what is still owed to it, and what became of each request.
//
// It takes no parameters beyond the pod. The answer is about that pod's one
// monitor lane, so there is nothing to page through and nothing to point
// elsewhere — and a read that cannot be aimed is a read that cannot be aimed at
// somebody else's session.
func (c *HTTPClient) WorkMonitor(ctx context.Context, pod string) (session.WorkMonitorView, error) {
	var view session.WorkMonitorView
	if err := c.readWork(ctx, pod, "/work/monitor", nil, "the monitor lane view", &view); err != nil {
		return session.WorkMonitorView{}, err
	}
	return view, nil
}

// WorkTurns reads one keyset page of one task's turns, from whichever end
// cursor names. openOnly narrows it to the turns that still need the parent.
func (c *HTTPClient) WorkTurns(
	ctx context.Context, pod, taskID string, cursor session.WorkTurnCursor, limit int, openOnly bool,
) (session.WorkTurnPage, error) {
	page := session.WorkTurnPage{Turns: []session.WorkTurn{}}
	query := url.Values{}
	query.Set("task_id", taskID)
	switch {
	case cursor.Newest:
		// Set even when it is zero: on this route the parameter's presence is
		// what asks for the newest-first page, and zero is "from the newest
		// turn".
		query.Set("before_turn_id", strconv.FormatInt(cursor.Before, 10))
	case cursor.After > 0:
		query.Set("after_turn_id", strconv.FormatInt(cursor.After, 10))
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if openOnly {
		query.Set("open", "true")
	}
	if err := c.readWork(ctx, pod, "/work/turns", query, "work turns", &page); err != nil {
		return session.WorkTurnPage{Turns: []session.WorkTurn{}}, err
	}
	if page.Turns == nil {
		page.Turns = []session.WorkTurn{}
	}
	return page, nil
}

// CreateReviewAnswer stores one person's review answer as the next turn of a task.
//
// The slot answers 201 for a first store and 200 for a replay of the same id
// with the same words, and the distinction is carried back rather than
// flattened: a caller retrying an answer it never saw has to be able to tell
// "stored now" from "already stored" without comparing the turn itself.
func (c *HTTPClient) CreateReviewAnswer(
	ctx context.Context, pod string, in session.ReviewAnswerInput,
) (session.ReviewAnswerStored, error) {
	var empty session.ReviewAnswerStored
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return empty, err
	}
	body, err := json.Marshal(in)
	if err != nil {
		return empty, err
	}
	status, raw, err := c.postReviewAnswer(ctx, c.baseURL(ip)+"/work/review-answers", body)
	if err != nil {
		return empty, fmt.Errorf("store a review answer in session pod %s: %w", pod, err)
	}
	if status != http.StatusCreated && status != http.StatusOK {
		return empty, workWriteError(pod, status, raw)
	}
	var stored session.ReviewAnswerStored
	if err := json.Unmarshal(raw, &stored); err != nil {
		return empty, fmt.Errorf("store a review answer in session pod %s: decode: %w", pod, err)
	}
	// The slot's status is the authority on which of the two happened; the
	// body's own flag is what it agrees with. Trusting only the body would make
	// a future field rename silently report every store as a first one.
	stored.Replayed = status == http.StatusOK
	return stored, nil
}

// postReviewAnswer makes one hop of the write and reads its answer.
func (c *HTTPClient) postReviewAnswer(ctx context.Context, url string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, raw, nil
}

// workWriteError classifies a refused write by the slot's own error code rather
// than by status alone. The codes do not map onto statuses one to one — a
// conflict is a request id reused with different words, a fence held by the
// move, or a pick from a turn the task has moved past, and a caller's next
// action differs for each. Guessing from 409 would tell somebody to retry when
// what they need is to re-read the task.
func workWriteError(pod string, status int, raw []byte) error {
	var decoded struct {
		Code  string `json:"code"`
		Error string `json:"error"`
	}
	_ = json.Unmarshal(raw, &decoded)
	message := strings.TrimSpace(decoded.Error)
	if message == "" {
		message = strings.TrimSpace(string(raw))
	}
	switch decoded.Code {
	case "stale_choice":
		return fmt.Errorf("%w: %s", session.ErrWorkChoiceStale, message)
	case "not_found":
		return fmt.Errorf("%w: %s", session.ErrNotFound, message)
	case "invalid_argument":
		return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
	case "conflict", "task_closed", "not_in_review":
		// task_closed is an answer to a finished task and not_in_review one to a
		// task nobody asked anything of (AC-N7): the task is right as it is, so
		// both are a conflict to report, not a retry.
		return fmt.Errorf("%w: %s", session.ErrConflict, message)
	case "work_unavailable":
		return fmt.Errorf("%w: %s", session.ErrWorkUnavailable, message)
	}
	// No code this image knows: fall back to the status, which the agent sets
	// even when the sidecar could not be reached at all.
	switch status {
	case http.StatusNotImplemented:
		return fmt.Errorf("%w: %s", session.ErrWorkUnsupported, message)
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s", session.ErrNotFound, message)
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", session.ErrConflict, message)
	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return fmt.Errorf("%w: %s", session.ErrWorkUnavailable, message)
	default:
		return fmt.Errorf("store a review answer in session pod %s: agent returned %d: %s", pod, status, message)
	}
}

// readWork is the one hop both reads make, so both classify an answer the same
// way. 409 is the migration holding the database — a retry, not a failure —
// and 404 from the route itself cannot be told apart from 404 for an unknown
// task, so the agent's body is carried into the message and the caller is told
// the task was not found rather than that the slot keeps no work.
func (c *HTTPClient) readWork(
	ctx context.Context, pod, path string, query url.Values, what string, out any,
) error {
	// The span covers the address lookup and the hop together, and names itself
	// by path rather than target: the URL holds the pod's current IP and the
	// query holds the cursor, neither of which a span should carry — the IP is
	// not stable enough to mean anything later, and the path is what identifies
	// the read.
	ctx, span := observability.StartSpan(ctx, "GET "+path, observability.SpanKindClient)
	defer span.End()
	span.SetAttr("http.request.method", http.MethodGet)
	span.SetAttr("url.path", path)
	span.SetAttr("k8s.pod.name", pod)
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		span.Fail(err)
		return err
	}
	target := c.baseURL(ip) + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		span.Fail(err)
		return err
	}
	// Propagated so that instrumenting the data plane agent later lands its
	// spans inside this one instead of starting a second trace for the same
	// request. The agent ignores the header until then.
	observability.Inject(ctx, req.Header)
	resp, err := c.http.Do(req)
	if err != nil {
		// Do's error quotes the whole URL, cursor included; the span keeps only
		// the cause under it.
		cause := err
		if urlErr, ok := err.(*url.Error); ok {
			cause = urlErr.Err
		}
		span.Fail(cause)
		return fmt.Errorf("read %s in session pod %s: %w", what, pod, err)
	}
	defer resp.Body.Close()
	span.SetAttr("http.response.status_code", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		message := strings.TrimSpace(string(body))
		// The span is failed by status alone, while the error the caller gets
		// keeps the agent's message: that message is a response body, and a
		// refusal built from a cursor or a task id would put caller input into a
		// trace that is retained outside this cluster.
		span.Fail(fmt.Errorf("agent returned %d", resp.StatusCode))
		switch resp.StatusCode {
		case http.StatusNotImplemented:
			return fmt.Errorf("%w: %s", session.ErrWorkUnsupported, message)
		case http.StatusNotFound:
			return fmt.Errorf("%w: %s", session.ErrNotFound, message)
		case http.StatusConflict:
			return fmt.Errorf("%w: %s", session.ErrWorkUnavailable, message)
		case http.StatusBadRequest:
			return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
		default:
			return fmt.Errorf("read %s in session pod %s: agent returned %d: %s",
				what, pod, resp.StatusCode, message)
		}
	}
	// Decoding is spanned separately from the hop because the body is read here,
	// not above: Do returns once the headers are in, so a session pod that is
	// slow to produce a page shows up as decode time rather than as request
	// time, and folding the two would hide which of them a slow read was.
	_, decodeSpan := observability.StartSpan(ctx, "decode "+what, observability.SpanKindInternal)
	defer decodeSpan.End()
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out); err != nil {
		decodeSpan.Fail(err)
		return fmt.Errorf("read %s in session pod %s: decode: %w", what, pod, err)
	}
	return nil
}
