package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

// TestAdversarialRequestScenarios sends malformed or unsupported OpenAI
// requests. The gateway must reject them before reaching the backend, with no
// panic and no unvalidated tool execution.
func TestAdversarialRequestScenarios(t *testing.T) {
	mb := &mockBackend{name: "mock", caps: backend.Capabilities{NativeToolParsing: true}}
	g := testGateway(t, mb, func(c *controlplane.Config) {
		c.Reliability.MaxTools = 2
		c.Security.MaxToolSchemaBytes = 1024
	})
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()

	base := `"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}]`
	cases := []string{
		``,
		`{`,
		`[]`,
		`null`,
		`"string"`,
		`{}`,
		`{"model":"",` + base + `}`,
		`{"messages":[{"role":"user","content":"hi"}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":"hi"}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"wizard","content":"hi"}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":5}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":[{"type":"wat","text":"x"}]}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":[{"type":"image_url","image_url":{}}]}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"tool","content":"x"}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"assistant","tool_calls":[{"function":{"name":"f","arguments":"{"}}]}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"assistant","tool_calls":[{"function":{"arguments":"{}"}}]}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"temperature":"hot"}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"max_tokens":-1}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"n":2}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"store":true}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"reasoning_effort":"high"}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"service_tier":"flex"}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"unknown_field":1}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"stream_options":{"include_usage":"yes"}}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tool_choice":"sometimes"}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"","parameters":{}}}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"web","function":{"name":"f"}}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"a"}},{"type":"function","function":{"name":"a"}}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"a"}},{"type":"function","function":{"name":"b"}},{"type":"function","function":{"name":"c"}}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tools":[{"type":"function","function":{"name":"a","parameters":{"type":"object","description":"` + strings.Repeat("x", 2000) + `"}}}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"response_format":{"type":"json_schema"}}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"response_format":{"type":"wat"}}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"tool_choice":{"type":"function","function":{}}}`,
		`{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"stop":{}}`,
		`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"seed":"x"}`,
	}
	// Generate 20 more duplicate-key/trailing-data variants.
	for i := 0; i < 30; i++ {
		cases = append(cases, fmt.Sprintf(
			`{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"hi"}],"temperature":%d,"x%d":1}`,
			i, i))
	}

	for i, body := range cases {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/chat/completions", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		b := make([]byte, 0, 512)
		buf := make([]byte, 512)
		for {
			n, err := resp.Body.Read(buf)
			b = append(b, buf[:n]...)
			if err != nil {
				break
			}
		}
		resp.Body.Close()
		if resp.StatusCode < 400 {
			t.Fatalf("case %d accepted: status=%d body=%s input=%s", i, resp.StatusCode, b, body)
		}
		var env struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		_ = json.Unmarshal(b, &env)
		if env.Error.Code == "" {
			t.Fatalf("case %d: missing typed error: %s", i, b)
		}
	}
	if len(mb.streamReqs)+len(mb.chatReqs) != 0 {
		t.Fatalf("invalid requests reached backend: stream=%d chat=%d", len(mb.streamReqs), len(mb.chatReqs))
	}
	if len(cases) < 60 {
		t.Fatalf("only %d adversarial request cases", len(cases))
	}
}
