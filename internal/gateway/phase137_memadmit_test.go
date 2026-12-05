package gateway

import (
	"context"
	"errors"
	"testing"
	"time"
)

// waitQueued blocks until n waiters are queued.
func waitQueued(t *testing.T, m *memAdmission, n int) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if _, q, _, _, _, _ := m.stats(); q == n {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("queue never reached %d", n)
}

// A request that fits goes ahead of a head that does not (the Phase 13.5
// head-of-line case), and the head is still admitted first among requests
// that do not fit.
func TestP137FittingRequestBypassesLargeHead(t *testing.T) {
	m := newMemAdmission(100, 1, time.Second, 8, 4)
	ctx := context.Background()
	m.acquire(ctx, 70)
	headDone := make(chan error, 1)
	go func() { _, err := m.acquire(ctx, 60); headDone <- err }()
	waitQueued(t, m, 1)
	if w, err := m.acquire(ctx, 20); err != nil || w != 0 {
		t.Fatalf("fitting request must not wait behind the head: waited=%v err=%v", w, err)
	}
	m.release(70)
	m.release(20)
	if err := <-headDone; err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, _, _ = m.stats(); m.bypasses != 1 {
		t.Fatalf("bypasses=%d", m.bypasses)
	}
}

// Bypass is bounded: after max_bypass overtakes the head is strict FIFO.
func TestP137BypassBoundedThenFIFO(t *testing.T) {
	m := newMemAdmission(100, 1, 2*time.Second, 8, 2)
	ctx := context.Background()
	m.acquire(ctx, 70)
	go m.acquire(ctx, 60)
	waitQueued(t, m, 1)
	for i := 0; i < 2; i++ {
		if w, err := m.acquire(ctx, 5); err != nil || w != 0 {
			t.Fatalf("bypass %d refused: %v %v", i, w, err)
		}
	}
	got := make(chan time.Duration, 1)
	go func() { w, _ := m.acquire(ctx, 5); got <- w }()
	waitQueued(t, m, 2)
	select {
	case <-got:
		t.Fatal("third fitting request overtook a head already bypassed max_bypass times")
	case <-time.After(30 * time.Millisecond):
	}
	m.release(80) // 70 + two bypassers: head (60) then the 5 are admitted in order
	if w := <-got; w <= 0 {
		t.Fatalf("queued request should have waited, waited=%v", w)
	}
}

// Aging: once the head has waited max_wait/2 nothing overtakes it.
func TestP137BypassStopsWhenHeadAges(t *testing.T) {
	m := newMemAdmission(100, 1, 100*time.Millisecond, 8, 100)
	ctx := context.Background()
	m.acquire(ctx, 70)
	go m.acquire(ctx, 60)
	waitQueued(t, m, 1)
	time.Sleep(60 * time.Millisecond)
	start := time.Now()
	_, err := m.acquire(ctx, 5)
	if err == nil && time.Since(start) < 5*time.Millisecond {
		t.Fatal("aged head was bypassed")
	}
}

func TestP137TenantWaiterCap(t *testing.T) {
	m := newMemAdmission(100, 1, time.Second, 8, -1, 1)
	ctx := context.Background()
	m.acquire(ctx, 100, "a")
	go m.acquire(ctx, 10, "a")
	waitQueued(t, m, 1)
	if _, err := m.acquire(ctx, 10, "a"); !errors.Is(err, errTenantMemoryQueue) {
		t.Fatalf("tenant a exceeded its waiter cap: %v", err)
	}
	go m.acquire(ctx, 10, "b")
	waitQueued(t, m, 2)
	m.release(100)
}
