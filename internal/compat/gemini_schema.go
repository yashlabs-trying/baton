package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// cleanSchema validates the Gemini schema dialect. Gemini cannot express
// union/conditional/ref/additionalProperties constraints; silently deleting
// them weakens the tool contract. The strict policy rejects the tool before
// any network call. Only non-semantic metadata ($schema) is removed.
func cleanSchema(raw json.RawMessage, toolName string) (json.RawMessage, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return raw, nil
	}
	// Fast path: only pay for decoding when an unsupported construct or
	// metadata keyword is actually present.
	if !bytes.Contains(raw, []byte(`"oneOf"`)) && !bytes.Contains(raw, []byte(`"anyOf"`)) &&
		!bytes.Contains(raw, []byte(`"allOf"`)) && !bytes.Contains(raw, []byte(`"not"`)) &&
		!bytes.Contains(raw, []byte(`"$ref"`)) && !bytes.Contains(raw, []byte(`"$defs"`)) &&
		!bytes.Contains(raw, []byte(`"definitions"`)) && !bytes.Contains(raw, []byte(`"additionalProperties"`)) &&
		!bytes.Contains(raw, []byte(`"patternProperties"`)) && !bytes.Contains(raw, []byte(`"dependentSchemas"`)) &&
		!bytes.Contains(raw, []byte(`"if"`)) && !bytes.Contains(raw, []byte(`"then"`)) &&
		!bytes.Contains(raw, []byte(`"else"`)) && !bytes.Contains(raw, []byte(`"$schema"`)) {
		return raw, nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%w: tool %q schema is not valid JSON: %v", ErrUnsupported, toolName, err)
	}
	unsupported := map[string]bool{
		"oneOf": true, "anyOf": true, "allOf": true, "not": true,
		"$ref": true, "$defs": true, "definitions": true,
		"additionalProperties": true, "patternProperties": true,
		"dependentSchemas": true, "if": true, "then": true, "else": true,
	}
	var walk func(any) error
	walk = func(x any) error {
		switch t := x.(type) {
		case map[string]any:
			for k, c := range t {
				if unsupported[k] {
					return fmt.Errorf("%w: tool %q uses unsupported Gemini JSON-Schema keyword %q", ErrUnsupported, toolName, k)
				}
				if k == "$schema" {
					delete(t, k)
					continue
				}
				if err := walk(c); err != nil {
					return err
				}
			}
		case []any:
			for _, c := range t {
				if err := walk(c); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(v); err != nil {
		return nil, err
	}
	if !bytes.Contains(raw, []byte(`"$schema"`)) {
		return raw, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}

var _ = strings.Contains
