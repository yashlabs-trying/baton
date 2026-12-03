package compat

// Phase 13 Gemini schema translation.
//
// Gemini function declarations take `parameters` in a subset of the OpenAPI
// 3.0 Schema object; tools arrive as JSON Schema. Each construct outside the
// subset is handled in exactly one way:
//
//   - exact translation: rewritten to an equivalent form inside the subset
//     (the same set of valid instances, independent of JSON Schema draft).
//     Always applied; recorded with Exact=true.
//   - relaxation: removed from the *generation* schema only. Permitted only
//     under geminiRelaxWithValidation, whose caller guarantees that every
//     returned call is validated against the client's original
//     (authoritative) schema. Recorded with Exact=false. Never the default.
//   - rejection: the tool is refused before any network call.
//
// The walk is keyword-position aware: only members of schema objects are
// treated as keywords, so a property *named* "not" or "if" is a name, not a
// keyword. Remote $refs are never fetched. Key order is preserved, because
// Gemini follows schema key order when generating.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type geminiPolicy int

const (
	geminiExactOnly geminiPolicy = iota
	// geminiRelaxClosedObjects additionally drops "additionalProperties":
	// false (closed objects) from the generation schema, and nothing else.
	geminiRelaxClosedObjects
	// geminiRelaxWithValidation drops any inexpressible construct. Library
	// and analysis use only; not reachable from configuration.
	geminiRelaxWithValidation
)

// SchemaChange records one transformation applied to a tool schema.
type SchemaChange struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	Exact bool   `json:"exact"`
}

type geminiTranslation struct {
	Schema  json.RawMessage
	Changes []SchemaChange
}

// geminiUnsupported are the keywords the conservative Gemini `parameters`
// dialect cannot carry (the set Baton has always refused).
var geminiUnsupported = map[string]bool{
	"oneOf": true, "anyOf": true, "allOf": true, "not": true,
	"$ref": true, "$defs": true, "definitions": true,
	"additionalProperties": true, "patternProperties": true,
	"dependentSchemas": true, "if": true, "then": true, "else": true,
}

// annotationKeys never affect which instances validate.
var annotationKeys = map[string]bool{
	"title": true, "description": true, "default": true, "examples": true,
	"example": true, "$comment": true, "deprecated": true, "readOnly": true, "writeOnly": true,
}

// ---- ordered JSON object model --------------------------------------------

type oobj struct {
	keys []string
	vals map[string]any
}

func (o *oobj) get(k string) (any, bool) { v, ok := o.vals[k]; return v, ok }
func (o *oobj) has(k string) bool        { _, ok := o.vals[k]; return ok }
func (o *oobj) set(k string, v any) {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
}
func (o *oobj) del(k string) {
	if _, ok := o.vals[k]; !ok {
		return
	}
	delete(o.vals, k)
	for i, kk := range o.keys {
		if kk == k {
			o.keys = append(o.keys[:i:i], o.keys[i+1:]...)
			break
		}
	}
}
func (o *oobj) clone() *oobj {
	c := &oobj{keys: append([]string(nil), o.keys...), vals: make(map[string]any, len(o.vals))}
	for k, v := range o.vals {
		c.vals[k] = deepClone(v)
	}
	return c
}

func deepClone(v any) any {
	switch t := v.(type) {
	case *oobj:
		return t.clone()
	case []any:
		c := make([]any, len(t))
		for i := range t {
			c[i] = deepClone(t[i])
		}
		return c
	default:
		return v
	}
}

func decodeOrdered(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := decodeOrderedValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing data after schema")
	}
	return v, nil
}

func decodeOrderedValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := &oobj{vals: map[string]any{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k := kt.(string)
				if o.has(k) {
					return nil, fmt.Errorf("duplicate key %q", k)
				}
				v, err := decodeOrderedValue(dec)
				if err != nil {
					return nil, err
				}
				o.set(k, v)
			}
			_, err := dec.Token()
			return o, err
		case '[':
			a := []any{}
			for dec.More() {
				v, err := decodeOrderedValue(dec)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err := dec.Token()
			return a, err
		}
		return nil, fmt.Errorf("unexpected delimiter %v", t)
	default:
		return tok, nil
	}
}

func encodeOrdered(buf *bytes.Buffer, v any) error {
	switch t := v.(type) {
	case *oobj:
		buf.WriteByte('{')
		for i, k := range t.keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			buf.Write(kb)
			buf.WriteByte(':')
			if err := encodeOrdered(buf, t.vals[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	case []any:
		buf.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := encodeOrdered(buf, e); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return err
		}
		buf.Write(b)
	}
	return nil
}

// ---- translation ----------------------------------------------------------

type gemTranslator struct {
	policy  geminiPolicy
	tool    string
	root    *oobj
	draft   string // "legacy" (draft-04..07), "modern" (2019-09, 2020-12) or ""
	changes []SchemaChange
	refs    []string // $ref expansion stack, for recursion detection
	inlines int      // $ref expansions performed
	nodes   int      // schema objects visited (after expansion)
}

// Expansion bounds: inlining copies referenced subtrees, so a schema whose
// definitions reference each other twice per level would expand
// exponentially ("billion laughs"). Real tool schemas stay far below these.
const (
	maxRefInlines  = 512
	maxSchemaNodes = 20000
)

func (t *gemTranslator) record(path, kind string, exact bool) {
	t.changes = append(t.changes, SchemaChange{Path: path, Kind: kind, Exact: exact})
}

func (t *gemTranslator) refuse(path, why string) error {
	return fmt.Errorf("%w: tool %q schema at %s: %s", ErrUnsupported, t.tool, cmpOr(path, "/"), why)
}

// relax drops a construct from the generation schema when the policy allows,
// otherwise refuses the tool.
func (t *gemTranslator) relax(o *oobj, key, path, kind string) error {
	allowed := t.policy == geminiRelaxWithValidation
	if t.policy == geminiRelaxClosedObjects && key == "additionalProperties" {
		v, _ := o.get(key)
		allowed = v == false
		kind = "closed_object"
	}
	if !allowed {
		return t.refuse(path, fmt.Sprintf("unsupported Gemini JSON-Schema keyword %q (%s)", key, kind))
	}
	o.del(key)
	t.record(path+"/"+escapePointer(key), kind, false)
	return nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func escapePointer(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func unescapePointer(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
}

func detectDraft(root *oobj) string {
	v, ok := root.get("$schema")
	if !ok {
		return ""
	}
	s, _ := v.(string)
	switch {
	case strings.Contains(s, "draft-04"), strings.Contains(s, "draft-06"), strings.Contains(s, "draft-07"):
		return "legacy"
	case strings.Contains(s, "2019-09"), strings.Contains(s, "2020-12"):
		return "modern"
	}
	return ""
}

// translateGeminiSchema applies exact translations (and, under the relax
// policy, recorded relaxations) and returns a schema inside the conservative
// Gemini dialect, or an ErrUnsupported error.
func translateGeminiSchema(raw json.RawMessage, toolName string, policy geminiPolicy) (geminiTranslation, error) {
	return translateGeminiSchemaDialect(raw, toolName, policy, false)
}

// translateGeminiSchemaDialect is translateGeminiSchema with an explicit
// interpretation of the OpenAPI "nullable" keyword in the source schema; it
// must match the gateway's authoritative validator
// (reliability.nullable_dialect).
func translateGeminiSchemaDialect(raw json.RawMessage, toolName string, policy geminiPolicy, openapiNullable bool) (geminiTranslation, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return geminiTranslation{Schema: raw}, nil
	}
	v, err := decodeOrdered(raw)
	if err != nil {
		return geminiTranslation{}, fmt.Errorf("%w: tool %q schema is not valid JSON: %v", ErrUnsupported, toolName, err)
	}
	root, ok := v.(*oobj)
	if !ok {
		return geminiTranslation{}, fmt.Errorf("%w: tool %q schema must be an object", ErrUnsupported, toolName)
	}
	t := &gemTranslator{policy: policy, tool: toolName, root: root, draft: detectDraft(root)}
	t.normalizeNullable(root, "", openapiNullable)
	out, err := t.node(root, "")
	if err != nil {
		return geminiTranslation{}, err
	}
	if len(t.changes) == 0 {
		return geminiTranslation{Schema: raw}, nil
	}
	var buf bytes.Buffer
	if err := encodeOrdered(&buf, out); err != nil {
		return geminiTranslation{}, err
	}
	return geminiTranslation{Schema: buf.Bytes(), Changes: t.changes}, nil
}

// node translates one schema object in place and returns it (possibly a
// different object, e.g. after $ref inlining).
func (t *gemTranslator) node(o *oobj, path string) (*oobj, error) {
	t.nodes++
	if t.nodes > maxSchemaNodes {
		return nil, t.refuse(path, "schema expands beyond the translation bound")
	}
	// 1. Pure annotations / meta keywords that never affect validation.
	for _, k := range []string{"$schema", "$comment"} {
		if o.has(k) {
			o.del(k)
			t.record(path+"/"+k, "drop_meta_keyword", true)
		}
	}
	if o.has("$id") {
		if path != "" || t.anyRef(t.root) {
			return nil, t.refuse(path, "$id changes reference resolution")
		}
		o.del("$id")
		t.record(path+"/$id", "drop_meta_keyword", true)
	}
	// 2. Local $ref inlining.
	if rv, ok := o.get("$ref"); ok {
		inl, err := t.inlineRef(o, rv, path)
		if err != nil {
			return nil, err
		}
		if inl == nil { // relaxed
			return o, nil
		}
		o = inl
	}
	// 3. allOf merge.
	if o.has("allOf") {
		if err := t.mergeAllOf(o, path); err != nil {
			return nil, err
		}
	}
	// 4. Nullable patterns.
	if err := t.nullableType(o, path); err != nil {
		return nil, err
	}
	for _, comb := range []string{"anyOf", "oneOf"} {
		if o.has(comb) {
			n, err := t.nullableUnion(o, comb, path)
			if err != nil {
				return nil, err
			}
			o = n
		}
	}
	// 5. const (string) -> enum.
	if cv, ok := o.get("const"); ok {
		if s, isStr := cv.(string); isStr && !o.has("enum") {
			o.del("const")
			o.set("enum", []any{s})
			t.record(path+"/const", "const_to_enum", true)
		}
	}
	// 6. additionalProperties true / {} is the default.
	if ap, ok := o.get("additionalProperties"); ok {
		switch a := ap.(type) {
		case bool:
			if a {
				o.del("additionalProperties")
				t.record(path+"/additionalProperties", "drop_default_additional_properties", true)
			}
		case *oobj:
			if len(a.keys) == 0 {
				o.del("additionalProperties")
				t.record(path+"/additionalProperties", "drop_default_additional_properties", true)
			}
		}
	}
	// 8. Recurse into subschemas the dialect can carry.
	if pv, ok := o.get("properties"); ok {
		if props, ok := pv.(*oobj); ok {
			for _, name := range append([]string(nil), props.keys...) {
				child, ok := props.vals[name].(*oobj)
				if !ok {
					if b, isBool := props.vals[name].(bool); isBool && b && t.policy == geminiRelaxWithValidation {
						props.vals[name] = &oobj{vals: map[string]any{}}
						t.record(path+"/properties/"+escapePointer(name), "boolean_true_schema", false)
						continue
					}
					return nil, t.refuse(path+"/properties/"+escapePointer(name), "boolean schemas are not expressible")
				}
				n, err := t.node(child, path+"/properties/"+escapePointer(name))
				if err != nil {
					return nil, err
				}
				props.vals[name] = n
			}
		}
	}
	if iv, ok := o.get("items"); ok {
		switch it := iv.(type) {
		case *oobj:
			n, err := t.node(it, path+"/items")
			if err != nil {
				return nil, err
			}
			o.set("items", n)
		case []any:
			if err := t.relax(o, "items", path, "tuple_items"); err != nil {
				return nil, err
			}
		}
	}
	// 9. Definitions become unused once every reference outside them has
	// been inlined (references inside definitions were followed as copies).
	if path == "" {
		for _, k := range []string{"$defs", "definitions"} {
			if !o.has(k) {
				continue
			}
			if t.refOutsideDefs(o) {
				return nil, t.refuse(path, "unresolved references remain")
			}
			o.del(k)
			t.record("/"+k, "drop_inlined_definitions", true)
		}
	}
	// 10. Whatever unsupported construct is left is relaxed or refused.
	for _, k := range append([]string(nil), o.keys...) {
		if !geminiUnsupported[k] {
			continue
		}
		if err := t.relax(o, k, path, "unsupported_keyword"); err != nil {
			return nil, err
		}
	}
	if tv, ok := o.get("type"); ok {
		if _, isArr := tv.([]any); isArr {
			if err := t.relax(o, "type", path, "type_union"); err != nil {
				return nil, err
			}
		}
	}
	return o, nil
}

func (t *gemTranslator) refOutsideDefs(root *oobj) bool {
	for _, k := range root.keys {
		if k == "$defs" || k == "definitions" {
			continue
		}
		if k == "$ref" || t.anyRef(root.vals[k]) {
			return true
		}
	}
	return false
}

// normalizeNullable makes the source schema's "nullable" keyword mean, for
// Gemini, exactly what the gateway's validator will enforce. Gemini's Schema
// follows OpenAPI 3.0, where "nullable": true admits null.
//
//   - json_schema dialect (default): JSON Schema defines no "nullable"; it is
//     an annotation and null stays invalid unless "type" allows it. Passing
//     it to Gemini would let the model emit nulls the contract rejects, so
//     it is removed (exact: the instance set is unchanged).
//   - openapi dialect: the validator adds null to the declared types, the
//     same meaning Gemini gives it, so "nullable": true passes through;
//     "nullable": false is the default and is dropped.
//
// Runs before translation, so nullable produced by the translator from null
// unions is never touched. Walks schema positions only.
func (t *gemTranslator) normalizeNullable(v any, path string, openapi bool) {
	o, ok := v.(*oobj)
	if !ok {
		return
	}
	if nv, ok := o.get("nullable"); ok {
		b, isBool := nv.(bool)
		switch {
		case openapi && isBool && b:
		case openapi:
			o.del("nullable")
			t.record(path+"/nullable", "drop_default_nullable", true)
		default:
			o.del("nullable")
			t.record(path+"/nullable", "drop_nullable_annotation_json_schema", true)
		}
	}
	for _, k := range append([]string(nil), o.keys...) {
		child := o.vals[k]
		cp := path + "/" + escapePointer(k)
		switch k {
		case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
			if m, ok := child.(*oobj); ok {
				for _, name := range m.keys {
					t.normalizeNullable(m.vals[name], cp+"/"+escapePointer(name), openapi)
				}
			}
		case "items", "additionalProperties", "not", "if", "then", "else", "contains", "propertyNames":
			t.normalizeNullable(child, cp, openapi)
		case "anyOf", "oneOf", "allOf", "prefixItems":
			if arr, ok := child.([]any); ok {
				for i, e := range arr {
					t.normalizeNullable(e, fmt.Sprintf("%s/%d", cp, i), openapi)
				}
			}
		}
		if k == "items" {
			if arr, ok := child.([]any); ok {
				for i, e := range arr {
					t.normalizeNullable(e, fmt.Sprintf("%s/%d", cp, i), openapi)
				}
			}
		}
	}
}

func (t *gemTranslator) anyRef(v any) bool {
	switch x := v.(type) {
	case *oobj:
		for _, k := range x.keys {
			if k == "$ref" {
				return true
			}
			if t.anyRef(x.vals[k]) {
				return true
			}
		}
	case []any:
		for _, e := range x {
			if t.anyRef(e) {
				return true
			}
		}
	}
	return false
}

// inlineRef replaces a local reference by a copy of its target. Siblings are
// handled per dialect: annotation-only siblings are dialect-independent and
// are kept; validation siblings are ignored in draft-04..07, applied
// conjunctively in 2019-09/2020-12, and ambiguous without $schema.
func (t *gemTranslator) inlineRef(o *oobj, rv any, path string) (*oobj, error) {
	ref, _ := rv.(string)
	var target any
	switch {
	case strings.HasPrefix(ref, "#/") && !strings.Contains(ref, "%"):
		// Any JSON Pointer into this document (definitions or, as some tool
		// catalogs do, a sibling such as #/properties/start). Percent-encoded
		// pointers are refused rather than decoded.
		parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
		var cur any = t.root
		for _, p := range parts {
			switch co := cur.(type) {
			case *oobj:
				cur, _ = co.get(unescapePointer(p))
			case []any:
				i, err := strconv.Atoi(p)
				if err != nil || i < 0 || i >= len(co) || (len(p) > 1 && p[0] == '0') {
					cur = nil
				} else {
					cur = co[i]
				}
			default:
				cur = nil
			}
			if cur == nil {
				break
			}
		}
		target = cur
	case ref == "#":
		target = nil // recursive by construction
		if t.policy != geminiRelaxWithValidation {
			return nil, t.refuse(path, "recursive $ref is not expressible")
		}
		o.del("$ref")
		t.record(path+"/$ref", "recursive_ref", false)
		return nil, nil
	default:
		// Remote and non-definition references are never fetched or guessed.
		return nil, t.refuse(path, fmt.Sprintf("$ref %q is not a local JSON Pointer", ref))
	}
	tobj, ok := target.(*oobj)
	if !ok {
		return nil, t.refuse(path, fmt.Sprintf("$ref %q does not resolve to a schema object", ref))
	}
	t.inlines++
	if t.inlines > maxRefInlines {
		return nil, t.refuse(path, "too many $ref expansions")
	}
	for _, r := range t.refs {
		if r == ref {
			if t.policy != geminiRelaxWithValidation {
				return nil, t.refuse(path, fmt.Sprintf("recursive $ref %q is not expressible", ref))
			}
			o.del("$ref")
			t.record(path+"/$ref", "recursive_ref", false)
			return nil, nil
		}
	}
	var validationSiblings []string
	for _, k := range o.keys {
		if k != "$ref" && !annotationKeys[k] {
			validationSiblings = append(validationSiblings, k)
		}
	}
	inl := tobj.clone()
	t.refs = append(t.refs, ref)
	inl2, err := t.node(inl, path)
	t.refs = t.refs[:len(t.refs)-1]
	if err != nil {
		return nil, err
	}
	inl = inl2
	if len(validationSiblings) > 0 {
		switch t.draft {
		case "legacy":
			// draft-04..07: keywords beside $ref are ignored by the spec.
			t.record(path, "ref_siblings_ignored_per_draft", true)
		case "modern":
			for _, k := range validationSiblings {
				if inl.has(k) && !jsonEqual(inl.vals[k], o.vals[k]) {
					return nil, t.refuse(path, fmt.Sprintf("$ref sibling %q conflicts with the referenced schema", k))
				}
				inl.set(k, deepClone(o.vals[k]))
			}
			t.record(path, "ref_siblings_conjunctive_merge", true)
		default:
			return nil, t.refuse(path, "$ref has validation siblings and no $schema declares how to treat them")
		}
	}
	// Annotation siblings describe this use site; they override the target's.
	for _, k := range o.keys {
		if annotationKeys[k] {
			inl.set(k, deepClone(o.vals[k]))
		}
	}
	t.record(path+"/$ref", "inline_local_ref", true)
	return inl, nil
}

// mergeAllOf folds allOf subschemas into the parent when no validation
// keyword appears on both sides (conjunction of disjoint keywords is the
// merged object). "required" is unioned (conjunction of requirements).
// Objects that constrain additional properties are not merged, because
// merging properties would change what counts as "additional".
func (t *gemTranslator) mergeAllOf(o *oobj, path string) error {
	av, _ := o.get("allOf")
	subs, ok := av.([]any)
	if !ok || len(subs) == 0 {
		return t.relax(o, "allOf", path, "malformed_allOf")
	}
	merged := o.clone()
	merged.del("allOf")
	for i, s := range subs {
		so, ok := s.(*oobj)
		if !ok {
			return t.relax(o, "allOf", path, "boolean_allOf_branch")
		}
		sp := fmt.Sprintf("%s/allOf/%d", path, i)
		n, err := t.node(so.clone(), sp)
		if err != nil {
			return err
		}
		for _, k := range n.keys {
			v := n.vals[k]
			if k == "additionalProperties" || k == "patternProperties" || k == "unevaluatedProperties" {
				return t.relax(o, "allOf", path, "allOf_with_additional_properties")
			}
			switch {
			case k == "required":
				merged.set(k, unionStrings(merged.vals[k], v))
			case annotationKeys[k]:
				if !merged.has(k) {
					merged.set(k, deepClone(v))
				}
			case k == "properties" && merged.has("properties"):
				mp, ok1 := merged.vals[k].(*oobj)
				np, ok2 := v.(*oobj)
				if !ok1 || !ok2 {
					return t.relax(o, "allOf", path, "allOf_properties_conflict")
				}
				for _, pn := range np.keys {
					if mp.has(pn) && !jsonEqual(mp.vals[pn], np.vals[pn]) {
						return t.relax(o, "allOf", path, "allOf_properties_conflict")
					}
					mp.set(pn, deepClone(np.vals[pn]))
				}
			case merged.has(k) && !jsonEqual(merged.vals[k], v):
				return t.relax(o, "allOf", path, "allOf_keyword_conflict")
			default:
				merged.set(k, deepClone(v))
			}
		}
	}
	if merged.has("additionalProperties") || merged.has("patternProperties") {
		return t.relax(o, "allOf", path, "allOf_with_additional_properties")
	}
	*o = *merged
	t.record(path+"/allOf", "merge_allOf", true)
	return nil
}

func unionStrings(a, b any) any {
	out := []any{}
	seen := map[string]bool{}
	for _, x := range []any{a, b} {
		arr, _ := x.([]any)
		for _, e := range arr {
			s, _ := e.(string)
			if !seen[s] {
				seen[s] = true
				out = append(out, e)
			}
		}
	}
	return out
}

func jsonEqual(a, b any) bool {
	var x, y bytes.Buffer
	if encodeOrdered(&x, a) != nil || encodeOrdered(&y, b) != nil {
		return false
	}
	// Key order is irrelevant to equality of schemas; compare canonically.
	var ca, cb any
	if json.Unmarshal(x.Bytes(), &ca) != nil || json.Unmarshal(y.Bytes(), &cb) != nil {
		return false
	}
	ja, _ := json.Marshal(ca)
	jb, _ := json.Marshal(cb)
	return bytes.Equal(ja, jb)
}

// nullableType rewrites "type": [X, "null"] as "type": X, "nullable": true.
func (t *gemTranslator) nullableType(o *oobj, path string) error {
	tv, ok := o.get("type")
	if !ok {
		return nil
	}
	arr, ok := tv.([]any)
	if !ok {
		return nil
	}
	if len(arr) == 1 {
		if s, ok := arr[0].(string); ok {
			o.set("type", s)
			t.record(path+"/type", "single_type_array", true)
		}
		return nil
	}
	if len(arr) != 2 || o.has("enum") || o.has("const") || o.has("nullable") {
		return nil // left for the generic unsupported handling
	}
	var other string
	nulls := 0
	for _, e := range arr {
		s, _ := e.(string)
		if s == "null" {
			nulls++
		} else {
			other = s
		}
	}
	if nulls != 1 || other == "" {
		return nil
	}
	o.set("type", other)
	o.set("nullable", true)
	t.record(path+"/type", "type_null_union_to_nullable", true)
	return nil
}

// nullableUnion rewrites {anyOf|oneOf: [S, {"type":"null"}]} (in either
// order, parent carrying only annotations) as S plus "nullable": true. S
// must have a single non-null type and no enum/const/nullable of its own, so
// it rejects null and the two branches are disjoint (oneOf == anyOf).
func (t *gemTranslator) nullableUnion(o *oobj, comb, path string) (*oobj, error) {
	bv, _ := o.get(comb)
	branches, ok := bv.([]any)
	if !ok || len(branches) != 2 {
		return o, nil
	}
	for _, k := range o.keys {
		if k != comb && !annotationKeys[k] {
			return o, nil
		}
	}
	var s *oobj
	nulls := 0
	for i, b := range branches {
		bo, ok := b.(*oobj)
		if !ok {
			return o, nil
		}
		if isNullSchema(bo) {
			nulls++
			continue
		}
		n, err := t.node(bo.clone(), fmt.Sprintf("%s/%s/%d", path, comb, i))
		if err != nil {
			return nil, err
		}
		s = n
	}
	if nulls != 1 || s == nil {
		return o, nil
	}
	ty, _ := s.get("type")
	if ts, ok := ty.(string); !ok || ts == "null" || s.has("enum") || s.has("const") || s.has("nullable") {
		return o, nil
	}
	for _, k := range s.keys {
		if geminiUnsupported[k] {
			return o, nil
		}
	}
	for _, k := range o.keys {
		if annotationKeys[k] {
			s.set(k, deepClone(o.vals[k]))
		}
	}
	s.set("nullable", true)
	t.record(path+"/"+comb, "null_union_to_nullable", true)
	return s, nil
}

func isNullSchema(o *oobj) bool {
	ty, ok := o.get("type")
	if !ok || ty != "null" {
		return false
	}
	for _, k := range o.keys {
		if k != "type" && !annotationKeys[k] {
			return false
		}
	}
	return true
}
