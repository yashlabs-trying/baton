package backend

// Phase 13.5 backend telemetry.
//
// An external gateway cannot see GPU memory. What vLLM and SGLang do expose,
// on their Prometheus endpoint, is queue state, KV-cache utilisation and
// monotonic counters (prompt tokens, requests, prefix-cache hits/queries).
// Baton reads them on a bounded period (never per request) and derives:
//
//   - backlog: requests waiting and running on the replica, including work
//     placed by other gateways, which local in-flight accounting cannot see;
//   - restart detection: a monotonic counter that decreases means the engine
//     restarted and its prefix cache is gone (epoch bump);
//   - cache pressure: KV-cache utilisation near 1 means eviction is likely.
//
// Metric names are taken from the engines' sources (vllm/v1/metrics/
// loggers.py; sglang/srt/observability/metrics_collector.py). Unknown or
// missing metrics leave fields at -1; telemetry is advisory and its absence
// never affects request forwarding.

import (
	"bufio"
	"bytes"
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Telemetry is one parsed scrape of a replica. -1 means not reported.
type Telemetry struct {
	At            time.Time
	Waiting       float64
	Running       float64
	KVUsage       float64 // 0..1
	PromptTokens  float64 // counter
	CachedPrompt  float64 // counter: prompt tokens served from prefix cache
	GenTokens     float64 // counter
	Requests      float64 // counter (finished requests)
	PrefixHits    float64 // counter (vLLM)
	PrefixQueries float64 // counter (vLLM)
	HitRate       float64 // gauge (SGLang)
	// Derived from the previous scrape of the same epoch.
	AvgPromptTokens float64
	// AvgUncachedPrompt is the mean prompt tokens per request that actually
	// needed prefill (prompt minus cached). Queue work is uncached work.
	AvgUncachedPrompt float64
	AvgGenTokens      float64
	WindowHitRatio    float64
	Epoch             uint32
}

var metricAliases = map[string]string{
	"vllm:num_requests_waiting":       "waiting",
	"sglang:num_queue_reqs":           "waiting",
	"vllm:num_requests_running":       "running",
	"sglang:num_running_reqs":         "running",
	"vllm:kv_cache_usage_perc":        "kv",
	"vllm:gpu_cache_usage_perc":       "kv", // older vLLM name
	"sglang:token_usage":              "kv",
	"vllm:prompt_tokens_total":        "prompt",
	"vllm:prompt_tokens_cached_total": "cachedprompt",
	"sglang:cached_tokens_total":      "cachedprompt",
	"sglang:prompt_tokens_total":      "prompt",
	"vllm:generation_tokens_total":    "gen",
	"sglang:generation_tokens_total":  "gen",
	"vllm:request_success_total":      "requests",
	"sglang:num_requests_total":       "requests",
	"vllm:prefix_cache_hits_total":    "hits",
	"vllm:prefix_cache_queries_total": "queries",
	"sglang:cache_hit_rate":           "hitrate",
}

// ParsePrometheus extracts the known metrics from a Prometheus text
// exposition, summing samples across label sets (several engines or models
// behind one endpoint). It ignores everything else and never fails: an
// unparsable line is skipped.
func ParsePrometheus(body []byte, at time.Time) Telemetry {
	t := Telemetry{At: at, Waiting: -1, Running: -1, KVUsage: -1, PromptTokens: -1, CachedPrompt: -1, GenTokens: -1,
		Requests: -1, PrefixHits: -1, PrefixQueries: -1, HitRate: -1, AvgPromptTokens: -1, AvgUncachedPrompt: -1, AvgGenTokens: -1, WindowHitRatio: -1}
	kvN := 0
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 4096), 64<<10)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		name := line
		if i := bytes.IndexAny(line, "{ "); i >= 0 {
			name = line[:i]
		}
		key, ok := metricAliases[string(name)]
		if !ok {
			continue
		}
		rest := line[len(name):]
		if len(rest) > 0 && rest[0] == '{' {
			j := bytes.LastIndexByte(rest, '}')
			if j < 0 {
				continue
			}
			rest = rest[j+1:]
		}
		fields := strings.Fields(string(rest))
		if len(fields) == 0 {
			continue
		}
		v, err := strconv.ParseFloat(fields[0], 64)
		if err != nil || v != v { // NaN
			continue
		}
		add := func(p *float64) {
			if *p < 0 {
				*p = 0
			}
			*p += v
		}
		switch key {
		case "waiting":
			add(&t.Waiting)
		case "running":
			add(&t.Running)
		case "kv":
			add(&t.KVUsage)
			kvN++
		case "prompt":
			add(&t.PromptTokens)
		case "cachedprompt":
			add(&t.CachedPrompt)
		case "gen":
			add(&t.GenTokens)
		case "requests":
			add(&t.Requests)
		case "hits":
			add(&t.PrefixHits)
		case "queries":
			add(&t.PrefixQueries)
		case "hitrate":
			t.HitRate = v
		}
	}
	if kvN > 1 {
		t.KVUsage /= float64(kvN) // mean utilisation across engines
	}
	if t.KVUsage > 1.5 { // some versions report percent
		t.KVUsage /= 100
	}
	return t
}

// counterReset reports whether any monotonic counter went backwards between
// two scrapes: the engine restarted and its prefix cache is empty.
func counterReset(prev, cur Telemetry) bool {
	dec := func(a, b float64) bool { return a >= 0 && b >= 0 && b < a }
	return dec(prev.PromptTokens, cur.PromptTokens) || dec(prev.Requests, cur.Requests) ||
		dec(prev.GenTokens, cur.GenTokens) || dec(prev.PrefixQueries, cur.PrefixQueries)
}

// derive fills window averages from the previous scrape of the same epoch.
func derive(prev, cur *Telemetry) {
	if prev == nil {
		return
	}
	dr := cur.Requests - prev.Requests
	if prev.Requests >= 0 && cur.Requests >= 0 && dr > 0 {
		if cur.PromptTokens >= 0 && prev.PromptTokens >= 0 {
			cur.AvgPromptTokens = (cur.PromptTokens - prev.PromptTokens) / dr
		}
		if cur.GenTokens >= 0 && prev.GenTokens >= 0 {
			cur.AvgGenTokens = (cur.GenTokens - prev.GenTokens) / dr
		}
		if cur.AvgPromptTokens >= 0 && cur.CachedPrompt >= 0 && prev.CachedPrompt >= 0 {
			cur.AvgUncachedPrompt = cur.AvgPromptTokens - (cur.CachedPrompt-prev.CachedPrompt)/dr
		}
	} else {
		cur.AvgPromptTokens, cur.AvgGenTokens, cur.AvgUncachedPrompt = prev.AvgPromptTokens, prev.AvgGenTokens, prev.AvgUncachedPrompt
	}
	if dq := cur.PrefixQueries - prev.PrefixQueries; prev.PrefixQueries >= 0 && dq > 0 {
		cur.WindowHitRatio = (cur.PrefixHits - prev.PrefixHits) / dq
	} else if cur.HitRate >= 0 {
		cur.WindowHitRatio = cur.HitRate
	} else {
		cur.WindowHitRatio = prev.WindowHitRatio
	}
}

// metricsScraper is implemented by backends that can fetch their engine's
// Prometheus endpoint with the backend's own client and credentials.
type metricsScraper interface {
	ScrapeMetrics(ctx context.Context, path string) ([]byte, error)
}

// TelemetryOptions configures the bounded poller.
type TelemetryOptions struct {
	Interval   time.Duration // default 2s
	Path       string        // default /metrics
	StaleAfter time.Duration // default 3 x Interval
	Timeout    time.Duration // per scrape; default 1s
	OnScrape   func(replica string, ok bool, restarted bool)
}

// StartTelemetry starts one goroutine per replica that scrapes on a fixed
// period until ctx is done. Replicas that cannot scrape are skipped.
func (p *Pool) StartTelemetry(ctx context.Context, o TelemetryOptions) {
	if o.Interval <= 0 {
		o.Interval = 2 * time.Second
	}
	if o.Path == "" {
		o.Path = "/metrics"
	}
	if o.StaleAfter <= 0 {
		o.StaleAfter = 3 * o.Interval
	}
	if o.Timeout <= 0 {
		o.Timeout = time.Second
	}
	p.staleAfter = o.StaleAfter
	for i, r := range p.replicas {
		s, ok := r.b.(metricsScraper)
		if !ok {
			continue
		}
		go func(i int, name string, s metricsScraper) {
			tk := time.NewTicker(o.Interval)
			defer tk.Stop()
			for {
				sctx, cancel := context.WithTimeout(ctx, o.Timeout)
				body, err := s.ScrapeMetrics(sctx, o.Path)
				cancel()
				restarted := false
				if err == nil {
					restarted = p.SetTelemetry(i, ParsePrometheus(body, p.now()))
				}
				if o.OnScrape != nil {
					o.OnScrape(name, err == nil, restarted)
				}
				select {
				case <-ctx.Done():
					return
				case <-tk.C:
				}
			}
		}(i, r.name, s)
	}
}

// SetTelemetry records a scrape for replica i and reports whether it
// detected a restart (epoch bump). Exported for the simulator and tests.
func (p *Pool) SetTelemetry(i int, t Telemetry) bool {
	r := p.replicas[i]
	r.teleMu.Lock()
	defer r.teleMu.Unlock()
	prev := r.tele.Load()
	restarted := false
	if prev != nil && counterReset(*prev, t) {
		r.epoch.Add(1)
		restarted = true
		prev = nil
	}
	derive(prev, &t)
	t.Epoch = r.epoch.Load()
	r.tele.Store(&t)
	return restarted
}

// Telemetry returns the latest scrape for replica i and whether it is fresh.
func (p *Pool) Telemetry(i int) (Telemetry, bool) {
	t := p.replicas[i].tele.Load()
	if t == nil {
		return Telemetry{}, false
	}
	stale := p.staleAfter
	if stale <= 0 {
		stale = 6 * time.Second
	}
	return *t, p.now().Sub(t.At) <= stale
}

// CacheView summarises what the gateway may use for cache evidence on
// replica i: its restart epoch and, when telemetry is fresh, KV pressure.
type CacheView struct {
	Epoch          uint32
	TelemetryFresh bool
	KVUsage        float64
}

func (p *Pool) CacheView(i int) CacheView {
	if p == nil || i < 0 || i >= len(p.replicas) {
		return CacheView{}
	}
	v := CacheView{Epoch: p.replicas[i].epoch.Load(), KVUsage: -1}
	if t, fresh := p.Telemetry(i); fresh {
		v.TelemetryFresh, v.KVUsage = true, t.KVUsage
	}
	return v
}

// telemetryBacklog estimates the work queued on a replica in tokens from a
// fresh scrape, in the same units as local accounting (uncached prefill +
// decode): waiting requests owe their uncached prefill and their decode;
// running requests about half their decode. Charging waiting requests their
// full prompt overstates cache-warm replicas and pushes sessions off their
// caches (cachesim, Phase 13.5). It returns -1 without fresh data.
func (p *Pool) telemetryBacklog(i int, fallbackPrompt float64) float64 {
	t, fresh := p.Telemetry(i)
	if !fresh || t.Waiting < 0 {
		return -1
	}
	prompt := t.AvgUncachedPrompt
	if prompt < 0 && t.AvgPromptTokens > 0 && t.WindowHitRatio >= 0 {
		prompt = t.AvgPromptTokens * (1 - t.WindowHitRatio)
	}
	if prompt < 0 {
		prompt = t.AvgPromptTokens
	}
	if prompt <= 0 {
		prompt = fallbackPrompt
	}
	gen := t.AvgGenTokens
	if gen <= 0 {
		gen = 256
	}
	running := t.Running
	if running < 0 {
		running = 0
	}
	return t.Waiting*(prompt+gen) + running*gen/2
}

var _ sync.Locker = (*sync.Mutex)(nil)
