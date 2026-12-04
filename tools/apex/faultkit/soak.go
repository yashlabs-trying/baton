package faultkit

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// soakMix is the adversarial network soak workload: mostly healthy traffic
// with every upstream fault interleaved. Each mode is judged by the matrix
// case that preregistered its expected outcome.
var soakMix = []struct {
	mode   string
	stream bool
	weight int
	expect string // matrix case name
}{
	{"ok", false, 30, "baseline_ok"},
	{"ok", true, 20, "baseline_ok_stream"},
	{"slow", false, 6, "slow_upstream"},
	{"s429", false, 4, "upstream_429"},
	{"s503", false, 4, "upstream_503_echoing_credentials"},
	{"malformed", false, 4, "malformed_json"},
	{"truncated", false, 4, "truncated_body"},
	{"partial_stream", true, 4, "partial_stream"},
	{"bad_chunk", true, 4, "malformed_stream_chunk"},
	{"eof_after_receipt", false, 4, "eof_after_receipt"},
	{"exec_disconnect", false, 4, "exec_then_disconnect"},
	{"stall", false, 2, "idle_stall_after_headers"},
	{"stall_stream", true, 2, "idle_stall_mid_stream"},
	{"cancel", true, 4, "client_cancel"},
	{"big_stream", true, 4, "slow_client"},
}

// Soak drives the main gateway with the adversarial mix for d, sampling
// resources every interval, then checks recovery: no upstream request left
// open, healthy traffic fully succeeds, resources back near the pre-soak
// footprint. It returns true only if no request had an unexpected outcome
// and recovery passed.
func (r *Runner) Soak(d time.Duration, workers int, interval time.Duration, emit func(map[string]any)) bool {
	expect := map[string]Expect{}
	for _, c := range Cases() {
		expect[c.Name] = c.Expect
	}
	total := 0
	for _, m := range soakMix {
		total += m.weight
	}
	time.Sleep(300 * time.Millisecond)
	before := r.T.Resources()
	emit(map[string]any{"phase": "before", "resources": before})
	var (
		mu         sync.Mutex
		counts     = map[string]int{}
		unexpected = map[string]int{}
		examples   = map[string]any{}
		requests   atomic.Int64
		cancelIDs  []string
	)
	stop := time.Now().Add(d)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(seed))
			for time.Now().Before(stop) {
				x := rng.Intn(total)
				i := 0
				for ; x >= soakMix[i].weight; i++ {
					x -= soakMix[i].weight
				}
				m := soakMix[i]
				id := r.newID()
				var o Observed
				switch m.mode {
				case "cancel":
					ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
					o = r.do(ctx, "main", body("hang", id, true), true, 0)
					cancel()
					mu.Lock()
					cancelIDs = append(cancelIDs, id)
					mu.Unlock()
				case "big_stream":
					o = r.do(context.Background(), "main", body(m.mode, id, true), true, time.Millisecond)
				default:
					o = r.do(context.Background(), "main", body(m.mode, id, m.stream), m.stream, 0)
				}
				requests.Add(1)
				key := m.expect
				var f []string
				if m.mode != "cancel" {
					o.Physical = r.Up.Hits(id)
					e := expect[m.expect]
					e.UpstreamCanceled = false // judged in aggregate below
					if e.MaxSeconds > 0 {
						e.MaxSeconds += 2 // queueing under load
					}
					f = Check(e, o)
				}
				mu.Lock()
				counts[key]++
				if len(f) > 0 {
					unexpected[key]++
					if _, ok := examples[key]; !ok {
						examples[key] = map[string]any{"failures": f, "got": o}
					}
				}
				mu.Unlock()
			}
		}(int64(w + 1))
	}
	tick := time.NewTicker(interval)
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
loop:
	for {
		select {
		case <-done:
			break loop
		case <-tick.C:
			emit(map[string]any{"phase": "load", "t": time.Now().UTC().Format(time.RFC3339), "requests": requests.Load(),
				"upstream_active": r.Up.Active(), "resources": r.T.Resources()})
		}
	}
	tick.Stop()

	// Recovery.
	pass := true
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && r.Up.Active() > 0 {
		time.Sleep(50 * time.Millisecond)
	}
	notCanceled := 0
	for _, id := range cancelIDs {
		if r.Up.Hits(id) > 0 && r.Up.Canceled(id) == 0 {
			notCanceled++
		}
	}
	healthy, healthyOK := 50, 0
	for i := 0; i < healthy; i++ {
		o := r.do(context.Background(), "main", body("ok", r.newID(), i%2 == 1), i%2 == 1, 0)
		if o.Complete {
			healthyOK++
		}
	}
	r.client.CloseIdleConnections()
	time.Sleep(2 * time.Second)
	after := r.T.Resources()
	var rec []string
	if r.Up.Active() != 0 {
		rec = append(rec, fmt.Sprintf("upstream still serving %d requests", r.Up.Active()))
	}
	if notCanceled > 0 {
		rec = append(rec, fmt.Sprintf("%d canceled client requests left their upstream request open", notCanceled))
	}
	if healthyOK != healthy {
		rec = append(rec, fmt.Sprintf("only %d/%d healthy requests succeeded after the soak", healthyOK, healthy))
	}
	for k, b := range before {
		a := after[k]
		switch k {
		case "rss_kb", "heap_kb":
			if a > 2*b+65536 {
				rec = append(rec, fmt.Sprintf("%s %v -> %v", k, b, a))
			}
		default:
			if a > b+16 {
				rec = append(rec, fmt.Sprintf("%s %v -> %v", k, b, a))
			}
		}
	}
	nUnexpected := 0
	for _, v := range unexpected {
		nUnexpected += v
	}
	pass = nUnexpected == 0 && len(rec) == 0
	emit(map[string]any{"phase": "summary", "duration_s": d.Seconds(), "workers": workers, "requests": requests.Load(),
		"by_case": counts, "unexpected": unexpected, "unexpected_examples": examples, "cancel_requests": len(cancelIDs),
		"recovery_failures": rec, "resources_before": before, "resources_after": after, "pass": pass})
	return pass
}
