package reliability

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const coerceSearchSchema = `{
	"type":"object",
	"properties":{
		"query":{"type":"string"},
		"limit":{"type":"integer","minimum":1},
		"threshold":{"type":"number"},
		"exact":{"type":"boolean"},
		"tags":{"type":"array","items":{"type":"string"}},
		"ids":{"type":"array","items":{"type":"integer"}},
		"filter":{"type":"object","properties":{"lang":{"type":"string"}},"additionalProperties":false},
		"zip":{"type":"string"},
		"unit":{"type":"string","enum":["celsius","fahrenheit"]},
		"level":{"enum":[1,2,3]},
		"mode":{"type":"string","enum":["Ab","aB"]},
		"page":{"type":"integer"}
	},
	"required":["query"],
	"additionalProperties":false}`

const coercePydanticSchema = `{
	"$defs":{
		"Window":{"type":"object","properties":{
			"start":{"type":"integer"},
			"end":{"anyOf":[{"type":"integer"},{"type":"null"}],"default":null}
		},"required":["start"]}
	},
	"type":"object",
	"properties":{
		"name":{"type":"string"},
		"retries":{"anyOf":[{"type":"integer"},{"type":"null"}],"default":null},
		"window":{"$ref":"#/$defs/Window","description":"time window"},
		"windows":{"type":"array","items":{"$ref":"#/$defs/Window"}},
		"strictish":{"allOf":[{"type":"integer"}]}
	},
	"required":["name"]}`

func coerceToolset(t *testing.T) *ToolSet {
	t.Helper()
	ts, err := BuildToolSet([]protocol.Tool{
		{Name: "search", Parameters: json.RawMessage(coerceSearchSchema)},
		{Name: "job", Parameters: json.RawMessage(coercePydanticSchema)},
		{Name: "free", Parameters: nil},
	})
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func coercePolicy() Policy {
	p := DefaultPolicy()
	p.Coerce = &CoercePolicy{}
	return p
}

func runOne(t *testing.T, tool, args string, pol Policy) CallResult {
	t.Helper()
	o := ValidateCalls([]Candidate{{Index: 0, Name: tool, Arguments: []byte(args)}}, coerceToolset(t), pol)
	if len(o.Calls) != 1 {
		t.Fatalf("calls: %+v", o)
	}
	return o.Calls[0]
}

func kinds(r CallResult) []string {
	var out []string
	for _, rec := range r.Repairs {
		if rec.Level == parser.R3SchemaCoercion {
			out = append(out, rec.Kind+"@"+rec.Detail)
		}
	}
	return out
}

func assertJSONEqual(t *testing.T, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("got invalid JSON %s: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	if string(gb) != string(wb) {
		t.Fatalf("arguments\n got  %s\n want %s", gb, wb)
	}
}

func TestCoerceFixesCommonOpenModelMistakes(t *testing.T) {
	cases := []struct {
		name, tool, in, want string
		kinds                []string
	}{
		{"string to integer", "search", `{"query":"x","limit":"10"}`, `{"query":"x","limit":10}`,
			[]string{"coerce_string_to_integer@$.limit"}},
		{"negative padded integer", "search", `{"query":"x","page":" -3 "}`, `{"query":"x","page":-3}`,
			[]string{"coerce_string_to_integer@$.page"}},
		{"string to number", "search", `{"query":"x","threshold":"0.75"}`, `{"query":"x","threshold":0.75}`,
			[]string{"coerce_string_to_number@$.threshold"}},
		{"python-cased boolean", "search", `{"query":"x","exact":"True"}`, `{"query":"x","exact":true}`,
			[]string{"coerce_string_to_boolean@$.exact"}},
		{"stringified object", "search", `{"query":"x","filter":"{\"lang\":\"go\"}"}`, `{"query":"x","filter":{"lang":"go"}}`,
			[]string{"coerce_decode_json_string@$.filter"}},
		{"stringified array", "search", `{"query":"x","tags":"[\"a\",\"b\"]"}`, `{"query":"x","tags":["a","b"]}`,
			[]string{"coerce_decode_json_string@$.tags"}},
		{"scalar for array", "search", `{"query":"x","tags":"news"}`, `{"query":"x","tags":["news"]}`,
			[]string{"coerce_wrap_in_array@$.tags"}},
		{"two rounds: wrap then item", "search", `{"query":"x","ids":"7"}`, `{"query":"x","ids":[7]}`,
			[]string{"coerce_wrap_in_array@$.ids", "coerce_string_to_integer@$.ids[0]"}},
		{"array items", "search", `{"query":"x","ids":["1",2,"3"]}`, `{"query":"x","ids":[1,2,3]}`,
			[]string{"coerce_string_to_integer@$.ids[0]", "coerce_string_to_integer@$.ids[2]"}},
		{"single element array for scalar", "search", `{"query":["x"]}`, `{"query":"x"}`,
			[]string{"coerce_unwrap_single_element_array@$.query"}},
		{"number for string keeps exact text", "search", `{"query":"x","zip":10001}`, `{"query":"x","zip":"10001"}`,
			[]string{"coerce_scalar_to_string@$.zip"}},
		{"enum case", "search", `{"query":"x","unit":"Celsius"}`, `{"query":"x","unit":"celsius"}`,
			[]string{"coerce_enum_case_normalize@$.unit"}},
		{"enum string to number", "search", `{"query":"x","level":"2"}`, `{"query":"x","level":2}`,
			[]string{"coerce_enum_scalar_crossing@$.level"}},
		{"pydantic optional", "job", `{"name":"n","retries":"3"}`, `{"name":"n","retries":3}`,
			[]string{"coerce_string_to_integer@$.retries"}},
		{"$ref nested model", "job", `{"name":"n","window":{"start":"5","end":"9"}}`, `{"name":"n","window":{"start":5,"end":9}}`,
			[]string{"coerce_string_to_integer@$.window.start", "coerce_string_to_integer@$.window.end"}},
		{"$ref array items", "job", `{"name":"n","windows":[{"start":"1"}]}`, `{"name":"n","windows":[{"start":1}]}`,
			[]string{"coerce_string_to_integer@$.windows[0].start"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := runOne(t, c.tool, c.in, coercePolicy())
			if !r.Valid || !r.Repaired {
				t.Fatalf("not fixed: %+v", r)
			}
			assertJSONEqual(t, r.Arguments, c.want)
			if got := strings.Join(kinds(r), ","); got != strings.Join(c.kinds, ",") {
				t.Fatalf("records\n got  %s\n want %s", got, strings.Join(c.kinds, ","))
			}
		})
	}
}

func TestCoerceAbstains(t *testing.T) {
	cases := []struct{ name, tool, in string }{
		{"lossy fraction for integer", "search", `{"query":"x","limit":"2.5"}`},
		{"word for integer", "search", `{"query":"x","limit":"ten"}`},
		{"leading plus", "search", `{"query":"x","limit":"+4"}`},
		{"leading zero", "search", `{"query":"x","limit":"007"}`},
		{"yes is not a boolean", "search", `{"query":"x","exact":"yes"}`},
		{"null never coerced", "search", `{"query":null}`},
		{"accented letter is not a case match", "search", `{"query":"x","unit":"célsius"}`},
		{"enum with two case matches", "search", `{"query":"x","mode":"ab"}`},
		{"unknown enum value", "search", `{"query":"x","unit":"kelvin"}`},
		{"coerced value still breaks minimum", "search", `{"query":"x","limit":"0"}`},
		{"stringified object with extra key", "search", `{"query":"x","filter":"{\"lang\":\"go\",\"x\":1}"}`},
		{"multi-element array for scalar", "search", `{"query":["x","y"]}`},
		{"allOf is out of scope", "job", `{"name":"n","strictish":"4"}`},
		{"missing required is not a type fix", "search", `{"limit":"3"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := runOne(t, c.tool, c.in, coercePolicy())
			if r.Valid {
				t.Fatalf("must stay invalid, got %s", r.Arguments)
			}
			if len(kinds(r)) != 0 {
				t.Fatalf("must not record coercions on failure: %v", kinds(r))
			}
			if string(r.Arguments) != c.in {
				t.Fatalf("arguments changed on abstain:\n got  %s\n want %s", r.Arguments, c.in)
			}
			if r.Code != "schema_invalid" {
				t.Fatalf("code %q", r.Code)
			}
		})
	}
}

func TestCoerceAllOrNothing(t *testing.T) {
	in := `{"query":"x","limit":"5","unit":"kelvin"}`
	r := runOne(t, "search", in, coercePolicy())
	if r.Valid || string(r.Arguments) != in {
		t.Fatalf("partial coercion leaked: valid=%v args=%s", r.Valid, r.Arguments)
	}
}

func TestCoerceNeverTouchesValidValues(t *testing.T) {
	// zip is a string that looks like a number; it is valid and must stay a string.
	in := `{"query":"10","zip":"02134","limit":"3"}`
	r := runOne(t, "search", in, coercePolicy())
	if !r.Valid {
		t.Fatalf("%+v", r)
	}
	assertJSONEqual(t, r.Arguments, `{"query":"10","zip":"02134","limit":3}`)
}

func TestCoercePreservesFormattingOutsideEdits(t *testing.T) {
	in := "{\n  \"query\": \"x\",\n  \"limit\": \"10\"\n}"
	r := runOne(t, "search", in, coercePolicy())
	if want := "{\n  \"query\": \"x\",\n  \"limit\": 10\n}"; string(r.Arguments) != want {
		t.Fatalf("got %q", r.Arguments)
	}
}

func TestCoerceDisabledByDefault(t *testing.T) {
	r := runOne(t, "search", `{"query":"x","limit":"10"}`, DefaultPolicy())
	if r.Valid || r.Code != "schema_invalid" {
		t.Fatalf("default policy must not coerce: %+v", r)
	}
}

func TestCoerceToolAllowlist(t *testing.T) {
	p := DefaultPolicy()
	p.Coerce = &CoercePolicy{Tools: map[string]bool{"job": true}}
	if r := runOne(t, "search", `{"query":"x","limit":"10"}`, p); r.Valid {
		t.Fatal("tool outside allowlist was coerced")
	}
	if r := runOne(t, "job", `{"name":"n","retries":"3"}`, p); !r.Valid {
		t.Fatalf("allowlisted tool not coerced: %+v", r)
	}
}

func TestCoerceDisabledKind(t *testing.T) {
	p := DefaultPolicy()
	p.Coerce = &CoercePolicy{Disabled: map[string]bool{CoerceWrapInArray: true}}
	if r := runOne(t, "search", `{"query":"x","tags":"news"}`, p); r.Valid {
		t.Fatal("disabled kind was applied")
	}
	if r := runOne(t, "search", `{"query":"x","limit":"1"}`, p); !r.Valid {
		t.Fatal("other kinds must stay on")
	}
}

func TestCoerceAfterStructuralRepair(t *testing.T) {
	// R1 (trailing comma) then R3 (string to integer) in one call.
	r := runOne(t, "search", `{"query":"x","limit":"10",}`, coercePolicy())
	if !r.Valid {
		t.Fatalf("%+v", r)
	}
	assertJSONEqual(t, r.Arguments, `{"query":"x","limit":10}`)
	var levels []parser.RepairLevel
	for _, rec := range r.Repairs {
		levels = append(levels, rec.Level)
	}
	if len(levels) < 2 || levels[0] != parser.R1Deterministic || levels[len(levels)-1] != parser.R3SchemaCoercion {
		t.Fatalf("repair ladder order: %+v", r.Repairs)
	}
}

func TestCoerceRecordsHoldNoArgumentContent(t *testing.T) {
	r := runOne(t, "search", `{"query":"x","filter":"{\"lang\":\"secret-value\"}"}`, coercePolicy())
	b, _ := json.Marshal(r.Repairs)
	if strings.Contains(string(b), "secret-value") {
		t.Fatalf("record leaked content: %s", b)
	}
}

func FuzzCoerceNeverReturnsInvalid(f *testing.F) {
	for _, s := range []string{`{"query":"x","limit":"10"}`, `{"query":["x"]}`, `{"query":"x","ids":"7"}`, `{"query":"x","filter":"{}"}`} {
		f.Add(s)
	}
	ts, err := BuildToolSet([]protocol.Tool{{Name: "search", Parameters: json.RawMessage(coerceSearchSchema)}})
	if err != nil {
		f.Fatal(err)
	}
	pol := coercePolicy()
	f.Fuzz(func(t *testing.T, in string) {
		o := ValidateCalls([]Candidate{{Index: 0, Name: "search", Arguments: []byte(in)}}, ts, pol)
		for _, c := range o.Calls {
			if !c.Valid {
				continue
			}
			v, err := ts.ByName["search"].ValidateJSON(c.Arguments)
			if err != nil || len(v) != 0 {
				t.Fatalf("valid call fails schema: in=%q out=%q v=%v err=%v", in, c.Arguments, v, err)
			}
		}
	})
}

// BenchmarkCoerceFailurePath measures the local cost of fixing one call,
// which replaces a full regeneration round trip to the model.
func BenchmarkCoerceFailurePath(b *testing.B) {
	ts, err := BuildToolSet([]protocol.Tool{{Name: "search", Parameters: json.RawMessage(coerceSearchSchema)}})
	if err != nil {
		b.Fatal(err)
	}
	pol := coercePolicy()
	c := []Candidate{{Index: 0, Name: "search", Arguments: []byte(`{"query":"x","limit":"10","ids":"7","unit":"Celsius","filter":"{\"lang\":\"go\"}"}`)}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if o := ValidateCalls(c, ts, pol); !o.AllValid {
			b.Fatal(o.Message)
		}
	}
}
