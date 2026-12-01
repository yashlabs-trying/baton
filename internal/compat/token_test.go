package compat

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCachedTokenSourceRefreshesAhead(t *testing.T) {
	now := time.Unix(1000, 0)
	var calls int32
	src := NewCachedTokenSource(func(context.Context) (Token, error) {
		atomic.AddInt32(&calls, 1)
		return Token{Value: "t1", Expiry: now.Add(time.Minute)}, nil
	}, 30*time.Second).WithClock(func() time.Time { return now })

	if got, err := src.Token(context.Background()); err != nil || got != "t1" {
		t.Fatalf("first token = %q, %v", got, err)
	}
	now = now.Add(20 * time.Second)
	if got, _ := src.Token(context.Background()); got != "t1" || calls != 1 {
		t.Fatalf("cached token = %q calls=%d", got, calls)
	}
	now = now.Add(20 * time.Second) // inside refresh-ahead window
	if got, _ := src.Token(context.Background()); got != "t1" || calls != 2 {
		t.Fatalf("refresh-ahead token = %q calls=%d", got, calls)
	}
}

func TestCachedTokenSourceCoalescesConcurrentRefresh(t *testing.T) {
	var calls int32
	start := make(chan struct{})
	src := NewCachedTokenSource(func(context.Context) (Token, error) {
		atomic.AddInt32(&calls, 1)
		<-start
		return Token{Value: "t", Expiry: time.Now().Add(time.Hour)}, nil
	}, time.Minute)

	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := src.Token(context.Background())
			if err != nil || v != "t" {
				errs <- errors.New("bad token")
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("refresh calls = %d, want 1", calls)
	}
}

func TestCachedTokenSourcePropagatesRefreshFailure(t *testing.T) {
	want := errors.New("refresh denied")
	src := NewCachedTokenSource(func(context.Context) (Token, error) { return Token{}, want }, time.Minute)
	if _, err := src.Token(context.Background()); !errors.Is(err, want) {
		t.Fatalf("err = %v", err)
	}
}

func TestStaticTokenSourceRejectsEmpty(t *testing.T) {
	var s StaticTokenSource
	if _, err := s.Token(context.Background()); err == nil {
		t.Fatal("empty static token accepted")
	}
}
