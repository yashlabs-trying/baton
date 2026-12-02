package backend

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Routing policies for a replica pool. All replicas of a pool must serve the
// same model with the same runtime identity; the pool only chooses where.
const (
	PolicyRoundRobin  = "round_robin"
	PolicyLeastLoaded = "least_loaded"
	PolicySession     = "session"    // affinity only, no load guard
	PolicyCacheLoad   = "cache_load" // affinity with a bounded-load guard
	// PolicyCompletion (Phase 13.5) minimises an estimate of completion
	// work: replica backlog (local placements, or fresh backend telemetry
	// when it shows more) plus this request's uncached work there, where the
	// gateway has already discounted the warm estimate by cache-evidence
	// confidence and restart epochs.
	PolicyCompletion = "expected_completion"
)

// Route reasons reported in RouteResult.Reason. A closed set (metric label).
const (
	RouteRoundRobin  = "round_robin"
	RouteLeastLoaded = "least_loaded"
	RouteNoKey       = "no_key"
	RouteSticky      = "sticky"     // replica of the session's previous turn
	RouteAffinity    = "affinity"   // rendezvous-hash owner of the key
	RouteOverflow    = "overflow"   // affinity target over the load bound
	RouteAllDown     = "all_down"   // every replica cooling down; fail open
	RouteCompletion  = "completion" // expected_completion picked a non-warm replica
)

const maxReplicas = 64

// RouteHint carries the per-request placement inputs from the gateway.
type RouteHint struct {
	// Key is the tenant-scoped session or prefix-group key; 0 means none.
	Key uint64
	// Cost is the estimated new work, in tokens, if the request runs where
	// none of its prefix is cached: estimated input + reserved output.
	Cost int64
	// WarmCost is the estimated new work on the affinity target, where the
	// session's previous prompt is likely still cached: the input delta
	// since the last observed turn + reserved output. Zero means unknown
	// (treated as Cost). Both are estimates.
	WarmCost int64
	// Preferred is the replica that served this session's previous turn, or
	// -1. It is the strongest available evidence of KV-cache residency short
	// of backend telemetry, and still only an estimate.
	Preferred int
	// Pinned is the replica chosen once at admission (Place), or -1. Every
	// attempt of the request uses it while it is healthy, so retries reuse
	// the same cache and the reported placement stays true.
	Pinned int
}

// RouteResult is filled by the pool so the gateway can report and remember
// the placement. Only the gateway goroutine handling the request reads it.
type RouteResult struct {
	Replica int
	Name    string
	Reason  string
	// Placements counts pool selections for this request (one per physical
	// dispatch through the pool).
	Placements int
}

type routeKey struct{}

type routeVal struct {
	hint RouteHint
	res  *RouteResult
}

// WithRoute attaches placement inputs and a result sink to ctx.
func WithRoute(ctx context.Context, hint RouteHint, res *RouteResult) context.Context {
	return context.WithValue(ctx, routeKey{}, routeVal{hint: hint, res: res})
}

func routeFrom(ctx context.Context) (RouteHint, *RouteResult) {
	v, ok := ctx.Value(routeKey{}).(routeVal)
	if !ok {
		return RouteHint{Preferred: -1, Pinned: -1}, nil
	}
	return v.hint, v.res
}

// Place selects a replica at admission time and returns the hint with the
// choice pinned, so the gateway can report the placement before the first
// response byte. Placement is a decision, not a dispatch: load is charged
// only when a request is actually sent.
func (p *Pool) Place(h RouteHint) (RouteHint, RouteResult) {
	i, reason := p.Select(h)
	h.Pinned = i
	return h, RouteResult{Replica: i, Name: p.replicas[i].name, Reason: reason}
}

func (p *Pool) healthy(i int) bool {
	d := p.replicas[i].downUntil.Load()
	return d == 0 || p.now().UnixNano() >= d
}

type replica struct {
	b         Backend
	name      string
	id        uint64
	load      atomic.Int64 // estimated in-flight tokens placed by this gateway
	active    atomic.Int64 // in-flight requests placed by this gateway
	downUntil atomic.Int64 // unix nanos; 0 = healthy
	// epoch counts suspected engine restarts. Cache evidence recorded under
	// an older epoch is void.
	epoch atomic.Uint32
	// unreachable is set when the replica failed at transport level; the
	// next success bumps the epoch (a process that refused connections has
	// likely restarted and lost its prefix cache).
	unreachable atomic.Bool
	teleMu      sync.Mutex
	tele        atomic.Pointer[Telemetry]
}

// PoolOptions configures a replica pool.
type PoolOptions struct {
	Name     string
	Replicas []Backend
	Names    []string
	Policy   string
	// SwitchMargin (tokens) is hysteresis: cache_load leaves the affinity
	// target only when another replica's estimated cost is lower by more
	// than this, which avoids oscillation between near-equal replicas.
	SwitchMargin int64
	// Cooldown removes a replica from selection after a transport-level or
	// overload failure. The next request after it expires probes it again.
	Cooldown time.Duration
	// OnSelect, when set, observes each placement (metrics).
	OnSelect func(replica, reason string)
	now      func() time.Time
}

// Pool routes one model across interchangeable replicas. It implements
// Backend, so the gateway lifecycle is unchanged: admission, MASI, the
// attempt loop and validation all run exactly as with a single backend.
type Pool struct {
	name     string
	replicas []*replica
	policy   string
	margin   int64
	cooldown time.Duration
	rr       atomic.Uint64
	onSelect func(string, string)
	now      func() time.Time
	// staleAfter bounds how old telemetry may be and still be used.
	staleAfter time.Duration
}

// NewPool validates options and builds a pool.
func NewPool(o PoolOptions) (*Pool, error) {
	if len(o.Replicas) == 0 {
		return nil, errors.New("pool: no replicas")
	}
	if len(o.Replicas) > maxReplicas {
		return nil, fmt.Errorf("pool: at most %d replicas", maxReplicas)
	}
	if len(o.Names) != len(o.Replicas) {
		return nil, errors.New("pool: one name per replica")
	}
	switch o.Policy {
	case "":
		o.Policy = PolicyCacheLoad
	case PolicyRoundRobin, PolicyLeastLoaded, PolicySession, PolicyCacheLoad, PolicyCompletion:
	default:
		return nil, fmt.Errorf("pool: unknown policy %q", o.Policy)
	}
	if o.SwitchMargin < 0 {
		return nil, errors.New("pool: switch_margin must be >= 0")
	}
	if o.Cooldown <= 0 {
		o.Cooldown = 5 * time.Second
	}
	if o.now == nil {
		o.now = time.Now
	}
	p := &Pool{name: o.Name, policy: o.Policy, margin: o.SwitchMargin,
		cooldown: o.Cooldown, onSelect: o.OnSelect, now: o.now}
	seen := map[string]bool{}
	for i, b := range o.Replicas {
		if b == nil {
			return nil, fmt.Errorf("pool: replica %d is nil", i)
		}
		n := o.Names[i]
		if n == "" || seen[n] {
			return nil, fmt.Errorf("pool: replica names must be unique and non-empty (%q)", n)
		}
		seen[n] = true
		p.replicas = append(p.replicas, &replica{b: b, name: n, id: nameID(n)})
	}
	return p, nil
}

func nameID(s string) uint64 {
	// FNV-1a; stable across processes so independent gateways agree on
	// rendezvous order for the same replica names.
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// mix is splitmix64's finalizer: a fast, well-distributed 64-bit mixer.
func mix(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func (p *Pool) Name() string { return p.name }

// Capabilities are the first replica's; replicas must be identical.
func (p *Pool) Capabilities() Capabilities { return p.replicas[0].b.Capabilities() }

// Replicas returns replica names in configuration order.
func (p *Pool) Replicas() []string {
	out := make([]string, len(p.replicas))
	for i, r := range p.replicas {
		out[i] = r.name
	}
	return out
}

// ForwardsRawBody delegates to the replicas, which share one configuration.
// It holds only if every replica would forward the raw body.
func (p *Pool) ForwardsRawBody(req *protocol.Request) bool {
	for _, r := range p.replicas {
		f, ok := r.b.(interface {
			ForwardsRawBody(*protocol.Request) bool
		})
		if !ok || !f.ForwardsRawBody(req) {
			return false
		}
	}
	return true
}

// Health reports healthy if any replica is healthy.
func (p *Pool) Health(ctx context.Context) error {
	var last error
	for _, r := range p.replicas {
		if err := r.b.Health(ctx); err == nil {
			return nil
		} else {
			last = err
		}
	}
	return last
}

// Select chooses a replica index for hint. It is exported for the routing
// simulator, which exercises the production decision function directly.
func (p *Pool) Select(h RouteHint) (int, string) {
	now := p.now().UnixNano()
	var healthy [maxReplicas]int
	n := 0
	for i, r := range p.replicas {
		if d := r.downUntil.Load(); d == 0 || now >= d {
			healthy[n] = i
			n++
		}
	}
	reasonOverride := ""
	if n == 0 {
		for i := range p.replicas {
			healthy[i] = i
		}
		n = len(p.replicas)
		reasonOverride = RouteAllDown
	}
	cands := healthy[:n]
	idx, reason := p.selectFrom(cands, h)
	if reasonOverride != "" {
		reason = reasonOverride
	}
	return idx, reason
}

func (p *Pool) leastLoaded(cands []int) int {
	// Ties rotate so equal replicas share work.
	start := int(p.rr.Add(1) % uint64(len(cands)))
	best, bestLoad := -1, int64(0)
	for k := 0; k < len(cands); k++ {
		i := cands[(start+k)%len(cands)]
		l := p.replicas[i].load.Load()
		if best < 0 || l < bestLoad {
			best, bestLoad = i, l
		}
	}
	return best
}

func (p *Pool) selectFrom(cands []int, h RouteHint) (int, string) {
	switch p.policy {
	case PolicyRoundRobin:
		return cands[int(p.rr.Add(1)%uint64(len(cands)))], RouteRoundRobin
	case PolicyLeastLoaded:
		return p.leastLoaded(cands), RouteLeastLoaded
	}
	if h.Key == 0 {
		return p.leastLoaded(cands), RouteNoKey
	}
	// Rendezvous (highest random weight) order over healthy candidates.
	var order [maxReplicas]int
	var score [maxReplicas]uint64
	m := len(cands)
	for k, i := range cands {
		order[k] = i
		score[k] = mix(h.Key ^ p.replicas[i].id)
	}
	for a := 1; a < m; a++ { // insertion sort, descending; m is small
		for b := a; b > 0 && score[b] > score[b-1]; b-- {
			score[b], score[b-1] = score[b-1], score[b]
			order[b], order[b-1] = order[b-1], order[b]
		}
	}
	pref := -1
	if h.Preferred >= 0 && h.Preferred < len(p.replicas) {
		for _, i := range cands {
			if i == h.Preferred {
				pref = i
				break
			}
		}
	}
	if p.policy == PolicySession {
		if pref >= 0 {
			return pref, RouteSticky
		}
		return order[0], RouteAffinity
	}
	if p.policy == PolicyCompletion {
		return p.selectCompletion(order[:m], h, pref)
	}
	// cache_load: estimated completion cost. Each replica's in-flight load
	// is the new work (uncached prefill + reserved decode) this gateway has
	// placed there; this request adds its warm cost on the affinity target
	// and its cold cost elsewhere. The target is kept unless another
	// replica is cheaper by more than the switch margin, so a warm but
	// overloaded replica loses to a cold, idle one.
	target, reason := order[0], RouteAffinity
	if pref >= 0 {
		target, reason = pref, RouteSticky
	}
	warm := h.WarmCost
	if warm <= 0 || warm > h.Cost {
		warm = h.Cost
	}
	targetScore := p.replicas[target].load.Load() + warm
	alt, altScore := -1, int64(0)
	for k := 0; k < m; k++ { // rendezvous order: ties spread by key
		i := order[k]
		if i == target {
			continue
		}
		if s := p.replicas[i].load.Load() + h.Cost; alt < 0 || s < altScore {
			alt, altScore = i, s
		}
	}
	if alt >= 0 && altScore+p.margin < targetScore {
		return alt, RouteOverflow
	}
	return target, reason
}

// selectCompletion scores every healthy replica as backlog + this request's
// work there. Backlog is the larger of this gateway's own in-flight estimate
// and the backlog visible in fresh backend telemetry (which includes other
// gateways' traffic). Work is the warm cost on the preferred replica (the
// gateway sets Preferred only when the cache evidence is in the current
// epoch) and the cold cost elsewhere. The preferred replica keeps the
// request unless another is better by more than the switch margin.
func (p *Pool) selectCompletion(order []int, h RouteHint, pref int) (int, string) {
	warm := h.WarmCost
	if warm <= 0 || warm > h.Cost {
		warm = h.Cost
	}
	score := func(i int) int64 {
		b := p.replicas[i].load.Load()
		if tb := p.telemetryBacklog(i, float64(h.Cost)); tb > float64(b) {
			b = int64(tb)
		}
		if i == pref {
			return b + warm
		}
		return b + h.Cost
	}
	best, bestScore := -1, int64(0)
	for _, i := range order { // rendezvous order breaks ties stably by key
		if s := score(i); best < 0 || s < bestScore {
			best, bestScore = i, s
		}
	}
	if pref >= 0 && best != pref && score(pref) <= bestScore+p.margin {
		return pref, RouteSticky
	}
	if best == pref {
		return best, RouteSticky
	}
	if best == order[0] && pref < 0 {
		return best, RouteAffinity
	}
	return best, RouteCompletion
}

// Epoch returns replica i's restart epoch.
func (p *Pool) Epoch(i int) uint32 { return p.replicas[i].epoch.Load() }

// Policy returns the pool's routing policy.
func (p *Pool) Policy() string { return p.policy }

// chargeFor returns the work charged to replica i for hint h: the warm cost
// on the affinity target, the cold cost elsewhere.
func (p *Pool) chargeFor(h RouteHint, i int, reason string) int64 {
	c := h.Cost
	if p.policy == PolicyCompletion && reason == RouteAffinity {
		// expected_completion credits warmth only to the evidence-backed
		// preferred replica (RouteSticky).
		return max(c, 1)
	}
	if h.WarmCost > 0 && h.WarmCost < c && (reason == RouteSticky || reason == RouteAffinity) {
		c = h.WarmCost
	}
	if c < 1 {
		c = 1
	}
	return c
}

func (p *Pool) acquire(ctx context.Context) (*replica, int64, *RouteResult) {
	h, res := routeFrom(ctx)
	var i int
	var reason string
	if h.Pinned >= 0 && h.Pinned < len(p.replicas) && p.healthy(h.Pinned) {
		i = h.Pinned
		if res != nil && res.Reason != "" {
			reason = res.Reason
		} else {
			reason = RouteSticky
		}
	} else {
		i, reason = p.Select(h)
	}
	r := p.replicas[i]
	cost := p.chargeFor(h, i, reason)
	r.load.Add(cost)
	r.active.Add(1)
	if res != nil {
		res.Replica, res.Name, res.Reason = i, r.name, reason
		res.Placements++
	}
	if p.onSelect != nil {
		p.onSelect(r.name, reason)
	}
	return r, cost, res
}

func (p *Pool) release(r *replica, cost int64, err error) {
	r.load.Add(-cost)
	r.active.Add(-1)
	if err == nil {
		if r.downUntil.Load() != 0 {
			r.downUntil.Store(0)
		}
		if r.unreachable.CompareAndSwap(true, false) {
			r.epoch.Add(1)
		}
		return
	}
	var be *Error
	if errors.As(err, &be) {
		// Cool down only on evidence the replica itself is unavailable or
		// overloaded; client cancellation and request errors do not count.
		if be.Code == "backend_unreachable" || be.Status == 429 || be.Status == 503 || be.Status == 502 {
			r.downUntil.Store(p.now().Add(p.cooldown).UnixNano())
		}
		if be.Code == "backend_unreachable" {
			r.unreachable.Store(true)
		}
	}
}

func (p *Pool) Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	r, cost, _ := p.acquire(ctx)
	resp, err := r.b.Chat(ctx, req)
	p.release(r, cost, err)
	return resp, err
}

func (p *Pool) ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	r, cost, _ := p.acquire(ctx)
	u, f, err := r.b.ChatStream(ctx, req, emit)
	p.release(r, cost, err)
	return u, f, err
}

func (p *Pool) RawCompletionStream(ctx context.Context, prompt string, sampling protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	r, cost, _ := p.acquire(ctx)
	u, f, err := r.b.RawCompletionStream(ctx, prompt, sampling, emit)
	p.release(r, cost, err)
	return u, f, err
}

// Load reports a replica's estimated in-flight tokens and requests placed by
// this gateway (for tests, metrics and the simulator).
func (p *Pool) Load(i int) (tokens, requests int64) {
	r := p.replicas[i]
	return r.load.Load(), r.active.Load()
}

// Charge returns the work production code would charge for placing h on i
// with reason (simulator).
func (p *Pool) Charge(h RouteHint, i int, reason string) int64 { return p.chargeFor(h, i, reason) }

// AddLoad adjusts a replica's estimated load. The simulator uses it to model
// completions; production code uses acquire/release.
func (p *Pool) AddLoad(i int, tokens int64) { p.replicas[i].load.Add(tokens) }

// MarkDown cools a replica down until d from now (simulator and tests).
func (p *Pool) MarkDown(i int, d time.Duration) {
	p.replicas[i].downUntil.Store(p.now().Add(d).UnixNano())
}

// SetClock replaces the pool clock (simulator and tests).
func (p *Pool) SetClock(now func() time.Time) { p.now = now }

// BumpEpoch marks replica i as restarted (simulator and tests; production
// learns restarts from telemetry counter resets or unreachable recovery).
func (p *Pool) BumpEpoch(i int) { p.replicas[i].epoch.Add(1) }
