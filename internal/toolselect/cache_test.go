package toolselect

import (
	"reflect"
	"sync"
	"testing"
)

func TestCacheMatchesUncachedAndIsTenantScoped(t *testing.T) {
	c := NewCache(4, 0)
	ir := userReq("find current customer record", catalog(60))
	want := Plan(ir, refOpt)
	a, _, hit := c.Get("A", ir.Tools)
	if hit {
		t.Fatal("first get must miss")
	}
	if _, _, hit := c.Get("A", ir.Tools); !hit {
		t.Fatal("second get must hit")
	}
	if _, _, hit := c.Get("B", ir.Tools); hit {
		t.Fatal("another tenant must not hit A's entry")
	}
	if got := a.Plan(ir, refOpt); !reflect.DeepEqual(got.Kept, want.Kept) || len(got.Selected) != len(want.Selected) {
		t.Fatalf("cached plan differs: %v vs %v", got.Kept, want.Kept)
	}
	// Any byte change in the catalog is a different entry.
	ir.Tools[5].Description += " x"
	if _, _, hit := c.Get("A", ir.Tools); hit {
		t.Fatal("mutated catalog must miss")
	}
}

func TestCacheBounds(t *testing.T) {
	c := NewCache(3, 0)
	for i := 0; i < 10; i++ {
		tools := catalog(25)
		tools[2].Description = string(rune('a' + i))
		c.Get("t", tools)
	}
	if n, _ := c.Stats(); n != 3 {
		t.Fatalf("entries=%d want 3", n)
	}
	one, _ := NewCatalog(catalog(25))
	small := NewCache(100, one.Retained()*2+400)
	for i := 0; i < 10; i++ {
		tools := catalog(25)
		tools[2].Description = string(rune('a' + i))
		small.Get("t", tools)
	}
	if n, b := small.Stats(); n > 2 || b > one.Retained()*2+400 {
		t.Fatalf("byte bound violated: n=%d bytes=%d", n, b)
	}
	if _, reason, _ := c.Get("t", append(catalog(25), catalog(25)[0])); reason != ReasonAmbiguousNames {
		t.Fatalf("duplicate catalog reason %q", reason)
	}
}

func TestCacheConcurrent(t *testing.T) {
	c := NewCache(8, 0)
	ir := userReq("customer record", catalog(80))
	want := Plan(ir, refOpt)
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				cat, _, _ := c.Get(string(rune('A'+g%4)), ir.Tools)
				if got := cat.Plan(ir, refOpt); !reflect.DeepEqual(got.Kept, want.Kept) {
					t.Error("concurrent plan differs")
					return
				}
			}
		}(g)
	}
	wg.Wait()
	if n, _ := c.Stats(); n != 4 {
		t.Fatalf("entries=%d want 4", n)
	}
}
