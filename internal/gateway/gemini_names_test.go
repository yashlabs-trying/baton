package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

// End to end through the universal Gemini backend: provider-facing names are
// mapped back and then authorized against the client's original catalog. A
// translated name can never authorize a tool the client did not declare.
func TestGeminiNamesAuthorizedAgainstOriginalCatalog(t *testing.T) {
	var reply string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	defer up.Close()
	cat, err := compat.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, _ := cat.Registry.Get("gemini")
	ub, err := backend.NewUniversalBackend(backend.UniversalOptions{
		Provider: p, Engine: compat.New(cat.Registry, compat.Options{}), Upstream: "gemini-x",
		Creds: compat.Credentials{APIKey: "k", BaseURL: up.URL}, Transport: backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second}),
		Caps: backend.Capabilities{NativeToolParsing: true, Usage: true}, IncludeResponseFormat: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := controlplane.Default()
	cfg.Reliability.InvalidOutput = "reject"
	cfg.Model.ID, cfg.Model.Execution, cfg.Auth.Required, cfg.Sessions.Enabled = "gemini-x", "native", false, false
	g, err := New(Options{Config: cfg, Profile: &model.Profile{ID: "gemini-x", Family: "gemini", BackendModel: "gemini-x", ContextLimit: 1 << 20}, Backend: ub, Metrics: telemetry.NewMetrics()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(g.Routes())
	defer srv.Close()
	body := `{"model":"gemini-x","messages":[{"role":"user","content":"go"}],"tools":[{"type":"function","function":{"name":"1tool","parameters":{"type":"object","properties":{"x":{"type":"integer"}},"required":["x"]}}}]}`
	reply = `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"_e.1tool","args":{"x":1}}}]},"finishReason":"STOP"}]}`
	if resp, out := post(t, srv, body, nil); resp.StatusCode != 200 || !contains(out, `"name":"1tool"`) {
		t.Fatalf("authorized translated call: %d %s", resp.StatusCode, out)
	}
	for _, bad := range []string{"_e.2tool", "2tool", "_h.0000000000000000000000.x"} {
		reply = `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"` + bad + `","args":{"x":1}}}]},"finishReason":"STOP"}]}`
		if resp, out := post(t, srv, body, nil); resp.StatusCode == 200 {
			t.Fatalf("undeclared provider name %q accepted: %s", bad, out)
		}
	}
	// Original schema still authoritative after translation.
	reply = `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"_e.1tool","args":{"x":"one"}}}]},"finishReason":"STOP"}]}`
	if resp, _ := post(t, srv, body, nil); resp.StatusCode == 200 {
		t.Fatal("schema-invalid translated call accepted")
	}
}

func contains(b []byte, s string) bool {
	return len(b) >= len(s) && string(b) != "" && indexOf(string(b), s) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
