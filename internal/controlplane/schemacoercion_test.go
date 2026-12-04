package controlplane

import (
	"strings"
	"testing"
)

func TestSchemaCoercionConfigValidate(t *testing.T) {
	cases := []struct {
		cfg  SchemaCoercionConfig
		want string
	}{
		{SchemaCoercionConfig{}, ""},
		{SchemaCoercionConfig{Enabled: true}, ""},
		{SchemaCoercionConfig{Enabled: true, Tools: []string{"edit"}, DisableKinds: []string{"wrap_in_array"}}, ""},
		{SchemaCoercionConfig{Enabled: true, DisableKinds: []string{"guess_values"}}, "unknown kind"},
		{SchemaCoercionConfig{Enabled: true, Tools: []string{" "}}, "tools[0] is empty"},
		// Disabled config is not validated further.
		{SchemaCoercionConfig{Enabled: false, DisableKinds: []string{"guess_values"}}, ""},
	}
	for i, c := range cases {
		err := c.cfg.validate()
		if c.want == "" && err != nil {
			t.Fatalf("case %d: unexpected %v", i, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Fatalf("case %d: err=%v want %q", i, err, c.want)
		}
	}
}
