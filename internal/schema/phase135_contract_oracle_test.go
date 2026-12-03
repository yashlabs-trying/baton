package schema

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestP135ContractOracle checks Baton's authoritative validator against an
// independent implementation (python-jsonschema, Draft 2020-12) on instances
// generated for every corpus schema, under both nullable dialects. Evidence
// tooling: runs only with P135_CONTRACT_CORPUS and P135_CONTRACT_INSTANCES.
func TestP135ContractOracle(t *testing.T) {
	corpus, insts := os.Getenv("P135_CONTRACT_CORPUS"), os.Getenv("P135_CONTRACT_INSTANCES")
	if corpus == "" || insts == "" {
		t.Skip("oracle inputs not set")
	}
	outDir := os.Getenv("P13_OUT")
	if outDir == "" {
		outDir = t.TempDir()
	}
	type compiled struct {
		js, oa     *Schema
		unenforced []string
	}
	schemas := map[string]compiled{}
	f, err := os.Open(corpus)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	compileErr := 0
	for sc.Scan() {
		var r struct {
			Slug string          `json:"slug"`
			P    json.RawMessage `json:"input_parameters"`
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		js, e1 := CompileWith(r.P, Options{})
		oa, e2 := CompileWith(r.P, Options{OpenAPINullable: true})
		if e1 != nil || e2 != nil {
			compileErr++
			continue
		}
		var un []string
		for _, w := range js.Warnings {
			if i := strings.Index(w, `unsupported keyword "`); i >= 0 {
				k := w[i+len(`unsupported keyword "`):]
				un = append(un, k[:strings.IndexByte(k, '"')])
			}
			if strings.Contains(w, "unsupported reference") || strings.Contains(w, "unresolved local pointer") {
				un = append(un, "$ref")
			}
		}
		schemas[r.Slug] = compiled{js, oa, un}
	}
	f.Close()

	type tally struct{ Agree, FalseAccept, FalseReject, Checked int }
	tot := map[string]*tally{"json_schema": {}, "openapi": {}}
	byClass := map[string]*tally{}
	examples := []map[string]any{}
	byCode := map[string]int{}
	g, err := os.Open(insts)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	sc = bufio.NewScanner(g)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var r struct {
			Slug     string          `json:"slug"`
			Instance json.RawMessage `json:"instance"`
			JS       bool            `json:"json_schema"`
			OA       bool            `json:"openapi"`
		}
		if json.Unmarshal(sc.Bytes(), &r) != nil {
			continue
		}
		c, ok := schemas[r.Slug]
		if !ok {
			continue
		}
		class := "fully_enforced"
		if len(c.unenforced) > 0 {
			class = "has_unenforced_keywords"
		}
		for _, d := range []struct {
			name string
			s    *Schema
			want bool
		}{{"json_schema", c.js, r.JS}, {"openapi", c.oa, r.OA}} {
			v, err := d.s.ValidateJSON(r.Instance)
			got := err == nil && len(v) == 0
			k := d.name + "/" + class
			if byClass[k] == nil {
				byClass[k] = &tally{}
			}
			for _, tl := range []*tally{tot[d.name], byClass[k]} {
				tl.Checked++
				switch {
				case got == d.want:
					tl.Agree++
				case got:
					tl.FalseAccept++
				default:
					tl.FalseReject++
				}
			}
			if got != d.want {
				code := "none"
				if len(v) > 0 {
					code = v[0].Code
				}
				byCode[d.name+"/"+code]++
			}
			if got != d.want && len(examples) < 60 {
				examples = append(examples, map[string]any{"slug": r.Slug, "dialect": d.name, "baton_valid": got,
					"oracle_valid": d.want, "instance": r.Instance, "unenforced_keywords": c.unenforced, "violations": v})
			}
		}
	}
	unCount := map[string]int{}
	for _, c := range schemas {
		for _, k := range c.unenforced {
			unCount[k]++
		}
	}
	keys := make([]string, 0, len(unCount))
	for k := range unCount {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := map[string]any{"disagreements_by_first_violation": byCode, "schemas_compiled": len(schemas), "compile_errors": compileErr, "totals": tot, "by_class": byClass,
		"unenforced_keyword_schema_counts": unCount, "oracle": "python-jsonschema Draft 2020-12 (tools/phase13_5/contract_oracle/gen.py)"}
	b, _ := json.MarshalIndent(out, "", " ")
	os.WriteFile(filepath.Join(outDir, "contract_oracle_summary.json"), b, 0o644)
	eb, _ := json.MarshalIndent(examples, "", " ")
	os.WriteFile(filepath.Join(outDir, "contract_oracle_disagreements.json"), eb, 0o644)
	t.Logf("%s", b)
}
