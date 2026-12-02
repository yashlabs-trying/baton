package affinity

import (
	"encoding/binary"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func keyN(n uint64) Key {
	var k Key
	binary.LittleEndian.PutUint64(k[:8], n*0x9e3779b97f4a7c15+1)
	binary.LittleEndian.PutUint64(k[8:], n)
	return k
}

func TestTableBoundedLRU(t *testing.T) {
	tb := NewTable(64, time.Hour)
	for i := uint64(0); i < 10000; i++ {
		tb.Update(keyN(i), func(e *Entry) { e.Turns++ })
	}
	if n := tb.Len(); n > tb.Capacity() {
		t.Fatalf("len %d exceeds capacity %d", n, tb.Capacity())
	}
	// The most recent key must survive; the very first must be gone.
	if _, ok := tb.Get(keyN(9999)); !ok {
		t.Fatal("most recent entry evicted")
	}
	if _, ok := tb.Get(keyN(0)); ok {
		t.Fatal("oldest entry not evicted")
	}
}

func TestTableRecencyProtectsActiveSession(t *testing.T) {
	tb := NewTable(16, time.Hour) // one slot per shard
	hot := keyN(1)
	shardOf := hot[0] % shardCount
	tb.Update(hot, func(e *Entry) { e.Turns = 1 })
	// Fill the same shard with others while touching hot in between.
	inserted := 0
	for i := uint64(2); inserted < 50; i++ {
		k := keyN(i)
		if k[0]%shardCount != shardOf {
			continue
		}
		inserted++
		tb.Update(k, func(e *Entry) {})
	}
	if _, ok := tb.Get(hot); ok {
		t.Fatal("capacity-1 shard should have evicted the idle hot key")
	}
	tb2 := NewTable(32, time.Hour) // two slots per shard
	tb2.Update(hot, func(e *Entry) {})
	inserted = 0
	for i := uint64(2); inserted < 50; i++ {
		k := keyN(i)
		if k[0]%shardCount != shardOf {
			continue
		}
		inserted++
		tb2.Update(k, func(e *Entry) {})
		tb2.Update(hot, func(e *Entry) { e.Turns++ }) // keep it recent
	}
	e, ok := tb2.Get(hot)
	if !ok || e.Turns != 50 {
		t.Fatalf("recently used entry lost: ok=%v turns=%d", ok, e.Turns)
	}
}

func TestTableIdleExpiry(t *testing.T) {
	tb := NewTable(64, time.Minute)
	now := time.Unix(1000, 0)
	tb.now = func() time.Time { return now }
	tb.Update(keyN(1), func(e *Entry) { e.Turns = 3 })
	if e, ok := tb.Get(keyN(1)); !ok || e.Turns != 3 || e.LastReplica != -1 {
		t.Fatalf("got %+v ok=%v", e, ok)
	}
	now = now.Add(2 * time.Minute)
	if _, ok := tb.Get(keyN(1)); ok {
		t.Fatal("expired entry returned")
	}
	tb.Update(keyN(1), func(e *Entry) {})
	if e, _ := tb.Get(keyN(1)); e.Turns != 0 {
		t.Fatalf("expired state leaked into new entry: %+v", e)
	}
}

func TestTableZeroKeyIgnored(t *testing.T) {
	tb := NewTable(16, time.Hour)
	tb.Update(Key{}, func(e *Entry) { e.Turns++ })
	if tb.Len() != 0 {
		t.Fatal("zero key stored")
	}
}

func TestTableSteadyStateDoesNotAllocate(t *testing.T) {
	tb := NewTable(1024, time.Hour)
	for i := uint64(0); i < 4096; i++ {
		tb.Update(keyN(i), func(e *Entry) {})
	}
	i := uint64(5000)
	allocs := testing.AllocsPerRun(1000, func() {
		i++
		tb.Update(keyN(i), func(e *Entry) { e.Turns++ })
		tb.Get(keyN(i - 3))
	})
	if allocs > 0 {
		t.Fatalf("steady-state update allocates %.1f per op", allocs)
	}
}

func TestTableConcurrent(t *testing.T) {
	tb := NewTable(256, time.Hour)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 5000; i++ {
				k := keyN(uint64(g*100000 + i%300))
				tb.Update(k, func(e *Entry) { e.Turns++ })
				tb.Get(k)
			}
		}(g)
	}
	wg.Wait()
	if tb.Len() > tb.Capacity() {
		t.Fatal("bound violated under concurrency")
	}
}

// TestTableMemoryPerEntry records the retained heap per tracked session.
func TestTableMemoryPerEntry(t *testing.T) {
	const n = 100000
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	tb := NewTable(n, time.Hour)
	for i := uint64(0); i < n; i++ {
		tb.Update(keyN(i), func(e *Entry) { e.Turns = 1 })
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	per := float64(after.HeapAlloc-before.HeapAlloc) / float64(tb.Len())
	t.Logf("entries=%d retained_heap_bytes_per_entry=%.1f", tb.Len(), per)
	if per > 400 {
		t.Fatalf("per-session memory %.1f bytes exceeds 400-byte budget", per)
	}
	runtime.KeepAlive(tb)
}

func TestShapeAndKeys(t *testing.T) {
	sys := protocol.Message{Role: protocol.RoleSystem, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "You are an agent."}}}
	user := func(s string) protocol.Message {
		return protocol.Message{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: s}}}
	}
	tools := []protocol.Tool{{Name: "read", Parameters: []byte(`{"type":"object"}`)}}
	r1 := &protocol.Request{Tools: tools, Messages: []protocol.Message{sys, user("task A")}}
	r2 := &protocol.Request{Tools: tools, Messages: []protocol.Message{sys, user("task A"), {Role: protocol.RoleAssistant, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "ok"}}}, user("more")}}
	r3 := &protocol.Request{Tools: tools, Messages: []protocol.Message{sys, user("task B")}}
	s1, s2, s3 := ShapeOf(r1), ShapeOf(r2), ShapeOf(r3)
	if s1.PrefixHash != s2.PrefixHash || s1.PrefixHash == s3.PrefixHash {
		t.Fatal("prefix hash must ignore appended turns but distinguish the first task")
	}
	if s2.InputBytes <= s1.InputBytes || s1.ToolBytes == 0 {
		t.Fatalf("byte accounting: %+v %+v", s1, s2)
	}
	if PrefixGroupKey("t", "m", s1, r1) != PrefixGroupKey("t", "m", s2, r2) {
		t.Fatal("turns of one task must share a prefix-group key")
	}
	if PrefixGroupKey("t", "m", s1, r1) == PrefixGroupKey("t", "m", s3, r3) {
		t.Fatal("different tasks must not share a prefix-group key")
	}
	if PrefixGroupKey("t1", "m", s1, r1) == PrefixGroupKey("t2", "m", s1, r1) {
		t.Fatal("prefix-group keys must be tenant scoped")
	}
	r4 := &protocol.Request{Tools: []protocol.Tool{{Name: "read", Parameters: []byte(`{"type":"object","x":1}`)}}, Messages: r1.Messages}
	if ShapeOf(r4).PrefixHash == s1.PrefixHash || ShapeOf(r4).ToolsHash == s1.ToolsHash {
		t.Fatal("tool change must change the prefix hash")
	}
	sysChanged := &protocol.Request{Tools: tools, Messages: []protocol.Message{{Role: protocol.RoleSystem, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "You are an agent. Time: 12:01"}}}, user("task A")}}
	if ShapeOf(sysChanged).PrefixHash == s1.PrefixHash || ShapeOf(sysChanged).ToolsHash != s1.ToolsHash {
		t.Fatal("system change must change prefix hash but not tools hash")
	}
	if SessionKey("a") == SessionKey("b") || SessionKey("a").IsZero() {
		t.Fatal("session keys")
	}
}

func BenchmarkShapeOf(b *testing.B) {
	params := make([]byte, 2048)
	for i := range params {
		params[i] = 'a'
	}
	var tools []protocol.Tool
	for i := 0; i < 20; i++ {
		tools = append(tools, protocol.Tool{Name: "tool", Description: "describe the tool in a sentence or two", Parameters: params})
	}
	var msgs []protocol.Message
	msgs = append(msgs, protocol.Message{Role: protocol.RoleSystem, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: string(make([]byte, 8000))}}})
	for i := 0; i < 50; i++ {
		msgs = append(msgs, protocol.Message{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: string(make([]byte, 2000))}}})
	}
	ir := &protocol.Request{Tools: tools, Messages: msgs}
	b.ReportAllocs()
	b.SetBytes(int64(ShapeOf(ir).InputBytes))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ShapeOf(ir)
	}
}

func BenchmarkTableUpdate(b *testing.B) {
	tb := NewTable(4096, time.Hour)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		i := uint64(0)
		for pb.Next() {
			i++
			tb.Update(keyN(i%8192), func(e *Entry) { e.Turns++ })
		}
	})
}
