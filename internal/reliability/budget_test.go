package reliability

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestBudgetTrackerDisabledByConstruction(t *testing.T) {
	var b *BudgetTracker
	if err := b.Admit("s"); err != nil {
		t.Fatal(err)
	}
	b.Record("s", 10, 3)
	if b.Tracked() != 0 {
		t.Fatal("nil tracker must not allocate")
	}
}

func TestBudgetTrackerTurnLimit(t *testing.T) {
	b := NewBudgetTracker(BudgetPolicy{MaxTurns: 2})
	b.Record("s", 0, 0)
	b.Record("s", 0, 0)
	if err := b.Admit("s"); !errors.Is(err, ErrTurnsExhausted) {
		t.Fatalf("err=%v", err)
	}
	if err := b.Admit("other"); err != nil {
		t.Fatalf("other session: %v", err)
	}
}

func TestBudgetTrackerTokensAndRepeats(t *testing.T) {
	b := NewBudgetTracker(BudgetPolicy{MaxTotalTokens: 100, MaxRepeatedCalls: 3})
	b.Record("s", 60, 1)
	if err := b.Admit("s"); err != nil {
		t.Fatal(err)
	}
	b.Record("s", 50, 0)
	if err := b.Admit("s"); !errors.Is(err, ErrTokensExhausted) {
		t.Fatalf("err=%v", err)
	}
	b2 := NewBudgetTracker(BudgetPolicy{MaxRepeatedCalls: 3})
	b2.Record("s", 0, 3)
	if err := b2.Admit("s"); !errors.Is(err, ErrRepeatsExhausted) {
		t.Fatalf("err=%v", err)
	}
}

func TestBudgetTrackerDuration(t *testing.T) {
	now := time.Unix(1000, 0)
	b := NewBudgetTracker(BudgetPolicy{MaxDuration: time.Minute})
	b.now = func() time.Time { return now }
	b.Record("s", 0, 0)
	now = now.Add(61 * time.Second)
	if err := b.Admit("s"); !errors.Is(err, ErrDurationExhausted) {
		t.Fatalf("err=%v", err)
	}
}

func TestBudgetTrackerBoundedAndExpires(t *testing.T) {
	now := time.Unix(1000, 0)
	b := NewBudgetTracker(BudgetPolicy{MaxTracked: 2, IdleTTL: time.Minute})
	b.now = func() time.Time { return now }
	b.Record("a", 0, 0)
	b.Record("b", 0, 0)
	b.Record("c", 0, 0)
	if got := b.Tracked(); got != 2 {
		t.Fatalf("tracked=%d", got)
	}
	if _, _, _, ok := b.Usage("a"); ok {
		t.Fatal("oldest entry should be evicted")
	}
	now = now.Add(2 * time.Minute)
	if err := b.Admit("b"); err != nil {
		t.Fatal(err)
	}
	b.Record("d", 0, 0)
	if b.Tracked() != 1 {
		t.Fatalf("expired entries not evicted: %d", b.Tracked())
	}
}

func TestClassifyCode(t *testing.T) {
	cases := map[string]FailureClass{
		"overloaded":          ClassGateway,
		"client_canceled":     ClassClient,
		"backend_unreachable": ClassBackend,
		"backend_bad_chunk":   ClassProtocol,
		"schema_invalid":      ClassModelOutput,
		"":                    ClassUnknown,
		"upstream_weird":      ClassBackend,
	}
	for code, want := range cases {
		if got := ClassifyCode(code); got != want {
			t.Errorf("%q: got %s want %s", code, got, want)
		}
	}
}

func TestBudgetTrackerOneMillionDistinctSessionsBounded(t *testing.T) {
	const max = 1024
	b := NewBudgetTracker(BudgetPolicy{MaxTracked: max, IdleTTL: time.Hour})
	for i := 0; i < 1000000; i++ {
		b.Record(fmt.Sprintf("session-%d", i), 1, 0)
		if i%100000 == 0 && b.Tracked() > max {
			t.Fatalf("after %d inserts tracked=%d cap=%d", i, b.Tracked(), max)
		}
	}
	if got := b.Tracked(); got > max {
		t.Fatalf("tracked=%d cap=%d", got, max)
	}
}
