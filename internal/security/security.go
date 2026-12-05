// Package security implements authentication, tenant isolation primitives,
// bounded concurrency, rate limiting, tool allowlists, and secret redaction.
package security

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Identity struct {
	Tenant       string
	TokenID      string
	AllowedTools map[string]bool // nil means "no extra restriction"
}

var (
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrForbidden       = errors.New("forbidden")
	ErrRateLimited     = errors.New("rate limited")
	ErrBusy            = errors.New("too many concurrent requests")
	// ErrTenantBusy means the global capacity had room but this tenant is at
	// its own concurrency limit.
	ErrTenantBusy = errors.New("too many concurrent requests for tenant")
)

type StaticToken struct {
	Token  string
	ID     string
	Tenant string
	Tools  []string
}

type Authenticator struct {
	required bool
	tokens   []StaticToken
}

func NewAuthenticator(required bool, tokens []StaticToken) (*Authenticator, error) {
	for i, t := range tokens {
		if t.Token == "" {
			return nil, fmt.Errorf("auth token[%d] is empty", i)
		}
		if t.Tenant == "" {
			tokens[i].Tenant = "default"
		}
	}
	return &Authenticator{required: required, tokens: tokens}, nil
}

// Authenticate performs constant-time comparison against every configured
// token. It deliberately does not use a map lookup on the secret.
func (a *Authenticator) Authenticate(r HeaderGetter) (Identity, error) {
	h := r.Get("Authorization")
	token := ""
	if strings.HasPrefix(h, "Bearer ") {
		token = strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if token == "" {
		if !a.required {
			return Identity{Tenant: "anonymous"}, nil
		}
		return Identity{}, ErrUnauthenticated
	}
	if len(a.tokens) == 0 {
		return Identity{}, ErrUnauthenticated
	}
	match := -1
	for i := range a.tokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(a.tokens[i].Token)) == 1 {
			match = i
		}
	}
	if match < 0 {
		return Identity{}, ErrUnauthenticated
	}
	t := a.tokens[match]
	id := Identity{Tenant: t.Tenant, TokenID: t.ID}
	if id.TokenID == "" {
		id.TokenID = "token-" + fmt.Sprint(match)
	}
	if len(t.Tools) > 0 {
		id.AllowedTools = map[string]bool{}
		for _, name := range t.Tools {
			id.AllowedTools[name] = true
		}
	}
	return id, nil
}

type HeaderGetter interface {
	Get(string) string
}

// CheckToolAllowlist returns an error naming every disallowed tool. It never
// filters tools silently, because removing a declared tool changes model
// intent and can produce false "no tool call" behavior.
func CheckToolAllowlist(identity Identity, global []string, declared []string) error {
	if len(declared) == 0 {
		return nil
	}
	var disallowed []string
	for _, name := range declared {
		if identity.AllowedTools != nil && !identity.AllowedTools[name] {
			disallowed = append(disallowed, name)
			continue
		}
		if len(global) > 0 && !contains(global, name) {
			disallowed = append(disallowed, name)
		}
	}
	if len(disallowed) > 0 {
		return fmt.Errorf("%w: tools not permitted for tenant: %s", ErrForbidden, strings.Join(disallowed, ", "))
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// Limiter is a per-tenant token bucket.
type Limiter struct {
	mu      sync.Mutex
	rps     float64
	burst   float64
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewLimiter(rps, burst float64) *Limiter {
	if burst <= 0 {
		burst = rps
	}
	return &Limiter{rps: rps, burst: burst, buckets: map[string]*bucket{}}
}

func (l *Limiter) Allow(tenant string) bool {
	if l == nil || l.rps <= 0 {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[tenant]
	if b == nil {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[tenant] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * l.rps
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Gate bounds global and per-tenant concurrency.
type Gate struct {
	global    chan struct{}
	perTenant int
	mu        sync.Mutex
	tenants   map[string]chan struct{}
}

func NewGate(global, perTenant int) *Gate {
	if global <= 0 {
		global = 64
	}
	if perTenant <= 0 || perTenant > global {
		perTenant = global
	}
	return &Gate{global: make(chan struct{}, global), perTenant: perTenant, tenants: map[string]chan struct{}{}}
}

func (g *Gate) Acquire(ctx context.Context, tenant string) (func(), error) {
	if g == nil {
		return func() {}, nil
	}
	select {
	case g.global <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, ErrBusy
	}
	g.mu.Lock()
	ch := g.tenants[tenant]
	if ch == nil {
		ch = make(chan struct{}, g.perTenant)
		g.tenants[tenant] = ch
	}
	g.mu.Unlock()
	select {
	case ch <- struct{}{}:
	case <-ctx.Done():
		<-g.global
		return nil, ctx.Err()
	default:
		<-g.global
		return nil, ErrTenantBusy
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			<-ch
			<-g.global
		})
	}, nil
}

// ValidateBackendURL enforces http/https and an explicit host allowlist.
func ValidateBackendURL(raw string, allowedHosts []string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("backend URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("backend URL scheme %q is not allowed", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("backend URL has no host")
	}
	host := u.Hostname()
	if len(allowedHosts) == 0 {
		return nil
	}
	for _, h := range allowedHosts {
		if strings.EqualFold(h, host) {
			return nil
		}
	}
	return fmt.Errorf("backend host %q is not in allowed_backend_hosts", host)
}

var (
	reBearer = regexp.MustCompile(`(?i)(authorization:\s*bearer\s+)[A-Za-z0-9._~+/=-]+`)
	reKey    = regexp.MustCompile(`(?i)((?:api[_-]?key|token|secret|password)"?\s*[:=]\s*")([^"]{4,})"`)
)

// Redact removes common secret shapes from log/error text.
func Redact(s string) string {
	s = reBearer.ReplaceAllString(s, "${1}[REDACTED]")
	s = reKey.ReplaceAllString(s, "${1}[REDACTED]\"")
	return s
}

var (
	reURL    = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
	reDial   = regexp.MustCompile(`(?i)\bdial (?:tcp|udp) [^\s",;]+`)
	reIPPort = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}(?::\d+)?\b`)
	reLookup = regexp.MustCompile(`(?i)\blookup [^\s",;]+`)
	reX509   = regexp.MustCompile(`(?i)(certificate is valid for )[^:;]+`)
)

// RedactUpstream removes upstream addresses and topology from client-visible
// errors. The backend identity may appear in internal traces, never in a
// response body or header. Status classes and Retry-After are handled
// separately and are not removed here.
func RedactUpstream(s string) string {
	s = reURL.ReplaceAllString(s, "[upstream]")
	s = reDial.ReplaceAllString(s, "dial [upstream]")
	s = reIPPort.ReplaceAllString(s, "[upstream]")
	s = reLookup.ReplaceAllString(s, "lookup [upstream]")
	s = reX509.ReplaceAllString(s, "${1}[upstream]")
	return s
}
