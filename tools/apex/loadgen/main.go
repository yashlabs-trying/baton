// Command loadgen drives a fixed number of concurrent clients against one
// OpenAI-compatible endpoint for a fixed duration and prints one JSON line:
// successful requests only count as throughput; errors and non-2xx are
// reported separately. For streams it also reports time to first byte.
//
//	loadgen -url http://127.0.0.1:8080/v1/chat/completions -body req.json -c 32 -d 20s
package main

import (
	"bytes"
	"encoding/json"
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

type header []string

func (h *header) String() string     { return strings.Join(*h, ",") }
func (h *header) Set(v string) error { *h = append(*h, v); return nil }

func pct(d []time.Duration, p float64) float64 {
	if len(d) == 0 {
		return 0
	}
	return float64(d[int(float64(len(d)-1)*p)].Microseconds()) / 1000
}

func main() {
	url := flag.String("url", "", "target URL")
	bodyPath := flag.String("body", "", "request body file")
	conc := flag.Int("c", 8, "concurrent clients")
	dur := flag.Duration("d", 10*time.Second, "measured duration")
	warm := flag.Duration("warmup", 2*time.Second, "unmeasured warmup")
	label := flag.String("label", "", "label echoed in the output")
	var hdrs header
	flag.Var(&hdrs, "H", "header 'Name: value' (repeatable)")
	flag.Parse()
	body, err := os.ReadFile(*bodyPath)
	if err != nil || *url == "" {
		fmt.Fprintln(os.Stderr, "need -url and -body:", err)
		os.Exit(2)
	}
	tr := &http.Transport{MaxIdleConns: *conc * 2, MaxIdleConnsPerHost: *conc * 2, MaxConnsPerHost: *conc * 2, IdleConnTimeout: 90 * time.Second}
	client := &http.Client{Transport: tr, Timeout: 60 * time.Second}
	var mu sync.Mutex
	var lat, ttfb []time.Duration
	var ok, non2xx, errs int
	var bytesIn int64
	measuring := false
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < *conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 32<<10)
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
				if err != nil {
					mu.Lock()
					if measuring {
						errs++
					}
					mu.Unlock()
					continue
				}
				var first time.Duration
				var n int64
				for {
					k, rerr := resp.Body.Read(buf)
					if k > 0 && first == 0 {
						first = time.Since(t0)
					}
					n += int64(k)
					if rerr == io.EOF {
						break
					}
					if rerr != nil {
						break
					}
				}
				resp.Body.Close()
				d := time.Since(t0)
				mu.Lock()
				if measuring {
					if resp.StatusCode/100 == 2 {
						ok++
						lat = append(lat, d)
						ttfb = append(ttfb, first)
						bytesIn += n
					} else {
						non2xx++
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
	out := map[string]any{"label": *label, "concurrency": *conc, "seconds": elapsed.Seconds(),
		"ok": ok, "non_2xx": non2xx, "errors": errs, "rps": float64(ok) / elapsed.Seconds(),
		"p50_ms": pct(lat, 0.50), "p95_ms": pct(lat, 0.95), "p99_ms": pct(lat, 0.99),
		"ttfb_p50_ms": pct(ttfb, 0.50), "ttfb_p99_ms": pct(ttfb, 0.99),
		"mib_per_s": float64(bytesIn) / (1 << 20) / elapsed.Seconds(), "request_bytes": len(body)}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
