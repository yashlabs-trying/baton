package schema

import "testing"

func TestPhase136PropertyNames(t *testing.T) {
	t.Run("pattern", func(t *testing.T) {
		sc := MustCompile(`{"type":"object","propertyNames":{"pattern":"^[a-z]+$"},"additionalProperties":true}`)
		valid(t, sc, `{"alpha":1,"beta":2}`)
		invalid(t, sc, `{"Alpha":1}`, "schema_property_names")
	})
	t.Run("length", func(t *testing.T) {
		sc := MustCompile(`{"type":"object","propertyNames":{"minLength":2,"maxLength":4},"additionalProperties":true}`)
		valid(t, sc, `{"ab":1,"abcd":2}`)
		invalid(t, sc, `{"a":1}`, "schema_property_names")
		invalid(t, sc, `{"abcde":1}`, "schema_property_names")
	})
	t.Run("false-schema", func(t *testing.T) {
		sc := MustCompile(`{"type":"object","propertyNames":false}`)
		valid(t, sc, `{}`)
		invalid(t, sc, `{"x":1}`, "schema_property_names")
	})
	t.Run("nested-property-values-still-validated", func(t *testing.T) {
		sc := MustCompile(`{"type":"object","propertyNames":{"pattern":"^[a-z]+$"},"additionalProperties":{"type":"integer"}}`)
		valid(t, sc, `{"a":1,"b":2}`)
		invalid(t, sc, `{"a":"1"}`, "schema_type")
		invalid(t, sc, `{"A":1}`, "schema_property_names")
	})
}
