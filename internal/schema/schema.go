// Package schema implements the JSON Schema subset needed to validate model
// generated tool arguments. It is deliberately strict about JSON itself
// (duplicate keys, invalid UTF-8, non-finite numbers) and conservative about
// schema keywords: supported assertions are enforced, annotations are ignored,
// and unknown assertion keywords are recorded as warnings so they cannot be
// mistaken for validated constraints.
package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// Violation is one schema failure at a concrete JSON path.
type Violation struct {
	Path   string `json:"path"`
	Code   string `json:"code"`
	Detail string `json:"detail,omitempty"`
}

func (v Violation) String() string {
	if v.Detail == "" {
		return v.Path + ": " + v.Code
	}
	return v.Path + ": " + v.Code + " (" + v.Detail + ")"
}

// Schema is a compiled validation tree.
type Schema struct {
	root     *node
	defs     map[string]*node
	Warnings []string
	IDs      []string
}

// Compile parses and compiles a JSON Schema document.
func Compile(raw []byte) (*Schema, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty schema")
	}
	v, err := parser.DecodeStrict(raw, 128)
	if err != nil {
		return nil, fmt.Errorf("invalid schema JSON: %w", err)
	}
	if v.Kind != parser.VObject {
		// A boolean schema is legal JSON Schema; treat true as empty.
		if v.Kind == parser.VBool {
			s := &Schema{defs: map[string]*node{}}
			if v.Bool {
				s.root = &node{}
			} else {
				s.root = &node{falseSchema: true}
			}
			return s, nil
		}
		return nil, fmt.Errorf("schema must be an object or boolean")
	}
	c := &compiler{defs: map[string]*node{}}
	root, err := c.compile(v, "$")
	if err != nil {
		return nil, err
	}
	return &Schema{root: root, defs: c.defs, Warnings: c.warnings, IDs: c.ids}, nil
}

type compiler struct {
	defs     map[string]*node
	warnings []string
	ids      []string
}

func (c *compiler) compile(v *parser.Value, path string) (*node, error) {
	if v.Kind == parser.VBool {
		return &node{falseSchema: !v.Bool}, nil
	}
	if v.Kind != parser.VObject {
		return nil, fmt.Errorf("%s: schema must be an object", path)
	}
	n := &node{}
	for _, m := range v.Obj {
		switch m.Key {
		case "type":
			n.types = map[string]bool{}
			switch m.Value.Kind {
			case parser.VString:
				n.types[m.Value.Str] = true
			case parser.VArray:
				for _, t := range m.Value.Arr {
					if t.Kind != parser.VString {
						return nil, fmt.Errorf("%s.type: entries must be strings", path)
					}
					n.types[t.Str] = true
				}
			default:
				return nil, fmt.Errorf("%s.type: must be a string or array of strings", path)
			}
			for t := range n.types {
				switch t {
				case "object", "array", "string", "number", "integer", "boolean", "null":
				default:
					return nil, fmt.Errorf("%s.type: unsupported type %q", path, t)
				}
			}
		case "properties":
			if m.Value.Kind != parser.VObject {
				return nil, fmt.Errorf("%s.properties: must be an object", path)
			}
			n.properties = map[string]*node{}
			for _, p := range m.Value.Obj {
				child, err := c.compile(p.Value, path+".properties."+p.Key)
				if err != nil {
					return nil, err
				}
				n.properties[p.Key] = child
			}
		case "required":
			if m.Value.Kind != parser.VArray {
				return nil, fmt.Errorf("%s.required: must be an array", path)
			}
			for _, r := range m.Value.Arr {
				if r.Kind != parser.VString {
					return nil, fmt.Errorf("%s.required: entries must be strings", path)
				}
				n.required = append(n.required, r.Str)
			}
		case "additionalProperties":
			switch m.Value.Kind {
			case parser.VBool:
				b := m.Value.Bool
				n.additional = &b
			case parser.VObject:
				child, err := c.compile(m.Value, path+".additionalProperties")
				if err != nil {
					return nil, err
				}
				n.additionalSchema = child
			default:
				return nil, fmt.Errorf("%s.additionalProperties: must be boolean or schema", path)
			}
		case "items":
			child, err := c.compile(m.Value, path+".items")
			if err != nil {
				return nil, err
			}
			n.items = child
		case "enum":
			if m.Value.Kind != parser.VArray {
				return nil, fmt.Errorf("%s.enum: must be an array", path)
			}
			n.enum = m.Value.Arr
		case "const":
			n.constValue = m.Value
		case "minimum":
			f, ok := numberValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.minimum: must be a number", path)
			}
			n.minimum = &f
		case "maximum":
			f, ok := numberValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.maximum: must be a number", path)
			}
			n.maximum = &f
		case "exclusiveMinimum":
			f, ok := numberValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.exclusiveMinimum: must be a number", path)
			}
			n.exclusiveMin = &f
		case "exclusiveMaximum":
			f, ok := numberValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.exclusiveMaximum: must be a number", path)
			}
			n.exclusiveMax = &f
		case "minLength":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.minLength: must be an integer", path)
			}
			n.minLength = &i
		case "maxLength":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.maxLength: must be an integer", path)
			}
			n.maxLength = &i
		case "pattern":
			if m.Value.Kind != parser.VString {
				return nil, fmt.Errorf("%s.pattern: must be a string", path)
			}
			re, err := regexp.Compile(m.Value.Str)
			if err != nil {
				return nil, fmt.Errorf("%s.pattern: %w", path, err)
			}
			n.pattern = re
		case "minItems":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.minItems: must be an integer", path)
			}
			n.minItems = &i
		case "maxItems":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.maxItems: must be an integer", path)
			}
			n.maxItems = &i
		case "uniqueItems":
			if m.Value.Kind != parser.VBool {
				return nil, fmt.Errorf("%s.uniqueItems: must be boolean", path)
			}
			n.uniqueItems = m.Value.Bool
		case "minProperties":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.minProperties: must be an integer", path)
			}
			n.minProperties = &i
		case "maxProperties":
			i, ok := intValue(m.Value)
			if !ok {
				return nil, fmt.Errorf("%s.maxProperties: must be an integer", path)
			}
			n.maxProperties = &i
		case "anyOf":
			children, err := c.compileList(m.Value, path+".anyOf")
			if err != nil {
				return nil, err
			}
			n.anyOf = children
		case "allOf":
			children, err := c.compileList(m.Value, path+".allOf")
			if err != nil {
				return nil, err
			}
			n.allOf = children
		case "oneOf":
			children, err := c.compileList(m.Value, path+".oneOf")
			if err != nil {
				return nil, err
			}
			n.oneOf = children
		case "not":
			child, err := c.compile(m.Value, path+".not")
			if err != nil {
				return nil, err
			}
			n.not = child
		case "$ref":
			if m.Value.Kind != parser.VString {
				return nil, fmt.Errorf("%s.$ref: must be a string", path)
			}
			n.ref = m.Value.Str
		case "$defs", "definitions":
			if m.Value.Kind != parser.VObject {
				return nil, fmt.Errorf("%s.%s: must be an object", path, m.Key)
			}
			for _, d := range m.Value.Obj {
				child, err := c.compile(d.Value, path+"."+m.Key+"."+d.Key)
				if err != nil {
					return nil, err
				}
				c.defs[d.Key] = child
			}
		case "$schema", "$id", "title", "description", "default", "examples",
			"deprecated", "readOnly", "writeOnly", "$comment", "format",
			"contentMediaType", "contentEncoding", "contentSchema":
			c.ids = append(c.ids, m.Key)
		default:
			c.warnings = append(c.warnings, fmt.Sprintf("%s: unsupported keyword %q (not enforced)", path, m.Key))
		}
	}
	return n, nil
}

func (c *compiler) compileList(v *parser.Value, path string) ([]*node, error) {
	if v.Kind != parser.VArray || len(v.Arr) == 0 {
		return nil, fmt.Errorf("%s: must be a non-empty array", path)
	}
	out := make([]*node, 0, len(v.Arr))
	for i, item := range v.Arr {
		child, err := c.compile(item, fmt.Sprintf("%s[%d]", path, i))
		if err != nil {
			return nil, err
		}
		out = append(out, child)
	}
	return out, nil
}

type node struct {
	falseSchema      bool
	types            map[string]bool
	properties       map[string]*node
	required         []string
	additional       *bool
	additionalSchema *node
	items            *node
	enum             []*parser.Value
	constValue       *parser.Value
	minimum          *float64
	maximum          *float64
	exclusiveMin     *float64
	exclusiveMax     *float64
	minLength        *int
	maxLength        *int
	pattern          *regexp.Regexp
	minItems         *int
	maxItems         *int
	uniqueItems      bool
	minProperties    *int
	maxProperties    *int
	anyOf            []*node
	allOf            []*node
	oneOf            []*node
	not              *node
	ref              string
}

// Validate checks decoded arguments against the compiled schema.
func (s *Schema) Validate(v *parser.Value) []Violation {
	if s == nil || s.root == nil {
		return nil
	}
	var out []Violation
	s.validate(s.root, v, "$", 0, &out)
	return out
}

// ValidateJSON decodes raw arguments strictly and validates them.
func (s *Schema) ValidateJSON(raw []byte) ([]Violation, error) {
	v, err := parser.DecodeStrict(raw, 64)
	if err != nil {
		return nil, err
	}
	return s.Validate(v), nil
}

func (s *Schema) validate(n *node, v *parser.Value, path string, depth int, out *[]Violation) {
	if n == nil {
		return
	}
	if depth > 128 {
		*out = append(*out, Violation{Path: path, Code: "schema_ref_cycle"})
		return
	}
	if n.falseSchema {
		*out = append(*out, Violation{Path: path, Code: "schema_false"})
		return
	}
	if n.ref != "" {
		target := s.resolve(n.ref)
		if target == nil {
			*out = append(*out, Violation{Path: path, Code: "schema_ref_unresolved", Detail: n.ref})
			return
		}
		s.validate(target, v, path, depth+1, out)
		return
	}
	if len(n.types) > 0 && !typeMatches(n.types, v) {
		*out = append(*out, Violation{Path: path, Code: "schema_type", Detail: "expected " + typeList(n.types) + ", got " + v.KindName()})
		return
	}
	if n.constValue != nil && !valuesEqual(n.constValue, v) {
		*out = append(*out, Violation{Path: path, Code: "schema_const"})
	}
	if len(n.enum) > 0 {
		ok := false
		for _, e := range n.enum {
			if valuesEqual(e, v) {
				ok = true
				break
			}
		}
		if !ok {
			*out = append(*out, Violation{Path: path, Code: "schema_enum"})
		}
	}
	for _, fn := range n.allOf {
		s.validate(fn, v, path, depth+1, out)
	}
	if len(n.anyOf) > 0 {
		anyOK := false
		for _, fn := range n.anyOf {
			var sub []Violation
			s.validate(fn, v, path, depth+1, &sub)
			if len(sub) == 0 {
				anyOK = true
				break
			}
		}
		if !anyOK {
			*out = append(*out, Violation{Path: path, Code: "schema_any_of"})
		}
	}
	if len(n.oneOf) > 0 {
		matches := 0
		for _, fn := range n.oneOf {
			var sub []Violation
			s.validate(fn, v, path, depth+1, &sub)
			if len(sub) == 0 {
				matches++
			}
		}
		if matches != 1 {
			*out = append(*out, Violation{Path: path, Code: "schema_one_of", Detail: fmt.Sprintf("%d branches matched", matches)})
		}
	}
	if n.not != nil {
		var sub []Violation
		s.validate(n.not, v, path, depth+1, &sub)
		if len(sub) == 0 {
			*out = append(*out, Violation{Path: path, Code: "schema_not"})
		}
	}

	switch v.Kind {
	case parser.VObject:
		if n.minProperties != nil && len(v.Obj) < *n.minProperties {
			*out = append(*out, Violation{Path: path, Code: "schema_min_properties"})
		}
		if n.maxProperties != nil && len(v.Obj) > *n.maxProperties {
			*out = append(*out, Violation{Path: path, Code: "schema_max_properties"})
		}
		present := make(map[string]bool, len(v.Obj))
		for _, m := range v.Obj {
			present[m.Key] = true
			if prop, ok := n.properties[m.Key]; ok {
				s.validate(prop, m.Value, path+"."+m.Key, depth+1, out)
				continue
			}
			if n.additionalSchema != nil {
				s.validate(n.additionalSchema, m.Value, path+"."+m.Key, depth+1, out)
				continue
			}
			if n.additional != nil && !*n.additional {
				*out = append(*out, Violation{Path: path + "." + m.Key, Code: "schema_additional"})
			}
		}
		for _, req := range n.required {
			if !present[req] {
				*out = append(*out, Violation{Path: path + "." + req, Code: "schema_required"})
			}
		}
	case parser.VArray:
		if n.minItems != nil && len(v.Arr) < *n.minItems {
			*out = append(*out, Violation{Path: path, Code: "schema_min_items"})
		}
		if n.maxItems != nil && len(v.Arr) > *n.maxItems {
			*out = append(*out, Violation{Path: path, Code: "schema_max_items"})
		}
		if n.uniqueItems {
			for i := 0; i < len(v.Arr); i++ {
				for j := i + 1; j < len(v.Arr); j++ {
					if valuesEqual(v.Arr[i], v.Arr[j]) {
						*out = append(*out, Violation{Path: fmt.Sprintf("%s[%d]", path, j), Code: "schema_unique"})
					}
				}
			}
		}
		if n.items != nil {
			for i, item := range v.Arr {
				s.validate(n.items, item, fmt.Sprintf("%s[%d]", path, i), depth+1, out)
			}
		}
	case parser.VString:
		l := utf8.RuneCountInString(v.Str)
		if n.minLength != nil && l < *n.minLength {
			*out = append(*out, Violation{Path: path, Code: "schema_min_length", Detail: fmt.Sprintf("%d < %d", l, *n.minLength)})
		}
		if n.maxLength != nil && l > *n.maxLength {
			*out = append(*out, Violation{Path: path, Code: "schema_max_length", Detail: fmt.Sprintf("%d > %d", l, *n.maxLength)})
		}
		if n.pattern != nil && !n.pattern.MatchString(v.Str) {
			*out = append(*out, Violation{Path: path, Code: "schema_pattern"})
		}
	case parser.VNumber:
		f, err := strconv.ParseFloat(string(v.Num), 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			*out = append(*out, Violation{Path: path, Code: "schema_number_invalid"})
			return
		}
		if n.minimum != nil && f < *n.minimum {
			*out = append(*out, Violation{Path: path, Code: "schema_minimum"})
		}
		if n.maximum != nil && f > *n.maximum {
			*out = append(*out, Violation{Path: path, Code: "schema_maximum"})
		}
		if n.exclusiveMin != nil && f <= *n.exclusiveMin {
			*out = append(*out, Violation{Path: path, Code: "schema_exclusive_minimum"})
		}
		if n.exclusiveMax != nil && f >= *n.exclusiveMax {
			*out = append(*out, Violation{Path: path, Code: "schema_exclusive_maximum"})
		}
	}
}

func (s *Schema) resolve(ref string) *node {
	if !strings.HasPrefix(ref, "#/") {
		return nil
	}
	parts := strings.Split(strings.TrimPrefix(ref, "#/"), "/")
	if len(parts) == 2 && (parts[0] == "$defs" || parts[0] == "definitions") {
		return s.defs[parts[1]]
	}
	return nil
}

func typeMatches(types map[string]bool, v *parser.Value) bool {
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

func typeList(types map[string]bool) string {
	out := make([]string, 0, len(types))
	for t := range types {
		out = append(out, t)
	}
	sort.Strings(out)
	return strings.Join(out, "|")
}

func numberValue(v *parser.Value) (float64, bool) {
	if v.Kind != parser.VNumber {
		return 0, false
	}
	f, err := strconv.ParseFloat(string(v.Num), 64)
	return f, err == nil
}

func intValue(v *parser.Value) (int, bool) {
	if v.Kind != parser.VNumber {
		return 0, false
	}
	f, err := strconv.ParseFloat(string(v.Num), 64)
	if err != nil || f != math.Trunc(f) || f > math.MaxInt32 || f < math.MinInt32 {
		return 0, false
	}
	return int(f), true
}

func valuesEqual(a, b *parser.Value) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case parser.VNull:
		return true
	case parser.VBool:
		return a.Bool == b.Bool
	case parser.VString:
		return a.Str == b.Str
	case parser.VNumber:
		af, aerr := strconv.ParseFloat(string(a.Num), 64)
		bf, berr := strconv.ParseFloat(string(b.Num), 64)
		return aerr == nil && berr == nil && af == bf
	case parser.VArray:
		if len(a.Arr) != len(b.Arr) {
			return false
		}
		for i := range a.Arr {
			if !valuesEqual(a.Arr[i], b.Arr[i]) {
				return false
			}
		}
		return true
	case parser.VObject:
		if len(a.Obj) != len(b.Obj) {
			return false
		}
		bm := map[string]*parser.Value{}
		for _, m := range b.Obj {
			bm[m.Key] = m.Value
		}
		for _, m := range a.Obj {
			bv, ok := bm[m.Key]
			if !ok || !valuesEqual(m.Value, bv) {
				return false
			}
		}
		return true
	}
	return false
}

// RootRejectsAdditionalProperties reports whether this compiled validator will
// itself reject an unknown top-level property: the root is an object schema
// node with additionalProperties:false and no $ref (a $ref node short-circuits
// and ignores sibling keywords in this validator). Model-aware schema
// intelligence uses it as the completeness gate before it removes that keyword
// from the model-facing copy of a schema.
func (s *Schema) RootRejectsAdditionalProperties() bool {
	if s == nil || s.root == nil || s.root.falseSchema || s.root.ref != "" {
		return false
	}
	return s.root.additional != nil && !*s.root.additional && s.root.additionalSchema == nil
}

// Summary renders violations compactly for error details.
func Summary(vs []Violation) string {
	if len(vs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		parts = append(parts, v.String())
	}
	return strings.Join(parts, "; ")
}

// MustCompile is a test helper.
func MustCompile(raw string) *Schema {
	s, err := Compile([]byte(raw))
	if err != nil {
		panic(err)
	}
	return s
}

var _ = json.Valid
