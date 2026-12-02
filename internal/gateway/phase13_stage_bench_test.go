package gateway

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Phase 13 request-processing map: each stage that touches the request body
// is timed in isolation on the same agent-shaped payload.

func BenchmarkP13Stage(b *testing.B) {
	for _, sz := range phase13Sizes {
		body := agentPayload(sz.n, false)
		run := func(name string, f func()) {
			b.Run(sz.name+"/"+name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(body)))
				for i := 0; i < b.N; i++ {
					f()
				}
			})
		}
		run("0_read_body", func() {
			rec := httptest.NewRecorder()
			r := http.MaxBytesReader(rec, io.NopCloser(bytes.NewReader(body)), 64<<20)
			if _, err := io.ReadAll(r); err != nil {
				b.Fatal(err)
			}
		})
		run("0b_read_body_p13", func() {
			rec := httptest.NewRecorder()
			r := http.MaxBytesReader(rec, io.NopCloser(bytes.NewReader(body)), 64<<20)
			if _, _, err := readBody(r, int64(len(body)), 64<<20, nil); err != nil {
				b.Fatal(err)
			}
		})
		run("1_strict_scan", func() {
			sc := parser.NewScanner(parser.Limits{MaxDepth: 128, MaxBytes: len(body) + 1})
			if err := sc.Feed(body, func(parser.Event) error { return nil }); err != nil {
				b.Fatal(err)
			}
			if err := sc.Finish(); err != nil {
				b.Fatal(err)
			}
		})
		run("2_typed_decode", func() {
			dec := json.NewDecoder(bytes.NewReader(body))
			dec.DisallowUnknownFields()
			var req protocol.OpenAIChatRequest
			if err := dec.Decode(&req); err != nil {
				b.Fatal(err)
			}
		})
		run("12_decode_request", func() {
			if _, err := protocol.DecodeOpenAIChatRequest(body); err != nil {
				b.Fatal(err)
			}
		})
		wire, err := protocol.DecodeOpenAIChatRequest(body)
		if err != nil {
			b.Fatal(err)
		}
		run("3_to_ir", func() {
			if _, err := wire.ToAgentIR(); err != nil {
				b.Fatal(err)
			}
		})
		ir, _ := wire.ToAgentIR()
		run("4_prompt_hash", func() {
			m, _ := json.Marshal(ir.Messages)
			mac := hmac.New(sha256.New, []byte("k"))
			mac.Write(m)
			_ = mac.Sum(nil)
		})
		run("5_input_bytes", func() { _ = requestInputBytes(ir) })
	}
}

// p13Gateway is an in-process gateway with a raw-forwarding mock backend;
// withStore adds real SQLite session persistence (promptHash + RecordTurn).
func p13Gateway(tb testing.TB, withStore bool, mutate func(*controlplane.Config)) http.Handler {
	_, h := p13GatewayG(tb, withStore, mutate)
	return h
}

func p13GatewayG(tb testing.TB, withStore bool, mutate func(*controlplane.Config)) (*Gateway, http.Handler) {
	cfg := controlplane.Default()
	cfg.Model.ID = "qwen2.5-7b-instruct-awq"
	cfg.Model.Execution = "native"
	cfg.Auth.Required = false
	cfg.Sessions.Enabled = withStore
	cfg.Sessions.SQLitePath = ":memory:"
	cfg.Security.RateLimitRPS = 0
	cfg.Server.MaxBodyBytes = 64 << 20
	if mutate != nil {
		mutate(cfg)
	}
	mb := &mockBackend{name: "vllm", noRecord: true, caps: backend.Capabilities{NativeToolParsing: true, Usage: true}}
	mb.chatFn = func(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
		return &protocol.Response{ID: "x", Model: req.Model, Finish: protocol.FinishStop,
			Usage:   protocol.Usage{PromptTokens: 10, CompletionTokens: 2, Source: "backend"},
			Message: protocol.Message{Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}}, nil
	}
	opt := Options{Config: cfg, Profile: &model.Profile{ID: cfg.Model.ID, Family: "qwen2.5", BackendModel: cfg.Model.ID, ContextLimit: 1 << 20},
		Backend: fwdMock{mb}, Metrics: telemetry.NewMetrics()}
	if withStore {
		st, err := storage.Open(":memory:")
		if err != nil {
			tb.Fatal(err)
		}
		tb.Cleanup(func() { st.Close() })
		opt.Store = st
	}
	g, err := New(opt)
	if err != nil {
		tb.Fatal(err)
	}
	return g, g.Routes()
}

func BenchmarkP13Handler(b *testing.B) {
	for _, store := range []bool{false, true} {
		h := p13Gateway(b, store, nil)
		for _, sz := range phase13Sizes {
			body := agentPayload(sz.n, false)
			name := sz.name + "/nostore"
			if store {
				name = sz.name + "/store"
			}
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(body)))
				for i := 0; i < b.N; i++ {
					req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
					req.Header.Set("X-Baton-Session-Id", "bench")
					rec := httptest.NewRecorder()
					h.ServeHTTP(rec, req)
					if rec.Code != 200 {
						b.Fatalf("status %d: %.300s", rec.Code, rec.Body.String())
					}
				}
			})
		}
	}
}
