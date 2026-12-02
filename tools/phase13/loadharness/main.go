// Command loadharness is the Phase 13 end-to-end harness. It runs a
// deterministic OpenAI-compatible mock upstream, or drives load at one or more
// targets (direct-to-mock, a gateway, LiteLLM) across request sizes and
// concurrency levels, recording client-observed latency and the target
// process's resident memory. It makes no external calls and spends nothing.
//
//	loadharness -mode mock -addr 127.0.0.1:18000
//	loadharness -mode drive -target direct=http://127.0.0.1:18000 \
//	    -target baton=http://127.0.0.1:18093,pid=1234 -out results.jsonl
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashlabs-opensource/baton/internal/agentpayload"
)

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ";") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	var targets multiFlag
	mode := flag.String("mode", "drive", "mock | drive")
	addr := flag.String("addr", "127.0.0.1:18000", "mock listen address")
	flag.Var(&targets, "target", "name=baseURL[,pid=N][,authfile=PATH] (repeatable)")
	sizes := flag.String("sizes", "1KiB,10KiB,100KiB,1MiB,4MiB,8MiB,16MiB,32MiB", "request sizes")
	concs := flag.String("conc", "1,8,64,256,1000", "concurrency levels")
	maxInflight := flag.Int64("max-inflight-bytes", 512<<20, "skip cells where size*concurrency exceeds this")
	cellTime := flag.Duration("cell-time", 6*time.Second, "measurement time per cell")
	minReq := flag.Int("min-requests", 30, "minimum measured requests per cell (time permitting x3)")
	out := flag.String("out", "loadharness.jsonl", "JSONL output")
	path := flag.String("path", "/v1/chat/completions", "request path")
	auth := flag.String("auth", "", "bearer token")
	flag.Parse()
	switch *mode {
	case "mock":
		runMock(*addr)
	case "drive":
		f, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		enc := json.NewEncoder(f)
		for _, sz := range strings.Split(*sizes, ",") {
			n := parseSize(sz)
			body := agentpayload.Generate(n, false)
			for _, cs := range strings.Split(*concs, ",") {
				c, _ := strconv.Atoi(cs)
				if int64(n)*int64(c) > *maxInflight {
					enc.Encode(map[string]any{"size": sz, "concurrency": c, "skipped": "size*concurrency exceeds max-inflight-bytes", "limit": *maxInflight})
					continue
				}
				for _, t := range targets {
					r := driveCell(parseTarget(t), *path, *auth, sz, body, c, *cellTime, *minReq)
					enc.Encode(r)
					log.Printf("%-8s %-7s c=%-4d n=%-5d err=%-4d p50=%8.2fms p95=%8.2fms peakRSS=%6.1fMiB", r.Target, sz, c, r.N, r.Errors, r.P50ms, r.P95ms, float64(r.PeakRSSKiB)/1024)
				}
			}
		}
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}

func parseSize(s string) int {
	mult := 1
	switch {
	case strings.HasSuffix(s, "KiB"):
		mult, s = 1<<10, strings.TrimSuffix(s, "KiB")
	case strings.HasSuffix(s, "MiB"):
		mult, s = 1<<20, strings.TrimSuffix(s, "MiB")
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("bad size %q", s)
	}
	return v * mult
}

type target struct {
	name, url string
	pid       int
	auth      string
}

func parseTarget(s string) target {
	name, rest, _ := strings.Cut(s, "=")
	parts := strings.Split(rest, ",")
	t := target{name: name, url: parts[0]}
	for _, p := range parts[1:] {
		if v, ok := strings.CutPrefix(p, "pid="); ok {
			t.pid, _ = strconv.Atoi(v)
		}
		if v, ok := strings.CutPrefix(p, "authfile="); ok {
			b, err := os.ReadFile(v)
			if err != nil {
				log.Fatalf("authfile: %v", err)
			}
			t.auth = strings.TrimSpace(string(b))
		}
	}
	return t
}

type cellResult struct {
	Target        string         `json:"target"`
	Size          string         `json:"size"`
	BodyBytes     int            `json:"body_bytes"`
	Concurrency   int            `json:"concurrency"`
	N             int            `json:"n"`
	Errors        int            `json:"errors"`
	ErrorStatuses map[string]int `json:"error_statuses,omitempty"`
	P50ms         float64        `json:"p50_ms"`
	P90ms         float64        `json:"p90_ms"`
	P95ms         float64        `json:"p95_ms"`
	P99ms         float64        `json:"p99_ms"`
	MaxMs         float64        `json:"max_ms"`
	MeanMs        float64        `json:"mean_ms"`
	RPS           float64        `json:"throughput_rps"`
	PeakRSSKiB    int64          `json:"peak_rss_kib,omitempty"`
	BeforeRSSKiB  int64          `json:"before_rss_kib,omitempty"`
	After3sRSSKiB int64          `json:"after_3s_rss_kib,omitempty"`
	WallSeconds   float64        `json:"wall_seconds"`
	Measured      string         `json:"measured"`
}

func rssKiB(pid int) int64 {
	if pid <= 0 {
		return 0
	}
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "VmRSS:"); ok {
			n, _ := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "kB")), 10, 64)
			return n
		}
	}
	return 0
}

func driveCell(t target, path, auth, size string, body []byte, c int, cellTime time.Duration, minReq int) cellResult {
	tr := &http.Transport{MaxIdleConns: c + 16, MaxIdleConnsPerHost: c + 16, MaxConnsPerHost: 0, IdleConnTimeout: 30 * time.Second,
		DisableCompression: true, DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext}
	client := &http.Client{Transport: tr, Timeout: 120 * time.Second}
	defer tr.CloseIdleConnections()
	do := func() (time.Duration, int, error) {
		req, _ := http.NewRequest(http.MethodPost, t.url+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if a := cmp.Or(t.auth, auth); a != "" {
			req.Header.Set("Authorization", "Bearer "+a)
		}
		st := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return 0, 0, err
		}
		_, err = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return time.Since(st), resp.StatusCode, err
	}
	// Warm-up: one request per worker, unmeasured.
	var wg sync.WaitGroup
	for i := 0; i < c; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); do() }()
	}
	wg.Wait()
	before := rssKiB(t.pid)
	var peak atomic.Int64
	stop := make(chan struct{})
	go func() {
		tk := time.NewTicker(20 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tk.C:
				if r := rssKiB(t.pid); r > peak.Load() {
					peak.Store(r)
				}
			}
		}
	}()
	var mu sync.Mutex
	lat := make([]time.Duration, 0, 1024)
	errs := map[string]int{}
	deadline := time.Now().Add(cellTime)
	hardDeadline := time.Now().Add(3 * cellTime)
	var issued atomic.Int64
	ctx, cancel := context.WithDeadline(context.Background(), hardDeadline)
	defer cancel()
	start := time.Now()
	for i := 0; i < c; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				k := issued.Add(1)
				if time.Now().After(deadline) && k > int64(minReq) {
					return
				}
				d, status, err := do()
				mu.Lock()
				switch {
				case err != nil:
					errs["transport"]++
				case status != 200:
					errs[strconv.Itoa(status)]++
				default:
					lat = append(lat, d)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	wall := time.Since(start)
	close(stop)
	time.Sleep(3 * time.Second)
	r := cellResult{Target: t.name, Size: size, BodyBytes: len(body), Concurrency: c, N: len(lat), WallSeconds: wall.Seconds(),
		PeakRSSKiB: peak.Load(), BeforeRSSKiB: before, After3sRSSKiB: rssKiB(t.pid), Measured: "client-observed TTLB, local loopback, non-streaming"}
	for k, v := range errs {
		r.Errors += v
		if r.ErrorStatuses == nil {
			r.ErrorStatuses = map[string]int{}
		}
		r.ErrorStatuses[k] = v
	}
	if len(lat) > 0 {
		sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
		q := func(p float64) float64 {
			return float64(lat[min(len(lat)-1, int(p*float64(len(lat))))].Microseconds()) / 1000
		}
		var sum time.Duration
		for _, d := range lat {
			sum += d
		}
		r.P50ms, r.P90ms, r.P95ms, r.P99ms = q(0.50), q(0.90), q(0.95), q(0.99)
		r.MaxMs = float64(lat[len(lat)-1].Microseconds()) / 1000
		r.MeanMs = float64(sum.Microseconds()) / 1000 / float64(len(lat))
		r.RPS = float64(len(lat)) / wall.Seconds()
	}
	return r
}

// runMock serves a deterministic OpenAI-compatible upstream: it reads the
// whole request body (so upload cost is real) and returns a fixed completion.
func runMock(addr string) {
	var reqs, bytesIn atomic.Int64
	mux := http.NewServeMux()
	resp := []byte(`{"id":"chatcmpl-mock","object":"chat.completion","created":1764633600,"model":"qwen2.5-7b-instruct-awq","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":1,"total_tokens":11}}`)
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		reqs.Add(1)
		bytesIn.Add(n)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", strconv.Itoa(len(resp)))
		w.Write(resp)
	})
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"object":"list","data":[{"id":"qwen2.5-7b-instruct-awq","object":"model"}]}`)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	mux.HandleFunc("/mock/stats", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"requests":%d,"bytes_in":%d}`, reqs.Load(), bytesIn.Load())
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("mock upstream on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
