package backend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestUpstreamErrorCodeWithFreeTextIsNotForwarded(t *testing.T) {
	secret := "sk-live-ABCDEF0123456789"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		fmt.Fprintf(w, `{"error":{"message":"bad","code":"invalid key %s"}}`, secret)
	}))
	defer srv.Close()
	tr := NewTransport(TransportOptions{Timeout: 2 * time.Second})
	_, err := tr.Post(context.Background(), srv.URL, http.Header{"Authorization": {"Bearer " + secret}}, []byte(`{}`))
	var be *Error
	if !errors.As(err, &be) {
		t.Fatalf("err=%v", err)
	}
	if be.Code != "backend_error" || strings.Contains(be.Code+be.Message, secret) {
		t.Fatalf("code=%q message=%q", be.Code, be.Message)
	}
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		io.WriteString(w, `{"error":{"message":"slow down","code":"rate_limit_exceeded"}}`)
	}))
	defer srv2.Close()
	_, err = tr.Post(context.Background(), srv2.URL, http.Header{}, []byte(`{}`))
	if !errors.As(err, &be) || be.Code != "rate_limit_exceeded" {
		t.Fatalf("identifier codes must still pass through: %v", err)
	}
}
