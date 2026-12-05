// Deterministic OpenAI-compatible mock backend for gateway benchmarking.
//
// URL layout: /m/<mode>[/c<chunks>][/d<interChunkDelayMs>][/t<ttftMs>]/v1/chat/completions
// Modes:
//   ok              normal content (stream or not, per request "stream")
//   tool            one tool call
//   ptool           two parallel tool calls, standard per-call "index"
//   ptool_noindex   two parallel tool calls, "index" omitted on deltas (seen from some servers)
//   ptool_interleave two parallel tool calls whose argument fragments interleave
//   badargs         one tool call whose arguments are not valid JSON
//   e429            HTTP 429 with retry-after: 1
//   e500 / e503     HTTP 500 / 503
//   rst             accept, then close TCP without a response
//   notdone         stream that stops after k chunks: no finish_reason, no [DONE]
//   midrst          stream that sends k chunks then resets the connection
//   echo            non-stream; returns sha256 of the exact request body bytes it received
//   flaky<N>        fail with 503 for the first N attempts per X-Req-Key (or body hash), then ok
// Stats: GET /stats  (per-mode attempts, cancelled streams), POST /reset
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type stats struct {
	mu        sync.Mutex
	attempts  map[string]int64
	cancelled map[string]int64
	completed map[string]int64
	flaky     map[string]int
	bodyBytes int64
}

var st = &stats{attempts: map[string]int64{}, cancelled: map[string]int64{}, completed: map[string]int64{}, flaky: map[string]int{}}
var reqID atomic.Int64

type params struct {
	mode           string
	chunks         int
	delay, ttft    time.Duration
	failN          int
}

func parse(path string) (params, bool) {
	p := params{chunks: 32, delay: 0, ttft: 0}
	if !strings.HasPrefix(path, "/m/") {
		return p, false
	}
	segs := strings.Split(strings.TrimPrefix(path, "/m/"), "/")
	p.mode = segs[0]
	if strings.HasPrefix(p.mode, "flaky") {
		p.failN, _ = strconv.Atoi(strings.TrimPrefix(p.mode, "flaky"))
		p.mode = "flaky"
	}
	for _, s := range segs[1:] {
		if len(s) < 2 {
			continue
		}
		n, err := strconv.Atoi(s[1:])
		if err != nil {
			continue
		}
		switch s[0] {
		case 'c':
			p.chunks = n
		case 'd':
			p.delay = time.Duration(n) * time.Millisecond
		case 't':
			p.ttft = time.Duration(n) * time.Millisecond
		}
	}
	return p, true
}

func bump(m map[string]int64, k string) {
	st.mu.Lock()
	m[k]++
	st.mu.Unlock()
}

type chatReq struct {
	Model    string `json:"model"`
	Stream   bool   `json:"stream"`
	StreamOptions *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
}

const word = "tok "

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "listen")
	flag.Parse()
	mux := http.NewServeMux()
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"attempts": st.attempts, "cancelled": st.cancelled, "completed": st.completed, "body_bytes": st.bodyBytes})
	})
	mux.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		st.attempts = map[string]int64{}
		st.cancelled = map[string]int64{}
		st.completed = map[string]int64{}
		st.flaky = map[string]int{}
		st.bodyBytes = 0
		st.mu.Unlock()
		w.WriteHeader(204)
	})
	mux.HandleFunc("/", handle)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("mock listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}

func handle(w http.ResponseWriter, r *http.Request) {
	p, ok := parse(r.URL.Path)
	if !ok || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
		if strings.HasSuffix(r.URL.Path, "/models") {
			w.Header().Set("content-type", "application/json")
			io.WriteString(w, `{"object":"list","data":[{"id":"mock","object":"model"}]}`)
			return
		}
		http.Error(w, "not found", 404)
		return
	}
	body, _ := io.ReadAll(r.Body)
	st.mu.Lock()
	st.bodyBytes += int64(len(body))
	st.mu.Unlock()
	bump(st.attempts, p.mode)
	var req chatReq
	_ = json.Unmarshal(body, &req)
	id := fmt.Sprintf("chatcmpl-%d", reqID.Add(1))

	switch p.mode {
	case "e429":
		w.Header().Set("retry-after", "1")
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(429)
		io.WriteString(w, `{"error":{"message":"rate limited (mock)","type":"rate_limit_error","code":"rate_limit"}}`)
		return
	case "e500", "e503":
		code := 500
		if p.mode == "e503" {
			code = 503
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(code)
		io.WriteString(w, `{"error":{"message":"upstream failure (mock)","type":"server_error"}}`)
		return
	case "rst":
		hj, _ := w.(http.Hijacker)
		c, _, err := hj.Hijack()
		if err == nil {
			if tc, ok := c.(*net.TCPConn); ok {
				tc.SetLinger(0)
			}
			c.Close()
		}
		return
	case "flaky":
		k := r.Header.Get("X-Req-Key")
		if k == "" {
			h := sha256.Sum256(body)
			k = hex.EncodeToString(h[:8])
		}
		st.mu.Lock()
		n := st.flaky[k]
		st.flaky[k] = n + 1
		st.mu.Unlock()
		if n < p.failN {
			w.Header().Set("content-type", "application/json")
			w.WriteHeader(503)
			io.WriteString(w, `{"error":{"message":"flaky (mock)","type":"server_error"}}`)
			return
		}
	case "echo":
		_ = os.WriteFile("/tmp/mock_echo_last.json", body, 0644)
		h := sha256.Sum256(body)
		w.Header().Set("content-type", "application/json")
		fmt.Fprintf(w, `{"id":"%s","object":"chat.completion","created":1700000000,"model":"mock","choices":[{"index":0,"message":{"role":"assistant","content":"%s"},"finish_reason":"stop"}],"usage":{"prompt_tokens":%d,"completion_tokens":1,"total_tokens":%d}}`,
			id, hex.EncodeToString(h[:]), len(body)/4, len(body)/4+1)
		bump(st.completed, p.mode)
		return
	}
	if p.ttft > 0 {
		select {
		case <-time.After(p.ttft):
		case <-r.Context().Done():
			bump(st.cancelled, p.mode)
			return
		}
	}
	if !req.Stream {
		writeNonStream(w, p, id)
		bump(st.completed, p.mode)
		return
	}
	writeStream(w, r, p, id, req.StreamOptions != nil && req.StreamOptions.IncludeUsage)
}

func toolCallsFull(mode string) string {
	switch mode {
	case "tool":
		return `[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Taipei\"}"}}]`
	case "badargs":
		return `[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Taipei\""}}]`
	default:
		return `[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Taipei\"}"}},{"id":"call_b","type":"function","function":{"name":"get_weather","arguments":"{\"city\":\"Kaohsiung\"}"}}]`
	}
}

func writeNonStream(w http.ResponseWriter, p params, id string) {
	w.Header().Set("content-type", "application/json")
	if p.mode == "tool" || strings.HasPrefix(p.mode, "ptool") || p.mode == "badargs" {
		fmt.Fprintf(w, `{"id":"%s","object":"chat.completion","created":1700000000,"model":"mock","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":%s},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":20,"total_tokens":30}}`, id, toolCallsFull(p.mode))
		return
	}
	content := strings.Repeat(word, p.chunks)
	fmt.Fprintf(w, `{"id":"%s","object":"chat.completion","created":1700000000,"model":"mock","choices":[{"index":0,"message":{"role":"assistant","content":"%s"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":%d,"total_tokens":%d}}`, id, content, p.chunks, p.chunks+10)
}

type sse struct {
	w  *bufio.Writer
	f  http.Flusher
	id string
}

func (s *sse) delta(choiceDelta string, finish string) {
	fr := "null"
	if finish != "" {
		fr = `"` + finish + `"`
	}
	fmt.Fprintf(s.w, "data: {\"id\":\"%s\",\"object\":\"chat.completion.chunk\",\"created\":1700000000,\"model\":\"mock\",\"choices\":[{\"index\":0,\"delta\":%s,\"finish_reason\":%s}]}\n\n", s.id, choiceDelta, fr)
	s.w.Flush()
	s.f.Flush()
}

func writeStream(w http.ResponseWriter, r *http.Request, p params, id string, usage bool) {
	w.Header().Set("content-type", "text/event-stream")
	w.Header().Set("cache-control", "no-cache")
	fl := w.(http.Flusher)
	s := &sse{w: bufio.NewWriter(w), f: fl, id: id}
	ctx := r.Context()
	wait := func() bool {
		if p.delay <= 0 {
			select {
			case <-ctx.Done():
				return false
			default:
				return true
			}
		}
		select {
		case <-time.After(p.delay):
			return true
		case <-ctx.Done():
			return false
		}
	}
	s.delta(`{"role":"assistant","content":""}`, "")
	switch p.mode {
	case "tool", "badargs":
		args := []string{`{\"ci`, `ty\":\"Tai`, `pei\"}`}
		if p.mode == "badargs" {
			args = []string{`{\"ci`, `ty\":\"Tai`, `pei\"`}
		}
		s.delta(`{"tool_calls":[{"index":0,"id":"call_a","type":"function","function":{"name":"get_weather","arguments":""}}]}`, "")
		for _, a := range args {
			if !wait() {
				bump(st.cancelled, p.mode)
				return
			}
			s.delta(`{"tool_calls":[{"index":0,"function":{"arguments":"`+a+`"}}]}`, "")
		}
		s.delta(`{}`, "tool_calls")
	case "ptool", "ptool_noindex", "ptool_interleave":
		idx := func(i int) string {
			if p.mode == "ptool_noindex" {
				return ""
			}
			return fmt.Sprintf(`"index":%d,`, i)
		}
		a := []string{`{\"city\":`, `\"Taipei\"}`}
		b := []string{`{\"city\":`, `\"Kaohsiung\"}`}
		if p.mode == "ptool_interleave" {
			s.delta(`{"tool_calls":[{`+idx(0)+`"id":"call_a","type":"function","function":{"name":"get_weather","arguments":""}}]}`, "")
			s.delta(`{"tool_calls":[{`+idx(1)+`"id":"call_b","type":"function","function":{"name":"get_weather","arguments":""}}]}`, "")
			for k := 0; k < 2; k++ {
				wait()
				s.delta(`{"tool_calls":[{`+idx(0)+`"function":{"arguments":"`+a[k]+`"}}]}`, "")
				s.delta(`{"tool_calls":[{`+idx(1)+`"function":{"arguments":"`+b[k]+`"}}]}`, "")
			}
		} else {
			for i, parts := range [][]string{a, b} {
				cid := []string{"call_a", "call_b"}[i]
				s.delta(`{"tool_calls":[{`+idx(i)+`"id":"`+cid+`","type":"function","function":{"name":"get_weather","arguments":""}}]}`, "")
				for _, part := range parts {
					if !wait() {
						bump(st.cancelled, p.mode)
						return
					}
					s.delta(`{"tool_calls":[{`+idx(i)+`"function":{"arguments":"`+part+`"}}]}`, "")
				}
			}
		}
		s.delta(`{}`, "tool_calls")
	default:
		for i := 0; i < p.chunks; i++ {
			if !wait() {
				bump(st.cancelled, p.mode)
				return
			}
			if (p.mode == "notdone" || p.mode == "midrst") && i == p.chunks/2 {
				if p.mode == "midrst" {
					hj, ok := w.(http.Hijacker)
					if ok {
						c, _, err := hj.Hijack()
						if err == nil {
							if tc, ok := c.(*net.TCPConn); ok {
								tc.SetLinger(0)
							}
							c.Close()
						}
					}
				}
				// notdone: just return -> chunked terminator sent, but no finish_reason / [DONE]
				return
			}
			s.delta(`{"content":"`+word+`"}`, "")
		}
		s.delta(`{}`, "stop")
	}
	if usage {
		fmt.Fprintf(s.w, "data: {\"id\":\"%s\",\"object\":\"chat.completion.chunk\",\"created\":1700000000,\"model\":\"mock\",\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":%d,\"total_tokens\":%d}}\n\n", id, p.chunks, p.chunks+10)
	}
	io.WriteString(s.w, "data: [DONE]\n\n")
	s.w.Flush()
	fl.Flush()
	bump(st.completed, p.mode)
}
