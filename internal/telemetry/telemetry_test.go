package telemetry

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestMetricsExposition(t *testing.T) {
	m := NewMetrics()
	m.Inc("baton_requests_total", Labels{"tenant": "t1"})
	m.Inc("baton_requests_total", Labels{"tenant": "t1"})
	m.SetGauge("baton_active", 2, nil)
	m.Observe("baton_latency_ms", 3, Labels{"mode": "strict"})
	m.Observe("baton_latency_ms", 12, Labels{"mode": "strict"})
	var b bytes.Buffer
	if err := m.Write(&b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, `baton_requests_total{tenant="t1"} 2`) {
		t.Fatalf("missing counter: %s", out)
	}
	if !strings.Contains(out, "baton_active 2") {
		t.Fatalf("missing gauge: %s", out)
	}
	if !strings.Contains(out, `baton_latency_ms_count{mode="strict"} 2`) {
		t.Fatalf("missing histogram: %s", out)
	}
	if !strings.Contains(out, `baton_latency_ms_bucket{le="+Inf",mode="strict"} 2`) &&
		!strings.Contains(out, `baton_latency_ms_bucket{mode="strict",le="+Inf"} 2`) {
		t.Fatalf("missing +Inf bucket: %s", out)
	}
	if m.Value("baton_requests_total", Labels{"tenant": "t1"}) != 2 {
		t.Fatal("Value wrong")
	}
}

func TestTraceContextAndSpan(t *testing.T) {
	tc := NewTraceContext()
	if len(tc.TraceID) != 32 || len(tc.SpanID) != 16 {
		t.Fatalf("%+v", tc)
	}
	got, ok := ParseTraceparent(tc.Header())
	if !ok || got.TraceID != tc.TraceID || got.SpanID != tc.SpanID {
		t.Fatalf("%+v %v", got, ok)
	}
	if _, ok := ParseTraceparent("00-bad"); ok {
		t.Fatal("bad traceparent accepted")
	}
	tr := NewTracer("baton", "")
	ctx, sp := tr.Start(context.Background(), "test")
	sp.SetAttr("path", "/v1/chat/completions")
	sp.Finish(nil)
	if tc, ok := TraceFromContext(ctx); !ok || tc.TraceID == "" {
		t.Fatal("trace context not attached")
	}
}
