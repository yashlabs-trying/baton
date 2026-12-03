package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------- inputs

func agentBody(model string, approxBytes int, stream bool) []byte {
	msgs := []map[string]any{{"role": "system", "content": "You are a coding agent."}}
	filler := strings.Repeat("lorem ipsum dolor sit amet ", 40) // ~1 KiB per turn
	i := 0
	for size := 0; size < approxBytes; size += len(filler) + 64 {
		if i%2 == 0 {
			msgs = append(msgs, map[string]any{"role": "user", "content": filler})
		} else {
			msgs = append(msgs, map[string]any{"role": "assistant", "content": filler})
		}
		i++
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": "What's the weather in Paris?"})
	b := map[string]any{"model": model, "messages": msgs, "temperature": 0.2, "max_tokens": 256,
		"tools": []any{map[string]any{"type": "function", "function": map[string]any{"name": "get_weather",
			"description": "Get weather", "parameters": map[string]any{"type": "object",
				"properties": map[string]any{"city": map[string]any{"type": "string"}}, "required": []string{"city"}}}}},
		"tool_choice": "auto", "user": "u-123"}
	if stream {
		b["stream"] = true
	}
	out, _ := json.Marshal(b)
	return out
}

var benchSizes = []int{1 << 10, 100 << 10, 1 << 20, 4 << 20, 8 << 20}

func sizeName(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%dMiB", n>>20)
	default:
		return fmt.Sprintf("%dKiB", n>>10)
	}
}

func mustReg(b testing.TB) (*Registry, *Compat) {
	r, err := Compile(GeneratedProviders)
	if err != nil {
		b.Fatal(err)
	}
	return r, New(r, Options{Now: func() time.Time { return time.Unix(1764567118, 0) }, TrustedIngress: true})
}

var credsB = &Credentials{APIKey: "sk-test", BaseURL: "http://127.0.0.1:1", Region: "us-east-1",
	AccessKeyID: "AKID", SecretAccessKey: "secret", APIVersion: "2024-10-21"}

// ---------------------------------------------------------------- baseline

// BenchmarkBaseline_TransparentHeaders models what a transparent proxy already
// does per request: set auth + content-type headers and forward the body slice.
func BenchmarkBaseline_TransparentHeaders(b *testing.B) {
	for _, sz := range benchSizes {
		body := agentBody("gpt-4o-mini", sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				h := make(http.Header, 6)
				h.Set("Content-Type", "application/json")
				h.Set("Authorization", "Bearer "+credsB.APIKey)
				_ = body
			}
		})
	}
}

// ---------------------------------------------------------------- fast path

func BenchmarkPrepare_OpenAI_Passthrough(b *testing.B) {
	r, c := mustReg(b)
	p, _ := r.Get("openai")
	for _, sz := range benchSizes {
		body := agentBody("gpt-4o-mini", sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				o, err := c.Prepare(p, "gpt-4o-mini", body, credsB)
				if err != nil || !o.Passthrough || &o.Body[0] != &body[0] {
					b.Fatal("expected zero-copy passthrough", err)
				}
				o.Release()
			}
		})
	}
}

// Groq: model rewrite + developer quirk gate + drop "user" (a splice, no decode).
func BenchmarkPrepare_Groq_Splice(b *testing.B) {
	r, c := mustReg(b)
	p, _ := r.Get("groq")
	for _, sz := range benchSizes {
		body := agentBody("groq/llama-3.3-70b-versatile", sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				o, err := c.Prepare(p, "llama-3.3-70b-versatile", body, credsB)
				if err != nil {
					b.Fatal(err)
				}
				o.Release()
			}
		})
	}
}

// ---------------------------------------------------------------- cross-protocol

func benchTranslate(b *testing.B, provider, model string) {
	r, c := mustReg(b)
	p, ok := r.Get(provider)
	if !ok {
		b.Skip("provider not generated")
	}
	for _, sz := range benchSizes[:3] {
		body := agentBody(provider+"/"+model, sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				o, err := c.Prepare(p, model, body, credsB)
				if err != nil {
					b.Fatal(err)
				}
				o.Release()
			}
		})
	}
}

func BenchmarkPrepare_Translate_Anthropic(b *testing.B) {
	benchTranslate(b, "anthropic", "claude-sonnet-4-20250514")
}
func BenchmarkPrepare_Translate_Gemini(b *testing.B) { benchTranslate(b, "gemini", "gemini-2.0-flash") }
func BenchmarkPrepare_Translate_BedrockSigV4(b *testing.B) {
	benchTranslate(b, "bedrock", "anthropic.claude-3-5-sonnet-20240620-v1:0")
}

// ---------------------------------------------------------------- responses / streams

var antJSON = []byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude","content":[{"type":"text","text":"Checking."},{"type":"tool_use","id":"toolu_1","name":"get_weather","input":{"city":"Paris"}}],"stop_reason":"tool_use","usage":{"input_tokens":42,"output_tokens":11}}`)

func BenchmarkDecode_Anthropic(b *testing.B) {
	r, c := mustReg(b)
	p, _ := r.Get("anthropic")
	o, _ := c.Prepare(p, "claude", agentBody("anthropic/claude", 1<<10, false), credsB)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, _, err := o.TranslateResponse(antJSON); err != nil {
			b.Fatal(err)
		}
	}
}

func anthropicStreamBytes(nTextDeltas int) []byte {
	var buf bytes.Buffer
	w := func(ev string, d string) { fmt.Fprintf(&buf, "event: %s\ndata: %s\n\n", ev, d) }
	w("message_start", `{"type":"message_start","message":{"id":"msg_1","model":"claude","usage":{"input_tokens":42,"output_tokens":1}}}`)
	w("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
	for i := 0; i < nTextDeltas; i++ {
		w("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"token "}}`)
	}
	w("content_block_stop", `{"type":"content_block_stop","index":0}`)
	w("message_delta", `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":500}}`)
	w("message_stop", `{"type":"message_stop"}`)
	return buf.Bytes()
}

func openAIStreamBytes(nDeltas int) []byte {
	var buf bytes.Buffer
	for i := 0; i < nDeltas; i++ {
		buf.WriteString(`data: {"id":"c1","object":"chat.completion.chunk","created":1,"model":"m","choices":[{"index":0,"delta":{"content":"token "},"finish_reason":null}]}` + "\n\n")
	}
	buf.WriteString(`data: {"id":"c1","object":"chat.completion.chunk","created":1,"model":"m","choices":[],"usage":{"prompt_tokens":42,"completion_tokens":500,"total_tokens":542}}` + "\n\ndata: [DONE]\n\n")
	return buf.Bytes()
}

func BenchmarkStream_OpenAI_Passthrough(b *testing.B) {
	in := openAIStreamBytes(500)
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := PassthroughStream(bytes.NewReader(in), io.Discard, nil); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*500), "ns/event")
}

func BenchmarkStream_Anthropic_Translate(b *testing.B) {
	r, _ := mustReg(b)
	p, _ := r.Get("anthropic")
	in := anthropicStreamBytes(500)
	b.SetBytes(int64(len(in)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		dec := p.engine.NewStreamDecoder(p, "claude")
		if _, err := TranslateStream(dec, bytes.NewReader(in), io.Discard, nil, true); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*500), "ns/event")
}

// ---------------------------------------------------------------- lookup cost

func BenchmarkResolve(b *testing.B) {
	for _, n := range []int{1, 78, 1000} {
		specs := make([]ProviderSpec, 0, n)
		for i := 0; i < n-1; i++ {
			specs = append(specs, ProviderSpec{Name: fmt.Sprintf("prov%04d", i), Protocol: ProtoOpenAIChat,
				BaseURL: "https://x.invalid/v1", Auth: AuthSpec{Kind: AuthBearer}})
		}
		specs = append(specs, ProviderSpec{Name: "groq", Protocol: ProtoOpenAIChat, BaseURL: "https://api.groq.com/openai/v1", Auth: AuthSpec{Kind: AuthBearer}})
		r, err := Compile(specs)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("providers=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, _, err := r.Resolve("groq/llama-3.3-70b-versatile"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// ---------------------------------------------------------------- concurrency

func BenchmarkParallel_Prepare(b *testing.B) {
	r, c := mustReg(b)
	cases := []struct{ name, prov, model string }{
		{"openai_passthrough", "openai", "gpt-4o-mini"},
		{"groq_splice", "groq", "llama-3.3-70b-versatile"},
		{"anthropic_translate", "anthropic", "claude"},
	}
	for _, cs := range cases {
		p, _ := r.Get(cs.prov)
		body := agentBody(cs.prov+"/"+cs.model, 16<<10, false)
		b.Run(cs.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					o, err := c.Prepare(p, cs.model, body, credsB)
					if err != nil {
						b.Fatal(err)
					}
					o.Release()
				}
			})
		})
	}
}

// ---------------------------------------------------------------- end to end over loopback HTTP

func BenchmarkE2E(b *testing.B) {
	openaiResp := []byte(`{"id":"c1","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":1,"total_tokens":6}}`)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/v1/messages") {
			_, _ = w.Write(antJSON)
			return
		}
		_, _ = w.Write(openaiResp)
	}))
	defer up.Close()
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 64}}
	r, c := mustReg(b)
	body := agentBody("gpt-4o-mini", 16<<10, false)
	send := func(url string, h http.Header, payload []byte) []byte {
		req, _ := http.NewRequest("POST", url, bytes.NewReader(payload))
		req.Header = h
		resp, err := client.Do(req)
		if err != nil {
			b.Fatal(err)
		}
		out, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return out
	}
	b.Run("baseline_transparent", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			h := http.Header{"Content-Type": {"application/json"}, "Authorization": {"Bearer k"}}
			_ = send(up.URL+"/chat/completions", h, body)
		}
	})
	cr := *credsB
	cr.BaseURL = up.URL
	b.Run("compat_openai_fastpath", func(b *testing.B) {
		p, _ := r.Get("openai")
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			o, err := c.Prepare(p, "gpt-4o-mini", body, &cr)
			if err != nil {
				b.Fatal(err)
			}
			out := send(o.URL, o.Header, o.Body)
			_, _, _ = o.TranslateResponse(out)
			o.Release()
		}
	})
	b.Run("compat_anthropic_translate", func(b *testing.B) {
		p, _ := r.Get("anthropic")
		ab := agentBody("anthropic/claude", 16<<10, false)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			o, err := c.Prepare(p, "claude", ab, &cr)
			if err != nil {
				b.Fatal(err)
			}
			out := send(o.URL, o.Header, o.Body)
			if _, _, err := o.TranslateResponse(out); err != nil {
				b.Fatal(err)
			}
			o.Release()
		}
	})
}

// TestRegistryMemory reports the resident cost of compiling every generated provider.
func TestRegistryMemory(t *testing.T) {
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	r, err := Compile(GeneratedProviders)
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	runtime.ReadMemStats(&z)
	t.Logf("compiled %d providers; heap delta %d bytes (%.1f bytes/provider)", r.Len(), int64(z.HeapAlloc)-int64(a.HeapAlloc),
		float64(int64(z.HeapAlloc)-int64(a.HeapAlloc))/float64(r.Len()))
	runtime.KeepAlive(r)
}

// BenchmarkPrepare_UntrustedValidation measures the security default: a
// caller that has not already validated the body pays one json.Valid pass.
func BenchmarkPrepare_UntrustedValidation(b *testing.B) {
	r, _ := Compile(GeneratedProviders)
	c := New(r, Options{})
	p, _ := r.Get("openai")
	for _, sz := range benchSizes {
		body := agentBody("gpt-4o-mini", sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				o, err := c.Prepare(p, "gpt-4o-mini", body, credsB)
				if err != nil {
					b.Fatal(err)
				}
				o.Release()
			}
		})
	}
}

// BenchmarkFullDecodeReencode is the LiteLLM-style comparator: decode the
// entire body into a struct and marshal it again. It exists only to bound the
// cost the compat fast path avoids.
func BenchmarkFullDecodeReencode(b *testing.B) {
	for _, sz := range benchSizes {
		body := agentBody("groq/llama-3.3-70b-versatile", sz, false)
		b.Run(sizeName(sz), func(b *testing.B) {
			b.SetBytes(int64(len(body)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				var req ChatRequest
				if err := json.Unmarshal(body, &req); err != nil {
					b.Fatal(err)
				}
				req.Model = "llama-3.3-70b-versatile"
				if _, err := json.Marshal(&req); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
