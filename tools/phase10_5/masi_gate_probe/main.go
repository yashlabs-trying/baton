package main

import (
	"encoding/json"
	"fmt"

	"github.com/yashlabs-opensource/baton/internal/schema"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
)

func main() {
	params := `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","properties":{"o":{"$ref":"#/$defs/A","additionalProperties":false}},"additionalProperties":false,"$defs":{"A":{"type":"object","properties":{"x":{"type":"string"}}}}}`
	body := []byte(`{"model":"qwen2.5-7b-instruct-awq","messages":[],"tool_choice":"auto","tools":[{"type":"function","function":{"name":"f","parameters":` + params + `}}]}`)
	sc, err := schema.Compile([]byte(params))
	if err != nil {
		panic(err)
	}
	p, _ := schemaintel.Lookup("qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false")
	_, d := schemaintel.Apply(&p, body, map[string]*schema.Schema{"f": sc})
	out, _ := json.MarshalIndent(map[string]any{
		"warnings": sc.Warnings, "root_rejects_additional": sc.RootRejectsAdditionalProperties(),
		"masi_applied": d.Applied, "masi_reason": d.Reason, "tools_transformed": d.ToolsTransformed,
	}, "", "  ")
	fmt.Println(string(out))
}
