package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type traceKey struct{}

// TraceContext is a W3C traceparent.
type TraceContext struct {
	TraceID string
	SpanID  string
	Sampled bool
}

func NewTraceContext() TraceContext {
	var tb [16]byte
	var sb [8]byte
	_, _ = rand.Read(tb[:])
	_, _ = rand.Read(sb[:])
	tc := TraceContext{TraceID: hex.EncodeToString(tb[:]), SpanID: hex.EncodeToString(sb[:]), Sampled: true}
	if tc.TraceID == strings.Repeat("0", 32) {
		tc.TraceID = strings.Repeat("1", 32)
	}
	return tc
}

func ParseTraceparent(v string) (TraceContext, bool) {
	parts := strings.Split(v, "-")
	if len(parts) != 4 {
		return TraceContext{}, false
	}
	if len(parts[1]) != 32 || len(parts[2]) != 16 {
		return TraceContext{}, false
	}
	if _, err := hex.DecodeString(parts[1]); err != nil {
		return TraceContext{}, false
	}
	if _, err := hex.DecodeString(parts[2]); err != nil {
		return TraceContext{}, false
	}
	return TraceContext{TraceID: parts[1], SpanID: parts[2], Sampled: parts[3] != "00"}, true
}

func (tc TraceContext) Header() string {
	flags := "00"
	if tc.Sampled {
		flags = "01"
	}
	return "00-" + tc.TraceID + "-" + tc.SpanID + "-" + flags
}

func WithTraceContext(ctx context.Context, tc TraceContext) context.Context {
	return context.WithValue(ctx, traceKey{}, tc)
}

func TraceFromContext(ctx context.Context) (TraceContext, bool) {
	tc, ok := ctx.Value(traceKey{}).(TraceContext)
	return tc, ok
}

// Span is a minimal span suitable for structured logs and OTLP export.
type Span struct {
	Name   string
	Trace  TraceContext
	Start  time.Time
	End    time.Time
	Status int
	Attrs  map[string]any
	tracer *Tracer
}

func (s *Span) SetAttr(k string, v any) {
	if s.Attrs == nil {
		s.Attrs = map[string]any{}
	}
	s.Attrs[k] = v
}

func (s *Span) Finish(err error) {
	s.End = time.Now()
	if err != nil {
		s.Status = 2
		s.SetAttr("error", err.Error())
	}
	if s.tracer != nil {
		s.tracer.enqueue(*s)
	}
}

// Tracer creates spans and optionally exports them via OTLP/HTTP JSON.
type Tracer struct {
	Service  string
	Endpoint string
	client   *http.Client
	mu       sync.Mutex
	queue    []Span
	maxQueue int
}

func NewTracer(service, endpoint string) *Tracer {
	return &Tracer{
		Service: service, Endpoint: strings.TrimRight(endpoint, "/"),
		client: &http.Client{Timeout: 5 * time.Second}, maxQueue: 4096,
	}
}

func (t *Tracer) Start(ctx context.Context, name string) (context.Context, *Span) {
	tc, ok := TraceFromContext(ctx)
	if !ok {
		tc = NewTraceContext()
		ctx = WithTraceContext(ctx, tc)
	}
	sp := &Span{Name: name, Trace: tc, Start: time.Now(), Attrs: map[string]any{}, tracer: t}
	return ctx, sp
}

func (t *Tracer) enqueue(s Span) {
	if t.Endpoint == "" {
		return
	}
	t.mu.Lock()
	if len(t.queue) >= t.maxQueue {
		t.queue = t.queue[1:]
	}
	t.queue = append(t.queue, s)
	batch := append([]Span(nil), t.queue...)
	if len(t.queue) >= 64 {
		t.queue = t.queue[:0]
	} else {
		batch = nil
	}
	t.mu.Unlock()
	if len(batch) > 0 {
		go t.export(batch)
	}
}

// Flush exports any queued spans. Call at shutdown.
func (t *Tracer) Flush() {
	if t.Endpoint == "" {
		return
	}
	t.mu.Lock()
	batch := t.queue
	t.queue = nil
	t.mu.Unlock()
	if len(batch) > 0 {
		t.export(batch)
	}
}

func (t *Tracer) export(spans []Span) {
	type attr struct {
		Key   string `json:"key"`
		Value struct {
			StringValue string `json:"stringValue,omitempty"`
			IntValue    string `json:"intValue,omitempty"`
			BoolValue   bool   `json:"boolValue,omitempty"`
		} `json:"value"`
	}
	toAttrs := func(m map[string]any) []attr {
		out := make([]attr, 0, len(m))
		for k, v := range m {
			a := attr{Key: k}
			switch x := v.(type) {
			case string:
				a.Value.StringValue = x
			case int:
				a.Value.IntValue = fmt.Sprint(x)
			case int64:
				a.Value.IntValue = fmt.Sprint(x)
			case bool:
				a.Value.BoolValue = x
			default:
				a.Value.StringValue = fmt.Sprint(x)
			}
			out = append(out, a)
		}
		return out
	}
	type otlpSpan struct {
		TraceID           string `json:"traceId"`
		SpanID            string `json:"spanId"`
		Name              string `json:"name"`
		Kind              int    `json:"kind"`
		StartTimeUnixNano string `json:"startTimeUnixNano"`
		EndTimeUnixNano   string `json:"endTimeUnixNano"`
		Attributes        []attr `json:"attributes,omitempty"`
		Status            struct {
			Code int `json:"code"`
		} `json:"status"`
	}
	os := make([]otlpSpan, 0, len(spans))
	for _, s := range spans {
		var sp otlpSpan
		sp.TraceID = s.Trace.TraceID
		sp.SpanID = s.Trace.SpanID
		sp.Name = s.Name
		sp.Kind = 2
		sp.StartTimeUnixNano = fmt.Sprint(s.Start.UnixNano())
		sp.EndTimeUnixNano = fmt.Sprint(s.End.UnixNano())
		sp.Attributes = toAttrs(s.Attrs)
		sp.Status.Code = s.Status
		os = append(os, sp)
	}
	payload := map[string]any{
		"resourceSpans": []any{map[string]any{
			"resource": map[string]any{"attributes": []any{map[string]any{
				"key": "service.name", "value": map[string]string{"stringValue": t.Service},
			}}},
			"scopeSpans": []any{map[string]any{
				"scope": map[string]string{"name": "baton"},
				"spans": os,
			}},
		}},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, t.Endpoint+"/v1/traces", bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := t.client.Do(req)
	if err == nil {
		resp.Body.Close()
	}
}
