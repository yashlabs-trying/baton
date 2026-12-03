package gateway

import (
	"bytes"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

func masiOn(c *controlplane.Config) {
	c.Backend.BaseURL = "http://127.0.0.1:1"
	c.SchemaIntelligence = controlplane.SchemaIntelligenceConfig{Mode: "experimental", Profile: masiProfile,
		Runtime: controlplane.SchemaIntelligenceRuntime{Backend: "vllm", BackendVersion: "0.10.2", ToolParser: "hermes"}}
}

// B: profile enabled, request does not match (tool_choice required).
func BenchmarkMASI_B_Unmatched_NonStream(b *testing.B) {
	body := bytes.Replace(phase9Body(b, false), []byte(`"tool_choice":"auto"`), []byte(`"tool_choice":"required"`), 1)
	runBench(b, benchMASIGateway(b, masiOn), body)
}

// C: profile matched, no applicable location (no additionalProperties:false).
func BenchmarkMASI_C_MatchedNoChange_NonStream(b *testing.B) {
	body := bytes.ReplaceAll(phase9Body(b, false), []byte(`,"additionalProperties":false`), nil)
	runBench(b, benchMASIGateway(b, masiOn), body)
}

// D: profile matched and transformation applied.
func BenchmarkMASI_D_Applied_NonStream(b *testing.B) {
	runBench(b, benchMASIGateway(b, masiOn), phase9Body(b, false))
}

// E: transformed streaming request.
func BenchmarkMASI_E_Applied_Stream(b *testing.B) {
	runBench(b, benchMASIGateway(b, masiOn), phase9Body(b, true))
}
