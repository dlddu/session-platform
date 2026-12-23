package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func TestTranscriptLanes(t *testing.T) {
	received := make(chan transcriptStream, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p transcriptPush
		if r.Method != "POST" || r.URL.Path != "/loki/api/v1/push" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&p) != nil || len(p.Streams) != 1 || len(p.Streams[0].Values) != 1 {
			t.Error("bad push")
			w.WriteHeader(400)
			return
		}
		received <- p.Streams[0]
		w.WriteHeader(204)
	}))
	defer srv.Close()
	t.Setenv(transcriptURLEnv, srv.URL+"/loki/api/v1/push")
	t.Setenv(sessionIDEnv, "session1")
	a := &agent{claude: &claudeWorkload{}, monitor: &claudeWorkload{}}
	a.claude.out.restore([]byte("이전 메시지\n"))
	a.monitor.out.Append([]byte(strings.Repeat("한", outputStreamChunkBytes/3+1)))
	stop := a.startTranscripts(workloadCodexManager, slog.Default())
	a.monitor.out.Append([]byte("\n  공백\n\n끝"))
	a.claude.out.Append([]byte("응답\n"))
	stop()
	got := map[string]string{}
	for len(received) > 0 {
		s := <-received
		if s.Labels["session_id"] != "session1" || s.Labels["workload"] != workloadCodexManager || s.Labels["job"] != "session_transcript" {
			t.Errorf("bad labels %v", s.Labels)
		}
		text := s.Values[0][1]
		if !utf8.ValidString(text) || len(text) > outputStreamChunkBytes {
			t.Errorf("invalid chunk")
		}
		got[s.Labels["lane"]] += text
	}
	if len(got) != 2 || got["parent"] != string(a.claude.out.snapshot()) || got["monitor"] != string(a.monitor.out.snapshot()) {
		t.Fatal("transcript did not match the lane buffers")
	}
}

func TestTranscriptRetryIsPrivateAndIndependent(t *testing.T) {
	var calls atomic.Int32
	monitor := make(chan struct{}, 1)
	first := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if bytes.Contains(body, []byte("monitor text")) {
			select {
			case monitor <- struct{}{}:
			default:
			}
			w.WriteHeader(204)
			return
		}
		if calls.Add(1) == 1 {
			first <- body
			http.Error(w, "private diagnostic", 429)
			return
		}
		if !bytes.Equal(body, <-first) {
			t.Error("retry changed batch")
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	t.Setenv(transcriptURLEnv, srv.URL+"/loki/api/v1/push")
	a := &agent{claude: &claudeWorkload{}, monitor: &claudeWorkload{}}
	a.claude.out.Append([]byte("private input"))
	var logs bytes.Buffer
	stop := a.startTranscripts(workloadCodexManager, slog.New(slog.NewJSONHandler(&logs, nil)))
	a.monitor.out.Append([]byte("monitor text"))
	select {
	case <-monitor:
	case <-time.After(3 * time.Second):
		t.Error("no live delivery")
	}
	stop()
	if calls.Load() != 2 || strings.Contains(logs.String(), "private") {
		t.Error("expected private, identical retry")
	}
}

func TestTranscriptExclusions(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer srv.Close()
	t.Setenv(transcriptURLEnv, srv.URL+"/loki/api/v1/push")
	(&agent{}).startTranscripts(workloadShell, slog.Default())()
	a := &agent{claude: &claudeWorkload{}}
	a.claude.out.Append([]byte("message"))
	for _, endpoint := range []string{"", srv.URL + "/wrong-path", "file:///loki/api/v1/push"} {
		t.Setenv(transcriptURLEnv, endpoint)
		a.startTranscripts(workloadClaudeCode, slog.Default())()
	}
	if calls.Load() != 0 {
		t.Fatal("unexpected transcript push")
	}
}
