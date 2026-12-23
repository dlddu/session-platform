package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// awaitingRestoreStatus is what a restore-target agent's /healthz says until an
// archive has been applied to it. Keep in sync with data-plane/cmd/agent.
const awaitingRestoreStatus = "awaiting restore"

// AwaitingRestore reports whether the pod's agent says it never received the
// archive it was started for. Only that exact answer is a yes; an answer this
// build does not know is a no, and one it cannot read is an error.
func (c *HTTPClient) AwaitingRestore(ctx context.Context, pod string) (bool, error) {
	ip, err := c.resolve(ctx, pod)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL(ip)+"/healthz", nil)
	if err != nil {
		return false, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("restore state of session pod %s: %w", pod, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("restore state of session pod %s: agent returned %d", pod, resp.StatusCode)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&body); err != nil {
		return false, fmt.Errorf("restore state of session pod %s: %w", pod, err)
	}
	return body.Status == awaitingRestoreStatus, nil
}
