// Command routesim is a SIMULATED routing ablation for Baton's replica pool.
//
// It drives the production decision function (backend.Pool.Select, via
// Place-equivalent calls with a simulated clock) against simulated inference
// replicas, and compares it with comparator policies on identical traces.
// Nothing here is a measurement of real GPU behaviour: the replica model is
// deliberately simple and every output row is labeled "simulated".
//
// Replica model (per replica):
//   - a block-level prefix cache (16-token blocks, chained block hashes as in
//     vLLM's prefix caching, LRU eviction, fixed capacity in blocks);
//   - one prefill engine shared by all requests on the replica (prefill
//     work is serialized: it is compute-bound and batches poorly against a
//     busy GPU), rate prefill_tps for uncached tokens;
//   - `slots` concurrent decode sequences, each at decode_tps tokens/s.
//
// Workload: agent sessions with a shared system+tools prefix, a unique task,
// and append-only turns (assistant output + tool observation), think time
// between turns, Poisson session arrivals.
package main

import (
	"container/heap"
	"container/list"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const blockTokens = 16

// ---------------------------------------------------------------- replicas

type lru struct {
	cap   int
	ll    *list.List
	items map[uint64]*list.Element
}

func newLRU(capBlocks int) *lru {
	return &lru{cap: capBlocks, ll: list.New(), items: make(map[uint64]*list.Element, capBlocks)}
}

// match returns the number of leading blocks present and touches them.
func (c *lru) match(blocks []uint64) int {
	n := 0
	for _, b := range blocks {
		e, ok := c.items[b]
		if !ok {
			break
		}
		c.ll.MoveToFront(e)
		n++
	}
	return n
}

func (c *lru) insert(blocks []uint64) {
	for _, b := range blocks {
		if e, ok := c.items[b]; ok {
			c.ll.MoveToFront(e)
			continue
		}
		c.items[b] = c.ll.PushFront(b)
		for c.ll.Len() > c.cap {
			old := c.ll.Back()
			c.ll.Remove(old)
			delete(c.items, old.Value.(uint64))
		}
	}
}

func (c *lru) clear() { c.ll.Init(); c.items = map[uint64]*list.Element{} }

type replica struct {
	cache        *lru
	prefillTPS   float64
	decodeTPS    float64
	slots        int
	active       int
	prefillFree  float64 // time the prefill engine becomes free
	queue        []*request
	busyPrefillS float64
	downUntil    float64
}

// --------------------------------------------------------------- workload

type session struct {
	id         int
	blocks     []uint64 // full-block chain hashes of the token stream so far
	tokens     int      // total tokens in the stream so far
	partial    uint64   // signature of the trailing partial block
	turnsLeft  int
	lastRep    int
	key        uint64
	parallel   int // concurrent requests per turn (sub-agents sharing the key)
	prevPrompt int
}

type request struct {
	s        *session
	rep      int
	arrive   float64
	start    float64
	prompt   int
	blocks   []uint64
	out      int
	cost     int64
	cached   int
	deadline float64
	last     bool // last of a parallel batch: drives the next turn
}

func mix(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

// appendTokens extends a session's block chain with n tokens of segment seg.
func (s *session) appendTokens(seg uint64, n int) {
	for i := 0; i < n; i++ {
		s.partial = mix(s.partial ^ (seg*0x100000001b3 + uint64(i)))
		s.tokens++
		if s.tokens%blockTokens == 0 {
			parent := uint64(0)
			if len(s.blocks) > 0 {
				parent = s.blocks[len(s.blocks)-1]
			}
			s.blocks = append(s.blocks, mix(parent^s.partial))
			s.partial = 0
		}
	}
}

// ----------------------------------------------------------------- events

type event struct {
	t    float64
	kind int // 0 session arrival, 1 turn issue, 2 completion
	s    *session
	r    *request
	seq  int
}

type eventQ []*event

func (q eventQ) Len() int { return len(q) }
func (q eventQ) Less(i, j int) bool {
	if q[i].t == q[j].t {
		return q[i].seq < q[j].seq
	}
	return q[i].t < q[j].t
}
func (q eventQ) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *eventQ) Push(x any)   { *q = append(*q, x.(*event)) }
func (q *eventQ) Pop() any     { o := *q; n := len(o); e := o[n-1]; *q = o[:n-1]; return e }

// --------------------------------------------------------------- policies

type router interface {
	name() string
	pick(s *session, cost, warm int64, now float64) (int, int64)
	done(rep int, cost int64)
	sent(rep int, cost int64, r *request)
}

// prodRouter wraps the production backend.Pool decision function.
type prodRouter struct {
	label string
	pool  *backend.Pool
	clock *time.Time
	ns    *[]float64
}

func (p *prodRouter) name() string { return p.label }
func (p *prodRouter) pick(s *session, cost, warm int64, now float64) (int, int64) {
	*p.clock = time.Unix(0, int64(now*1e9))
	h := backend.RouteHint{Key: s.key, Cost: cost, WarmCost: warm, Preferred: s.lastRep, Pinned: -1}
	t0 := time.Now()
	i, reason := p.pool.Select(h)
	*p.ns = append(*p.ns, float64(time.Since(t0).Nanoseconds()))
	return i, p.pool.Charge(h, i, reason)
}
func (p *prodRouter) sent(rep int, cost int64, r *request) { p.pool.AddLoad(rep, cost) }
func (p *prodRouter) done(rep int, cost int64)             { p.pool.AddLoad(rep, -cost) }

// leastRequests: least active requests (vLLM production-stack / common LB).
type leastRequests struct {
	active []int
	rng    *rand.Rand
}

func (l *leastRequests) name() string { return "B_least_requests" }
func (l *leastRequests) pick(s *session, cost, warm int64, now float64) (int, int64) {
	best, bestN := -1, 0
	off := l.rng.Intn(len(l.active))
	for k := range l.active {
		i := (k + off) % len(l.active)
		if best < 0 || l.active[i] < bestN {
			best, bestN = i, l.active[i]
		}
	}
	return best, cost
}
func (l *leastRequests) sent(rep int, cost int64, r *request) { l.active[rep]++ }
func (l *leastRequests) done(rep int, cost int64)             { l.active[rep]-- }

// prefixTrie: router-side longest-prefix index without a load guard
// (vLLM production-stack PrefixAwareRouter behaviour: longest match, random
// among ties, least-inflight below a minimum match).
type prefixTrie struct {
	owners map[uint64]uint64 // block hash -> replica bitmask
	active []int
	minBlk int
	rng    *rand.Rand
	cur    *session
}

func (p *prefixTrie) name() string { return "D_prefix_trie_no_load" }
func (p *prefixTrie) pick(s *session, cost, warm int64, now float64) (int, int64) {
	mask, depth := ^uint64(0), 0
	for _, b := range s.blocks {
		m := p.owners[b] & mask
		if m == 0 {
			break
		}
		mask, depth = m, depth+1
	}
	if depth < p.minBlk {
		best, bestN := -1, 0
		for i, n := range p.active {
			if best < 0 || n < bestN {
				best, bestN = i, n
			}
		}
		return best, cost
	}
	var c []int
	for i := range p.active {
		if mask&(1<<uint(i)) != 0 {
			c = append(c, i)
		}
	}
	return c[p.rng.Intn(len(c))], cost
}
func (p *prefixTrie) sent(rep int, cost int64, r *request) {
	p.active[rep]++
	for _, b := range r.blocks {
		p.owners[b] |= 1 << uint(rep)
	}
}
func (p *prefixTrie) done(rep int, cost int64) { p.active[rep]-- }

// random: LiteLLM simple-shuffle with equal weights.
type random struct {
	rng *rand.Rand
	n   int
}

func (r *random) name() string { return "G_random_litellm_shuffle" }
func (r *random) pick(s *session, cost, warm int64, now float64) (int, int64) {
	return r.rng.Intn(r.n), cost
}
func (r *random) sent(int, int64, *request) {}
func (r *random) done(int, int64)           {}

// ---------------------------------------------------------------- scenario

type scenario struct {
	Name          string  `json:"name"`
	Replicas      int     `json:"replicas"`
	Slots         int     `json:"slots"`
	CacheBlocks   int     `json:"cache_blocks"`
	PrefillTPS    float64 `json:"prefill_tps"`
	DecodeTPS     float64 `json:"decode_tps"`
	SlowReplica   float64 `json:"slow_replica_factor"` // replica 0 speed multiplier (1 = none)
	SessionRate   float64 `json:"session_rate_per_s"`
	SharedTokens  int     `json:"shared_prefix_tokens"`
	TaskTokens    int     `json:"task_tokens"`
	TurnsMin      int     `json:"turns_min"`
	TurnsMax      int     `json:"turns_max"`
	ObsMin        int     `json:"obs_tokens_min"`
	ObsMax        int     `json:"obs_tokens_max"`
	OutMin        int     `json:"out_tokens_min"`
	OutMax        int     `json:"out_tokens_max"`
	ThinkS        float64 `json:"think_s"`
	Duration      float64 `json:"duration_s"`
	DeadlineS     float64 `json:"deadline_s"`
	HotFraction   float64 `json:"hot_session_fraction"`
	HotParallel   int     `json:"hot_parallel_requests"`
	RestartAt     float64 `json:"restart_at_s"`
	UniquePrompts bool    `json:"unique_prompts"`
}

type result struct {
	Label            string  `json:"label"`
	Scenario         string  `json:"scenario"`
	Policy           string  `json:"policy"`
	Seed             int64   `json:"seed"`
	Completed        int     `json:"completed"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CachedTokens     int64   `json:"simulated_cached_tokens"`
	PrefillTokens    int64   `json:"computed_prefill_tokens"`
	HitRatio         float64 `json:"simulated_hit_ratio"`
	MeanLatencyS     float64 `json:"mean_latency_s"`
	P50LatencyS      float64 `json:"p50_latency_s"`
	P95LatencyS      float64 `json:"p95_latency_s"`
	P99LatencyS      float64 `json:"p99_latency_s"`
	MeanTTFTS        float64 `json:"mean_ttft_s"`
	P95TTFTS         float64 `json:"p95_ttft_s"`
	MeanQueueS       float64 `json:"mean_queue_s"`
	DeadlineMisses   int     `json:"deadline_misses"`
	GoodputPerS      float64 `json:"goodput_within_deadline_per_s"`
	PrefillImbalance float64 `json:"prefill_busy_max_over_mean"`
	SelectNsP50      float64 `json:"select_ns_p50,omitempty"`
	SelectNsP99      float64 `json:"select_ns_p99,omitempty"`
}

func pct(v []float64, p float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	i := int(math.Ceil(p*float64(len(s)))) - 1
	if i < 0 {
		i = 0
	}
	return s[i]
}

func mean(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	t := 0.0
	for _, x := range v {
		t += x
	}
	return t / float64(len(v))
}

type nopBackend struct{}

func (nopBackend) Name() string                       { return "sim" }
func (nopBackend) Capabilities() backend.Capabilities { return backend.Capabilities{} }
func (nopBackend) Health(context.Context) error       { return nil }
func (nopBackend) Chat(context.Context, *protocol.Request) (*protocol.Response, error) {
	return nil, nil
}
func (nopBackend) ChatStream(context.Context, *protocol.Request, func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	return nil, "", nil
}
func (nopBackend) RawCompletionStream(context.Context, string, protocol.Sampling, func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	return nil, "", nil
}

func makeRouter(policy string, sc scenario, seed int64, ns *[]float64) (router, *backend.Pool, *time.Time) {
	rng := rand.New(rand.NewSource(seed ^ 0x5eed))
	prod := func(label, pol string, margin int64) (router, *backend.Pool, *time.Time) {
		var bs []backend.Backend
		var names []string
		for i := 0; i < sc.Replicas; i++ {
			bs = append(bs, nopBackend{})
			names = append(names, fmt.Sprintf("r%d", i))
		}
		p, err := backend.NewPool(backend.PoolOptions{Name: "sim", Replicas: bs, Names: names, Policy: pol, SwitchMargin: margin, Cooldown: 10 * time.Second})
		if err != nil {
			panic(err)
		}
		clock := time.Unix(0, 0)
		p.SetClock(func() time.Time { return clock })
		return &prodRouter{label: label, pool: p, clock: &clock, ns: ns}, p, &clock
	}
	switch policy {
	case "A_round_robin":
		return prod(policy, backend.PolicyRoundRobin, 0)
	case "B_least_requests":
		return &leastRequests{active: make([]int, sc.Replicas), rng: rng}, nil, nil
	case "B2_least_tokens_baton":
		return prod(policy, backend.PolicyLeastLoaded, 0)
	case "C_session_affinity_baton":
		return prod(policy, backend.PolicySession, 0)
	case "D_prefix_trie_no_load":
		return &prefixTrie{owners: map[uint64]uint64{}, active: make([]int, sc.Replicas), minBlk: 1024 / blockTokens, rng: rng}, nil, nil
	case "E_cache_load_baton":
		return prod(policy, backend.PolicyCacheLoad, 1024)
	case "E0_cache_load_margin0":
		return prod(policy, backend.PolicyCacheLoad, 0)
	case "E4_cache_load_margin4096":
		return prod(policy, backend.PolicyCacheLoad, 4096)
	case "G_random_litellm_shuffle":
		return &random{rng: rng, n: sc.Replicas}, nil, nil
	}
	panic("unknown policy " + policy)
}

func run(sc scenario, policy string, seed int64) result {
	rng := rand.New(rand.NewSource(seed))
	var selNs []float64
	rt, pool, _ := makeRouter(policy, sc, seed, &selNs)
	reps := make([]*replica, sc.Replicas)
	for i := range reps {
		f := 1.0
		if i == 0 && sc.SlowReplica > 0 {
			f = sc.SlowReplica
		}
		reps[i] = &replica{cache: newLRU(sc.CacheBlocks), prefillTPS: sc.PrefillTPS * f, decodeTPS: sc.DecodeTPS * f, slots: sc.Slots}
	}
	q := &eventQ{}
	seq := 0
	push := func(e *event) { seq++; e.seq = seq; heap.Push(q, e) }
	// Session arrivals.
	t := 0.0
	sid := 0
	for {
		t += rng.ExpFloat64() / sc.SessionRate
		if t > sc.Duration {
			break
		}
		sid++
		s := &session{id: sid, lastRep: -1, key: mix(uint64(sid) * 0x9e3779b97f4a7c15), parallel: 1}
		if sc.HotFraction > 0 && rng.Float64() < sc.HotFraction {
			s.parallel = sc.HotParallel
		}
		s.turnsLeft = sc.TurnsMin + rng.Intn(sc.TurnsMax-sc.TurnsMin+1)
		if !sc.UniquePrompts {
			s.appendTokens(0, sc.SharedTokens) // shared system + tools
		} else {
			s.appendTokens(uint64(sid)<<20|1, sc.SharedTokens)
		}
		s.appendTokens(uint64(sid)<<20|2, sc.TaskTokens)
		push(&event{t: t, kind: 1, s: s})
	}
	var lat, ttft, queue []float64
	var res result
	misses := 0
	restarted := false
	startOn := func(r *request, now float64) {
		rep := reps[r.rep]
		rep.active++
		r.start = now
		matched := rep.cache.match(r.blocks)
		r.cached = matched * blockTokens
		if r.cached > r.prompt {
			r.cached = r.prompt
		}
		uncached := r.prompt - r.cached
		pstart := math.Max(now, rep.prefillFree)
		pdur := float64(uncached) / rep.prefillTPS
		rep.prefillFree = pstart + pdur
		rep.busyPrefillS += pdur
		first := pstart + pdur
		fin := first + float64(r.out)/rep.decodeTPS
		ttft = append(ttft, first-r.arrive)
		queue = append(queue, pstart-r.arrive)
		push(&event{t: fin, kind: 2, r: r})
	}
	for q.Len() > 0 {
		e := heap.Pop(q).(*event)
		now := e.t
		if sc.RestartAt > 0 && !restarted && now >= sc.RestartAt {
			restarted = true
			reps[0].cache.clear()
			reps[0].downUntil = now + 10
			if pool != nil {
				// Production pools learn of the restart from failed requests;
				// the simulator marks the cooldown directly.
				pool.MarkDown(0, 10*time.Second)
			}
		}
		switch e.kind {
		case 1: // issue a turn (possibly several parallel requests)
			s := e.s
			out := sc.OutMin + rng.Intn(sc.OutMax-sc.OutMin+1)
			for k := 0; k < s.parallel; k++ {
				prompt := s.tokens
				blocks := append([]uint64(nil), s.blocks...)
				cost := int64(prompt + out)
				// What the gateway would know: the previous turn's prompt
				// size as reported by the backend.
				var warm int64
				if s.prevPrompt > 0 && s.lastRep >= 0 {
					warm = int64(prompt-s.prevPrompt) + int64(out)
				}
				rep, charge := rt.pick(s, cost, warm, now)
				cost = charge
				if reps[rep].downUntil > now {
					// A down replica cannot serve: the request fails fast and
					// is re-placed (one physical failover), as with cooldown.
					for i := range reps {
						if reps[i].downUntil <= now {
							rep = i
							break
						}
					}
				}
				r := &request{s: s, rep: rep, arrive: now, prompt: prompt, blocks: blocks, out: out, cost: cost, deadline: now + sc.DeadlineS, last: k == s.parallel-1}
				rt.sent(rep, cost, r)
				s.lastRep = rep
				if k == s.parallel-1 {
					s.prevPrompt = prompt
				}
				res.PromptTokens += int64(prompt)
				if reps[rep].active < reps[rep].slots {
					startOn(r, now)
				} else {
					reps[rep].queue = append(reps[rep].queue, r)
				}
			}
		case 2: // completion
			r := e.r
			rep := reps[r.rep]
			rep.active--
			rt.done(r.rep, r.cost)
			res.Completed++
			res.CachedTokens += int64(r.cached)
			res.PrefillTokens += int64(r.prompt - r.cached)
			l := now - r.arrive
			lat = append(lat, l)
			if now > r.deadline {
				misses++
			}
			// The finished sequence's KV (prompt + output) is now cached.
			s := r.s
			if r.last {
				s.appendTokens(uint64(s.id)<<20|uint64(1000+s.turnsLeft*2), r.out)
				full := s.blocks
				rep.cache.insert(full)
				s.turnsLeft--
				if s.turnsLeft > 0 {
					obs := sc.ObsMin + rng.Intn(sc.ObsMax-sc.ObsMin+1)
					s.appendTokens(uint64(s.id)<<20|uint64(1001+s.turnsLeft*2), obs)
					push(&event{t: now + sc.ThinkS*(0.5+rng.Float64()), kind: 1, s: s})
				}
			} else {
				rep.cache.insert(r.blocks)
			}
			if len(rep.queue) > 0 {
				nx := rep.queue[0]
				rep.queue = rep.queue[1:]
				startOn(nx, now)
			}
		}
	}
	res.Scenario, res.Policy, res.Seed, res.Label = sc.Name, policy, seed, "simulated"
	if res.PromptTokens > 0 {
		res.HitRatio = float64(res.CachedTokens) / float64(res.PromptTokens)
	}
	res.MeanLatencyS, res.P50LatencyS, res.P95LatencyS, res.P99LatencyS = mean(lat), pct(lat, .5), pct(lat, .95), pct(lat, .99)
	res.MeanTTFTS, res.P95TTFTS, res.MeanQueueS = mean(ttft), pct(ttft, .95), mean(queue)
	res.DeadlineMisses = misses
	res.GoodputPerS = float64(res.Completed-misses) / sc.Duration
	var busy []float64
	for _, r := range reps {
		busy = append(busy, r.busyPrefillS)
	}
	mx := 0.0
	for _, b := range busy {
		mx = math.Max(mx, b)
	}
	if m := mean(busy); m > 0 {
		res.PrefillImbalance = mx / m
	}
	if len(selNs) > 0 {
		res.SelectNsP50, res.SelectNsP99 = pct(selNs, .5), pct(selNs, .99)
	}
	return res
}

func scenarios() []scenario {
	base := scenario{Replicas: 4, Slots: 8, CacheBlocks: 150000 / blockTokens, PrefillTPS: 6000, DecodeTPS: 40,
		SlowReplica: 1, SessionRate: 0.10, SharedTokens: 3000, TaskTokens: 300, TurnsMin: 8, TurnsMax: 30,
		ObsMin: 200, ObsMax: 2500, OutMin: 60, OutMax: 300, ThinkS: 2, Duration: 1800, DeadlineS: 60}
	s1 := base
	s1.Name = "S1_agent_sessions_moderate_load"
	s2 := base
	s2.Name = "S2_agent_sessions_high_load"
	s2.SessionRate = 0.16
	s3 := base
	s3.Name = "S3_heterogeneous_one_slow_replica"
	s3.SlowReplica = 0.4
	s3.SessionRate = 0.12
	s4 := base
	s4.Name = "S4_adversarial_hot_parallel_sessions"
	s4.HotFraction = 0.15
	s4.HotParallel = 8
	s4.SessionRate = 0.07
	s5 := base
	s5.Name = "S5_replica_restart_cache_flush"
	s5.RestartAt = 600
	s5.SessionRate = 0.12
	s6 := base
	s6.Name = "S6_cache_unfriendly_unique_prompts"
	s6.UniquePrompts = true
	s6.TurnsMin, s6.TurnsMax = 1, 1
	s6.SessionRate = 1.2
	s7 := base
	s7.Name = "S7_small_cache_pressure"
	s7.CacheBlocks = 40000 / blockTokens
	s7.SessionRate = 0.12
	return []scenario{s1, s2, s3, s4, s5, s6, s7}
}

func main() {
	out := flag.String("out", "", "JSONL output")
	seeds := flag.Int("seeds", 5, "seeds per cell")
	only := flag.String("only", "", "comma-separated scenario names")
	flag.Parse()
	policies := []string{"A_round_robin", "B_least_requests", "B2_least_tokens_baton", "C_session_affinity_baton", "D_prefix_trie_no_load", "E0_cache_load_margin0", "E_cache_load_baton", "E4_cache_load_margin4096", "G_random_litellm_shuffle"}
	var w *json.Encoder
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		w = json.NewEncoder(f)
	}
	for _, sc := range scenarios() {
		if *only != "" {
			match := false
			for _, o := range strings.Split(*only, ",") {
				if o != "" && strings.HasPrefix(sc.Name, o) {
					match = true
				}
			}
			if !match {
				continue
			}
		}
		fmt.Printf("\n== %s (SIMULATED; mean over %d seeds)\n", sc.Name, *seeds)
		fmt.Printf("%-26s %7s %7s %8s %8s %8s %8s %6s %7s %6s\n", "policy", "hit%", "prefillM", "meanLat", "p95Lat", "p95TTFT", "queue", "miss", "good/s", "imbal")
		for _, p := range policies {
			var rs []result
			for k := 0; k < *seeds; k++ {
				r := run(sc, p, int64(1000+k))
				rs = append(rs, r)
				if w != nil {
					_ = w.Encode(r)
				}
			}
			agg := func(f func(result) float64) float64 {
				var v []float64
				for _, r := range rs {
					v = append(v, f(r))
				}
				return mean(v)
			}
			fmt.Printf("%-26s %6.1f%% %7.1fM %7.2fs %7.2fs %7.2fs %7.2fs %6.0f %7.3f %6.2f\n", p,
				100*agg(func(r result) float64 { return r.HitRatio }),
				agg(func(r result) float64 { return float64(r.PrefillTokens) })/1e6,
				agg(func(r result) float64 { return r.MeanLatencyS }),
				agg(func(r result) float64 { return r.P95LatencyS }),
				agg(func(r result) float64 { return r.P95TTFTS }),
				agg(func(r result) float64 { return r.MeanQueueS }),
				agg(func(r result) float64 { return float64(r.DeadlineMisses) }),
				agg(func(r result) float64 { return r.GoodputPerS }),
				agg(func(r result) float64 { return r.PrefillImbalance }))
		}
	}
}
