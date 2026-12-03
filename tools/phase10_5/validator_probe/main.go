package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

type caseFile struct {
	Cases []struct {
		Name      string          `json:"name"`
		Schema    json.RawMessage `json:"schema"`
		Instances []json.RawMessage `json:"instances"`
	} `json:"cases"`
}

type instanceResult struct {
	Index      int                `json:"index"`
	DecodeErr  string             `json:"decode_error,omitempty"`
	Violations []schema.Violation `json:"violations"`
}

type caseResult struct {
	Name         string           `json:"name"`
	CompileErr   string           `json:"compile_error,omitempty"`
	Warnings     []string         `json:"warnings"`
	RootRejects  bool             `json:"root_rejects_additional"`
	Instances    []instanceResult `json:"instances"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: validator_probe <cases.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var in caseFile
	if err := json.Unmarshal(raw, &in); err != nil {
		panic(err)
	}
	out := make([]caseResult, 0, len(in.Cases))
	for _, c := range in.Cases {
		cr := caseResult{Name: c.Name, Warnings: []string{}}
		sc, err := schema.Compile(c.Schema)
		if err != nil {
			cr.CompileErr = err.Error()
			out = append(out, cr)
			continue
		}
		cr.Warnings = sc.Warnings
		cr.RootRejects = sc.RootRejectsAdditionalProperties()
		for i, inst := range c.Instances {
			ir := instanceResult{Index: i, Violations: []schema.Violation{}}
			v, err := parser.DecodeStrict(inst, 128)
			if err != nil {
				ir.DecodeErr = err.Error()
			} else {
				ir.Violations = sc.Validate(v)
			}
			cr.Instances = append(cr.Instances, ir)
		}
		out = append(out, cr)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"cases": out}); err != nil {
		panic(err)
	}
}
