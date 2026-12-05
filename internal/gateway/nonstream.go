package gateway

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/security"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

func (g *Gateway) handleNonStreaming(w http.ResponseWriter, cc *chatContext, sessionID string, inferred bool) {
	ir := cc.ir
	path, err := g.pathFor(ir, cc.backend)
	if err != nil {
		cc.writeErr(w, http.StatusUnprocessableEntity, protocol.StreamError{Code: "unsupported_capability", Message: err.Error()})
		return
	}
	policy := g.policy()
	ts, err := g.toolSetFor(cc)
	if err != nil {
		cc.writeErr(w, http.StatusBadRequest, protocol.StreamError{Code: "invalid_tool_schema", Message: security.Redact(err.Error())})
		return
	}
	tx := reliability.NewTransaction()
	tx.Begin()
	tx.MarkBuffering()

	maxAttempts := 1
	if g.cfg.Reliability.Regeneration.Enabled {
		maxAttempts += g.cfg.Reliability.Regeneration.MaxAttempts
	}
	var lastOutcome reliability.Outcome
	var lastErr error
	var finalAssembly *assembly
	guard := newRegenGuard(g.cfg.Reliability.Regeneration.SuppressIneffective, g.cfg.Reliability.Regeneration.DeterministicRuntime)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		cc.attempts = attempt + 1
		var resp *protocol.Response
		asm := newAssembly(g.cfg.Reliability.MaxToolCalls, int(g.cfg.Reliability.MaxBufferBytes))
		finalAssembly = asm
		if attempt > 0 {
			tx.MarkBuffering()
			g.metrics.Inc("baton_recovery_total", telemetry.Labels{"level": regenLevel(attempt, path), "outcome": "attempt"})
		}
		backendStart := time.Now()
		if path == "native" {
			resp, err = cc.backend.Chat(cc.ctx, ir)
		} else {
			resp, err = g.rawChat(cc.ctx, cc.backend, ir, asm)
		}
		backendEnd := time.Now()
		g.metrics.Observe("baton_upstream_ms", float64(backendEnd.Sub(backendStart).Microseconds())/1000.0, telemetry.Labels{"path": path})
		if err != nil {
			lastErr = err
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
			cc.writeErr(w, status, *mapBackendError(err))
			g.finishTurn(cc, sessionID, inferred, tx, asm, lastOutcome, path, err)
			return
		}
		tx.MarkValidating()
		var contentRepairs []parser.RepairRecord
		if path == "native" && g.cfg.Reliability.NativeContentRecovery && len(resp.Message.ToolCalls) == 0 {
			if name, args, rec, ok := parser.RecoverContentToolCall([]byte(resp.Message.Text()), g.cfg.Reliability.MaxJSONDepth); ok {
				resp.Message.ToolCalls = []protocol.ToolCall{{ID: newCallID(), Name: name, Arguments: args}}
				resp.Message.Content = nil
				resp.Finish = protocol.FinishToolCalls
				if rec != nil {
					contentRepairs = append(contentRepairs, *rec)
				}
			}
		}
		cands := make([]reliability.Candidate, 0, len(resp.Message.ToolCalls))
		for i, tc := range resp.Message.ToolCalls {
			c := reliability.Candidate{Index: i, ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments, Source: path}
			if i == 0 && len(contentRepairs) > 0 {
				c.Repairs = contentRepairs
			}
			cands = append(cands, c)
		}
		if len(cands) > g.cfg.Reliability.MaxToolCalls {
			err = &protocol.StreamError{Code: "too_many_tool_calls", Message: "model produced more tool calls than allowed"}
			cc.writeErr(w, statusInvalidModelOutput, *mapBackendError(err))
			g.finishTurn(cc, sessionID, inferred, tx, asm, lastOutcome, path, err)
			return
		}
		for _, c := range cands {
			if len(c.Arguments) > int(g.cfg.Reliability.MaxBufferBytes) {
				err = &protocol.StreamError{Code: "tool_call_too_large", Message: "tool call arguments exceed limit"}
				cc.writeErr(w, statusInvalidModelOutput, *mapBackendError(err))
				g.finishTurn(cc, sessionID, inferred, tx, asm, lastOutcome, path, err)
				return
			}
		}
		outcome := reliability.Outcome{AllValid: true}
		if len(cands) > 0 {
			if choiceErr := checkChoiceInvariants(ir, cands); choiceErr != nil {
				outcome = reliability.Outcome{AllValid: false, Code: choiceErr.Code, Message: choiceErr.Message}
			} else if path == "raw" && asm.parseErr != nil {
				outcome = reliability.Outcome{AllValid: false, Code: asm.parseErr.Code, Message: asm.parseErr.Detail}
			} else {
				outcome = reliability.ValidateCalls(cands, ts, policy)
			}
			g.observeOutcome(outcome)
		}
		if outcome.AllValid && path == "native" {
			resp, outcome = g.masiRecover(w, cc, ir, ts, policy, resp, cands, outcome)
		}
		if outcome.AllValid && len(outcome.Calls) == 0 {
			result, rfo, ok := g.responseFormatOutcome(ir, resp.Message.Text())
			setResponseValidationHeader(w, result)
			if !ok {
				outcome = rfo
			}
		}
		lastOutcome = outcome
		if calls, ok := g.deliverableInvalid(cc, cands, outcome); ok {
			g.noteInvalidOutput(w, cc, outcome, "delivered", true)
			delivered := outcome
			delivered.Calls = calls
			setRepairHeader(w, outcome)
			w.Header().Set("X-Baton-Attempts", strconv.Itoa(cc.attempts))
			cc.setPhysicalAttempts(w)
			g.nonstreamCommit(w, cc, resp, delivered, tx, sessionID, inferred, path, backendStart, backendEnd)
			return
		}
		if outcome.AllValid {
			setRepairHeader(w, outcome)
			w.Header().Set("X-Baton-Attempts", strconv.Itoa(cc.attempts))
			cc.setPhysicalAttempts(w)
			g.nonstreamCommit(w, cc, resp, outcome, tx, sessionID, inferred, path, backendStart, backendEnd)
			return
		}
		if attempt < maxAttempts-1 && g.cfg.Reliability.Regeneration.Enabled && tx.MayRegenerate() && canRegenerateOutcome(outcome) {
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
	g.metrics.Inc("baton_recovery_total", telemetry.Labels{"level": "R5", "outcome": "failed"})
	setToolOutcomeHeaders(w, lastOutcome)
	g.noteInvalidOutput(w, cc, lastOutcome, "rejected", true)
	cc.writeErr(w, statusInvalidModelOutput, outcomeError(lastOutcome, lastErr))
	g.finishTurn(cc, sessionID, inferred, tx, finalAssembly, lastOutcome, path, lastErr)
}

func (g *Gateway) rawChat(ctx context.Context, b backend.Backend, ir *protocol.Request, asm *assembly) (*protocol.Response, error) {
	msgs, tools, err := g.renderInputs(ir)
	if err != nil {
		return nil, err
	}
	prompt, err := g.renderer.RenderRequest(msgs, tools, true)
	if err != nil {
		return nil, &protocol.StreamError{Code: "render_error", Message: err.Error()}
	}
	hp := parser.NewHermesParser(parser.Limits{
		MaxDepth: g.cfg.Reliability.MaxJSONDepth, MaxToolCalls: g.cfg.Reliability.MaxToolCalls,
		MaxBytes: int(g.cfg.Reliability.MaxBufferBytes), MaxCallBytes: int(g.cfg.Reliability.MaxBufferBytes),
	})
	emit := func(ev parser.ToolEvent) error {
		switch ev.Kind {
		case parser.TextDelta:
			asm.text.WriteString(ev.Text)
		case parser.ToolEnd:
			name, args, reps, perr := recoverRawCandidate(ev, g.cfg.Reliability.MaxJSONDepth)
			if perr != nil {
				asm.parseErr = perr
			}
			asm.rawCands = append(asm.rawCands, reliability.Candidate{
				Index: len(asm.rawCands), ID: newCallID(), Name: name, Arguments: args,
				Envelope: ev.Envelope, Source: "raw", Repairs: reps,
			})
		}
		return nil
	}
	usage, finish, err := b.RawCompletionStream(ctx, prompt, ir.Sampling, func(delta string) error {
		return hp.Write([]byte(delta), emit)
	})
	if err != nil {
		return nil, err
	}
	if err := hp.Finish(emit); err != nil {
		return nil, err
	}
	if usage != nil {
		asm.usage = *usage
	}
	asm.finish = finish
	msg := protocol.Message{Role: protocol.RoleAssistant}
	if asm.text.Len() > 0 {
		msg.Content = append(msg.Content, protocol.ContentBlock{Type: protocol.ContentText, Text: asm.text.String()})
	}
	for _, c := range asm.rawCands {
		msg.ToolCalls = append(msg.ToolCalls, protocol.ToolCall{ID: c.ID, Name: c.Name, Arguments: c.Arguments})
	}
	return &protocol.Response{ID: ir.ID, Model: g.profile.ID, CreatedAt: time.Now(), Message: msg, Finish: finish, Usage: asm.usage}, nil
}

func (g *Gateway) nonstreamCommit(w http.ResponseWriter, cc *chatContext, resp *protocol.Response, outcome reliability.Outcome, tx *reliability.Transaction, sessionID string, inferred bool, path string, backendStart, backendEnd time.Time) {
	final := &protocol.Response{
		ID: resp.ID, Model: g.profile.ID, CreatedAt: resp.CreatedAt,
		Message: resp.Message, Finish: resp.Finish, Usage: resp.Usage,
	}
	final.Message.ToolCalls = nil
	used := map[string]bool{}
	for _, c := range outcome.Calls {
		id := c.ID
		if id == "" || used[id] {
			id = newCallID()
		}
		used[id] = true
		final.Message.ToolCalls = append(final.Message.ToolCalls, protocol.ToolCall{ID: id, Name: c.Name, Arguments: c.Arguments})
	}
	if len(final.Message.ToolCalls) > 0 {
		final.Finish = protocol.FinishToolCalls
		if resp.Finish == protocol.FinishLength || resp.Finish == protocol.FinishContent {
			final.Finish = resp.Finish
		}
	}
	if final.CreatedAt.IsZero() {
		final.CreatedAt = time.Now()
	}
	source := final.Usage.Source
	if source == "" {
		source = "unknown"
	}
	w.Header().Set("X-Baton-Usage-Source", source)
	if source == "backend" {
		w.Header().Set("X-Baton-Usage-Measured", "true")
	} else {
		w.Header().Set("X-Baton-Usage-Measured", "false")
	}
	tx.Commit(len(final.Message.ToolCalls))
	tx.MarkCallsDelivered(len(final.Message.ToolCalls))
	g.metrics.Observe("baton_request_duration_ms", float64(time.Since(cc.start).Microseconds())/1000.0, telemetry.Labels{"mode": g.cfg.Reliability.Mode})
	g.recordOverhead(cc, backendStart, backendEnd)
	if err := cc.adapterOr().encode(w, final); err != nil {
		g.log.Warn("response write failed", "error", err.Error(), "request_id", cc.reqID)
	}
	g.finishTurn(cc, sessionID, inferred, tx, &assembly{finish: final.Finish, usage: final.Usage}, outcome, path, nil)
}

var _ = strings.TrimSpace
var _ = model.ToolSpec{}
var _ = schema.Schema{}

// setRepairHeader lists the repair kinds applied to the delivered tool calls
// (e.g. "double_escaped_string_breaks,coerce_string_to_integer"), so a
// client or harness can see which policy changed the model output. Kinds
// only; never argument content.
func setRepairHeader(w http.ResponseWriter, o reliability.Outcome) {
	if !o.Repaired {
		return
	}
	seen := map[string]bool{}
	var kinds []string
	for _, r := range o.Repairs {
		if !seen[r.Kind] {
			seen[r.Kind] = true
			kinds = append(kinds, r.Kind)
		}
	}
	if len(kinds) > 0 {
		w.Header().Set("X-Baton-Repairs", strings.Join(kinds, ","))
	}
}
