package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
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
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TestConcurrencySweep exercises the gateway at increasing concurrency with an
// in-process mock backend. It measures gateway behavior only; it is not
// inference throughput. Set BATON_LOAD=1 to run.
func TestConcurrencySweep(t *testing.T) {
	if os.Getenv("BATON_LOAD") == "" {
		t.Skip("set BATON_LOAD=1")
	}
	levels := []int{1, 10, 50, 100, 250, 500}
	if os.Getenv("BATON_LOAD_FULL") != "" {
		levels = append(levels, 1000)
	}
	out := map[string]any{
		"note":     "in-process mock backend; gateway overhead only",
		"hardware": map[string]any{"gogc": os.Getenv("GOGC"), "gomaxprocs": runtime.GOMAXPROCS(0), "numcpu": runtime.NumCPU()},
	}
	baseG := runtime.NumGoroutine()
	runtime.GC()
	var baseMem runtime.MemStats
	runtime.ReadMemStats(&baseMem)
	for _, level := range levels {
		mb := &mockBackend{name: "mock", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true},
			streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
				emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "ok"})
				return &protocol.Usage{PromptTokens: 1, CompletionTokens: 1}, protocol.FinishStop, nil
			}}
		g := testGateway(t, mb, nil)
		// Raise the admission ceiling so this test measures processing rather
		// than rejection; nil limiters are the documented disabled state.
		g.gate = nil
		g.limiter = nil
		srv := httptest.NewServer(g.Routes())
		body := chatBody(true, "")
		tr := &http.Transport{
			MaxIdleConns: level, MaxIdleConnsPerHost: level, MaxConnsPerHost: level,
			// Windows refuses bursts above the listener backlog. Retry the
			// local dial a few times so the harness measures the gateway rather
			// than the loopback SYN backlog.
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				d := net.Dialer{Timeout: 2 * time.Second}
				var err error
				for i := 0; i < 5; i++ {
					var c net.Conn
					c, err = d.DialContext(ctx, network, addr)
					if err == nil {
						return c, nil
					}
					select {
					case <-ctx.Done():
						return nil, err
					case <-time.After(time.Duration(i+1) * time.Millisecond):
					}
				}
				return nil, err
			},
		}
		client := &http.Client{Transport: tr}
		total := level * 4
		if total < 200 {
			total = 200
		}
		if total > 4000 {
			total = 4000
		}
		// Pre-warm the connection pool so the burst measures processing rather
		// than a simultaneous SYN storm against the loopback listener.
		for i := 0; i < level; i++ {
			req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		var wg sync.WaitGroup
		var errs atomic.Int64
		lat := make([]float64, 0, total)
		var mu sync.Mutex
		var errSamples []string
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
					mu.Lock()
					if len(errSamples) < 3 {
						errSamples = append(errSamples, err.Error())
					}
					mu.Unlock()
					return
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs.Add(1)
				}
				mu.Lock()
				lat = append(lat, float64(time.Since(t0).Nanoseconds())/1e6)
				mu.Unlock()
			}()
		}
		wg.Wait()
		elapsed := time.Since(start)
		tr.CloseIdleConnections()
		srv.Close()
		sort.Float64s(lat)
		pct := func(q float64) float64 {
			if len(lat) == 0 {
				return 0
			}
			return lat[int(q/100*float64(len(lat)-1))]
		}
		runtime.GC()
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		out[fmt.Sprint(level)] = map[string]any{
			"concurrency": level, "requests": total, "errors": errs.Load(),
			"wall_ms": elapsed.Milliseconds(), "rps": float64(total) / elapsed.Seconds(),
			"p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99),
			"goroutines_before": baseG, "goroutines_after": runtime.NumGoroutine(),
			"heap_alloc_mb":  float64(mem.HeapAlloc) / (1 << 20),
			"heap_growth_mb": float64(int64(mem.HeapAlloc)-int64(baseMem.HeapAlloc)) / (1 << 20),
			"error_samples":  errSamples,
		}
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.MkdirAll("../../reports/phase4", 0o755)
	_ = os.WriteFile("../../reports/phase4/CONCURRENCY_SWEEP.json", append(b, '\n'), 0o644)
	t.Log(string(b))
}

// TestHotPathPhase4 measures incremental gateway work with an in-process mock
// backend. Set BATON_BENCH=1 to run and write reports/phase4/HOTPATH.json.
func TestHotPathPhase4(t *testing.T) {
	if os.Getenv("BATON_BENCH") == "" {
		t.Skip("set BATON_BENCH=1")
	}
	mb := &mockBackend{name: "mock", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "ok"})
			return &protocol.Usage{PromptTokens: 8, CompletionTokens: 2}, protocol.FinishStop, nil
		}}
	g := testGateway(t, mb, nil)
	g.gate = nil
	g.limiter = nil
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := chatBody(true, "")
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 16}}
	run := func() float64 {
		t0 := time.Now()
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		return float64(time.Since(t0).Nanoseconds()) / 1e6
	}
	for i := 0; i < 500; i++ {
		run()
	}
	runtime.GC()
	var m0 runtime.MemStats
	runtime.ReadMemStats(&m0)
	g0 := runtime.NumGoroutine()
	const n = 5000
	samples := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		samples = append(samples, run())
	}
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)
	sort.Float64s(samples)
	pct := func(q float64) float64 { return samples[int(q/100*float64(len(samples)-1))] }
	zeros := countZero(samples)
	nonzero := samples
	if zeros < len(samples) {
		nonzero = samples[zeros:]
	}
	pctNZ := func(q float64) float64 {
		if len(nonzero) == 0 {
			return 0
		}
		return nonzero[int(q/100*float64(len(nonzero)-1))]
	}
	preC, preS := g.metrics.Histogram("baton_gateway_prebackend_ms", nil)
	postC, postS := g.metrics.Histogram("baton_gateway_postbackend_ms", nil)
	res := map[string]any{
		"n": n, "p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99),
		"min_ms": samples[0], "mean_ms": mean(samples), "zero_samples": zeros,
		"p50_nonzero_ms": pctNZ(50), "p95_nonzero_ms": pctNZ(95),
		"timer_note":                "host monotonic clock reports 0 for many sub-millisecond samples; mean and gateway pre/post histograms are authoritative",
		"max_ms":                    samples[len(samples)-1],
		"alloc_bytes_per_request":   float64(m1.TotalAlloc-m0.TotalAlloc) / float64(n),
		"alloc_objects_per_request": float64(m1.Mallocs-m0.Mallocs) / float64(n),
		"goroutines_before":         g0, "goroutines_after": runtime.NumGoroutine(),
		"heap_growth_mb": float64(int64(m1.HeapAlloc)-int64(m0.HeapAlloc)) / (1 << 20),
		"note":           "in-process mock backend, client+httptest overhead included",
	}
	if preC > 0 {
		res["prebackend_mean_ms"] = preS / float64(preC)
	}
	if postC > 0 {
		res["postbackend_mean_ms"] = postS / float64(postC)
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	_ = os.MkdirAll("../../reports/phase4", 0o755)
	_ = os.WriteFile("../../reports/phase4/HOTPATH.json", append(b, '\n'), 0o644)
	t.Log(string(b))
}

func mean(v []float64) float64 {
	var s float64
	for _, x := range v {
		s += x
	}
	if len(v) == 0 {
		return 0
	}
	return s / float64(len(v))
}

func countZero(v []float64) int {
	n := 0
	for _, x := range v {
		if x == 0 {
			n++
		}
	}
	return n
}
