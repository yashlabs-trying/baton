package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/reliability"
)

func TestToolOutcomeHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	setToolOutcomeHeaders(w, reliability.Outcome{AllValid: false, Code: "schema_invalid", Calls: []reliability.CallResult{{ID: "call_1", Name: "get_time", Valid: false}}})
	h := w.Header()
	if h.Get("X-Baton-Error-Category") != "model_tool_call" || h.Get("X-Baton-Tool-Call-Executed") != "false" || h.Get("X-Baton-Error-Code") != "schema_invalid" || h.Get("X-Baton-Corrective-Inference") != "allowed" {
		t.Fatalf("headers = %v", h)
	}
	if h.Get("X-Baton-Tool-Call-Id") != "call_1" || h.Get("X-Baton-Tool-Name") != "get_time" {
		t.Fatalf("tool headers = %v", h)
	}
	w2 := httptest.NewRecorder()
	setToolOutcomeHeaders(w2, reliability.Outcome{AllValid: true})
	if len(w2.Header()) != 0 {
		t.Fatalf("valid outcome added headers: %v", w2.Header())
	}
}
