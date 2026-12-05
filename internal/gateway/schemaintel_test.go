package gateway

import (
	"bytes"
	"encoding/json"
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
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

const (
	masiModel   = "qwen2.5-7b-instruct-awq"
	masiProfile = "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false"
	masiSHA     = "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f"
)

// fakeVLLM records the exact upstream bytes and answers with a configurable
// tool call. reply maps the received body to (tool calls JSON array items).
type fakeVLLM struct {
	mu     sync.Mutex
	bodies [][]byte
	reply  func(body []byte) []fakeCall
}

type fakeCall struct{ name, args string }

func (f *fakeVLLM) handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.bodies = append(f.bodies, body)
	f.mu.Unlock()
	calls := f.reply(body)
	var req struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(body, &req)
	if !req.Stream {
		tcs := make([]map[string]any, 0, len(calls))
		for i, c := range calls {
			tcs = append(tcs, map[string]any{"id": fmt.Sprintf("call_%d", i), "type": "function",
				"function": map[string]any{"name": c.name, "arguments": c.args}})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "cmpl", "object": "chat.completion", "model": masiModel,
			"choices": []any{map[string]any{"index": 0, "finish_reason": "tool_calls",
				"message": map[string]any{"role": "assistant", "content": nil, "tool_calls": tcs}}},
			"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15},
		})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	fl := w.(http.Flusher)
	send := func(v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
		fl.Flush()
	}
	for i, c := range calls {
		send(map[string]any{"id": "c", "object": "chat.completion.chunk", "model": masiModel, "choices": []any{map[string]any{"index": 0,
			"delta": map[string]any{"tool_calls": []any{map[string]any{"index": i, "id": fmt.Sprintf("call_%d", i), "type": "function",
				"function": map[string]any{"name": c.name, "arguments": ""}}}}}}})
		// Split arguments into two fragments to exercise assembly.
		half := len(c.args) / 2
		for _, frag := range []string{c.args[:half], c.args[half:]} {
			send(map[string]any{"id": "c", "object": "chat.completion.chunk", "model": masiModel, "choices": []any{map[string]any{"index": 0,
				"delta": map[string]any{"tool_calls": []any{map[string]any{"index": i, "function": map[string]any{"arguments": frag}}}}}}})
		}
	}
	send(map[string]any{"id": "c", "object": "chat.completion.chunk", "model": masiModel, "choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "tool_calls"}}})
	fmt.Fprint(w, "data: [DONE]\n\n")
	fl.Flush()
}

func masiGateway(t *testing.T, enabled bool, reply func([]byte) []fakeCall, mutate func(*controlplane.Config)) (*fakeVLLM, *httptest.Server, *Gateway) {
	t.Helper()
	fv := &fakeVLLM{reply: reply}
	up := httptest.NewServer(http.HandlerFunc(fv.handler))
	t.Cleanup(up.Close)
	cfg := controlplane.Default()
	cfg.Model.ID = masiModel
	cfg.Model.Execution = "native"
	cfg.Reliability.Mode = "strict"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = false
	cfg.Telemetry.Metrics = true
	if enabled {
		cfg.SchemaIntelligence = controlplane.SchemaIntelligenceConfig{
			Mode: "experimental", Profile: masiProfile,
			Runtime: controlplane.SchemaIntelligenceRuntime{Backend: "vllm", BackendVersion: "0.10.2", ToolParser: "hermes"},
		}
	}
	// MASI tests exercise rejection by the original contract.
	cfg.Reliability.InvalidOutput = "reject"
	if mutate != nil {
		mutate(cfg)
	}
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: "vllm", BaseURL: up.URL, Timeout: 10 * time.Second, Model: masiModel,
		Caps: backend.Capabilities{NativeToolParsing: true, Usage: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	prof := &model.Profile{ID: masiModel, Family: "qwen2.5", BackendModel: masiModel, ContextLimit: 32768, ChatTemplateSHA: masiSHA}
	rend, _ := model.NewRenderer(prof)
	g, err := New(Options{Config: cfg, Profile: prof, Renderer: rend, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(g.Routes())
	t.Cleanup(srv.Close)
	return fv, srv, g
}

const masiWriteTools = `[{"type":"function","function":{"name":"write_file","description":"Create or overwrite a UTF-8 text file.","parameters":{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}}}]`

func masiBody(stream bool, tools, extra string) string {
	return `{"model":"` + masiModel + `","messages":[{"role":"user","content":"Create a.py"}],"temperature":0,"seed":123,"stream":` +
		fmt.Sprint(stream) + `,"tool_choice":"auto","tools":` + tools + extra + `}`
}

func masiPost(t *testing.T, srv *httptest.Server, body string) (*http.Response, []byte) {
	t.Helper()
	resp, err := http.Post(srv.URL+"/v1/chat/completions", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func firstToolArgs(t *testing.T, b []byte) (string, string) {
	t.Helper()
	var r struct {
		Choices []struct {
			Message struct {
				ToolCalls []struct {
					Function struct{ Name, Arguments string } `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Choices) == 0 || len(r.Choices[0].Message.ToolCalls) == 0 {
		t.Fatalf("no tool call in %s", b)
	}
	tc := r.Choices[0].Message.ToolCalls[0]
	return tc.Function.Name, tc.Function.Arguments
}

func validWrite([]byte) []fakeCall {
	return []fakeCall{{"write_file", `{"path":"a.py","content":"def f():\n    return 1"}`}}
}

func TestMASIOffForwardsClientBytesUnchanged(t *testing.T) {
	fv, srv, _ := masiGateway(t, false, validWrite, nil)
	body := masiBody(false, masiWriteTools, "")
	resp, _ := masiPost(t, srv, body)
	if resp.StatusCode != 200 || resp.Header.Get("X-Baton-Schema-Profile") != "" {
		t.Fatalf("status %d headers %v", resp.StatusCode, resp.Header)
	}
	if string(fv.bodies[0]) != body {
		t.Fatalf("disabled path changed upstream bytes:\n%s", fv.bodies[0])
	}
}

func TestMASIAppliedUpstreamBytesAndOriginalEnforcement(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint("stream=", stream), func(t *testing.T) {
			fv, srv, g := masiGateway(t, true, validWrite, nil)
			body := masiBody(stream, masiWriteTools, "")
			resp, out := masiPost(t, srv, body)
			if resp.StatusCode != 200 {
				t.Fatalf("status %d: %s", resp.StatusCode, out)
			}
			want := strings.Replace(body, `,"additionalProperties":false`, "", 1)
			if string(fv.bodies[0]) != want {
				t.Fatalf("upstream bytes:\n got %s\nwant %s", fv.bodies[0], want)
			}
			if resp.Header.Get("X-Baton-Schema-Outcome") != "applied" || resp.Header.Get("X-Baton-Schema-Profile") != masiProfile {
				t.Fatalf("headers: %v", resp.Header)
			}
			var args string
			if stream {
				res := collectSSE(t, bytes.NewReader(out))
				args = res.args[0]
			} else {
				_, args = firstToolArgs(t, out)
			}
			if args != `{"path":"a.py","content":"def f():\n    return 1"}` {
				t.Fatalf("delivered args changed: %q", args)
			}
			if v := g.metrics.Value("baton_schema_intelligence_total", telemetry.Labels{"profile": masiProfile, "outcome": "applied", "reason": ""}); v != 1 {
				t.Fatalf("applied metric = %v", v)
			}
		})
	}
}

// The model-facing schema no longer forbids extra properties, but the
// original contract does: Baton must reject and never deliver the call.
func TestMASIExtraPropertyRejectedByOriginalContract(t *testing.T) {
	extra := func([]byte) []fakeCall {
		return []fakeCall{{"write_file", `{"path":"a.py","content":"x","mode":"w"}`}}
	}
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint("stream=", stream), func(t *testing.T) {
			_, srv, _ := masiGateway(t, true, extra, nil)
			resp, out := masiPost(t, srv, masiBody(stream, masiWriteTools, ""))
			if stream {
				res := collectSSE(t, bytes.NewReader(out))
				if len(res.args) != 0 || len(res.names) != 0 {
					t.Fatalf("invalid call was delivered on stream: %+v", res)
				}
				if res.errCode == "" && resp.StatusCode == 200 {
					t.Fatalf("no error surfaced: %s", out)
				}
				return
			}
			if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(out), "schema_invalid") || strings.Contains(string(out), `"tool_calls"`) {
				t.Fatalf("status %d body %s", resp.StatusCode, out)
			}
			if resp.Header.Get("X-Baton-Schema-Outcome") != "applied" {
				t.Fatal("error response lost MASI diagnostics")
			}
		})
	}
}

func TestMASIParallelBatchOneInvalidDeliversNothing(t *testing.T) {
	two := func([]byte) []fakeCall {
		return []fakeCall{
			{"write_file", `{"path":"a.py","content":"ok"}`},
			{"write_file", `{"path":"b.py","content":"ok","extra":1}`},
		}
	}
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint("stream=", stream), func(t *testing.T) {
			_, srv, _ := masiGateway(t, true, two, nil)
			resp, out := masiPost(t, srv, masiBody(stream, masiWriteTools, ""))
			if stream {
				res := collectSSE(t, bytes.NewReader(out))
				if len(res.args) != 0 {
					t.Fatalf("partial batch delivered: %+v", res.args)
				}
				return
			}
			if resp.StatusCode != http.StatusUnprocessableEntity || strings.Contains(string(out), `"tool_calls"`) {
				t.Fatalf("status %d body %s", resp.StatusCode, out)
			}
		})
	}
}

// Model output is never rewritten: a literal backslash-n stays literal.
func TestMASIDoesNotRewriteModelEscapes(t *testing.T) {
	lit := func([]byte) []fakeCall {
		return []fakeCall{{"write_file", `{"path":"C:\\Users\\a.py","content":"def f():\\n    return re.compile(\"\\\\d+\")"}`}}
	}
	_, srv, _ := masiGateway(t, true, lit, nil)
	_, out := masiPost(t, srv, masiBody(false, masiWriteTools, ""))
	_, args := firstToolArgs(t, out)
	if args != `{"path":"C:\\Users\\a.py","content":"def f():\\n    return re.compile(\"\\\\d+\")"}` {
		t.Fatalf("args rewritten: %s", args)
	}
}

func TestMASIAbstainsAndForwardsOriginal(t *testing.T) {
	cases := map[string]string{
		"tool_choice required": strings.Replace(masiBody(false, masiWriteTools, ""), `"tool_choice":"auto"`, `"tool_choice":"required"`, 1),
		"response_format":      masiBody(false, masiWriteTools, `,"response_format":{"type":"json_object"}`),
		"strict":               masiBody(false, strings.Replace(masiWriteTools, `"name":"write_file",`, `"name":"write_file","strict":true,`, 1), ""),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			fv, srv, _ := masiGateway(t, true, validWrite, nil)
			resp, out := masiPost(t, srv, body)
			if resp.StatusCode != 200 {
				t.Fatalf("%d %s", resp.StatusCode, out)
			}
			if string(fv.bodies[0]) != body {
				t.Fatalf("abstention changed upstream bytes")
			}
			if resp.Header.Get("X-Baton-Schema-Outcome") != "abstained" || resp.Header.Get("X-Baton-Schema-Abstain") == "" {
				t.Fatalf("headers %v", resp.Header)
			}
		})
	}
}

// Identical tool names with different constraints, concurrently, must each be
// validated against their own request's contract.
func TestMASIConcurrentRequestsIsolated(t *testing.T) {
	// Every request gets back {"n": 5}. Request i allows n <= i.
	reply := func([]byte) []fakeCall { return []fakeCall{{"t", `{"n":5}`}} }
	_, srv, _ := masiGateway(t, true, reply, func(c *controlplane.Config) {
		c.Security.MaxConcurrent, c.Security.MaxConcurrentPerTenant = 256, 256
	})
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			max := i % 10
			tools := fmt.Sprintf(`[{"type":"function","function":{"name":"t","parameters":{"type":"object","properties":{"n":{"type":"integer","maximum":%d}},"additionalProperties":false}}}]`, max)
			resp, err := http.Post(srv.URL+"/v1/chat/completions", "application/json", strings.NewReader(masiBody(i%2 == 0, tools, "")))
			if err != nil {
				errs <- err.Error()
				return
			}
			out, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			delivered := strings.Contains(string(out), `\"n\":5`)
			if max >= 5 && !delivered {
				errs <- fmt.Sprintf("req %d (max %d) wrongly rejected: %s", i, max, out)
			}
			if max < 5 && delivered {
				errs <- fmt.Sprintf("req %d (max %d) wrongly delivered", i, max)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

func TestMASIConfigRejectsUnverifiedSetups(t *testing.T) {
	ok := func() *controlplane.Config {
		c := controlplane.Default()
		c.Model.ID = masiModel
		c.Model.Execution = "native"
		c.Backend.BaseURL = "http://127.0.0.1:8000"
		c.SchemaIntelligence = controlplane.SchemaIntelligenceConfig{Mode: "experimental", Profile: masiProfile,
			Runtime: controlplane.SchemaIntelligenceRuntime{Backend: "vllm", BackendVersion: "0.10.2", ToolParser: "hermes"}}
		return c
	}
	if err := ok().Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	bad := map[string]func(*controlplane.Config){
		"auto mode":       func(c *controlplane.Config) { c.SchemaIntelligence.Mode = schemaintel.ModeAuto },
		"unknown mode":    func(c *controlplane.Config) { c.SchemaIntelligence.Mode = "on" },
		"unknown profile": func(c *controlplane.Config) { c.SchemaIntelligence.Profile = "qwen-everything" },
		"other vllm":      func(c *controlplane.Config) { c.SchemaIntelligence.Runtime.BackendVersion = "0.11.0" },
		"undeclared":      func(c *controlplane.Config) { c.SchemaIntelligence.Runtime = controlplane.SchemaIntelligenceRuntime{} },
		"other parser":    func(c *controlplane.Config) { c.SchemaIntelligence.Runtime.ToolParser = "qwen3_xml" },
		"other model":     func(c *controlplane.Config) { c.Model.ID = "qwen2.5-coder-7b-instruct-awq" },
		"raw path":        func(c *controlplane.Config) { c.Model.Execution = "auto" },
		"regeneration": func(c *controlplane.Config) {
			c.Reliability.Regeneration.Enabled = true
			c.Reliability.Regeneration.MaxAttempts = 1
		},
		"double-esc repair": func(c *controlplane.Config) {
			c.Reliability.ToolArgumentRepair = controlplane.ToolArgumentRepairConfig{Enabled: true, Tools: []string{"w"}, Fields: []string{"c"}}
		},
	}
	for name, m := range bad {
		c := ok()
		m(c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// Template mismatch is caught at gateway construction.
	c := ok()
	prof := &model.Profile{ID: masiModel, Family: "qwen2.5", ChatTemplateSHA: "deadbeef"}
	if _, err := New(Options{Config: c, Profile: prof, Backend: &mockBackend{name: "m"}}); err == nil {
		t.Error("template digest mismatch accepted")
	}
}
