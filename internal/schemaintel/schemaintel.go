// Package schemaintel implements Model-Aware Schema Intelligence (MASI): a
// small, deterministic, evidence-scoped change to the model-facing copy of an
// OpenAI Chat request's tool schemas.
//
// Two schemas exist for every tool:
//
//   - the authoritative validation schema: the client's original tool contract,
//     parsed into the request IR and compiled by the reliability package. It is
//     never modified here.
//   - the model-facing generation schema: the bytes forwarded upstream. A
//     profile may change these bytes, and only these bytes.
//
// The only transformation implemented is the removal of
// additionalProperties:false from the root of each tool's parameters object,
// for one explicitly enabled model-runtime profile. Every generated call is
// still validated against the original schema before delivery, and Apply
// refuses to transform a tool unless the compiled validator is known to
// enforce the removed keyword itself.
package schemaintel

import (
	"bytes"
	"fmt"
	"sort"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

// Mode is the operator-selected activation mode.
const (
	ModeOff          = "off"
	ModeExperimental = "experimental"
	// ModeRecover sends the original request unchanged and applies the
	// profile only to one regeneration, when the model's first response
	// carries the profile's failure signature (Phase 13.7).
	ModeRecover = "recover"
	// ModeAuto is reserved for promoted profiles. No profile is promoted, so
	// configuration rejects it.
	ModeAuto = "auto"
)

// TransformDropRootAdditionalFalse removes additionalProperties:false from the
// root object of each tool's parameters. Classification C: generation-schema
// relaxation with original-contract enforcement.
const TransformDropRootAdditionalFalse = "drop_root_additional_properties_false"

// ClassRelaxationEnforced marks a transformation whose model-facing schema
// accepts a superset of the original instances while the gateway keeps
// enforcing the original schema.
const ClassRelaxationEnforced = "generation_relaxation_with_original_enforcement"

// Runtime is the model-runtime identity a profile was evidenced on. Baton
// cannot observe most of it on the wire, so the operator must declare it and
// the declaration must match exactly.
type Runtime struct {
	ModelProfileID     string // Baton model profile id
	ChatTemplateSHA256 string // pinned template digest in that model profile
	Backend            string
	BackendVersion     string
	ToolParser         string
	Protocol           string // upstream protocol
}

// Profile is one immutable, evidence-backed generation profile.
type Profile struct {
	ID             string
	Version        int
	Runtime        Runtime
	Transform      string
	Classification string
	Status         string // experimental | promoted
	Evidence       []string
}

var registry = []Profile{{
	ID:      "qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false",
	Version: 1,
	Runtime: Runtime{
		ModelProfileID:     "qwen2.5-7b-instruct-awq",
		ChatTemplateSHA256: "cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f",
		Backend:            "vllm",
		BackendVersion:     "0.10.2",
		ToolParser:         "hermes",
		Protocol:           "openai_chat",
	},
	Transform:      TransformDropRootAdditionalFalse,
	Classification: ClassRelaxationEnforced,
	Status:         "experimental",
	Evidence: []string{
		"reports/phase9/evidence/gpu_causal/causal_finding.json",
		"reports/phase10/01_PHASE9_CAUSAL_EVIDENCE_RECONCILIATION.md",
	},
}}

// Lookup returns a copy of a registered profile.
func Lookup(id string) (Profile, bool) {
	for _, p := range registry {
		if p.ID == id {
			p.Evidence = append([]string(nil), p.Evidence...)
			return p, true
		}
	}
	return Profile{}, false
}

// IDs lists registered profile ids.
func IDs() []string {
	out := make([]string, 0, len(registry))
	for _, p := range registry {
		out = append(out, p.ID)
	}
	sort.Strings(out)
	return out
}

// Abstention reasons. They are a closed set so they can be metric labels.
const (
	ReasonNone                 = ""
	ReasonNotPassthrough       = "not_passthrough_path"
	ReasonParse                = "request_parse"
	ReasonUnverifiedField      = "unverified_request_field"
	ReasonToolChoice           = "tool_choice_not_auto"
	ReasonStrict               = "strict_requested"
	ReasonToolType             = "unsupported_tool_type"
	ReasonSchemaLocation       = "unsupported_schema_location"
	ReasonValidationIncomplete = "validation_incomplete"
	ReasonSelfCheck            = "self_check_failed"
	ReasonNoApplicableLocation = "no_applicable_location"
	ReasonNoTools              = "no_tools"
)

// Decision records what Apply did. It holds no schema or argument content.
type Decision struct {
	ProfileID        string
	Applied          bool
	Reason           string // abstention reason, or no_applicable_location
	Detail           string // bounded diagnostic (e.g. offending field name); never a value
	ToolsTransformed int
	BytesRemoved     int
}

// verifiedTopLevel lists request fields the profile's evidence covers or that
// cannot change prompt rendering or decoding constraints on this runtime.
// Anything else (response_format, chat_template*, guided_*, structured_outputs,
// logit_bias, ...) is an unverified interaction and makes Apply abstain.
var verifiedTopLevel = map[string]bool{
	"model": true, "messages": true, "tools": true, "tool_choice": true,
	"stream": true, "stream_options": true, "temperature": true, "top_p": true,
	"max_tokens": true, "max_completion_tokens": true, "seed": true, "stop": true,
	"n": true, "parallel_tool_calls": true, "user": true,
	"presence_penalty": true, "frequency_penalty": true,
}

type span struct{ start, end int }

// Apply returns the model-facing request body for an OpenAI Chat request.
//
// body is the client's original request bytes; it is never modified. compiled
// maps tool names to the schemas compiled from the same request's original
// tool contracts. When Apply abstains or finds nothing to change it returns
// body itself. When it applies, it returns a new slice that differs from body
// only by the removed members, verified by re-decoding.
func Apply(p *Profile, body []byte, compiled map[string]*schema.Schema) ([]byte, Decision) {
	d := Decision{ProfileID: p.ID}
	abstain := func(reason, detail string) ([]byte, Decision) {
		d.Reason, d.Detail = reason, detail
		return body, d
	}
	if p.Transform != TransformDropRootAdditionalFalse {
		return abstain(ReasonSchemaLocation, "unknown transform")
	}
	root, err := parser.DecodeStrict(body, 128)
	if err != nil || root.Kind != parser.VObject {
		return abstain(ReasonParse, "")
	}
	var tools *parser.Value
	for _, m := range root.Obj {
		if !verifiedTopLevel[m.Key] {
			return abstain(ReasonUnverifiedField, boundedName(m.Key))
		}
		switch m.Key {
		case "tools":
			tools = m.Value
		case "tool_choice":
			if m.Value.Kind != parser.VString || m.Value.Str != "auto" {
				return abstain(ReasonToolChoice, "")
			}
		}
	}
	if tools == nil || tools.Kind != parser.VArray || len(tools.Arr) == 0 {
		return abstain(ReasonNoTools, "")
	}

	var spans []span
	var removedPaths []string
	for i, t := range tools.Arr {
		if t.Kind != parser.VObject {
			return abstain(ReasonToolType, "")
		}
		typ, fn := member(t, "type"), member(t, "function")
		if typ == nil || typ.Kind != parser.VString || typ.Str != "function" || fn == nil || fn.Kind != parser.VObject {
			return abstain(ReasonToolType, "")
		}
		if s := member(fn, "strict"); s != nil && !(s.Kind == parser.VBool && !s.Bool) {
			return abstain(ReasonStrict, "")
		}
		name := member(fn, "name")
		params := member(fn, "parameters")
		if params == nil {
			continue
		}
		if params.Kind != parser.VObject {
			return abstain(ReasonSchemaLocation, "")
		}
		idx := -1
		for j, m := range params.Obj {
			if m.Key == "additionalProperties" && m.Value.Kind == parser.VBool && !m.Value.Bool {
				idx = j
				break
			}
		}
		if idx < 0 {
			continue
		}
		pt := member(params, "type")
		if pt == nil || pt.Kind != parser.VString || pt.Str != "object" {
			return abstain(ReasonSchemaLocation, "")
		}
		// Completeness gate: the original schema must compile without any
		// unenforced keyword, and the validator must itself reject unknown
		// top-level properties. Otherwise removing the keyword from the
		// model-facing copy would leave nothing enforcing it.
		if name == nil || name.Kind != parser.VString {
			return abstain(ReasonValidationIncomplete, "")
		}
		sc, ok := compiled[name.Str]
		if !ok || sc == nil || len(sc.Warnings) > 0 || !sc.RootRejectsAdditionalProperties() {
			return abstain(ReasonValidationIncomplete, "")
		}
		sp, ok := memberSpan(body, params, idx)
		if !ok {
			return abstain(ReasonSelfCheck, "")
		}
		spans = append(spans, sp)
		removedPaths = append(removedPaths, fmt.Sprintf("tools[%d].function.parameters.additionalProperties", i))
	}
	if len(spans) == 0 {
		d.Reason = ReasonNoApplicableLocation
		return body, d
	}

	out := make([]byte, 0, len(body))
	prev := 0
	sort.Slice(spans, func(a, b int) bool { return spans[a].start < spans[b].start })
	for _, s := range spans {
		out = append(out, body[prev:s.start]...)
		prev = s.end
	}
	out = append(out, body[prev:]...)

	// Self-check: the new body must decode strictly and equal the original
	// tree with exactly the recorded members removed.
	after, err := parser.DecodeStrict(out, 128)
	if err != nil || !equalExcept(root, after, "", setOf(removedPaths)) {
		return abstain(ReasonSelfCheck, "")
	}
	d.Applied = true
	d.ToolsTransformed = len(spans)
	d.BytesRemoved = len(body) - len(out)
	return out, d
}

func member(obj *parser.Value, key string) *parser.Value {
	for _, m := range obj.Obj {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

// memberSpan returns the byte span that removes member idx (key, colon, value
// and one separating comma) from object obj in body.
func memberSpan(body []byte, obj *parser.Value, idx int) (span, bool) {
	ms := obj.Obj
	if obj.Start < 0 || obj.End > len(body) || body[obj.Start] != '{' || body[obj.End-1] != '}' {
		return span{}, false
	}
	if idx > 0 {
		// From the end of the previous value: removes `, "key": value`.
		return span{ms[idx-1].Value.End, ms[idx].Value.End}, true
	}
	if len(ms) == 1 {
		return span{obj.Start + 1, obj.End - 1}, true
	}
	// First of several: remove from after '{' through the following comma.
	j := ms[0].Value.End
	for j < len(body) && isSpace(body[j]) {
		j++
	}
	if j >= len(body) || body[j] != ',' {
		return span{}, false
	}
	return span{obj.Start + 1, j + 1}, true
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func setOf(paths []string) map[string]bool {
	m := make(map[string]bool, len(paths))
	for _, p := range paths {
		m[p] = true
	}
	return m
}

// equalExcept compares two decoded trees, ignoring object members whose
// path is in skip (present only in a). Member order must match.
func equalExcept(a, b *parser.Value, path string, skip map[string]bool) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case parser.VObject:
		j := 0
		for _, m := range a.Obj {
			p := m.Key
			if path != "" {
				p = path + "." + m.Key
			}
			if skip[p] {
				continue
			}
			if j >= len(b.Obj) || b.Obj[j].Key != m.Key || !equalExcept(m.Value, b.Obj[j].Value, p, skip) {
				return false
			}
			j++
		}
		return j == len(b.Obj)
	case parser.VArray:
		if len(a.Arr) != len(b.Arr) {
			return false
		}
		for i := range a.Arr {
			if !equalExcept(a.Arr[i], b.Arr[i], fmt.Sprintf("%s[%d]", path, i), skip) {
				return false
			}
		}
		return true
	default:
		return bytes.Equal(a.Raw, b.Raw)
	}
}

// boundedName keeps a client-chosen field name usable as diagnostic detail
// without letting it carry unbounded content.
func boundedName(s string) string {
	const max = 64
	if len(s) > max {
		return s[:max]
	}
	return s
}
