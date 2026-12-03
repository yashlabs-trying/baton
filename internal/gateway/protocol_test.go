package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func postPath(t *testing.T, srv *httptest.Server, path, body string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, strings.NewReader(body))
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

func toolMock(t *testing.T) *mockBackend {
	return &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
		streamFn: func(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
			if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: "Let me edit."}); err != nil {
				return nil, "", err
			}
			if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: 0, ID: "toolu_1", Name: "edit"}}); err != nil {
				return nil, "", err
			}
			if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: 0, ArgumentsDelta: `{"path":"a.go","line":1}`}}); err != nil {
				return nil, "", err
			}
			if err := emit(protocol.StreamEvent{Type: protocol.EventFinish, Finish: protocol.FinishToolCalls}); err != nil {
				return nil, "", err
			}
			return &protocol.Usage{PromptTokens: 11, CompletionTokens: 7}, protocol.FinishToolCalls, nil
		},
		chatFn: func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
			return &protocol.Response{ID: req.ID, Model: req.Model, Message: protocol.Message{
				Role:      protocol.RoleAssistant,
				Content:   []protocol.ContentBlock{{Type: protocol.ContentText, Text: "Let me edit."}},
				ToolCalls: []protocol.ToolCall{{ID: "toolu_1", Name: "edit", Arguments: []byte(`{"path":"a.go","line":1}`)}},
			}, Finish: protocol.FinishToolCalls, Usage: protocol.Usage{PromptTokens: 11, CompletionTokens: 7}}, nil
		}}
}

func anthropicBody(stream bool) string {
	return `{"model":"qwen2.5-0.5b-instruct","max_tokens":300,"stream":` + map[bool]string{true: "true", false: "false"}[stream] + `,
"system":[{"type":"text","text":"You are a coding agent."}],
"messages":[{"role":"user","content":[{"type":"text","text":"edit a.go"}]}],
"tools":[{"name":"edit","description":"Edit","input_schema":{"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"}},"required":["path","line"]}}]}`
}

func TestAnthropicNonStream(t *testing.T) {
	g := testGateway(t, toolMock(t), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := postPath(t, srv, "/v1/messages", anthropicBody(false), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	var out struct {
		Type    string `json:"type"`
		Role    string `json:"role"`
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
		Usage      struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Type != "message" || out.Role != "assistant" || out.StopReason != "tool_use" {
		t.Fatalf("out=%+v", out)
	}
	if len(out.Content) != 2 || out.Content[0].Type != "text" || out.Content[1].Type != "tool_use" {
		t.Fatalf("content=%+v", out.Content)
	}
	if out.Content[1].ID != "toolu_1" || out.Content[1].Name != "edit" || string(out.Content[1].Input) != `{"path":"a.go","line":1}` {
		t.Fatalf("tool=%+v", out.Content[1])
	}
	if out.Usage.InputTokens != 11 || out.Usage.OutputTokens != 7 {
		t.Fatalf("usage=%+v", out.Usage)
	}
}

func TestAnthropicStream(t *testing.T) {
	g := testGateway(t, toolMock(t), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := postPath(t, srv, "/v1/messages", anthropicBody(true), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	events := map[string]int{}
	var text, args string
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			events[strings.TrimPrefix(line, "event: ")]++
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var v map[string]any
		_ = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &v)
		if d, ok := v["delta"].(map[string]any); ok {
			if s, ok := d["text"].(string); ok {
				text += s
			}
			if s, ok := d["partial_json"].(string); ok {
				args += s
			}
		}
	}
	for _, typ := range []string{"message_start", "content_block_start", "content_block_delta", "content_block_stop", "message_delta", "message_stop"} {
		if events[typ] == 0 {
			t.Fatalf("missing %s; events=%v body=%s", typ, events, body)
		}
	}
	if text != "Let me edit." || args != `{"path":"a.go","line":1}` {
		t.Fatalf("text=%q args=%q", text, args)
	}
}

func responsesBody(stream bool) string {
	return `{"model":"qwen2.5-0.5b-instruct","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"edit a.go"}]}],"stream":` + map[bool]string{true: "true", false: "false"}[stream] + `,
"tools":[{"type":"function","name":"edit","description":"Edit","parameters":{"type":"object","properties":{"path":{"type":"string"},"line":{"type":"integer"}},"required":["path","line"]}}]}`
}

func TestResponsesNonStream(t *testing.T) {
	g := testGateway(t, toolMock(t), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := postPath(t, srv, "/v1/responses", responsesBody(false), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	var out protocol.ResponsesResponse
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Object != "response" || len(out.Output) != 2 || out.Output[1].Type != "function_call" {
		t.Fatalf("out=%+v", out)
	}
	if out.Output[1].Name != "edit" || out.Output[1].Arguments != `{"path":"a.go","line":1}` {
		t.Fatalf("call=%+v", out.Output[1])
	}
	if out.Usage == nil || out.Usage.InputTokens != 11 {
		t.Fatalf("usage=%+v", out.Usage)
	}
}

func TestResponsesStream(t *testing.T) {
	g := testGateway(t, toolMock(t), nil)
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	resp, body := postPath(t, srv, "/v1/responses", responsesBody(true), nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d body=%s", resp.StatusCode, body)
	}
	events := map[string]int{}
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			events[strings.TrimPrefix(line, "event: ")]++
		}
	}
	for _, typ := range []string{"response.created", "response.output_item.added", "response.output_text.delta", "response.function_call_arguments.delta", "response.output_item.done", "response.completed"} {
		if events[typ] == 0 {
			t.Fatalf("missing %s; events=%v body=%s", typ, events, body)
		}
	}
}

func TestProtocolUnsupportedCapabilities(t *testing.T) {
	g := testGateway(t, toolMock(t), func(c *controlplane.Config) {})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := `{"model":"qwen2.5-0.5b-instruct","max_tokens":10,"messages":[{"role":"user","content":"x"}],"thinking":{"type":"enabled","budget_tokens":100}}`
	resp, _ := postPath(t, srv, "/v1/messages", body, nil)
	if resp.StatusCode < 400 {
		t.Fatalf("anthropic thinking accepted: %d", resp.StatusCode)
	}
	body = `{"model":"qwen2.5-0.5b-instruct","input":"hi","previous_response_id":"resp_1"}`
	resp, _ = postPath(t, srv, "/v1/responses", body, nil)
	if resp.StatusCode < 400 {
		t.Fatalf("responses previous id accepted: %d", resp.StatusCode)
	}
}
