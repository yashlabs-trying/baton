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
type memAdmission struct {
	limit      int64
	factor     int64
	maxWait    time.Duration
	maxWaiters int

	mu      sync.Mutex
	used    int64
	waiters []*memWaiter

	// counters (read under mu)
	admitted, waited, rejected int64
	waitNanos                  int64
}

type memWaiter struct {
	need  int64
	ready chan struct{}
	done  bool // granted or abandoned
}

var errMemoryBudget = errors.New("in-flight request memory budget exhausted")

func newMemAdmission(limit, factor int64, maxWait time.Duration, maxWaiters int) *memAdmission {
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
	return &memAdmission{limit: limit, factor: factor, maxWait: maxWait, maxWaiters: maxWaiters}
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
func (m *memAdmission) acquire(ctx context.Context, need int64) (time.Duration, error) {
	if m == nil || need <= 0 {
		return 0, nil
	}
	m.mu.Lock()
	if len(m.waiters) == 0 && m.used+need <= m.limit {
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
	w := &memWaiter{need: need, ready: make(chan struct{})}
	m.waiters = append(m.waiters, w)
	m.mu.Unlock()
	start := time.Now()
	t := time.NewTimer(m.maxWait)
	defer t.Stop()
	select {
	case <-w.ready:
		waited := time.Since(start)
		m.mu.Lock()
		m.waited++
		m.waitNanos += int64(waited)
		m.mu.Unlock()
		return waited, nil
	case <-t.C:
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

// grantLocked admits waiters strictly in arrival order while they fit, so
// a large waiter at the head is not overtaken indefinitely.
func (m *memAdmission) grantLocked() {
	for len(m.waiters) > 0 {
		w := m.waiters[0]
		if m.used+w.need > m.limit {
			return
		}
		m.used += w.need
		m.admitted++
		w.done = true
		m.waiters = m.waiters[1:]
		close(w.ready)
	}
}

func (m *memAdmission) removeWaiter(w *memWaiter) {
	for i, x := range m.waiters {
		if x == w {
			m.waiters = append(m.waiters[:i], m.waiters[i+1:]...)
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
