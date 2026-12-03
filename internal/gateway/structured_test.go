package gateway

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const rfSchema = `{"type":"object","properties":{"name":{"type":"string"},"port":{"type":"integer","minimum":1},"tags":{"type":"array","items":{"type":"string"}}},"required":["name","port","tags"],"additionalProperties":false}`

func rfBody(stream bool, schema string, extra string) string {
	return `{"model":"qwen2.5-0.5b-instruct","stream":` + map[bool]string{true: "true", false: "false"}[stream] +
		`,"messages":[{"role":"user","content":"config please"}],"response_format":{"type":"json_schema","json_schema":{"name":"cfg","schema":` + schema + `}}` + extra + `}`
}

// rfGateway answers every call with content; calls counts physical backend calls.
func rfGateway(t *testing.T, content string, caps backend.Capabilities, mutate func(*controlplane.Config)) (*mockBackend, *httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	mb := &mockBackend{name: "vllm", caps: caps}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		calls.Add(1)
		return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop, Usage: protocol.Usage{PromptTokens: 3, CompletionTokens: 2, Source: "backend"},
			Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: content}}}}, nil
	}
	mb.streamFn = func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		calls.Add(1)
		mb.mu.Lock()
		mb.streamReqs = append(mb.streamReqs, req)
		mb.mu.Unlock()
		for i := 0; i < len(content); i += 7 {
			if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: content[i:min(i+7, len(content))]}); err != nil {
				return nil, "", err
			}
		}
		return &protocol.Usage{PromptTokens: 3, CompletionTokens: 2}, protocol.FinishStop, nil
	}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Regeneration.Enabled, c.Reliability.Regeneration.MaxAttempts = true, 2
		if mutate != nil {
			mutate(c)
		}
	})
	srv := httptest.NewServer(g.Routes())
	t.Cleanup(srv.Close)
	return mb, srv, &calls
}

var structuredCaps = backend.Capabilities{NativeToolParsing: true, StructuredOutput: true}

func errCode(t *testing.T, body []byte) string {
	t.Helper()
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	return e.Error.Code
}

func TestResponseFormatForwardedAndObserved(t *testing.T) {
	mb, srv, _ := rfGateway(t, `{"name":"api","port":8080,"tags":["a"]}`, structuredCaps, nil)
	resp, body := post(t, srv, rfBody(false, rfSchema, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "valid" {
		t.Fatalf("status %d validation %q body %s", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), body)
	}
	mb.mu.Lock()
	got := mb.chatReqs[0].ResponseFormat
	mb.mu.Unlock()
	if got == nil || got.Mode != protocol.ResponseFormatJSONSchema || string(got.Schema) != rfSchema {
		t.Fatalf("backend did not receive the original contract: %+v", got)
	}
}

func TestResponseFormatObserveNeverRejects(t *testing.T) {
	_, srv, _ := rfGateway(t, `{"name":"api","port":0,"tags":[]}`, structuredCaps, nil)
	resp, _ := post(t, srv, rfBody(false, rfSchema, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "invalid" {
		t.Fatalf("observe: status %d validation %q", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"))
	}
	_, srv2, _ := rfGateway(t, "Sure! ```json {}```", structuredCaps, nil)
	resp, _ = post(t, srv2, rfBody(false, rfSchema, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "not_json" {
		t.Fatalf("observe not_json: %d %q", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"))
	}
}

func TestResponseFormatObserveUnenforcedIsPartiallyVerified(t *testing.T) {
	schema := `{"type":"object","properties":{"a":{"type":"string"}},"dependentRequired":{"a":["b"]}}`
	_, srv, _ := rfGateway(t, `{"a":"x"}`, structuredCaps, nil)
	resp, _ := post(t, srv, rfBody(false, schema, ""), nil)
	if v := resp.Header.Get("X-Baton-Response-Validation"); v != "partially_verified" {
		t.Fatalf("validation %q, want partially_verified (dependentRequired is not enforced)", v)
	}
}

func TestResponseFormatEnforceNonStreamNoRegeneration(t *testing.T) {
	_, srv, calls := rfGateway(t, `{"name":"api","port":0,"tags":[]}`, structuredCaps, func(c *controlplane.Config) { c.Generation.Validation = "enforce" })
	resp, body := post(t, srv, rfBody(false, rfSchema, ""), nil)
	if resp.StatusCode != 502 || errCode(t, body) != "response_format_violation" {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("physical backend calls = %d, want 1 (no regeneration)", n)
	}
}

func TestResponseFormatEnforceStreamHoldsBytes(t *testing.T) {
	enforce := func(c *controlplane.Config) { c.Generation.Validation = "enforce" }
	_, srv, _ := rfGateway(t, `{"name":"api","port":0,"tags":[]}`, structuredCaps, enforce)
	resp, body := post(t, srv, rfBody(true, rfSchema, ""), nil)
	if strings.Contains(string(body), `\"name\"`) || strings.Contains(string(body), `"port"`) {
		t.Fatalf("invalid content leaked to client: %s", body)
	}
	if !strings.Contains(string(body), "response_format_violation") {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}
	_, srv2, _ := rfGateway(t, `{"name":"api","port":8080,"tags":["a"]}`, structuredCaps, enforce)
	resp, body = post(t, srv2, rfBody(true, rfSchema, ""), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "valid" || !strings.Contains(string(body), "8080") {
		t.Fatalf("valid stream: status %d header %q body %s", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), body)
	}
}

func TestResponseFormatRefusedWhenBackendCannotEnforce(t *testing.T) {
	_, srv, calls := rfGateway(t, `{}`, backend.Capabilities{NativeToolParsing: true}, nil)
	resp, body := post(t, srv, rfBody(false, rfSchema, ""), nil)
	if resp.StatusCode != 422 || errCode(t, body) != "unsupported_capability" || calls.Load() != 0 {
		t.Fatalf("status %d code %q calls %d", resp.StatusCode, errCode(t, body), calls.Load())
	}
}

func TestResponseFormatVLLMToolInteraction(t *testing.T) {
	vllm := func(c *controlplane.Config) { c.Generation.Runtime = "vllm-0.10" }
	tools := `,"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object"}}}]`
	_, srv, calls := rfGateway(t, `{"name":"api","port":1,"tags":[]}`, structuredCaps, vllm)
	resp, body := post(t, srv, rfBody(false, rfSchema, tools), nil)
	if resp.StatusCode != 422 || errCode(t, body) != "unsupported_capability" || calls.Load() != 0 {
		t.Fatalf("vllm+tools: status %d body %s", resp.StatusCode, body)
	}
	resp, body = post(t, srv, rfBody(false, rfSchema, tools+`,"tool_choice":"none"`), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("tool_choice none must be allowed: %d %s", resp.StatusCode, body)
	}
}

func TestResponseFormatInvalidSchemaRejected(t *testing.T) {
	_, srv, calls := rfGateway(t, `{}`, structuredCaps, func(c *controlplane.Config) { c.Generation.Validation = "enforce" })
	resp, body := post(t, srv, rfBody(false, `{"type":"strng"}`, ""), nil)
	if resp.StatusCode != 400 || errCode(t, body) != "invalid_schema" || calls.Load() != 0 {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}
}

func TestPlainRequestUntouchedByStructuredPath(t *testing.T) {
	mb, srv, _ := rfGateway(t, "hello", structuredCaps, func(c *controlplane.Config) { c.Generation.Validation = "enforce" })
	resp, body := post(t, srv, `{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}]}`, nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Response-Validation") != "" || !strings.Contains(string(body), "hello") {
		t.Fatalf("plain request changed: %d %q %s", resp.StatusCode, resp.Header.Get("X-Baton-Response-Validation"), body)
	}
	mb.mu.Lock()
	defer mb.mu.Unlock()
	if mb.chatReqs[0].ResponseFormat != nil {
		t.Fatal("response_format invented for a plain request")
	}
}

// Observe mode never rejects: a schema the validator cannot compile (here an
// unsupported dialect) is forwarded and reported, exactly as before Apex.
func TestResponseFormatObserveForwardsUncompilableSchema(t *testing.T) {
	schema := `{"$schema":"http://json-schema.org/draft-03/schema#","type":"object"}`
	mb, srv, calls := rfGateway(t, `{"a":1}`, structuredCaps, nil)
	resp, body := post(t, srv, rfBody(false, schema, ""), nil)
	if resp.StatusCode != 200 || calls.Load() != 1 || resp.Header.Get("X-Baton-Response-Validation") != "unsupported_schema" {
		t.Fatalf("status %d calls %d header %q body %s", resp.StatusCode, calls.Load(), resp.Header.Get("X-Baton-Response-Validation"), body)
	}
	mb.mu.Lock()
	defer mb.mu.Unlock()
	if string(mb.chatReqs[0].ResponseFormat.Schema) != schema {
		t.Fatal("schema not forwarded unchanged")
	}
}
