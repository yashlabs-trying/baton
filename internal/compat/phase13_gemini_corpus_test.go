package compat

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
)

// TestP13GeminiCorpus classifies a tool-schema corpus under the former
// Gemini checker (cleanSchema), the Phase 13 exact-only translator and the
// relax-with-validation translator. It is evidence tooling: it runs only when
// P13_GEMINI_CORPUS points at a JSONL file of {"slug", "input_parameters"}.
//
//	P13_GEMINI_CORPUS=reports/phase12-ultimate5h/evidence/composio_schemas.jsonl \
//	P13_OUT=reports/phase13/evidence go test ./internal/compat -run TestP13GeminiCorpus
func TestP13GeminiCorpus(t *testing.T) {
	in := os.Getenv("P13_GEMINI_CORPUS")
	if in == "" {
		t.Skip("P13_GEMINI_CORPUS not set")
	}
	outDir := os.Getenv("P13_OUT")
	if outDir == "" {
		outDir = t.TempDir()
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := os.Create(filepath.Join(outDir, "schema_compatibility_results.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Close()
	oracle, err := os.Create(filepath.Join(outDir, "gemini_translation_oracle_input.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer oracle.Close()
	enc, oenc := json.NewEncoder(res), json.NewEncoder(oracle)
	kw := regexp.MustCompile(`keyword "([^"]+)"`)
	type row struct {
		Slug             string         `json:"slug"`
		Bytes            int            `json:"bytes"`
		OldAccepted      bool           `json:"old_accepted"`
		OldReason        string         `json:"old_reason,omitempty"`
		OldKeyword       string         `json:"old_keyword,omitempty"`
		OldKeywordIsName bool           `json:"old_rejected_on_property_name"`
		ExactAccepted    bool           `json:"exact_accepted"`
		ExactReason      string         `json:"exact_reason,omitempty"`
		ExactChanges     []SchemaChange `json:"exact_changes,omitempty"`
		ClosedAccepted   bool           `json:"closed_objects_accepted"`
		ClosedReason     string         `json:"closed_objects_reason,omitempty"`
		RelaxAccepted    bool           `json:"relax_accepted"`
		RelaxReason      string         `json:"relax_reason,omitempty"`
		RelaxInexact     []SchemaChange `json:"relax_inexact_changes,omitempty"`
		TypeUnionPassed  bool           `json:"old_passed_type_union"`
	}
	totals := map[string]int{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var rec struct {
			Slug   string          `json:"slug"`
			Params json.RawMessage `json:"input_parameters"`
		}
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			t.Fatal(err)
		}
		r := row{Slug: rec.Slug, Bytes: len(rec.Params)}
		_, oerr := cleanSchema(rec.Params, rec.Slug)
		r.OldAccepted = oerr == nil
		if oerr != nil {
			r.OldReason = oerr.Error()
			if m := kw.FindStringSubmatch(oerr.Error()); m != nil {
				r.OldKeyword = m[1]
				r.OldKeywordIsName = keywordOnlyAsName(rec.Params, m[1])
			}
		} else {
			r.TypeUnionPassed = hasTypeUnion(rec.Params)
		}
		ex, eerr := translateGeminiSchema(rec.Params, rec.Slug, geminiExactOnly)
		r.ExactAccepted = eerr == nil
		if eerr != nil {
			r.ExactReason = eerr.Error()
		} else {
			r.ExactChanges = ex.Changes
			if len(ex.Changes) > 0 {
				oenc.Encode(map[string]any{"slug": rec.Slug, "mode": "exact", "original": rec.Params, "translated": ex.Schema, "changes": ex.Changes})
			}
		}
		co, cerr := translateGeminiSchema(rec.Params, rec.Slug, geminiRelaxClosedObjects)
		r.ClosedAccepted = cerr == nil
		if cerr != nil {
			r.ClosedReason = cerr.Error()
		} else if eerr != nil {
			oenc.Encode(map[string]any{"slug": rec.Slug, "mode": "relaxed", "original": rec.Params, "translated": co.Schema, "changes": co.Changes})
		}
		rx, rerr := translateGeminiSchema(rec.Params, rec.Slug, geminiRelaxWithValidation)
		r.RelaxAccepted = rerr == nil
		if rerr != nil {
			r.RelaxReason = rerr.Error()
		} else {
			for _, c := range rx.Changes {
				if !c.Exact {
					r.RelaxInexact = append(r.RelaxInexact, c)
				}
			}
		}
		totals["total"]++
		if r.OldAccepted {
			totals["old_accepted"]++
		} else {
			totals["old_rejected"]++
			totals["old_rejected_kw:"+r.OldKeyword]++
			if r.OldKeywordIsName {
				totals["old_rejected_on_property_name"]++
			}
		}
		if r.TypeUnionPassed {
			totals["old_accepted_with_type_union"]++
		}
		if r.ExactAccepted {
			totals["exact_accepted"]++
			if !r.OldAccepted {
				totals["exact_recovered_from_old_rejection"]++
			}
			if len(r.ExactChanges) > 0 {
				totals["exact_translated"]++
			}
		} else {
			totals["exact_rejected"]++
			if r.OldAccepted {
				totals["exact_newly_rejected"]++
			}
		}
		if r.ClosedAccepted {
			totals["closed_objects_accepted"]++
			if !r.OldAccepted {
				totals["closed_objects_recovered_from_old_rejection"]++
			}
		}
		if r.RelaxAccepted {
			totals["relax_accepted"]++
			if len(r.RelaxInexact) > 0 {
				totals["relax_with_inexact_changes"]++
			}
			for _, c := range r.RelaxInexact {
				totals["relax_inexact_kind:"+c.Kind]++
			}
		}
		for _, c := range r.ExactChanges {
			totals["exact_kind:"+c.Kind]++
		}
		enc.Encode(r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	ordered := make([][2]any, 0, len(keys))
	for _, k := range keys {
		ordered = append(ordered, [2]any{k, totals[k]})
	}
	b, _ := json.MarshalIndent(totals, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "schema_compatibility_summary.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s", b)
}

// keywordOnlyAsName reports whether every occurrence of key k in the schema
// is in a property-name position (a member of a "properties" map) rather
// than a keyword of a schema object.
func keywordOnlyAsName(raw json.RawMessage, k string) bool {
	v, err := decodeOrdered(raw)
	if err != nil {
		return false
	}
	asKeyword, asName := false, false
	var walk func(x any, inProps bool)
	walk = func(x any, inProps bool) {
		switch o := x.(type) {
		case *oobj:
			for _, key := range o.keys {
				if key == k {
					if inProps {
						asName = true
					} else {
						asKeyword = true
					}
				}
				walk(o.vals[key], key == "properties" && !inProps)
			}
		case []any:
			for _, e := range o {
				walk(e, false)
			}
		}
	}
	walk(v, false)
	return asName && !asKeyword
}

func hasTypeUnion(raw json.RawMessage) bool {
	v, err := decodeOrdered(raw)
	if err != nil {
		return false
	}
	found := false
	var walk func(x any, inProps bool)
	walk = func(x any, inProps bool) {
		switch o := x.(type) {
		case *oobj:
			for _, key := range o.keys {
				if key == "type" && !inProps {
					if _, ok := o.vals[key].([]any); ok {
						found = true
					}
				}
				walk(o.vals[key], key == "properties" && !inProps)
			}
		case []any:
			for _, e := range o {
				walk(e, false)
			}
		}
	}
	walk(v, false)
	return found
}

var _ = errors.Is
