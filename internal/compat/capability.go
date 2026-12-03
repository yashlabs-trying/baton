package compat

import (
	"fmt"
	"strings"
)

// CapabilityPolicy controls requests for models that are absent from the
// compiled capability table. Unknown open-weight models are common on
// self-hosted endpoints, so the default is allow.
type CapabilityPolicy string

const (
	// PolicyAllowUnknown permits an unknown model and records Known=false.
	PolicyAllowUnknown CapabilityPolicy = "allow_unknown"
	// PolicyStrict rejects any model absent from the compiled table.
	PolicyStrict CapabilityPolicy = "strict"
)

// CapabilityReport is evidence about the model capability decision. Known is
// false when the model is not in the compiled table.
type CapabilityReport struct {
	Model    string
	Known    bool
	Policy   CapabilityPolicy
	Rejected []string
}

// LookupModelCapability finds metadata for a model id. Provider prefixes such
// as "openai/gpt-4o" are stripped only for lookup; the original id is kept for
// the request.
func LookupModelCapability(model string) (Capability, bool) {
	if c, ok := modelCapabilities[model]; ok {
		return c, true
	}
	if i := strings.LastIndexByte(model, '/'); i >= 0 && i+1 < len(model) {
		if c, ok := modelCapabilities[model[i+1:]]; ok {
			return c, true
		}
	}
	return Capability{}, false
}

// CapabilityRequest is the semantic surface that must be verified against
// metadata. Callers populate only fields the client actually requested.
type CapabilityRequest struct {
	Model             string
	Tools             bool
	ToolChoice        bool
	ParallelToolCalls bool
	ResponseSchema    bool
	Vision            bool
	Reasoning         bool
	AudioInput        bool
	AudioOutput       bool
	SystemMessages    bool
	NativeStreaming   bool
	PromptCaching     bool
	WebSearch         bool
	AssistantPrefill  bool
	PDFInput          bool
}

type capFlag struct {
	name  string
	sup   uint32
	rej   uint32
	field *bool
}

func flags(r *CapabilityRequest) []capFlag {
	return []capFlag{
		{"function_calling", CapFunctionCalling, NoFunctionCalling, &r.Tools},
		{"tool_choice", CapToolChoice, NoToolChoice, &r.ToolChoice},
		{"parallel_function_calling", CapParallelFunctionCalling, NoParallelFunctionCalling, &r.ParallelToolCalls},
		{"response_schema", CapResponseSchema, NoResponseSchema, &r.ResponseSchema},
		{"vision", CapVision, NoVision, &r.Vision},
		{"reasoning", CapReasoning, NoReasoning, &r.Reasoning},
		{"audio_input", CapAudioInput, NoAudioInput, &r.AudioInput},
		{"audio_output", CapAudioOutput, NoAudioOutput, &r.AudioOutput},
		{"system_messages", CapSystemMessages, NoSystemMessages, &r.SystemMessages},
		{"native_streaming", CapNativeStreaming, 0, &r.NativeStreaming},
		{"prompt_caching", CapPromptCaching, NoPromptCaching, &r.PromptCaching},
		{"web_search", CapWebSearch, NoWebSearch, &r.WebSearch},
		{"assistant_prefill", CapAssistantPrefill, NoAssistantPrefill, &r.AssistantPrefill},
		{"pdf_input", CapPdfInput, 0, &r.PDFInput},
	}
}

// CheckCapabilities validates requested semantics against reliable metadata.
// It never silently drops a semantic parameter. A known model that rejects a
// requested feature returns ErrUnsupported; an unknown model is gated by policy.
func CheckCapabilities(req CapabilityRequest, policy CapabilityPolicy) (CapabilityReport, error) {
	if policy == "" {
		policy = PolicyAllowUnknown
	}
	rep := CapabilityReport{Model: req.Model, Policy: policy}
	cap, known := LookupModelCapability(req.Model)
	rep.Known = known
	if !known {
		if policy == PolicyStrict {
			return rep, fmt.Errorf("%w: model %q has no capability metadata (strict policy)", ErrUnsupported, req.Model)
		}
		return rep, nil
	}
	var missing []string
	for _, f := range flags(&req) {
		if !*f.field {
			continue
		}
		if f.rej != 0 && cap.Rejects&f.rej != 0 {
			missing = append(missing, f.name)
			continue
		}
		_ = f.sup // presence in Supports is metadata, not an enforcement gate
	}
	if len(missing) > 0 {
		rep.Rejected = missing
		return rep, fmt.Errorf("%w: model %q rejects %s", ErrUnsupported, req.Model, strings.Join(missing, ", "))
	}
	return rep, nil
}

// ModelLimits returns the compiled token limits, if known.
func ModelLimits(model string) (maxInput, maxOutput int32, ok bool) {
	c, known := LookupModelCapability(model)
	if !known {
		return 0, 0, false
	}
	return c.MaxInput, c.MaxOutput, true
}
