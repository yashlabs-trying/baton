// Command loadgen drives a fixed number of concurrent clients against one
// OpenAI-compatible chat endpoint for a fixed duration and prints one JSON
// line.
//
// A request counts as successful only if the response is 2xx, carries every
// required activation header, the body is read completely without a transport
// error, and the body is a complete protocol response: for JSON a
// chat.completion with at least one choice and a finish_reason; for SSE only
// well-formed data events, a finish_reason, and a terminal [DONE] with
// nothing after it. Everything else is counted under failures by reason.
//
//	loadgen -url http://127.0.0.1:8080/v1/chat/completions -body req.json -c 32 -d 20s
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// maxBody bounds what one response may hold in memory.
const maxBody = 64 << 20

type outcome struct {
	ok     bool
	reason string
	ttfb   time.Duration
	bytes  int64
}

func fail(reason string, ttfb time.Duration, n int64) outcome {
	return outcome{reason: reason, ttfb: ttfb, bytes: n}
}

// classify consumes resp and decides whether it is a complete success.
func classify(resp *http.Response, t0 time.Time, stream bool, required []string, forbidden ...string) outcome {
	defer resp.Body.Close()
	var buf bytes.Buffer
	var first time.Duration
	chunk := make([]byte, 32<<10)
	var readErr error
	for {
		k, err := resp.Body.Read(chunk)
		if k > 0 {
			if first == 0 {
				first = time.Since(t0)
			}
			if buf.Len()+k > maxBody {
				return fail("body_too_large", first, int64(buf.Len()))
			}
			buf.Write(chunk[:k])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			readErr = err
			break
		}
	}
	n := int64(buf.Len())
	if resp.StatusCode/100 != 2 {
		return fail(fmt.Sprintf("status_%d", resp.StatusCode), first, n)
	}
	if readErr != nil {
		return fail("body_read_error", first, n)
	}
	for _, h := range required {
		if resp.Header.Get(h) == "" {
			return fail("missing_header:"+h, first, n)
		}
	}
	for _, h := range forbidden {
		if resp.Header.Get(h) != "" {
			return fail("unexpected_header:"+h, first, n)
		}
	}
	var reason string
	if stream {
		reason = checkSSE(buf.Bytes())
	} else {
		reason = checkJSON(buf.Bytes())
	}
	if reason != "" {
		return fail(reason, first, n)
	}
	return outcome{ok: true, ttfb: first, bytes: n}
}

type choice struct {
	FinishReason *string `json:"finish_reason"`
}

type completion struct {
	Choices []choice        `json:"choices"`
	Error   json.RawMessage `json:"error"`
}

func checkJSON(b []byte) string {
	var c completion
	if err := json.Unmarshal(b, &c); err != nil {
		return "invalid_json"
	}
	if len(c.Error) > 0 && string(c.Error) != "null" {
		return "error_body"
	}
	if len(c.Choices) == 0 {
		return "no_choices"
	}
	if c.Choices[0].FinishReason == nil || *c.Choices[0].FinishReason == "" {
		return "no_finish_reason"
	}
	return ""
}

func checkSSE(b []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), maxBody)
	events, finished, done := 0, false, false
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "event:") || strings.HasPrefix(line, "id:") || strings.HasPrefix(line, "retry:") {
			continue
		}
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			return "malformed_sse_line"
		}
		data = strings.TrimSpace(data)
		if done {
			return "data_after_done"
		}
		if data == "[DONE]" {
			done = true
			continue
		}
		var c completion
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			return "malformed_sse_event"
		}
		if len(c.Error) > 0 && string(c.Error) != "null" {
			return "stream_error_event"
		}
		events++
		for _, ch := range c.Choices {
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				finished = true
			}
		}
	}
	if sc.Err() != nil {
		return "malformed_sse_line"
	}
	switch {
	case events == 0:
		return "no_events"
	case !finished:
		return "no_finish_reason"
	case !done:
		return "missing_done"
	}
	return ""
}

func pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	return float64(d[int(float64(len(d)-1)*p)].Microseconds()) / 1000
}

func isStream(body []byte) bool {
	var v struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(body, &v)
	return v.Stream
}

func main() {
	url := flag.String("url", "", "target URL")
	bodyPath := flag.String("body", "", "request body file")
	conc := flag.Int("c", 8, "concurrent clients")
	dur := flag.Duration("d", 10*time.Second, "measured duration")
	warm := flag.Duration("warmup", 2*time.Second, "unmeasured warmup")
	label := flag.String("label", "", "label echoed in the output")
	strict := flag.Bool("strict", false, "exit 1 if any measured request failed or none succeeded")
	var hdrs, required, forbidden multi
	flag.Var(&hdrs, "H", "request header 'Name: value' (repeatable)")
	flag.Var(&required, "require-header", "response header that must be present for success (repeatable)")
	flag.Var(&forbidden, "forbid-header", "response header that must be absent for success (repeatable)")
	flag.Parse()
	body, err := os.ReadFile(*bodyPath)
	if err != nil || *url == "" {
		fmt.Fprintln(os.Stderr, "need -url and -body:", err)
		os.Exit(2)
	}
	stream := isStream(body)
	tr := &http.Transport{MaxIdleConns: *conc * 2, MaxIdleConnsPerHost: *conc * 2, MaxConnsPerHost: *conc * 2, IdleConnTimeout: 90 * time.Second}
	client := &http.Client{Transport: tr, Timeout: 120 * time.Second}
	var mu sync.Mutex
	var lat, ttfb []time.Duration
	failures := map[string]int{}
	var ok int
	var bytesIn int64
	measuring := false
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < *conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				req, _ := http.NewRequest(http.MethodPost, *url, bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				for _, h := range hdrs {
					if k, v, found := strings.Cut(h, ":"); found {
						req.Header.Set(strings.TrimSpace(k), strings.TrimSpace(v))
					}
				}
				t0 := time.Now()
				resp, err := client.Do(req)
				var o outcome
				if err != nil {
					o = fail("transport_error", 0, 0)
					if errors.Is(err, io.EOF) || strings.Contains(err.Error(), "EOF") {
						o.reason = "transport_eof"
					}
				} else {
					o = classify(resp, t0, stream, required, forbidden...)
				}
				d := time.Since(t0)
				mu.Lock()
				if measuring {
					if o.ok {
						ok++
						lat = append(lat, d)
						ttfb = append(ttfb, o.ttfb)
						bytesIn += o.bytes
					} else {
						failures[o.reason]++
					}
				}
				mu.Unlock()
			}
		}()
	}
	time.Sleep(*warm)
	mu.Lock()
	measuring = true
	mu.Unlock()
	t0 := time.Now()
	time.Sleep(*dur)
	mu.Lock()
	measuring = false
	elapsed := time.Since(t0)
	mu.Unlock()
	close(stop)
	wg.Wait()
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	sort.Slice(ttfb, func(i, j int) bool { return ttfb[i] < ttfb[j] })
	nfail := 0
	for _, v := range failures {
		nfail += v
	}
	out := map[string]any{"label": *label, "concurrency": *conc, "seconds": elapsed.Seconds(), "stream": stream,
		"ok": ok, "failed": nfail, "failures": failures, "rps": float64(ok) / elapsed.Seconds(),
		"p50_ms": pct(lat, 0.50), "p95_ms": pct(lat, 0.95), "p99_ms": pct(lat, 0.99),
		"ttfb_p50_ms": pct(ttfb, 0.50), "ttfb_p99_ms": pct(ttfb, 0.99),
		"mib_per_s": float64(bytesIn) / (1 << 20) / elapsed.Seconds(), "request_bytes": len(body),
		"required_headers": required, "forbidden_headers": forbidden}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
	if *strict && (nfail > 0 || ok == 0) {
		os.Exit(1)
	}
}
