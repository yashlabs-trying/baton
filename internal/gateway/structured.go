package gateway

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// Structured-output contracts: the client's response_format is forwarded to
// the backend (which applies its native constrained decoding) and the client's
// original schema stays authoritative for validation here.

const (
	codeResponseFormatViolation = "response_format_violation"
	codeUnenforceableSchema     = "unenforceable_schema"
)

func summarizeList(xs []string, n int) string {
	if len(xs) <= n {
		return strings.Join(xs, "; ")
	}
	return strings.Join(xs[:n], "; ") + fmt.Sprintf("; and %d more", len(xs)-n)
}

func jsonResponseFormat(ir *protocol.Request) *protocol.ResponseFormat {
	rf := ir.ResponseFormat
	if rf == nil || (rf.Mode != protocol.ResponseFormatJSONObject && rf.Mode != protocol.ResponseFormatJSONSchema) {
		return nil
	}
	return rf
}

func (g *Gateway) responseValidation() string {
	if v := g.cfg.Generation.Validation; v != "" {
		return v
	}
	return "observe"
}

// checkStructuredEligibility refuses explicit structured-output requests that
// the selected backend cannot honor, instead of silently dropping them.
func (g *Gateway) checkStructuredEligibility(ir *protocol.Request, b backend.Backend) *protocol.StreamError {
	rf := jsonResponseFormat(ir)
	if rf == nil {
		return nil
	}
	fwd, ok := b.(rawBodyForwarder)
	verbatim := ok && fwd.ForwardsRawBody(ir)
	if !b.Capabilities().StructuredOutput && !verbatim {
		return &protocol.StreamError{Code: "unsupported_capability",
			Message: fmt.Sprintf("backend %q does not declare structured_output; response_format %s cannot be enforced and is not dropped silently", b.Name(), rf.Mode)}
	}
	toolsActive := len(ir.Tools) > 0 && (ir.ToolChoice == nil || ir.ToolChoice.Mode != protocol.ToolChoiceNone)
	// The runtime declaration describes the primary backend block only; a
	// routed provider or another backend is never subject to it.
	if g.cfg.Generation.Runtime == "vllm-0.10" && toolsActive && b.Name() == g.cfg.Backend.Name {
		return &protocol.StreamError{Code: "unsupported_capability",
			Message: "vLLM 0.10 applies one guided-decoding constraint per request: with tools, response_format is overridden by the tool schema (required/named) or makes tool calls unreachable (auto)"}
	}
	// Only enforce mode must be able to check the schema; observe and off
	// forward any schema the client sends, as before. Enforce promises that
	// a delivered response satisfies the complete original contract, so a
	// schema with mandatory semantics the validator cannot check is refused
	// before any inference is dispatched.
	if rf.Mode == protocol.ResponseFormatJSONSchema && g.responseValidation() == "enforce" {
		s, err := schema.Compile(rf.Schema)
		if err != nil {
			return &protocol.StreamError{Code: "invalid_schema", Message: "response_format.json_schema.schema: " + err.Error()}
		}
		if len(s.Unenforced) > 0 {
			return &protocol.StreamError{Code: codeUnenforceableSchema,
				Message: "response_format_validation=enforce cannot verify this schema: " + summarizeList(s.Unenforced, 3)}
		}
	}
	return nil
}

// Validation results, reported in X-Baton-Response-Validation.
const (
	rfValid       = "valid"
	rfInvalid     = "invalid"
	rfPartial     = "partially_verified" // passed every enforced keyword; the schema has unenforced mandatory semantics
	rfNotJSON     = "not_json"
	rfNoSchema    = "unsupported_schema" // the validator cannot compile the client schema
	rfUnavailable = "unavailable"        // observe mode on a stream: bytes were forwarded before completion
)

// validateResponseFormat checks text against the original contract.
func validateResponseFormat(rf *protocol.ResponseFormat, text string) (string, string) {
	v, err := parser.DecodeStrict([]byte(text), 128)
	if err != nil {
		return rfNotJSON, "content is not a single strict JSON value: " + err.Error()
	}
	if rf.Mode == protocol.ResponseFormatJSONObject {
		if v.Kind != parser.VObject {
			return rfInvalid, "json_object requires a JSON object"
		}
		return rfValid, ""
	}
	s, err := schema.Compile(rf.Schema)
	if err != nil {
		return rfNoSchema, "schema: " + err.Error()
	}
	if vs := s.Validate(v); len(vs) > 0 {
		return rfInvalid, schema.Summary(vs)
	}
	if len(s.Unenforced) > 0 {
		return rfPartial, "not enforced: " + summarizeList(s.Unenforced, 3)
	}
	return rfValid, ""
}

// responseFormatOutcome validates final content. In enforce mode a failure
// becomes a non-regenerable outcome; otherwise ok is always true.
func (g *Gateway) responseFormatOutcome(ir *protocol.Request, text string) (result string, out reliability.Outcome, ok bool) {
	rf := jsonResponseFormat(ir)
	mode := g.responseValidation()
	if rf == nil || mode == "off" {
		return "", reliability.Outcome{AllValid: true}, true
	}
	result, detail := validateResponseFormat(rf, text)
	g.metrics.Inc("baton_response_format_validation_total", telemetry.Labels{"result": result, "mode": mode})
	// Enforce accepts only a complete, successful verification.
	if mode == "enforce" && result != rfValid {
		return result, reliability.Outcome{AllValid: false, Code: codeResponseFormatViolation, Message: detail}, false
	}
	return result, reliability.Outcome{AllValid: true}, true
}

func setResponseValidationHeader(w http.ResponseWriter, result string) {
	if result != "" {
		w.Header().Set("X-Baton-Response-Validation", result)
	}
}
