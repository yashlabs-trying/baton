// Package gateway implements the agent-facing HTTP surface, the transactional
// stream assembler, the bounded recovery ladder, and session accounting.
package gateway

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

type Gateway struct {
	cfg      *controlplane.Config
	profile  *model.Profile
	renderer model.Renderer
	backend  backend.Backend
	metrics  *telemetry.Metrics
	tracer   *telemetry.Tracer
	store    *storage.Store
	auth     *security.Authenticator
	limiter  *security.Limiter
	gate     *security.Gate
	log      *slog.Logger
	hashKey  []byte
	inflight atomic.Int64
}

type Options struct {
	Config   *controlplane.Config
	Profile  *model.Profile
	Renderer model.Renderer
	Backend  backend.Backend
	Metrics  *telemetry.Metrics
	Tracer   *telemetry.Tracer
	Store    *storage.Store
	Logger   *slog.Logger
	HashKey  []byte
}

func New(opt Options) (*Gateway, error) {
	auth, err := security.NewAuthenticator(opt.Config.Auth.Required, opt.Config.Tokens())
	if err != nil {
		return nil, err
	}
	g := &Gateway{
		cfg: opt.Config, profile: opt.Profile, renderer: opt.Renderer, backend: opt.Backend,
		metrics: opt.Metrics, tracer: opt.Tracer, store: opt.Store, auth: auth,
		limiter: security.NewLimiter(opt.Config.Security.RateLimitRPS, opt.Config.Security.RateLimitBurst),
		gate:    security.NewGate(opt.Config.Security.MaxConcurrent, opt.Config.Security.MaxConcurrentPerTenant),
		log:     opt.Logger, hashKey: opt.HashKey,
	}
	if g.log == nil {
		g.log = slog.Default()
	}
	if g.metrics == nil {
		g.metrics = telemetry.NewMetrics()
	}
	if g.tracer == nil {
		g.tracer = telemetry.NewTracer("baton", "")
	}
	if len(g.hashKey) == 0 {
		g.hashKey = make([]byte, 32)
		_, _ = rand.Read(g.hashKey)
	}
	return g, nil
}

func (g *Gateway) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/chat/completions", g.handleChat)
	mux.HandleFunc("POST /v1/messages", g.handleAnthropic)
	mux.HandleFunc("POST /v1/messages/count_tokens", func(w http.ResponseWriter, r *http.Request) {
		writeAnthropicError(w, http.StatusNotImplemented, protocol.StreamError{Code: "unsupported_capability", Message: "token counting requires an accurate tokenizer; not implemented"})
	})
	mux.HandleFunc("POST /v1/responses", g.handleResponses)
	mux.HandleFunc("GET /v1/models", g.handleModels)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":"ok"}`+"\n")
	})
	mux.HandleFunc("GET /readyz", g.handleReady)
	if g.cfg.Telemetry.Metrics {
		mux.Handle("GET /metrics", g.metrics.Handler())
	}
	return g.withRecovery(mux)
}

func (g *Gateway) handleModels(w http.ResponseWriter, r *http.Request) {
	type m struct {
		ID      string `json:"id"`
		Object  string `json:"object"`
		OwnedBy string `json:"owned_by"`
	}
	out := struct {
		Object string `json:"object"`
		Data   []m    `json:"data"`
	}{Object: "list"}
	out.Data = append(out.Data, m{ID: g.profile.ID, Object: "model", OwnedBy: "baton"})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (g *Gateway) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := g.backend.Health(ctx); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "backend_unhealthy", "error": security.Redact(err.Error())})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status":"ready"}`+"\n")
}

func (g *Gateway) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				g.metrics.Inc("baton_panics_total", nil)
				g.log.Error("panic in gateway handler", "panic", fmt.Sprint(rec), "path", r.URL.Path)
				protocol.WriteOpenAIError(w, http.StatusInternalServerError, protocol.StreamError{
					Code: "internal_error", Message: "gateway internal error",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

var requestIDRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func newRequestID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "req_" + hex.EncodeToString(b[:])
}

func (g *Gateway) requestID(r *http.Request) string {
	if v := r.Header.Get("X-Request-ID"); v != "" && requestIDRe.MatchString(v) {
		return v
	}
	return newRequestID()
}

type chatContext struct {
	ctx      context.Context
	span     *telemetry.Span
	reqID    string
	identity security.Identity
	ir       *protocol.Request
	start    time.Time
	adapter  *protocolAdapter
}

func (cc *chatContext) adapterOr() *protocolAdapter {
	if cc.adapter == nil {
		cc.adapter = openAIAdapter("")
	}
	return cc.adapter
}

func (cc *chatContext) writeErr(w http.ResponseWriter, status int, e protocol.StreamError) {
	cc.adapterOr().writeError(w, status, e)
}

func (g *Gateway) handleChat(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := g.requestID(r)
	w.Header().Set("X-Request-ID", reqID)
	g.inflight.Add(1)
	defer g.inflight.Add(-1)

	ctx := r.Context()
	if tp := r.Header.Get("Traceparent"); tp != "" {
		if tc, ok := telemetry.ParseTraceparent(tp); ok {
			ctx = telemetry.WithTraceContext(ctx, tc)
		}
	}
	ctx, span := g.tracer.Start(ctx, "gateway.chat")
	defer span.Finish(nil)

	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		g.writeError(w, http.StatusUnsupportedMediaType, protocol.StreamError{Code: "unsupported_media_type", Message: "Content-Type must be application/json"})
		return
	}

	identity, err := g.auth.Authenticate(r.Header)
	if err != nil {
		g.metrics.Inc("baton_auth_failures_total", nil)
		g.writeError(w, http.StatusUnauthorized, protocol.StreamError{Code: "invalid_api_key", Message: "invalid or missing bearer token"})
		return
	}
	if !g.limiter.Allow(identity.Tenant) {
		g.metrics.Inc("baton_rate_limited_total", telemetry.Labels{"tenant": identity.Tenant})
		w.Header().Set("Retry-After", "1")
		g.writeError(w, http.StatusTooManyRequests, protocol.StreamError{Code: "rate_limit_exceeded", Message: "request rate limit exceeded"})
		return
	}
	release, err := g.gate.Acquire(ctx, identity.Tenant)
	if err != nil {
		g.metrics.Inc("baton_overload_total", telemetry.Labels{"tenant": identity.Tenant})
		g.writeError(w, http.StatusServiceUnavailable, protocol.StreamError{Code: "overloaded", Message: "too many concurrent requests", Retryable: true})
		return
	}
	defer release()

	limited := http.MaxBytesReader(w, r.Body, g.cfg.Server.MaxBodyBytes)
	body, err := io.ReadAll(limited)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			g.writeError(w, http.StatusRequestEntityTooLarge, protocol.StreamError{Code: "request_too_large", Message: "request body exceeds limit"})
			return
		}
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "could not read request body"})
		return
	}
	if len(body) == 0 {
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "empty request body"})
		return
	}

	wire, err := protocol.DecodeOpenAIChatRequest(body)
	if err != nil {
		g.metrics.Inc("baton_request_decode_errors_total", nil)
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: security.Redact(err.Error())})
		return
	}
	if err := g.resolveModel(wire.Model); err != nil {
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "model_not_found", Message: err.Error()})
		return
	}
	if len(wire.Tools) > g.cfg.Reliability.MaxTools {
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "too_many_tools", Message: "tool count exceeds limit"})
		return
	}
	for _, t := range wire.Tools {
		if int64(len(t.Function.Parameters)) > int64(g.cfg.Security.MaxToolSchemaBytes) {
			g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "tool_schema_too_large", Message: "tool schema exceeds limit", Param: t.Function.Name})
			return
		}
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		var capErr *protocol.CapabilityError
		status := http.StatusBadRequest
		code := "invalid_request"
		if errors.As(err, &capErr) {
			status = http.StatusUnprocessableEntity
			code = "unsupported_capability"
		}
		g.writeError(w, status, protocol.StreamError{Code: code, Message: security.Redact(err.Error())})
		return
	}
	ir.ID = reqID
	names := make([]string, 0, len(ir.Tools))
	for _, t := range ir.Tools {
		names = append(names, t.Name)
	}
	if err := security.CheckToolAllowlist(identity, g.cfg.Security.ToolAllowlist, names); err != nil {
		g.metrics.Inc("baton_tool_allowlist_denied_total", telemetry.Labels{"tenant": identity.Tenant})
		g.writeError(w, http.StatusForbidden, protocol.StreamError{Code: "tool_not_allowed", Message: err.Error()})
		return
	}
	if ir.Sampling.MaxTokens != nil && *ir.Sampling.MaxTokens <= 0 {
		g.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "max_tokens must be positive"})
		return
	}

	sessionID, inferred := g.resolveSession(r, ir, identity)
	if sessionID != "" {
		w.Header().Set("X-Baton-Session-Id", sessionID)
	}
	cc := &chatContext{ctx: ctx, span: span, reqID: reqID, identity: identity, ir: ir, start: start, adapter: openAIAdapter(g.profile.ID)}
	g.metrics.Inc("baton_requests_total", telemetry.Labels{"tenant": identity.Tenant, "model": g.profile.ID, "stream": strconv.FormatBool(ir.Stream), "execution": g.executionMode()})

	if ir.Stream {
		g.handleStreaming(w, cc, sessionID, inferred)
		return
	}
	g.handleNonStreaming(w, cc, sessionID, inferred)
}

func (g *Gateway) resolveModel(requested string) error {
	allowed := map[string]bool{
		g.profile.ID:           true,
		g.profile.BackendModel: true,
		g.cfg.Backend.Model:    true,
		"default":              true,
		"baton":                true,
	}
	for _, alias := range g.cfg.Model.Aliases {
		allowed[alias] = true
	}
	if allowed[requested] {
		return nil
	}
	return fmt.Errorf("model %q is not available; served models: %s", requested, g.profile.ID)
}

func (g *Gateway) executionMode() string {
	if g.cfg.Model.Execution == "" {
		return "auto"
	}
	return g.cfg.Model.Execution
}

var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func (g *Gateway) resolveSession(r *http.Request, ir *protocol.Request, id security.Identity) (string, bool) {
	if !g.cfg.Sessions.Enabled {
		return "", false
	}
	explicit := r.Header.Get("X-Baton-Session-Id")
	if explicit == "" && ir.Metadata != nil {
		explicit = ir.Metadata["session_id"]
	}
	if explicit != "" {
		if !sessionIDRe.MatchString(explicit) {
			return "", false
		}
		return explicit, false
	}
	if !g.cfg.Sessions.InferSessions {
		return "", false
	}
	// Conservative inferred session: tenant + first system/user text. It is
	// labeled inferred and never treated as a verified identity.
	var seed strings.Builder
	seed.WriteString(id.Tenant)
	for _, m := range ir.Messages {
		if m.Role == protocol.RoleSystem || m.Role == protocol.RoleUser {
			seed.WriteString("\x00")
			seed.WriteString(m.Text())
			break
		}
	}
	sum := sha256.Sum256([]byte(seed.String()))
	return "inferred_" + hex.EncodeToString(sum[:12]), true
}

func (g *Gateway) promptHash(ir *protocol.Request) string {
	b, _ := json.Marshal(ir.Messages)
	mac := hmac.New(sha256.New, g.hashKey)
	mac.Write([]byte(ir.Model))
	mac.Write([]byte{0})
	mac.Write(b)
	return hex.EncodeToString(mac.Sum(nil))
}

func (g *Gateway) writeError(w http.ResponseWriter, status int, e protocol.StreamError) {
	g.metrics.Inc("baton_errors_total", telemetry.Labels{"code": e.Code})
	protocol.WriteOpenAIError(w, status, e)
}
