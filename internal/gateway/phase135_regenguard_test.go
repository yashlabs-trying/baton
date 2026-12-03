package gateway

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// invalidCallGateway answers every request with a tool call whose arguments
// violate the declared schema ("path" must be a string). varying makes each
// answer differ (so only the deterministic-repeat rule can stop it).
func invalidCallGateway(t *testing.T, regen int, suppress, varying bool, deterministic ...bool) (http.Handler, *atomic.Int64) {
	var hits atomic.Int64
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		arg := 5
		if varying {
			arg = int(n)
		}
		body, _ := io.ReadAll(r.Body)
		if bytes.Contains(body, []byte(`"stream":true`)) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"tool_calls\":[{\"index\":0,\"id\":\"c1\",\"type\":\"function\",\"function\":{\"name\":\"read\",\"arguments\":\"{\\\"path\\\":%d}\"}}]},\"finish_reason\":null}]}\n\n", arg)
			fmt.Fprint(w, "data: {\"id\":\"x\",\"object\":\"chat.completion.chunk\",\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5,\"total_tokens\":15}}\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"x","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"read","arguments":"{\"path\":%d}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`, arg)
	}))
	t.Cleanup(up.Close)
	cfg := controlplane.Default()
	cfg.Model.ID, cfg.Model.Execution, cfg.Backend.Model = "m", "native", "m"
	cfg.Auth.Required, cfg.Sessions.Enabled, cfg.Security.RateLimitRPS = false, false, 0
	cfg.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: regen, SuppressIneffective: suppress,
		DeterministicRuntime: len(deterministic) > 0 && deterministic[0]}
	prof := &model.Profile{ID: "m", Family: "qwen2.5", BackendModel: "m", ContextLimit: 32768}
	tr := backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second})
	b, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: up.URL, Model: "m", ModelOverride: "m",
		Timeout: 5 * time.Second, Transport: tr, Caps: backend.Capabilities{NativeToolParsing: true, Usage: true}})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: b, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes(), &hits
}

func regenBody(temp string) []byte {
	return []byte(`{"model":"m","temperature":` + temp + `,"messages":[{"role":"user","content":"read a.txt"}],` +
		`"tools":[{"type":"function","function":{"name":"read","parameters":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}}]}`)
}

func TestRegenGuardStopsIneffectiveRegeneration(t *testing.T) {
	cases := []struct {
		name           string
		suppress, vary bool
		temp           string
		wantHits       int64
		wantReason     string
		deterministic  bool
	}{
		{"identical failure is not regenerated twice", true, false, "0.7", 2, "repeated_identical_failure", false},
		// Phase 13.7: temperature 0 alone is not determinism; the rule needs
		// an attested batch-invariant runtime.
		{"deterministic repeat on an attested runtime", true, true, "0", 2, "deterministic_repeat", true},
		{"temperature 0 on an unattested runtime keeps varying attempts", true, true, "0", 4, "", false},
		{"temperature 0, unattested, identical failure stops at the repeat", true, false, "0", 2, "repeated_identical_failure", false},
		{"stochastic, varying failures keep all attempts", true, true, "0.7", 4, "", false},
		{"guard disabled keeps all attempts", false, false, "0", 4, "", false},
	}
	for _, c := range cases {
		for _, stream := range []bool{false, true} {
			h, hits := invalidCallGateway(t, 3, c.suppress, c.vary, c.deterministic)
			body := bytes.Replace(regenBody(c.temp), []byte(`"model":"m"`), []byte(`"model":"m","stream":`+strconv.FormatBool(stream)), 1)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body)))
			if rec.Code == 200 {
				t.Fatalf("%s stream=%v: invalid call accepted", c.name, stream)
			}
			if got := hits.Load(); got != c.wantHits {
				t.Errorf("%s stream=%v: %d physical calls, want %d", c.name, stream, got, c.wantHits)
			}
			if got := rec.Header().Get("X-Baton-Regeneration-Suppressed"); got != c.wantReason {
				t.Errorf("%s stream=%v: suppression header %q, want %q", c.name, stream, got, c.wantReason)
			}
		}
	}
}
