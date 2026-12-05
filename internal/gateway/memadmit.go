package gateway

import (
	"context"
	"errors"
	"sync"
	"time"
)

// memAdmission (Phase 13.5) bounds the memory that in-flight requests may
// use, not only their bodies. A request is charged its body size times a
// cost factor: in-process profiling puts total per-request allocation at
// about 3.3x the body for large non-streaming agent requests (decode
// skeleton, IR strings, forwarding), and the Phase 13 body-only budget let
// peak RSS reach 3.8x the budget. Requests whose length is declared reserve
// before any body byte is read. When the budget is full a request waits in a
// FIFO queue for at most maxWait (the queue holds at most maxWaiters) instead
// of being rejected at once; it is refused with 503 when the wait would be
// unbounded. Bodies up to smallBody are never charged and never wait, so
// small requests are not starved by large ones.
//
// Phase 13.7 size-aware admission: a strict FIFO made a 1 MiB request wait
// behind an 8 MiB head even when it fitted in the free budget (head-of-line
// blocking measured in Phase 13.5). A waiter (or a new arrival) that fits
// may now overtake a head that does not, at most maxBypass times per head
// and only while the head has waited less than maxWait/2; after that the
// queue is strict FIFO again so the head accumulates the memory it needs.
// maxTenantWaiters (0 = unlimited) bounds the queue slots one tenant holds.
type memAdmission struct {
	limit            int64
	factor           int64
	maxWait          time.Duration
	maxWaiters       int
	maxBypass        int
	maxTenantWaiters int

	mu       sync.Mutex
	used     int64
	waiters  []*memWaiter
	byTenant map[string]int

	// counters (read under mu)
	admitted, waited, rejected, bypasses int64
	waitNanos                            int64
}

type memWaiter struct {
	need     int64
	tenant   string
	since    time.Time
	bypassed int
	ready    chan struct{}
	done     bool // granted or abandoned
}

var errMemoryBudget = errors.New("in-flight request memory budget exhausted")

// errTenantMemoryQueue: this tenant already holds its share of the admission
// queue; other tenants may still be admitted.
var errTenantMemoryQueue = errors.New("tenant admission queue share exhausted")

func newMemAdmission(limit, factor int64, maxWait time.Duration, maxWaiters int, maxBypass ...int) *memAdmission {
	if limit <= 0 {
		return nil
	}
	if factor <= 0 {
		factor = 4
	}
	if maxWait <= 0 {
		maxWait = 2 * time.Second
	}
	if maxWaiters <= 0 {
		maxWaiters = 128
	}
	m := &memAdmission{limit: limit, factor: factor, maxWait: maxWait, maxWaiters: maxWaiters, maxBypass: 32, byTenant: map[string]int{}}
	if len(maxBypass) > 0 {
		m.maxBypass = maxBypass[0] // negative disables bypass (strict FIFO)
	}
	if len(maxBypass) > 1 {
		m.maxTenantWaiters = maxBypass[1]
	}
	return m
}

// headBypassableLocked reports whether a fitting request may go ahead of a
// head waiter that does not fit.
func (m *memAdmission) headBypassableLocked() bool {
	if len(m.waiters) == 0 || m.maxBypass <= 0 {
		return false
	}
	h := m.waiters[0]
	return h.bypassed < m.maxBypass && time.Since(h.since) < m.maxWait/2
}

// cost is the memory charged for a body of n bytes (0 for small bodies).
func (m *memAdmission) cost(n int64) int64 {
	if m == nil || n <= smallBody {
		return 0
	}
	c := n * m.factor
	if c > m.limit {
		c = m.limit // a single huge request may still run alone
	}
	return c
}

// acquire reserves need bytes, waiting FIFO for up to maxWait. It returns
// the time spent waiting.
func (m *memAdmission) acquire(ctx context.Context, need int64, tenant ...string) (time.Duration, error) {
	if m == nil || need <= 0 {
		return 0, nil
	}
	t := ""
	if len(tenant) > 0 {
		t = tenant[0]
	}
	m.mu.Lock()
	if m.used+need <= m.limit && (len(m.waiters) == 0 || m.headBypassableLocked()) {
		if len(m.waiters) > 0 {
			m.waiters[0].bypassed++
			m.bypasses++
		}
		m.used += need
		m.admitted++
		m.mu.Unlock()
		return 0, nil
	}
	if m.maxWait == 0 || len(m.waiters) >= m.maxWaiters {
		m.rejected++
		m.mu.Unlock()
		return 0, errMemoryBudget
	}
	if m.maxTenantWaiters > 0 && m.byTenant[t] >= m.maxTenantWaiters {
		m.rejected++
		m.mu.Unlock()
		return 0, errTenantMemoryQueue
	}
	w := &memWaiter{need: need, tenant: t, since: time.Now(), ready: make(chan struct{})}
	m.waiters = append(m.waiters, w)
	m.byTenant[t]++
	m.mu.Unlock()
	start := w.since
	timer := time.NewTimer(m.maxWait)
	defer timer.Stop()
	select {
	case <-w.ready:
		waited := time.Since(start)
		m.mu.Lock()
		m.waited++
		m.waitNanos += int64(waited)
		m.mu.Unlock()
		return waited, nil
	case <-timer.C:
	case <-ctx.Done():
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if w.done { // granted concurrently with the timeout: keep it
		m.waited++
		m.waitNanos += int64(time.Since(start))
		return time.Since(start), nil
	}
	w.done = true
	m.removeWaiter(w)
	m.rejected++
	m.grantLocked() // the head may have changed
	if ctx.Err() != nil {
		return time.Since(start), ctx.Err()
	}
	return time.Since(start), errMemoryBudget
}

// tryAcquire reserves without waiting (incremental charges for bodies of
// unknown length).
func (m *memAdmission) tryAcquire(need int64) bool {
	if m == nil || need <= 0 {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.waiters) == 0 && m.used+need <= m.limit {
		m.used += need
		return true
	}
	return false
}

func (m *memAdmission) release(n int64) {
	if m == nil || n <= 0 {
		return
	}
	m.mu.Lock()
	m.used -= n
	m.grantLocked()
	m.mu.Unlock()
}

// grantLocked admits waiters in arrival order while they fit; then, while
// the head may still be bypassed, admits later waiters that fit.
func (m *memAdmission) grantLocked() {
	for len(m.waiters) > 0 {
		w := m.waiters[0]
		if m.used+w.need > m.limit {
			break
		}
		m.admitLocked(w)
		m.waiters = m.waiters[1:]
	}
	for i := 1; i < len(m.waiters) && m.headBypassableLocked(); {
		w := m.waiters[i]
		if m.used+w.need > m.limit {
			i++
			continue
		}
		m.admitLocked(w)
		m.waiters = append(m.waiters[:i], m.waiters[i+1:]...)
		m.waiters[0].bypassed++
		m.bypasses++
	}
}

func (m *memAdmission) admitLocked(w *memWaiter) {
	m.used += w.need
	m.admitted++
	w.done = true
	m.dropTenantLocked(w)
	close(w.ready)
}

func (m *memAdmission) dropTenantLocked(w *memWaiter) {
	if n := m.byTenant[w.tenant]; n > 1 {
		m.byTenant[w.tenant] = n - 1
	} else {
		delete(m.byTenant, w.tenant)
	}
}

func (m *memAdmission) removeWaiter(w *memWaiter) {
	for i, x := range m.waiters {
		if x == w {
			m.waiters = append(m.waiters[:i], m.waiters[i+1:]...)
			m.dropTenantLocked(w)
			return
		}
	}
}

// stats returns used bytes, queued waiters and cumulative counters.
func (m *memAdmission) stats() (used int64, queued int, admitted, waited, rejected int64, waitNanos int64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.used, len(m.waiters), m.admitted, m.waited, m.rejected, m.waitNanos
}

// memBudgetAdapter lets readBody charge incremental growth (unknown body
// length) against the memory admission without waiting.
type memBudgetAdapter struct{ m *memAdmission }

func (a memBudgetAdapter) reserve(n int64) bool { return a.m.tryAcquire(n * a.m.factor) }
func (a memBudgetAdapter) release(n int64)      { a.m.release(n * a.m.factor) }

// memBypassDefault maps the config value (0 = default) to the bypass bound.
func memBypassDefault(v int) int {
	if v == 0 {
		return 32
	}
	return v
}
