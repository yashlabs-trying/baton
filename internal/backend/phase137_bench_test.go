package backend

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// BenchmarkP137TransportPost measures one keep-alive POST through the shared
// transport (Phase 13.7 adds three httptrace hooks per attempt).
func BenchmarkP137TransportPost(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second})
	body := make([]byte, 1024)
	h := http.Header{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := tr.Post(context.Background(), srv.URL, h, body)
		if err != nil {
			b.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
}
