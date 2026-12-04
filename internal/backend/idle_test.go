package backend

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestIdleBodyBoundsStall: headers then silence must fail within the backend
// timeout with ErrUpstreamIdle, not hang; a slow consumer must not trip it.
func TestIdleBodyBoundsStall(t *testing.T) {
	release := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		io.WriteString(w, `{"partial":`)
		w.(http.Flusher).Flush()
		if r.URL.Path == "/stall" {
			select {
			case <-r.Context().Done():
			case <-release:
			}
			return
		}
		for i := 0; i < 5; i++ {
			time.Sleep(50 * time.Millisecond)
			io.WriteString(w, `1`)
			w.(http.Flusher).Flush()
		}
		io.WriteString(w, `}`)
	}))
	defer up.Close()
	defer close(release)
	tr := NewTransport(TransportOptions{Timeout: 300 * time.Millisecond})

	resp, err := tr.Post(context.Background(), up.URL+"/stall", http.Header{}, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	_, err = io.ReadAll(resp.Body)
	resp.Body.Close()
	if !errors.Is(err, ErrUpstreamIdle) {
		t.Fatalf("want ErrUpstreamIdle, got %v", err)
	}
	if d := time.Since(t0); d > 2*time.Second {
		t.Fatalf("stall not bounded: %v", d)
	}

	// Upstream sends a byte every 50 ms (< 300 ms) while the consumer pauses
	// 400 ms between its first reads (> 300 ms): consumer time must not count.
	resp, err = tr.Post(context.Background(), up.URL+"/drip", http.Header{}, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1)
	var got []byte
	for i := 0; ; i++ {
		n, err := resp.Body.Read(buf)
		got = append(got, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("slow consumer tripped the idle bound: %v", err)
		}
		if i < 3 {
			time.Sleep(400 * time.Millisecond)
		}
	}
	resp.Body.Close()
	if string(got) != `{"partial":11111}` {
		t.Fatalf("body %q", got)
	}
}
