package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

func BenchmarkGatewayNoTools(b *testing.B) {
	// testing.B has no T; construct the gateway manually through the same path.
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "ok"})
			return &protocol.Usage{PromptTokens: 1, CompletionTokens: 1}, protocol.FinishStop, nil
		}}
	g := benchGatewayWith(b, mb, false)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := chatBody(true, "")
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if code := phase15Do(b, srv.URL, body); code != 200 {
			b.Fatalf("status %d", code)
		}
	}
}

func BenchmarkGatewayTools(b *testing.B) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go","line":1}`}})
			return &protocol.Usage{PromptTokens: 1, CompletionTokens: 1}, protocol.FinishToolCalls, nil
		}}
	g := benchGatewayWith(b, mb, true)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := chatBody(true, editTools)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if code := phase15Do(b, srv.URL, body); code != 200 {
			b.Fatalf("status %d", code)
		}
	}
}

type bHelper interface {
	Helper()
	Fatalf(string, ...any)
}

func benchGatewayWith(tb bHelper, mb *mockBackend, tools bool) *Gateway {
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Security.MaxConcurrent = 256
	cfg.Security.MaxConcurrentPerTenant = 256
	profile := benchProfile()
	rend, _ := model.NewRenderer(profile)
	g, _ := New(Options{Config: cfg, Profile: profile, Renderer: rend, Backend: mb,
		Metrics: telemetry.NewMetrics()})
	return g
}

func phase15Do(tb bHelper, url, body string) int {
	req, _ := http.NewRequest(http.MethodPost, url+"/v1/chat/completions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		tb.Fatalf("request: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

// TestMockConcurrencyLoad measures the gateway with an in-process mock backend.
// It reports latency and resource growth; it is explicitly not inference
// throughput.
func TestMockConcurrencyLoad(t *testing.T) {
	if os.Getenv("BATON_LOAD") == "" {
		t.Skip("set BATON_LOAD=1")
	}
	levels := []int{1, 8, 32, 64, 128}
	out := map[string]any{}
	baseG := runtime.NumGoroutine()
	var baseMem runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&baseMem)
	for _, level := range levels {
		mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
			streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
				emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "ok"})
				return &protocol.Usage{}, protocol.FinishStop, nil
			}}
		g := benchGatewayWith(t, mb, false)
		srv := httptest.NewServer(g.Routes())
		body := chatBody(true, "")
		client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: level, MaxConnsPerHost: level}}
		const total = 1000
		var wg sync.WaitGroup
		var errs atomic.Int64
		lat := make([]float64, 0, total)
		var mu sync.Mutex
		sem := make(chan struct{}, level)
		start := time.Now()
		for i := 0; i < total; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				t0 := time.Now()
				req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				resp, err := client.Do(req)
				if err != nil {
					errs.Add(1)
					return
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs.Add(1)
				}
				mu.Lock()
				lat = append(lat, float64(time.Since(t0).Microseconds())/1000.0)
				mu.Unlock()
			}()
		}
		wg.Wait()
		elapsed := time.Since(start)
		srv.Close()
		sort.Float64s(lat)
		p := func(q float64) float64 {
			if len(lat) == 0 {
				return 0
			}
			return lat[int(q/100*float64(len(lat)-1))]
		}
		runtime.GC()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		out[fmt.Sprint(level)] = map[string]any{
			"requests": total, "errors": errs.Load(), "wall_ms": elapsed.Milliseconds(),
			"rps":    float64(total) / elapsed.Seconds(),
			"p50_ms": p(50), "p95_ms": p(95), "p99_ms": p(99),
			"goroutines_before": baseG, "goroutines_after": runtime.NumGoroutine(),
			"heap_alloc_mb":  float64(mem.HeapAlloc) / (1 << 20),
			"heap_growth_mb": float64(int64(mem.HeapAlloc)-int64(baseMem.HeapAlloc)) / (1 << 20),
		}
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.MkdirAll("../../reports/phase15", 0o755)
	_ = os.WriteFile("../../reports/phase15/CONCURRENCY_MOCK.json", append(b, '\n'), 0o644)
	t.Log(string(b))
}
