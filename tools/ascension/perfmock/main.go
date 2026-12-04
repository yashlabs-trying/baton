// Command perfmock is a minimal OpenAI-compatible upstream for gateway
// overhead benchmarks: fixed non-stream completion (optionally a tool call),
// or an SSE stream of N content chunks, with optional fixed latency. It
// counts requests so a benchmark can check upstream work per arm.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:19000", "listen address")
	latency := flag.Duration("latency", 0, "fixed response latency")
	chunks := flag.Int("chunks", 64, "SSE content chunks for stream requests")
	flag.Parse()
	var n atomic.Int64
	nonStream := []byte(`{"id":"chatcmpl-m","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"OK."},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":2,"total_tokens":12}}`)
	toolCall := []byte(`{"id":"chatcmpl-m","object":"chat.completion","created":1,"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"edit","arguments":"{\"path\":\"a.go\",\"line\":3}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":8,"total_tokens":18}}`)
	http.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"object":"list","data":[{"id":"m","object":"model"}]}`)
	})
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, `{"requests":%d}`, n.Load()) })
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		b, _ := io.ReadAll(r.Body)
		if *latency > 0 {
			time.Sleep(*latency)
		}
		s := string(b)
		if strings.Contains(s, `"stream":true`) || strings.Contains(s, `"stream": true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			fl := w.(http.Flusher)
			for i := 0; i < *chunks; i++ {
				fmt.Fprintf(w, "data: {\"id\":\"c\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"tok%d \"},\"finish_reason\":null}]}\n\n", i)
				fl.Flush()
			}
			io.WriteString(w, "data: {\"id\":\"c\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":64,\"total_tokens\":74}}\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(s, `"tools"`) {
			w.Write(toolCall)
			return
		}
		w.Write(nonStream)
	})
	http.ListenAndServe(*addr, nil)
}
