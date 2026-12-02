package backend

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

type stubBackend struct {
	name  string
	err   error
	calls int
	mu    sync.Mutex
	block chan struct{}
}

func (s *stubBackend) Name() string               { return "vllm" }
func (s *stubBackend) Capabilities() Capabilities { return Capabilities{NativeToolParsing: true} }
func (s *stubBackend) Health(context.Context) error {
	return nil
}
func (s *stubBackend) Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	if s.block != nil {
		<-s.block
	}
	if s.err != nil {
		return nil, s.err
	}
	return &protocol.Response{ID: s.name}, nil
}
func (s *stubBackend) ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	_, err := s.Chat(ctx, req)
	return &protocol.Usage{}, protocol.FinishStop, err
}
func (s *stubBackend) RawCompletionStream(ctx context.Context, prompt string, sp protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	_, err := s.Chat(ctx, nil)
	return &protocol.Usage{}, protocol.FinishStop, err
}

func newTestPool(t *testing.T, n int, policy string) (*Pool, []*stubBackend) {
	t.Helper()
	var bs []Backend
	var stubs []*stubBackend
	var names []string
	for i := 0; i < n; i++ {
		s := &stubBackend{name: fmt.Sprintf("r%d", i)}
		stubs = append(stubs, s)
		bs = append(bs, s)
		names = append(names, s.name)
	}
	p, err := NewPool(PoolOptions{Name: "vllm", Replicas: bs, Names: names, Policy: policy, SwitchMargin: 1000})
	if err != nil {
		t.Fatal(err)
	}
	return p, stubs
}

func TestPoolRendezvousIsStableAndBalanced(t *testing.T) {
	p, _ := newTestPool(t, 4, PolicySession)
	counts := make([]int, 4)
	for k := uint64(1); k <= 40000; k++ {
		key := mix(k)
		a, _ := p.Select(RouteHint{Key: key, Preferred: -1, Pinned: -1})
		b, _ := p.Select(RouteHint{Key: key, Preferred: -1, Pinned: -1})
		if a != b {
			t.Fatal("affinity not deterministic")
		}
		counts[a]++
	}
	for i, c := range counts {
		if c < 9000 || c > 11000 {
			t.Fatalf("replica %d owns %d of 40000 keys; want ~10000", i, c)
		}
	}
}

func TestPoolRemovingReplicaMovesOnlyItsKeys(t *testing.T) {
	p, _ := newTestPool(t, 4, PolicySession)
	owner := map[uint64]int{}
	for k := uint64(1); k <= 5000; k++ {
		owner[k], _ = p.Select(RouteHint{Key: mix(k), Preferred: -1})
	}
	p.MarkDown(2, time.Hour)
	moved := 0
	for k := uint64(1); k <= 5000; k++ {
		got, _ := p.Select(RouteHint{Key: mix(k), Preferred: -1})
		if got == 2 {
			t.Fatal("down replica selected")
		}
		if owner[k] != 2 && got != owner[k] {
			moved++
		}
	}
	if moved != 0 {
		t.Fatalf("%d keys not owned by the removed replica moved", moved)
	}
}

func TestPoolStickyUnlessOverloaded(t *testing.T) {
	p, _ := newTestPool(t, 2, PolicyCacheLoad)
	// Session's previous turn ran on replica 1: a 20k-token prompt of which
	// ~19k is likely cached there (warm cost 1.5k) versus 20.5k elsewhere.
	h := RouteHint{Key: 12345, Preferred: 1, Cost: 20500, WarmCost: 1500}
	if i, r := p.Select(h); i != 1 || r != RouteSticky {
		t.Fatalf("got %d %s want sticky 1", i, r)
	}
	// Warm replica busy with 15k tokens of new work: still cheaper than a
	// cold prefill elsewhere (15k+1.5k < 0+20.5k).
	p.AddLoad(1, 15000)
	if i, r := p.Select(h); i != 1 || r != RouteSticky {
		t.Fatalf("got %d %s want sticky under moderate load", i, r)
	}
	// Warm replica far more loaded: the cold, idle replica finishes sooner.
	p.AddLoad(1, 30000)
	if i, r := p.Select(h); i != 0 || r != RouteOverflow {
		t.Fatalf("got %d %s want overflow to 0", i, r)
	}
	// Within the switch margin the session stays (hysteresis).
	p.AddLoad(1, -45000+19500) // target 19.5k+1.5k=21k vs 20.5k: diff 500 < margin 1000
	if i, r := p.Select(h); i != 1 || r != RouteSticky {
		t.Fatalf("got %d %s want sticky within margin", i, r)
	}
	// Unknown warm cost is treated as cold cost: plain least-loaded with
	// stickiness on ties.
	p2, _ := newTestPool(t, 2, PolicyCacheLoad)
	p2.AddLoad(1, 5000)
	if i, _ := p2.Select(RouteHint{Key: 1, Preferred: 1, Cost: 2000}); i != 0 {
		t.Fatal("without warm-cost evidence the lighter replica should win")
	}
	// The session policy ignores load entirely (ablation baseline).
	ps, _ := newTestPool(t, 2, PolicySession)
	ps.AddLoad(1, 1<<30)
	if i, _ := ps.Select(h); i != 1 {
		t.Fatal("session policy must ignore load")
	}
}

func TestPoolChargesWarmCostOnTarget(t *testing.T) {
	p, _ := newTestPool(t, 2, PolicyCacheLoad)
	h := RouteHint{Key: 5, Preferred: 0, Cost: 10000, WarmCost: 800, Pinned: -1}
	var res RouteResult
	_, _ = p.Chat(WithRoute(context.Background(), h, &res), &protocol.Request{})
	if res.Replica != 0 || res.Reason != RouteSticky {
		t.Fatalf("%+v", res)
	}
	if p.Charge(h, 0, RouteSticky) != 800 || p.Charge(h, 1, RouteOverflow) != 10000 {
		t.Fatal("warm cost must be charged only on the affinity target")
	}
}

func TestPoolNoKeyUsesLeastLoaded(t *testing.T) {
	p, _ := newTestPool(t, 3, PolicyCacheLoad)
	p.AddLoad(0, 100)
	p.AddLoad(2, 50)
	if i, r := p.Select(RouteHint{Preferred: -1}); i != 1 || r != RouteNoKey {
		t.Fatalf("got %d %s", i, r)
	}
}

func TestPoolCooldownAndFailOpen(t *testing.T) {
	p, stubs := newTestPool(t, 2, PolicyCacheLoad)
	clock := time.Unix(100, 0)
	p.SetClock(func() time.Time { return clock })
	stubs[0].err = &Error{Code: "backend_unreachable", Retryable: true}
	var res RouteResult
	ctx := WithRoute(context.Background(), RouteHint{Key: 7, Preferred: 0, Cost: 10, Pinned: -1}, &res)
	if _, err := p.Chat(ctx, &protocol.Request{}); err == nil || res.Replica != 0 {
		t.Fatalf("expected failure on replica 0, got replica %d err %v", res.Replica, err)
	}
	if i, _ := p.Select(RouteHint{Key: 7, Preferred: 0}); i != 1 {
		t.Fatal("cooling replica selected")
	}
	// Request-level errors (e.g. 400) do not cool a replica down.
	stubs[1].err = &Error{Status: 400, Code: "invalid_request"}
	_, _ = p.Chat(WithRoute(context.Background(), RouteHint{Key: 7, Preferred: 1, Pinned: -1}, &res), &protocol.Request{})
	if i, _ := p.Select(RouteHint{Key: 7, Preferred: 1}); i != 1 {
		t.Fatal("400 must not cool a replica down")
	}
	// Both down: fail open rather than refuse.
	p.MarkDown(1, time.Minute)
	if _, r := p.Select(RouteHint{Key: 7, Preferred: -1}); r != RouteAllDown {
		t.Fatalf("reason %s", r)
	}
	// After cooldown, the replica returns.
	clock = clock.Add(10 * time.Minute)
	if i, _ := p.Select(RouteHint{Key: 7, Preferred: 0}); i != 0 {
		t.Fatal("replica did not return after cooldown")
	}
}

func TestPoolLoadAccountingReturnsToZero(t *testing.T) {
	p, stubs := newTestPool(t, 3, PolicyCacheLoad)
	block := make(chan struct{})
	for _, s := range stubs {
		s.block = block
	}
	var wg sync.WaitGroup
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx := WithRoute(context.Background(), RouteHint{Key: uint64(i%7 + 1), Cost: 100, Preferred: -1, Pinned: -1}, &RouteResult{})
			_, _ = p.Chat(ctx, &protocol.Request{})
		}(i)
	}
	time.Sleep(50 * time.Millisecond)
	var total int64
	for i := 0; i < 3; i++ {
		tok, _ := p.Load(i)
		total += tok
	}
	if total != 6000 {
		t.Fatalf("in-flight load %d want 6000", total)
	}
	close(block)
	wg.Wait()
	for i := 0; i < 3; i++ {
		if tok, req := p.Load(i); tok != 0 || req != 0 {
			t.Fatalf("replica %d leaked load %d/%d", i, tok, req)
		}
	}
}

func TestPoolValidation(t *testing.T) {
	s := &stubBackend{}
	for _, o := range []PoolOptions{
		{},
		{Replicas: []Backend{s}, Names: []string{}},
		{Replicas: []Backend{s, s}, Names: []string{"a", "a"}},
		{Replicas: []Backend{s}, Names: []string{"a"}, Policy: "magic"},
		{Replicas: []Backend{s}, Names: []string{"a"}, SwitchMargin: -1},
	} {
		if _, err := NewPool(o); err == nil {
			t.Errorf("accepted %+v", o)
		}
	}
}

func TestPoolForwardsRawBodyRequiresAllReplicas(t *testing.T) {
	a, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:1", Model: "m"})
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:2", Model: "m"})
	c, _ := NewOpenAIBackend(OpenAIOptions{Name: "vllm", BaseURL: "http://127.0.0.1:3", Model: "m", ModelOverride: "other"})
	req := &protocol.Request{Model: "m", RawBody: []byte(`{"model":"m"}`)}
	p, _ := NewPool(PoolOptions{Name: "vllm", Replicas: []Backend{a, b}, Names: []string{"a", "b"}})
	if !p.ForwardsRawBody(req) {
		t.Fatal("identical replicas must forward raw")
	}
	q, _ := NewPool(PoolOptions{Name: "vllm", Replicas: []Backend{a, c}, Names: []string{"a", "c"}})
	if q.ForwardsRawBody(req) {
		t.Fatal("a replica that re-encodes must disable raw forwarding for the pool")
	}
}

func BenchmarkPoolSelect(b *testing.B) {
	for _, n := range []int{2, 8} {
		var bs []Backend
		var names []string
		for i := 0; i < n; i++ {
			bs = append(bs, &stubBackend{})
			names = append(names, fmt.Sprint("r", i))
		}
		p, _ := NewPool(PoolOptions{Name: "x", Replicas: bs, Names: names})
		b.Run(fmt.Sprintf("replicas=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				p.Select(RouteHint{Key: uint64(i) * 0x9e3779b97f4a7c15, Cost: 1000, Preferred: i % n})
			}
		})
	}
}

func TestPoolPinnedPlacementUsedUntilUnhealthy(t *testing.T) {
	p, stubs := newTestPool(t, 3, PolicyCacheLoad)
	h, placed := p.Place(RouteHint{Key: 99, Preferred: -1, Cost: 10})
	var res RouteResult
	res = placed
	for k := 0; k < 3; k++ {
		_, _ = p.Chat(WithRoute(context.Background(), h, &res), &protocol.Request{})
		if res.Replica != placed.Replica {
			t.Fatalf("attempt %d moved from pinned replica %d to %d", k, placed.Replica, res.Replica)
		}
	}
	if stubs[placed.Replica].calls != 3 || res.Placements != 3 {
		t.Fatalf("calls=%d placements=%d", stubs[placed.Replica].calls, res.Placements)
	}
	p.MarkDown(placed.Replica, time.Hour)
	_, _ = p.Chat(WithRoute(context.Background(), h, &res), &protocol.Request{})
	if res.Replica == placed.Replica {
		t.Fatal("pinned replica used while cooling down")
	}
}
