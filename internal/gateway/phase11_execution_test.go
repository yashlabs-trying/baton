package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/affinity"
	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// fakeReplica is an OpenAI-compatible server that records request bodies
// and reports usage proportional to the request size (prompt_tokens =
// bytes/3, cached_tokens = half), like a real engine would report counts.
type fakeReplica struct {
	name  string
	mu    sync.Mutex
	hits  int
	last  []byte
	down  bool
	srv   *httptest.Server
	ratio int
	// lastTokens is the prompt token count reported for the last request.
	lastTokens int
	// evict makes the replica report no cached tokens (Phase 13.5 tests).
	evict bool
}

func newFakeReplica(t *testing.T, name string) *fakeReplica {
	f := &fakeReplica{name: name, ratio: 4}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.hits++
		f.last = b
		down := f.down
		f.mu.Unlock()
		if down {
			http.Error(w, `{"error":{"message":"overloaded","code":"overloaded"}}`, http.StatusServiceUnavailable)
			return
		}
		// Realistic shape: fixed template/tool overhead plus content/4.
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(b, &req)
		content := 0
		for _, m := range req.Messages {
			content += len(m.Content)
		}
		pt := 120 + content/f.ratio
		f.mu.Lock()
		f.lastTokens = pt
		cached := pt / 2
		if f.evict {
			cached = 0
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"x","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":%d,"completion_tokens":2,"total_tokens":%d,"prompt_tokens_details":{"cached_tokens":%d}}}`, pt, pt+2, cached)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeReplica) count() int { f.mu.Lock(); defer f.mu.Unlock(); return f.hits }

func poolGateway(t *testing.T, reps []*fakeReplica, mutate func(*controlplane.Config)) http.Handler {
	t.Helper()
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = true
	cfg.Sessions.SQLitePath = ":memory:"
	cfg.Sessions.AgentHeaders = true
	cfg.Security.RateLimitRPS = 0
	cfg.Backend.Model = "qwen2.5-7b-instruct-awq"
	cfg.Context.Mode = "observe"
	if mutate != nil {
		mutate(cfg)
	}
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768,
		ChatTemplateSHA: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"}
	var bs []backend.Backend
	var names []string
	for _, r := range reps {
		b, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: r.srv.URL, Model: cfg.Backend.Model,
			ModelOverride: prof.BackendModel, Timeout: 5 * time.Second,
			Caps: backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true}})
		if err != nil {
			t.Fatal(err)
		}
		bs = append(bs, b)
		names = append(names, r.name)
	}
	var def backend.Backend
	if len(bs) == 1 {
		def = bs[0]
	} else {
		p, err := backend.NewPool(backend.PoolOptions{Name: "vllm", Replicas: bs, Names: names, Cooldown: time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		def = p
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: def, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes()
}

func turnBody(system, task string, turns int) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `{"model":"qwen2.5-7b-instruct-awq","messages":[{"role":"system","content":%q},{"role":"user","content":%q}`, system, task)
	for i := 0; i < turns; i++ {
		fmt.Fprintf(&b, `,{"role":"assistant","content":"step %d done"},{"role":"user","content":%q}`, i, strings.Repeat("observation ", 50))
	}
	b.WriteString(`],"max_tokens":64}`)
	return []byte(b.String())
}

func send(t *testing.T, h http.Handler, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	return rec
}

func TestPoolSessionStaysOnOneReplicaAcrossTurns(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b"), newFakeReplica(t, "c")}
	h := poolGateway(t, reps, nil)
	placements := map[string]map[string]bool{}
	for s := 0; s < 12; s++ {
		sid := fmt.Sprintf("ses_%04d", s)
		placements[sid] = map[string]bool{}
		for turn := 0; turn < 4; turn++ {
			rec := send(t, h, turnBody("You are a coding agent.", "task "+sid, turn), map[string]string{"X-Claude-Code-Session-Id": sid})
			placements[sid][rec.Header().Get("X-Baton-Replica")] = true
			if turn > 0 && rec.Header().Get("X-Baton-Route") != backend.RouteSticky {
				t.Fatalf("%s turn %d route %q", sid, turn, rec.Header().Get("X-Baton-Route"))
			}
		}
	}
	used := map[string]bool{}
	for sid, p := range placements {
		if len(p) != 1 {
			t.Fatalf("session %s spread over %v", sid, p)
		}
		for r := range p {
			used[r] = true
		}
	}
	if len(used) < 2 {
		t.Fatalf("12 sessions all placed on %v", used)
	}
}

func TestPoolReroutesAwayFromFailedReplica(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b")}
	h := poolGateway(t, reps, nil)
	hdr := map[string]string{"X-Session-Id": "ses_fail"}
	first := send(t, h, turnBody("sys", "task", 0), hdr).Header().Get("X-Baton-Replica")
	var bad, good *fakeReplica
	for _, r := range reps {
		if r.name == first {
			bad = r
		} else {
			good = r
		}
	}
	bad.mu.Lock()
	bad.down = true
	bad.mu.Unlock()
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(turnBody("sys", "task", 1)))
	r.Header.Set("X-Session-Id", "ses_fail")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code == 200 {
		t.Fatal("request to an overloaded replica should surface the error (no hidden failover)")
	}
	before := good.count()
	rec2 := send(t, h, turnBody("sys", "task", 1), hdr)
	if rec2.Header().Get("X-Baton-Replica") != good.name || good.count() != before+1 {
		t.Fatalf("next turn not rerouted: replica=%s", rec2.Header().Get("X-Baton-Replica"))
	}
}

func TestPoolKeepsMASIActive(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b")}
	h := poolGateway(t, reps, func(c *controlplane.Config) {
		c.SchemaIntelligence.Mode = schemaintel.ModeExperimental
		c.SchemaIntelligence.Profile = "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false"
	})
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(masiFixture(t)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if got := rec.Header().Get("X-Baton-Schema-Outcome"); got != "applied" {
		t.Fatalf("MASI outcome through pool: %q (%s)", got, rec.Header().Get("X-Baton-Schema-Abstain"))
	}
	for _, rep := range reps {
		if rep.count() == 1 && bytes.Contains(rep.last, []byte(`"additionalProperties":false`)) {
			t.Fatal("transformed body did not reach the selected replica")
		}
	}
}

func TestContextEstimateCalibratesFromBackendUsage(t *testing.T) {
	rep := newFakeReplica(t, "a")
	h := poolGateway(t, []*fakeReplica{rep}, nil)
	hdr := map[string]string{"X-Session-Id": "ses_ctx"}
	r1 := send(t, h, turnBody("sys", "task", 0), hdr)
	if r1.Header().Get("X-Baton-Context-Estimate-Source") != affinity.EstByteHeuristic || r1.Header().Get("X-Baton-Prefix-Stable") != "unknown" {
		t.Fatalf("turn 1 headers: %v", r1.Header())
	}
	check := func(rec *httptest.ResponseRecorder, wantSrc string, tol float64) {
		t.Helper()
		if got := rec.Header().Get("X-Baton-Context-Estimate-Source"); got != wantSrc {
			t.Fatalf("source %q want %q", got, wantSrc)
		}
		est, _ := strconv.Atoi(rec.Header().Get("X-Baton-Context-Estimate"))
		rep.mu.Lock()
		truth := rep.lastTokens // what the engine reported for this very request
		rep.mu.Unlock()
		if d := float64(est-truth) / float64(truth); d < -tol || d > tol {
			t.Fatalf("%s estimate %d vs engine count %d (error %.1f%%)", wantSrc, est, truth, 100*d)
		}
		t.Logf("%s estimate=%d engine=%d", wantSrc, est, truth)
	}
	r2 := send(t, h, turnBody("sys", "task", 3), hdr)
	check(r2, affinity.EstSessionAnchored, 0.05)
	r2b := send(t, h, turnBody("sys", "task", 6), hdr)
	check(r2b, affinity.EstSessionCalibrated, 0.02)
	if r2.Header().Get("X-Baton-Prefix-Stable") != "true" || r2.Header().Get("X-Baton-Cache-Last-Observed") == "" {
		t.Fatalf("turn 2 signals: %v", r2.Header())
	}
	// A timestamp in the system prompt breaks the cached prefix every turn.
	r3 := send(t, h, turnBody("sys, time 12:01", "task", 7), hdr)
	if r3.Header().Get("X-Baton-Prefix-Stable") != "false" || r3.Header().Get("X-Baton-Prefix-Change") != "system" {
		t.Fatalf("system change not detected: %v", r3.Header())
	}
}

func TestExecutionSignalsOffByDefault(t *testing.T) {
	rep := newFakeReplica(t, "a")
	h := poolGateway(t, []*fakeReplica{rep}, func(c *controlplane.Config) { c.Context.Mode = "off" })
	rec := send(t, h, turnBody("sys", "task", 1), map[string]string{"X-Session-Id": "s"})
	for k := range rec.Header() {
		if strings.HasPrefix(k, "X-Baton-Context") || strings.HasPrefix(k, "X-Baton-Prefix") || k == "X-Baton-Replica" {
			t.Fatalf("signal header %s emitted with context.mode=off and no pool", k)
		}
	}
}

func TestTenantCacheIsolationEndToEnd(t *testing.T) {
	rep := newFakeReplica(t, "a")
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = true
	cfg.Auth.Tokens = []controlplane.AuthToken{{Token: "tok-one", ID: "1", Tenant: "t1"}, {Token: "tok-two", ID: "2", Tenant: "t2"}}
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Backend.Model = "qwen2.5-7b-instruct-awq"
	cfg.SchemaIntelligence.Mode = schemaintel.ModeExperimental
	cfg.SchemaIntelligence.Profile = "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false"
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768,
		ChatTemplateSHA: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"}
	salt := backend.TenantCacheSalt([]byte("0123456789abcdef0123456789abcdef"))
	b, _ := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: rep.srv.URL, Model: cfg.Backend.Model,
		ModelOverride: prof.BackendModel, Timeout: 5 * time.Second, CacheSalt: salt,
		Caps: backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true}})
	g, err := New(Options{Config: cfg, Profile: prof, Backend: b, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	h := g.Routes()
	body := masiFixture(t)
	wantMASI, _ := schemaintel.Apply(mustProfile(t), body, compiledFor(t, body))
	got := map[string]string{}
	for _, tok := range []string{"tok-one", "tok-two", "tok-one"} {
		rec := send(t, h, body, map[string]string{"Authorization": "Bearer " + tok})
		if rec.Header().Get("X-Baton-Schema-Outcome") != "applied" {
			t.Fatalf("MASI must still apply with isolation: %v", rec.Header())
		}
		rep.mu.Lock()
		wire := append([]byte(nil), rep.last...)
		rep.mu.Unlock()
		// Every model-facing byte is the MASI output; the salt is appended last.
		if !bytes.HasPrefix(wire, wantMASI[:len(wantMASI)-1]) {
			t.Fatalf("model-facing bytes changed by isolation:\n%s", wire)
		}
		var m map[string]any
		if err := json.Unmarshal(wire, &m); err != nil {
			t.Fatal(err)
		}
		s, _ := m["cache_salt"].(string)
		if prev, ok := got[tok]; ok && prev != s {
			t.Fatal("salt not stable for a tenant")
		}
		got[tok] = s
	}
	if got["tok-one"] == "" || got["tok-one"] == got["tok-two"] {
		t.Fatalf("tenants share a cache salt: %v", got)
	}
}

func TestCacheIsolationConfigGuards(t *testing.T) {
	base := func() *controlplane.Config {
		c := controlplane.Default()
		c.Model.ID = "m"
		c.Backend.BaseURL = "http://127.0.0.1:8000"
		c.Backend.CacheIsolation = controlplane.CacheIsolationConfig{Mode: "tenant", KeyEnv: "BATON_TEST_SALT_KEY"}
		return c
	}
	t.Setenv("BATON_TEST_SALT_KEY", "short")
	if err := base().Validate(); err == nil {
		t.Fatal("weak salt key accepted")
	}
	t.Setenv("BATON_TEST_SALT_KEY", "0123456789abcdef0123456789abcdef")
	if err := base().Validate(); err != nil {
		t.Fatalf("valid isolation config rejected: %v", err)
	}
	c := base()
	c.Security.AllowedUnknownRequestFields = []string{"cache_salt"}
	if err := c.Validate(); err == nil {
		t.Fatal("client-controlled cache_salt accepted with tenant isolation")
	}
	c = base()
	c.Backend.CacheIsolation.Mode = "global"
	if err := c.Validate(); err == nil {
		t.Fatal("unknown isolation mode accepted")
	}
}

func TestPoolFailoverUsesTheSingleRetryBudget(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b")}
	h := poolGateway(t, reps, func(c *controlplane.Config) {
		c.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 1}
	})
	hdr := map[string]string{"X-Session-Id": "ses_failover"}
	first := send(t, h, turnBody("sys", "task", 0), hdr).Header().Get("X-Baton-Replica")
	for _, r := range reps {
		if r.name == first {
			r.mu.Lock()
			r.down = true
			r.mu.Unlock()
		}
	}
	rec := send(t, h, turnBody("sys", "task", 1), hdr)
	if rec.Header().Get("X-Baton-Physical-Attempts") != "2" {
		t.Fatalf("physical attempts %q, want 2 (failed replica + failover)", rec.Header().Get("X-Baton-Physical-Attempts"))
	}
	if rec.Header().Get("X-Baton-Attempts") != "2" {
		t.Fatalf("gateway attempts %q", rec.Header().Get("X-Baton-Attempts"))
	}
	if rec.Header().Get("X-Baton-Replica") == first {
		t.Fatal("X-Baton-Replica reports the failed replica, not the one that served the request")
	}
	// The next turn sticks to the replica that actually holds the new prefix.
	next := send(t, h, turnBody("sys", "task", 2), hdr)
	if next.Header().Get("X-Baton-Replica") != rec.Header().Get("X-Baton-Replica") || next.Header().Get("X-Baton-Route") != "sticky" {
		t.Fatalf("after failover: replica=%s route=%s", next.Header().Get("X-Baton-Replica"), next.Header().Get("X-Baton-Route"))
	}
}

func TestChangedPrefixDoesNotClaimStickyWarmPlacement(t *testing.T) {
	reps := []*fakeReplica{newFakeReplica(t, "a"), newFakeReplica(t, "b")}
	h := poolGateway(t, reps, nil)
	hdr := map[string]string{"X-Session-Id": "ses_prefix"}
	first := send(t, h, turnBody("system A", "task", 0), hdr)
	if first.Header().Get("X-Baton-Prefix-Stable") != "unknown" {
		t.Fatalf("first prefix state: %v", first.Header())
	}
	changed := send(t, h, turnBody("system B", "task", 1), hdr)
	if changed.Header().Get("X-Baton-Prefix-Stable") != "false" {
		t.Fatalf("changed prefix not reported: %v", changed.Header())
	}
	if changed.Header().Get("X-Baton-Route") == "sticky" {
		t.Fatalf("changed prefix was routed as sticky: %v", changed.Header())
	}
}

func TestSessionScopeIncludesModel(t *testing.T) {
	g := &Gateway{}
	if g.scopeSessionModel("tenant", "model-a", "same") == g.scopeSessionModel("tenant", "model-b", "same") {
		t.Fatal("session scope ignored model identity")
	}
	if g.scopeSessionModel("tenant", "model-a", "same") != g.scopeSessionModel("tenant", "model-a", "same") {
		t.Fatal("session scope is not deterministic")
	}
}

func TestOlderCompletionDoesNotOverwriteNewerSessionState(t *testing.T) {
	g := &Gateway{sessions: affinity.NewTable(16, time.Hour)}
	key := affinity.SessionKey("s")
	newer := &chatContext{exec: execInfo{active: true, key: key, seq: 2, shape: affinity.Shape{InputBytes: 100}}}
	g.recordExecution(newer, &protocol.Usage{PromptTokens: 100, Source: "backend"})
	older := &chatContext{exec: execInfo{active: true, key: key, seq: 1, shape: affinity.Shape{InputBytes: 50}}}
	g.recordExecution(older, &protocol.Usage{PromptTokens: 50, Source: "backend"})
	e, ok := g.sessions.Get(key)
	if !ok || e.ObservedPromptTokens != 100 {
		t.Fatalf("older completion overwrote newer state: %+v ok=%v", e, ok)
	}
}
