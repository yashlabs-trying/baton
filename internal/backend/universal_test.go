package backend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func testCompat(t *testing.T) *compat.Catalog {
	t.Helper()
	c, err := compat.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newUniversal(t *testing.T, cat *compat.Catalog, provider, upstream, base string, creds compat.Credentials) *UniversalBackend {
	t.Helper()
	p, ok := cat.Registry.Get(provider)
	if !ok {
		t.Fatalf("provider %q not registered", provider)
	}
	creds.BaseURL = base
	b, err := NewUniversalBackend(UniversalOptions{
		Provider: p, Engine: compat.New(cat.Registry, compat.Options{}), Upstream: upstream,
		Creds: creds, Transport: NewTransport(TransportOptions{Timeout: 5 * time.Second}),
		Caps:                  Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true, Cancellation: true},
		IncludeResponseFormat: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestUniversalOpenAIPassthroughAndRewrite(t *testing.T) {
	var got map[string]any
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("upstream body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c1","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"hi","tool_calls":[{"id":"call_1","type":"function","function":{"name":"f","arguments":"{\"x\":1}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":3,"completion_tokens":4,"total_tokens":7}}`)
	}))
	defer srv.Close()

	cat := testCompat(t)
	b := newUniversal(t, cat, "groq", "llama-3.3-70b", srv.URL, compat.Credentials{APIKey: "sk-test"})
	ir := &protocol.Request{
		Model: "groq/llama-3.3-70b", Stream: false,
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hello"}}}},
		RawBody:  []byte(`{"model":"groq/llama-3.3-70b","messages":[{"role":"user","content":"hello"}],"user":"drop-me"}`),
	}
	resp, err := b.Chat(context.Background(), ir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if gotAuth != "Bearer sk-test" {
		t.Errorf("auth = %q", gotAuth)
	}
	if got["model"] != "llama-3.3-70b" {
		t.Errorf("model = %v, want rewrite", got["model"])
	}
	if _, ok := got["user"]; ok {
		t.Errorf("groq rule should drop user, got %v", got["user"])
	}
	if len(resp.Message.ToolCalls) != 1 || string(resp.Message.ToolCalls[0].Arguments) != `{"x":1}` {
		t.Errorf("tool calls = %+v", resp.Message.ToolCalls)
	}
	if resp.Finish != protocol.FinishToolCalls {
		t.Errorf("finish = %v", resp.Finish)
	}
	if resp.Usage.TotalTokens != 7 || resp.Usage.Source != "backend" {
		t.Errorf("usage = %+v", resp.Usage)
	}
}

func TestUniversalCrossProtocolAnthropic(t *testing.T) {
	var path string
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		if r.Header.Get("anthropic-version") == "" {
			t.Errorf("missing anthropic-version")
		}
		if r.Header.Get("x-api-key") != "ak" {
			t.Errorf("x-api-key = %q", r.Header.Get("x-api-key"))
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude","content":[{"type":"text","text":"hello"}],"stop_reason":"end_turn","usage":{"input_tokens":5,"output_tokens":6}}`)
	}))
	defer srv.Close()

	cat := testCompat(t)
	b := newUniversal(t, cat, "anthropic", "claude-x", srv.URL, compat.Credentials{APIKey: "ak"})
	ir := &protocol.Request{
		Model: "claude-x", Stream: false,
		Messages: []protocol.Message{
			{Role: protocol.RoleSystem, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "sys"}}},
			{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}},
		},
		Sampling: protocol.Sampling{MaxTokens: intPtr(64)},
	}
	resp, err := b.Chat(context.Background(), ir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if path != "/v1/messages" {
		t.Errorf("path = %q", path)
	}
	if got["system"] == nil {
		t.Errorf("system prompt not hoisted: %v", got)
	}
	if resp.Message.Text() != "hello" {
		t.Errorf("text = %q", resp.Message.Text())
	}
	if resp.Usage.PromptTokens != 5 || resp.Usage.CompletionTokens != 6 {
		t.Errorf("usage = %+v", resp.Usage)
	}
}

func TestUniversalStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"id\":\"c\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"he\"},\"finish_reason\":null}]}\n\n")
		io.WriteString(w, "data: {\"id\":\"c\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_9\",\"function\":{\"name\":\"f\",\"arguments\":\"{\\\"a\\\":1}\"}}]},\"finish_reason\":null}]}\n\n")
		io.WriteString(w, "data: {\"id\":\"c\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3,\"total_tokens\":5}}\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	cat := testCompat(t)
	b := newUniversal(t, cat, "openai", "gpt-x", srv.URL, compat.Credentials{APIKey: "k"})
	ir := &protocol.Request{Model: "gpt-x", Stream: true, StreamOptions: protocol.StreamOptions{IncludeUsage: true},
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}}}}
	var text strings.Builder
	var toolArgs strings.Builder
	var finish protocol.FinishReason
	usage, finish, err := b.ChatStream(context.Background(), ir, func(ev protocol.StreamEvent) error {
		switch ev.Type {
		case protocol.EventContentDelta:
			text.WriteString(ev.Content)
		case protocol.EventToolCallArgs:
			toolArgs.WriteString(ev.ToolCall.ArgumentsDelta)
		case protocol.EventFinish:
			finish = ev.Finish
		}
		return nil
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if text.String() != "he" || toolArgs.String() != `{"a":1}` {
		t.Errorf("text=%q args=%q", text.String(), toolArgs.String())
	}
	if finish != protocol.FinishToolCalls {
		t.Errorf("finish = %v", finish)
	}
	if usage == nil || usage.TotalTokens != 5 {
		t.Errorf("usage = %+v", usage)
	}
}

func TestUniversalErrorIsTypedAndNotRetriedAfterHeaders(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":{"message":"rate limited","type":"rate_limit"}}`)
	}))
	defer srv.Close()
	cat := testCompat(t)
	b := newUniversal(t, cat, "groq", "m", srv.URL, compat.Credentials{APIKey: "k"})
	ir := &protocol.Request{Model: "m", Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "x"}}}}}
	_, err := b.Chat(context.Background(), ir)
	var be *Error
	if !errors.As(err, &be) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if be.Status != 429 || !be.Retryable || be.RetryAfter != 2*time.Second {
		t.Errorf("typed error = %+v", be)
	}
	if calls != 1 {
		t.Errorf("gateway retried inside backend (%d calls); retries belong to Transport", calls)
	}
}

func TestUniversalNoBaseURLNeverFallsBackToOpenAI(t *testing.T) {
	cat := testCompat(t)
	p, _ := cat.Registry.Get("vllm")
	b, err := NewUniversalBackend(UniversalOptions{Provider: p, Engine: compat.New(cat.Registry, compat.Options{}), Upstream: "m",
		Transport: NewTransport(TransportOptions{})})
	if err != nil {
		t.Fatal(err)
	}
	ir := &protocol.Request{Model: "m", Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "x"}}}}}
	_, err = b.Chat(context.Background(), ir)
	if err == nil || !strings.Contains(err.Error(), "no base url") {
		t.Fatalf("err = %v, want fail-fast base URL error", err)
	}
}

func TestUniversalCapabilityRejection(t *testing.T) {
	cat := testCompat(t)
	b := newUniversal(t, cat, "openai", "deepseek-reasoner", "http://127.0.0.1:1", compat.Credentials{APIKey: "k"})
	ir := &protocol.Request{Model: "deepseek-reasoner",
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "x"}}}},
		Tools:    []protocol.Tool{{Name: "f", Parameters: json.RawMessage(`{"type":"object"}`)}}}
	_, err := b.Chat(context.Background(), ir)
	var ce *protocol.CapabilityError
	if !errors.As(err, &ce) {
		t.Fatalf("err = %v, want CapabilityError", err)
	}
}

func TestUniversalTenantCredentialsAreIsolated(t *testing.T) {
	var seen []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"c","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
	}))
	defer srv.Close()
	cat := testCompat(t)
	p, _ := cat.Registry.Get("openai")
	b, err := NewUniversalBackend(UniversalOptions{
		Provider: p, Engine: compat.New(cat.Registry, compat.Options{}), Upstream: "m", Transport: NewTransport(TransportOptions{}),
		Caps: Capabilities{NativeToolParsing: true},
		CredentialsForTenant: func(tenant string) (compat.Credentials, bool) {
			switch tenant {
			case "alpha":
				return compat.Credentials{APIKey: "alpha-key", BaseURL: srv.URL}, true
			case "beta":
				return compat.Credentials{APIKey: "beta-key", BaseURL: srv.URL}, true
			}
			return compat.Credentials{}, false
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ir := &protocol.Request{Model: "m", Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "x"}}}}}
	_ = ir
	for _, tenant := range []string{"alpha", "beta"} {
		req := *ir
		if _, err := b.Chat(WithTenant(context.Background(), tenant), &req); err != nil {
			t.Fatalf("%s: %v", tenant, err)
		}
	}
	req := *ir
	if _, err := b.Chat(WithTenant(context.Background(), "gamma"), &req); err == nil {
		t.Fatal("unlisted tenant must be rejected")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0] != "Bearer alpha-key" || seen[1] != "Bearer beta-key" {
		t.Fatalf("tenant keys leaked: %+v", seen)
	}
}

// Gemini rejects tool names that start with a digit or contain '/'. Baton
// sends provider-valid names and maps calls back in both response modes.
func TestUniversalGeminiToolNameRoundTrip(t *testing.T) {
	var sawDecl []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Tools []struct {
				FunctionDeclarations []struct {
					Name string `json:"name"`
				} `json:"function_declarations"`
			} `json:"tools"`
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		sawDecl = sawDecl[:0]
		for _, d := range body.Tools[0].FunctionDeclarations {
			sawDecl = append(sawDecl, d.Name)
		}
		if strings.Contains(r.URL.Path, "streamGenerateContent") {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"functionCall\":{\"name\":\"_e.1tool\",\"args\":{\"x\":1}}}]},\"finishReason\":\"STOP\"}]}\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"_e.tool-2frun","args":{"x":1}}}]},"finishReason":"STOP"}]}`)
	}))
	defer srv.Close()
	b := newUniversal(t, testCompat(t), "gemini", "gemini-x", srv.URL, compat.Credentials{APIKey: "k"})
	tools := []protocol.Tool{{Name: "1tool", Parameters: json.RawMessage(`{"type":"object"}`)}, {Name: "tool/run", Parameters: json.RawMessage(`{"type":"object"}`)}}
	ir := &protocol.Request{Model: "gemini-x", Tools: tools,
		Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "go"}}}}}
	resp, err := b.Chat(context.Background(), ir)
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if strings.Join(sawDecl, ",") != "_e.1tool,_e.tool-2frun" {
		t.Fatalf("declared %v", sawDecl)
	}
	if len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].Name != "tool/run" {
		t.Fatalf("non-stream calls %+v", resp.Message.ToolCalls)
	}
	ir.Stream = true
	var names []string
	_, _, err = b.ChatStream(context.Background(), ir, func(ev protocol.StreamEvent) error {
		if ev.Type == protocol.EventToolCallStart {
			names = append(names, ev.ToolCall.Name)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if strings.Join(names, ",") != "1tool" {
		t.Fatalf("stream names %v", names)
	}
}
