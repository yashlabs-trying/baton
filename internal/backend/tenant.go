package backend

import "context"

type tenantKey struct{}

// WithTenant annotates a request context with the authenticated tenant. The
// value is used only to select tenant-scoped credentials; it is never logged by
// the transport.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

func TenantFromContext(ctx context.Context) string {
	v, _ := ctx.Value(tenantKey{}).(string)
	return v
}
