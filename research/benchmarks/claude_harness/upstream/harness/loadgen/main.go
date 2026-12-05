// loadgen: closed-loop (or open-loop with -rate) load generator for OpenAI-compatible
// chat completions. Records every request (raw CSV) and a JSON summary.
// Streaming integrity: counts SSE events, checks finish_reason and [DONE], and
// reassembles tool calls per index (falling back to id when index is absent) and
// validates each call's arguments as JSON.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	Start      float64 // s since test start
	Status     int
	LatencyMs  float64
	TTFTMs     float64 // first content/tool event (stream) or full body (non-stream)
	MaxGapMs   float64
	Events     int
	Bytes      int
	SawDone    bool
	Finish     string
	ToolCalls  int
	ToolValid  int
	ToolNames  string
	Err        string
	Body       string // non-stream content (truncated) for echo checks
}

type toolAcc struct {
	id, name string
	args     strings.Builder
}

func buildBody(model string, stream bool, promptBytes int, tools bool, includeUsage bool) []byte {
	prompt := strings.Repeat("x", promptBytes)
	m := map[string]any{
		"model":    model,
		"messages": []map[string]any{{"role": "system", "content": "You are a test."}, {"role": "user", "content": prompt}},
		"stream":   stream,
	}
	if stream && includeUsage {
		m["stream_options"] = map[string]any{"include_usage": true}
	}
	if tools {
		m["tools"] = []any{map[string]any{"type": "function", "function": map[string]any{
			"name": "get_weather", "description": "weather",
			"parameters": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}, "required": []string{"city"}}}}}
	}
	b, _ := json.Marshal(m)
	return b
}

func main() {
	url := flag.String("url", "http://127.0.0.1:4000/v1/chat/completions", "")
	model := flag.String("model", "ok", "")
	stream := flag.Bool("stream", false, "")
	usage := flag.Bool("usage", false, "stream_options.include_usage")
	conc := flag.Int("c", 1, "concurrency (closed loop)")
	rate := flag.Float64("rate", 0, "open-loop requests/sec (0 = closed loop)")
	dur := flag.Duration("d", 10*time.Second, "duration")
	n := flag.Int("n", 0, "total requests (overrides -d when >0)")
	warm := flag.Duration("warmup", 0, "warmup (results discarded)")
	prompt := flag.Int("prompt", 256, "prompt bytes")
	tools := flag.Bool("tools", false, "include tools")
	bodyFile := flag.String("bodyfile", "", "send exact bytes from file")
	cancelAfter := flag.Int("cancel-after", 0, "close stream after k events")
	timeout := flag.Duration("timeout", 60*time.Second, "per request timeout")
	out := flag.String("out", "", "prefix for .csv/.json output")
	label := flag.String("label", "", "label")
	flag.Parse()

	var body []byte
	if *bodyFile != "" {
		body, _ = os.ReadFile(*bodyFile)
	} else {
		body = buildBody(*model, *stream, *prompt, *tools, *usage)
	}
	tr := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		MaxIdleConns:        4096,
		MaxIdleConnsPerHost: 4096,
		DisableCompression:  true,
	}
	client := &http.Client{Transport: tr}

	one := func(t0 time.Time) result {
		start := time.Now()
		r := result{Start: start.Sub(t0).Seconds()}
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "POST", *url, bytes.NewReader(body))
		req.Header.Set("content-type", "application/json")
		req.Header.Set("authorization", "Bearer sk-bench-1234")
		resp, err := client.Do(req)
		if err != nil {
			r.Err = classify(err)
			r.LatencyMs = ms(time.Since(start))
			return r
		}
		r.Status = resp.StatusCode
		isSSE := strings.Contains(resp.Header.Get("content-type"), "event-stream")
		if !isSSE {
			b, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			r.Bytes = len(b)
			r.LatencyMs = ms(time.Since(start))
			r.TTFTMs = r.LatencyMs
			if err != nil {
				r.Err = "body:" + classify(err)
			}
			var cr struct {
				Choices []struct {
					Message struct {
						Content   *string `json:"content"`
						ToolCalls []struct {
							ID       string `json:"id"`
							Function struct{ Name, Arguments string } `json:"function"`
						} `json:"tool_calls"`
					} `json:"message"`
					FinishReason string `json:"finish_reason"`
				} `json:"choices"`
			}
			if json.Unmarshal(b, &cr) == nil && len(cr.Choices) > 0 {
				c := cr.Choices[0]
				r.Finish = c.FinishReason
				if c.Message.Content != nil {
					s := *c.Message.Content
					if len(s) > 80 {
						s = s[:80]
					}
					r.Body = s
				}
				names := []string{}
				for _, tc := range c.Message.ToolCalls {
					r.ToolCalls++
					names = append(names, tc.Function.Name)
					if json.Valid([]byte(tc.Function.Arguments)) {
						r.ToolValid++
					}
				}
				r.ToolNames = strings.Join(names, "|")
			} else if r.Status == 200 {
				r.Err = "bad_json_body"
			}
			return r
		}
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		var last time.Time
		accs := map[string]*toolAcc{}
		order := []string{}
		lastKey := ""
		for sc.Scan() {
			line := sc.Bytes()
			r.Bytes += len(line) + 1
			if !bytes.HasPrefix(line, []byte("data:")) {
				continue
			}
			now := time.Now()
			payload := bytes.TrimSpace(line[5:])
			if bytes.Equal(payload, []byte("[DONE]")) {
				r.SawDone = true
				continue
			}
			r.Events++
			if !last.IsZero() {
				if g := ms(now.Sub(last)); g > r.MaxGapMs {
					r.MaxGapMs = g
				}
			}
			last = now
			var ch struct {
				Choices []struct {
					Delta struct {
						Content   *string `json:"content"`
						ToolCalls []struct {
							Index    *int   `json:"index"`
							ID       string `json:"id"`
							Function struct {
								Name      string `json:"name"`
								Arguments string `json:"arguments"`
							} `json:"function"`
						} `json:"tool_calls"`
					} `json:"delta"`
					FinishReason *string `json:"finish_reason"`
				} `json:"choices"`
			}
			if err := json.Unmarshal(payload, &ch); err != nil {
				r.Err = "bad_sse_json"
				continue
			}
			for _, c := range ch.Choices {
				if r.TTFTMs == 0 && ((c.Delta.Content != nil && *c.Delta.Content != "") || len(c.Delta.ToolCalls) > 0) {
					r.TTFTMs = ms(now.Sub(start))
				}
				if c.FinishReason != nil && *c.FinishReason != "" {
					r.Finish = *c.FinishReason
				}
				for _, tc := range c.Delta.ToolCalls {
					key := ""
					if tc.Index != nil {
						key = fmt.Sprint(*tc.Index)
					} else if tc.ID != "" {
						key = "id:" + tc.ID
					} else {
						key = lastKey
					}
					if key == "" {
						key = "0"
					}
					a, ok := accs[key]
					if !ok {
						a = &toolAcc{}
						accs[key] = a
						order = append(order, key)
					}
					if tc.ID != "" {
						a.id = tc.ID
					}
					if tc.Function.Name != "" {
						a.name = tc.Function.Name
					}
					a.args.WriteString(tc.Function.Arguments)
					lastKey = key
				}
			}
			if *cancelAfter > 0 && r.Events >= *cancelAfter {
				r.Err = "client_cancelled"
				cancel()
				break
			}
		}
		if err := sc.Err(); err != nil && r.Err == "" {
			r.Err = "stream:" + classify(err)
		}
		resp.Body.Close()
		r.LatencyMs = ms(time.Since(start))
		names := []string{}
		for _, k := range order {
			a := accs[k]
			r.ToolCalls++
			names = append(names, a.name)
			if json.Valid([]byte(a.args.String())) {
				r.ToolValid++
			}
		}
		r.ToolNames = strings.Join(names, "|")
		if r.Err == "" && r.Status == 200 && (!r.SawDone || r.Finish == "") {
			r.Err = "incomplete_stream"
		}
		return r
	}

	var mu sync.Mutex
	var results []result
	t0 := time.Now()
	measureFrom := t0.Add(*warm)
	end := measureFrom.Add(*dur)
	var issued atomic.Int64
	record := func(r result, at time.Time) {
		if at.Before(measureFrom) {
			return
		}
		mu.Lock()
		results = append(results, r)
		mu.Unlock()
	}
	var wg sync.WaitGroup
	if *rate > 0 {
		interval := time.Duration(float64(time.Second) / *rate)
		next := time.Now()
		for {
			if *n > 0 && issued.Load() >= int64(*n) {
				break
			}
			if *n == 0 && time.Now().After(end) {
				break
			}
			issued.Add(1)
			wg.Add(1)
			go func() {
				defer wg.Done()
				s := time.Now()
				record(one(t0), s)
			}()
			next = next.Add(interval)
			time.Sleep(time.Until(next))
		}
	} else {
		for i := 0; i < *conc; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					if *n > 0 {
						if issued.Add(1) > int64(*n) {
							return
						}
					} else if time.Now().After(end) {
						return
					}
					s := time.Now()
					record(one(t0), s)
				}
			}()
		}
	}
	wg.Wait()
	wall := time.Since(measureFrom).Seconds()
	if *n > 0 {
		wall = time.Since(t0).Seconds()
	}
	sum := summarize(results, wall)
	sum["label"] = *label
	sum["url"] = *url
	sum["model"] = *model
	sum["stream"] = *stream
	sum["concurrency"] = *conc
	sum["rate"] = *rate
	sum["prompt_bytes"] = *prompt
	sum["request_bytes"] = len(body)
	js, _ := json.MarshalIndent(sum, "", " ")
	fmt.Println(string(js))
	if *out != "" {
		os.WriteFile(*out+".json", js, 0644)
		f, _ := os.Create(*out + ".csv")
		w := bufio.NewWriter(f)
		fmt.Fprintln(w, "start_s,status,latency_ms,ttft_ms,max_gap_ms,events,bytes,saw_done,finish,tool_calls,tool_valid,tool_names,err,body")
		for _, r := range results {
			fmt.Fprintf(w, "%.4f,%d,%.3f,%.3f,%.3f,%d,%d,%t,%s,%d,%d,%s,%s,%s\n", r.Start, r.Status, r.LatencyMs, r.TTFTMs, r.MaxGapMs, r.Events, r.Bytes, r.SawDone, r.Finish, r.ToolCalls, r.ToolValid, r.ToolNames, r.Err, strings.ReplaceAll(r.Body, ",", ";"))
		}
		w.Flush()
		f.Close()
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func classify(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "context deadline"), strings.Contains(s, "Timeout"):
		return "timeout"
	case strings.Contains(s, "connection reset"):
		return "reset"
	case strings.Contains(s, "EOF"):
		return "eof"
	case strings.Contains(s, "refused"):
		return "refused"
	case strings.Contains(s, "context canceled"):
		return "cancelled"
	}
	if i := strings.LastIndex(s, ": "); i >= 0 && i+2 < len(s) {
		s = s[i+2:]
	}
	if len(s) > 60 {
		s = s[:60]
	}
	return strings.ReplaceAll(s, ",", ";")
}

func pct(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return -1
	}
	i := int(math.Ceil(p/100*float64(len(xs)))) - 1
	if i < 0 {
		i = 0
	}
	return xs[i]
}

func summarize(rs []result, wall float64) map[string]any {
	var lat, ttft []float64
	ok := 0
	errs := map[string]int{}
	status := map[string]int{}
	finish := map[string]int{}
	toolCalls, toolValid, reqWithTools, toolCorrupt := 0, 0, 0, 0
	done := 0
	for _, r := range rs {
		status[fmt.Sprint(r.Status)]++
		if r.Err != "" {
			errs[r.Err]++
		}
		finish[r.Finish]++
		if r.SawDone {
			done++
		}
		if r.ToolCalls > 0 {
			reqWithTools++
			toolCalls += r.ToolCalls
			toolValid += r.ToolValid
			if r.ToolValid != r.ToolCalls {
				toolCorrupt++
			}
		}
		if r.Status == 200 && r.Err == "" {
			ok++
			lat = append(lat, r.LatencyMs)
			ttft = append(ttft, r.TTFTMs)
		}
	}
	sort.Float64s(lat)
	sort.Float64s(ttft)
	mean := 0.0
	for _, x := range lat {
		mean += x
	}
	if len(lat) > 0 {
		mean /= float64(len(lat))
	}
	return map[string]any{
		"requests": len(rs), "ok": ok, "wall_s": wall, "ok_rps": float64(ok) / wall,
		"lat_ms": map[string]float64{"mean": mean, "p50": pct(lat, 50), "p95": pct(lat, 95), "p99": pct(lat, 99), "max": pct(lat, 100)},
		"ttft_ms": map[string]float64{"p50": pct(ttft, 50), "p95": pct(ttft, 95), "p99": pct(ttft, 99)},
		"status": status, "errors": errs, "finish": finish, "saw_done": done,
		"tool": map[string]int{"requests_with_tools": reqWithTools, "calls": toolCalls, "valid": toolValid, "requests_with_invalid": toolCorrupt},
	}
}
