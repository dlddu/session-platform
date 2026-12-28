package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dlddu/session-platform/control-plane/internal/observability"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// tracedWorkManager answers a turns read without any infrastructure behind it,
// so what the test measures is the span tree this layer produces and nothing a
// store or a session pod contributes.
type tracedWorkManager struct {
	session.Manager
}

func (m *tracedWorkManager) WorkTurns(
	context.Context, string, string, session.WorkTurnCursor, int, bool,
) (session.WorkTurnPage, error) {
	return session.WorkTurnPage{TaskID: "task-7", TaskVersion: 1}, nil
}

func (m *tracedWorkManager) StreamLane(context.Context, string, session.Lane, int64) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("data: hello\n\n")), nil
}

// discardSpans is an exporter for a test that only needs tracing switched on.
type discardSpans struct{}

func (discardSpans) Export([]*observability.Span) {}

// TestTracedSessionStreamStillFlushes holds the one route the tracing wrapper
// can break outright: streamSession answers 500 to a writer that is not a
// Flusher, and the gateway puts a traceparent on every request.
func TestTracedSessionStreamStillFlushes(t *testing.T) {
	mux := http.NewServeMux()
	New(&tracedWorkManager{}).Routes(mux)
	handler := observability.NewTracer("control-plane", discardSpans{}).Handler(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/sess-3f1/stream", nil)
	req.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "data: hello\n\n" {
		t.Fatalf("traced stream = %d %q, want 200 and the event", rec.Code, rec.Body.String())
	}
	if !rec.Flushed {
		t.Error("the traced stream was never flushed")
	}
}

// TestTurnsReadSpansAreNamedByRouteNotByPath is the API half of the tracing
// change, measured where it is actually observable — on the OTLP payload a
// collector receives.
//
// Two things have to hold together and only do when sessionRoute and writePage
// are both wired: the server span carries the mux pattern rather than the raw
// path, and the page encode is a span of its own. Named by path instead, this
// one route would split into a span name per session and task id, which is
// unbounded and is the reason the rename exists at all.
func TestTurnsReadSpansAreNamedByRouteNotByPath(t *testing.T) {
	const traceparent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	const path = "/api/v1/sessions/sess-3f1/work/tasks/task-7/turns?after_turn_id=984"
	const route = "GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns"

	bodies := make(chan []byte, 8)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- body
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()

	exporter := observability.NewOTLPExporter(collector.URL, "control-plane", nil)
	go exporter.Run()

	mux := http.NewServeMux()
	New(&tracedWorkManager{}).Routes(mux)
	handler := observability.NewTracer("control-plane", exporter).Handler(mux)

	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("traceparent", traceparent)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET turns = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Shutdown drains and waits for the flush, so the batch is on the wire by
	// the time it returns rather than on the exporter's batch interval.
	exporter.Shutdown(ctx)

	var names []string
	for len(bodies) > 0 {
		// Decoded as plain maps: the payload shape is the OTLP encoder's
		// contract and is asserted in its own package, so repeating it as types
		// here would only couple this test to that shape twice.
		var batch map[string]any
		if err := json.Unmarshal(<-bodies, &batch); err != nil {
			t.Fatalf("the collector could not read the batch: %v", err)
		}
		for _, resource := range batch["resourceSpans"].([]any) {
			for _, scope := range resource.(map[string]any)["scopeSpans"].([]any) {
				for _, span := range scope.(map[string]any)["spans"].([]any) {
					names = append(names, span.(map[string]any)["name"].(string))
				}
			}
		}
	}
	if len(names) == 0 {
		t.Fatal("the collector received no spans for a traced request")
	}
	joined := strings.Join(names, " | ")
	for _, want := range []string{route, "encode page"} {
		if !strings.Contains(joined, want) {
			t.Errorf("span names %v do not include %q", names, want)
		}
	}
	for _, unbounded := range []string{"sess-3f1", "task-7", "984"} {
		if strings.Contains(joined, unbounded) {
			t.Errorf("a span is named by the unbounded value %q: %v", unbounded, names)
		}
	}
}
