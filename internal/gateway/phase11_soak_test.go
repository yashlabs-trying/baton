package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Phase 11 soak. Opt-in: BATON_SOAK=1 (writes JSONL to BATON_SOAK_OUT).
// Replicas are in-process mocks: these runs measure gateway memory, bounds
// and preparation latency, not inference.

func soakGateway(t *testing.T, track int) (http.Handler, *backend.Pool, *Gateway) {
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	// Session identity on, persistence off: no Store is passed to New, so
	// nothing is written to SQLite; the X-Session-Id header is resolved.
	cfg.Sessions.Enabled = true
	cfg.Sessions.SQLitePath = ":memory:"
	cfg.Sessions.AgentHeaders = true
	cfg.Security.RateLimitRPS = 0
	cfg.Security.MaxConcurrent = 1024
	cfg.Security.MaxConcurrentPerTenant = 1024
	cfg.Server.MaxBodyBytes = 16 << 20
	cfg.Context.Mode = "observe"
	cfg.Context.TrackSessions = track
	var reps []backend.Backend
	for i := 0; i < 3; i++ {
		mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true, Usage: true}}
		mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			n := 0
			for _, m := range req.Messages {
				n += len(m.Text())
			}
			pt := 150 + n/4
			return &protocol.Response{ID: "x", Model: req.Model, Finish: protocol.FinishStop,
				Usage:   protocol.Usage{PromptTokens: pt, CompletionTokens: 20, Source: "backend", CacheObserved: true, CachedTokens: pt * 9 / 10},
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}
		reps = append(reps, mb)
	}
	pool, err := backend.NewPool(backend.PoolOptions{Name: "vllm", Replicas: reps, Names: []string{"a", "b", "c"}})
	if err != nil {
		t.Fatal(err)
	}
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 1 << 20}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: pool, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes(), pool, g
}

type soakBody struct {
	b strings.Builder
}

func newSoakBody(task string) *soakBody {
	s := &soakBody{}
	fmt.Fprintf(&s.b, `{"model":"qwen2.5-7b-instruct-awq","max_tokens":256,"messages":[{"role":"system","content":"You are a coding agent with tools."},{"role":"user","content":%q}`, task)
	return s
}

func (s *soakBody) addTurn(i, obsBytes int) {
	fmt.Fprintf(&s.b, `,{"role":"assistant","content":"step %d"},{"role":"user","content":%q}`, i, strings.Repeat("x", obsBytes))
}

func (s *soakBody) bytes() []byte { return []byte(s.b.String() + "]}") }

func heapMB() float64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc) / (1 << 20)
}

func TestPhase11Soak(t *testing.T) {
	if os.Getenv("BATON_SOAK") != "1" {
		t.Skip("set BATON_SOAK=1")
	}
	var out *json.Encoder
	if p := os.Getenv("BATON_SOAK_OUT"); p != "" {
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		out = json.NewEncoder(f)
	}
	emit := func(v map[string]any) {
		v["label"] = "local_mock_replicas"
		t.Logf("%v", v)
		if out != nil {
			_ = out.Encode(v)
		}
	}
	do := func(h http.Handler, body []byte, sid string) (time.Duration, http.Header) {
		r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		r.Header.Set("X-Session-Id", sid)
		rec := httptest.NewRecorder()
		t0 := time.Now()
		h.ServeHTTP(rec, r)
		d := time.Since(t0)
		if rec.Code != 200 {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		return d, rec.Header()
	}

	// A: 200 concurrent sessions x 50 turns.
	{
		h, pool, g := soakGateway(t, 4096)
		base := heapMB()
		g0 := runtime.NumGoroutine()
		const sessions, turns = 200, 50
		var mu sync.Mutex
		var lats []float64
		sticky := 0
		var wg sync.WaitGroup
		for s := 0; s < sessions; s++ {
			wg.Add(1)
			go func(s int) {
				defer wg.Done()
				b := newSoakBody(fmt.Sprintf("task %d", s))
				for i := 0; i < turns; i++ {
					d, hdr := do(h, b.bytes(), fmt.Sprintf("ses_%d", s))
					mu.Lock()
					lats = append(lats, float64(d.Microseconds()))
					if i > 0 && hdr.Get("X-Baton-Route") == "sticky" {
						sticky++
					}
					mu.Unlock()
					b.addTurn(i, 1500)
				}
			}(s)
		}
		wg.Wait()
		sort.Float64s(lats)
		var load int64
		for i := 0; i < 3; i++ {
			l, _ := pool.Load(i)
			load += l
		}
		emit(map[string]any{"scenario": "A_200_sessions_x_50_turns", "requests": len(lats),
			"p50_us": lats[len(lats)/2], "p99_us": lats[len(lats)*99/100], "heap_growth_mb": heapMB() - base,
			"goroutines_delta": runtime.NumGoroutine() - g0, "tracked_sessions": g.sessions.Len(),
			"sticky_fraction": float64(sticky) / float64(sessions*(turns-1)), "residual_pool_load": load})
		if load != 0 {
			t.Fatalf("pool load leaked: %d", load)
		}
	}

	// B: 8 sessions x 500 turns, context growing to ~1 MB.
	{
		h, _, g := soakGateway(t, 4096)
		type pt struct{ bytes, us int }
		var pts []pt
		var errs []float64
		for s := 0; s < 8; s++ {
			b := newSoakBody(fmt.Sprintf("long task %d", s))
			for i := 0; i < 500; i++ {
				body := b.bytes()
				d, hdr := do(h, body, fmt.Sprintf("long_%d", s))
				pts = append(pts, pt{len(body), int(d.Microseconds())})
				if hdr.Get("X-Baton-Context-Estimate-Source") == "session_calibrated" {
					// Compare with what the mock engine will report.
					var est int
					fmt.Sscan(hdr.Get("X-Baton-Context-Estimate"), &est)
					_ = est
				}
				b.addTurn(i, 2000)
			}
			_ = errs
		}
		bucket := map[int][]int{}
		for _, p := range pts {
			k := p.bytes / (256 << 10)
			bucket[k] = append(bucket[k], p.us)
		}
		for k := 0; k <= 4; k++ {
			v := bucket[k]
			if len(v) == 0 {
				continue
			}
			sort.Ints(v)
			emit(map[string]any{"scenario": "B_500_turn_sessions", "body_kib_from": k * 256, "body_kib_to": (k + 1) * 256,
				"requests": len(v), "p50_us": v[len(v)/2], "p99_us": v[len(v)*99/100]})
		}
		emit(map[string]any{"scenario": "B_500_turn_sessions_memory", "tracked_sessions": g.sessions.Len(), "heap_mb_after_gc": heapMB()})
	}

	// C: 200k distinct single-turn sessions against a 4096-entry bound.
	{
		h, _, g := soakGateway(t, 4096)
		base := heapMB()
		body := newSoakBody("short").bytes()
		var maxTracked int
		checkpoints := map[int]float64{}
		for i := 1; i <= 200000; i++ {
			do(h, body, fmt.Sprintf("s%d", i))
			if n := g.sessions.Len(); n > maxTracked {
				maxTracked = n
			}
			if i%50000 == 0 {
				checkpoints[i] = heapMB() - base
			}
		}
		emit(map[string]any{"scenario": "C_200k_distinct_sessions_bound_4096", "max_tracked": maxTracked,
			"capacity": g.sessions.Capacity(), "heap_growth_mb_at_50k": checkpoints[50000], "heap_growth_mb_at_100k": checkpoints[100000],
			"heap_growth_mb_at_150k": checkpoints[150000], "heap_growth_mb_at_200k": checkpoints[200000]})
		if maxTracked > g.sessions.Capacity() {
			t.Fatalf("session table exceeded its bound: %d > %d", maxTracked, g.sessions.Capacity())
		}
	}
}
