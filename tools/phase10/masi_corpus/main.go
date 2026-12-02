// Command masi_corpus runs the Composio tool-schema corpus through the Phase 10
// MASI profile, the authoritative validator, and a Gemini reclassification of
// the Phase 8/9 strict-rejection set. It makes no network calls.
//
//	go run ./tools/phase10/masi_corpus reports/live-qualification-round1/evidence/tool_schema_corpus.jsonl > out.json
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
)

type rec struct {
	Slug            string          `json:"slug"`
	InputParameters json.RawMessage `json:"input_parameters"`
}

var geminiUnsupported = map[string]bool{
	"oneOf": true, "anyOf": true, "allOf": true, "not": true,
	"$ref": true, "$defs": true, "definitions": true,
	"additionalProperties": true, "patternProperties": true,
	"dependentSchemas": true, "if": true, "then": true, "else": true,
}

// keywordUse records unsupported keywords used as schema keywords (not as
// property names) and how additionalProperties / anyOf are used.
type keywordUse struct {
	Keywords        map[string]int
	PropertyNameHit map[string]int // unsupported word appearing only as a property name
	APFalse         int
	APTrue          int
	APSchema        int
	APFalseRoot     bool
	AnyOfNullable   int // anyOf of exactly [X, {"type":"null"}]
	AnyOfOther      int
}

func scan(v any, inProps bool, depth int, k *keywordUse, root bool) {
	switch t := v.(type) {
	case map[string]any:
		for key, c := range t {
			if inProps {
				// key is a property name; its value is a schema.
				if geminiUnsupported[key] {
					k.PropertyNameHit[key]++
				}
				scan(c, false, depth+1, k, false)
				continue
			}
			if geminiUnsupported[key] {
				k.Keywords[key]++
			}
			switch key {
			case "properties", "$defs", "definitions", "patternProperties", "dependentSchemas":
				scan(c, true, depth+1, k, false)
				continue
			case "additionalProperties":
				switch a := c.(type) {
				case bool:
					if a {
						k.APTrue++
					} else {
						k.APFalse++
						if root {
							k.APFalseRoot = true
						}
					}
				default:
					k.APSchema++
				}
			case "anyOf":
				if arr, ok := c.([]any); ok && len(arr) == 2 && (isNull(arr[0]) != isNull(arr[1])) {
					k.AnyOfNullable++
				} else {
					k.AnyOfOther++
				}
			case "enum", "const", "default", "examples", "example":
				continue // data, not schemas
			}
			scan(c, false, depth+1, k, false)
		}
	case []any:
		for _, c := range t {
			scan(c, false, depth+1, k, false)
		}
	}
}

func isNull(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if t, ok := m["type"].(string); ok && t == "null" && len(m) <= 2 {
		return true
	}
	return false
}

var toolNameRe = regexp.MustCompile(`[^A-Za-z0-9_-]`)

type result struct {
	Slug              string   `json:"slug"`
	SchemaSHA256      string   `json:"schema_sha256"`
	Bytes             int      `json:"bytes"`
	CompileOK         bool     `json:"compile_ok"`
	CompileError      string   `json:"compile_error,omitempty"`
	UnenforcedKeyword []string `json:"unenforced_keywords,omitempty"`
	RootAPFalse       bool     `json:"root_additional_properties_false"`
	MASIApplied       bool     `json:"masi_applied"`
	MASIReason        string   `json:"masi_reason,omitempty"`
	MASIBytesRemoved  int      `json:"masi_bytes_removed,omitempty"`
	MASIApplyNs       int64    `json:"masi_apply_ns"`
	CompileNs         int64    `json:"compile_ns"`
	InGeminiSubset    bool     `json:"in_gemini_subset"`
	GeminiRejected    bool     `json:"gemini_rejected,omitempty"`
	GeminiPath        string   `json:"gemini_path,omitempty"`
}

var kwRe = regexp.MustCompile(`unsupported keyword "([^"]+)"`)

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	cat, err := compat.NewCatalog()
	if err != nil {
		panic(err)
	}
	gp, _ := cat.Registry.Get("gemini")
	ce := compat.New(cat.Registry, compat.Options{TrustedIngress: true})
	prof, _ := schemaintel.Lookup(schemaintel.IDs()[0])

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
	seen := map[string]bool{}
	lines, dups, empty := 0, 0, 0
	var out []result
	for sc.Scan() {
		lineNo := lines
		lines++
		var t rec
		if json.Unmarshal(sc.Bytes(), &t) != nil || len(t.InputParameters) == 0 {
			empty++
			continue
		}
		// The Phase 8/9 Gemini audit used the first 1000 corpus lines,
		// duplicates included. Reproduce that subset exactly.
		inSubset := lineNo < 1000
		if seen[t.Slug] && !inSubset {
			dups++
			continue
		}
		dupInSubset := seen[t.Slug]
		seen[t.Slug] = true
		sum := sha256.Sum256(t.InputParameters)
		r := result{Slug: t.Slug, SchemaSHA256: hex.EncodeToString(sum[:8]), Bytes: len(t.InputParameters), InGeminiSubset: inSubset}

		t0 := time.Now()
		s, cerr := schema.Compile(t.InputParameters)
		r.CompileNs = time.Since(t0).Nanoseconds()
		compiled := map[string]*schema.Schema{}
		name := toolNameRe.ReplaceAllString(t.Slug, "_")
		if cerr != nil {
			r.CompileError = cerr.Error()
		} else {
			r.CompileOK = true
			compiled[name] = s
			kws := map[string]bool{}
			for _, w := range s.Warnings {
				if m := kwRe.FindStringSubmatch(w); m != nil {
					kws[m[1]] = true
				}
			}
			for k := range kws {
				r.UnenforcedKeyword = append(r.UnenforcedKeyword, k)
			}
			sort.Strings(r.UnenforcedKeyword)
		}
		var top any
		_ = json.Unmarshal(t.InputParameters, &top)
		ku := &keywordUse{Keywords: map[string]int{}, PropertyNameHit: map[string]int{}}
		scan(top, false, 0, ku, true)
		r.RootAPFalse = ku.APFalseRoot

		body, _ := json.Marshal(map[string]any{
			"model": "qwen2.5-7b-instruct-awq", "messages": []any{map[string]any{"role": "user", "content": "x"}},
			"tool_choice": "auto",
			"tools":       []any{map[string]any{"type": "function", "function": map[string]any{"name": name, "parameters": json.RawMessage(t.InputParameters)}}},
		})
		t1 := time.Now()
		after, d := schemaintel.Apply(&prof, body, compiled)
		r.MASIApplyNs = time.Since(t1).Nanoseconds()
		r.MASIApplied, r.MASIReason = d.Applied, d.Reason
		if d.Applied {
			r.MASIBytesRemoved = len(body) - len(after)
		}

		if inSubset {
			gbody, _ := json.Marshal(map[string]any{"model": "m", "messages": []any{map[string]any{"role": "user", "content": "x"}},
				"tools": []any{map[string]any{"type": "function", "function": map[string]any{"name": t.Slug, "parameters": json.RawMessage(t.InputParameters)}}}})
			_, gerr := ce.Prepare(gp, "gemini-2.0-flash", gbody, &compat.Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
			if gerr != nil && errors.Is(gerr, compat.ErrUnsupported) {
				r.GeminiRejected = true
				r.GeminiPath = classifyGemini(ku, r)
			}
		}
		if dupInSubset {
			r.Slug += "#dup"
		}
		out = append(out, r)
	}
	summary := summarize(out, lines, dups, empty)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	_ = enc.Encode(map[string]any{"summary": summary, "schemas": out})
}

// classifyGemini assigns each strict rejection to the most conservative
// recovery path that could represent it without weakening the contract.
func classifyGemini(k *keywordUse, r result) string {
	if len(k.Keywords) == 0 {
		// Only property names collided with keywords: the schema is
		// representable as-is; the rejection is a false positive.
		return "A_exact_false_positive_property_name"
	}
	only := func(allowed ...string) bool {
		for kw := range k.Keywords {
			ok := false
			for _, a := range allowed {
				if kw == a {
					ok = true
				}
			}
			if !ok {
				return false
			}
		}
		return true
	}
	switch {
	case only("anyOf") && k.AnyOfOther == 0:
		return "B_equivalent_nullable_anyOf"
	case only("additionalProperties") && k.APFalse > 0 && k.APTrue == 0 && k.APSchema == 0 && r.CompileOK && len(r.UnenforcedKeyword) == 0:
		return "C_generation_relaxation_ap_false_fully_validatable"
	case only("additionalProperties", "anyOf") && k.AnyOfOther == 0 && k.APTrue == 0 && k.APSchema == 0 && r.CompileOK && len(r.UnenforcedKeyword) == 0:
		return "B+C_nullable_anyOf_plus_ap_false"
	case only("additionalProperties") && k.APSchema == 0 && k.APFalse == 0:
		return "A_candidate_ap_true_only_needs_live_check"
	default:
		return "unsupported_or_needs_parametersJsonSchema"
	}
}

func summarize(rs []result, lines, dups, empty int) map[string]any {
	s := map[string]any{"corpus_lines": lines, "skipped_duplicate_slugs_outside_subset": dups, "empty_or_unparsable": empty}
	uniq := 0
	compileOK, noWarn, rootAP, applied := 0, 0, 0, 0
	reasons := map[string]int{}
	unenf := map[string]int{}
	gem := map[string]int{}
	gemRejected, gemSubset := 0, 0
	var applyNs, compileNs []int64
	var bytesBefore, bytesRemoved int
	for _, r := range rs {
		if !strings.HasSuffix(r.Slug, "#dup") {
			uniq++
			if r.CompileOK {
				compileOK++
				if len(r.UnenforcedKeyword) == 0 {
					noWarn++
				}
			}
			for _, k := range r.UnenforcedKeyword {
				unenf[k]++
			}
			if r.RootAPFalse {
				rootAP++
			}
			if r.MASIApplied {
				applied++
				bytesRemoved += r.MASIBytesRemoved
			}
			reasons[r.MASIReason]++
			applyNs = append(applyNs, r.MASIApplyNs)
			compileNs = append(compileNs, r.CompileNs)
			bytesBefore += r.Bytes
		}
		if r.InGeminiSubset {
			gemSubset++
			if r.GeminiRejected {
				gemRejected++
				gem[r.GeminiPath]++
			}
		}
	}
	s["unique_slugs"] = uniq
	s["validator"] = map[string]any{"compile_ok": compileOK, "compile_ok_no_unenforced_keyword": noWarn, "unenforced_keyword_counts": unenf}
	s["masi"] = map[string]any{"root_additional_properties_false": rootAP, "applied": applied, "decisions_by_reason": reasons,
		"apply_ns": pct(applyNs), "schema_bytes_total": bytesBefore, "bytes_removed_total": bytesRemoved}
	s["compile_ns"] = pct(compileNs)
	s["gemini"] = map[string]any{"subset_records_with_schema": gemSubset, "rejected": gemRejected, "reclassification": gem}
	return s
}

func pct(v []int64) map[string]int64 {
	if len(v) == 0 {
		return nil
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	at := func(p float64) int64 { return v[int(p*float64(len(v)-1))] }
	return map[string]int64{"p50": at(0.5), "p90": at(0.9), "p99": at(0.99), "max": v[len(v)-1]}
}

var _ = fmt.Sprint
