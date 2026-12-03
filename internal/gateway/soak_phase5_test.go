package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// TestSoakStability runs a shortened sustained workload and samples memory and
// goroutines. Set BATON_SOAK=1 and optionally BATON_SOAK_SECONDS. Full soak is
// reserved for the championship benchmark.
func TestSoakStability(t *testing.T) {
	if os.Getenv("BATON_SOAK") == "" {
		t.Skip("set BATON_SOAK=1")
	}
	seconds := 20
	if v := os.Getenv("BATON_SOAK_SECONDS"); v != "" {
		if n, err := time.ParseDuration(v + "s"); err == nil {
			seconds = int(n.Seconds())
		}
	}
	mb := &mockBackend{name: "mock", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "ok"})
			return &protocol.Usage{PromptTokens: 4, CompletionTokens: 1}, protocol.FinishStop, nil
		}}
	g := testGateway(t, mb, nil)
	g.gate = nil
	g.limiter = nil
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := chatBody(true, "")
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64, MaxConnsPerHost: 64}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	var reqs, errs atomic.Int64
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				resp, err := client.Do(req)
				if err != nil {
					if ctx.Err() == nil {
						errs.Add(1)
					}
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs.Add(1)
				}
				reqs.Add(1)
			}
		}()
	}
	type sample struct {
		At         float64 `json:"at_s"`
		HeapAlloc  float64 `json:"heap_alloc_mb"`
		Goroutines int     `json:"goroutines"`
		Requests   int64   `json:"requests"`
	}
	var samples []sample
	start := time.Now()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			goto done
		case <-ticker.C:
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			samples = append(samples, sample{
				At: time.Since(start).Seconds(), HeapAlloc: float64(m.HeapAlloc) / (1 << 20),
				Goroutines: runtime.NumGoroutine(), Requests: reqs.Load(),
			})
		}
	}
done:
	first, last := samples[0], samples[len(samples)-1]
	out := map[string]any{
		"seconds": seconds, "requests": reqs.Load(), "errors": errs.Load(),
		"rps":           float64(reqs.Load()) / time.Since(start).Seconds(),
		"heap_first_mb": first.HeapAlloc, "heap_last_mb": last.HeapAlloc,
		"heap_delta_mb":    last.HeapAlloc - first.HeapAlloc,
		"goroutines_first": first.Goroutines, "goroutines_last": last.Goroutines,
		"samples": samples,
		"note":    "in-process mock backend; shortened soak, not an inference workload",
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	_ = os.MkdirAll("../../reports/phase5", 0o755)
	_ = os.WriteFile("../../reports/phase5/SOAK.json", append(b, '\n'), 0o644)
	t.Log(string(b))
}
