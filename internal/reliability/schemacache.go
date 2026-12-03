package reliability

import (
	"container/list"
	"crypto/sha256"
	"sync"
	"sync/atomic"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

// SchemaCache memoizes compiled tool schemas. Agents resend the same tool
// catalog on every turn, and compiling it costs 0.2-0.8 ms per request for
// 24-64 realistic tools (BenchmarkP13BuildToolSet).
//
// Entries are keyed by (tenant, SHA-256 of the exact schema bytes): a cache
// shared across tenants would let one tenant learn, from hit latency, whether
// another tenant uses a given schema. Compiled schemas are immutable after
// Compile and safe for concurrent use. The cache is bounded by entry count
// and by the total schema bytes it holds (compiled size is roughly
// proportional); least recently used entries are evicted first. Compile
// errors are never cached.
type SchemaCache struct {
	mu         sync.Mutex
	maxEntries int
	maxBytes   int64
	bytes      int64
	ll         *list.List
	m          map[schemaKey]*list.Element
	hits       atomic.Int64
	misses     atomic.Int64
	evictions  atomic.Int64
}

type schemaKey struct {
	tenant string
	opt    schema.Options
	sum    [sha256.Size]byte
}

type schemaEntry struct {
	key   schemaKey
	sc    *schema.Schema
	bytes int64
}

// NewSchemaCache returns a bounded cache, or nil (caching disabled) when
// either bound is not positive.
func NewSchemaCache(maxEntries int, maxBytes int64) *SchemaCache {
	if maxEntries <= 0 || maxBytes <= 0 {
		return nil
	}
	return &SchemaCache{maxEntries: maxEntries, maxBytes: maxBytes, ll: list.New(), m: map[schemaKey]*list.Element{}}
}

// Stats reports cumulative hits, misses and evictions, and current entries
// and bytes.
func (c *SchemaCache) Stats() (hits, misses, evictions int64, entries int, bytes int64) {
	if c == nil {
		return
	}
	c.mu.Lock()
	entries, bytes = c.ll.Len(), c.bytes
	c.mu.Unlock()
	return c.hits.Load(), c.misses.Load(), c.evictions.Load(), entries, bytes
}

func (c *SchemaCache) compile(tenant string, raw []byte) (*schema.Schema, error) {
	return c.compileWith(tenant, raw, schema.Options{})
}

func (c *SchemaCache) compileWith(tenant string, raw []byte, opt schema.Options) (*schema.Schema, error) {
	if c == nil || int64(len(raw)) > c.maxBytes {
		return schema.CompileWith(raw, opt)
	}
	k := schemaKey{tenant: tenant, opt: opt, sum: sha256.Sum256(raw)}
	c.mu.Lock()
	if el, ok := c.m[k]; ok {
		c.ll.MoveToFront(el)
		sc := el.Value.(*schemaEntry).sc
		c.mu.Unlock()
		c.hits.Add(1)
		return sc, nil
	}
	c.mu.Unlock()
	c.misses.Add(1)
	sc, err := schema.CompileWith(raw, opt)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.m[k]; ok { // compiled concurrently by another request
		c.ll.MoveToFront(el)
		return el.Value.(*schemaEntry).sc, nil
	}
	e := &schemaEntry{key: k, sc: sc, bytes: int64(len(raw))}
	c.m[k] = c.ll.PushFront(e)
	c.bytes += e.bytes
	for c.ll.Len() > c.maxEntries || c.bytes > c.maxBytes {
		old := c.ll.Back()
		oe := old.Value.(*schemaEntry)
		c.ll.Remove(old)
		delete(c.m, oe.key)
		c.bytes -= oe.bytes
		c.evictions.Add(1)
	}
	return sc, nil
}

// BuildToolSetCached is BuildToolSet with compiled schemas reused from cache
// for this tenant. A nil cache compiles every schema.
func BuildToolSetCached(tools []protocol.Tool, tenant string, cache *SchemaCache) (*ToolSet, error) {
	return BuildToolSetWith(tools, tenant, cache, schema.Options{})
}

// BuildToolSetWith compiles with explicit dialect options (cached per
// tenant, options and exact bytes).
func BuildToolSetWith(tools []protocol.Tool, tenant string, cache *SchemaCache, opt schema.Options) (*ToolSet, error) {
	return buildToolSet(tools, func(raw []byte) (*schema.Schema, error) { return cache.compileWith(tenant, raw, opt) })
}
