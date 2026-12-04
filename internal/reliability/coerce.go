package reliability

import (
	"bytes"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

// Schema-guided coercion (R3).
//
// Open-weight models often emit tool arguments that are valid JSON but fail
// the tool schema on type alone: {"limit": "10"} for an integer, {"tags":
// "a"} for an array, {"filter": "{\"x\":1}"} for an object, or "Celsius" for
// the enum value "celsius". R1/R2 only repair broken bytes, so these calls
// previously failed with schema_invalid and cost a regeneration round trip.
//
// R3 fixes them locally under four rules:
//
//  1. Lossless only. Every coercion keeps the model's value exactly (text of
//     a number, decoded JSON in a string, a scalar wrapped in a one-element
//     array). Nothing is dropped, defaulted, rounded, renamed or invented.
//  2. Only where the authoritative validator reported a type, enum, or
//     nullable anyOf/oneOf failure. A value that already validates is never
//     touched.
//  3. All or nothing. The coerced arguments must pass the original compiled
//     schema with zero violations; otherwise the original arguments and the
//     original failure are kept.
//  4. Recorded. Each coercion yields a RepairRecord with its kind and JSON
//     path (structure only, never argument content).
//
// The walker understands plain type/enum/properties/items/additionalProperties,
// local $ref into $defs/definitions, and the anyOf/oneOf [{T}, {"type":
// "null"}] shape that Pydantic emits for Optional fields. It abstains under
// any other composition (allOf, not, if, multi-branch unions, $ref with
// assertion siblings).

// Coercion kinds. Operators can disable any of them individually.
const (
	CoerceStringToInteger    = "string_to_integer"
	CoerceStringToNumber     = "string_to_number"
	CoerceStringToBoolean    = "string_to_boolean"
	CoerceDecodeJSONString   = "decode_json_string"
	CoerceScalarToString     = "scalar_to_string"
	CoerceWrapInArray        = "wrap_in_array"
	CoerceUnwrapSingleArray  = "unwrap_single_element_array"
	CoerceEnumCaseNormalize  = "enum_case_normalize"
	CoerceEnumScalarCrossing = "enum_scalar_crossing"
)

// CoercionKinds lists every coercion kind, for configuration validation.
var CoercionKinds = []string{
	CoerceStringToInteger, CoerceStringToNumber, CoerceStringToBoolean,
	CoerceDecodeJSONString, CoerceScalarToString, CoerceWrapInArray,
	CoerceUnwrapSingleArray, CoerceEnumCaseNormalize, CoerceEnumScalarCrossing,
}

// CoercePolicy enables R3. Nil disables it. An empty Tools set applies it to
// every tool; Disabled removes individual coercion kinds.
type CoercePolicy struct {
	Tools    map[string]bool
	Disabled map[string]bool
}

func (p *CoercePolicy) allows(tool string) bool {
	return p != nil && (len(p.Tools) == 0 || p.Tools[tool])
}

func (p *CoercePolicy) kindOn(kind string) bool {
	return p == nil || !p.Disabled[kind]
}

const (
	coerceMaxRounds   = 4
	coerceMaxRefDepth = 16
	coerceMaxDepth    = 64
)

// coerceToSchema returns coerced arguments that validate against sc with zero
// violations, plus one record per coercion. It returns ok=false, and the
// input unchanged, when it cannot reach a fully valid result.
func coerceToSchema(tool string, args, rawSchema []byte, sc *schema.Schema, violations []schema.Violation, p *CoercePolicy) ([]byte, []parser.RepairRecord, bool) {
	if !p.allows(tool) || sc == nil || len(rawSchema) == 0 || len(violations) == 0 {
		return args, nil, false
	}
	root, err := parser.DecodeStrict(rawSchema, coerceMaxDepth)
	if err != nil || root.Kind != parser.VObject {
		return args, nil, false
	}
	w := &coerceWalker{root: root, policy: p}
	cur := args
	var records []parser.RepairRecord
	for round := 0; round < coerceMaxRounds; round++ {
		targets := coercionTargets(violations)
		if len(targets) == 0 {
			return args, nil, false
		}
		val, err := parser.DecodeStrict(cur, coerceMaxDepth)
		if err != nil {
			return args, nil, false
		}
		w.targets, w.edits = targets, nil
		w.walk(val, root, "$", 0)
		if len(w.edits) == 0 {
			return args, nil, false
		}
		next, ok := applyEdits(cur, w.edits)
		if !ok || bytes.Equal(next, cur) {
			return args, nil, false
		}
		for _, e := range w.edits {
			records = append(records, parser.RepairRecord{
				Level: parser.R3SchemaCoercion, Kind: "coerce_" + e.kind, Detail: e.path,
				BeforeLen: e.end - e.start, AfterLen: len(e.repl), Offset: e.start,
			})
		}
		cur = next
		violations, err = sc.ValidateJSON(cur)
		if err != nil {
			return args, nil, false
		}
		if len(violations) == 0 {
			return cur, records, true
		}
	}
	return args, nil, false
}

// coercionTargets is the set of paths where R3 may act.
func coercionTargets(vs []schema.Violation) map[string]bool {
	out := map[string]bool{}
	for _, v := range vs {
		switch v.Code {
		case "schema_type", "schema_enum", "schema_any_of", "schema_one_of":
			out[v.Path] = true
		}
	}
	return out
}

type coerceEdit struct {
	start, end int
	repl       []byte
	kind, path string
}

type coerceWalker struct {
	root    *parser.Value
	policy  *CoercePolicy
	targets map[string]bool
	edits   []coerceEdit
}

func (w *coerceWalker) walk(v, node *parser.Value, path string, depth int) {
	if depth > coerceMaxDepth {
		return
	}
	n := w.effective(node)
	if n == nil {
		return
	}
	if w.targets[path] {
		if repl, kind, ok := w.coerce(v, n); ok {
			w.edits = append(w.edits, coerceEdit{start: v.Start, end: v.End, repl: repl, kind: kind, path: path})
			return
		}
	}
	switch v.Kind {
	case parser.VObject:
		props := member(n, "properties")
		addl := member(n, "additionalProperties")
		for _, m := range v.Obj {
			var child *parser.Value
			if props != nil && props.Kind == parser.VObject {
				child = member(props, m.Key)
			}
			if child == nil && addl != nil && addl.Kind == parser.VObject {
				child = addl
			}
			if child != nil {
				w.walk(m.Value, child, path+"."+m.Key, depth+1)
			}
		}
	case parser.VArray:
		items := member(n, "items")
		if items == nil || items.Kind != parser.VObject {
			return
		}
		for i, it := range v.Arr {
			w.walk(it, items, path+"["+strconv.Itoa(i)+"]", depth+1)
		}
	}
}

// annotationKeys may sit next to $ref without changing what it validates.
var annotationKeys = map[string]bool{
	"$ref": true, "description": true, "title": true, "default": true,
	"examples": true, "$comment": true, "deprecated": true, "readOnly": true, "writeOnly": true,
}

// effective resolves a schema node to the single plain node R3 reasons about,
// or nil when the node's semantics are outside what R3 handles.
func (w *coerceWalker) effective(node *parser.Value) *parser.Value {
	for i := 0; i < coerceMaxRefDepth; i++ {
		if node == nil || node.Kind != parser.VObject {
			return nil
		}
		if ref := member(node, "$ref"); ref != nil {
			for _, m := range node.Obj {
				if !annotationKeys[m.Key] {
					return nil
				}
			}
			if ref.Kind != parser.VString {
				return nil
			}
			node = w.resolveRef(ref.Str)
			continue
		}
		for _, k := range []string{"allOf", "not", "if", "then", "else", "dependentSchemas", "prefixItems", "const"} {
			if member(node, k) != nil {
				return nil
			}
		}
		anyOf, oneOf := member(node, "anyOf"), member(node, "oneOf")
		if anyOf == nil && oneOf == nil {
			return node
		}
		if (anyOf != nil && oneOf != nil) || member(node, "type") != nil || member(node, "enum") != nil {
			return nil
		}
		branches := anyOf
		if branches == nil {
			branches = oneOf
		}
		next := nullableBranch(branches)
		if next == nil {
			return nil
		}
		node = next
	}
	return nil
}

// nullableBranch returns the single non-null branch of [{T}, {"type":"null"}].
func nullableBranch(list *parser.Value) *parser.Value {
	if list == nil || list.Kind != parser.VArray || len(list.Arr) != 2 {
		return nil
	}
	var other *parser.Value
	nulls := 0
	for _, b := range list.Arr {
		if b.Kind != parser.VObject {
			return nil
		}
		t := member(b, "type")
		if t != nil && t.Kind == parser.VString && t.Str == "null" && len(b.Obj) == 1 {
			nulls++
			continue
		}
		other = b
	}
	if nulls != 1 || other == nil {
		return nil
	}
	return other
}

func (w *coerceWalker) resolveRef(ref string) *parser.Value {
	for _, prefix := range []string{"#/$defs/", "#/definitions/"} {
		if !strings.HasPrefix(ref, prefix) {
			continue
		}
		name := strings.TrimPrefix(ref, prefix)
		if name == "" || strings.Contains(name, "/") {
			return nil
		}
		name = strings.ReplaceAll(strings.ReplaceAll(name, "~1", "/"), "~0", "~")
		defs := member(w.root, strings.TrimSuffix(strings.TrimPrefix(prefix, "#/"), "/"))
		if defs == nil || defs.Kind != parser.VObject {
			return nil
		}
		return member(defs, name)
	}
	return nil
}

// coerce proposes a lossless replacement for v under node n.
func (w *coerceWalker) coerce(v, n *parser.Value) ([]byte, string, bool) {
	types := typeSet(n)
	if len(types) > 0 && !kindMatches(types, v) {
		return w.coerceType(v, types)
	}
	if enum := member(n, "enum"); enum != nil && enum.Kind == parser.VArray {
		return w.coerceEnum(v, enum)
	}
	return nil, "", false
}

func (w *coerceWalker) ok(kind string) bool { return w.policy.kindOn(kind) }

func (w *coerceWalker) coerceType(v *parser.Value, types map[string]bool) ([]byte, string, bool) {
	switch v.Kind {
	case parser.VString:
		s := strings.TrimSpace(v.Str)
		if w.ok(CoerceDecodeJSONString) && ((types["object"] && strings.HasPrefix(s, "{")) || (types["array"] && strings.HasPrefix(s, "["))) {
			if inner, err := parser.DecodeStrict([]byte(s), coerceMaxDepth); err == nil && kindMatches(types, inner) {
				return []byte(s), CoerceDecodeJSONString, true
			}
		}
		if types["integer"] && w.ok(CoerceStringToInteger) && jsonInteger.MatchString(s) {
			return []byte(s), CoerceStringToInteger, true
		}
		if types["number"] && w.ok(CoerceStringToNumber) && finiteJSONNumber(s) {
			return []byte(s), CoerceStringToNumber, true
		}
		if types["boolean"] && w.ok(CoerceStringToBoolean) {
			if l := strings.ToLower(s); l == "true" || l == "false" {
				return []byte(l), CoerceStringToBoolean, true
			}
		}
	case parser.VNumber, parser.VBool:
		if types["string"] && w.ok(CoerceScalarToString) {
			return []byte(strconv.Quote(string(bytes.TrimSpace(v.Raw)))), CoerceScalarToString, true
		}
	case parser.VArray:
		if len(v.Arr) == 1 && kindMatches(types, v.Arr[0]) && w.ok(CoerceUnwrapSingleArray) {
			return append([]byte(nil), v.Arr[0].Raw...), CoerceUnwrapSingleArray, true
		}
		return nil, "", false
	case parser.VNull:
		return nil, "", false
	}
	if types["array"] && w.ok(CoerceWrapInArray) {
		out := make([]byte, 0, len(v.Raw)+2)
		out = append(out, '[')
		out = append(out, v.Raw...)
		return append(out, ']'), CoerceWrapInArray, true
	}
	return nil, "", false
}

func (w *coerceWalker) coerceEnum(v, enum *parser.Value) ([]byte, string, bool) {
	var hit *parser.Value
	var kind string
	hits := 0
	for _, e := range enum.Arr {
		switch {
		case v.Kind == parser.VString && e.Kind == parser.VString && w.ok(CoerceEnumCaseNormalize) &&
			e.Str != v.Str && strings.EqualFold(e.Str, strings.TrimSpace(v.Str)):
			hit, kind = e, CoerceEnumCaseNormalize
			hits++
		case v.Kind == parser.VString && e.Kind == parser.VNumber && w.ok(CoerceEnumScalarCrossing) &&
			string(e.Num) == strings.TrimSpace(v.Str):
			hit, kind = e, CoerceEnumScalarCrossing
			hits++
		case v.Kind == parser.VNumber && e.Kind == parser.VString && w.ok(CoerceEnumScalarCrossing) &&
			e.Str == string(v.Num):
			hit, kind = e, CoerceEnumScalarCrossing
			hits++
		}
	}
	if hits != 1 {
		return nil, "", false
	}
	return append([]byte(nil), hit.Raw...), kind, true
}

func typeSet(n *parser.Value) map[string]bool {
	t := member(n, "type")
	if t == nil {
		return nil
	}
	out := map[string]bool{}
	switch t.Kind {
	case parser.VString:
		out[t.Str] = true
	case parser.VArray:
		for _, e := range t.Arr {
			if e.Kind == parser.VString {
				out[e.Str] = true
			}
		}
	}
	return out
}

// kindMatches mirrors the validator's type test.
func kindMatches(types map[string]bool, v *parser.Value) bool {
	switch v.Kind {
	case parser.VObject:
		return types["object"]
	case parser.VArray:
		return types["array"]
	case parser.VString:
		return types["string"]
	case parser.VBool:
		return types["boolean"]
	case parser.VNull:
		return types["null"]
	case parser.VNumber:
		if types["number"] {
			return true
		}
		if types["integer"] {
			f, err := strconv.ParseFloat(string(v.Num), 64)
			return err == nil && !math.IsInf(f, 0) && f == math.Trunc(f)
		}
	}
	return false
}

var (
	jsonInteger = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,30})$`)
	jsonNumber  = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
)

func finiteJSONNumber(s string) bool {
	if len(s) > 64 || !jsonNumber.MatchString(s) {
		return false
	}
	f, err := strconv.ParseFloat(s, 64)
	return err == nil && !math.IsInf(f, 0) && !math.IsNaN(f)
}

func member(obj *parser.Value, key string) *parser.Value {
	if obj == nil || obj.Kind != parser.VObject {
		return nil
	}
	for _, m := range obj.Obj {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

// applyEdits splices non-overlapping replacements into b.
func applyEdits(b []byte, edits []coerceEdit) ([]byte, bool) {
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var out bytes.Buffer
	pos := 0
	for _, e := range edits {
		if e.start < pos || e.end > len(b) || e.start > e.end {
			return nil, false
		}
		out.Write(b[pos:e.start])
		out.Write(e.repl)
		pos = e.end
	}
	out.Write(b[pos:])
	return out.Bytes(), true
}
