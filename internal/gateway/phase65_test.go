package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

const writeFileTools = `[{"type":"function","function":{"name":"write_file","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}}}]`

func TestRawPythonLiteralRepair(t *testing.T) {
	text := "<tool_call>\n{\"name\": \"write_file\", \"arguments\": {\"path\": \"sealed_lib_0.py\", \"content\": 'def existing():\n    return 1\n\ndef answer_0():\n    return 200'}}\n</tool_call>"
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{RawCompletion: true},
		rawFn: func(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
			if err := emit(text); err != nil {
				return nil, "", err
			}
			return &protocol.Usage{}, protocol.FinishToolCalls, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Model.Execution = "raw"
		c.Reliability.Regeneration.Enabled = false
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, writeFileTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	res := collectSSE(t, strings.NewReader(string(body)))
	if len(res.args) != 1 {
		t.Fatalf("args=%v", res.args)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(res.args[0]), &got); err != nil {
		t.Fatalf("args invalid: %v (%q)", err, res.args[0])
	}
	if got["path"] != "sealed_lib_0.py" || !strings.Contains(fmt.Sprint(got["content"]), "return 200") {
		t.Fatalf("decoded %+v", got)
	}
	if v := g.metrics.Value("baton_repairs_total", telemetry.Labels{"level": "R2", "kind": "convert_python_literals"}); v < 1 {
		t.Fatalf("repair metric=%v", v)
	}
}

func TestRawPythonLiteralRepairAbstains(t *testing.T) {
	text := "<tool_call>\n{\"name\": \"edit\", \"arguments\": {\"path\": \"a\", \"content\": 'unterminated}}\n</tool_call>"
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{RawCompletion: true},
		rawFn: func(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
			_ = emit(text)
			return &protocol.Usage{}, protocol.FinishToolCalls, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Model.Execution = "raw"
		c.Reliability.Regeneration.Enabled = false
		c.Reliability.InvalidOutput = "reject"
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, writeFileTools), nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
}

func TestUpstreamStatusAndRetryAfterPreserved(t *testing.T) {
	for _, status := range []int{429, 500, 503} {
		mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
			chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
				return nil, &backend.Error{Status: status, Code: "upstream_code", Message: "upstream " + fmt.Sprint(status),
					Retryable: true, RetryAfter: 2 * time.Second}
			}}
		g := testGateway(t, mb, func(c *controlplane.Config) {
			c.Reliability.Regeneration.Enabled = false
		})
		srv := httptest.NewServer(g.Routes())
		resp, body := post(t, srv, chatBody(false, editTools), nil)
		srv.Close()
		if resp.StatusCode != status {
			t.Fatalf("status %d want %d body=%s", resp.StatusCode, status, body)
		}
		if got := resp.Header.Get("Retry-After"); status == 429 && got != "2" {
			t.Fatalf("retry-after=%q", got)
		}
		var env struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal([]byte(body), &env)
		if env.Error.Code != "upstream_code" {
			t.Fatalf("code=%q body=%s", env.Error.Code, body)
		}
	}
}

func TestSessionIdentityIsTenantScoped(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, nil)
	a := g.scopeSession("tenant-a", "same-id")
	b := g.scopeSession("tenant-b", "same-id")
	if a == b || a == "" {
		t.Fatalf("session identities collide: %q %q", a, b)
	}
	if a != g.scopeSession("tenant-a", "same-id") {
		t.Fatal("session identity is not stable")
	}
}

func TestContextObservationHeaders(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Context.Mode = "observe"
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if resp.Header.Get("X-Baton-Context-Pressure") == "" || resp.Header.Get("X-Baton-Context-Limit") == "" {
		t.Fatalf("missing context headers: %v", resp.Header)
	}
	if resp.Header.Get("X-Baton-Context-Low") == "" {
		t.Fatal("missing lower bound header")
	}
}

func TestUpstreamAddressNotDisclosed(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return nil, &backend.Error{Code: "backend_unreachable",
				Message: "Post \"http://127.0.0.1:9000/m/ok/v1/chat/completions\": dial refused", Retryable: true}
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Regeneration.Enabled = false })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	_, body := post(t, srv, chatBody(false, editTools), nil)
	if strings.Contains(string(body), "127.0.0.1:9000") || strings.Contains(string(body), "http://") {
		t.Fatalf("upstream address disclosed: %s", body)
	}
}

func TestAttemptHeaderOnNonStreaming(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, chatBody(false, ""), nil)
	if got := resp.Header.Get("X-Baton-Attempts"); got != "1" {
		t.Fatalf("attempts header=%q", got)
	}
}

func TestNativeContentRecovery(t *testing.T) {
	content := "<tool_call>\n{\"name\": \"write_file\", \"arguments\": {\"path\": \"a.txt\", \"content\": 'hi'}}\n</tool_call>"
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: content}}}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.NativeContentRecovery = true
		c.Reliability.Regeneration.Enabled = false
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	code, raw := doJSON(t, srv.URL+"/v1/chat/completions", chatBody(false, writeFileTools), nil)
	if code != 200 {
		t.Fatalf("%d %s", code, raw)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content   any `json:"content"`
				ToolCalls []struct {
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Choices) != 1 || len(out.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("no recovered call: %s", raw)
	}
	if out.Choices[0].Message.ToolCalls[0].Function.Name != "write_file" {
		t.Fatalf("name %q", out.Choices[0].Message.ToolCalls[0].Function.Name)
	}
}

func TestNativeContentRecoveryRejectsProse(t *testing.T) {
	content := "Example only: <tool_call>{\"name\": \"write_file\", \"arguments\": {\"path\":\"a\",\"content\":\"hi\"}}</tool_call>"
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: content}}}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.NativeContentRecovery = true
		c.Reliability.Regeneration.Enabled = false
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	code, raw := doJSON(t, srv.URL+"/v1/chat/completions", chatBody(false, writeFileTools), nil)
	if code != 200 || strings.Contains(string(raw), `"tool_calls"`) {
		t.Fatalf("%d %s", code, raw)
	}
}

func TestUsageSourceHeader(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}},
				Usage:   protocol.Usage{PromptTokens: 10, CompletionTokens: 2, TotalTokens: 12, Source: "backend"}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Regeneration.Enabled = false })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, chatBody(false, ""), nil)
	if resp.Header.Get("X-Baton-Usage-Source") != "backend" || resp.Header.Get("X-Baton-Usage-Measured") != "true" {
		t.Fatalf("headers: %v", resp.Header)
	}
}
