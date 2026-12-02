package gateway

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

func TestSchemaCacheServesRepeatedToolCatalogs(t *testing.T) {
	gw, h := p13GatewayG(t, false, func(c *controlplane.Config) {
		c.Reliability.SchemaCacheEntries, c.Reliability.SchemaCacheBytes = 64, 1<<20
	})
	body := agentPayload(200<<10, false) // carries 24 tools
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body)))
		if rec.Code != 200 {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
	}
	hits, misses, _, entries, _ := gw.schemaCache.Stats()
	if misses == 0 || hits < 2*misses || entries == 0 {
		t.Fatalf("hits=%d misses=%d entries=%d", hits, misses, entries)
	}
}
