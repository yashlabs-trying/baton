package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

func TestUniversalRouteUsesGatewayLifecycle(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if body["model"] != "upstream-model" {
			t.Errorf("upstream model = %v", body["model"])
		}
		stream, _ := body["stream"].(bool)
		if !stream {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":"c","object":"chat.completion","created":1,"model":"upstream-model","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":4,"completion_tokens":5,"total_tokens":9}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		send := func(s string) { io.WriteString(w, "data: "+s+"\n\n"); fl.Flush() }
		send(`{"id":"c","object":"chat.completion.chunk","created":1,"model":"upstream-model","choices":[{"index":0,"delta":{"role":"assistant"}}]}`)
		send(`{"id":"c","object":"chat.completion.chunk","created":1,"model":"upstream-model","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Paris\"}"}}]}}]}`)
		send(`{"id":"c","object":"chat.completion.chunk","created":1,"model":"upstream-model","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":4,"completion_tokens":5,"total_tokens":9}}`)
		io.WriteString(w, "data: [DONE]\n\n")
		fl.Flush()
	}))
	defer upstream.Close()

	cat, err := compat.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, _ := cat.Registry.Get("openai")
	ub, err := backend.NewUniversalBackend(backend.UniversalOptions{
		Name: "prov", Provider: p, Engine: compat.New(cat.Registry, compat.Options{TrustedIngress: true}),
		Upstream:  "upstream-model",
		Creds:     compat.Credentials{APIKey: "k", BaseURL: upstream.URL},
		Transport: backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second}),
		Caps:      backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true, Cancellation: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := backend.NewRegistry(nil, map[string]backend.Backend{"prov/model": ub})
	if err != nil {
		t.Fatal(err)
	}
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-0.5b-instruct"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Security.RateLimitBurst = 0
	gw, err := New(Options{Config: cfg, Profile: benchProfile(), Backend: nil, Backends: reg, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(gw.Routes())
	defer srv.Close()

	reqBody := `{"model":"prov/model","messages":[{"role":"user","content":"weather?"}],"tools":[{"type":"function","function":{"name":"get_weather","parameters":{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}}}]}`
	resp, err := http.Post(srv.URL+"/v1/chat/completions", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Choices []struct {
			Message struct {
				ToolCalls []struct {
					Function struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode response: %v (%s)", err, raw)
	}
	if len(out.Choices) != 1 || len(out.Choices[0].Message.ToolCalls) != 1 || out.Choices[0].FinishReason != "tool_calls" {
		t.Fatalf("validated tool call not committed: %s", raw)
	}

	streamReq := strings.Replace(reqBody, `"model":"prov/model"`, `"model":"prov/model","stream":true`, 1)
	resp2, err := http.Post(srv.URL+"/v1/chat/completions", "application/json", strings.NewReader(streamReq))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	sraw, _ := io.ReadAll(resp2.Body)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("stream status=%d body=%s", resp2.StatusCode, sraw)
	}
	s := string(sraw)
	if !strings.Contains(s, `"tool_calls"`) || !strings.Contains(s, "[DONE]") {
		t.Fatalf("stream did not commit a tool call: %s", s)
	}
}
