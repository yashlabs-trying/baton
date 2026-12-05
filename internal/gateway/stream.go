package gateway

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

type pendingCall struct {
	index   int
	id      string
	name    string
	args    []byte
	started bool
}

type callBuffer struct {
	// slots is indexed by the backend's tool-call index, which is a small
	// integer. A slice avoids the per-call map hash and allocation on the hot
	// path; unused slots stay nil.
	slots    []*pendingCall
	order    []int
	maxCalls int
	maxBytes int
	bytes    int
}

func newCallBuffer(maxCalls, maxBytes int) *callBuffer {
	return &callBuffer{maxCalls: maxCalls, maxBytes: maxBytes}
}

func (b *callBuffer) slot(index int) (*pendingCall, error) {
	if index < 0 || index >= b.maxCalls {
		return nil, fmt.Errorf("tool call index %d exceeds limit %d", index, b.maxCalls)
	}
	for len(b.slots) <= index {
		b.slots = append(b.slots, nil)
	}
	return b.slots[index], nil
}

func (b *callBuffer) start(index int, id, name string) error {
	p, err := b.slot(index)
	if err != nil {
		return err
	}
	if p == nil {
		if len(b.order) >= b.maxCalls {
			return fmt.Errorf("tool call count exceeds %d", b.maxCalls)
		}
		p = &pendingCall{index: index}
		b.slots[index] = p
		b.order = append(b.order, index)
	}
	if id != "" {
		p.id = id
	}
	if name != "" {
		p.name = name
	}
	p.started = true
	return nil
}

func (b *callBuffer) delta(index int, frag string) error {
	p, err := b.slot(index)
	if err != nil {
		return err
	}
	if p == nil {
		if err := b.start(index, "", ""); err != nil {
			return err
		}
		p = b.slots[index]
	}
	if len(p.args)+len(frag) > b.maxBytes || b.bytes+len(frag) > b.maxBytes {
		return fmt.Errorf("tool call arguments exceed %d bytes", b.maxBytes)
	}
	p.args = append(p.args, frag...)
	b.bytes += len(frag)
	return nil
}

func (b *callBuffer) candidates() []reliability.Candidate {
	out := make([]reliability.Candidate, 0, len(b.order))
	for i, idx := range b.order {
		p := b.slots[idx]
		out = append(out, reliability.Candidate{
			Index: i, ID: p.id, Name: p.name, Arguments: p.args, Source: "native",
		})
	}
	return out
}

type assembly struct {
	text      strings.Builder
	reasoning strings.Builder
	calls     *callBuffer
	finish    protocol.FinishReason
	usage     protocol.Usage
	rawCands  []reliability.Candidate
	parseErr  *parser.ScanError
	textSent  bool
}

func newAssembly(maxCalls, maxBytes int) *assembly {
	return &assembly{calls: newCallBuffer(maxCalls, maxBytes)}
}

// pathFor decides native vs gateway-owned raw generation from declared
// capabilities. It never falls back silently: an unrepresentable request is an
// explicit capability error.
func (g *Gateway) pathFor(ir *protocol.Request, b backend.Backend) (string, error) {
	hasTools := len(ir.Tools) > 0
	caps := b.Capabilities()
	switch g.cfg.Model.Execution {
	case "native":
		if hasTools && !caps.NativeToolParsing {
			return "", fmt.Errorf("execution=native but backend %q has no native tool parser", b.Name())
		}
		return "native", nil
	case "raw":
		if !caps.RawCompletion {
			return "", fmt.Errorf("execution=raw but backend %q has no raw completion API", b.Name())
		}
		if g.renderer == nil {
			return "", fmt.Errorf("execution=raw but no renderer for profile %q", g.profile.ID)
		}
		if ir.ResponseFormat != nil {
			return "", fmt.Errorf("response_format is not supported on the raw path in Phase 1")
		}
		return "raw", nil
	default:
		if !hasTools || caps.NativeToolParsing {
			return "native", nil
		}
		if caps.RawCompletion && g.renderer != nil {
			return "raw", nil
		}
		return "", fmt.Errorf("backend %q cannot parse tools natively and has no raw completion path", b.Name())
	}
}

func (g *Gateway) buildToolSet(cc *chatContext) (*reliability.ToolSet, error) {
	tools := cc.ir.Tools
	if len(cc.ir.OriginalTools) > 0 {
		// A model-facing shortlist must never weaken authoritative validation.
		tools = cc.ir.OriginalTools
	}
	ts, err := reliability.BuildToolSetWith(tools, cc.identity.Tenant, g.schemaCache,
		schema.Options{OpenAPINullable: g.cfg.Reliability.NullableDialect == "openapi"})
	if g.schemaCache != nil && len(cc.ir.Tools) > 0 {
		hits, misses, evictions, entries, bytes := g.schemaCache.Stats()
		g.metrics.SetGauge("baton_schema_cache_hits", float64(hits), nil)
		g.metrics.SetGauge("baton_schema_cache_misses", float64(misses), nil)
		g.metrics.SetGauge("baton_schema_cache_evictions", float64(evictions), nil)
		g.metrics.SetGauge("baton_schema_cache_entries", float64(entries), nil)
		g.metrics.SetGauge("baton_schema_cache_bytes", float64(bytes), nil)
	}
	return ts, err
}

// checkChoiceInvariants enforces tool_choice/parallel_tool_calls semantics that
// a backend may ignore. It never rewrites the call.
func checkChoiceInvariants(ir *protocol.Request, cands []reliability.Candidate) *protocol.StreamError {
	if len(cands) == 0 {
		return nil
	}
	if ir.ToolChoice != nil {
		switch ir.ToolChoice.Mode {
		case protocol.ToolChoiceNone:
			return &protocol.StreamError{Code: "tool_calls_forbidden", Message: "model produced tool calls but tool_choice is none"}
		case protocol.ToolChoiceNamed:
			for _, c := range cands {
				if c.Name != ir.ToolChoice.Name {
					return &protocol.StreamError{Code: "tool_choice_violation", Message: fmt.Sprintf("model called %q but tool_choice requires %q", c.Name, ir.ToolChoice.Name)}
				}
			}
		}
	}
	if ir.ParallelToolCalls != nil && !*ir.ParallelToolCalls && len(cands) > 1 {
		return &protocol.StreamError{Code: "parallel_tool_calls_disabled", Message: "model produced multiple tool calls but parallel_tool_calls is false"}
	}
	return nil
}

func (g *Gateway) policy() reliability.Policy {
	p := reliability.DefaultPolicy()
	p.Repair = parser.RepairOptions{
		EscapeControlChars:  g.cfg.Reliability.Repair.EscapeControlChars,
		RemoveTrailingComma: g.cfg.Reliability.Repair.RemoveTrailingComma,
		CloseContainers:     g.cfg.Reliability.Repair.CloseContainers,
		MaxClosers:          g.cfg.Reliability.Repair.MaxClosers,
	}
	if g.profile != nil {
		rp := g.profile.Recovery.Repair
		p.Repair.EscapeControlChars = p.Repair.EscapeControlChars && rp.EscapeControlChars
		p.Repair.RemoveTrailingComma = p.Repair.RemoveTrailingComma && rp.RemoveTrailingComma
		p.Repair.CloseContainers = p.Repair.CloseContainers && rp.CloseContainers
	}
	if r := g.cfg.Reliability.ToolArgumentRepair; r.Enabled {
		ds := &reliability.DoubleEscapePolicy{Tools: map[string]bool{}, Fields: map[string]bool{}}
		for _, t := range r.Tools {
			ds.Tools[t] = true
		}
		for _, f := range r.Fields {
			ds.Fields[f] = true
		}
		ds.PathField = r.PathField
		for _, e := range r.Extensions {
			if ds.Extensions == nil {
				ds.Extensions = map[string]bool{}
			}
			ds.Extensions[strings.ToLower(e)] = true
		}
		p.DoubleEscape = ds
	}
	if sc := g.cfg.Reliability.SchemaCoercion; sc.Enabled {
		cp := &reliability.CoercePolicy{Tools: map[string]bool{}, Disabled: map[string]bool{}}
		for _, t := range sc.Tools {
			cp.Tools[t] = true
		}
		for _, k := range sc.DisableKinds {
			cp.Disabled[k] = true
		}
		p.Coerce = cp
	}
	return p
}

func (g *Gateway) strictFull(ir *protocol.Request) bool {
	if g.cfg.Reliability.Mode == "strict_full" && len(ir.Tools) > 0 {
		return true
	}
	// Enforcing an explicit JSON contract requires holding content until it
	// is complete and validated: streamed bytes cannot be retracted.
	return g.responseValidation() == "enforce" && jsonResponseFormat(ir) != nil
}

// sink forwards text according to the mode and buffers tool calls.
type sink struct {
	g            *Gateway
	ctx          context.Context
	cc           *chatContext
	asm          *assembly
	tx           *reliability.Transaction
	w            http.ResponseWriter
	writer       streamEncoder
	strictFull   bool
	includeUsage bool
	firstTextAt  time.Time
}

func (s *sink) ensureWriter() streamEncoder {
	if s.writer == nil {
		s.writer = s.cc.adapterOr().newStream(s.w, s.cc.reqID, s.includeUsage)
	}
	return s.writer
}

func (s *sink) emitText(text string, reasoning bool) error {
	if text == "" {
		return nil
	}
	if s.strictFull {
		limit := int(s.g.cfg.Reliability.MaxBufferBytes)
		if limit > 0 && s.asm.text.Len()+s.asm.reasoning.Len()+len(text) > limit {
			return &protocol.StreamError{Code: "buffer_limit_exceeded", Message: "buffered response exceeds configured limit"}
		}
		if reasoning {
			s.asm.reasoning.WriteString(text)
		} else {
			s.asm.text.WriteString(text)
		}
		return nil
	}
	w := s.ensureWriter()
	ev := protocol.StreamEvent{Type: protocol.EventContentDelta, Content: text}
	if reasoning {
		ev = protocol.StreamEvent{Type: protocol.EventReasoningDelta, Reasoning: text}
	}
	if err := w.Emit(s.ctx, ev); err != nil {
		return err
	}
	s.tx.MarkTextDelivered(len(text))
	s.asm.textSent = true
	s.recordFirstDelivery()
	return nil
}

func (s *sink) recordFirstDelivery() {
	if !s.firstTextAt.IsZero() {
		return
	}
	s.firstTextAt = time.Now()
	ms := float64(s.firstTextAt.Sub(s.cc.start).Microseconds()) / 1000.0
	s.g.metrics.Observe("baton_ttft_ms", ms, telemetry.Labels{"mode": s.g.cfg.Reliability.Mode})
}

func (s *sink) onNative(ev protocol.StreamEvent) error {
	switch ev.Type {
	case protocol.EventContentDelta:
		return s.emitText(ev.Content, false)
	case protocol.EventReasoningDelta:
		return s.emitText(ev.Reasoning, true)
	case protocol.EventToolCallStart:
		if ev.ToolCall == nil {
			return nil
		}
		if err := s.asm.calls.start(ev.ToolCall.Index, ev.ToolCall.ID, ev.ToolCall.Name); err != nil {
			return &protocol.StreamError{Code: "too_many_tool_calls", Message: err.Error()}
		}
	case protocol.EventToolCallArgs:
		if ev.ToolCall == nil {
			return nil
		}
		if err := s.asm.calls.delta(ev.ToolCall.Index, ev.ToolCall.ArgumentsDelta); err != nil {
			return &protocol.StreamError{Code: "tool_call_too_large", Message: err.Error()}
		}
	case protocol.EventFinish:
		s.asm.finish = ev.Finish
	case protocol.EventUsage:
		if ev.Usage != nil {
			s.asm.usage = *ev.Usage
		}
	}
	return nil
}

func (g *Gateway) runNative(ctx context.Context, cc *chatContext, ir *protocol.Request, s *sink) error {
	usage, finish, err := cc.backend.ChatStream(ctx, ir, s.onNative)
	if err != nil {
		return err
	}
	if usage != nil && s.asm.usage.TotalTokens == 0 && s.asm.usage.PromptTokens == 0 && s.asm.usage.CompletionTokens == 0 {
		s.asm.usage = *usage
	}
	if s.asm.finish == "" {
		s.asm.finish = finish
	}
	return nil
}

func (g *Gateway) runRaw(ctx context.Context, cc *chatContext, ir *protocol.Request, s *sink) error {
	msgs, tools, err := g.renderInputs(ir)
	if err != nil {
		return err
	}
	prompt, err := g.renderer.RenderRequest(msgs, tools, true)
	if err != nil {
		return &protocol.StreamError{Code: "render_error", Message: err.Error()}
	}
	hp := parser.NewHermesParser(parser.Limits{
		MaxDepth: g.cfg.Reliability.MaxJSONDepth, MaxToolCalls: g.cfg.Reliability.MaxToolCalls,
		MaxBytes: int(g.cfg.Reliability.MaxBufferBytes), MaxCallBytes: int(g.cfg.Reliability.MaxBufferBytes),
	})
	emitParser := func(ev parser.ToolEvent) error {
		switch ev.Kind {
		case parser.TextDelta:
			return s.emitText(ev.Text, false)
		case parser.ToolEnd:
			name, args, reps, perr := recoverRawCandidate(ev, g.cfg.Reliability.MaxJSONDepth)
			if perr != nil {
				s.asm.parseErr = perr
			}
			s.asm.rawCands = append(s.asm.rawCands, reliability.Candidate{
				Index: len(s.asm.rawCands), ID: newCallID(), Name: name, Arguments: args,
				Envelope: ev.Envelope, Source: "raw", Repairs: reps,
			})
		}
		return nil
	}
	usage, finish, err := cc.backend.RawCompletionStream(ctx, prompt, ir.Sampling, func(delta string) error {
		return hp.Write([]byte(delta), emitParser)
	})
	if err != nil {
		return err
	}
	if err := hp.Finish(emitParser); err != nil {
		return err
	}
	if usage != nil {
		s.asm.usage = *usage
	}
	if s.asm.finish == "" {
		s.asm.finish = finish
	}
	return nil
}

func (g *Gateway) renderInputs(ir *protocol.Request) ([]model.ChatMessage, []model.ToolSpec, error) {
	msgs := make([]model.ChatMessage, 0, len(ir.Messages))
	for i, m := range ir.Messages {
		if m.Role == protocol.RoleDeveloper {
			return nil, nil, &protocol.CapabilityError{Feature: "developer_role", Detail: "raw renderer supports system/user/assistant/tool"}
		}
		for _, c := range m.Content {
			if c.Type != protocol.ContentText && c.Type != protocol.ContentRefusal {
				return nil, nil, &protocol.CapabilityError{Feature: "multimodal_raw", Detail: string(c.Type)}
			}
		}
		cm := model.ChatMessage{Role: string(m.Role), Content: m.Text(), ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			cm.ToolCalls = append(cm.ToolCalls, model.RenderedToolCall{Name: tc.Name, Arguments: tc.Arguments})
		}
		if m.Role == protocol.RoleTool && m.ToolCallID == "" {
			return nil, nil, fmt.Errorf("messages[%d]: tool message requires tool_call_id", i)
		}
		msgs = append(msgs, cm)
	}
	tools := make([]model.ToolSpec, 0, len(ir.Tools))
	for _, t := range ir.Tools {
		tools = append(tools, model.ToolSpec{Name: t.Name, Description: t.Description, Parameters: t.Parameters, Strict: t.Strict})
	}
	return msgs, tools, nil
}

// recoverRawCandidate turns a malformed Hermes envelope into a candidate only
// when a restricted, deterministic conversion succeeds. Otherwise the original
// typed parse error is preserved and no call is delivered.
func recoverRawCandidate(ev parser.ToolEvent, maxDepth int) (string, []byte, []parser.RepairRecord, *parser.ScanError) {
	if ev.ParseError == nil && ev.Complete {
		return ev.Name, ev.Arguments, nil, nil
	}
	if len(ev.Envelope) > 0 {
		if name, args, rec, ok := parser.RecoverToolEnvelope(ev.Envelope, maxDepth); ok {
			return name, args, []parser.RepairRecord{*rec}, nil
		}
	}
	code := "truncated_tool_call"
	if ev.ParseError != nil {
		code = ev.ParseError.Code
	}
	return ev.Name, ev.Arguments, nil, &parser.ScanError{Code: code, Detail: "raw tool call was not complete"}
}

func newCallID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "call_" + hex.EncodeToString(b[:])
}

// handleStreaming runs the attempt loop, validates, and commits atomically.
func (g *Gateway) handleStreaming(w http.ResponseWriter, cc *chatContext, sessionID string, inferred bool) {
	ir := cc.ir
	path, err := g.pathFor(ir, cc.backend)
	if err != nil {
		cc.writeErr(w, http.StatusUnprocessableEntity, protocol.StreamError{Code: "unsupported_capability", Message: err.Error()})
		return
	}
	if path == "raw" {
		if _, _, err := g.renderInputs(ir); err != nil {
			cc.writeErr(w, http.StatusUnprocessableEntity, protocol.StreamError{Code: "unsupported_capability", Message: err.Error()})
			return
		}
	}
	policy := g.policy()
	ts, err := g.toolSetFor(cc)
	if err != nil {
		cc.writeErr(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_tool_schema", Message: security.Redact(err.Error())})
		return
	}
	if len(ts.Warnings) > 0 {
		cc.span.SetAttr("schema_warnings", strings.Join(ts.Warnings, "; "))
	}
	tx := reliability.NewTransaction()
	tx.Begin()
	tx.MarkBuffering()

	guard := newRegenGuard(g.cfg.Reliability.Regeneration.SuppressIneffective, g.cfg.Reliability.Regeneration.DeterministicRuntime)
	maxAttempts := 1
	if g.cfg.Reliability.Regeneration.Enabled {
		maxAttempts += g.cfg.Reliability.Regeneration.MaxAttempts
		if maxAttempts < 1 {
			maxAttempts = 1
		}
	}
	includeUsage := ir.StreamOptions.IncludeUsage
	strictFull := g.strictFull(ir)

	var lastOutcome reliability.Outcome
	var lastErr error
	var activeWriter streamEncoder
	wroteAny := false
	var lastSink *sink

	for attempt := 0; attempt < maxAttempts; attempt++ {
		cc.attempts = attempt + 1
		asm := newAssembly(g.cfg.Reliability.MaxToolCalls, int(g.cfg.Reliability.MaxBufferBytes))
		s := &sink{
			g: g, ctx: cc.ctx, cc: cc, asm: asm, tx: tx, w: w,
			strictFull: strictFull, includeUsage: includeUsage,
		}
		lastSink = s
		if attempt > 0 {
			tx.MarkBuffering()
			g.metrics.Inc("baton_recovery_total", telemetry.Labels{"level": regenLevel(attempt, path), "outcome": "attempt"})
		}
		backendStart := time.Now()
		if path == "native" {
			err = g.runNative(cc.ctx, cc, ir, s)
		} else {
			err = g.runRaw(cc.ctx, cc, ir, s)
		}
		backendEnd := time.Now()
		g.metrics.Observe("baton_upstream_ms", float64(backendEnd.Sub(backendStart).Microseconds())/1000.0, telemetry.Labels{"path": path})
		cc.span.SetAttr("execution_path", path)
		cc.span.SetAttr("attempt", attempt)
		if s.writer != nil {
			activeWriter = s.writer
			wroteAny = true
		}

		if err != nil {
			lastErr = err
			se := mapBackendError(err)
			if wroteAny && activeWriter != nil {
				tx.MarkUncertain()
				_ = activeWriter.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventError, Error: se})
				_ = activeWriter.Finish(cc.ctx)
				g.finishTurn(cc, sessionID, inferred, tx, asm, lastOutcome, path, err)
				return
			}
			if attempt < maxAttempts-1 && tx.MayRegenerate() && cc.ctx.Err() == nil && retryableTransport(err) && g.gatewayTransportRetry() {
				g.metrics.Inc("baton_recovery_total", telemetry.Labels{"level": "R3_transport", "outcome": "retry"})
				continue
			}
			status, retryAfter := statusForBackendError(err)
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			setDispatchHeader(w, err)
			cc.upstreamErr = err
			cc.writeErr(w, status, *se)
			g.finishTurn(cc, sessionID, inferred, tx, asm, lastOutcome, path, err)
			return
		}

		tx.MarkValidating()
		var cands []reliability.Candidate
		if path == "native" {
			cands = asm.calls.candidates()
		} else {
			cands = asm.rawCands
		}
		// Recovery is only possible while content is still buffered. In strict
		// mode content may already have reached the client, so no rewrite is
		// attempted there.
		if len(cands) == 0 && strictFull && path == "native" && g.cfg.Reliability.NativeContentRecovery {
			if name, args, rec, ok := parser.RecoverContentToolCall([]byte(asm.text.String()), g.cfg.Reliability.MaxJSONDepth); ok {
				c := reliability.Candidate{Index: 0, ID: newCallID(), Name: name, Arguments: args, Source: "native-content"}
				if rec != nil {
					c.Repairs = []parser.RepairRecord{*rec}
				}
				cands = []reliability.Candidate{c}
				asm.text.Reset()
				asm.finish = protocol.FinishToolCalls
			}
		}
		outcome := lastOutcome
		if choiceErr := checkChoiceInvariants(ir, cands); choiceErr != nil {
			outcome = reliability.Outcome{AllValid: false, Code: choiceErr.Code, Message: choiceErr.Message}
		} else if len(cands) > 0 || asm.parseErr != nil {
			outcome = reliability.ValidateCalls(cands, ts, policy)
			if asm.parseErr != nil {
				outcome.AllValid = false
				if outcome.Code == "" {
					outcome.Code = asm.parseErr.Code
					outcome.Message = asm.parseErr.Detail
				}
			}
		} else {
			// No tool call was requested or produced. Plain text is a valid
			// agent response; absence of a call is not a protocol failure.
			outcome = reliability.Outcome{AllValid: true}
			// An explicit JSON contract is checked only while content is
			// still buffered (enforce mode); observe mode does not hold
			// streamed bytes back, so it cannot report on streams.
			if strictFull {
				result, rfo, ok := g.responseFormatOutcome(ir, asm.text.String())
				setResponseValidationHeader(w, result)
				if !ok {
					outcome = rfo
				}
			} else if jsonResponseFormat(ir) != nil && g.responseValidation() == "observe" {
				g.metrics.Inc("baton_response_format_validation_total", telemetry.Labels{"result": rfUnavailable, "mode": "observe"})
			}
		}
		lastOutcome = outcome
		g.observeOutcome(outcome)

		if calls, ok := g.deliverableInvalid(cc, cands, outcome); ok {
			g.noteInvalidOutput(w, cc, outcome, "delivered", s.writer == nil)
			outcome.Calls = calls
			outcome.AllValid = true // deliver unchanged; validity is reported in headers and logs
		}
		if outcome.AllValid {
			finish := asm.finish
			if finish == "" {
				finish = protocol.FinishStop
			}
			finish = finishFor(finish, len(outcome.Calls))
			if err := g.commitStream(cc, s, outcome.Calls, finish, asm.usage, includeUsage); err != nil {
				if s.writer != nil {
					tx.MarkUncertain()
				}
				g.finishTurn(cc, sessionID, inferred, tx, asm, outcome, path, err)
				return
			}
			if s.writer != nil {
				activeWriter = s.writer
				wroteAny = true
			}
			g.recordOverhead(cc, backendStart, backendEnd)
			g.finishTurn(cc, sessionID, inferred, tx, asm, outcome, path, nil)
			return
		}

		if attempt < maxAttempts-1 && g.cfg.Reliability.Regeneration.Enabled && tx.MayRegenerate() && !wroteAny && canRegenerateOutcome(outcome) {
			next := g.regenRequest(ir, outcome, path)
			if reason := guard.check(ir, outcome, next); reason != "" {
				g.metrics.Inc("baton_regeneration_suppressed_total", telemetry.Labels{"reason": reason})
				w.Header().Set("X-Baton-Regeneration-Suppressed", reason)
				break
			}
			if err := tx.Regenerate(); err != nil {
				break
			}
			ir = next
			continue
		}
		break
	}

	se := outcomeError(lastOutcome, lastErr)
	g.metrics.Inc("baton_recovery_total", telemetry.Labels{"level": "R5", "outcome": "failed"})
	if wroteAny && activeWriter != nil {
		tx.MarkUncertain()
		_ = activeWriter.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventError, Error: &se})
		_ = activeWriter.Finish(cc.ctx)
		g.noteInvalidOutput(w, cc, lastOutcome, "rejected", false)
	} else {
		setToolOutcomeHeaders(w, lastOutcome)
		g.noteInvalidOutput(w, cc, lastOutcome, "rejected", true)
		cc.writeErr(w, statusInvalidModelOutput, se)
	}
	var asmCopy *assembly
	if lastSink != nil {
		asmCopy = lastSink.asm
	}
	g.finishTurn(cc, sessionID, inferred, tx, asmCopy, lastOutcome, path, lastErr)
}

// retryableTransport reports whether a backend failure before any client
// delivery may be retried. Protocol corruption (bad chunk/JSON) is not retried;
// it is deterministic for the same request and retrying only wastes a turn.
func retryableTransport(err error) bool {
	var be *backend.Error
	if errors.As(err, &be) {
		return be.Retryable
	}
	return errors.Is(err, context.DeadlineExceeded)
}

func regenLevel(attempt int, path string) string {
	if path == "native" && attempt == 1 {
		return "R3"
	}
	return "R4"
}

func finishFor(f protocol.FinishReason, calls int) protocol.FinishReason {
	if calls == 0 {
		if f == "" {
			return protocol.FinishStop
		}
		return f
	}
	if f == protocol.FinishLength || f == protocol.FinishContent {
		return f
	}
	return protocol.FinishToolCalls
}

func (g *Gateway) commitStream(cc *chatContext, s *sink, calls []reliability.CallResult, finish protocol.FinishReason, usage protocol.Usage, includeUsage bool) error {
	// If no bytes have been sent yet, the attempt count is still settable.
	if !s.asm.textSent && !s.strictFull {
		s.w.Header().Set("X-Baton-Attempts", fmt.Sprint(cc.attempts))
		cc.setPhysicalAttempts(s.w)
	}
	if s.strictFull {
		if s.asm.reasoning.Len() > 0 {
			w := s.ensureWriter()
			if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventReasoningDelta, Reasoning: s.asm.reasoning.String()}); err != nil {
				return err
			}
			s.tx.MarkTextDelivered(s.asm.reasoning.Len())
			s.recordFirstDelivery()
		}
		if s.asm.text.Len() > 0 {
			w := s.ensureWriter()
			if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventContentDelta, Content: s.asm.text.String()}); err != nil {
				return err
			}
			s.tx.MarkTextDelivered(s.asm.text.Len())
			s.recordFirstDelivery()
		}
	}
	w := s.ensureWriter()
	// Commit before any tool-call bytes are exposed. No regeneration may
	// follow this point.
	s.tx.Commit(len(calls))
	usedIDs := map[string]bool{}
	for i := range calls {
		c := &calls[i]
		if c.ID == "" || usedIDs[c.ID] {
			c.ID = newCallID()
		}
		usedIDs[c.ID] = true
		if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: c.Index, ID: c.ID, Name: c.Name}}); err != nil {
			return err
		}
		if len(c.Arguments) > 0 {
			if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: c.Index, ID: c.ID, ArgumentsDelta: string(c.Arguments)}}); err != nil {
				return err
			}
		}
	}
	if len(calls) > 0 {
		if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventToolCallEnd, ToolCall: &protocol.ToolCallStream{Index: len(calls) - 1}}); err != nil {
			return err
		}
	}
	if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventFinish, Finish: finish}); err != nil {
		return err
	}
	if includeUsage {
		usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
		if err := w.Emit(cc.ctx, protocol.StreamEvent{Type: protocol.EventUsage, Usage: &usage}); err != nil {
			return err
		}
	}
	s.tx.MarkCallsDelivered(len(calls))
	g.metrics.Add("baton_tokens_total", float64(usage.CompletionTokens), telemetry.Labels{"kind": "completion", "model": g.profile.ID})
	g.metrics.Add("baton_tokens_total", float64(usage.PromptTokens), telemetry.Labels{"kind": "prompt", "model": g.profile.ID})
	if s.asm.textSent {
		g.metrics.Observe("baton_gateway_commit_latency_ms", float64(time.Since(cc.start).Microseconds())/1000.0, telemetry.Labels{"mode": g.cfg.Reliability.Mode})
	}
	return w.Finish(cc.ctx)
}

func canRegenerateOutcome(o reliability.Outcome) bool {
	switch o.Code {
	case "tool_calls_forbidden", "tool_choice_violation", "parallel_tool_calls_disabled",
		codeResponseFormatViolation: // native decoding owns the constraint; no extra inference
		return false
	}
	return true
}

func (g *Gateway) regenRequest(ir *protocol.Request, outcome reliability.Outcome, path string) *protocol.Request {
	cp := *ir
	if path == "native" {
		cp.ToolChoice = &protocol.ToolChoice{Mode: protocol.ToolChoiceRequired}
		if len(outcome.Calls) > 1 {
			f := false
			cp.ParallelToolCalls = &f
			if patched, ok := setTopLevelField(cp.RawBody, "parallel_tool_calls", []byte("false")); ok {
				cp.RawBody = patched
			} else {
				cp.RawBody = nil
			}
		}
		if patched, ok := setTopLevelField(cp.RawBody, "tool_choice", []byte(`"required"`)); ok {
			cp.RawBody = patched
		} else {
			cp.RawBody = nil
		}
		return &cp
	}
	msgs := append([]protocol.Message(nil), ir.Messages...)
	msgs = append(msgs, protocol.Message{
		Role:    protocol.RoleUser,
		Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: recoveryInstruction(outcome.Code)}},
	})
	cp.Messages = msgs
	return &cp
}

// setTopLevelField changes one top-level JSON object member in place while
// preserving every unrelated byte. It is used for a semantic correction on
// the native raw-body path; if the body is not a JSON object, the caller must
// fall back to rebuilding from the IR.
func setTopLevelField(raw []byte, key string, value []byte) ([]byte, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	root, err := parser.DecodeStrict(raw, 128)
	if err != nil || root.Kind != parser.VObject {
		return nil, false
	}
	for _, m := range root.Obj {
		if m.Key == key {
			out := make([]byte, 0, len(raw)-(m.Value.End-m.Value.Start)+len(value))
			out = append(out, raw[:m.Value.Start]...)
			out = append(out, value...)
			out = append(out, raw[m.Value.End:]...)
			return out, true
		}
	}
	pos := root.End - 1
	if pos < 0 || pos >= len(raw) || raw[pos] != '}' {
		return nil, false
	}
	out := make([]byte, 0, len(raw)+len(key)+len(value)+4)
	out = append(out, raw[:pos]...)
	if len(root.Obj) > 0 {
		out = append(out, ',')
	}
	out = append(out, '"')
	out = append(out, key...)
	out = append(out, '"', ':')
	out = append(out, value...)
	out = append(out, raw[pos:]...)
	return out, true
}

// recoveryInstruction is the validated generic instruction used in the
// Phase 1.5 recovery experiment. Defect-specific variants were prototyped but
// not live-validated, so they are not used.
func recoveryInstruction(code string) string {
	return "Your previous response did not contain a valid tool call. Respond with exactly one or more <tool_call>{\"name\": ..., \"arguments\": ...}</tool_call> blocks and no other text."
}

func (g *Gateway) observeOutcome(o reliability.Outcome) {
	for _, c := range o.Calls {
		res := "valid"
		if !c.Valid {
			res = "invalid"
		}
		g.metrics.Inc("baton_tool_calls_total", telemetry.Labels{"result": res})
		for _, v := range c.Violations {
			g.metrics.Inc("baton_schema_violations_total", telemetry.Labels{"code": v.Code})
		}
		for _, r := range c.Repairs {
			level := "R1"
			switch r.Level {
			case parser.R2AlternativeParse:
				level = "R2"
			case parser.R3SchemaCoercion:
				level = "R3"
			}
			g.metrics.Inc("baton_repairs_total", telemetry.Labels{"level": level, "kind": r.Kind})
		}
	}
}

func (g *Gateway) recordOverhead(cc *chatContext, backendStart, backendEnd time.Time) {
	pre := float64(backendStart.Sub(cc.start).Microseconds()) / 1000.0
	post := float64(time.Since(backendEnd).Microseconds()) / 1000.0
	g.metrics.Observe("baton_gateway_prebackend_ms", pre, nil)
	g.metrics.Observe("baton_gateway_postbackend_ms", post, nil)
	g.metrics.Observe("baton_request_duration_ms", float64(time.Since(cc.start).Microseconds())/1000.0, telemetry.Labels{"mode": g.cfg.Reliability.Mode})
}

// statusForBackendError preserves the upstream HTTP class for failures that
// happen before any byte reached the client. Auth and client errors are not
// forwarded (they would describe the gateway's upstream, not the caller).
func statusForBackendError(err error) (int, string) {
	// Model output that broke a limit while streaming (too many calls, call
	// or buffer too large) is not an upstream failure.
	var se *protocol.StreamError
	if errors.As(err, &se) && reliability.ClassifyCode(se.Code) == reliability.ClassModelOutput {
		return statusInvalidModelOutput, ""
	}
	// A deadline (request or backend timeout) is a gateway timeout, whether
	// or not the request had been dispatched.
	if errors.Is(err, context.DeadlineExceeded) || backend.ErrorClass(err) == "timeout" {
		return http.StatusGatewayTimeout, ""
	}
	var be *backend.Error
	if errors.As(err, &be) {
		switch be.Status {
		case http.StatusTooManyRequests, http.StatusInternalServerError,
			http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			retryAfter := ""
			if be.RetryAfter > 0 {
				secs := int(be.RetryAfter / time.Second)
				if be.RetryAfter%time.Second != 0 {
					secs++
				}
				retryAfter = fmt.Sprint(secs)
			}
			return be.Status, retryAfter
		}
	}
	return http.StatusBadGateway, ""
}

// setDispatchHeader tells the client how far a failed upstream attempt got
// (not_dispatched, dispatched_unknown or response_started) so a caller that
// owns retry policy can decide whether repeating the request is safe.
func setDispatchHeader(w http.ResponseWriter, err error) {
	var be *backend.Error
	if errors.As(err, &be) && be.Dispatch != "" {
		w.Header().Set("X-Baton-Dispatch", be.Dispatch)
	}
}

func mapBackendError(err error) *protocol.StreamError {
	if errors.Is(err, context.DeadlineExceeded) {
		return &protocol.StreamError{Code: "timeout", Message: "request deadline exceeded", Retryable: true}
	}
	if errors.Is(err, context.Canceled) {
		return &protocol.StreamError{Code: "canceled", Message: "request canceled"}
	}
	var be *backend.Error
	if errors.As(err, &be) {
		code := be.Code
		if code == "" {
			code = "backend_error"
		}
		return &protocol.StreamError{Code: code, Message: security.RedactUpstream(security.Redact(be.Message)), Retryable: be.Retryable}
	}
	var se *protocol.StreamError
	if errors.As(err, &se) {
		return se
	}
	var capErr *protocol.CapabilityError
	if errors.As(err, &capErr) {
		return &protocol.StreamError{Code: "unsupported_capability", Message: capErr.Error()}
	}
	return &protocol.StreamError{Code: "backend_error", Message: security.RedactUpstream(security.Redact(err.Error()))}
}

func setToolOutcomeHeaders(w http.ResponseWriter, o reliability.Outcome) {
	if o.AllValid || len(o.Calls) == 0 {
		return
	}
	w.Header().Set("X-Baton-Error-Category", "model_tool_call")
	w.Header().Set("X-Baton-Tool-Call-Executed", "false")
	w.Header().Set("X-Baton-Corrective-Inference", "allowed")
	// A model-generated invalid call is deterministic for the same request.
	// The rejection is a 422 (invalid_model_output, not an upstream failure);
	// SDKs that honor this non-standard header are also told not to retry.
	w.Header().Set("X-Should-Retry", "false")
	if o.Code != "" {
		w.Header().Set("X-Baton-Error-Code", o.Code)
	}
	for _, c := range o.Calls {
		if !c.Valid {
			if c.ID != "" {
				w.Header().Set("X-Baton-Tool-Call-Id", c.ID)
			}
			if c.Name != "" {
				w.Header().Set("X-Baton-Tool-Name", c.Name)
			}
			break
		}
	}
}

func outcomeError(o reliability.Outcome, backendErr error) protocol.StreamError {
	code := o.Code
	if code == "" {
		code = "invalid_tool_call"
	}
	msg := o.Message
	if msg == "" && backendErr != nil {
		msg = security.Redact(backendErr.Error())
	}
	if msg == "" {
		msg = "model output did not validate as a tool call"
	}
	return protocol.StreamError{Code: code, Message: msg, Details: o.Details}
}

// finishTurn records the turn and emits session-level observational signals.
func (g *Gateway) finishTurn(cc *chatContext, sessionID string, inferred bool, tx *reliability.Transaction, asm *assembly, outcome reliability.Outcome, path string, runErr error) {
	snap := tx.Snapshot()
	if asm != nil {
		g.recordExecution(cc, &asm.usage)
	} else {
		g.recordExecution(cc, nil)
	}
	calls := 0
	hashes := make([]storage.ToolCallRecord, 0, len(outcome.Calls))
	for _, c := range outcome.Calls {
		calls++
		sum := sha256.Sum256(c.Arguments)
		hashes = append(hashes, storage.ToolCallRecord{
			Name: c.Name, ArgsSHA256: hex.EncodeToString(sum[:]), Valid: c.Valid, Repaired: c.Repaired,
		})
	}
	finish := ""
	if asm != nil {
		finish = string(asm.finish)
	}
	if runErr != nil {
		finish = "error"
	}
	g.metrics.Observe("baton_attempts_per_request", float64(cc.attempts), nil)
	if n := cc.physical.Load(); n > 0 {
		g.metrics.Observe("baton_physical_attempts_per_request", float64(n), nil)
	}
	cc.span.SetAttr("backend", cc.backend.Name())
	g.metrics.Add("baton_tool_calls_validated_total", float64(len(outcome.Calls)), nil)
	if runErr != nil {
		code := mapBackendError(runErr).Code
		g.metrics.Inc("baton_failures_total", telemetry.Labels{"class": string(reliability.ClassifyCode(code))})
	} else if !outcome.AllValid {
		g.metrics.Inc("baton_failures_total", telemetry.Labels{"class": string(reliability.ClassifyCode(outcome.Code))})
	}
	maxRepeated := 0
	if sessionID != "" && g.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		rec := storage.TurnRecord{
			SessionID: sessionID, Tenant: cc.identity.Tenant, RequestID: cc.reqID,
			Model: g.profile.ID, ToolCalls: calls, Repaired: outcome.Repaired,
			Recovery: recoverySummary(snap), LatencyMS: time.Since(cc.start).Milliseconds(),
			InferredSession: inferred, ToolCallHashes: hashes,
			FinishReason: finish, FailureCode: failureCode(outcome),
		}
		// The prompt HMAC covers the whole conversation (~3 ms per MiB) and is
		// only ever written to the journal; skip it when none is configured.
		if g.store.Journaling() {
			rec.PromptHash = g.promptHash(cc.ir)
		}
		signals, err := g.store.RecordTurn(ctx, rec)
		if err != nil {
			// The store returns a journal error once, when it stops the
			// journal; it never repeats per turn.
			g.log.Warn("session record failed", "error", err.Error(), "session", sessionID)
			if errors.Is(err, storage.ErrJournalStopped) {
				g.metrics.Inc("baton_session_journal_stopped_total", nil)
			}
		}
		for _, sig := range signals {
			g.metrics.Inc("baton_session_signals_total", telemetry.Labels{"kind": sig.Kind})
			g.log.Info("session signal", "session", sessionID, "kind", sig.Kind, "count", sig.Count)
			if sig.Kind == "repeated_tool_call" && sig.Count > maxRepeated {
				maxRepeated = sig.Count
			}
		}
	}
	if g.budgets != nil && sessionID != "" {
		tokens := 0
		if asm != nil {
			tokens = asm.usage.PromptTokens + asm.usage.CompletionTokens
		}
		g.budgets.Record(sessionID, tokens, maxRepeated)
		g.metrics.SetGauge("baton_tracked_sessions", float64(g.budgets.Tracked()), nil)
	}
	cc.span.SetAttr("transaction_state", string(snap.State))
	cc.span.SetAttr("tool_calls", calls)
	cc.span.SetAttr("repaired", outcome.Repaired)
	cc.span.SetAttr("execution_path", path)
	if runErr != nil {
		cc.span.SetAttr("error_code", mapBackendError(runErr).Code)
	}
}

func recoverySummary(s reliability.Snapshot) string {
	switch {
	case s.Uncertain:
		return "uncertain_delivery"
	case s.Regenerations > 0:
		return "regenerated"
	default:
		return "none"
	}
}

func failureCode(o reliability.Outcome) string {
	if o.AllValid {
		return ""
	}
	return o.Code
}

var _ = json.Valid
