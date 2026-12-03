package compat

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"
)

// TestP135SchemaCorpus classifies a tool-schema corpus for Phase 13.5:
// nullable dialect usage, acceptance per policy under both nullable
// dialects, and the family of every remaining refusal. Evidence tooling; runs
// only with P13_GEMINI_CORPUS set (same input as TestP13GeminiCorpus).
func TestP135SchemaCorpus(t *testing.T) {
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
	res, _ := os.Create(filepath.Join(outDir, "schema_corpus_p135.jsonl"))
	defer res.Close()
	orc, _ := os.Create(filepath.Join(outDir, "translation_oracle_input_p135.jsonl"))
	defer orc.Close()
	enc, oenc := json.NewEncoder(res), json.NewEncoder(orc)
	kwRe := regexp.MustCompile(`unsupported Gemini JSON-Schema keyword "([^"]+)"|(\$ref [^:]*is not a local JSON Pointer)|(non-null type union)|(schema expands)|(boolean schemas)|(\$ref has validation siblings)|(recursive \$ref)`)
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
		row := map[string]any{"slug": rec.Slug, "nullable": nullableUsage(rec.Params)}
		_, oerr := cleanSchema(rec.Params, rec.Slug)
		row["former_accepted"] = oerr == nil
		totals["total"]++
		if oerr == nil {
			totals["former_accepted"]++
		}
		if u := row["nullable"].(map[string]any); u["count"].(int) > 0 {
			totals["nullable_schemas"]++
			totals["nullable_class:"+u["class"].(string)]++
		}
		for _, d := range []struct {
			name    string
			openapi bool
		}{{"json_schema", false}, {"openapi", true}} {
			for _, p := range []struct {
				name string
				pol  geminiPolicy
			}{{"exact", geminiExactOnly}, {"closed_objects", geminiRelaxClosedObjects}, {"relax_all", geminiRelaxWithValidation}} {
				tr, err := translateGeminiSchemaDialect(rec.Params, rec.Slug, p.pol, d.openapi)
				key := d.name + "/" + p.name
				row[key] = err == nil
				if err == nil {
					totals[key+"_accepted"]++
					if p.pol != geminiRelaxWithValidation && len(tr.Changes) > 0 {
						mode := "exact"
						for _, c := range tr.Changes {
							if !c.Exact {
								mode = "relaxed"
							}
						}
						if p.pol == geminiExactOnly || mode == "relaxed" {
							oenc.Encode(map[string]any{"slug": rec.Slug, "dialect": d.name, "policy": p.name, "mode": mode,
								"original": rec.Params, "translated": tr.Schema, "changes": tr.Changes})
						}
					}
				} else if d.name == "json_schema" && p.pol == geminiRelaxClosedObjects {
					fam := "other"
					if m := kwRe.FindStringSubmatch(err.Error()); m != nil {
						for _, g := range m[1:] {
							if g != "" {
								fam = g
								break
							}
						}
					}
					row["closed_objects_refusal_family"] = fam
					totals["closed_objects_refused_family:"+fam]++
				}
			}
		}
		enc.Encode(row)
	}
	keys := make([]string, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b, _ := json.MarshalIndent(totals, "", " ")
	os.WriteFile(filepath.Join(outDir, "schema_corpus_p135_summary.json"), b, 0o644)
	t.Logf("%s", b)
}

// nullableUsage reports how a schema uses OpenAPI "nullable" next to JSON
// Schema's own null constructs. class: none, openapi_style (nullable only),
// mixed (nullable together with JSON Schema null unions or "type":"null"),
// json_schema_style (null unions only).
func nullableUsage(raw json.RawMessage) map[string]any {
	v, err := decodeOrdered(raw)
	if err != nil {
		return map[string]any{"count": 0, "class": "invalid"}
	}
	n, nullTrueWithType, nullNoType, nullFalse, jsNull := 0, 0, 0, 0, 0
	var walk func(x any)
	walk = func(x any) {
		o, ok := x.(*oobj)
		if !ok {
			return
		}
		if nv, ok := o.get("nullable"); ok {
			n++
			if b, _ := nv.(bool); b {
				if _, hasType := o.get("type"); hasType {
					nullTrueWithType++
				} else {
					nullNoType++
				}
			} else {
				nullFalse++
			}
		}
		if tv, ok := o.get("type"); ok {
			switch tt := tv.(type) {
			case string:
				if tt == "null" {
					jsNull++
				}
			case []any:
				for _, e := range tt {
					if e == "null" {
						jsNull++
					}
				}
			}
		}
		for _, k := range o.keys {
			c := o.vals[k]
			switch k {
			case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
				if m, ok := c.(*oobj); ok {
					for _, name := range m.keys {
						walk(m.vals[name])
					}
				}
			case "items", "additionalProperties", "not", "if", "then", "else", "contains", "propertyNames":
				walk(c)
				if arr, ok := c.([]any); ok {
					for _, e := range arr {
						walk(e)
					}
				}
			case "anyOf", "oneOf", "allOf", "prefixItems":
				if arr, ok := c.([]any); ok {
					for _, e := range arr {
						walk(e)
					}
				}
			}
		}
	}
	walk(v)
	class := "none"
	switch {
	case n > 0 && jsNull > 0:
		class = "mixed"
	case n > 0:
		class = "openapi_style"
	case jsNull > 0:
		class = "json_schema_style"
	}
	_, declared := v.(*oobj).get("$schema")
	return map[string]any{"count": n, "true_with_type": nullTrueWithType, "true_without_type": nullNoType, "false": nullFalse,
		"json_schema_null_constructs": jsNull, "class": class, "declares_schema": declared}
}
