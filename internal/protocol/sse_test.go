package protocol

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Emit must work when the caller has not pre-written headers. This guards the
// non-reentrant mutex path that previously could deadlock.
func TestOpenAISSEWriterEmitWithoutWriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewOpenAISSEWriter(rec, "req", "m", false)
	done := make(chan error, 1)
	go func() {
		done <- w.Emit(context.Background(), StreamEvent{Type: EventContentDelta, Content: "hi"})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Emit deadlocked")
	}
	if !strings.Contains(rec.Body.String(), "hi") {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

func TestOpenAISSEWriterFinishIdempotent(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewOpenAISSEWriter(rec, "req", "m", false)
	if err := w.Finish(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := w.Finish(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(rec.Body.String(), "[DONE]"); n != 1 {
		t.Fatalf("done markers=%d", n)
	}
}

func TestOpenAISSEWriterRejectsEventAfterFinish(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewOpenAISSEWriter(rec, "req", "m", false)
	w.WriteHeader()
	if err := w.Finish(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := w.Emit(context.Background(), StreamEvent{Type: EventContentDelta, Content: "late"}); err == nil {
		t.Fatal("expected error after finish")
	}
}
