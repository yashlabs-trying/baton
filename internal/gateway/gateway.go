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

	"github.com/yashlabs-opensource/baton/internal/affinity"
	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
	"github.com/yashlabs-opensource/baton/internal/toolselect"
)

type Gateway struct {
	cfg            *controlplane.Config
	profile        *model.Profile
	renderer       model.Renderer
	backend        backend.Backend
	backends       *backend.Registry
	metrics        *telemetry.Metrics
	tracer         *telemetry.Tracer
	store          *storage.Store
	auth           *security.Authenticator
	limiter        *security.Limiter
	gate           *security.Gate
	bodyBudget     *bodyBudget
	memAdmit       *memAdmission
	schemaCache    *reliability.SchemaCache
	clock          func() time.Time // nil = time.Now (tests may inject)
	log            *slog.Logger
	hashKey        []byte
	allowedUnknown map[string]bool
	budgets        *reliability.BudgetTracker
	draining       atomic.Bool
	inflight       atomic.Int64
	adapters       adapterSet
	// masi is the enabled model-aware schema profile; nil when off.
	masi *schemaintel.Profile
	// sessionHeaders are extra client session-identity headers, in order.
	sessionHeaders []string
	// sessions is the bounded per-session execution state; nil when neither
	// context observation nor a replica pool is configured.
	sessions *affinity.Table
	// seq orders admission and completion updates for the session table.
	seq atomic.Uint64
	// toolIndex caches immutable per-(tenant, catalog) BM25 indexes; nil when
	// tool_catalog is off, so the transparent path does no catalog work.
	toolIndex *toolselect.Cache
}

// adapterSet holds stateless protocol adapters. Reusing them avoids per-request
// closure allocations on the hot path.
type adapterSet struct {
	openai    *protocolAdapter
	anthropic *protocolAdapter
	responses *protocolAdapter
}

type Options struct {
	Config   *controlplane.Config
	Profile  *model.Profile
	Renderer model.Renderer
	Backend  backend.Backend
	Backends *backend.Registry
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
		cfg: opt.Config, profile: opt.Profile, renderer: opt.Renderer,
		metrics: opt.Metrics, tracer: opt.Tracer, store: opt.Store, auth: auth,
		limiter:    security.NewLimiter(opt.Config.Security.RateLimitRPS, opt.Config.Security.RateLimitBurst),
		gate:       security.NewGate(opt.Config.Security.MaxConcurrent, opt.Config.Security.MaxConcurrentPerTenant),
		bodyBudget: newBodyBudget(opt.Config.Server.MaxInflightBodyBytes),
		memAdmit: newMemAdmission(opt.Config.Server.MemoryAdmission.BudgetBytes, opt.Config.Server.MemoryAdmission.CostFactor,
			opt.Config.Server.MemoryAdmission.MaxWait, opt.Config.Server.MemoryAdmission.MaxWaiters,
			memBypassDefault(opt.Config.Server.MemoryAdmission.MaxBypass), opt.Config.Server.MemoryAdmission.MaxTenantWaiters),
		schemaCache: reliability.NewSchemaCache(opt.Config.Reliability.SchemaCacheEntries, opt.Config.Reliability.SchemaCacheBytes),
		log:         opt.Logger, hashKey: opt.HashKey,
	}
	if opt.Backends != nil {
		g.backends = opt.Backends
	} else {
		reg, err := backend.NewRegistry(opt.Backend, nil)
		if err != nil {
			return nil, err
		}
		g.backends = reg
	}
	if len(opt.Config.Security.AllowedUnknownRequestFields) > 0 {
		g.allowedUnknown = make(map[string]bool, len(opt.Config.Security.AllowedUnknownRequestFields))
		for _, f := range opt.Config.Security.AllowedUnknownRequestFields {
			g.allowedUnknown[f] = true
		}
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
	if b := opt.Config.Reliability.Budgets; b.Enabled {
		g.budgets = reliability.NewBudgetTracker(reliability.BudgetPolicy{
			MaxTurns: b.MaxTurns, MaxDuration: b.MaxDuration, MaxTotalTokens: b.MaxTotalTokens,
			MaxRepeatedCalls: b.MaxRepeatedCalls, MaxTracked: b.MaxTrackedSessions, IdleTTL: b.IdleTTL,
		})
	}
	g.sessionHeaders = opt.Config.Sessions.SessionHeaders()
	_, pooled := g.backends.Default().(*backend.Pool)
	if opt.Config.Context.Mode == "observe" || pooled {
		n := opt.Config.Context.TrackSessions
		if n <= 0 {
			n = 4096
		}
		g.sessions = affinity.NewTable(n, opt.Config.Context.SessionIdleTTL)
	}
	if opt.Config.ToolCatalog.Mode == "experimental" {
		g.toolIndex = toolselect.NewCache(256, 64<<20)
	}
	if g.masi, err = loadSchemaProfile(opt.Config, opt.Profile); err != nil {
		return nil, err
	}
	if g.profile != nil {
		g.adapters = adapterSet{
			openai:    openAIAdapter(g.profile.ID),
			anthropic: anthropicAdapter(g.profile.ID),
			responses: responsesAdapter(g.profile.ID),
		}
	}
	return g, nil
}

// SetDraining switches readiness to false while in-flight requests finish. It
// does not reject new requests; the HTTP server stops accepting after Shutdown.
func (g *Gateway) SetDraining(v bool) { g.draining.Store(v) }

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
	if g.backends != nil {
		for _, id := range g.backends.Routes() {
			out.Data = append(out.Data, m{ID: id, Object: "model", OwnedBy: "baton"})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (g *Gateway) handleReady(w http.ResponseWriter, r *http.Request) {
	if g.draining.Load() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "draining"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	for name, err := range g.backends.Health(ctx) {
		if err == nil {
			continue
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "backend_unhealthy", "backend": name, "error": security.Redact(err.Error())})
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
	backend  backend.Backend
	start    time.Time
	attempts int
	adapter  *protocolAdapter
	// toolSet is the compiled original contract when schema intelligence
	// already built it; handlers reuse it instead of compiling twice.
	toolSet *reliability.ToolSet
	// exec holds Phase 11 shape, session-key and placement state.
	exec execInfo
	// physical counts upstream HTTP dispatches (transport retries, gateway
	// attempts and replicas included).
	physical *backend.AttemptCounter
	// log receives one content-free record for every 5xx this request
	// returns, so gateway-returned failures are attributable after the fact.
	log *slog.Logger
	// upstreamErr is the backend failure behind the response, when there is one.
	upstreamErr error
}

// setPhysicalAttempts reports physical dispatches while headers are open.
func (cc *chatContext) setPhysicalAttempts(w http.ResponseWriter) {
	if n := cc.physical.Load(); n > 0 {
		w.Header().Set("X-Baton-Physical-Attempts", strconv.Itoa(n))
	}
	// A failover may have moved the request after admission; report the
	// replica that served the final attempt.
	if cc.exec.routed && cc.exec.route.Name != "" {
		w.Header().Set("X-Baton-Replica", cc.exec.route.Name)
		w.Header().Set("X-Baton-Route", cc.exec.route.Reason)
	}
}

func (cc *chatContext) adapterOr() *protocolAdapter {
	if cc.adapter == nil {
		cc.adapter = openAIAdapter("")
	}
	return cc.adapter
}

func (cc *chatContext) writeErr(w http.ResponseWriter, status int, e protocol.StreamError) {
	cc.setPhysicalAttempts(w)
	cc.logFailure(status, e)
	cc.adapterOr().writeError(w, status, e)
}

// logFailure records a gateway-returned 5xx: request id, status, error code,
// physical attempts, elapsed time and, for upstream failures, the transport
// class (eof, reset, timeout, refused), dispatch certainty, keep-alive race
// flag and upstream HTTP status. It never records prompt content, argument
// values, upstream addresses or credentials.
func (cc *chatContext) logFailure(status int, e protocol.StreamError) {
	if cc.log == nil || status < 500 {
		return
	}
	attrs := []any{
		"request_id", cc.reqID, "status", status, "code", safeCode(e.Code), "retryable", e.Retryable,
		"physical_attempts", cc.physical.Load(), "gateway_attempts", cc.attempts,
		"elapsed_ms", float64(time.Since(cc.start).Microseconds()) / 1000,
	}
	if cc.backend != nil {
		attrs = append(attrs, "backend", cc.backend.Name())
	}
	var be *backend.Error
	if errors.As(cc.upstreamErr, &be) {
		attrs = append(attrs, "upstream_status", be.Status, "dispatch", be.Dispatch, "stale_conn", be.Stale,
			"transport_class", backend.ErrorClass(be.Cause))
	} else if cc.upstreamErr != nil {
		attrs = append(attrs, "transport_class", backend.ErrorClass(cc.upstreamErr))
	}
	cc.log.Error("request_failed", attrs...)
}

// safeCode bounds an error code for logging. Codes can originate upstream
// (an OpenAI-style error.code), so anything outside a short identifier
// alphabet is replaced rather than logged.
func safeCode(code string) string {
	if len(code) == 0 || len(code) > 64 {
		if code == "" {
			return ""
		}
		return "upstream_code_redacted"
	}
	for i := 0; i < len(code); i++ {
		c := code[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return "upstream_code_redacted"
		}
	}
	return code
}

// gatewayTransportRetry reports whether the gateway's attempt loop may retry
// a transport-level failure. When the transport has its own pre-header retry
// budget it has already spent it on this failure; retrying again here would
// multiply physical requests (budget x attempts). Exactly one layer retries.
func (g *Gateway) gatewayTransportRetry() bool { return g.cfg.Backend.MaxRetries == 0 }

func (g *Gateway) handleChat(w http.ResponseWriter, r *http.Request) {
	a := g.adapters.openai
	ad, ok := g.admit(w, r, a)
	if !ok {
		return
	}
	defer ad.close()

	wire, err := protocol.DecodeOpenAIChatRequestAllow(ad.body, g.allowedUnknown)
	if err != nil {
		g.metrics.Inc("baton_request_decode_errors_total", nil)
		a.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: security.Redact(err.Error())})
		return
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		g.metrics.Inc("baton_request_decode_errors_total", nil)
		var capErr *protocol.CapabilityError
		status := http.StatusBadRequest
		code := "invalid_request"
		if errors.As(err, &capErr) {
			status = http.StatusUnprocessableEntity
			code = "unsupported_capability"
		}
		a.writeError(w, status, protocol.StreamError{Code: code, Message: security.Redact(err.Error())})
		return
	}
	ir.ID = ad.reqID
	ir.RawBody = ad.body
	cc, sessionID, inferred, ok := g.prepare(w, r, ad, ir, a)
	if !ok {
		return
	}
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
	if g.backends != nil && g.backends.HasRoute(requested) {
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
	// Agent-native identifiers (operator-configured). They are scoped to the
	// authenticated tenant by the caller exactly like the Baton header.
	for _, h := range g.sessionHeaders {
		if explicit != "" {
			break
		}
		explicit = r.Header.Get(h)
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
	// Conservative inferred session: tenant + model + first system/user text.
	// It is labeled inferred and never treated as a verified identity.
	var seed strings.Builder
	seed.WriteString(id.Tenant)
	seed.WriteString("\x00")
	seed.WriteString(ir.Model)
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

// scopeSession derives the internal identity from the authenticated tenant and
// the client's session header. The same header under two tenants never aliases
// the same budget or storage row. The client keeps its own opaque header value.
func (g *Gateway) scopeSession(tenant, sessionID string) string {
	return g.scopeSessionModel(tenant, "", sessionID)
}

// scopeSessionModel additionally binds the session identity to the selected
// model. Reusing one client session header across two models must not share
// cache placement, calibration or budget state.
func (g *Gateway) scopeSessionModel(tenant, model, sessionID string) string {
	if sessionID == "" {
		return ""
	}
	mac := hmac.New(sha256.New, g.hashKey)
	mac.Write([]byte(tenant))
	mac.Write([]byte{0})
	mac.Write([]byte(model))
	mac.Write([]byte{0})
	mac.Write([]byte(sessionID))
	return "s_" + hex.EncodeToString(mac.Sum(nil)[:16])
}

func (g *Gateway) now() time.Time {
	if g.clock != nil {
		return g.clock()
	}
	return time.Now()
}

func (g *Gateway) promptHash(ir *protocol.Request) string {
	mac := hmac.New(sha256.New, g.hashKey)
	mac.Write([]byte(ir.Model))
	mac.Write([]byte{0})
	// Same bytes as json.Marshal(ir.Messages), streamed into the MAC instead
	// of materialized: json.Encoder writes its pooled buffer directly, where
	// json.Marshal copies the whole encoding out (1 MiB for a 1 MiB prompt).
	// The encoder's trailing newline is held back and dropped.
	hb := holdbackWriter{w: mac}
	if err := json.NewEncoder(&hb).Encode(ir.Messages); err != nil || !hb.has || hb.last != '\n' {
		// Unreachable for marshalable messages; keep the former behavior.
		b, _ := json.Marshal(ir.Messages)
		mac = hmac.New(sha256.New, g.hashKey)
		mac.Write([]byte(ir.Model))
		mac.Write([]byte{0})
		mac.Write(b)
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// holdbackWriter forwards everything except the final byte written so far.
type holdbackWriter struct {
	w    io.Writer
	last byte
	has  bool
}

func (h *holdbackWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if h.has {
		if _, err := h.w.Write([]byte{h.last}); err != nil {
			return 0, err
		}
	}
	if _, err := h.w.Write(p[:len(p)-1]); err != nil {
		return 0, err
	}
	h.last, h.has = p[len(p)-1], true
	return len(p), nil
}

func (g *Gateway) writeError(w http.ResponseWriter, status int, e protocol.StreamError) {
	g.metrics.Inc("baton_errors_total", telemetry.Labels{"code": e.Code})
	protocol.WriteOpenAIError(w, status, e)
}
