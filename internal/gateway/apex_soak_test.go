package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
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
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Apex sustained-load soak. Opt-in:
//
//	BATON_APEX_SOAK=30m BATON_APEX_ADVERSARIAL=10m BATON_APEX_SOAK_OUT=soak.jsonl \
//	  go test -run TestApexSoak -timeout 0 ./internal/gateway
//
// Mixed phase: small and large requests, streaming, authorized tool-catalog
// pruning across many tenants and changing catalogs, restore turns,
// structured output (enforce), session repeat counters. Adversarial phase
// adds backend errors, slow backends, client cancellations and oversized
// bodies. Backends are in-process mocks: this measures gateway resources and
// stability, not inference.
func TestApexSoak(t *testing.T) {
	mixed, err1 := time.ParseDuration(os.Getenv("BATON_APEX_SOAK"))
	adv, err2 := time.ParseDuration(os.Getenv("BATON_APEX_ADVERSARIAL"))
	if err1 != nil || err2 != nil || mixed <= 0 {
		t.Skip("set BATON_APEX_SOAK and BATON_APEX_ADVERSARIAL")
	}
	var out io.Writer = io.Discard
	if p := os.Getenv("BATON_APEX_SOAK_OUT"); p != "" {
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		out = f
	}

	var adversarial atomic.Bool
	var upstream atomic.Int64
	mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true}}
	reply := func(ctx context.Context, req *protocol.Request) (string, error) {
		upstream.Add(1)
		if adversarial.Load() {
			switch rand.Intn(10) {
			case 0:
				return "", errors.New("upstream 503")
			case 1:
				select {
				case <-time.After(50 * time.Millisecond):
				case <-ctx.Done():
					return "", ctx.Err()
				}
			}
		}
		if req.ResponseFormat != nil {
			if rand.Intn(4) == 0 {
				return `{"name":"x","port":0,"tags":[]}`, nil // violates minimum
			}
			return `{"name":"x","port":8080,"tags":["a"]}`, nil
		}
		return strings.Repeat("ok ", 1+rand.Intn(40)), nil
	}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		txt, err := reply(ctx, req)
		if err != nil {
			return nil, err
		}
		msg := protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: txt}}}
		fin := protocol.FinishStop
		if len(req.Tools) > 0 && rand.Intn(2) == 0 {
			msg = protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "c1", Name: req.Tools[rand.Intn(len(req.Tools))].Name, Arguments: []byte(`{"id":"1"}`)}}}
			fin = protocol.FinishToolCalls
		}
		return &protocol.Response{ID: "r", Model: req.Model, Finish: fin, Usage: protocol.Usage{PromptTokens: 100, CompletionTokens: 10, Source: "backend"}, Message: msg}, nil
	}
	mb.streamFn = func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		txt, err := reply(ctx, req)
		if err != nil {
			return nil, "", err
		}
		for i := 0; i < len(txt); i += 9 {
			if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: txt[i:min(i+9, len(txt))]}); err != nil {
				return nil, "", err
			}
		}
		return &protocol.Usage{PromptTokens: 100, CompletionTokens: 10}, protocol.FinishStop, nil
	}

	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = true
	cfg.Auth.Tokens = nil
	for i := 0; i < 16; i++ {
		cfg.Auth.Tokens = append(cfg.Auth.Tokens, controlplane.AuthToken{Token: fmt.Sprintf("tok-%02d-%s", i, strings.Repeat("x", 24)), ID: fmt.Sprintf("k%02d", i), Tenant: fmt.Sprintf("tenant%02d", i)})
	}
	cfg.Security.RateLimitRPS = 0
	cfg.Security.MaxConcurrent = 512
	cfg.Security.MaxConcurrentPerTenant = 128
	cfg.Server.MaxBodyBytes = 4 << 20
	cfg.Sessions.Enabled = true
	cfg.Generation.Validation = "enforce"
	cfg.ToolCatalog = controlplane.ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 8, Core: []string{"read_file", "write_file"}}
	store, err := storage.OpenBounded("", 4096)
	if err != nil {
		t.Fatal(err)
	}
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 1 << 20}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: mb, Metrics: telemetry.NewMetrics(), Store: store})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 256}}

	catalogs := make([]string, 64) // churn: 64 distinct catalogs, 20-300 tools
	for i := range catalogs {
		catalogs[i] = soakTools(20+rand.Intn(280), i)
	}
	var ok, rejected, failed, canceled atomic.Int64
	var latMu sync.Mutex
	var lats []time.Duration
	send := func(w int) {
		tenant := rand.Intn(16)
		tok := cfg.Auth.Tokens[tenant].Token
		var body string
		stream := rand.Intn(3) == 0
		switch k := rand.Intn(10); {
		case k < 3:
			body = fmt.Sprintf(`{"model":"%s","stream":%v,"messages":[{"role":"user","content":"hi %d"}]}`, cfg.Model.ID, stream, w)
		case k < 4:
			big := strings.Repeat("lorem ipsum ", 1+rand.Intn(60000))
			body = fmt.Sprintf(`{"model":"%s","stream":%v,"messages":[{"role":"user","content":%q}]}`, cfg.Model.ID, stream, big)
		case k < 7:
			hist := ""
			if rand.Intn(3) == 0 {
				hist = fmt.Sprintf(`,{"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"svc_%d","arguments":"{}"}}]},{"role":"tool","tool_call_id":"c1","content":"ok"}`, rand.Intn(300))
			}
			body = fmt.Sprintf(`{"model":"%s","stream":%v,"messages":[{"role":"user","content":"update invoice %d"}%s],"tools":%s}`, cfg.Model.ID, stream, w, hist, catalogs[rand.Intn(len(catalogs))])
		default:
			body = rfBody(stream, rfSchema, "")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if adversarial.Load() && rand.Intn(10) == 0 {
			ctx, cancel = context.WithTimeout(context.Background(), time.Duration(rand.Intn(3))*time.Millisecond)
		}
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Baton-Session-Id", fmt.Sprintf("sess-%d", rand.Intn(2000)))
		t0 := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			canceled.Add(1)
			return
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		d := time.Since(t0)
		switch {
		case resp.StatusCode == 200:
			ok.Add(1)
			latMu.Lock()
			lats = append(lats, d)
			latMu.Unlock()
		case resp.StatusCode == 429 || resp.StatusCode == 503:
			rejected.Add(1)
		default:
			failed.Add(1)
		}
	}
	sample := func(phase string) map[string]any {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		ce, cb := g.toolIndex.Stats()
		latMu.Lock()
		p50, p99 := pct(lats, 50), pct(lats, 99)
		n := len(lats)
		lats = lats[:0]
		latMu.Unlock()
		return map[string]any{"t": time.Now().UTC().Format(time.RFC3339), "phase": phase,
			"heap_alloc_mb": float64(ms.HeapAlloc) / (1 << 20), "heap_sys_mb": float64(ms.HeapSys) / (1 << 20),
			"sys_mb": float64(ms.Sys) / (1 << 20), "goroutines": runtime.NumGoroutine(),
			"ok": ok.Load(), "rejected": rejected.Load(), "failed_non_2xx": failed.Load(), "client_canceled": canceled.Load(),
			"upstream_calls": upstream.Load(), "catalog_cache_entries": ce, "catalog_cache_bytes": cb,
			"session_keys": store.Tracked(), "window_ok": n, "p50_ms": p50, "p99_ms": p99}
	}
	enc := json.NewEncoder(out)
	runPhase := func(name string, d time.Duration) {
		stop := make(chan struct{})
		var wg sync.WaitGroup
		for w := 0; w < 32; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
						send(w)
					}
				}
			}(w)
		}
		tick := time.NewTicker(10 * time.Second)
		end := time.After(d)
	loop:
		for {
			select {
			case <-tick.C:
				_ = enc.Encode(sample(name))
			case <-end:
				break loop
			}
		}
		tick.Stop()
		close(stop)
		wg.Wait()
	}
	base := sample("idle_before")
	_ = enc.Encode(base)
	runPhase("mixed", mixed)
	adversarial.Store(true)
	runPhase("adversarial", adv)
	adversarial.Store(false)
	client.CloseIdleConnections()
	time.Sleep(3 * time.Second)
	runtime.GC()
	runtime.GC()
	after := sample("idle_after")
	_ = enc.Encode(after)

	if ok.Load() == 0 {
		t.Fatal("no successful requests")
	}
	if g := after["goroutines"].(int); g > base["goroutines"].(int)+8 {
		t.Errorf("goroutines did not recover: before %d after %d", base["goroutines"], g)
	}
	if ce := after["catalog_cache_entries"].(int); ce > 256 {
		t.Errorf("catalog cache exceeded bound: %d", ce)
	}
	if sk := after["session_keys"].(int); sk > 4096 {
		t.Errorf("session keys exceeded bound: %d", sk)
	}
	if h := after["heap_alloc_mb"].(float64); h > 256 {
		t.Errorf("live heap after load %.1f MB", h)
	}
}

func soakTools(n, seed int) string {
	parts := make([]string, n)
	for i := range parts {
		name := fmt.Sprintf("svc_%d", i)
		switch i {
		case 0:
			name = "read_file"
		case 1:
			name = "write_file"
		}
		parts[i] = fmt.Sprintf(`{"type":"function","function":{"name":%q,"description":"catalog %d op %d manages invoices customers and orders","parameters":{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}}}`, name, seed, i)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func pct(d []time.Duration, p int) float64 {
	if len(d) == 0 {
		return 0
	}
	c := append([]time.Duration(nil), d...)
	for i := 1; i < len(c); i++ {
		for j := i; j > 0 && c[j] < c[j-1]; j-- {
			c[j], c[j-1] = c[j-1], c[j]
		}
	}
	return float64(c[(len(c)-1)*p/100].Microseconds()) / 1000
}
