package gateway

import (
	"net/http"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

func completionPoolGateway(t *testing.T, reps []*fakeReplica) (*Gateway, *backend.Pool, http.Handler) {
	t.Helper()
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = true
	cfg.Sessions.SQLitePath = ":memory:"
	cfg.Sessions.AgentHeaders = true
	cfg.Security.RateLimitRPS = 0
	cfg.Backend.Model = cfg.Model.ID
	cfg.Backend.Routing.Policy = backend.PolicyCompletion
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768}
	var bs []backend.Backend
	var names []string
	for _, r := range reps {
		b, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: r.srv.URL, Model: cfg.Backend.Model,
			ModelOverride: prof.BackendModel, Timeout: 5 * time.Second, Caps: backend.Capabilities{NativeToolParsing: true, Usage: true}})
		if err != nil {
			t.Fatal(err)
		}
		bs, names = append(bs, b), append(names, r.name)
	}
	p, err := backend.NewPool(backend.PoolOptions{Name: "vllm", Replicas: bs, Names: names, Policy: backend.PolicyCompletion, Cooldown: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: p, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g, p, g.Routes()
}

func TestCacheEvidenceAcrossTurnsRestartAndEviction(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b")}
	g, pool, h := completionPoolGateway(t, reps)
	hdr := map[string]string{"X-Claude-Code-Session-Id": "ses_evidence"}
	ev := func(turn int) (string, string, string) {
		rec := send(t, h, turnBody("You are a coding agent.", "task", turn), hdr)
		return rec.Header().Get("X-Baton-Cache-Evidence"), rec.Header().Get("X-Baton-Replica"), rec.Header().Get("X-Baton-Route")
	}
	if e, _, _ := ev(0); e != "unknown" {
		t.Fatalf("first turn evidence %q", e)
	}
	e1, r1, route := ev(1)
	if e1 != "observed" || route != backend.RouteSticky {
		t.Fatalf("second turn: evidence %q route %q", e1, route)
	}
	// The serving replica restarts (counter reset seen by telemetry).
	idx := map[string]int{"a": 0, "b": 1}[r1]
	pool.SetTelemetry(idx, backend.ParsePrometheus([]byte("vllm:prompt_tokens_total 900000\nvllm:request_success_total 90\n"), time.Now()))
	pool.SetTelemetry(idx, backend.ParsePrometheus([]byte("vllm:prompt_tokens_total 10\nvllm:request_success_total 1\n"), time.Now()))
	if e, _, _ := ev(2); e != "unknown" {
		t.Fatalf("evidence after restart %q, want unknown", e)
	}
	// Rebuild evidence, then the replica stops reporting cached tokens.
	ev(3)
	_, r4, _ := ev(4)
	for _, r := range reps {
		if r.name == r4 {
			r.mu.Lock()
			r.evict = true
			r.mu.Unlock()
		}
	}
	ev(5) // placed for reuse, observes ~0 cached tokens
	if got := g.metrics.Value("baton_cache_eviction_suspected_total", telemetry.Labels{"replica": r4}); got < 1 {
		t.Fatalf("eviction not suspected (metric %v)", got)
	}
}
