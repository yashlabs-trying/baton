package reliability

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/schema"
)

func TestSchemaCacheTenantPartitionAndHits(t *testing.T) {
	c := NewSchemaCache(16, 1<<20)
	raw := []byte(`{"type":"object","properties":{"a":{"type":"string"}}}`)
	a1, err := c.compile("tenant-a", raw)
	if err != nil {
		t.Fatal(err)
	}
	a2, _ := c.compile("tenant-a", raw)
	b1, _ := c.compile("tenant-b", raw)
	if a1 != a2 {
		t.Fatal("same tenant and bytes must hit")
	}
	if a1 == b1 {
		t.Fatal("tenants must not share entries")
	}
	if h, m, _, n, _ := c.Stats(); h != 1 || m != 2 || n != 2 {
		t.Fatalf("hits=%d misses=%d entries=%d", h, m, n)
	}
	// Byte-identical only: whitespace differences are distinct keys.
	a3, _ := c.compile("tenant-a", []byte(` {"type":"object","properties":{"a":{"type":"string"}}}`))
	if a3 == a1 {
		t.Fatal("different bytes must not hit")
	}
}

func TestSchemaCacheBoundsAndLRU(t *testing.T) {
	c := NewSchemaCache(3, 1<<20)
	key := func(i int) []byte { return []byte(fmt.Sprintf(`{"type":"object","title":"t%d"}`, i)) }
	for i := 0; i < 3; i++ {
		c.compile("t", key(i))
	}
	c.compile("t", key(0)) // 0 becomes most recent
	c.compile("t", key(3)) // evicts 1
	_, m0, _, _, _ := c.Stats()
	c.compile("t", key(0))
	c.compile("t", key(2))
	if _, m, _, _, _ := c.Stats(); m != m0 {
		t.Fatalf("recent entries were evicted (misses %d -> %d)", m0, m)
	}
	c.compile("t", key(1))
	if _, m, ev, n, _ := c.Stats(); m != m0+1 || ev < 1 || n != 3 {
		t.Fatalf("LRU entry not evicted: misses=%d evictions=%d entries=%d", m, ev, n)
	}
	// Byte bound.
	cb := NewSchemaCache(1000, 200)
	for i := 0; i < 50; i++ {
		cb.compile("t", key(i))
	}
	if _, _, _, _, bytes := cb.Stats(); bytes > 200 {
		t.Fatalf("byte bound exceeded: %d", bytes)
	}
	// A schema larger than the byte bound is compiled but never stored.
	big := []byte(`{"type":"object","description":"` + string(make([]byte, 0)) + fmt.Sprintf("%0300d", 0) + `"}`)
	if _, err := cb.compile("t", big); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, bytes := cb.Stats(); bytes > 200 {
		t.Fatalf("oversized schema stored: %d", bytes)
	}
	if NewSchemaCache(0, 100) != nil || NewSchemaCache(10, 0) != nil {
		t.Fatal("zero bound must disable the cache")
	}
}

func TestSchemaCacheDoesNotCacheErrors(t *testing.T) {
	c := NewSchemaCache(8, 1<<20)
	bad := []byte(`{"type":"object","properties":{"a":{"pattern":"("}}}`)
	if _, err := c.compile("t", bad); err == nil {
		t.Skip("schema compiler accepted the invalid pattern; nothing to test")
	}
	if _, err := c.compile("t", bad); err == nil {
		t.Fatal("error not reproduced on second compile")
	}
	if _, _, _, n, _ := c.Stats(); n != 0 {
		t.Fatalf("error cached: %d entries", n)
	}
}

func TestSchemaCacheConcurrent(t *testing.T) {
	c := NewSchemaCache(8, 1<<20)
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				raw := []byte(fmt.Sprintf(`{"type":"object","title":"t%d"}`, i%12))
				sc, err := c.compile(fmt.Sprint("tenant", g%3), raw)
				if err != nil || sc == nil {
					t.Error(err)
					return
				}
				if v, err := sc.ValidateJSON([]byte(`{}`)); err != nil || len(v) != 0 {
					t.Errorf("validate: %v %v", v, err)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	if _, _, _, n, _ := c.Stats(); n > 8 {
		t.Fatalf("entry bound exceeded under concurrency: %d", n)
	}
}

// Cached and uncached tool sets must validate identically.
func TestBuildToolSetCachedMatchesUncached(t *testing.T) {
	f, err := os.Open("../../reports/phase12-ultimate5h/evidence/composio_schemas.jsonl")
	if err != nil {
		t.Skip("corpus not present")
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	var tools []protocol.Tool
	for sc.Scan() && len(tools) < 200 {
		var r struct {
			Slug string          `json:"slug"`
			P    json.RawMessage `json:"input_parameters"`
		}
		if json.Unmarshal(sc.Bytes(), &r) == nil {
			tools = append(tools, protocol.Tool{Name: r.Slug, Parameters: r.P})
		}
	}
	cache := NewSchemaCache(64, 1<<20) // small: forces evictions mid-run
	for round := 0; round < 3; round++ {
		cached, err1 := BuildToolSetCached(tools, "t", cache)
		plain, err2 := BuildToolSet(tools)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("error mismatch: %v / %v", err1, err2)
		}
		for name := range plain.ByName {
			for _, inst := range []string{`{}`, `null`, `{"x":1}`, `[]`, `"s"`} {
				v1, e1 := cached.ByName[name].ValidateJSON([]byte(inst))
				v2, e2 := plain.ByName[name].ValidateJSON([]byte(inst))
				if (e1 == nil) != (e2 == nil) || len(v1) != len(v2) {
					t.Fatalf("%s on %s: cached=%v/%v plain=%v/%v", name, inst, v1, e1, v2, e2)
				}
			}
		}
	}
	if h, _, ev, _, _ := cache.Stats(); h == 0 || ev == 0 {
		t.Fatalf("test did not exercise hits (%d) and evictions (%d)", h, ev)
	}
}

func TestSchemaCacheKeyedByDialect(t *testing.T) {
	c := NewSchemaCache(16, 1<<20)
	raw := []byte(`{"type":"string","nullable":true}`)
	a, _ := c.compileWith("t", raw, schema.Options{})
	b, _ := c.compileWith("t", raw, schema.Options{OpenAPINullable: true})
	if a == b {
		t.Fatal("dialects must not share a compiled schema")
	}
	if v, _ := a.ValidateJSON([]byte(`null`)); len(v) == 0 {
		t.Fatal("json_schema dialect accepted null")
	}
	if v, _ := b.ValidateJSON([]byte(`null`)); len(v) != 0 {
		t.Fatalf("openapi dialect rejected null: %v", v)
	}
}
