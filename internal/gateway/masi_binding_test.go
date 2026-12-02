package gateway

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// masiProductionGateway builds the gateway the way cmd/gateway/main.go does:
// a real OpenAIBackend whose ModelOverride is the production profile's
// backend_model. Earlier MASI tests used a mock that always reported raw
// forwarding, which is why the Phase 10.7 production activation defect was
// not caught.
func masiProductionGateway(t *testing.T, backendModel string) (http.Handler, func() []byte) {
	t.Helper()
	var mu sync.Mutex
	var last []byte
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = b
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"x","object":"chat.completion","model":"qwen2.5-7b-instruct-awq","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"c0","type":"function","function":{"name":"write_file","arguments":"{\"path\":\"a.py\",\"content\":\"def f():\\n    return 1\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`)
	}))
	t.Cleanup(up.Close)

	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Reliability.Mode = "strict"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Backend.Name = "vllm"
	cfg.Backend.Model = "qwen2.5-7b-instruct-awq"
	cfg.SchemaIntelligence.Mode = schemaintel.ModeExperimental
	cfg.SchemaIntelligence.Profile = "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false"
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: backendModel, ContextLimit: 32768,
		ChatTemplateSHA: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"}
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: cfg.Backend.Name, BaseURL: up.URL, Model: cfg.Backend.Model,
		ModelOverride: prof.BackendModel, Timeout: 5 * time.Second,
		Caps: backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes(), func() []byte { mu.Lock(); defer mu.Unlock(); return last }
}

func masiFixture(t *testing.T) []byte {
	raw, err := os.ReadFile("../schemaintel/testdata/phase9_direct_first_turn.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestMASIActivatesWithProductionBackendModel(t *testing.T) {
	for _, bm := range []string{"qwen2.5-7b-instruct-awq", ""} {
		h, sent := masiProductionGateway(t, bm)
		body := masiFixture(t)
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("backend_model=%q status %d: %s", bm, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("X-Baton-Schema-Outcome"); got != "applied" {
			t.Fatalf("backend_model=%q: MASI outcome %q (abstain %q), want applied", bm, got, rec.Header().Get("X-Baton-Schema-Abstain"))
		}
		out := sent()
		if bytes.Contains(out, []byte(`"additionalProperties":false`)) {
			t.Fatalf("backend_model=%q: transformation did not reach the wire", bm)
		}
		want, _ := schemaintel.Apply(mustProfile(t), body, compiledFor(t, body))
		if !bytes.Equal(out, want) {
			t.Fatalf("backend_model=%q: outbound bytes differ from the authorized transform", bm)
		}
	}
}

func TestMASIAbstainsWhenModelRewriteRequired(t *testing.T) {
	h, sent := masiProductionGateway(t, "qwen2.5-7b-instruct-awq")
	body := bytes.Replace(masiFixture(t), []byte(`"model":"qwen2.5-7b-instruct-awq"`), []byte(`"model":"default"`), 1)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Baton-Schema-Outcome"); got != "abstained" || rec.Header().Get("X-Baton-Schema-Abstain") != schemaintel.ReasonNotPassthrough {
		t.Fatalf("alias request must abstain: outcome=%q reason=%q", got, rec.Header().Get("X-Baton-Schema-Abstain"))
	}
	out := sent()
	if !strings.Contains(string(out), `"model":"qwen2.5-7b-instruct-awq"`) {
		t.Fatalf("re-encoded request must carry the served model: %s", out)
	}
	if !bytes.Contains(out, []byte(`"additionalProperties":false`)) {
		t.Fatal("abstained request must keep the original schema")
	}
}

func mustProfile(t *testing.T) *schemaintel.Profile {
	p, ok := schemaintel.Lookup("qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false")
	if !ok {
		t.Fatal("profile missing")
	}
	return &p
}

func compiledFor(t *testing.T, body []byte) map[string]*schema.Schema {
	wire, err := protocol.DecodeOpenAIChatRequestAllow(body, nil)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		t.Fatal(err)
	}
	ts, err := reliability.BuildToolSet(ir.Tools)
	if err != nil {
		t.Fatal(err)
	}
	return ts.ByName
}
