package compat

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Token is a short-lived credential. Expiry zero means it does not expire.
type Token struct {
	Value  string
	Expiry time.Time
}

// TokenSource resolves a bearer credential for providers that use OAuth, IAM
// exchange or device flow. Baton owns the flow; the compat engine only consumes
// the resulting token. Implementations must be safe for concurrent use.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// TokenFunc adapts a refresh function to TokenSource without caching.
type TokenFunc func(ctx context.Context) (Token, error)

func (f TokenFunc) Token(ctx context.Context) (string, error) {
	t, err := f(ctx)
	if err != nil {
		return "", err
	}
	if t.Value == "" {
		return "", errors.New("token source returned an empty token")
	}
	return t.Value, nil
}

// StaticTokenSource returns a fixed token. It is intended for tests and for
// externally managed tokens injected by the deployment.
type StaticTokenSource string

func (s StaticTokenSource) Token(context.Context) (string, error) {
	if s == "" {
		return "", errors.New("empty static token")
	}
	return string(s), nil
}

// CachedTokenSource refreshes ahead of expiry and coalesces concurrent callers
// into exactly one refresh. No background goroutine is started; state is
// bounded to one token.
type CachedTokenSource struct {
	refresh       func(context.Context) (Token, error)
	refreshBefore time.Duration
	now           func() time.Time

	mu     sync.Mutex
	token  string
	expiry time.Time
}

func NewCachedTokenSource(refresh func(context.Context) (Token, error), refreshBefore time.Duration) *CachedTokenSource {
	if refreshBefore <= 0 {
		refreshBefore = 30 * time.Second
	}
	return &CachedTokenSource{refresh: refresh, refreshBefore: refreshBefore, now: time.Now}
}

// WithClock injects a deterministic clock for tests. It must be called before
// the source is shared.
func (c *CachedTokenSource) WithClock(now func() time.Time) *CachedTokenSource {
	c.now = now
	return c
}

func (c *CachedTokenSource) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && (c.expiry.IsZero() || c.now().Add(c.refreshBefore).Before(c.expiry)) {
		return c.token, nil
	}
	t, err := c.refresh(ctx)
	if err != nil {
		return "", err
	}
	if t.Value == "" {
		return "", errors.New("token refresh returned an empty token")
	}
	c.token = t.Value
	c.expiry = t.Expiry
	return c.token, nil
}
