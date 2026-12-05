package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

type mockBackend struct {
	name     string
	caps     backend.Capabilities
	noRecord bool

	mu          sync.Mutex
	streamReqs  []*protocol.Request
	chatReqs    []*protocol.Request
	rawPrompts  []string
	rawSampling []protocol.Sampling

	streamFn func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error)
	chatFn   func(ctx context.Context, req *protocol.Request) (*protocol.Response, error)
	rawFn    func(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error)
}

func (m *mockBackend) Name() string                       { return m.name }
func (m *mockBackend) Capabilities() backend.Capabilities { return m.caps }
func (m *mockBackend) Health(ctx context.Context) error   { return nil }

func (m *mockBackend) ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	if !m.noRecord {
		m.mu.Lock()
		m.streamReqs = append(m.streamReqs, req)
		m.mu.Unlock()
	}
	if m.streamFn == nil {
		return &protocol.Usage{}, protocol.FinishStop, nil
	}
	return m.streamFn(ctx, req, emit)
}

func (m *mockBackend) Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	if !m.noRecord {
		m.mu.Lock()
		m.chatReqs = append(m.chatReqs, req)
		m.mu.Unlock()
	}
	if m.chatFn == nil {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{Role: protocol.RoleAssistant}, Finish: protocol.FinishStop}, nil
	}
	return m.chatFn(ctx, req)
}

func (m *mockBackend) RawCompletionStream(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	if !m.noRecord {
		m.mu.Lock()
		m.rawPrompts = append(m.rawPrompts, prompt)
		m.rawSampling = append(m.rawSampling, s)
		m.mu.Unlock()
	}
	if m.rawFn == nil {
		return &protocol.Usage{}, protocol.FinishStop, nil
	}
	return m.rawFn(ctx, prompt, s, emit)
}

func testGateway(t *testing.T, mb *mockBackend, mutate func(*controlplane.Config)) *Gateway {
	t.Helper()
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Model.Execution = "auto"
	cfg.Reliability.Mode = "strict"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Telemetry.Metrics = true
	if mutate != nil {
		mutate(cfg)
	}
	profile := &model.Profile{
		ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 32768,
		Recovery: model.ProfileRecovery{
			AllowRepair: true, AllowRegeneration: true, MaxRegenerations: 1,
			Repair: model.RepairProfile{EscapeControlChars: true, RemoveTrailingComma: true, CloseContainers: true, MaxClosers: 8},
		},
	}
	rend, err := model.NewRenderer(profile)
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(Options{
		Config: cfg, Profile: profile, Renderer: rend, Backend: mb,
		Metrics: telemetry.NewMetrics(), Logger: nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

const editTools = `[{"type":"function","function":{"name":"edit","description":"Edit a file","parameters":{
"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"},"content":{"type":"string"}},
"required":["path","line"],"additionalProperties":false}}}]`

func chatBody(stream bool, tools string) string {
	toolsPart := ""
	if tools != "" {
		toolsPart = `,"tools":` + tools + `,"tool_choice":"auto"`
	}
	return `{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"edit a.go"}],
"stream":` + fmt.Sprint(stream) + `,"stream_options":{"include_usage":true}` + toolsPart + `}`
}

type sseResult struct {
	content   string
	reasoning string
	args      map[int]string
	names     map[int]string
	ids       map[int]string
	finish    string
	usage     *protocol.OpenAIUsage
	errCode   string
	errMsg    string
	done      bool
}

func collectSSE(t *testing.T, body io.Reader) sseResult {
	t.Helper()
	res := sseResult{args: map[int]string{}, names: map[int]string{}, ids: map[int]string{}}
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		if payload == "[DONE]" {
			res.done = true
			continue
		}
		var env struct {
			Error *protocol.OpenAIError `json:"error"`
			protocol.OpenAIChatChunk
		}
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			t.Fatalf("bad sse payload %q: %v", payload, err)
		}
		if env.Error != nil {
			res.errCode = env.Error.Code
			res.errMsg = env.Error.Message
			continue
		}
		if env.Usage != nil {
			res.usage = env.Usage
		}
		for _, ch := range env.Choices {
			if ch.Delta.Content != nil {
				res.content += *ch.Delta.Content
			}
			res.reasoning += ch.Delta.ReasoningContent
			for _, tc := range ch.Delta.ToolCalls {
				idx := 0
				if tc.Index != nil {
					idx = *tc.Index
				}
				if tc.ID != "" {
					res.ids[idx] = tc.ID
				}
				if tc.Function.Name != "" {
					res.names[idx] = tc.Function.Name
				}
				res.args[idx] += tc.Function.Arguments
			}
			if ch.FinishReason != nil {
				res.finish = *ch.FinishReason
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return res
}

func post(t *testing.T, srv *httptest.Server, body string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func validStream(t *testing.T) func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	return func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "working "}); err != nil {
			return nil, "", err
		}
		if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "call_1", Name: "edit"}}); err != nil {
			return nil, "", err
		}
		if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go",`}}); err != nil {
			return nil, "", err
		}
		if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `"line":1}`}}); err != nil {
			return nil, "", err
		}
		if err := emit(protocol.StreamEvent{Type: protocol.EventFinish, Finish: protocol.FinishToolCalls}); err != nil {
			return nil, "", err
		}
		return &protocol.Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15, CacheObserved: true, CachedTokens: 4}, protocol.FinishToolCalls, nil
	}
}

func TestGatewayStreamValid(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true, Usage: true}, streamFn: validStream(t)}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.content != "working " {
		t.Fatalf("content=%q", r.content)
	}
	if r.names[0] != "edit" || r.ids[0] != "call_1" {
		t.Fatalf("tool=%+v", r)
	}
	if r.args[0] != `{"path":"a.go","line":1}` {
		t.Fatalf("args=%q", r.args[0])
	}
	if r.finish != "tool_calls" || !r.done {
		t.Fatalf("finish=%q done=%v", r.finish, r.done)
	}
	if r.usage == nil || r.usage.PromptTokensDetails == nil || r.usage.PromptTokensDetails.CachedTokens != 4 {
		t.Fatalf("usage=%+v", r.usage)
	}
}

func TestGatewayStrictFullNoPartialCalls(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "candidate"})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go"}`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.InvalidOutput = "reject"
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "candidate") || strings.Contains(string(body), `"tool_calls"`) {
		t.Fatalf("unvalidated content leaked: %s", body)
	}
	var env protocol.OpenAIErrorEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Fatal(err)
	}
	if env.Error.Code != "schema_invalid" {
		t.Fatalf("code=%s body=%s", env.Error.Code, body)
	}
}

func TestGatewayStrictStreamsTextThenError(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "thinking"})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "shell"}})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"cmd":"rm -rf /"}`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.InvalidOutput = "reject" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.content != "thinking" {
		t.Fatalf("content=%q", r.content)
	}
	if r.errCode != "unknown_tool" {
		t.Fatalf("err=%s %s", r.errCode, r.errMsg)
	}
	if len(r.names) != 0 {
		t.Fatalf("unvalidated tool exposed: %+v", r.names)
	}
	if len(mb.streamReqs) != 1 {
		t.Fatalf("post-commit retry occurred: %d", len(mb.streamReqs))
	}
}

func TestGatewayRepairTrailingComma(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go","line":1,}`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Mode = "strict_full" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.args[0] != `{"path":"a.go","line":1}` {
		t.Fatalf("args=%q", r.args[0])
	}
	if g.metrics.Value("baton_repairs_total", telemetry.Labels{"level": "R1", "kind": "remove_trailing_comma"}) != 1 {
		t.Fatal("repair metric not recorded")
	}
}

func TestGatewayDoubleEncoded(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
		emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `"{\"path\":\"a.go\",\"line\":1}"`}})
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Mode = "strict_full" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.args[0] != `{"path":"a.go","line":1}` {
		t.Fatalf("args=%q", r.args[0])
	}
	if g.metrics.Value("baton_repairs_total", telemetry.Labels{"level": "R2", "kind": "decode_double_encoded_arguments"}) != 1 {
		t.Fatal("R2 metric missing")
	}
}

func TestGatewayRegeneration(t *testing.T) {
	var mu sync.Mutex
	attempt := 0
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		mu.Lock()
		attempt++
		n := attempt
		mu.Unlock()
		if n == 1 {
			emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go"}`}})
		} else {
			if req.ToolChoice == nil || req.ToolChoice.Mode != protocol.ToolChoiceRequired {
				t.Errorf("regeneration did not force tool_choice=required: %+v", req.ToolChoice)
			}
			emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c2", Name: "edit"}})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go","line":2}`}})
		}
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.Regeneration.Enabled = true
		c.Reliability.Regeneration.MaxAttempts = 1
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.args[0] != `{"path":"a.go","line":2}` {
		t.Fatalf("args=%q", r.args[0])
	}
	if attempt != 2 {
		t.Fatalf("attempts=%d", attempt)
	}
}

func TestGatewayRawPath(t *testing.T) {
	mb := &mockBackend{name: "raw", caps: backend.Capabilities{RawCompletion: true}, rawFn: func(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
		parts := []string{
			"I will fix it. <tool_call>{\"name\":\"edit\",\"arguments\":{\"path\":\"a.go\",\"line\":1}}",
			"</tool_call>",
		}
		for _, p := range parts {
			if err := emit(p); err != nil {
				return nil, "", err
			}
		}
		return &protocol.Usage{PromptTokens: 20, CompletionTokens: 8}, protocol.FinishStop, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Mode = "strict_full" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	r := collectSSE(t, bytes.NewReader(body))
	if r.content != "I will fix it. " {
		t.Fatalf("content=%q", r.content)
	}
	if r.names[0] != "edit" || r.args[0] != `{"path":"a.go","line":1}` {
		t.Fatalf("tool=%+v", r)
	}
	if len(mb.rawPrompts) != 1 || !strings.Contains(mb.rawPrompts[0], "<|im_start|>system") || !strings.Contains(mb.rawPrompts[0], "<tools>") {
		t.Fatalf("prompt not rendered as expected: %q", mb.rawPrompts[0])
	}
}

func TestGatewayRawTruncated(t *testing.T) {
	mb := &mockBackend{name: "raw", caps: backend.Capabilities{RawCompletion: true}, rawFn: func(ctx context.Context, prompt string, s protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
		return &protocol.Usage{}, protocol.FinishLength, emit(`<tool_call>{"name":"edit","arguments":{"path":"a.go"`)
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.InvalidOutput = "reject"
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "tool_calls") {
		t.Fatalf("truncated call exposed: %s", body)
	}
}

func TestGatewayAuth(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Auth.Required = true
		c.Auth.Tokens = []controlplane.AuthToken{{Token: "secret", Tenant: "t1", ID: "t"}}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	resp, _ = post(t, srv, chatBody(true, editTools), map[string]string{"Authorization": "Bearer wrong"})
	if resp.StatusCode != 401 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	resp, _ = post(t, srv, chatBody(true, editTools), map[string]string{"Authorization": "Bearer secret"})
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestGatewayToolAllowlist(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Auth.Required = true
		c.Auth.Tokens = []controlplane.AuthToken{{Token: "secret", Tenant: "t1", Tools: []string{"read"}}}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), map[string]string{"Authorization": "Bearer secret"})
	if resp.StatusCode != 403 || !strings.Contains(string(body), "edit") {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
}

func TestGatewayModelNotFound(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := strings.Replace(chatBody(true, editTools), "qwen2.5-0.5b-instruct", "gpt-4o", 1)
	resp, b := post(t, srv, body, nil)
	if resp.StatusCode != 400 || !strings.Contains(string(b), "model_not_found") {
		t.Fatalf("status %d body=%s", resp.StatusCode, b)
	}
}

func TestGatewayBodyLimit(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Server.MaxBodyBytes = 16 })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 413 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
}

func TestGatewayRateLimit(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Security.RateLimitRPS = 0.001
		c.Security.RateLimitBurst = 1
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, _ := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("first status %d", resp.StatusCode)
	}
	resp, _ = post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != 429 {
		t.Fatalf("second status %d", resp.StatusCode)
	}
}

func TestGatewaySessionSignal(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: validStream(t)}
	store, err := storage.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Sessions.Enabled = true
	})
	g.store = store
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	for i := 0; i < 3; i++ {
		resp, body := post(t, srv, chatBody(true, editTools), map[string]string{"X-Baton-Session-Id": "sess-1"})
		if resp.StatusCode != 200 {
			t.Fatalf("status %d body=%s", resp.StatusCode, body)
		}
		if resp.Header.Get("X-Baton-Session-Id") != "sess-1" {
			t.Fatalf("session header %q", resp.Header.Get("X-Baton-Session-Id"))
		}
	}
	n, err := store.SignalCount(context.Background(), g.scopeSessionModel("anonymous", g.profile.ID, "sess-1"), "repeated_tool_call")
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatal("no repeated-tool-call signal recorded")
	}
}

func TestGatewayCancellation(t *testing.T) {
	started := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	var doneOnce sync.Once
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		once.Do(func() { close(started) })
		<-ctx.Done()
		doneOnce.Do(func() { close(done) })
		return nil, "", ctx.Err()
	}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(chatBody(true, editTools)))
	req.Header.Set("Content-Type", "application/json")
	go func() {
		<-started
		cancel()
	}()
	resp, err := srv.Client().Do(req)
	if err == nil {
		resp.Body.Close()
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("backend context was not canceled")
	}
}

func TestGatewayNonStreaming(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
			Role:      protocol.RoleAssistant,
			Content:   []protocol.ContentBlock{{Type: protocol.ContentText, Text: "done"}},
			ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":1}`)}},
		}, Finish: protocol.FinishToolCalls, Usage: protocol.Usage{PromptTokens: 3, CompletionTokens: 2}}, nil
	}}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	var out protocol.OpenAIChatResponse
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Choices) != 1 || len(out.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("out=%+v", out)
	}
	if out.Choices[0].Message.ToolCalls[0].Function.Arguments != `{"path":"a.go","line":1}` {
		t.Fatalf("args=%s", out.Choices[0].Message.ToolCalls[0].Function.Arguments)
	}
	if out.Choices[0].FinishReason == nil || *out.Choices[0].FinishReason != "tool_calls" {
		t.Fatalf("finish=%v", out.Choices[0].FinishReason)
	}
}

func TestGatewayNonStreamingInvalid(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
			Role:      protocol.RoleAssistant,
			ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go"}`)}},
		}, Finish: protocol.FinishToolCalls}, nil
	}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.InvalidOutput = "reject" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "schema_invalid") {
		t.Fatalf("body=%s", body)
	}
}

var _ = errors.Is

func TestStreamNonStreamEquivalence(t *testing.T) {
	callArgs := `{"path":"a.go","line":7}`
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "hello "})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
			emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: callArgs}})
			return &protocol.Usage{PromptTokens: 1, CompletionTokens: 1}, protocol.FinishToolCalls, nil
		},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
				Role:      protocol.RoleAssistant,
				Content:   []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hello "}},
				ToolCalls: []protocol.ToolCall{{ID: "c1", Name: "edit", Arguments: []byte(callArgs)}},
			}, Finish: protocol.FinishToolCalls}, nil
		},
	}
	g := testGateway(t, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	respS, bodyS := post(t, srv, chatBody(true, editTools), nil)
	if respS.StatusCode != 200 {
		t.Fatalf("stream status %d %s", respS.StatusCode, bodyS)
	}
	sres := collectSSE(t, bytes.NewReader(bodyS))

	respN, bodyN := post(t, srv, chatBody(false, editTools), nil)
	if respN.StatusCode != 200 {
		t.Fatalf("nonstream status %d %s", respN.StatusCode, bodyN)
	}
	var nres protocol.OpenAIChatResponse
	if err := json.Unmarshal(bodyN, &nres); err != nil {
		t.Fatal(err)
	}
	if nres.Choices[0].Message.Content == nil || sres.content != *nres.Choices[0].Message.Content {
		t.Fatalf("text differs: %q vs %v", sres.content, nres.Choices[0].Message.Content)
	}
	if len(sres.args) != 1 || len(nres.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("call counts differ")
	}
	if sres.args[0] != nres.Choices[0].Message.ToolCalls[0].Function.Arguments {
		t.Fatalf("args differ: %q vs %q", sres.args[0], nres.Choices[0].Message.ToolCalls[0].Function.Arguments)
	}
	if sres.names[0] != nres.Choices[0].Message.ToolCalls[0].Function.Name {
		t.Fatalf("names differ")
	}
	if sres.finish != "tool_calls" || nres.Choices[0].FinishReason == nil || *nres.Choices[0].FinishReason != "tool_calls" {
		t.Fatalf("finish differs: %q vs %v", sres.finish, nres.Choices[0].FinishReason)
	}
}

func TestGatewayBufferLimit(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: strings.Repeat("x", 2048)}); err != nil {
				return nil, "", err
			}
			return &protocol.Usage{}, protocol.FinishStop, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Mode = "strict_full"
		c.Reliability.MaxBufferBytes = 1024
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(true, editTools), nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "buffer_limit_exceeded") {
		t.Fatalf("body=%s", body)
	}
}

func TestGatewayToolChoiceInvariants(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}, streamFn: validStream(t)}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Reliability.Mode = "strict_full" })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	body := strings.Replace(chatBody(true, editTools), `"tool_choice":"auto"`, `"tool_choice":"none"`, 1)
	resp, b := post(t, srv, body, nil)
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(b), "tool_calls_forbidden") {
		t.Fatalf("none: status=%d body=%s", resp.StatusCode, b)
	}

	body = strings.Replace(chatBody(true, editTools), `"tool_choice":"auto"`, `"tool_choice":{"type":"function","function":{"name":"read"}}`, 1)
	resp, b = post(t, srv, body, nil)
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(b), "tool_choice_violation") {
		t.Fatalf("named: status=%d body=%s", resp.StatusCode, b)
	}

	mb2 := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			for i := 0; i < 2; i++ {
				emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: i, ID: "c", Name: "edit"}})
				emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: i, ArgumentsDelta: `{"path":"a","line":1}`}})
			}
			return &protocol.Usage{}, protocol.FinishToolCalls, nil
		}}
	g2 := testGateway(t, mb2, func(c *controlplane.Config) { c.Reliability.Mode = "strict_full" })
	srv2 := httptest.NewServer(g2.Routes())
	defer srv2.Close()
	body = strings.Replace(chatBody(true, editTools), `"tool_choice":"auto"`, `"tool_choice":"auto","parallel_tool_calls":false`, 1)
	resp, b = post(t, srv2, body, nil)
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(b), "parallel_tool_calls_disabled") {
		t.Fatalf("parallel: status=%d body=%s", resp.StatusCode, b)
	}
}

func TestGatewayNonStreamRecoveryMetric(t *testing.T) {
	var mu sync.Mutex
	attempt := 0
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{RawCompletion: true},
		rawFn: func(ctx context.Context, prompt string, sampling protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
			mu.Lock()
			attempt++
			n := attempt
			mu.Unlock()
			args := `{"path":"a.go"}`
			if n > 1 {
				args = `{"path":"a.go","line":2}`
			}
			if err := emit(`<tool_call>{"name":"edit","arguments":` + args + `}</tool_call>`); err != nil {
				return nil, "", err
			}
			return &protocol.Usage{}, protocol.FinishToolCalls, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Model.Execution = "raw"
		c.Reliability.Regeneration.Enabled = true
		c.Reliability.Regeneration.MaxAttempts = 1
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	if attempt != 2 {
		t.Fatalf("backend attempts=%d want 2", attempt)
	}
	if g.metrics.Value("baton_recovery_total", telemetry.Labels{"level": "R4", "outcome": "attempt"}) != 1 {
		t.Fatal("missing R4 recovery metric for non-stream path")
	}
}
