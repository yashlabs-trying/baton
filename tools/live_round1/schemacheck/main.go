package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

type toolRec struct {
	Slug            string          `json:"slug"`
	Toolkit         json.RawMessage `json:"toolkit"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	InputParameters json.RawMessage `json:"input_parameters"`
}

func main() {
	path, outPath := os.Args[1], os.Args[2]
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var tools []toolRec
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
	for sc.Scan() {
		if len(tools) >= 1000 {
			break
		}
		var t toolRec
		if json.Unmarshal(sc.Bytes(), &t) != nil {
			continue
		}
		if len(t.InputParameters) == 0 {
			continue
		}
		t.Name = t.Slug
		tools = append(tools, t)
	}
	cat, err := compat.NewCatalog()
	if err != nil {
		panic(err)
	}
	c := compat.New(cat.Registry, compat.Options{TrustedIngress: true})
	otools := make([]any, 0, len(tools))
	for _, t := range tools {
		otools = append(otools, map[string]any{"type": "function", "function": map[string]any{"name": t.Name, "description": t.Description, "parameters": json.RawMessage(t.InputParameters)}})
	}
	body, _ := json.Marshal(map[string]any{"model": "m", "messages": []any{map[string]any{"role": "user", "content": "x"}}, "tools": otools})
	provs := []string{"openai", "anthropic", "gemini", "cohere", "ollama_chat", "bedrock"}
	type res struct {
		Provider           string   `json:"provider"`
		Tools              int      `json:"tools"`
		Preserved          int      `json:"preserved"`
		Missing            int      `json:"missing"`
		RequiredChanged    int      `json:"required_changed"`
		PropsChanged       int      `json:"properties_changed"`
		DescriptionChanged int      `json:"description_changed"`
		RefLost            int      `json:"ref_lost"`
		UnionLost          int      `json:"union_lost"`
		Failures           []string `json:"failures,omitempty"`
	}
	var all []res
	for _, name := range provs {
		p, ok := cat.Registry.Get(name)
		if !ok {
			continue
		}
		creds := &compat.Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9", Region: "us-east-1", AccessKeyID: "AK", SecretAccessKey: "SK"}
		o, err := c.Prepare(p, "m", body, creds)
		if err != nil {
			all = append(all, res{Provider: name, Failures: []string{"prepare: " + err.Error()}})
			continue
		}
		defer o.Release()
		var ob map[string]any
		if json.Unmarshal(o.Body, &ob) != nil {
			all = append(all, res{Provider: name, Failures: []string{"bad outbound json"}})
			continue
		}
		decls := collect(name, ob)
		r := res{Provider: name, Tools: len(tools)}
		for _, t := range tools {
			d, ok := decls[t.Name]
			if !ok {
				r.Missing++
				r.Failures = append(r.Failures, "missing tool "+t.Name)
				continue
			}
			r.Preserved++
			var orig map[string]any
			_ = json.Unmarshal(t.InputParameters, &orig)
			if !sameStringSet(orig["required"], d.required) {
				r.RequiredChanged++
				r.Failures = append(r.Failures, "required changed "+t.Name)
			}
			if len(orig["properties"].(map[string]any)) != len(d.properties) {
				r.PropsChanged++
				r.Failures = append(r.Failures, "properties changed "+t.Name)
			}
			raw, _ := json.Marshal(orig)
			if strings.Contains(string(raw), "$ref") && !strings.Contains(d.raw, "$ref") {
				r.RefLost++
			}
			if (strings.Contains(string(raw), "oneOf") || strings.Contains(string(raw), "anyOf") || strings.Contains(string(raw), "allOf")) && !(strings.Contains(d.raw, "oneOf") || strings.Contains(d.raw, "anyOf") || strings.Contains(d.raw, "allOf")) {
				r.UnionLost++
				r.Failures = append(r.Failures, "union lost "+t.Name)
			}
		}
		if len(r.Failures) > 10 {
			r.Failures = r.Failures[:10]
		}
		all = append(all, r)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	_ = enc.Encode(all)
	b, _ := json.MarshalIndent(all, "", " ")
	_ = os.WriteFile(outPath, b, 0644)
}

type decl struct {
	name, description, raw string
	required               []string
	properties             map[string]any
}

func collect(provider string, b map[string]any) map[string]decl {
	out := map[string]decl{}
	add := func(name string, params any, desc string) {
		if name == "" {
			return
		}
		m, _ := params.(map[string]any)
		req := toStrings(m["required"])
		props, _ := m["properties"].(map[string]any)
		raw, _ := json.Marshal(m)
		out[name] = decl{name: name, description: desc, raw: string(raw), required: req, properties: props}
	}
	switch provider {
	case "openai":
		for _, x := range toList(b["tools"]) {
			m, _ := x.(map[string]any)
			fn, _ := m["function"].(map[string]any)
			add(str(fn["name"]), fn["parameters"], str(fn["description"]))
		}
	case "anthropic":
		for _, x := range toList(b["tools"]) {
			m, _ := x.(map[string]any)
			add(str(m["name"]), m["input_schema"], str(m["description"]))
		}
	case "gemini":
		for _, x := range toList(b["tools"]) {
			m, _ := x.(map[string]any)
			for _, f := range toList(m["function_declarations"]) {
				fm, _ := f.(map[string]any)
				add(str(fm["name"]), fm["parameters"], str(fm["description"]))
			}
		}
	case "cohere":
		for _, x := range toList(b["tools"]) {
			m, _ := x.(map[string]any)
			fn, _ := m["function"].(map[string]any)
			add(str(fn["name"]), fn["parameters"], str(fn["description"]))
		}
	case "ollama_chat":
		for _, x := range toList(b["tools"]) {
			m, _ := x.(map[string]any)
			fn, _ := m["function"].(map[string]any)
			add(str(fn["name"]), fn["parameters"], str(fn["description"]))
		}
	case "bedrock":
		tc, _ := b["toolConfig"].(map[string]any)
		for _, x := range toList(tc["tools"]) {
			m, _ := x.(map[string]any)
			ts, _ := m["toolSpec"].(map[string]any)
			is, _ := ts["inputSchema"].(map[string]any)
			add(str(ts["name"]), is["json"], str(ts["description"]))
		}
	}
	return out
}
func toList(v any) []any { l, _ := v.([]any); return l }
func toStrings(v any) []string {
	var out []string
	for _, x := range toList(v) {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
func str(v any) string { s, _ := v.(string); return s }
func sameStringSet(v any, b []string) bool {
	a := toStrings(v)
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

var _ = fmt.Sprint
