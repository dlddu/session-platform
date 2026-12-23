// Tests for the hand-written tracer. They are in the package rather than beside
// it because the properties worth guarding are a span's parent, name and
// attribute set, and those are deliberately not exported — the production
// surface is "start a span, set a scalar, end it", and widening it so a test
// could read a span back would be a worse trade than an internal test.
package observability

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The W3C trace-context specification's own example ids, so a failure reads
// against the spec rather than against a value invented here.
const sampledParent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
const unsampledParent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00"
const parentTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
const parentSpanID = "00f067aa0ba902b7"

// tracedPath carries a session id, a task id and a cursor — the three things a
// span name must not be built from, which is what makes it the right path to
// exercise the handler with.
const tracedPath = "/api/v1/sessions/sess-3f1/work/tasks/task-7/turns?after_turn_id=984"

// turnsRoute is the pattern the mux matches tracedPath against.
const turnsRoute = "GET /api/v1/sessions/{id}/work/tasks/{taskID}/turns"

var testTraceID = [16]byte{0x4b, 0xf9, 0x2f, 0x35, 0x77, 0xb3, 0x4d, 0xa6, 0xa3, 0xce, 0x92, 0x9d, 0x0e, 0x0e, 0x47, 0x36}

var testParentSpanID = [8]byte{0x00, 0xf0, 0x67, 0xaa, 0x0b, 0xa9, 0x02, 0xb7}

// recordingExporter stands in for the collector. Spans arrive in the order they
// closed, which is what lets a test name them positionally.
type recordingExporter struct {
	mu    sync.Mutex
	spans []*Span
}

func (e *recordingExporter) Export(spans []*Span) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spans = append(e.spans, spans...)
}

func (e *recordingExporter) finished() []*Span {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]*Span(nil), e.spans...)
}

// serveTraced runs h behind the tracer exactly as cmd/control-plane wires it.
func serveTraced(exporter SpanExporter, traceparent string, h http.HandlerFunc) {
	req := httptest.NewRequest(http.MethodGet, tracedPath, nil)
	if traceparent != "" {
		req.Header.Set(traceparentHeader, traceparent)
	}
	NewTracer("control-plane", exporter).Handler(h).ServeHTTP(httptest.NewRecorder(), req)
}

func spanIDOf(s *Span) string {
	return hex.EncodeToString(s.ctx.spanID[:])
}

func parentIDOf(s *Span) string {
	return hex.EncodeToString(s.parent[:])
}

func attrOf(s *Span, key string) any {
	for _, a := range s.attrs {
		if a.key == key {
			return a.value
		}
	}
	return nil
}

// TestUntracedRequestStartsNoTrace is the rule the package comment states. If a
// request without a traceparent minted a root, every health probe would export
// a trace nobody asked for. The nil-receiver calls in the handler are the other
// half of that rule: instrumentation must not need a guard at each call site.
func TestUntracedRequestStartsNoTrace(t *testing.T) {
	exporter := &recordingExporter{}
	served := false
	var inHandler *Span
	serveTraced(exporter, "", func(w http.ResponseWriter, r *http.Request) {
		served = true
		_, inHandler = StartSpan(r.Context(), "store.get session", SpanKindClient)
		inHandler.SetName("store.get session")
		inHandler.SetAttr("session.id", "sess-3f1")
		inHandler.Fail(errors.New("get configmap: connection refused"))
		inHandler.End()
		if got := inHandler.TraceID(); got != "" {
			t.Errorf("a nil span reported trace id %q", got)
		}
		w.WriteHeader(http.StatusOK)
	})
	if !served {
		t.Fatal("the handler did not run")
	}
	if inHandler != nil {
		t.Error("an untraced request minted a span")
	}
	if got := exporter.finished(); len(got) != 0 {
		t.Errorf("an untraced request exported %d spans", len(got))
	}
}

// TestSpansNestUnderTheRouteNamedServerSpan is the shape the trace view has to
// show: one server span per request, named by route and not by path, with every
// boundary underneath it in the position it was opened from. A regression here
// is the opaque single span this package exists to break open.
func TestSpansNestUnderTheRouteNamedServerSpan(t *testing.T) {
	exporter := &recordingExporter{}
	serveTraced(exporter, sampledParent, func(w http.ResponseWriter, r *http.Request) {
		SetName(r.Context(), turnsRoute)
		ctx, readable := StartSpan(r.Context(), "work records readable", SpanKindInternal)
		_, store := StartSpan(ctx, "store.get session", SpanKindClient)
		store.End()
		readable.End()
		_, encode := StartSpan(r.Context(), "encode page", SpanKindInternal)
		encode.End()
		w.WriteHeader(http.StatusOK)
	})
	spans := exporter.finished()
	if len(spans) != 4 {
		t.Fatalf("want 4 spans (store, readable, encode, server), got %d", len(spans))
	}
	store, readable, encode, server := spans[0], spans[1], spans[2], spans[3]
	for _, s := range spans {
		if got := s.TraceID(); got != parentTraceID {
			t.Errorf("span %q is in trace %s, want the caller's %s", s.name, got, parentTraceID)
		}
	}
	if got := parentIDOf(server); got != parentSpanID {
		t.Errorf("server span hangs from %s, want the caller's span %s", got, parentSpanID)
	}
	if got := parentIDOf(readable); got != spanIDOf(server) {
		t.Errorf("%q hangs from %s, want the server span %s", readable.name, got, spanIDOf(server))
	}
	if got := parentIDOf(store); got != spanIDOf(readable) {
		t.Errorf("%q hangs from %s, want %q at %s", store.name, got, readable.name, spanIDOf(readable))
	}
	// The encode is a sibling of the gate, not its child: it is opened from the
	// handler's own context, after the gate has closed.
	if got := parentIDOf(encode); got != spanIDOf(server) {
		t.Errorf("%q hangs from %s, want the server span %s", encode.name, got, spanIDOf(server))
	}
	if server.name != turnsRoute {
		t.Errorf("server span name = %q, want the route template %q", server.name, turnsRoute)
	}
	if server.kind != SpanKindServer {
		t.Errorf("server span kind = %d, want %d", server.kind, SpanKindServer)
	}
	for _, s := range spans {
		for _, unbounded := range []string{"sess-3f1", "task-7", "984"} {
			if strings.Contains(s.name, unbounded) {
				t.Errorf("span name %q is built from the unbounded value %q", s.name, unbounded)
			}
		}
	}
}

// TestSpanAttributesCarryScalarsOnly guards the drop-rather-than-stringify rule
// in SetAttr. It is what stops a struct holding a turn's prompt, a header map or
// any other body-shaped value from reaching a collector that retains spans
// outside this cluster.
func TestSpanAttributesCarryScalarsOnly(t *testing.T) {
	type turn struct {
		Prompt string
	}
	exporter := &recordingExporter{}
	serveTraced(exporter, sampledParent, func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer do-not-export")
		_, span := StartSpan(r.Context(), "GET /work/tasks/turns", SpanKindClient)
		span.SetAttr("session.id", "sess-3f1")
		span.SetAttr("http.response.status_code", 200)
		span.SetAttr("work.turns.count", int64(984))
		span.SetAttr("session.found", true)
		span.SetAttr("work.turn", turn{Prompt: "do-not-export"})
		span.SetAttr("http.request.header", r.Header)
		span.SetAttr("work.turn.seconds", 1.5)
		span.SetAttr("work.turn.body", []byte("do-not-export"))
		span.End()
		w.WriteHeader(http.StatusOK)
	})
	spans := exporter.finished()
	if len(spans) != 2 {
		t.Fatalf("want 2 spans (the hop, the server span), got %d", len(spans))
	}
	var keys []string
	for _, a := range spans[0].attrs {
		keys = append(keys, a.key)
	}
	want := []string{"session.id", "http.response.status_code", "work.turns.count", "session.found"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Errorf("attributes = %v, want only the scalars %v", keys, want)
	}
	payload, err := encodeOTLPTraces("control-plane", spans)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if strings.Contains(string(payload), "do-not-export") {
		t.Errorf("a non-scalar value reached the collector payload:\n%s", payload)
	}
}

// TestParseTraceparentRefusesWhatCannotBeLookedUp covers the refusals the
// comment on ParseTraceparent claims: accepting an all-zero id would attach
// these spans to a trace no view can resolve, and accepting a future version
// would read fields that version has not defined.
func TestParseTraceparentRefusesWhatCannotBeLookedUp(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		ok   bool
	}{
		{"sampled", sampledParent, true},
		{"unsampled", unsampledParent, true},
		{"surrounding space", "  " + sampledParent + "\t", true},
		{"empty", "", false},
		{"future version", "01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", false},
		{"short trace id", "00-4bf92f3577b34da6a3ce929d0e473-00f067aa0ba902b7-01", false},
		{"short span id", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902-01", false},
		{"extra field", sampledParent + "-extra", false},
		{"zero trace id", "00-00000000000000000000000000000000-00f067aa0ba902b7-01", false},
		{"zero span id", "00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01", false},
		{"non hex trace id", "00-4bf92f3577b34da6a3ce929d0e0e473g-00f067aa0ba902b7-01", false},
		{"non hex flags", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-0z", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := ParseTraceparent(tc.raw); ok != tc.ok {
				t.Errorf("ParseTraceparent(%q) ok = %v, want %v", tc.raw, ok, tc.ok)
			}
		})
	}
}

// TestInjectHandsDownstreamTheCurrentSpanAsParent is what keeps instrumenting
// the data plane agent later from starting a second trace for the same request:
// the hop's own span id, not the server's, is what the next service must see.
func TestInjectHandsDownstreamTheCurrentSpanAsParent(t *testing.T) {
	exporter := &recordingExporter{}
	header := http.Header{}
	var hop *Span
	serveTraced(exporter, sampledParent, func(w http.ResponseWriter, r *http.Request) {
		ctx, span := StartSpan(r.Context(), "GET /work/tasks/turns", SpanKindClient)
		hop = span
		Inject(ctx, header)
		span.End()
		w.WriteHeader(http.StatusOK)
	})
	if hop == nil {
		t.Fatal("the hop span was not minted")
	}
	want := "00-" + parentTraceID + "-" + spanIDOf(hop) + "-01"
	if got := header.Get(traceparentHeader); got != want {
		t.Errorf("traceparent = %q, want %q", got, want)
	}
	untraced := http.Header{}
	Inject(context.Background(), untraced)
	if len(untraced) != 0 {
		t.Errorf("Inject wrote %v onto a request carrying no trace", untraced)
	}
}

// TestTracestateIsCarriedThroughUntouched: the vendor state is not this
// process's to interpret, and dropping it on the hop would lose whatever
// sampling decision the gateway recorded in it.
func TestTracestateIsCarriedThroughUntouched(t *testing.T) {
	const state = "rojo=00f067aa0ba902b7,congo=t61rcWkgMzE"
	exporter := &recordingExporter{}
	header := http.Header{}
	req := httptest.NewRequest(http.MethodGet, tracedPath, nil)
	req.Header.Set(traceparentHeader, sampledParent)
	req.Header.Set(tracestateHeader, state)
	var h http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) {
		Inject(r.Context(), header)
		w.WriteHeader(http.StatusOK)
	}
	NewTracer("control-plane", exporter).Handler(h).ServeHTTP(httptest.NewRecorder(), req)
	if got := header.Get(tracestateHeader); got != state {
		t.Errorf("tracestate on the hop = %q, want it carried through as %q", got, state)
	}
	spans := exporter.finished()
	if len(spans) != 1 {
		t.Fatalf("want 1 span, got %d", len(spans))
	}
	if got := spans[0].ctx.state; got != state {
		t.Errorf("span tracestate = %q, want %q", got, state)
	}
}

// TestUnsampledTraceIsPropagatedButNotExported is the halfway case the End
// comment describes: a gateway that decided not to sample must not end up with
// the request split into two traces, so the span is still minted and still
// propagated — it is only the export that is skipped.
func TestUnsampledTraceIsPropagatedButNotExported(t *testing.T) {
	exporter := &recordingExporter{}
	header := http.Header{}
	minted := false
	serveTraced(exporter, unsampledParent, func(w http.ResponseWriter, r *http.Request) {
		ctx, span := StartSpan(r.Context(), "GET /work/tasks/turns", SpanKindClient)
		minted = span != nil
		Inject(ctx, header)
		span.End()
		w.WriteHeader(http.StatusOK)
	})
	if !minted {
		t.Error("an unsampled request minted no span, so a downstream service would start a second trace")
	}
	if got := exporter.finished(); len(got) != 0 {
		t.Errorf("an unsampled trace exported %d spans", len(got))
	}
	got := header.Get(traceparentHeader)
	if !strings.HasPrefix(got, "00-"+parentTraceID+"-") || !strings.HasSuffix(got, "-00") {
		t.Errorf("traceparent = %q, want trace %s with the sampled bit still clear", got, parentTraceID)
	}
}

// TestServerSpanReportsTheStatusTheHandlerWrote: the recorder only intercepts
// WriteHeader and Write, so the case that actually breaks is a handler that
// writes a body without a status.
func TestServerSpanReportsTheStatusTheHandlerWrote(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{
		{"explicit status", http.StatusNotFound},
		{"body without status", http.StatusOK},
		{"first status wins", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exporter := &recordingExporter{}
			serveTraced(exporter, sampledParent, func(w http.ResponseWriter, r *http.Request) {
				switch tc.name {
				case "explicit status":
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"error":"not found"}`))
				case "body without status":
					_, _ = w.Write([]byte(`{"turns":[]}`))
				case "first status wins":
					w.WriteHeader(http.StatusBadRequest)
					w.WriteHeader(http.StatusInternalServerError)
				}
			})
			spans := exporter.finished()
			if len(spans) != 1 {
				t.Fatalf("want 1 span, got %d", len(spans))
			}
			if got := attrOf(spans[0], "http.response.status_code"); got != tc.want {
				t.Errorf("http.response.status_code = %v, want %d", got, tc.want)
			}
		})
	}
}

// TestFailKeepsTheErrorAndEndExportsOnce: a boundary that fails is often ended
// both on the error path and by its own defer, and a span exported twice shows
// one read as two in the trace view.
func TestFailKeepsTheErrorAndEndExportsOnce(t *testing.T) {
	exporter := &recordingExporter{}
	serveTraced(exporter, sampledParent, func(w http.ResponseWriter, r *http.Request) {
		_, span := StartSpan(r.Context(), "GET /work/tasks/turns", SpanKindClient)
		span.Fail(errors.New("agent returned 503"))
		span.Fail(nil)
		span.End()
		span.End()
		w.WriteHeader(http.StatusOK)
	})
	spans := exporter.finished()
	if len(spans) != 2 {
		t.Fatalf("want 2 spans (the hop once, the server span), got %d", len(spans))
	}
	hop := spans[0]
	if hop.status != statusError {
		t.Errorf("status = %d, want %d", hop.status, statusError)
	}
	if hop.message != "agent returned 503" {
		t.Errorf("message = %q, want the error's own text", hop.message)
	}
}

// TestOTLPJSONEncodesIdsAndNanosAsStrings guards the encoding contract a
// collector rejects a payload over: OTLP/HTTP JSON carries 64-bit fields as
// strings, and a span that ended without a failure must carry no status at all
// rather than an explicit OK.
func TestOTLPJSONEncodesIdsAndNanosAsStrings(t *testing.T) {
	tracer := NewTracer("control-plane", nil)
	failed := tracer.newSpan(testTraceID, testParentSpanID, "", traceFlagSampled, turnsRoute, SpanKindServer)
	failed.SetAttr("http.response.status_code", 503)
	failed.SetAttr("work.turns.count", int64(984))
	failed.SetAttr("session.found", true)
	failed.Fail(errors.New("agent returned 503"))
	failed.End()
	clean := tracer.newSpan(testTraceID, testParentSpanID, "", traceFlagSampled, "encode page", SpanKindInternal)
	clean.End()

	payload, err := encodeOTLPTraces("control-plane", []*Span{failed, clean})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	// The quote right after each colon is the whole point — a JSON number here
	// loses the low digits in any reader that parses it as a double.
	for _, want := range []string{`"startTimeUnixNano":"`, `"endTimeUnixNano":"`, `"intValue":"`} {
		if !strings.Contains(string(payload), want) {
			t.Errorf("payload does not carry %s as a string:\n%s", want, payload)
		}
	}
	var decoded otlpPayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("a collector could not read the payload back: %v\n%s", err, payload)
	}
	if len(decoded.ResourceSpans) != 1 || len(decoded.ResourceSpans[0].ScopeSpans) != 1 {
		t.Fatalf("payload shape = %+v", decoded)
	}
	resource := decoded.ResourceSpans[0]
	attrs := resource.Resource.Attributes
	if len(attrs) != 1 || attrs[0].Key != "service.name" || attrs[0].Value.String == nil ||
		*attrs[0].Value.String != "control-plane" {
		t.Errorf("resource attributes = %+v, want service.name=control-plane", attrs)
	}
	if got := resource.ScopeSpans[0].Scope.Name; got != scopeName {
		t.Errorf("scope = %q, want %q", got, scopeName)
	}
	spans := resource.ScopeSpans[0].Spans
	if len(spans) != 2 {
		t.Fatalf("want 2 spans, got %d", len(spans))
	}
	if spans[0].TraceID != parentTraceID || spans[0].ParentSpanID != parentSpanID {
		t.Errorf("ids = %s/%s, want %s/%s", spans[0].TraceID, spans[0].ParentSpanID, parentTraceID, parentSpanID)
	}
	if spans[0].Kind != int(SpanKindServer) {
		t.Errorf("kind = %d, want %d", spans[0].Kind, SpanKindServer)
	}
	if spans[0].Status == nil || spans[0].Status.Code != statusError ||
		spans[0].Status.Message != "agent returned 503" {
		t.Errorf("status = %+v, want the error status and message", spans[0].Status)
	}
	if spans[1].Status != nil {
		t.Errorf("a span that did not fail carries status %+v, want it left unset", spans[1].Status)
	}
}

// TestExporterAppendsTheOTLPTracesPath: the env takes a base URL by the OTLP
// convention, so an operator who writes the collector's root — with or without
// a trailing slash — must not end up posting to the wrong path.
func TestExporterAppendsTheOTLPTracesPath(t *testing.T) {
	const base = "http://alloy.alloy.svc.cluster.local:4318"
	for _, given := range []string{base, base + "/", base + "///"} {
		if got := NewOTLPExporter(given, "control-plane", nil).endpoint; got != base+otlpTracesPath {
			t.Errorf("endpoint for %q = %q, want %q", given, got, base+otlpTracesPath)
		}
	}
}

// TestExporterDropsInsteadOfBlocking is the package comment's load-shedding
// rule. Run is never started here, which is the collector that has stopped
// answering: the API must lose spans rather than block a request behind it. A
// blocking queue fails this test by timing out, which is the right signal.
func TestExporterDropsInsteadOfBlocking(t *testing.T) {
	const overflow = 10
	exporter := NewOTLPExporter("http://collector.invalid:4318", "control-plane", nil)
	tracer := NewTracer("control-plane", exporter)
	for i := 0; i < otlpQueueDepth+overflow; i++ {
		tracer.newSpan(testTraceID, testParentSpanID, "", traceFlagSampled, "encode page", SpanKindInternal).End()
	}
	if got := exporter.Dropped(); got != overflow {
		t.Errorf("dropped = %d, want %d — the queue past %d must shed, not wait", got, overflow, otlpQueueDepth)
	}
}

// TestRunPostsOneBatchOfOTLPJSON exercises the whole export path against a
// stand-in collector: the path the base URL resolves to, the content type, and
// a body the collector side can parse. Shutdown is what makes it deterministic —
// it drains and waits for that flush, so the test never sleeps on the batch
// interval.
func TestRunPostsOneBatchOfOTLPJSON(t *testing.T) {
	type post struct {
		path        string
		contentType string
		body        []byte
	}
	posts := make(chan post, 4)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		posts <- post{path: r.URL.Path, contentType: r.Header.Get("Content-Type"), body: body}
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()

	exporter := NewOTLPExporter(collector.URL, "control-plane", nil)
	go exporter.Run()
	tracer := NewTracer("control-plane", exporter)
	tracer.newSpan(testTraceID, testParentSpanID, "", traceFlagSampled, turnsRoute, SpanKindServer).End()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exporter.Shutdown(ctx)

	select {
	case got := <-posts:
		if got.path != otlpTracesPath {
			t.Errorf("posted to %q, want %q", got.path, otlpTracesPath)
		}
		if got.contentType != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got.contentType)
		}
		var decoded otlpPayload
		if err := json.Unmarshal(got.body, &decoded); err != nil {
			t.Fatalf("the collector could not read the batch: %v\n%s", err, got.body)
		}
		if len(decoded.ResourceSpans) != 1 || len(decoded.ResourceSpans[0].ScopeSpans) != 1 ||
			len(decoded.ResourceSpans[0].ScopeSpans[0].Spans) != 1 {
			t.Errorf("batch shape = %+v, want one span under one resource", decoded)
		}
	default:
		t.Fatal("the collector received no batch, so Shutdown returned without flushing")
	}
	if got := exporter.Dropped(); got != 0 {
		t.Errorf("dropped = %d, want none", got)
	}
}
