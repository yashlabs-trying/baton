// goref: a minimal byte-preserving OpenAI-compatible forwarding proxy in Go.
// It is a REFERENCE FLOOR for "what does a Go transparent fast path cost on this box",
// NOT Baton. It reads the body (bounded), extracts only the top-level "model" with a
// token scanner, maps model -> upstream base URL, and forwards the original bytes.
// Responses (including SSE) are streamed back with per-write flush. Client disconnect
// cancels the upstream request via the request context.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var routes map[string]string

func modelOf(body []byte) string {
	dec := json.NewDecoder(bytes.NewReader(body))
	t, err := dec.Token()
	if err != nil || t != json.Delim('{') {
		return ""
	}
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return ""
		}
		if ks, _ := k.(string); ks == "model" {
			v, err := dec.Token()
			if err != nil {
				return ""
			}
			s, _ := v.(string)
			return s
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return ""
		}
	}
	return ""
}

func main() {
	addr := flag.String("addr", "127.0.0.1:4100", "listen")
	cfg := flag.String("routes", "routes.json", "model->base map")
	flag.Parse()
	b, err := os.ReadFile(*cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(b, &routes); err != nil {
		log.Fatal(err)
	}
	tr := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          1024,
		MaxIdleConnsPerHost:   1024,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 120 * time.Second,
		DisableCompression:    true,
	}
	client := &http.Client{Transport: tr}
	h := func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
		if err != nil {
			http.Error(w, "read", 400)
			return
		}
		base, ok := routes[modelOf(body)]
		if !ok {
			http.Error(w, `{"error":{"message":"unknown model"}}`, 404)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/v1")
		req, _ := http.NewRequestWithContext(r.Context(), "POST", base+path, bytes.NewReader(body))
		req.Header.Set("content-type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, `{"error":{"message":"upstream: `+err.Error()+`"}}`, 502)
			return
		}
		defer resp.Body.Close()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		fl, _ := w.(http.Flusher)
		buf := make([]byte, 32<<10)
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := w.Write(buf[:n]); werr != nil {
					return
				}
				if fl != nil {
					fl.Flush()
				}
			}
			if rerr != nil {
				if rerr != io.EOF {
					// upstream broke mid-body: abort the client connection so the
					// truncation is visible instead of a clean end-of-stream.
					panic(http.ErrAbortHandler)
				}
				return
			}
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", h)
	mux.HandleFunc("/chat/completions", h)
	log.Printf("goref on %s", *addr)
	log.Fatal((&http.Server{Addr: *addr, Handler: mux}).ListenAndServe())
}
