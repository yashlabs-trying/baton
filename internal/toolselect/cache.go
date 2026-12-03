package toolselect

import (
	"container/list"
	"encoding/binary"
	"hash/maphash"
	"sync"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Cache holds immutable catalog indexes keyed by (tenant, catalog digest).
// Tenants never share an entry, so hit/miss timing reveals nothing about
// another tenant's catalog. It is bounded by entry count and retained bytes;
// eviction is LRU and synchronous (no background goroutine).
type Cache struct {
	mu       sync.Mutex
	maxN     int
	maxBytes int
	bytes    int
	ll       *list.List
	m        map[cacheKey]*list.Element
}

type cacheKey struct {
	tenant string
	digest [2]uint64
}

type cacheEntry struct {
	key cacheKey
	cat *Catalog
}

// NewCache bounds the cache to maxEntries catalogs and maxBytes of index.
func NewCache(maxEntries, maxBytes int) *Cache {
	if maxEntries <= 0 {
		maxEntries = 256
	}
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	return &Cache{maxN: maxEntries, maxBytes: maxBytes, ll: list.New(), m: map[cacheKey]*list.Element{}}
}

// digestSeeds are per-process random keys. The digest only names entries of
// this in-memory cache: a collision (probability ~2^-128) could yield a
// lower-quality shortlist but never widens authorization, because the gateway
// validates every call against the original catalog.
var digestSeeds = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}

// Digest identifies a catalog by every byte the policy reads.
func Digest(tools []protocol.Tool) [2]uint64 {
	var out [2]uint64
	var lb [8]byte
	for k := range out {
		var h maphash.Hash
		h.SetSeed(digestSeeds[k])
		for _, t := range tools {
			binary.LittleEndian.PutUint64(lb[:], uint64(len(t.Name)))
			h.Write(lb[:])
			h.WriteString(t.Name)
			binary.LittleEndian.PutUint64(lb[:], uint64(len(t.Description)))
			h.Write(lb[:])
			h.WriteString(t.Description)
			binary.LittleEndian.PutUint64(lb[:], uint64(len(t.Parameters)))
			h.Write(lb[:])
			h.Write(t.Parameters)
		}
		out[k] = h.Sum64()
	}
	return out
}

// Get returns the index for tools, building it on a miss. A non-empty reason
// means the policy abstains for this catalog; such results are not cached.
func (c *Cache) Get(tenant string, tools []protocol.Tool) (*Catalog, string, bool) {
	key := cacheKey{tenant: tenant, digest: Digest(tools)}
	c.mu.Lock()
	if el, ok := c.m[key]; ok {
		c.ll.MoveToFront(el)
		cat := el.Value.(*cacheEntry).cat
		c.mu.Unlock()
		return cat, "", true
	}
	c.mu.Unlock()
	// Build outside the lock; concurrent misses for one catalog may build
	// twice, and the first insert wins. Both results are identical.
	cat, reason := NewCatalog(tools)
	if reason != "" {
		return nil, reason, false
	}
	size := cat.Retained() + len(tenant) + 128
	if size > c.maxBytes {
		return cat, "", false // usable now, too large to retain
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.m[key]; ok {
		c.ll.MoveToFront(el)
		return el.Value.(*cacheEntry).cat, "", false
	}
	for c.ll.Len() >= c.maxN || c.bytes+size > c.maxBytes {
		back := c.ll.Back()
		if back == nil {
			break
		}
		e := back.Value.(*cacheEntry)
		c.ll.Remove(back)
		delete(c.m, e.key)
		c.bytes -= e.cat.Retained() + len(e.key.tenant) + 128
	}
	c.m[key] = c.ll.PushFront(&cacheEntry{key: key, cat: cat})
	c.bytes += size
	return cat, "", false
}

// Stats reports current entries and retained bytes.
func (c *Cache) Stats() (entries, bytes int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len(), c.bytes
}
