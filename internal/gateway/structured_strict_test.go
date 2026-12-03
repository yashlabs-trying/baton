package gateway

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

var enforce = func(c *controlplane.Config) { c.Generation.Validation = "enforce" }

// Schemas whose mandatory semantics the validator does not enforce. Under
// enforce they must be refused before any inference is dispatched.
var unenforceableSchemas = map[string]string{
	"dependentRequired":     `{"type":"object","properties":{"a":{"type":"string"},"b":{"type":"string"}},"dependentRequired":{"a":["b"]}}`,
	"dependentSchemas":      `{"type":"object","dependentSchemas":{"a":{"required":["b"]}}}`,
	"unevaluatedProperties": `{"type":"object","properties":{"a":{"type":"string"}},"unevaluatedProperties":false}`,
	"remote $ref":           `{"type":"object","properties":{"a":{"$ref":"https://example.com/defs.json#/a"}}}`,
	"unresolved pointer":    `{"type":"object","properties":{"a":{"$ref":"#/$defs/missing"}}}`,
	"nested $id scope":      `{"type":"object","properties":{"a":{"$id":"a.json","type":"string"}}}`,
	"if/then":               `{"type":"object","if":{"required":["a"]},"then":{"required":["b"]}}`,
	"multipleOf":            `{"type":"object","properties":{"n":{"type":"integer","multipleOf":2}}}`,
}

func TestEnforceRefusesUnenforceableSchemaBeforeDispatch(t *testing.T) {
	for name, sc := range unenforceableSchemas {
		for _, stream := range []bool{false, true} {
			_, srv, calls := rfGateway(t, `{"a":"x"}`, structuredCaps, enforce)
			resp, body := post(t, srv, rfBody(stream, sc, ""), nil)
			if resp.StatusCode != 422 || errCode(t, body) != "unenforceable_schema" {
				t.Errorf("%s stream=%v: status %d body %s", name, stream, resp.StatusCode, body)
			}
			if n := calls.Load(); n != 0 {
				t.Errorf("%s stream=%v: %d upstream calls, want 0", name, stream, n)
			}
		}
	}
}

// Annotations are not assertions: an otherwise enforceable schema that only
// carries documentation metadata or vendor keys is dispatched and verified.
func TestEnforceAcceptsAnnotatedSupportedSchema(t *testing.T) {
	sc := `{"$id":"https://example.com/cfg","$comment":"c","title":"Config","description":"d","x-order":1,"propertyOrdering":["name"],` +
		`"type":"object","properties":{"name":{"type":"string","description":"n","examples":["api"],"format":"hostname"},"port":{"type":"integer","minimum":1,"default":80},"tags":{"type":"array","items":{"type":"string"}}},` +
		`"required":["name","port","tags"],"additionalProperties":false}`
	for _, stream := range []bool{false, true} {
		_, srv, calls := rfGateway(t, `{"name":"api","port":8080,"tags":["a"]}`, structuredCaps, enforce)
		resp, body := post(t, srv, rfBody(stream, sc, ""), nil)
		if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "valid" || calls.Load() != 1 {
			t.Fatalf("stream=%v: status %d validation %q calls %d body %s", stream, resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), calls.Load(), body)
		}
	}
}

// Defense in depth: even if a partially verifiable schema reached response
// validation (for example via a future code path), enforce must not accept it.
func TestEnforceNeverAcceptsPartialVerification(t *testing.T) {
	g := testGateway(t, &mockBackend{name: "m"}, enforce)
	ir := &protocol.Request{ResponseFormat: &protocol.ResponseFormat{Mode: protocol.ResponseFormatJSONSchema, Schema: []byte(unenforceableSchemas["dependentRequired"])}}
	for _, text := range []string{`{"a":"x","b":"y"}`, `{"a":"x"}`} {
		result, out, ok := g.responseFormatOutcome(ir, text)
		if ok || out.AllValid || result != "partially_verified" || out.Code != "response_format_violation" {
			t.Fatalf("text %s: result %q ok %v outcome %+v", text, result, ok, out)
		}
	}
	ir.ResponseFormat.Schema = []byte(`{"type":"object","x-vendor":true}`)
	if result, _, ok := g.responseFormatOutcome(ir, `{}`); !ok || result != "valid" {
		t.Fatalf("annotation-only schema: %q %v", result, ok)
	}
}

func TestObserveNeverRejectsAndOffAddsNothing(t *testing.T) {
	sc := unenforceableSchemas["dependentRequired"]
	_, srv, calls := rfGateway(t, `{"a":"x"}`, structuredCaps, nil)
	resp, _ := post(t, srv, rfBody(false, sc, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "partially_verified" || calls.Load() != 1 {
		t.Fatalf("observe: %d %q %d", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), calls.Load())
	}
	off := func(c *controlplane.Config) { c.Generation.Validation = "off" }
	mb, srv2, _ := rfGateway(t, `not json at all`, structuredCaps, off)
	resp, body := post(t, srv2, rfBody(false, sc, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "" || !strings.Contains(string(body), "not json at all") {
		t.Fatalf("off: %d %q %s", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), body)
	}
	mb.mu.Lock()
	defer mb.mu.Unlock()
	if mb.chatReqs[0].ResponseFormat == nil {
		t.Fatal("off mode must still forward the client's response_format")
	}
}

// Across a replica failover, whichever replica answers, enforce never
// delivers invalid structured output and never adds physical attempts.
func TestEnforceAcrossPoolFailover(t *testing.T) {
	var aCalls, bCalls atomic.Int32
	a := &mockBackend{name: "vllm", noRecord: true, caps: structuredCaps, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		aCalls.Add(1)
		return nil, &backend.Error{Status: 503, Code: "backend_unavailable", Message: "down", Retryable: true, Cause: errors.New("down")}
	}}
	b := &mockBackend{name: "vllm", noRecord: true, caps: structuredCaps, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		bCalls.Add(1)
		return &protocol.Response{ID: "r", Model: req.Model, Finish: protocol.FinishStop,
			Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: `{"name":"api","port":0,"tags":[]}`}}}}, nil
	}}
	pool, err := backend.NewPool(backend.PoolOptions{Name: "vllm", Replicas: []backend.Backend{a, b}, Names: []string{"a", "b"}, Policy: "round_robin"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := controlplane.Default()
	cfg.Model.ID, cfg.Model.Execution, cfg.Auth.Required, cfg.Sessions.Enabled = "qwen2.5-0.5b-instruct", "native", false, false
	cfg.Generation.Validation = "enforce"
	g, err := New(Options{Config: cfg, Profile: &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768}, Backend: pool, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	for i := 0; i < 8; i++ {
		resp, body := post(t, srv, rfBody(false, rfSchema, ""), nil)
		if resp.StatusCode == 200 {
			t.Fatalf("invalid structured output delivered: %s", body)
		}
	}
	if aCalls.Load()+bCalls.Load() != 8 {
		t.Fatalf("physical calls a=%d b=%d, want exactly 8 total", aCalls.Load(), bCalls.Load())
	}
	if bCalls.Load() == 0 {
		t.Fatal("failover replica never served")
	}
}

// generation.runtime describes the primary backend only: a request served by
// a differently named backend is not subject to the vLLM 0.10 rule.
func TestRuntimeRuleScopedToPrimaryBackend(t *testing.T) {
	tools := `,"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object"}}}]`
	vllm := func(c *controlplane.Config) { c.Generation.Runtime = "vllm-0.10"; c.Backend.Name = "vllm" }
	_, srv, calls := rfGateway(t, `{"name":"api","port":1,"tags":[]}`, structuredCaps, vllm)
	if resp, _ := post(t, srv, rfBody(false, rfSchema, tools), nil); resp.StatusCode != 422 || calls.Load() != 0 {
		t.Fatalf("primary vllm backend: status %d calls %d", resp.StatusCode, calls.Load())
	}
	other := func(c *controlplane.Config) { c.Generation.Runtime = "vllm-0.10"; c.Backend.Name = "primary-vllm" }
	_, srv2, calls2 := rfGateway(t, `{"name":"api","port":1,"tags":[]}`, structuredCaps, other)
	if resp, body := post(t, srv2, rfBody(false, rfSchema, tools), nil); resp.StatusCode != 200 || calls2.Load() != 1 {
		t.Fatalf("unrelated backend must not inherit the rule: status %d calls %d %s", resp.StatusCode, calls2.Load(), body)
	}
}

// Enforce-mode streams are buffered until validated. The buffer is bounded by
// reliability.max_buffer_bytes: an oversized answer fails with a typed error,
// nothing of it reaches the client, and no extra inference is attempted.
func TestEnforceStreamBufferIsBounded(t *testing.T) {
	big := `{"name":"` + strings.Repeat("a", 64<<10) + `","port":1,"tags":[]}`
	_, srv, calls := rfGateway(t, big, structuredCaps, func(c *controlplane.Config) {
		c.Generation.Validation = "enforce"
		c.Reliability.MaxBufferBytes = 16 << 10
	})
	resp, body := post(t, srv, rfBody(true, rfSchema, ""), nil)
	if strings.Contains(string(body), "aaaaaaaaaaaaaaaa") {
		t.Fatalf("buffered content leaked: %.200s", body)
	}
	if !strings.Contains(string(body), "buffer_limit_exceeded") || calls.Load() != 1 {
		t.Fatalf("status %d calls %d body %.300s", resp.StatusCode, calls.Load(), body)
	}
}
