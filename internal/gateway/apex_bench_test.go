package gateway

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

// BenchmarkApexToolCatalog measures the integrated cost of the authorized
// tool-catalog policy on one request with an n-tool catalog: off, on with a
// warm index (agent turns resend the same catalog), and on with a cold index
// (a new catalog every request).
func BenchmarkApexToolCatalog(b *testing.B) {
	for _, n := range []int{60, 120} {
		for _, mode := range []string{"off", "warm", "cold"} {
			b.Run(fmt.Sprintf("tools=%d/%s", n, mode), func(b *testing.B) {
				_, h := p13GatewayG(b, false, func(c *controlplane.Config) {
					c.Reliability.MaxTools = 512
					if mode != "off" {
						c.ToolCatalog = controlplane.ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 8, Core: []string{"read_file", "write_file"}}
					}
				})
				bodies := make([][]byte, 1)
				if mode == "cold" {
					bodies = make([][]byte, 4096)
				}
				for i := range bodies {
					bodies[i] = []byte(fmt.Sprintf(`{"model":"qwen2.5-7b-instruct-awq","messages":[{"role":"user","content":"update invoice"}],"tools":%s}`, soakTools(n, i)))
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					rec := httptest.NewRecorder()
					h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(bodies[i%len(bodies)])))
					if rec.Code != 200 {
						b.Fatalf("status %d %s", rec.Code, rec.Body.String())
					}
				}
			})
		}
	}
}
