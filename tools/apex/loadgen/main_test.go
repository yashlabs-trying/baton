package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const okJSON = `{"id":"x","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}]}`

const okSSE = "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hi\"}}]}\n\n" +
	"data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n" +
	"data: [DONE]\n\n"

// serve returns a server whose handler writes raw bytes; if cut is set it
// declares a longer Content-Length and closes the connection early.
func serve(t *testing.T, status int, header map[string]string, body string, cut bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cut {
			hj, _ := w.(http.Hijacker)
			conn, bw, _ := hj.Hijack()
			fmt.Fprintf(bw, "HTTP/1.1 %d OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", status, len(body)+100, body)
			bw.Flush()
			conn.Close()
			return
		}
		for k, v := range header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func run(t *testing.T, srv *httptest.Server, stream bool, required ...string) outcome {
	return runF(t, srv, stream, required, nil)
}

func runF(t *testing.T, srv *httptest.Server, stream bool, required, forbidden []string) outcome {
	t.Helper()
	t0 := time.Now()
	resp, err := http.Post(srv.URL, "application/json", strings.NewReader("{}"))
	if err != nil {
		return fail("transport_error", 0, 0)
	}
	return classify(resp, t0, stream, required, forbidden...)
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		header   map[string]string
		body     string
		cut      bool
		stream   bool
		required []string
		want     string // "" = success
	}{
		{"json ok", 200, nil, okJSON, false, false, nil, ""},
		{"sse ok", 200, nil, okSSE, false, true, nil, ""},
		{"200 then premature close", 200, nil, okJSON[:40], true, false, nil, "body_read_error"},
		{"200 complete json bytes but connection cut", 200, nil, okJSON, true, false, nil, "body_read_error"},
		{"truncated json", 200, nil, okJSON[:len(okJSON)-5], false, false, nil, "invalid_json"},
		{"json without choices", 200, nil, `{"id":"x","choices":[]}`, false, false, nil, "no_choices"},
		{"json without finish_reason", 200, nil, `{"choices":[{"message":{"content":"x"},"finish_reason":null}]}`, false, false, nil, "no_finish_reason"},
		{"json error body on 200", 200, nil, `{"error":{"message":"boom"}}`, false, false, nil, "error_body"},
		{"non-2xx", 502, nil, `{"error":{"code":"x"}}`, false, false, nil, "status_502"},
		{"sse missing done", 200, nil, strings.TrimSuffix(okSSE, "data: [DONE]\n\n"), false, true, nil, "missing_done"},
		{"sse missing finish", 200, nil, "data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\ndata: [DONE]\n\n", false, true, nil, "no_finish_reason"},
		{"sse malformed event", 200, nil, "data: {\"choices\":[{\"delta\":\n\ndata: [DONE]\n\n", false, true, nil, "malformed_sse_event"},
		{"sse malformed line", 200, nil, "garbage line\n\n" + okSSE, false, true, nil, "malformed_sse_line"},
		{"sse data after done", 200, nil, okSSE + "data: {\"choices\":[]}\n\n", false, true, nil, "data_after_done"},
		{"sse error event", 200, nil, "data: {\"error\":{\"code\":\"stream_interrupted\"}}\n\n", false, true, nil, "stream_error_event"},
		{"sse empty", 200, nil, "", false, true, nil, "no_events"},
		{"sse cut mid-stream", 200, nil, okSSE[:60], true, true, nil, "body_read_error"},
		{"activation header present", 200, map[string]string{"X-Baton-Tool-Catalog-Selected": "10"}, okJSON, false, false, []string{"X-Baton-Tool-Catalog-Selected"}, ""},
		{"activation header missing", 200, nil, okJSON, false, false, []string{"X-Baton-Tool-Catalog-Selected"}, "missing_header:X-Baton-Tool-Catalog-Selected"},
	}
	for _, c := range cases {
		o := run(t, serve(t, c.status, c.header, c.body, c.cut), c.stream, c.required...)
		if c.want == "" && !o.ok {
			t.Errorf("%s: want success, got %q", c.name, o.reason)
		}
		if c.want != "" && (o.ok || o.reason != c.want) {
			t.Errorf("%s: want %q, got ok=%v reason=%q", c.name, c.want, o.ok, o.reason)
		}
	}
}

func TestForbiddenHeader(t *testing.T) {
	h := "X-Baton-Tool-Catalog-Selected"
	if o := runF(t, serve(t, 200, map[string]string{h: "8"}, okJSON, false), false, nil, []string{h}); o.ok || o.reason != "unexpected_header:"+h {
		t.Fatalf("forbidden header present: %+v", o)
	}
	if o := runF(t, serve(t, 200, nil, okJSON, false), false, nil, []string{h}); !o.ok {
		t.Fatalf("forbidden header absent: %+v", o)
	}
}

func TestIsStream(t *testing.T) {
	if !isStream([]byte(`{"stream":true}`)) || isStream([]byte(`{"stream":false}`)) || isStream([]byte(`{}`)) {
		t.Fatal("isStream")
	}
}
