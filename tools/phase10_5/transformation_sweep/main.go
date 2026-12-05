package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
)

type generationCase struct {
	name     string
	body     string
	applied  bool
	category string
}

type summary struct {
	Cases      int            `json:"cases"`
	Applied    int            `json:"applied"`
	Abstained  int            `json:"abstained"`
	Failures   []string       `json:"failures"`
	ByCategory map[string]int `json:"by_category"`
}

func profile() *schemaintel.Profile {
	p, ok := schemaintel.Lookup("qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false")
	if !ok {
		panic("profile missing")
	}
	return &p
}

func compileTools(body []byte) map[string]*schema.Schema {
	var req struct {
		Tools []struct {
			Function struct {
				Name       string          `json:"name"`
				Parameters json.RawMessage `json:"parameters"`
			} `json:"function"`
		} `json:"tools"`
	}
	if json.Unmarshal(body, &req) != nil {
		return map[string]*schema.Schema{}
	}
	out := map[string]*schema.Schema{}
	for _, tl := range req.Tools {
		raw := tl.Function.Parameters
		if len(raw) == 0 {
			raw = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		if sc, err := schema.Compile(raw); err == nil {
			out[tl.Function.Name] = sc
		}
	}
	return out
}

func tool(name, params string) string {
	return `{"type":"function","function":{"name":"` + name + `","description":"d","parameters":` + params + `}}`
}

func body(tools, extra string) string {
	return `{"model":"qwen2.5-7b-instruct-awq","messages":[{"role":"user","content":"x"}],"tool_choice":"auto","tools":` + tools + extra + `}`
}

func main() {
	var cases []generationCase
	root := func(position, ws string) string {
		ap := ws + `"additionalProperties":false` + ws
		switch position {
		case "first":
			return `{` + ap + `,"type":"object","properties":{"a":{"type":"string"}},"required":["a"]}`
		case "middle":
			return `{"type":"object",` + ap + `,"properties":{"a":{"type":"string"}},"required":["a"]}`
		default:
			return `{"type":"object","properties":{"a":{"type":"string"}},"required":["a"],` + ap + `}`
		}
	}
	positions := []string{"first", "middle", "last"}
	spaces := []string{"", " ", "\n  ", "\t"}
	for i := 0; i < 1000; i++ {
		switch i % 10 {
		case 0, 1, 2, 3:
			pos := positions[i%len(positions)]
			ws := spaces[(i/3)%len(spaces)]
			cases = append(cases, generationCase{
				name: fmt.Sprintf("root_position_%04d", i), category: "root_transform", applied: true,
				body: body("["+tool(fmt.Sprintf("t%d", i), root(pos, ws))+"]", ""),
			})
		case 4:
			params := fmt.Sprintf(`{"type":"object","description":"%s","properties":{"a":{"type":"string"}},"required":["a"],"additionalProperties":false}`, strings.Repeat("\u00e9\\n", i%7))
			cases = append(cases, generationCase{
				name: fmt.Sprintf("unicode_description_%04d", i), category: "escapes_unicode", applied: true,
				body: body("["+tool(fmt.Sprintf("t%d", i), params)+"]", ""),
			})
		case 5:
			params := `{"type":"object","properties":{"a":{"type":"object","properties":{},"additionalProperties":false},"b":{"type":"object","additionalProperties":{"type":"string"}}},"additionalProperties":false}`
			cases = append(cases, generationCase{
				name: fmt.Sprintf("nested_preserved_%04d", i), category: "nested_preserved", applied: true,
				body: body("["+tool(fmt.Sprintf("t%d", i), params)+"]", ""),
			})
		case 6:
			params := `{"type":"object","properties":{},"additionalProperties":true}`
			cases = append(cases, generationCase{
				name: fmt.Sprintf("ap_true_%04d", i), category: "no_change", applied: false,
				body: body("["+tool(fmt.Sprintf("t%d", i), params)+"]", ""),
			})
		case 7:
			params := `{"type":"object","properties":{},"additionalProperties":false,"patternProperties":{"^x":{}}}`
			cases = append(cases, generationCase{
				name: fmt.Sprintf("unenforced_keyword_%04d", i), category: "abstain_schema", applied: false,
				body: body("["+tool(fmt.Sprintf("t%d", i), params)+"]", ""),
			})
		case 8:
			params := root("last", "")
			cases = append(cases, generationCase{
				name: fmt.Sprintf("strict_true_%04d", i), category: "abstain_request", applied: false,
				body: `{"model":"m","messages":[],"tool_choice":"auto","tools":[{"type":"function","function":{"name":"t","strict":true,"parameters":` + params + `}}]}`,
			})
		case 9:
			params := root("last", "")
			cases = append(cases, generationCase{
				name: fmt.Sprintf("multi_tool_%04d", i), category: "multi_tool", applied: true,
				body: body("["+tool("a", params)+","+tool("b", strings.Replace(params, `"a"`, `"b"`, 1))+"]", ""),
			})
		}
	}

	sum := summary{Cases: len(cases), ByCategory: map[string]int{}}
	p := profile()
	for _, c := range cases {
		sum.ByCategory[c.category]++
		b := []byte(c.body)
		before := append([]byte(nil), b...)
		out, d := schemaintel.Apply(p, b, compileTools(b))
		if !bytes.Equal(b, before) {
			sum.Failures = append(sum.Failures, c.name+": input mutated")
			continue
		}
		if d.Applied != c.applied {
			sum.Failures = append(sum.Failures, fmt.Sprintf("%s: applied=%v want=%v reason=%s", c.name, d.Applied, c.applied, d.Reason))
			continue
		}
		if !d.Applied {
			sum.Abstained++
			if !bytes.Equal(out, b) {
				sum.Failures = append(sum.Failures, c.name+": abstention changed bytes")
			}
			continue
		}
		sum.Applied++
		if len(out) >= len(b) || d.BytesRemoved != len(b)-len(out) {
			sum.Failures = append(sum.Failures, c.name+": invalid byte removal")
		}
		if _, err := json.Marshal(json.RawMessage(out)); err != nil {
			sum.Failures = append(sum.Failures, c.name+": output not JSON")
		}
		if out2, d2 := schemaintel.Apply(p, out, compileTools(b)); d2.Applied || !bytes.Equal(out2, out) {
			sum.Failures = append(sum.Failures, c.name+": not idempotent")
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(sum); err != nil {
		panic(err)
	}
	if len(sum.Failures) != 0 {
		os.Exit(1)
	}
}
