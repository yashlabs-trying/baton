package backend

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// Registry selects a backend for a client-visible model name. It is immutable
// after construction; concurrent readers need no lock.
type Registry struct {
	def     Backend
	byModel map[string]Backend
	names   []string
	all     []Backend
}

// NewRegistry builds the routing table. Env is the fallback backend used when a
// model has no explicit route; this preserves the Phase 6 single-backend setup.
func NewRegistry(def Backend, routes map[string]Backend) (*Registry, error) {
	r := &Registry{def: def, byModel: make(map[string]Backend, len(routes))}
	seen := map[Backend]bool{}
	if def != nil {
		r.all = append(r.all, def)
		seen[def] = true
	}
	for model, b := range routes {
		if b == nil {
			return nil, fmt.Errorf("route %q has a nil backend", model)
		}
		if _, dup := r.byModel[model]; dup {
			return nil, fmt.Errorf("duplicate route %q", model)
		}
		r.byModel[model] = b
		r.names = append(r.names, model)
		if !seen[b] {
			seen[b] = true
			r.all = append(r.all, b)
		}
	}
	sort.Strings(r.names)
	return r, nil
}

func (r *Registry) Default() Backend {
	if r == nil {
		return nil
	}
	return r.def
}

// ForModel returns the exact route or the default backend. It never rewrites
// the client model; callers pass the upstream model separately.
func (r *Registry) ForModel(model string) (Backend, error) {
	if r == nil {
		return nil, fmt.Errorf("no backend registry")
	}
	if b, ok := r.byModel[model]; ok {
		return b, nil
	}
	if r.def != nil {
		return r.def, nil
	}
	return nil, fmt.Errorf("no backend configured for model %q", model)
}

func (r *Registry) HasRoute(model string) bool {
	if r == nil {
		return false
	}
	_, ok := r.byModel[model]
	return ok
}

func (r *Registry) Routes() []string {
	if r == nil {
		return nil
	}
	out := make([]string, len(r.names))
	copy(out, r.names)
	return out
}

func (r *Registry) All() []Backend {
	if r == nil {
		return nil
	}
	out := make([]Backend, len(r.all))
	copy(out, r.all)
	return out
}

// Health checks every distinct backend concurrently and returns the first error
// per backend name.
func (r *Registry) Health(ctx context.Context) map[string]error {
	out := map[string]error{}
	if r == nil {
		return out
	}
	var mu sync.Mutex
	done := make(chan struct{})
	backends := r.All()
	for _, b := range backends {
		go func(b Backend) {
			err := b.Health(ctx)
			mu.Lock()
			out[b.Name()] = err
			mu.Unlock()
			done <- struct{}{}
		}(b)
	}
	for range backends {
		<-done
	}
	return out
}
