package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// invalidCallsBackend answers every request with the given tool calls, in
// both non-streaming and streaming form, optionally preceded by text.
func invalidCallsBackend(text string, calls ...protocol.ToolCall) *mockBackend {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		msg := protocol.Message{Role: protocol.RoleAssistant, ToolCalls: append([]protocol.ToolCall(nil), calls...)}
		if text != "" {
			msg.Content = []protocol.ContentBlock{{Type: protocol.ContentText, Text: text}}
		}
		return &protocol.Response{ID: req.ID, Model: req.Model, Message: msg, Finish: protocol.FinishToolCalls,
			Usage: protocol.Usage{PromptTokens: 3, CompletionTokens: 2, Source: "backend"}}, nil
	}
	mb.streamFn = func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		if text != "" {
			if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: text}); err != nil {
				return nil, "", err
			}
		}
		for i, c := range calls {
			if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: i, ID: c.ID, Name: c.Name}}); err != nil {
				return nil, "", err
			}
			if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: i, ArgumentsDelta: string(c.Arguments)}}); err != nil {
				return nil, "", err
			}
		}
		return &protocol.Usage{PromptTokens: 3, CompletionTokens: 2}, protocol.FinishToolCalls, nil
	}
	return mb
}

func nonStreamCalls(t *testing.T, body []byte) []protocol.OpenAIToolCall {
	t.Helper()
	var out protocol.OpenAIChatResponse
	if err := json.Unmarshal(body, &out); err != nil || len(out.Choices) != 1 {
		t.Fatalf("bad response %s: %v", body, err)
	}
	return out.Choices[0].Message.ToolCalls
}

var recordedInvalid = []struct {
	name string
	call protocol.ToolCall
	code string
}{
	// Shapes of the 18 events recorded in final qualification (Phase B and E).
	{"undeclared_tool", protocol.ToolCall{ID: "c1", Name: "import_module", Arguments: []byte(`{"name":"os"}`)}, "unknown_tool"},
	{"undeclared_with_space", protocol.ToolCall{ID: "c1", Name: "restaurant_find Nearby", Arguments: []byte(`{"x":1}`)}, "unknown_tool"},
	{"integer_given_float", protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":9.8}`)}, "schema_invalid"},
	{"unparseable_arguments", protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path": "a.go", "line": }`)}, "unexpected_token"},
}

// Default policy (deliver): the model's call reaches the client byte for byte,
// with 200 and diagnostic headers, never a 502.
func TestInvalidOutputDeliverDefaultNonStream(t *testing.T) {
	for _, tc := range recordedInvalid {
		t.Run(tc.name, func(t *testing.T) {
			g := testGateway(t, invalidCallsBackend("", tc.call), nil)
			if p := g.invalidOutputPolicy(); p != "deliver" {
				t.Fatalf("default policy %q", p)
			}
			srv := httptest.NewServer(g.Routes())
			defer srv.Close()
			resp, body := post(t, srv, chatBody(false, editTools), nil)
			if resp.StatusCode != 200 {
				t.Fatalf("status %d %s", resp.StatusCode, body)
			}
			calls := nonStreamCalls(t, body)
			if len(calls) != 1 || calls[0].Function.Name != tc.call.Name || calls[0].Function.Arguments != string(tc.call.Arguments) {
				t.Fatalf("call not delivered unchanged: %+v", calls)
			}
			h := resp.Header
			if h.Get("X-Baton-Invalid-Output") != "delivered" || h.Get("X-Baton-Error-Code") != tc.code ||
				h.Get("X-Baton-Tool-Call-Executed") != "false" || h.Get("X-Baton-Invalid-Calls") != "1" {
				t.Fatalf("headers %v", h)
			}
		})
	}
}

func TestInvalidOutputDeliverDefaultStream(t *testing.T) {
	for _, text := range []string{"", "let me look first"} {
		for _, tc := range recordedInvalid {
			t.Run(tc.name+"/text="+yesNo(text != ""), func(t *testing.T) {
				g := testGateway(t, invalidCallsBackend(text, tc.call), nil)
				srv := httptest.NewServer(g.Routes())
				defer srv.Close()
				resp, body := post(t, srv, chatBody(true, editTools), nil)
				if resp.StatusCode != 200 {
					t.Fatalf("status %d %s", resp.StatusCode, body)
				}
				res := collectSSE(t, bytes.NewReader(body))
				if !res.done || res.errCode != "" || res.finish != "tool_calls" {
					t.Fatalf("stream not completed cleanly: %+v", res)
				}
				if res.names[0] != tc.call.Name || res.args[0] != string(tc.call.Arguments) || res.content != text {
					t.Fatalf("stream content changed: %+v", res)
				}
				if text == "" && resp.Header.Get("X-Baton-Invalid-Output") != "delivered" {
					t.Fatalf("headers %v", resp.Header)
				}
			})
		}
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// A batch with one valid and one invalid call keeps both: the valid call is
// not lost, the invalid one is returned as produced.
func TestInvalidOutputDeliverKeepsValidCalls(t *testing.T) {
	valid := protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":3}`)}
	bad := protocol.ToolCall{ID: "c2", Name: "edit", Arguments: []byte(`{"path":"b.go","line":"x"}`)}
	for _, stream := range []bool{false, true} {
		g := testGateway(t, invalidCallsBackend("", valid, bad), nil)
		srv := httptest.NewServer(g.Routes())
		resp, body := post(t, srv, chatBody(stream, editTools), nil)
		srv.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("stream=%v status %d %s", stream, resp.StatusCode, body)
		}
		var names, args []string
		if stream {
			res := collectSSE(t, bytes.NewReader(body))
			names, args = []string{res.names[0], res.names[1]}, []string{res.args[0], res.args[1]}
		} else {
			for _, c := range nonStreamCalls(t, body) {
				names, args = append(names, c.Function.Name), append(args, c.Function.Arguments)
			}
		}
		if len(args) != 2 || args[0] != string(valid.Arguments) || args[1] != string(bad.Arguments) {
			t.Fatalf("stream=%v calls %v %v", stream, names, args)
		}
	}
}

// Valid output is untouched by the policy and carries no invalid-output header.
func TestInvalidOutputValidCallsUnaffected(t *testing.T) {
	valid := protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":3}`)}
	g := testGateway(t, invalidCallsBackend("", valid), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Invalid-Output") != "" {
		t.Fatalf("%d %v %s", resp.StatusCode, resp.Header, body)
	}
}

// Delivering a model-generated call never authorizes it: a credential whose
// tool allowlist does not include the name gets no call.
func TestInvalidOutputDeliverRespectsCredentialAllowlist(t *testing.T) {
	call := protocol.ToolCall{ID: "c1", Name: "shell", Arguments: []byte(`{"cmd":"rm -rf /"}`)}
	g := testGateway(t, invalidCallsBackend("", call), func(c *controlplane.Config) {
		c.Auth.Required = true
		c.Auth.Tokens = []controlplane.AuthToken{{Token: "tok-edit-only", ID: "k1", Tenant: "t1", Tools: []string{"edit"}}}
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	for _, stream := range []bool{false, true} {
		resp, body := post(t, srv, chatBody(stream, editTools), map[string]string{"Authorization": "Bearer tok-edit-only"})
		if resp.StatusCode != 422 || strings.Contains(string(body), `"tool_calls"`) || strings.Contains(string(body), "rm -rf") {
			t.Fatalf("stream=%v: disallowed call delivered: %d %s", stream, resp.StatusCode, body)
		}
		if resp.Header.Get("X-Baton-Invalid-Output") != "rejected" {
			t.Fatalf("headers %v", resp.Header)
		}
	}
}

// Contract violations the client asked Baton to enforce are never delivered.
func TestInvalidOutputDeliverDoesNotOverrideClientContract(t *testing.T) {
	call := protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":3}`)}
	g := testGateway(t, invalidCallsBackend("", call, call), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := strings.Replace(chatBody(false, editTools), `"tool_choice":"auto"`, `"tool_choice":"none"`, 1)
	resp, out := post(t, srv, body, nil)
	if resp.StatusCode != 422 || !strings.Contains(string(out), "tool_calls_forbidden") {
		t.Fatalf("none: %d %s", resp.StatusCode, out)
	}
	body = strings.Replace(chatBody(false, editTools), `"tool_choice":"auto"`, `"tool_choice":"auto","parallel_tool_calls":false`, 1)
	resp, out = post(t, srv, body, nil)
	if resp.StatusCode != 422 || !strings.Contains(string(out), "parallel_tool_calls_disabled") {
		t.Fatalf("parallel: %d %s", resp.StatusCode, out)
	}
}

func TestInvalidOutputRejectIs422(t *testing.T) {
	for _, tc := range recordedInvalid {
		for _, stream := range []bool{false, true} {
			g := testGateway(t, invalidCallsBackend("", tc.call), func(c *controlplane.Config) { c.Reliability.InvalidOutput = "reject" })
			srv := httptest.NewServer(g.Routes())
			resp, body := post(t, srv, chatBody(stream, editTools), nil)
			srv.Close()
			if resp.StatusCode != 422 || !strings.Contains(string(body), `"code":"`+tc.code+`"`) || strings.Contains(string(body), `"tool_calls"`) {
				t.Fatalf("%s stream=%v: %d %s", tc.name, stream, resp.StatusCode, body)
			}
			if resp.Header.Get("X-Baton-Invalid-Output") != "rejected" || resp.Header.Get("X-Baton-Error-Code") != tc.code {
				t.Fatalf("headers %v", resp.Header)
			}
		}
	}
}

// regenerate keeps the bounded regeneration ladder, then rejects with 422.
func TestInvalidOutputRegenerateBoundedThen422(t *testing.T) {
	call := protocol.ToolCall{ID: "c1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":"x"}`)}
	mb := invalidCallsBackend("", call)
	var mu sync.Mutex
	n := 0
	inner := mb.chatFn
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		mu.Lock()
		n++
		mu.Unlock()
		return inner(ctx, req)
	}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 1}
	})
	if p := g.invalidOutputPolicy(); p != "regenerate" {
		t.Fatalf("policy %q", p)
	}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, editTools), nil)
	if resp.StatusCode != 422 {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	if n != 2 {
		t.Fatalf("backend calls %d, want 2 (1 + 1 regeneration)", n)
	}
}

func TestInvalidOutputConfigValidation(t *testing.T) {
	for _, tc := range []struct {
		set   func(*controlplane.Config)
		valid bool
	}{
		{func(c *controlplane.Config) { c.Reliability.InvalidOutput = "deliver" }, true},
		{func(c *controlplane.Config) { c.Reliability.InvalidOutput = "reject" }, true},
		{func(c *controlplane.Config) { c.Reliability.InvalidOutput = "bogus" }, false},
		{func(c *controlplane.Config) { c.Reliability.InvalidOutput = "regenerate" }, false},
		{func(c *controlplane.Config) {
			c.Reliability.InvalidOutput = "deliver"
			c.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 1}
		}, false},
		{func(c *controlplane.Config) {
			c.Reliability.InvalidOutput = "regenerate"
			c.Reliability.Regeneration = controlplane.RegenerationConfig{Enabled: true, MaxAttempts: 1}
		}, true},
	} {
		c := controlplane.Default()
		c.Model.ID = "m"
		c.Backend.BaseURL = "http://127.0.0.1:8000"
		tc.set(c)
		if err := c.Validate(); (err == nil) != tc.valid {
			t.Fatalf("%+v: err=%v", c.Reliability.InvalidOutput, err)
		}
	}
}

// R-3: backend deadlines are 504 with dispatch metadata, not 502.
func TestBackendDeadlineIs504(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) { c.Server.RequestTimeout = 30 * time.Millisecond })
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := post(t, srv, chatBody(false, ""), nil)
	if resp.StatusCode != http.StatusGatewayTimeout || !strings.Contains(string(body), `"code":"timeout"`) {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
}

// R-7: a tenant at its own concurrency limit gets 429 + Retry-After; the
// gateway-wide limit stays 503.
func TestTenantLimit429GlobalOverload503(t *testing.T) {
	release := make(chan struct{})
	var inflight atomic.Int32
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			inflight.Add(1)
			<-release
			return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishStop,
				Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
		}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Auth.Required = true
		c.Auth.Tokens = []controlplane.AuthToken{{Token: "tok-a", ID: "a", Tenant: "a"}, {Token: "tok-b", ID: "b", Tenant: "b"}}
		c.Security.MaxConcurrent, c.Security.MaxConcurrentPerTenant = 2, 1
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	var wg sync.WaitGroup
	hold := func(tok string) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			post(t, srv, chatBody(false, ""), map[string]string{"Authorization": "Bearer " + tok})
		}()
	}
	hold("tok-a")
	waitInflight(t, &inflight, 1)
	resp, body := post(t, srv, chatBody(false, ""), map[string]string{"Authorization": "Bearer tok-a"})
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" || !strings.Contains(string(body), "concurrency_limit_exceeded") {
		t.Fatalf("tenant limit: %d %v %s", resp.StatusCode, resp.Header, body)
	}
	hold("tok-b")
	waitInflight(t, &inflight, 2)
	resp, body = post(t, srv, chatBody(false, ""), map[string]string{"Authorization": "Bearer tok-b"})
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(string(body), "overloaded") {
		t.Fatalf("global overload: %d %s", resp.StatusCode, body)
	}
	close(release)
	wg.Wait()
}

func waitInflight(t *testing.T, c *atomic.Int32, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if int(c.Load()) >= n {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("backend never reached %d in-flight requests", n)
}

// Whatever tool call the model emits, model-output validation never produces
// a 5xx, and a delivered invalid call is byte-identical to what the model sent.
func FuzzInvalidOutputNeverBadGateway(f *testing.F) {
	for _, tc := range recordedInvalid {
		f.Add(tc.call.Name, string(tc.call.Arguments), false)
	}
	f.Add("edit", `{"path":"a.go","line":3}`, true)
	f.Add("", `{}`, false)
	f.Add("edit", "", true)
	var cur struct {
		sync.Mutex
		call protocol.ToolCall
	}
	mb := &mockBackend{name: "mock", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true}}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		cur.Lock()
		c := cur.call
		cur.Unlock()
		return &protocol.Response{ID: req.ID, Model: req.Model, Finish: protocol.FinishToolCalls,
			Message: protocol.Message{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{c}}}, nil
	}
	mb.streamFn = func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
		cur.Lock()
		c := cur.call
		cur.Unlock()
		if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: c.ID, Name: c.Name}}); err != nil {
			return nil, "", err
		}
		if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: string(c.Arguments)}}); err != nil {
			return nil, "", err
		}
		return &protocol.Usage{}, protocol.FinishToolCalls, nil
	}
	g := testGateway(f, mb, nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	f.Fuzz(func(t *testing.T, name, args string, stream bool) {
		if len(name) > 256 || len(args) > 4096 {
			return
		}
		cur.Lock()
		cur.call = protocol.ToolCall{ID: "c1", Name: name, Arguments: []byte(args)}
		cur.Unlock()
		resp, body := post(t, srv, chatBody(stream, editTools), nil)
		if resp.StatusCode >= 500 {
			t.Fatalf("model output produced %d: %s", resp.StatusCode, body)
		}
		if resp.StatusCode == 200 && resp.Header.Get("X-Baton-Invalid-Output") == "delivered" && !stream {
			calls := nonStreamCalls(t, body)
			// JSON cannot carry invalid UTF-8; compare with what any JSON
			// encoder (including the backend's) would have produced.
			if len(calls) != 1 || calls[0].Function.Name != jsonString(name) || calls[0].Function.Arguments != jsonString(args) {
				t.Fatalf("delivered call changed: %+v", calls)
			}
		}
	})
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	var out string
	_ = json.Unmarshal(b, &out)
	return out
}
