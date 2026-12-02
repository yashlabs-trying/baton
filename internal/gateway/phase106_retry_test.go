package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/reliability"
)

func TestPhase106InvalidToolCallAdvertisesNoRetry(t *testing.T) {
	w := httptest.NewRecorder()
	setToolOutcomeHeaders(w, reliability.Outcome{AllValid: false, Code: "schema_invalid", Calls: []reliability.CallResult{{Valid: false, Name: "f"}}})
	if got := w.Header().Get("X-Should-Retry"); got != "false" {
		t.Fatalf("X-Should-Retry=%q", got)
	}
	if got := w.Header().Get("X-Baton-Error-Category"); got != "model_tool_call" {
		t.Fatalf("category=%q", got)
	}
}
