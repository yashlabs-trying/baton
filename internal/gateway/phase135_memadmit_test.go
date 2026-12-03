package gateway

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

func TestMemAdmissionFIFOWaitAndBounds(t *testing.T) {
	m := newMemAdmission(100<<20, 4, 300*time.Millisecond, 2, -1) // strict FIFO (max_bypass: -1)
	if m.cost(smallBody) != 0 || m.cost(1<<20) != 4<<20 || m.cost(1<<30) != 100<<20 {
		t.Fatal("cost model")
	}
	ctx := context.Background()
	if _, err := m.acquire(ctx, 80<<20); err != nil {
		t.Fatal(err)
	}
	order := make(chan int, 2)
	var wg sync.WaitGroup
	// 60 MiB queues first, then 50 MiB: after the 80 MiB release only the
	// head fits, so grant order is observable.
	for i, need := range []int64{60 << 20, 50 << 20} {
		wg.Add(1)
		go func(i int, need int64) {
			defer wg.Done()
			if _, err := m.acquire(ctx, need); err != nil {
				t.Errorf("waiter %d: %v", i, err)
				return
			}
			order <- i
		}(i, need)
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := m.acquire(ctx, 1<<20); !errors.Is(err, errMemoryBudget) {
		t.Fatalf("third waiter beyond max_waiters must be refused: %v", err)
	}
	m.release(80 << 20)
	if first := <-order; first != 0 {
		t.Fatalf("not FIFO: waiter %d admitted first", first)
	}
	m.release(60 << 20)
	wg.Wait()
	if second := <-order; second != 1 {
		t.Fatalf("second grant: %d", second)
	}
	m.release(50 << 20)
	if used, q, _, _, _, _ := m.stats(); used != 0 || q != 0 {
		t.Fatalf("leak: used=%d queued=%d", used, q)
	}
	// Timeout and cancellation leave no reservation behind.
	m.acquire(ctx, 100<<20)
	if _, err := m.acquire(ctx, 1<<20); !errors.Is(err, errMemoryBudget) {
		t.Fatalf("timeout: %v", err)
	}
	cctx, cancel := context.WithCancel(ctx)
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	if _, err := m.acquire(cctx, 1<<20); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	m.release(100 << 20)
	if used, q, _, _, _, _ := m.stats(); used != 0 || q != 0 {
		t.Fatalf("leak after timeout/cancel: used=%d queued=%d", used, q)
	}
}

func TestMemAdmissionConcurrentNeverExceedsLimit(t *testing.T) {
	m := newMemAdmission(64<<20, 4, time.Second, 1000)
	var inUse, peak atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			need := int64((i%7)+1) << 20 * 4
			if _, err := m.acquire(context.Background(), need); err != nil {
				return
			}
			v := inUse.Add(need)
			for {
				p := peak.Load()
				if v <= p || peak.CompareAndSwap(p, v) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			inUse.Add(-need)
			m.release(need)
		}(i)
	}
	wg.Wait()
	if peak.Load() > 64<<20 {
		t.Fatalf("limit exceeded: %d", peak.Load())
	}
	if used, q, adm, _, _, _ := m.stats(); used != 0 || q != 0 || adm == 0 {
		t.Fatalf("used=%d queued=%d admitted=%d", used, q, adm)
	}
}

func TestHandlerMemoryAdmissionQueuesInsteadOfRejecting(t *testing.T) {
	gw, h := p13GatewayG(t, false, func(c *controlplane.Config) {
		c.Server.MaxBodyBytes = 4 << 20
		c.Server.MemoryAdmission = controlplane.MemoryAdmissionConfig{BudgetBytes: 8 << 20, CostFactor: 4, MaxWait: 5 * time.Second, MaxWaiters: 64}
	})
	big := agentPayload(1<<20, false) // charged 4 MiB: two fit at once
	small := agentPayload(1<<10, false)
	var wg sync.WaitGroup
	var ok, waited, smallWaited atomic.Int64
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(big)))
			if rec.Code == 200 {
				ok.Add(1)
			}
			if rec.Header().Get("X-Baton-Admission-Wait-Ms") != "" {
				waited.Add(1)
			}
		}()
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(small)))
			if rec.Code != 200 {
				t.Errorf("small request failed: %d", rec.Code)
			}
			if rec.Header().Get("X-Baton-Admission-Wait-Ms") != "" {
				smallWaited.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 8 {
		t.Fatalf("large requests should wait, not fail: %d/8 ok", ok.Load())
	}
	if smallWaited.Load() != 0 {
		t.Fatal("small requests must never wait for memory")
	}
	if used, q, _, _, rej, _ := gw.memAdmit.stats(); used != 0 || q != 0 || rej != 0 {
		t.Fatalf("used=%d queued=%d rejected=%d", used, q, rej)
	}
	t.Logf("large requests that waited: %d/8", waited.Load())
}
