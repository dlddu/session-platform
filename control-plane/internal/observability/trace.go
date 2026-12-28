// Distributed tracing for the control plane's own request path.
//
// What this exists to answer: a caller's trace used to stop at the gateway. On
// 2026-12-21 a Tempo trace of Pocket Aide's task-materials screen
// (7c6fa57f478c2ddd967b8f294f59b12e) spent 1.923s of its 2.286s inside one
// `HTTP GET` span onto this API and showed nothing underneath — the three
// apiserver reads, the hop onto the session pod and the encode were one opaque
// block, so there was no way to tell a slow store read from a slow session pod.
//
// Why it is written here rather than taken from the OpenTelemetry SDK: this
// package already hand-writes its Prometheus exposition for the same reason
// (see the package comment in metrics.go) — the control plane carries no
// observability vendor dependency, and what it needs on this path is W3C
// context propagation plus a span per boundary, which is a small closed
// surface. The wire format it emits is OTLP/HTTP JSON (trace_export.go), so
// the collector side is the standard one.
//
// Two rules this file keeps, because a span is read by whoever is debugging and
// is retained outside this cluster:
//
//   - A span carries no request body and no credential. Attributes are set from
//     route templates, record ids, counts and statuses only; headers and bodies
//     never reach a span.
//   - A request that arrives without a `traceparent` starts no trace. The spans
//     here exist to continue somebody else's trace, and minting a root per
//     request would export a trace nobody asked for on every health probe.
package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"
)

// SpanKind is the OTLP span kind. Only the three this path has are named: work
// this process does itself, a server span for the request it answers, and a
// client span for a hop it makes onto something else.
type SpanKind int

const (
	SpanKindInternal SpanKind = 1
	SpanKindServer   SpanKind = 2
	SpanKindClient   SpanKind = 3
)

// statusError is OTLP's STATUS_CODE_ERROR. A span that ends without a failure
// is left unset rather than marked OK, which is what the OTLP default means.
const statusError = 2

// traceFlagSampled is the W3C `sampled` bit of traceparent's flags byte.
const traceFlagSampled byte = 0x01

// traceparentHeader and tracestateHeader are the W3C trace context headers
// (www.w3.org/TR/trace-context). The gateway in front of this API sets both.
const (
	traceparentHeader = "traceparent"
	tracestateHeader  = "tracestate"
)

// SpanExporter receives finished sampled spans. It is an interface so the
// tracer can be exercised without a collector.
type SpanExporter interface {
	Export(spans []*Span)
}

// Tracer mints spans for one service identity.
type Tracer struct {
	service  string
	exporter SpanExporter
}

// NewTracer returns a tracer that reports spans as service and hands finished
// sampled ones to exporter. A nil exporter makes every span a no-op, which is
// how tracing stays off where no collector is configured.
func NewTracer(service string, exporter SpanExporter) *Tracer {
	return &Tracer{service: service, exporter: exporter}
}

// Service is the identity this tracer's spans are reported under.
func (t *Tracer) Service() string { return t.service }

// traceContext is one position in a trace: the W3C ids and flags, plus the
// vendor state carried through untouched.
type traceContext struct {
	traceID [16]byte
	spanID  [8]byte
	flags   byte
	state   string
}

func (c traceContext) sampled() bool { return c.flags&traceFlagSampled != 0 }

// Span is one measured boundary. Every method tolerates a nil receiver, so a
// caller never guards the instrumentation it adds — an unsampled request and a
// process with no collector both hand back nil.
type Span struct {
	tracer *Tracer
	parent [8]byte
	ctx    traceContext
	kind   SpanKind

	mu      sync.Mutex
	name    string
	start   time.Time
	end     time.Time
	attrs   []spanAttr
	status  int
	message string
}

type spanAttr struct {
	key   string
	value any
}

type tracerKey struct{}
type spanKey struct{}

// WithTracer puts the tracer on ctx so that the boundaries further down —
// which take no constructor argument of their own — can mint child spans from
// the request's own context.
func WithTracer(ctx context.Context, t *Tracer) context.Context {
	if t == nil {
		return ctx
	}
	return context.WithValue(ctx, tracerKey{}, t)
}

// tracerFrom reads the tracer ctx carries, if any.
func tracerFrom(ctx context.Context) *Tracer {
	t, _ := ctx.Value(tracerKey{}).(*Tracer)
	return t
}

// SpanFromContext is the span the current boundary is inside, or nil.
func SpanFromContext(ctx context.Context) *Span {
	s, _ := ctx.Value(spanKey{}).(*Span)
	return s
}

// StartSpan begins a child of whatever span or inherited trace context ctx
// carries. It returns nil — and an unchanged ctx — when there is no trace to
// continue, so instrumentation costs an interface check on an untraced
// request.
func StartSpan(ctx context.Context, name string, kind SpanKind) (context.Context, *Span) {
	tracer := tracerFrom(ctx)
	if tracer == nil {
		return ctx, nil
	}
	parent, ok := parentContext(ctx)
	if !ok {
		return ctx, nil
	}
	span := tracer.newSpan(parent.traceID, parent.spanID, parent.state, parent.flags, name, kind)
	return context.WithValue(ctx, spanKey{}, span), span
}

// parentContext is the trace position a new child hangs from: the span this
// code is already inside, or the context the request arrived with.
func parentContext(ctx context.Context) (traceContext, bool) {
	if s := SpanFromContext(ctx); s != nil {
		return traceContext{traceID: s.ctx.traceID, spanID: s.ctx.spanID, flags: s.ctx.flags, state: s.ctx.state}, true
	}
	if c, ok := ctx.Value(inheritedKey{}).(traceContext); ok {
		return c, true
	}
	return traceContext{}, false
}

type inheritedKey struct{}

// newSpan mints a child span id under an existing trace id.
func (t *Tracer) newSpan(traceID [16]byte, parent [8]byte, state string, flags byte, name string, kind SpanKind) *Span {
	span := &Span{
		tracer: t,
		parent: parent,
		ctx:    traceContext{traceID: traceID, state: state, flags: flags},
		kind:   kind,
		name:   name,
		start:  time.Now(),
	}
	_, _ = rand.Read(span.ctx.spanID[:])
	return span
}

// SetName replaces the span's name. The server span is opened before the mux
// has matched a route, so the name it can end with — the route template — is
// only knowable from inside the handler.
func (s *Span) SetName(name string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.name = name
}

// SetName names the span ctx is inside, if any.
func SetName(ctx context.Context, name string) { SpanFromContext(ctx).SetName(name) }

// SetAttr records one attribute. string, int, int64 and bool values are
// carried; anything else is dropped rather than stringified, so a struct
// holding a body or a credential cannot reach the collector by accident.
func (s *Span) SetAttr(key string, value any) {
	if s == nil {
		return
	}
	switch value.(type) {
	case string, int, int64, bool:
	default:
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attrs = append(s.attrs, spanAttr{key: key, value: value})
}

// Fail marks the span as the error it ended in. The message is the error's
// own text, which on this path names the pod, the status and the class — the
// agent and store errors are built that way (adapter/agent/work.go) and carry
// no caller input.
func (s *Span) Fail(err error) {
	if s == nil || err == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = statusError
	s.message = err.Error()
}

// End closes the span and hands it to the exporter when the trace is sampled.
// An unsampled span is still minted and still propagates its ids downstream,
// which is what keeps a sampling decision made at the gateway from splitting
// one trace into two.
func (s *Span) End() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if !s.end.IsZero() {
		s.mu.Unlock()
		return
	}
	s.end = time.Now()
	s.mu.Unlock()
	if s.tracer.exporter == nil || !s.ctx.sampled() {
		return
	}
	s.tracer.exporter.Export([]*Span{s})
}

// TraceID is the hex trace id this span belongs to, for a log line that has to
// point at the trace.
func (s *Span) TraceID() string {
	if s == nil {
		return ""
	}
	return hex.EncodeToString(s.ctx.traceID[:])
}

// Handler starts a server span for each request that arrives with a trace
// context and makes the tracer available to everything the handler calls.
//
// The span is named by method and raw path at this point and renamed by the
// route that matches (SetName): naming it from the path alone would put
// session and task ids in span names, which is both unbounded and more than a
// trace needs to say.
func (t *Tracer) Handler(next http.Handler) http.Handler {
	if t == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parent, ok := ParseTraceparent(r.Header.Get(traceparentHeader))
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		parent.state = r.Header.Get(tracestateHeader)
		ctx := context.WithValue(r.Context(), inheritedKey{}, parent)
		ctx = WithTracer(ctx, t)
		ctx, span := StartSpan(ctx, r.Method+" "+r.URL.Path, SpanKindServer)
		span.SetAttr("http.request.method", r.Method)
		span.SetAttr("url.path", r.URL.Path)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			span.SetAttr("http.response.status_code", recorder.status)
			span.End()
		}()
		next.ServeHTTP(recorder, r.WithContext(ctx))
	})
}

// statusRecorder remembers the status the handler wrote so the server span can
// report it. It wraps every route, the session event stream included, so it has
// to pass Flush through: that handler refuses a writer that is not a Flusher.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if !r.written {
		r.status = status
		r.written = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.written = true
	return r.ResponseWriter.Write(b)
}

// Flush forwards to the wrapped writer. A flush before any write sends a 200.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		r.written = true
		f.Flush()
	}
}

// Inject writes the current trace position into outgoing request headers, so
// the next service's spans hang under this one's rather than starting a second
// trace. It writes nothing when ctx carries no trace.
func Inject(ctx context.Context, header http.Header) {
	parent, ok := parentContext(ctx)
	if !ok {
		return
	}
	header.Set(traceparentHeader, formatTraceparent(parent))
	if parent.state != "" {
		header.Set(tracestateHeader, parent.state)
	}
}

// ParseTraceparent reads a W3C traceparent. Only version 00 is accepted, and
// an all-zero trace or span id is refused: both are what the spec calls
// invalid, and treating one as a parent would attach these spans to a trace
// that cannot be looked up.
func ParseTraceparent(raw string) (traceContext, bool) {
	parts := strings.Split(strings.TrimSpace(raw), "-")
	if len(parts) != 4 || parts[0] != "00" || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return traceContext{}, false
	}
	var c traceContext
	traceID, err := hex.DecodeString(parts[1])
	if err != nil {
		return traceContext{}, false
	}
	spanID, err := hex.DecodeString(parts[2])
	if err != nil {
		return traceContext{}, false
	}
	flags, err := hex.DecodeString(parts[3])
	if err != nil {
		return traceContext{}, false
	}
	copy(c.traceID[:], traceID)
	copy(c.spanID[:], spanID)
	c.flags = flags[0]
	if c.traceID == ([16]byte{}) || c.spanID == ([8]byte{}) {
		return traceContext{}, false
	}
	return c, true
}

func formatTraceparent(c traceContext) string {
	return "00-" + hex.EncodeToString(c.traceID[:]) + "-" + hex.EncodeToString(c.spanID[:]) +
		"-" + hex.EncodeToString([]byte{c.flags})
}
