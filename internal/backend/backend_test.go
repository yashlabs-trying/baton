package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func testRequest() *protocol.Request {
	return &protocol.Request{
		Model:      "qwen2.5-0.5b-instruct",
		Messages:   []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}}},
		Tools:      []protocol.Tool{{Name: "edit", Parameters: json.RawMessage(`{"type":"object"}`)}},
		ToolChoice: &protocol.ToolChoice{Mode: protocol.ToolChoiceAuto},
		Sampling:   protocol.Sampling{MaxTokens: intPtr(16)},
	}
}

func intPtr(v int) *int { return &v }

func TestChatStreamParsesSSE(t *testing.T) {
	lines := []string{
		`{"id":"r1","choices":[{"index":0,"delta":{"role":"assistant"}}]}`,
		`{"id":"r1","choices":[{"index":0,"delta":{"content":"hel"}}]}`,
		`{"id":"r1","choices":[{"index":0,"delta":{"content":"lo","tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"edit","arguments":"{\"path\":"}}]}}]}`,
		`{"id":"r1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"a\"}"}}]}}]}`,
		`{"id":"r1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`,
		`{"id":"r1","choices":[],"usage":{"prompt_tokens":7,"completion_tokens":3,"total_tokens":10,"prompt_tokens_details":{"cached_tokens":5}}}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("auth header %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, l := range lines {
			fmt.Fprintf(w, "data: %s\n\n", l)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	b, err := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: srv.URL, APIKey: "k", Timeout: 5 * time.Second,
		Caps: Capabilities{NativeToolParsing: true, Usage: true}, Model: "qwen2.5-0.5b-instruct"})
	if err != nil {
		t.Fatal(err)
	}
	var content, args string
	var events []protocol.StreamEvent
	usage, finish, err := b.ChatStream(context.Background(), testRequest(), func(ev protocol.StreamEvent) error {
		events = append(events, ev)
		if ev.Type == protocol.EventContentDelta {
			content += ev.Content
		}
		if ev.Type == protocol.EventToolCallArgs {
			args += ev.ToolCall.ArgumentsDelta
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if content != "hello" || args != `{"path":"a"}` {
		t.Fatalf("content=%q args=%q", content, args)
	}
	if finish != protocol.FinishToolCalls {
		t.Fatalf("finish=%s", finish)
	}
	if usage == nil || usage.CachedTokens != 5 || !usage.CacheObserved {
		t.Fatalf("usage=%+v", usage)
	}
	if len(events) < 5 {
		t.Fatalf("events=%d", len(events))
	}
}

func TestBackendHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(503)
		io.WriteString(w, `{"error":{"message":"overloaded","type":"server_error","code":"overloaded"}}`)
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: srv.URL, Timeout: time.Second, Model: "m"})
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	be, ok := err.(*Error)
	if !ok || be.Status != 503 || be.Code != "overloaded" || !be.Retryable {
		t.Fatalf("%+v", err)
	}
}

func TestBackendStreamErrorPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "data: {\"error\":{\"message\":\"bad tool\",\"code\":\"parser_error\"}}\n\n")
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: srv.URL, Timeout: time.Second, Model: "m"})
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "bad tool") {
		t.Fatalf("%v", err)
	}
}

func TestBackendCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: srv.URL, Timeout: time.Minute, Model: "m"})
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_, _, err := b.ChatStream(ctx, testRequest(), func(protocol.StreamEvent) error { return nil })
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}

func TestRawCompletionStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["prompt"] != "P" || body["model"] != "m" {
			t.Errorf("body=%+v", body)
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"text\":\"ab\"}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"text\":\"cd\",\"finish_reason\":\"length\"}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "llama", BaseURL: srv.URL, Timeout: time.Second, Model: "m",
		Caps: Capabilities{RawCompletion: true}})
	var out string
	usage, finish, err := b.RawCompletionStream(context.Background(), "P", protocol.Sampling{MaxTokens: intPtr(4)}, func(s string) error {
		out += s
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if out != "abcd" || finish != protocol.FinishLength {
		t.Fatalf("out=%q finish=%s", out, finish)
	}
	_ = usage
}

func TestRawBodyFastPath(t *testing.T) {
	req := &protocol.Request{Model: "m", Stream: true, Messages: []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hi"}}}}, RawBody: []byte(`{"model":"m","stream":true,"messages":[{"role":"user","content":"hi"}]}`)}
	b, err := NewOpenAIBackend(OpenAIOptions{Name: "m", BaseURL: "http://127.0.0.1:1", Model: "m", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	got, err := b.buildChatBody(req, true)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(req.RawBody) {
		t.Fatalf("fast path not used: %s", got)
	}
	b2, _ := NewOpenAIBackend(OpenAIOptions{Name: "m", BaseURL: "http://127.0.0.1:1", Model: "m", ModelOverride: "other", Timeout: time.Second})
	got, _ = b2.buildChatBody(req, true)
	if string(got) == string(req.RawBody) {
		t.Fatal("fast path used despite model override")
	}
}
