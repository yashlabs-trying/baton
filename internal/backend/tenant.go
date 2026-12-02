package backend

import (
	"context"
	"sync/atomic"
)

// AttemptCounter counts physical upstream dispatches (HTTP requests actually
// sent) for one client request, across transport retries, gateway attempts
// and replicas.
type AttemptCounter struct{ n atomic.Int32 }

// Load returns the number of physical dispatches so far.
func (a *AttemptCounter) Load() int {
	if a == nil {
		return 0
	}
	return int(a.n.Load())
}

type tenantKey struct{}

type requestScope struct {
	tenant   string
	attempts *AttemptCounter
}

// WithTenant annotates a request context with the authenticated tenant. The
// value is used only to select tenant-scoped credentials; it is never logged by
// the transport.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, requestScope{tenant: tenant})
}

// WithRequest annotates ctx with the tenant and a physical-attempt counter in
// one context value (one allocation on the request path).
func WithRequest(ctx context.Context, tenant string, attempts *AttemptCounter) context.Context {
	return context.WithValue(ctx, tenantKey{}, requestScope{tenant: tenant, attempts: attempts})
}

func TenantFromContext(ctx context.Context) string {
	v, _ := ctx.Value(tenantKey{}).(requestScope)
	return v.tenant
}

func attemptsFrom(ctx context.Context) *AttemptCounter {
	v, _ := ctx.Value(tenantKey{}).(requestScope)
	return v.attempts
}
