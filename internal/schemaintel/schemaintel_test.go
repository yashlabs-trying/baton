package schemaintel

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

func profile(t testing.TB) *Profile {
	t.Helper()
	p, ok := Lookup("qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false")
	if !ok {
		t.Fatal("profile not registered")
	}
	return &p
}

// compileTools compiles the original tool contracts the same way the gateway
// does (by name, from the request's own parameters).
func compileTools(t testing.TB, body []byte) map[string]*schema.Schema {
	t.Helper()
	var req struct {
		Tools []struct {
			Function struct {
				Name       string          `json:"name"`
				Parameters json.RawMessage `json:"parameters"`
			} `json:"function"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	out := map[string]*schema.Schema{}
	for _, tl := range req.Tools {
		raw := tl.Function.Parameters
		if len(raw) == 0 {
			raw = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		sc, err := schema.Compile(raw)
		if err != nil {
			continue // Apply must then abstain for this tool
		}
		out[tl.Function.Name] = sc
	}
	return out
}

func apply(t testing.TB, body string) ([]byte, Decision) {
	t.Helper()
	b := []byte(body)
	before := append([]byte(nil), b...)
	out, d := Apply(profile(t), b, compileTools(t, b))
	if !bytes.Equal(b, before) {
		t.Fatal("Apply mutated the original body")
	}
	return out, d
}

func req(tools string, extra string) string {
	return `{"model":"qwen2.5-7b-instruct-awq","messages":[{"role":"user","content":"x"}],"tool_choice":"auto","tools":` + tools + extra + `}`
}

func tool(name, params string) string {
	return `{"type":"function","function":{"name":"` + name + `","description":"d","parameters":` + params + `}}`
}

// The Phase 9 first-turn request: MASI output must equal the original bytes
// with exactly the three root additionalProperties:false members removed, and
// must be semantically identical to what LiteLLM sent upstream.
func TestPhase9FixtureMatchesLiteLLMDifference(t *testing.T) {
	direct, err := os.ReadFile("testdata/phase9_direct_first_turn.json")
	if err != nil {
		t.Fatal(err)
	}
	lite, err := os.ReadFile("testdata/phase9_litellm_first_turn.json")
	if err != nil {
		t.Fatal(err)
	}
	out, d := Apply(profile(t), direct, compileTools(t, direct))
	if !d.Applied || d.ToolsTransformed != 3 {
		t.Fatalf("decision = %+v", d)
	}
	want := bytes.ReplaceAll(direct, []byte(`,"additionalProperties":false`), nil)
	if !bytes.Equal(out, want) {
		t.Fatalf("output differs from original minus the three members:\n got %s\nwant %s", out, want)
	}
	if d.BytesRemoved != len(direct)-len(want) {
		t.Fatalf("BytesRemoved = %d", d.BytesRemoved)
	}
	var a, b any
	if err := json.Unmarshal(out, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(lite, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("MASI model-facing request is not semantically equal to the LiteLLM upstream request")
	}
}

func TestMemberPositions(t *testing.T) {
	cases := []struct{ name, params, want string }{
		{"last", `{"type":"object","properties":{"a":{"type":"string"}},"additionalProperties":false}`,
			`{"type":"object","properties":{"a":{"type":"string"}}}`},
		{"first", `{"additionalProperties":false,"type":"object","properties":{}}`,
			`{"type":"object","properties":{}}`},
		{"middle", `{"type":"object","additionalProperties":false,"properties":{}}`,
			`{"type":"object","properties":{}}`},
		{"spaced", "{ \"type\" : \"object\" ,\n  \"additionalProperties\" :\tfalse\n}",
			"{ \"type\" : \"object\"\n}"},
		{"first-spaced", "{\n  \"additionalProperties\": false ,\n  \"type\": \"object\"\n}",
			"{\n  \"type\": \"object\"\n}"},
		{"escaped-key", `{"type":"object","additional\u0050roperties":false}`,
			`{"type":"object"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := req("["+tool("f", c.params)+"]", "")
			out, d := apply(t, body)
			if !d.Applied {
				t.Fatalf("not applied: %+v", d)
			}
			want := req("["+tool("f", c.want)+"]", "")
			if string(out) != want {
				t.Fatalf("got  %s\nwant %s", out, want)
			}
		})
	}
}

func TestOnlyRootFalseIsRemoved(t *testing.T) {
	params := `{"type":"object","properties":{"o":{"type":"object","properties":{},"additionalProperties":false},` +
		`"m":{"type":"object","additionalProperties":{"type":"string"}}},"additionalProperties":false}`
	out, d := apply(t, req("["+tool("f", params)+"]", ""))
	if !d.Applied || d.ToolsTransformed != 1 {
		t.Fatalf("%+v", d)
	}
	if strings.Count(string(out), `"additionalProperties":false`) != 1 || !strings.Contains(string(out), `"additionalProperties":{"type":"string"}`) {
		t.Fatalf("nested constraints changed: %s", out)
	}
	for _, keep := range []string{`{"type":"object","additionalProperties":true}`, `{"type":"object","additionalProperties":{"type":"integer"}}`} {
		out, d := apply(t, req("["+tool("f", keep)+"]", ""))
		if d.Applied || d.Reason != ReasonNoApplicableLocation || string(out) != req("["+tool("f", keep)+"]", "") {
			t.Fatalf("%s changed: %+v %s", keep, d, out)
		}
	}
}

func TestAbstentions(t *testing.T) {
	ap := `{"type":"object","properties":{"a":{"type":"string"}},"required":["a"],"additionalProperties":false}`
	base := "[" + tool("f", ap) + "]"
	cases := []struct {
		name, body, reason string
	}{
		{"tool_choice required", strings.Replace(req(base, ""), `"tool_choice":"auto"`, `"tool_choice":"required"`, 1), ReasonToolChoice},
		{"tool_choice named", strings.Replace(req(base, ""), `"tool_choice":"auto"`, `"tool_choice":{"type":"function","function":{"name":"f"}}`, 1), ReasonToolChoice},
		{"tool_choice none", strings.Replace(req(base, ""), `"tool_choice":"auto"`, `"tool_choice":"none"`, 1), ReasonToolChoice},
		{"strict true", req(`[{"type":"function","function":{"name":"f","strict":true,"parameters":`+ap+`}}]`, ""), ReasonStrict},
		{"strict null", req(`[{"type":"function","function":{"name":"f","strict":null,"parameters":`+ap+`}}]`, ""), ReasonStrict},
		{"response_format", req(base, `,"response_format":{"type":"json_object"}`), ReasonUnverifiedField},
		{"chat_template_kwargs", req(base, `,"chat_template_kwargs":{"x":1}`), ReasonUnverifiedField},
		{"guided_json", req(base, `,"guided_json":{}`), ReasonUnverifiedField},
		{"root ref", req("["+tool("f", `{"$ref":"#/$defs/A","type":"object","additionalProperties":false,"$defs":{"A":{"type":"object"}}}`)+"]", ""), ReasonValidationIncomplete},
		{"unenforced keyword", req("["+tool("f", `{"type":"object","patternProperties":{"^x":{}},"additionalProperties":false}`)+"]", ""), ReasonValidationIncomplete},
		{"untyped root", req("["+tool("f", `{"properties":{},"additionalProperties":false}`)+"]", ""), ReasonSchemaLocation},
		{"params not object", req("["+tool("f", `true`)+"]", ""), ReasonSchemaLocation},
		{"custom tool", req(`[{"type":"custom","custom":{"name":"f"}}]`, ""), ReasonToolType},
		{"no tools", `{"model":"m","messages":[]}`, ReasonNoTools},
		{"one tool incomplete abstains whole request", req("["+tool("f", ap)+","+tool("g", `{"type":"object","dependentRequired":{},"additionalProperties":false}`)+"]", ""), ReasonValidationIncomplete},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, d := apply(t, c.body)
			if d.Applied || d.Reason != c.reason {
				t.Fatalf("decision %+v, want reason %s", d, c.reason)
			}
			if string(out) != c.body {
				t.Fatal("abstention changed bytes")
			}
		})
	}
	// strict:false is not a guarantee request; absent tool_choice defaults to
	// auto on the evidenced runtime.
	for _, body := range []string{
		req(`[{"type":"function","function":{"name":"f","strict":false,"parameters":`+ap+`}}]`, ""),
		strings.Replace(req(base, ""), `"tool_choice":"auto",`, ``, 1),
	} {
		if _, d := apply(t, body); !d.Applied {
			t.Fatalf("expected applied for %s: %+v", body, d)
		}
	}
}

// Literal escape sequences anywhere in the request are preserved byte for byte.
func TestEscapesPreserved(t *testing.T) {
	msgs := `"messages":[{"role":"user","content":"regex \\d+\\n, path C:\\\\Users\\\\x, quote \\\" and \\u00e9 and real\nline"}]`
	ap := `{"type":"object","properties":{"pattern":{"type":"string","pattern":"^\\\\n$"}},"additionalProperties":false}`
	body := `{"model":"m",` + msgs + `,"tools":[` + tool("f", ap) + `]}`
	if !json.Valid([]byte(body)) {
		// raw control character in content is invalid JSON; use escaped form
		body = strings.Replace(body, "real\nline", `real\nline`, 1)
	}
	out, d := apply(t, body)
	if !d.Applied {
		t.Fatalf("%+v", d)
	}
	want := strings.Replace(body, `,"additionalProperties":false`, "", 1)
	if string(out) != want {
		t.Fatalf("got  %s\nwant %s", out, want)
	}
}

func TestIdempotent(t *testing.T) {
	direct, _ := os.ReadFile("testdata/phase9_direct_first_turn.json")
	out, _ := Apply(profile(t), direct, compileTools(t, direct))
	out2, d := Apply(profile(t), out, compileTools(t, direct))
	if d.Applied || d.Reason != ReasonNoApplicableLocation || !bytes.Equal(out, out2) {
		t.Fatalf("second application changed something: %+v", d)
	}
}

// Classification C: every instance valid under the original schema is valid
// under the generation schema; the converse fails exactly for extra
// top-level properties, which the original validator rejects.
func TestRelaxationIsSupersetAndOriginalStillRejects(t *testing.T) {
	orig := `{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`
	out, d := apply(t, req("["+tool("write_file", orig)+"]", ""))
	if !d.Applied {
		t.Fatal(d)
	}
	var parsed struct {
		Tools []struct {
			Function struct {
				Parameters json.RawMessage `json:"parameters"`
			} `json:"function"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatal(err)
	}
	gen := schema.MustCompile(string(parsed.Tools[0].Function.Parameters))
	auth := schema.MustCompile(orig)
	valid := []string{
		`{"path":"a.py","content":"def f():\n    return 1"}`,
		`{"path":"a.py","content":"def f():\\n    return 1"}`,
		`{"path":"C:\\Users\\x","content":"\\d+"}`,
		`{"path":"","content":""}`,
	}
	for _, v := range valid {
		if vs, _ := auth.ValidateJSON([]byte(v)); len(vs) != 0 {
			t.Fatalf("fixture %s invalid under original: %v", v, vs)
		}
		if vs, _ := gen.ValidateJSON([]byte(v)); len(vs) != 0 {
			t.Fatalf("generation schema rejects original-valid %s: %v", v, vs)
		}
	}
	extra := `{"path":"a","content":"b","mode":"w"}`
	if vs, _ := gen.ValidateJSON([]byte(extra)); len(vs) != 0 {
		t.Fatalf("generation schema should accept extra property: %v", vs)
	}
	vs, _ := auth.ValidateJSON([]byte(extra))
	if len(vs) != 1 || vs[0].Code != "schema_additional" {
		t.Fatalf("original must reject extra property, got %v", vs)
	}
}

func TestRegistryImmutable(t *testing.T) {
	p, _ := Lookup(IDs()[0])
	p.Evidence[0] = "mutated"
	p.Runtime.BackendVersion = "9"
	q, _ := Lookup(IDs()[0])
	if q.Evidence[0] == "mutated" || q.Runtime.BackendVersion == "9" {
		t.Fatal("registry entry was mutated through a lookup copy")
	}
	if q.Status != "experimental" {
		t.Fatal("no profile may ship promoted in Phase 10")
	}
}

func FuzzApply(f *testing.F) {
	direct, _ := os.ReadFile("testdata/phase9_direct_first_turn.json")
	f.Add(direct)
	f.Add([]byte(req("["+tool("f", `{"additionalProperties":false,"type":"object"}`)+"]", "")))
	f.Add([]byte(req("["+tool("f", `{"type":"object","additionalProperties":false}`)+","+tool("g", `{"type":"object","additionalProperties":false,"properties":{"x":{"type":"object","additionalProperties":false}}}`)+"]", "")))
	f.Add([]byte(`{"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object","additionalProperties":false,"additionalProperties":false}}}]}`))
	f.Add([]byte(`{"tools":[]}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > 1<<16 {
			return
		}
		before := append([]byte(nil), body...)
		compiled := map[string]*schema.Schema{}
		var r struct {
			Tools []struct {
				Function struct {
					Name       string          `json:"name"`
					Parameters json.RawMessage `json:"parameters"`
				} `json:"function"`
			} `json:"tools"`
		}
		if json.Unmarshal(body, &r) == nil {
			for _, tl := range r.Tools {
				if sc, err := schema.Compile(tl.Function.Parameters); err == nil {
					compiled[tl.Function.Name] = sc
				}
			}
		}
		p := profile(t)
		out, d := Apply(p, body, compiled)
		if !bytes.Equal(body, before) {
			t.Fatal("input mutated")
		}
		if !d.Applied {
			if !bytes.Equal(out, body) {
				t.Fatal("abstention returned different bytes")
			}
			return
		}
		if len(out) >= len(body) || d.BytesRemoved != len(body)-len(out) {
			t.Fatal("applied without removing bytes")
		}
		if _, err := parser.DecodeStrict(out, 128); err != nil {
			t.Fatalf("applied output is not strict JSON: %v", err)
		}
		if out2, d2 := Apply(p, out, compiled); d2.Applied || !bytes.Equal(out2, out) {
			t.Fatal("not idempotent")
		}
	})
}

func BenchmarkApplyPhase9(b *testing.B) {
	direct, _ := os.ReadFile("testdata/phase9_direct_first_turn.json")
	p := profile(b)
	compiled := compileTools(b, direct)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, d := Apply(p, direct, compiled)
		if !d.Applied {
			b.Fatal("not applied")
		}
	}
}
