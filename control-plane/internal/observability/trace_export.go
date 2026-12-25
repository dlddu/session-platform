// The OTLP/HTTP side of the tracer: finished spans batched onto a collector.
//
// JSON rather than protobuf (opentelemetry.io/docs/specs/otlp, "OTLP/HTTP
// JSON"): it is a first-class OTLP encoding every collector accepts, and it is
// the one this package can emit with the standard library alone. The cost is
// payload size, which is bounded here by the batch size rather than by the
// encoding.
//
// The queue drops rather than blocks. A collector that stops answering must not
// be able to hold a request open — the span is the measurement of the request,
// never the request itself — so a full queue loses spans and says so in a
// counter instead of applying backpressure to the API.
package observability

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// otlpTracesPath is where OTLP/HTTP puts traces under the configured base
	// endpoint. Appending it here is why the endpoint env takes a base URL, as
	// the OTLP env conventions define it.
	otlpTracesPath = "/v1/traces"

	// otlpBatchMax and otlpBatchInterval bound how long a finished span waits
	// and how large one POST gets.
	otlpBatchMax      = 256
	otlpBatchInterval = 2 * time.Second

	// otlpQueueDepth is how many finished spans may wait for the next flush.
	// Past it, spans are dropped: see the package comment on why this is not a
	// blocking queue.
	otlpQueueDepth = 2048

	// otlpExportTimeout bounds one POST. A collector that is merely slow must
	// not accumulate in-flight exports.
	otlpExportTimeout = 5 * time.Second
)

// OTLPExporter batches finished spans and POSTs them as OTLP/HTTP JSON.
type OTLPExporter struct {
	endpoint string
	service  string
	client   *http.Client
	logger   *slog.Logger

	queue   chan *Span
	dropped atomic.Int64

	stopOnce sync.Once
	stopped  chan struct{}
	done     chan struct{}
}

// NewOTLPExporter builds an exporter posting to endpoint, which is an OTLP/HTTP
// base URL ("http://alloy.alloy.svc.cluster.local:4318"). It carries no
// credential: the destination this is wired to is an in-cluster collector, and
// keeping auth out means there is no token for a span or a log line to leak.
func NewOTLPExporter(endpoint, service string, logger *slog.Logger) *OTLPExporter {
	return &OTLPExporter{
		endpoint: strings.TrimRight(endpoint, "/") + otlpTracesPath,
		service:  service,
		client:   &http.Client{Timeout: otlpExportTimeout},
		logger:   logger,
		queue:    make(chan *Span, otlpQueueDepth),
		stopped:  make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// Export queues finished spans. It never blocks.
func (e *OTLPExporter) Export(spans []*Span) {
	for _, span := range spans {
		select {
		case e.queue <- span:
		default:
			e.dropped.Add(1)
		}
	}
}

// Dropped is how many spans the queue has lost since start, for a log line
// that has to say the trace view is incomplete.
func (e *OTLPExporter) Dropped() int64 { return e.dropped.Load() }

// Run drains the queue until Shutdown. It is one goroutine, so exports never
// overlap and the collector sees batches in the order they closed.
func (e *OTLPExporter) Run() {
	defer close(e.done)
	ticker := time.NewTicker(otlpBatchInterval)
	defer ticker.Stop()
	batch := make([]*Span, 0, otlpBatchMax)
	for {
		select {
		case span := <-e.queue:
			batch = append(batch, span)
			if len(batch) >= otlpBatchMax {
				e.flush(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				e.flush(batch)
				batch = batch[:0]
			}
		case <-e.stopped:
			batch = e.drain(batch)
			if len(batch) > 0 {
				e.flush(batch)
			}
			return
		}
	}
}

// drain takes whatever is already queued at shutdown. Only what is there now:
// a span closing after the stop signal belongs to a request this process is no
// longer serving.
func (e *OTLPExporter) drain(batch []*Span) []*Span {
	for {
		select {
		case span := <-e.queue:
			batch = append(batch, span)
			if len(batch) >= otlpBatchMax {
				e.flush(batch)
				batch = batch[:0]
			}
		default:
			return batch
		}
	}
}

// Shutdown stops the drain loop and waits for its last flush, bounded by ctx.
func (e *OTLPExporter) Shutdown(ctx context.Context) {
	e.stopOnce.Do(func() { close(e.stopped) })
	select {
	case <-e.done:
	case <-ctx.Done():
	}
}

// flush posts one batch. A failed export is logged once and the batch is
// dropped: retrying spans would grow the queue behind a collector that is
// already not answering.
func (e *OTLPExporter) flush(batch []*Span) {
	payload, err := encodeOTLPTraces(e.service, batch)
	if err != nil {
		e.log("trace export encode failed", err, len(batch))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), otlpExportTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(payload))
	if err != nil {
		e.log("trace export request failed", err, len(batch))
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		e.log("trace export failed", err, len(batch))
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		e.log("trace export refused", fmt.Errorf("collector returned %d", resp.StatusCode), len(batch))
	}
}

func (e *OTLPExporter) log(message string, err error, spans int) {
	if e.logger == nil {
		return
	}
	e.logger.Warn(message, "err", err, "spans", spans, "endpoint", e.endpoint)
}

// ---- OTLP/HTTP JSON encoding ----

type otlpPayload struct {
	ResourceSpans []otlpResourceSpans `json:"resourceSpans"`
}

type otlpResourceSpans struct {
	Resource   otlpResource     `json:"resource"`
	ScopeSpans []otlpScopeSpans `json:"scopeSpans"`
}

type otlpResource struct {
	Attributes []otlpKeyValue `json:"attributes"`
}

type otlpScopeSpans struct {
	Scope otlpScope  `json:"scope"`
	Spans []otlpSpan `json:"spans"`
}

type otlpScope struct {
	Name string `json:"name"`
}

type otlpSpan struct {
	TraceID           string         `json:"traceId"`
	SpanID            string         `json:"spanId"`
	ParentSpanID      string         `json:"parentSpanId,omitempty"`
	TraceState        string         `json:"traceState,omitempty"`
	Name              string         `json:"name"`
	Kind              int            `json:"kind"`
	StartTimeUnixNano string         `json:"startTimeUnixNano"`
	EndTimeUnixNano   string         `json:"endTimeUnixNano"`
	Attributes        []otlpKeyValue `json:"attributes,omitempty"`
	Status            *otlpStatus    `json:"status,omitempty"`
}

type otlpStatus struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

type otlpKeyValue struct {
	Key   string       `json:"key"`
	Value otlpAnyValue `json:"value"`
}

// otlpAnyValue is OTLP's AnyValue with only the three shapes a span here can
// hold. Nanosecond fields are strings because OTLP/HTTP JSON encodes 64-bit
// integers as strings — a JSON number loses nanosecond precision in any reader
// that parses it as a double, which is every JavaScript one.
type otlpAnyValue struct {
	String *string `json:"stringValue,omitempty"`
	Int    *string `json:"intValue,omitempty"`
	Bool   *bool   `json:"boolValue,omitempty"`
}

// scopeName identifies the instrumentation these spans come from, which is
// this package rather than a library version.
const scopeName = "github.com/dlddu/session-platform/control-plane/internal/observability"

func encodeOTLPTraces(service string, batch []*Span) ([]byte, error) {
	spans := make([]otlpSpan, 0, len(batch))
	for _, span := range batch {
		spans = append(spans, span.otlp())
	}
	return json.Marshal(otlpPayload{ResourceSpans: []otlpResourceSpans{{
		Resource: otlpResource{Attributes: []otlpKeyValue{stringAttr("service.name", service)}},
		ScopeSpans: []otlpScopeSpans{{
			Scope: otlpScope{Name: scopeName},
			Spans: spans,
		}},
	}}})
}

func (s *Span) otlp() otlpSpan {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := otlpSpan{
		TraceID:           hex.EncodeToString(s.ctx.traceID[:]),
		SpanID:            hex.EncodeToString(s.ctx.spanID[:]),
		TraceState:        s.ctx.state,
		Name:              s.name,
		Kind:              int(s.kind),
		StartTimeUnixNano: strconv.FormatInt(s.start.UnixNano(), 10),
		EndTimeUnixNano:   strconv.FormatInt(s.end.UnixNano(), 10),
	}
	if s.parent != ([8]byte{}) {
		out.ParentSpanID = hex.EncodeToString(s.parent[:])
	}
	for _, attr := range s.attrs {
		switch v := attr.value.(type) {
		case string:
			out.Attributes = append(out.Attributes, stringAttr(attr.key, v))
		case int:
			out.Attributes = append(out.Attributes, intAttr(attr.key, int64(v)))
		case int64:
			out.Attributes = append(out.Attributes, intAttr(attr.key, v))
		case bool:
			out.Attributes = append(out.Attributes, boolAttr(attr.key, v))
		}
	}
	if s.status != 0 {
		out.Status = &otlpStatus{Code: s.status, Message: s.message}
	}
	return out
}

func stringAttr(key, value string) otlpKeyValue {
	return otlpKeyValue{Key: key, Value: otlpAnyValue{String: &value}}
}

func intAttr(key string, value int64) otlpKeyValue {
	text := strconv.FormatInt(value, 10)
	return otlpKeyValue{Key: key, Value: otlpAnyValue{Int: &text}}
}

func boolAttr(key string, value bool) otlpKeyValue {
	return otlpKeyValue{Key: key, Value: otlpAnyValue{Bool: &value}}
}
