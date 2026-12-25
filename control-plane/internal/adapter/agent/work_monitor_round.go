// The control plane's hops onto the monitor's regular round (AC-P5), relayed by
// the session pod's agent from the sidecar that keeps the schedules.
//
// The read is a GET like the work reads beside it. The switch is a PUT, and it
// is the one hop in this family that changes something in the session: it
// starts or ends a schedule. It still starts no turn — the round's first pass
// is queued by the scheduler's own tick, in the lane the schedule names.
//
// Keep the path in sync with data-plane/cmd/agent
// (agentWorkMonitorRoundPath).
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// monitorRoundPath is the agent's round route.
const monitorRoundPath = "/work/monitor/round"

// WorkMonitorRound reads whether the session's regular monitoring round is on,
// how often it runs and when it runs next.
//
// Like the work reads it takes no parameters beyond the pod: the answer is
// about that pod's one monitoring lane, so there is nothing to aim elsewhere.
func (c *HTTPClient) WorkMonitorRound(ctx context.Context, pod string) (session.WorkMonitorRound, error) {
	var view session.WorkMonitorRound
	if err := c.readWork(ctx, pod, monitorRoundPath, nil, "the monitoring round", &view); err != nil {
		return session.WorkMonitorRound{}, err
	}
	return view, nil
}

// SetWorkMonitorRound turns the round on at an interval, or off, and answers
// with the round as it stands afterwards.
//
// The answer is read back from the scheduler rather than assembled from the
// request, so a caller is never told "on at every 30 minutes" by the same code
// that asked for it — what comes back is what the scheduler now holds.
func (c *HTTPClient) SetWorkMonitorRound(
	ctx context.Context, pod string, sw session.WorkMonitorRoundSwitch,
) (session.WorkMonitorRound, error) {
	var empty session.WorkMonitorRound
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return empty, err
	}
	body, err := json.Marshal(sw)
	if err != nil {
		return empty, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.baseURL(ip)+monitorRoundPath, bytes.NewReader(body))
	if err != nil {
		return empty, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return empty, fmt.Errorf("switch the monitoring round in session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return empty, fmt.Errorf("switch the monitoring round in session pod %s: %w", pod, err)
	}
	if resp.StatusCode != http.StatusOK {
		return empty, roundSwitchError(pod, resp.StatusCode, raw)
	}
	var view session.WorkMonitorRound
	if err := json.Unmarshal(raw, &view); err != nil {
		return empty, fmt.Errorf("switch the monitoring round in session pod %s: decode: %w", pod, err)
	}
	return view, nil
}

// roundSwitchError classifies a refused switch. The three the sidecar and its
// relay distinguish stay distinguished, because the next move differs for each:
// an image with no scheduler cannot be asked at all, a session running one
// conversation has no round to switch, and an interval the scheduler will not
// take is the caller's to correct.
func roundSwitchError(pod string, status int, raw []byte) error {
	message := strings.TrimSpace(string(raw))
	var decoded struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &decoded) == nil && decoded.Error != "" {
		message = decoded.Error
	}
	switch status {
	case http.StatusNotImplemented, http.StatusMethodNotAllowed:
		return fmt.Errorf("%w: %s", session.ErrWorkUnsupported, message)
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", session.ErrWorkUnavailable, message)
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", session.ErrInvalidInput, message)
	default:
		return fmt.Errorf("switch the monitoring round in session pod %s: agent returned %d: %s",
			pod, status, message)
	}
}
