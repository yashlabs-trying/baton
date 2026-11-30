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

type mockVLLMOpts struct {
	Tools        string
	DelayBetween time.Duration
	DelayFirst   time.Duration
	IncludeUsage bool
	Content      string
}

func newMockVLLM(t *testing.T, opt mockVLLMOpts) *httptest.Server {
	t.Helper()
	if opt.Content == "" {
		opt.Content = "ok"
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		stream, _ := req["stream"].(bool)
		if !stream {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":"x","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		send := func(v any) {
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		if opt.DelayFirst > 0 {
			time.Sleep(opt.DelayFirst)
		}
		send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant"}}}})
		if opt.DelayBetween > 0 {
			time.Sleep(opt.DelayBetween)
		}
		send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": opt.Content}}}})
		if opt.Tools != "" {
			if opt.DelayBetween > 0 {
				time.Sleep(opt.DelayBetween)
			}
			send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"tool_calls": []any{map[string]any{
					"index": 0, "id": "c1", "type": "function", "function": map[string]any{"name": "edit", "arguments": ""},
				}}}}}})
			if opt.DelayBetween > 0 {
				time.Sleep(opt.DelayBetween)
			}
			send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
				"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"tool_calls": []any{map[string]any{
					"index": 0, "function": map[string]any{"arguments": `{"path":"a.go","line":1}`},
				}}}}}})
		}
		finish := "stop"
		if opt.Tools != "" {
			finish = "tool_calls"
		}
		send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": finish}}})
		if opt.IncludeUsage {
			send(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "m",
				"choices": []any{}, "usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15,
					"prompt_tokens_details": map[string]any{"cached_tokens": 8}}})
		}
		io.WriteString(w, "data: [DONE]\n\n")
		fl.Flush()
	}))
}

func benchProfile() *model.Profile {
	return &model.Profile{
		ID: "qwen2.5-0.5b-instruct", Family: "qwen2.5", BackendModel: "qwen2.5-0.5b-instruct", ContextLimit: 32768,
		Recovery: model.ProfileRecovery{AllowRepair: true, AllowRegeneration: true, MaxRegenerations: 1,
			Repair: model.RepairProfile{EscapeControlChars: true, RemoveTrailingComma: true, CloseContainers: true, MaxClosers: 8}},
	}
}

func benchGateway(t *testing.T, baseURL, mode string) (*Gateway, *httptest.Server) {
	t.Helper()
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Model.Execution = "native"
	cfg.Reliability.Mode = mode
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Security.RateLimitBurst = 0
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: "vllm", BaseURL: baseURL, Timeout: 30 * time.Second, Model: "qwen2.5-0.5b-instruct",
		Caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	profile := benchProfile()
	rend, _ := model.NewRenderer(profile)
	g, err := New(Options{Config: cfg, Profile: profile, Renderer: rend, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g, httptest.NewServer(g.Routes())
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(p / 100 * float64(len(sorted)-1))
	return sorted[idx]
}

func summarize(samples []float64) map[string]float64 {
	cp := append([]float64(nil), samples...)
	sort.Float64s(cp)
	var sum float64
	for _, v := range cp {
		sum += v
	}
	return map[string]float64{
		"n": float64(len(cp)), "mean": sum / float64(len(cp)),
		"p50": percentile(cp, 50), "p95": percentile(cp, 95), "p99": percentile(cp, 99), "max": cp[len(cp)-1],
	}
}

func doReq(t *testing.T, client *http.Client, url, body string) float64 {
	t.Helper()
	start := time.Now()
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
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
	return float64(time.Since(start).Microseconds()) / 1000.0
}

func toolsBody(stream bool) string {
	return `{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"edit"}],"stream":` +
		fmt.Sprint(stream) + `,"stream_options":{"include_usage":true},"tools":` + editTools + `}`
}

func TestHotPathLatency(t *testing.T) {
	if os.Getenv("BATON_BENCH") == "" {
		t.Skip("set BATON_BENCH=1 to run the latency benchmark")
	}
	srv := newMockVLLM(t, mockVLLMOpts{IncludeUsage: true})
	defer srv.Close()
	direct, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: "vllm", BaseURL: srv.URL, Timeout: 30 * time.Second, Model: "qwen2.5-0.5b-instruct",
		Caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	g, gwSrv := benchGateway(t, srv.URL, "strict")
	defer gwSrv.Close()

	req := &protocol.Request{Model: "qwen2.5-0.5b-instruct",
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hello"}}}}}

	n := 2000
	directSamples := make([]float64, 0, n)
	gwSamples := make([]float64, 0, n)
	// Warmup
	for i := 0; i < 100; i++ {
		start := time.Now()
		_, _, err := direct.ChatStream(context.Background(), req, func(protocol.StreamEvent) error { return nil })
		if err != nil {
			t.Fatal(err)
		}
		_ = time.Since(start)
		doReq(t, http.DefaultClient, gwSrv.URL+"/v1/chat/completions", chatBody(true, ""))
	}
	for i := 0; i < n; i++ {
		start := time.Now()
		_, _, err := direct.ChatStream(context.Background(), req, func(protocol.StreamEvent) error { return nil })
		if err != nil {
			t.Fatal(err)
		}
		directSamples = append(directSamples, float64(time.Since(start).Microseconds())/1000.0)
		gwSamples = append(gwSamples, doReq(t, http.DefaultClient, gwSrv.URL+"/v1/chat/completions", chatBody(true, "")))
	}
	out := map[string]any{
		"n": n, "direct_backend_client_ms": summarize(directSamples),
		"gateway_end_to_end_ms": summarize(gwSamples),
	}
	preC, preS := g.metrics.Histogram("baton_gateway_prebackend_ms", nil)
	postC, postS := g.metrics.Histogram("baton_gateway_postbackend_ms", nil)
	if preC > 0 {
		out["gateway_prebackend_mean_ms"] = preS / float64(preC)
	}
	if postC > 0 {
		out["gateway_postbackend_mean_ms"] = postS / float64(postC)
	}
	// Difference of percentiles (not paired) as an upper-bound estimate of the
	// extra hop; gateway-internal pre/post-backend timings are the primary
	// measure and are exposed as Prometheus histograms.
	d := summarize(gwSamples)["p95"] - summarize(directSamples)["p95"]
	out["p95_difference_ms"] = d
	writeJSON(t, "../../reports/phase1/HOTPATH_RAW.json", out)
	t.Logf("direct p50/p95=%.3f/%.3f ms; gateway p50/p95=%.3f/%.3f ms",
		out["direct_backend_client_ms"].(map[string]float64)["p50"], out["direct_backend_client_ms"].(map[string]float64)["p95"],
		out["gateway_end_to_end_ms"].(map[string]float64)["p50"], out["gateway_end_to_end_ms"].(map[string]float64)["p95"])
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func dirOf(p string) string {
	i := strings.LastIndexAny(p, `/\\`)
	if i < 0 {
		return "."
	}
	return p[:i]
}

// TestBufferingTTFT compares strict (text streams) with strict_full (whole
// turn buffered) on a backend that pauses between chunks.
func TestBufferingTTFT(t *testing.T) {
	if os.Getenv("BATON_BENCH") == "" {
		t.Skip("set BATON_BENCH=1 to run the TTFT benchmark")
	}
	srv := newMockVLLM(t, mockVLLMOpts{Tools: editTools, DelayBetween: 40 * time.Millisecond, IncludeUsage: true})
	defer srv.Close()
	type run struct {
		mode    string
		metrics *telemetry.Metrics
		count   uint64
		sum     float64
	}
	runs := make([]*run, 0, 2)
	for _, mode := range []string{"strict", "strict_full"} {
		g, gw := benchGateway(t, srv.URL, mode)
		// 20 requests, ignore body content; TTFT is recorded by the gateway.
		for i := 0; i < 20; i++ {
			doReq(t, http.DefaultClient, gw.URL+"/v1/chat/completions", toolsBody(true))
		}
		c, s := g.metrics.Histogram("baton_ttft_ms", telemetry.Labels{"mode": mode})
		runs = append(runs, &run{mode: mode, metrics: g.metrics, count: c, sum: s})
		gw.Close()
	}
	out := map[string]any{}
	for _, r := range runs {
		mean := 0.0
		if r.count > 0 {
			mean = r.sum / float64(r.count)
		}
		out[r.mode+"_ttft_ms"] = map[string]any{"count": r.count, "mean": mean}
	}
	writeJSON(t, "../../reports/phase1/BUFFERING_TTFT_RAW.json", out)
	t.Logf("ttft: %+v", out)
}

var _ = bytes.Equal
var _ = sync.Once{}
