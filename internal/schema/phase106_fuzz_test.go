package schema

import (
	"testing"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

func FuzzPhase106Compile(f *testing.F) {
	f.Add([]byte(`{"type":"object","properties":{"a":{"type":"string"}},"additionalProperties":false}`))
	f.Add([]byte(`{"$ref":"#/$defs/A","$defs":{"A":{"type":"object"}}}`))
	f.Add([]byte(`{"type":"array","items":{"anyOf":[{"type":"string"},{"type":"integer"}]}}`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<16 {
			return
		}
		sc, err := Compile(raw)
		if err != nil {
			return
		}
		v, err := parser.DecodeStrict(raw, 128)
		if err != nil {
			return
		}
		_ = sc.Validate(v)
	})
}
