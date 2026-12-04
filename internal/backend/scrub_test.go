package backend

import (
	"net/http"
	"testing"
)

func TestScrubCredentials(t *testing.T) {
	h := http.Header{}
	h.Set("Authorization", "Bearer sk-live-0123456789")
	h.Set("x-api-key", "anthropic-key-abcdef")
	h.Set("x-goog-api-key", "AIzaSyD-0123456789")
	h.Set("X-Amz-Security-Token", "FwoGZXIvYXdzEJr")
	h.Set("api-key", "short")
	h.Set("Content-Type", "application/json")
	vals := credentialValues(h)
	msg := "got sk-live-0123456789 and anthropic-key-abcdef, AIzaSyD-0123456789, FwoGZXIvYXdzEJr, short, application/json"
	got := scrub(msg, vals)
	want := "got [REDACTED] and [REDACTED], [REDACTED], [REDACTED], short, application/json"
	if got != want {
		t.Fatalf("scrub:\n got %q\nwant %q", got, want)
	}
	e := &Error{Message: "echo sk-live-0123456789"}
	if scrubErr(e, vals); e.Message != "echo [REDACTED]" {
		t.Fatal(e.Message)
	}
}
