package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"
)

const transcriptURLEnv = "SESSION_TRANSCRIPT_LOKI_URL"

type transcriptStream struct {
	Labels map[string]string `json:"stream"`
	Values [][2]string       `json:"values"`
}

type transcriptPush struct {
	Streams []transcriptStream `json:"streams"`
}

func (a *agent) startTranscripts(workload string, logger *slog.Logger) func() {
	endpoint := os.Getenv(transcriptURLEnv)
	if endpoint == "" || a.claude == nil {
		return func() {}
	}
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "/loki/api/v1/push" {
		logger.Warn("invalid transcript receiver URL, forwarding disabled")
		return func() {}
	}
	client := &http.Client{
		Transport:     &http.Transport{IdleConnTimeout: 30 * time.Second},
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	ctx, cancel := context.WithCancel(context.Background())
	drain := make(chan struct{})
	var workers sync.WaitGroup
	pod, _ := os.Hostname()
	follow := func(c *claudeWorkload, lane string) {
		labels := map[string]string{"job": "session_transcript", "pod": pod, "workload": workload, "lane": lane, "run": agentEpoch}
		if id := os.Getenv(sessionIDEnv); id != "" {
			labels["session_id"] = id
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			forwardTranscript(ctx, drain, &c.out, client, endpoint, labels, logger)
		}()
	}
	lane := "main"
	if workload == workloadCodexManager || workload == legacyWorkloadCodexChat {
		lane = laneParent
	}
	follow(a.claude, lane)
	if a.monitor != nil {
		follow(a.monitor, laneMonitor)
	}
	return func() {
		close(drain)
		timer := time.AfterFunc(2*time.Second, cancel)
		workers.Wait()
		timer.Stop()
		cancel()
		client.CloseIdleConnections()
	}
}

func forwardTranscript(ctx context.Context, drain <-chan struct{}, out *scrollback, client *http.Client, endpoint string, labels map[string]string, logger *slog.Logger) {
	offset := 0
	for ctx.Err() == nil {
		data, _, next, reset, changed := out.streamChunk(offset, outputStreamChunkBytes)
		if reset {
			offset = 0
			continue
		}
		if len(data) == 0 {
			if drain == nil {
				return
			}
			select {
			case <-drain:
				drain = nil
			case <-changed:
				select {
				case <-time.After(250 * time.Millisecond):
				case <-drain:
					drain = nil
				}
			}
			continue
		}
		stream := transcriptStream{Labels: labels, Values: [][2]string{{strconv.FormatInt(time.Now().UnixNano(), 10), string(data)}}}
		body, _ := json.Marshal(transcriptPush{Streams: []transcriptStream{stream}})
		for delay := time.Second; ; delay = min(2*delay, 30*time.Second) {
			status := postTranscript(ctx, client, endpoint, body)
			if status >= 200 && status < 300 {
				break
			}
			if delay == time.Second {
				logger.Warn("transcript delivery failed, retrying", "lane", labels["lane"], "offset", offset, "status", status)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
		}
		offset = next
	}
}

func postTranscript(ctx context.Context, client *http.Client, endpoint string, body []byte) int {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode
}
