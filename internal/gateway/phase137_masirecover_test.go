package gateway

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

const (
	// Text placed inside the response's "arguments" JSON string (two decode
	// levels: response JSON, then arguments JSON).
	p137Bad  = `def f():\\\\n    return 1`        // decoded content: literal backslash-n + indentation
	p137Good = `def f():\\n    return 1`            // decoded content: real line break
	p137Code = `print(\\\"a\\\\nb\\\")` // decoded content: print("a\nb"), a legitimate escape
)

func p137Reply(content string) string {
	return `{"id":"x","object":"chat.completion","model":"qwen2.5-7b-instruct-awq","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"c0","type":"function","function":{"name":"write_file","arguments":"{\"path\":\"a.py\",\"content\":\"` + content + `\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`
}

// p137RecoverGateway: the upstream answers with `first` unless the request
// carries the MASI representation (no root additionalProperties:false), in
// which case it answers with `transformed`.
func p137RecoverGateway(t *testing.T, mode, first, transformed string) (http.Handler, func() [][]byte) {
	t.Helper()
	var mu sync.Mutex
	var bodies [][]byte
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, b)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if bytes.Contains(b, []byte(`"additionalProperties":false}`)) || bytes.Contains(b, []byte(`"additionalProperties": false}`)) {
			io.WriteString(w, p137Reply(first))
			return
		}
		io.WriteString(w, p137Reply(transformed))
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
	cfg.SchemaIntelligence.Mode = mode
	cfg.SchemaIntelligence.Profile = "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false"
	prof := &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: "qwen2.5-7b-instruct-awq", ContextLimit: 32768,
		ChatTemplateSHA: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"}
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: "vllm", BaseURL: up.URL, Model: cfg.Backend.Model,
		ModelOverride: prof.BackendModel, Timeout: 5 * time.Second,
		Caps: backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true}})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	return g.Routes(), func() [][]byte { mu.Lock(); defer mu.Unlock(); return bodies }
}

const p137Req = `{"model":"qwen2.5-7b-instruct-awq","temperature":0,"messages":[{"role":"user","content":"Create a.py with f() returning 1"}],` +
	`"tools":[{"type":"function","function":{"name":"write_file","description":"Write a file.","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}}}]}`

func p137Do(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(p137Req))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	return rec
}

func TestP137RecoverModeSendsOriginalRequestWhenNoSignature(t *testing.T) {
	h, bodies := p137RecoverGateway(t, schemaintel.ModeRecover, p137Good, p137Good)
	rec := p137Do(h)
	if rec.Code != 200 || len(bodies()) != 1 {
		t.Fatalf("code=%d calls=%d", rec.Code, len(bodies()))
	}
	if !bytes.Contains(bodies()[0], []byte(`"additionalProperties":false`)) {
		t.Fatal("recover mode must not transform the first request")
	}
	if rec.Header().Get("X-Baton-Schema-Outcome") != "" || rec.Header().Get("X-Baton-Physical-Attempts") != "1" {
		t.Fatalf("headers %v", rec.Header())
	}
}

func TestP137RecoverModeRegeneratesOnceWithProfile(t *testing.T) {
	h, bodies := p137RecoverGateway(t, schemaintel.ModeRecover, p137Bad, p137Good)
	rec := p137Do(h)
	b := bodies()
	if rec.Code != 200 || len(b) != 2 {
		t.Fatalf("code=%d calls=%d", rec.Code, len(b))
	}
	if bytes.Contains(b[1], []byte(`"additionalProperties":false`)) {
		t.Fatal("recovery request must carry the profile representation")
	}
	if strings.Contains(rec.Body.String(), `\\\\n    return`) || !strings.Contains(rec.Body.String(), `def f():\\n    return 1`) {
		t.Fatalf("recovered response not committed: %s", rec.Body.String())
	}
	if rec.Header().Get("X-Baton-Schema-Outcome") != "recovered" || rec.Header().Get("X-Baton-Physical-Attempts") != "2" {
		t.Fatalf("headers %v", rec.Header())
	}
}

func TestP137RecoverModeKeepsOriginalWhenRecoveryDoesNotHelp(t *testing.T) {
	h, bodies := p137RecoverGateway(t, schemaintel.ModeRecover, p137Bad, p137Bad)
	rec := p137Do(h)
	if rec.Code != 200 || len(bodies()) != 2 {
		t.Fatalf("code=%d calls=%d (one recovery attempt at most)", rec.Code, len(bodies()))
	}
	if rec.Header().Get("X-Baton-Schema-Outcome") != "recovery_rejected_kept_original" || !strings.Contains(rec.Body.String(), `\\\\n    return`) {
		t.Fatalf("headers %v body %s", rec.Header(), rec.Body.String())
	}
}

func TestP137RecoverSignatureIgnoresLegitimateEscapes(t *testing.T) {
	h, bodies := p137RecoverGateway(t, schemaintel.ModeRecover, p137Code, p137Good)
	rec := p137Do(h)
	if rec.Code != 200 || len(bodies()) != 1 {
		t.Fatalf("one-liner with a string escape must not trigger recovery: calls=%d", len(bodies()))
	}
}

func TestP137EscapeSignatureUnit(t *testing.T) {
	for s, want := range map[string]bool{
		`def f():\n    return 1`:          true,
		"def f():\n    return 1":          false, // real newline
		`print("a\nb")`:                   false, // escape without indentation
		"x = 1\\n\ty = 2":                 true,
		`short\n  `:                       true,
		`a\n b`:                           false, // one space
		"mixed\\n    x\nreal":             false,
		`C:\new  folder`:                  false, // no backslash-n followed by two spaces? "\n" then "ew"
	} {
		if got := escapedIndentation(s); got != want {
			t.Errorf("%q: got %v want %v", s, got, want)
		}
	}
	free := freeTextProps(nil)
	if escapeSignature([]reliability.Candidate{{Name: "x", Arguments: []byte(`{"a":"def f():\\n    x"}`)}}, free) != "" {
		t.Fatal("tools without free-text properties must not match")
	}
}

func TestP137ExperimentalModeUnchanged(t *testing.T) {
	h, bodies := p137RecoverGateway(t, schemaintel.ModeExperimental, p137Bad, p137Good)
	rec := p137Do(h)
	if rec.Code != 200 || len(bodies()) != 1 || bytes.Contains(bodies()[0], []byte(`"additionalProperties":false`)) {
		t.Fatalf("experimental mode must transform the first request and not regenerate: calls=%d hdr=%v", len(bodies()), rec.Header())
	}
}
