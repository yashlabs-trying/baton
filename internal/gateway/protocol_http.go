package gateway

import (
	"context"
	"errors"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
	"github.com/yashlabs-opensource/baton/internal/toolselect"
)

type admission struct {
	// physical counts upstream HTTP dispatches for this request.
	physical backend.AttemptCounter
	ctx      context.Context
	span     *telemetry.Span
	reqID    string
	identity security.Identity
	body     []byte
	start    time.Time
	release  func()
	cancel   context.CancelFunc
}

func (g *Gateway) admit(w http.ResponseWriter, r *http.Request, a *protocolAdapter) (*admission, bool) {
	start := time.Now()
	reqID := g.requestID(r)
	w.Header().Set("X-Request-ID", reqID)
	g.metrics.SetGauge("baton_inflight_requests", float64(g.inflight.Add(1)), nil)
	ctx := r.Context()
	if tp := r.Header.Get("Traceparent"); tp != "" {
		if tc, ok := telemetry.ParseTraceparent(tp); ok {
			ctx = telemetry.WithTraceContext(ctx, tc)
		}
	}
	var cancel context.CancelFunc
	if d := g.cfg.Server.RequestTimeout; d > 0 {
		ctx, cancel = context.WithTimeout(ctx, d)
	}
	ctx, span := g.tracer.Start(ctx, "gateway."+a.name)
	release := func() {
		g.metrics.SetGauge("baton_inflight_requests", float64(g.inflight.Add(-1)), nil)
	}
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		if cancel != nil {
			cancel()
		}
		span.Finish(nil)
		release()
		a.writeError(w, http.StatusUnsupportedMediaType, protocol.StreamError{Code: "unsupported_media_type", Message: "Content-Type must be application/json"})
		return nil, false
	}
	identity, err := g.auth.Authenticate(r.Header)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		g.metrics.Inc("baton_auth_failures_total", nil)
		span.Finish(err)
		release()
		a.writeError(w, http.StatusUnauthorized, protocol.StreamError{Code: "invalid_api_key", Message: "invalid or missing bearer token"})
		return nil, false
	}
	// Tenant identity must follow the request into credential selection; the
	// physical-attempt counter rides in the same context value.
	ad := &admission{}
	ctx = backend.WithRequest(ctx, identity.Tenant, &ad.physical)
	if !g.limiter.Allow(identity.Tenant) {
		if cancel != nil {
			cancel()
		}
		g.metrics.Inc("baton_rate_limited_total", telemetry.Labels{"tenant": identity.Tenant})
		w.Header().Set("Retry-After", "1")
		span.Finish(nil)
		release()
		a.writeError(w, http.StatusTooManyRequests, protocol.StreamError{Code: "rate_limit_exceeded", Message: "request rate limit exceeded"})
		return nil, false
	}
	// Memory admission runs before the concurrency gate, so requests waiting
	// for memory never hold gate slots that small requests need.
	if g.memAdmit != nil && r.ContentLength > smallBody && r.ContentLength <= g.cfg.Server.MaxBodyBytes {
		need := g.memAdmit.cost(r.ContentLength)
		waited, merr := g.memAdmit.acquire(ctx, need, identity.Tenant)
		if waited > 0 {
			w.Header().Set("X-Baton-Admission-Wait-Ms", strconv.FormatInt(waited.Milliseconds(), 10))
			g.metrics.Observe("baton_memory_admission_wait_ms", float64(waited.Microseconds())/1000, nil)
		}
		if merr != nil {
			if cancel != nil {
				cancel()
			}
			g.metrics.Inc("baton_memory_admission_rejected_total", telemetry.Labels{"tenant": identity.Tenant})
			w.Header().Set("Retry-After", "1")
			span.Finish(nil)
			release()
			a.writeError(w, http.StatusServiceUnavailable, protocol.StreamError{Code: "overloaded", Message: "request memory budget exhausted", Retryable: true})
			return nil, false
		}
		inner := release
		release = func() {
			g.memAdmit.release(need)
			inner()
		}
	}
	gateRelease, err := g.gate.Acquire(ctx, identity.Tenant)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		g.metrics.Inc("baton_overload_total", telemetry.Labels{"tenant": identity.Tenant})
		w.Header().Set("Retry-After", "1")
		span.Finish(err)
		release()
		a.writeError(w, http.StatusServiceUnavailable, protocol.StreamError{Code: "overloaded", Message: "too many concurrent requests", Retryable: true})
		return nil, false
	}
	done := func() {
		gateRelease()
		release()
	}
	fail := func(status int, e protocol.StreamError) {
		if cancel != nil {
			cancel()
		}
		done()
		span.Finish(nil)
		a.writeError(w, status, e)
	}
	limited := http.MaxBytesReader(w, r.Body, g.cfg.Server.MaxBodyBytes)
	var charger bodyCharger
	switch {
	case g.bodyBudget != nil:
		charger = g.bodyBudget
	case g.memAdmit != nil && r.ContentLength < 0:
		charger = memBudgetAdapter{g.memAdmit} // unknown length: charge as it grows, no wait
	}
	body, charged, err := readBody(limited, r.ContentLength, g.cfg.Server.MaxBodyBytes, charger)
	if charged > 0 {
		inner := done
		done = func() {
			charger.release(charged)
			inner()
		}
	}
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) || errors.Is(err, errBodyTooLarge) {
			fail(http.StatusRequestEntityTooLarge, protocol.StreamError{Code: "request_too_large", Message: "request body exceeds limit"})
		} else if errors.Is(err, errBodyBudget) || errors.Is(err, errMemoryBudget) {
			g.metrics.Inc("baton_body_budget_rejected_total", telemetry.Labels{"tenant": identity.Tenant})
			w.Header().Set("Retry-After", "1")
			fail(http.StatusServiceUnavailable, protocol.StreamError{Code: "overloaded", Message: "too many large request bodies in flight", Retryable: true})
		} else {
			fail(http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "could not read request body"})
		}
		return nil, false
	}
	if len(body) == 0 {
		fail(http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "empty request body"})
		return nil, false
	}
	ad.ctx, ad.span, ad.reqID, ad.identity, ad.body, ad.start, ad.release, ad.cancel = ctx, span, reqID, identity, body, start, done, cancel
	return ad, true
}

func (a *admission) close() {
	if a.cancel != nil {
		a.cancel()
	}
	if a.release != nil {
		a.release()
	}
	if a.span != nil {
		a.span.Finish(nil)
	}
}

func (g *Gateway) prepare(w http.ResponseWriter, r *http.Request, ad *admission, ir *protocol.Request, a *protocolAdapter) (*chatContext, string, bool, bool) {
	fail := func(status int, e protocol.StreamError) (*chatContext, string, bool, bool) {
		a.writeError(w, status, e)
		return nil, "", false, false
	}
	if err := g.resolveModel(ir.Model); err != nil {
		return fail(http.StatusBadRequest, protocol.StreamError{Code: "model_not_found", Message: err.Error()})
	}
	selected, err := g.backends.ForModel(ir.Model)
	if err != nil {
		return fail(http.StatusBadRequest, protocol.StreamError{Code: "model_not_found", Message: err.Error()})
	}
	if len(ir.Tools) > g.cfg.Reliability.MaxTools {
		return fail(http.StatusBadRequest, protocol.StreamError{Code: "too_many_tools", Message: "tool count exceeds limit"})
	}
	for _, t := range ir.Tools {
		if int64(len(t.Parameters)) > int64(g.cfg.Security.MaxToolSchemaBytes) {
			return fail(http.StatusBadRequest, protocol.StreamError{Code: "tool_schema_too_large", Message: "tool schema exceeds limit", Param: t.Name})
		}
	}
	names := make([]string, 0, len(ir.Tools))
	for _, t := range ir.Tools {
		names = append(names, t.Name)
	}
	if err := security.CheckToolAllowlist(ad.identity, g.cfg.Security.ToolAllowlist, names); err != nil {
		g.metrics.Inc("baton_tool_allowlist_denied_total", telemetry.Labels{"tenant": ad.identity.Tenant})
		return fail(http.StatusForbidden, protocol.StreamError{Code: "tool_not_allowed", Message: err.Error()})
	}
	if ir.Sampling.MaxTokens != nil && *ir.Sampling.MaxTokens <= 0 {
		return fail(http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: "max_tokens must be positive"})
	}
	sessionID, inferred := g.resolveSession(r, ir, ad.identity)
	if sessionID != "" {
		if !inferred {
			w.Header().Set("X-Baton-Session-Id", sessionID)
			sessionID = g.scopeSessionModel(ad.identity.Tenant, ir.Model, sessionID)
		} else {
			w.Header().Set("X-Baton-Session-Id", sessionID)
		}
	}
	if g.budgets != nil {
		if err := g.budgets.Admit(sessionID); err != nil {
			code := "session_budget_exhausted"
			var be *reliability.BudgetError
			if errors.As(err, &be) {
				code = be.Code
			}
			g.metrics.Inc("baton_budget_rejections_total", telemetry.Labels{"code": code})
			return fail(http.StatusTooManyRequests, protocol.StreamError{Code: code, Message: err.Error()})
		}
	}
	if g.cfg.ToolCatalog.Mode == "experimental" {
		original := ir.Tools
		catalogHash := toolselect.CatalogHash(original)
		key := ""
		var prior []string
		if sessionID != "" && g.toolState != nil {
			key = sessionID + "\x00" + catalogHash
			prior, _ = g.toolState.Get(key)
		}
		restore := false
		if len(prior) > 0 {
			selected := map[string]bool{}
			for _, n := range prior {
				selected[n] = true
			}
			originalNames := map[string]bool{}
			for _, t := range original {
				originalNames[t.Name] = true
			}
			for _, n := range toolselect.ReferencedToolNames(ir.Messages) {
				if originalNames[n] && !selected[n] {
					restore = true
					break
				}
			}
		}
		if restore {
			w.Header().Set("X-Baton-Tool-Catalog", toolselect.PolicyVersion)
			w.Header().Set("X-Baton-Tool-Catalog-Restored", "true")
			g.metrics.Inc("baton_tool_catalog_restored_total", telemetry.Labels{"tenant": ad.identity.Tenant})
		} else {
			d := toolselect.Select(ir, toolselect.Options{
				MinTools: g.cfg.ToolCatalog.MinTools, K: g.cfg.ToolCatalog.K,
				Core: g.cfg.ToolCatalog.Core, Prior: prior,
			})
			if d.Applied {
				ir.OriginalTools = original
				ir.Tools = d.Selected
				ir.RawBody = nil
				w.Header().Set("X-Baton-Tool-Catalog", toolselect.PolicyVersion)
				w.Header().Set("X-Baton-Tool-Catalog-Selected", strconv.Itoa(len(d.Selected)))
				w.Header().Set("X-Baton-Tool-Catalog-Original", strconv.Itoa(len(original)))
				if key != "" && g.toolState != nil {
					g.toolState.Put(key, d.Order)
				}
				g.metrics.Inc("baton_tool_catalog_applied_total", telemetry.Labels{"tenant": ad.identity.Tenant})
			} else {
				g.metrics.Inc("baton_tool_catalog_abstained_total", telemetry.Labels{"tenant": ad.identity.Tenant, "reason": d.Reason})
			}
		}
	}
	g.observeContext(w, ir)
	cc := &chatContext{ctx: ad.ctx, span: ad.span, reqID: ad.reqID, identity: ad.identity, ir: ir, backend: selected, start: ad.start, adapter: a, physical: &ad.physical}
	g.observeExecution(w, cc, sessionID, inferred)
	if g.masi != nil && g.cfg.SchemaIntelligence.Mode == schemaintel.ModeExperimental {
		g.applySchemaIntelligence(w, cc, a)
	}
	g.metrics.Inc("baton_requests_total", telemetry.Labels{"tenant": ad.identity.Tenant, "model": g.profile.ID, "backend": selected.Name(), "stream": strconv.FormatBool(ir.Stream), "execution": g.executionMode() + ":" + a.name})
	return cc, sessionID, inferred, true
}

func (g *Gateway) handleAnthropic(w http.ResponseWriter, r *http.Request) {
	a := g.adapters.anthropic
	ad, ok := g.admit(w, r, a)
	if !ok {
		return
	}
	defer ad.close()
	wire, err := protocol.DecodeAnthropicRequest(ad.body)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: security.Redact(err.Error())})
		return
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		g.metrics.Inc("baton_request_decode_errors_total", nil)
		a.writeError(w, http.StatusUnprocessableEntity, protocol.StreamError{Code: "unsupported_capability", Message: security.Redact(err.Error())})
		return
	}
	ir.ID = ad.reqID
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

func (g *Gateway) handleResponses(w http.ResponseWriter, r *http.Request) {
	a := g.adapters.responses
	ad, ok := g.admit(w, r, a)
	if !ok {
		return
	}
	defer ad.close()
	wire, err := protocol.DecodeResponsesRequest(ad.body)
	if err != nil {
		a.writeError(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_request", Message: security.Redact(err.Error())})
		return
	}
	ir, err := wire.ToAgentIR()
	if err != nil {
		g.metrics.Inc("baton_request_decode_errors_total", nil)
		a.writeError(w, http.StatusUnprocessableEntity, protocol.StreamError{Code: "unsupported_capability", Message: security.Redact(err.Error())})
		return
	}
	ir.ID = ad.reqID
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
