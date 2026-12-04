// Package reliability implements schema validation, bounded repair, and the
// transactional commit rules for model-generated tool calls.
package reliability

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

// ToolSet is the compiled set of tools declared by the client.
type ToolSet struct {
	ByName   map[string]*schema.Schema
	Tools    map[string]protocol.Tool
	Warnings []string
}

// BuildToolSet compiles every tool's parameters. Empty parameters are treated
// as an unconstrained object, matching the OpenAI schema default.
func BuildToolSet(tools []protocol.Tool) (*ToolSet, error) {
	return buildToolSet(tools, func(raw []byte) (*schema.Schema, error) { return schema.Compile(raw) })
}

func buildToolSet(tools []protocol.Tool, compile func([]byte) (*schema.Schema, error)) (*ToolSet, error) {
	ts := &ToolSet{ByName: map[string]*schema.Schema{}, Tools: map[string]protocol.Tool{}}
	for _, t := range tools {
		if t.Name == "" {
			return nil, fmt.Errorf("tool with empty name")
		}
		if _, dup := ts.ByName[t.Name]; dup {
			return nil, fmt.Errorf("duplicate tool name %q", t.Name)
		}
		raw := t.Parameters
		if len(raw) == 0 {
			raw = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		sc, err := compile(raw)
		if err != nil {
			return nil, fmt.Errorf("tool %q schema: %w", t.Name, err)
		}
		ts.ByName[t.Name] = sc
		ts.Tools[t.Name] = t
		ts.Warnings = append(ts.Warnings, sc.Warnings...)
	}
	return ts, nil
}

// Candidate is a tool call proposed by a backend or raw parser.
type Candidate struct {
	Index     int
	ID        string
	Name      string
	Arguments []byte
	Envelope  []byte
	Source    string
	// Repairs performed before schema validation (for example a deterministic
	// envelope conversion). They are recorded, never hidden.
	Repairs []parser.RepairRecord
}

// CallResult is the validation verdict for one candidate.
type CallResult struct {
	Index      int                   `json:"index"`
	ID         string                `json:"id,omitempty"`
	Name       string                `json:"name,omitempty"`
	Arguments  []byte                `json:"-"`
	Valid      bool                  `json:"valid"`
	Code       string                `json:"code,omitempty"`
	Detail     string                `json:"detail,omitempty"`
	Violations []schema.Violation    `json:"violations,omitempty"`
	Repairs    []parser.RepairRecord `json:"repairs,omitempty"`
	Repaired   bool                  `json:"repaired,omitempty"`
	// SemanticUnverified is always true: schema validity does not prove that
	// the call matches the agent's intent or the task state.
	SemanticUnverified bool `json:"semantic_unverified"`
}

// Outcome aggregates validation across a batch.
type Outcome struct {
	Calls    []CallResult          `json:"calls"`
	AllValid bool                  `json:"all_valid"`
	Code     string                `json:"code,omitempty"`
	Message  string                `json:"message,omitempty"`
	Repairs  []parser.RepairRecord `json:"repairs,omitempty"`
	Repaired bool                  `json:"repaired,omitempty"`
	Details  json.RawMessage       `json:"details,omitempty"`
}

// Policy controls deterministic repair.
type Policy struct {
	Repair parser.RepairOptions
	// DoubleEscape is nil unless the deployment explicitly enables the
	// tool/field-scoped double-escaped break correction.
	DoubleEscape *DoubleEscapePolicy
	// Coerce is nil unless the deployment enables R3 schema-guided coercion
	// (lossless type and enum fixes on JSON that parses but fails the schema).
	Coerce *CoercePolicy
}

// DefaultPolicy is conservative: structure-only repair.
func DefaultPolicy() Policy {
	return Policy{Repair: parser.DefaultRepairOptions()}
}

// ValidateCalls applies R0 (pass), R1 (deterministic repair), and R2
// (unambiguous alternative parse) to each candidate, then validates against
// the client's tool schemas, and, when enabled, R3 (lossless schema-guided
// coercion) to calls that parse but fail the schema. It never changes the
// tool name or invents an argument value.
func ValidateCalls(cands []Candidate, ts *ToolSet, pol Policy) Outcome {
	out := Outcome{AllValid: true}
	if len(cands) == 0 {
		out.AllValid = false
		out.Code = "no_calls"
		out.Message = "no tool calls were produced"
		return out
	}
	for _, c := range cands {
		r := validateOne(c, ts, pol)
		out.Calls = append(out.Calls, r)
		out.Repairs = append(out.Repairs, r.Repairs...)
		if r.Repaired {
			out.Repaired = true
		}
		if !r.Valid && out.AllValid {
			out.AllValid = false
			out.Code = r.Code
			out.Message = r.Detail
		}
	}
	if !out.AllValid {
		// Details carry machine-readable evidence without prompt content.
		details := struct {
			Calls []CallResult `json:"calls"`
		}{Calls: out.Calls}
		out.Details, _ = json.Marshal(details)
	}
	return out
}

func validateOne(c Candidate, ts *ToolSet, pol Policy) CallResult {
	r := CallResult{
		Index: c.Index, ID: c.ID, Name: c.Name,
		Arguments:          append([]byte(nil), c.Arguments...),
		SemanticUnverified: true,
		Repairs:            append([]parser.RepairRecord(nil), c.Repairs...),
		Repaired:           len(c.Repairs) > 0,
	}
	if strings.TrimSpace(c.Name) == "" {
		r.Code = "missing_tool_name"
		r.Detail = "tool call has no name"
		return r
	}
	sc, ok := ts.ByName[c.Name]
	if !ok {
		r.Code = "unknown_tool"
		r.Detail = fmt.Sprintf("tool %q is not declared in the request", c.Name)
		return r
	}
	args := c.Arguments
	if len(args) == 0 {
		r.Code = "missing_arguments"
		r.Detail = "tool call has no arguments"
		return r
	}

	// R2: an arguments value emitted as a JSON string is unambiguous; decode
	// exactly once and revalidate.
	if inner, ok := parser.R2DecodeDoubleEncoded(args); ok {
		rec := parser.RepairRecord{Level: parser.R2AlternativeParse, Kind: "decode_double_encoded_arguments", BeforeLen: len(args), AfterLen: len(inner)}
		r.Repairs = append(r.Repairs, rec)
		r.Repaired = true
		args = inner
	}

	// Opt-in, tool/field-scoped correction for literal backslash-n content.
	if out, rec, ok := repairDoubleEscaped(c.Name, args, pol.DoubleEscape); ok {
		r.Repairs = append(r.Repairs, *rec)
		r.Repaired = true
		args = out
	}

	if _, err := parser.DecodeStrict(args, 64); err != nil {
		// Order: unambiguous Python-literal conversion first, then R1
		// structural repair. Both are revalidated; neither invents values.
		if conv, recs, ok := parser.ConvertPythonLiterals(args, 64); ok {
			args2 := conv
			if _, err2 := parser.DecodeStrict(args2, 64); err2 != nil {
				r.Code = scanCode(err2)
				r.Detail = err2.Error()
				r.Repairs = append(r.Repairs, recs...)
				return r
			}
			r.Repairs = append(r.Repairs, recs...)
			r.Repaired = true
			args = args2
		} else {
			// R1 only when the bytes are structurally broken. Schema failures on
			// already-valid JSON are not repairable here.
			rep := parser.RepairArguments(args, pol.Repair)
			if !rep.Changed {
				r.Code = scanCode(err)
				r.Detail = err.Error()
				return r
			}
			args2 := rep.Output
			if _, err2 := parser.DecodeStrict(args2, 64); err2 != nil {
				r.Code = scanCode(err2)
				r.Detail = err2.Error()
				r.Repairs = append(r.Repairs, rep.Records...)
				return r
			}
			r.Repairs = append(r.Repairs, rep.Records...)
			r.Repaired = true
			args = args2
		}
	}

	violations, err := sc.ValidateJSON(args)
	if err != nil {
		r.Code = "invalid_arguments_json"
		r.Detail = err.Error()
		return r
	}
	if len(violations) > 0 && pol.Coerce != nil {
		if out, recs, ok := coerceToSchema(c.Name, args, ts.Tools[c.Name].Parameters, sc, violations, pol.Coerce); ok {
			r.Repairs = append(r.Repairs, recs...)
			r.Repaired = true
			r.Arguments = out
			r.Valid = true
			return r
		}
	}
	if len(violations) > 0 {
		sortViolations(violations)
		r.Code = "schema_invalid"
		r.Violations = violations
		r.Detail = schema.Summary(violations)
		r.Arguments = args
		return r
	}
	if r.Repaired && len(sc.Unenforced) > 0 {
		// Repairs rewrite model output and are safe only because the result
		// is revalidated. This tool's schema has semantics the validator does
		// not enforce, so a repaired call cannot be shown to satisfy the
		// original contract; reject it instead of delivering it as verified.
		// Unrepaired calls keep the transparent behavior.
		r.Code = "repair_unverifiable"
		r.Detail = "repaired arguments cannot be fully verified: schema has unenforced semantics"
		r.Arguments = args
		return r
	}
	r.Arguments = args
	r.Valid = true
	return r
}

func sortViolations(v []schema.Violation) {
	sort.SliceStable(v, func(i, j int) bool {
		if v[i].Path == v[j].Path {
			return v[i].Code < v[j].Code
		}
		return v[i].Path < v[j].Path
	})
}

func scanCode(err error) string {
	if se, ok := err.(*parser.ScanError); ok {
		return se.Code
	}
	return "invalid_arguments_json"
}
