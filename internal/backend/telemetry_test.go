package backend

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const vllmScrape = `# HELP vllm:num_requests_waiting Number of requests waiting.
# TYPE vllm:num_requests_waiting gauge
vllm:num_requests_waiting{engine="0",model_name="qwen"} 3.0
vllm:num_requests_waiting{engine="1",model_name="qwen"} 1.0
vllm:num_requests_running{engine="0",model_name="qwen"} 4.0
vllm:kv_cache_usage_perc{engine="0",model_name="qwen"} 0.5
vllm:kv_cache_usage_perc{engine="1",model_name="qwen"} 0.7
vllm:prompt_tokens_total{engine="0",model_name="qwen"} 100000.0
vllm:generation_tokens_total{engine="0",model_name="qwen"} 20000.0
vllm:request_success_total{engine="0",finished_reason="stop",model_name="qwen"} 90.0
vllm:request_success_total{engine="0",finished_reason="length",model_name="qwen"} 10.0
vllm:prefix_cache_queries_total{engine="0",model_name="qwen"} 80000.0
vllm:prefix_cache_hits_total{engine="0",model_name="qwen"} 60000.0
vllm:unrelated_metric 7
`

const sglangScrape = `sglang:num_queue_reqs{model_name="m"} 2
sglang:num_running_reqs{model_name="m"} 5
sglang:token_usage{model_name="m"} 0.91
sglang:cache_hit_rate{model_name="m"} 0.42
sglang:prompt_tokens_total{model_name="m"} 5000
sglang:num_requests_total{model_name="m"} 10
`

func TestParsePrometheusVLLMAndSGLang(t *testing.T) {
	v := ParsePrometheus([]byte(vllmScrape), time.Unix(0, 0))
	if v.Waiting != 4 || v.Running != 4 || v.KVUsage != 0.6 || v.Requests != 100 || v.PrefixHits != 60000 || v.PrefixQueries != 80000 {
		t.Fatalf("vllm parse: %+v", v)
	}
	s := ParsePrometheus([]byte(sglangScrape), time.Unix(0, 0))
	if s.Waiting != 2 || s.Running != 5 || s.KVUsage != 0.91 || s.HitRate != 0.42 || s.Requests != 10 {
		t.Fatalf("sglang parse: %+v", s)
	}
	none := ParsePrometheus([]byte("garbage{\nfoo 1\n"), time.Unix(0, 0))
	if none.Waiting != -1 || none.KVUsage != -1 {
		t.Fatalf("unknown metrics must stay unreported: %+v", none)
	}
}

func testPool(t *testing.T, policy string, clock *time.Time) *Pool {
	t.Helper()
	p, err := NewPool(PoolOptions{Name: "p", Replicas: []Backend{&stubB{}, &stubB{}}, Names: []string{"r0", "r1"}, Policy: policy, now: func() time.Time { return *clock }})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

type stubB struct{ err error }

func (s *stubB) Name() string                 { return "stub" }
func (s *stubB) Capabilities() Capabilities   { return Capabilities{} }
func (s *stubB) Health(context.Context) error { return nil }
func (s *stubB) Chat(context.Context, *protocol.Request) (*protocol.Response, error) {
	return &protocol.Response{}, s.err
}
func (s *stubB) ChatStream(context.Context, *protocol.Request, func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	return nil, "", s.err
}
func (s *stubB) RawCompletionStream(context.Context, string, protocol.Sampling, func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	return nil, "", s.err
}

func TestTelemetryRestartDetectionAndStaleness(t *testing.T) {
	now := time.Unix(1000, 0)
	p := testPool(t, PolicyCompletion, &now)
	p.staleAfter = 6 * time.Second
	if p.SetTelemetry(0, ParsePrometheus([]byte(vllmScrape), now)) {
		t.Fatal("first scrape cannot be a restart")
	}
	now = now.Add(2 * time.Second)
	next := ParsePrometheus([]byte(vllmScrape), now)
	next.PromptTokens += 50000
	next.Requests += 50
	if p.SetTelemetry(0, next) {
		t.Fatal("growing counters are not a restart")
	}
	tl, fresh := p.Telemetry(0)
	if !fresh || tl.AvgPromptTokens != 1000 || tl.Epoch != 0 {
		t.Fatalf("derive: %+v fresh=%v", tl, fresh)
	}
	now = now.Add(2 * time.Second)
	reset := ParsePrometheus([]byte("vllm:prompt_tokens_total 10\nvllm:request_success_total 1\nvllm:num_requests_waiting 0\n"), now)
	if !p.SetTelemetry(0, reset) || p.Epoch(0) != 1 || p.CacheView(0).Epoch != 1 {
		t.Fatal("counter reset must bump the epoch")
	}
	now = now.Add(10 * time.Second)
	if _, fresh := p.Telemetry(0); fresh || p.CacheView(0).TelemetryFresh {
		t.Fatal("old telemetry must be stale")
	}
	if p.telemetryBacklog(0, 100) != -1 {
		t.Fatal("stale telemetry must not contribute backlog")
	}
}

// Warm but heavily queued vs cold and idle: expected_completion moves; the
// cache-warm replica wins when its queue is light.
func TestCompletionPolicyWeighsQueueAgainstReuse(t *testing.T) {
	now := time.Unix(1000, 0)
	p := testPool(t, PolicyCompletion, &now)
	h := RouteHint{Key: 42, Cost: 20000, WarmCost: 1500, Preferred: 0, Pinned: -1}
	if i, r := p.Select(h); i != 0 || r != RouteSticky {
		t.Fatalf("idle warm replica not kept: %d %s", i, r)
	}
	p.AddLoad(0, 40000) // this gateway's own backlog on the warm replica
	if i, r := p.Select(h); i != 1 || r != RouteCompletion {
		t.Fatalf("congested warm replica kept: %d %s", i, r)
	}
	p.AddLoad(0, -40000)
	// Another gateway's traffic is invisible locally but visible in fresh
	// telemetry: 30 waiting requests of ~2000 prompt tokens on replica 0.
	p.staleAfter = 6 * time.Second
	tl := Telemetry{At: now, Waiting: 30, Running: 0, KVUsage: 0.5, AvgPromptTokens: 2000, AvgGenTokens: 100,
		PromptTokens: -1, GenTokens: -1, Requests: -1, PrefixHits: -1, PrefixQueries: -1, HitRate: -1}
	p.replicas[0].tele.Store(&tl)
	if i, _ := p.Select(h); i != 1 {
		t.Fatalf("telemetry backlog ignored: picked %d", i)
	}
	now = now.Add(time.Minute) // telemetry goes stale: back to the warm replica
	if i, _ := p.Select(h); i != 0 {
		t.Fatalf("stale telemetry still steering: picked %d", i)
	}
	// Without evidence (Preferred -1) the request is cold everywhere.
	if _, r := p.Select(RouteHint{Key: 42, Cost: 20000, Preferred: -1, Pinned: -1}); r == RouteSticky {
		t.Fatal("sticky without evidence")
	}
}

func TestUnreachableRecoveryBumpsEpoch(t *testing.T) {
	now := time.Unix(1000, 0)
	p := testPool(t, PolicyCacheLoad, &now)
	r := p.replicas[1]
	p.release(r, 1, &Error{Code: "backend_unreachable"})
	if p.Epoch(1) != 0 {
		t.Fatal("epoch must not change on the failure itself")
	}
	p.release(r, 1, nil)
	if p.Epoch(1) != 1 {
		t.Fatal("recovery after unreachable must bump the epoch")
	}
	p.release(r, 1, nil)
	p.release(r, 1, &Error{Status: 400})
	p.release(r, 1, nil)
	if p.Epoch(1) != 1 {
		t.Fatal("ordinary errors must not bump the epoch")
	}
	_ = errors.New
}
