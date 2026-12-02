// Package affinity holds Baton's bounded per-session execution state and the
// request fingerprints used for context signals and cache-aware placement.
//
// It stores no prompt text, tool arguments or raw identifiers: only 128-bit
// keys derived from tenant-scoped identities, small counters, the last
// observed backend usage and a replica index. Capacity is fixed at
// construction; the table never grows past it.
package affinity

import (
	"sync"
	"time"
)

// Key identifies one tenant-scoped session or prefix group.
type Key [16]byte

// IsZero reports whether k is the zero key (no identity).
func (k Key) IsZero() bool { return k == Key{} }

// Entry is the fixed-size state kept per tracked session. Token fields are
// int32 because a single context window cannot exceed 2^31 tokens.
type Entry struct {
	Turns uint32
	// LastReplica is the replica index the previous turn was placed on, or
	// -1 when unknown.
	LastReplica int16
	// ObservedPromptTokens and ObservedInputBytes are taken from the same
	// completed turn: the backend-reported prompt token count and Baton's
	// byte count for that turn's input. Their ratio calibrates the per-session
	// incremental estimate. Zero means no backend observation yet.
	ObservedPromptTokens int32
	ObservedInputBytes   int32
	// BytesPerTokenX100 is the session's marginal input bytes per prompt
	// token (x100), learned from two consecutive backend observations; zero
	// until learned.
	BytesPerTokenX100 uint16
	// ObservedCachedTokens is the backend-reported cached prompt tokens for
	// the last observed turn; CacheObserved distinguishes a reported zero
	// from "not reported".
	ObservedCachedTokens int32
	CacheObserved        bool
	// LastInputBytes and LastPrefix describe the previous request.
	LastInputBytes int32
	LastPrefix     uint64
	LastPrefixTool uint64
	// LastCompletedSeq is the admission sequence of the latest completion
	// applied. Older completions must not overwrite newer state.
	LastCompletedSeq uint64
	// ReplicaEpoch is the restart epoch of LastReplica when the last turn
	// completed there. A different current epoch voids cache evidence.
	ReplicaEpoch uint32
	// EvictionSuspected is set when a turn placed for reuse observed far
	// fewer cached tokens than expected; cleared by a confirming turn.
	EvictionSuspected bool
	// LastCompletedAt is the unix-nano time of the last applied completion.
	LastCompletedAt int64
	lastSeen        int64
}

const shardCount = 16

type slot struct {
	key        Key
	e          Entry
	prev, next int32
	used       bool
}

type shard struct {
	mu    sync.Mutex
	index map[Key]int32
	slots []slot
	head  int32 // most recent
	tail  int32 // least recent
	free  int32 // next never-used slot
	// freeList holds reclaimed slots; its capacity is preallocated so reuse
	// never allocates.
	freeList []int32
}

// Table is a sharded, fixed-capacity LRU of session entries with idle
// expiry. All methods are safe for concurrent use. After the first
// capacity insertions it performs no further allocation.
type Table struct {
	shards [shardCount]shard
	ttl    time.Duration
	now    func() time.Time
	cap    int
}

// NewTable returns a table holding at most capacity entries (rounded up to a
// multiple of the shard count). Entries idle longer than ttl are treated as
// absent and reused first.
func NewTable(capacity int, ttl time.Duration) *Table {
	if capacity < shardCount {
		capacity = shardCount
	}
	per := (capacity + shardCount - 1) / shardCount
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	t := &Table{ttl: ttl, now: time.Now, cap: per * shardCount}
	for i := range t.shards {
		s := &t.shards[i]
		s.index = make(map[Key]int32, per)
		s.slots = make([]slot, per)
		s.freeList = make([]int32, 0, per)
		s.head, s.tail = -1, -1
	}
	return t
}

// Capacity is the maximum number of tracked entries.
func (t *Table) Capacity() int { return t.cap }

func (t *Table) shardFor(k Key) *shard { return &t.shards[k[0]%shardCount] }

// Get returns a copy of the entry for k. ok is false when absent or expired.
func (t *Table) Get(k Key) (Entry, bool) {
	if t == nil || k.IsZero() {
		return Entry{}, false
	}
	s := t.shardFor(k)
	now := t.now().UnixNano()
	s.mu.Lock()
	defer s.mu.Unlock()
	i, ok := s.index[k]
	if !ok {
		return Entry{}, false
	}
	if now-s.slots[i].e.lastSeen > int64(t.ttl) {
		s.remove(i)
		return Entry{}, false
	}
	return s.slots[i].e, true
}

// Update applies fn to the entry for k, creating it (with LastReplica -1)
// when absent, and marks it most recently used. fn must not retain the
// pointer.
func (t *Table) Update(k Key, fn func(*Entry)) {
	if t == nil || k.IsZero() {
		return
	}
	s := t.shardFor(k)
	now := t.now().UnixNano()
	s.mu.Lock()
	defer s.mu.Unlock()
	i, ok := s.index[k]
	if ok && now-s.slots[i].e.lastSeen > int64(t.ttl) {
		s.remove(i)
		ok = false
	}
	if !ok {
		i = s.alloc()
		s.slots[i] = slot{key: k, e: Entry{LastReplica: -1}, used: true, prev: -1, next: -1}
		s.index[k] = i
		s.pushFront(i)
	} else {
		s.moveFront(i)
	}
	fn(&s.slots[i].e)
	s.slots[i].e.lastSeen = now
}

// Len reports live (possibly expired but not yet reclaimed) entries.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	n := 0
	for i := range t.shards {
		s := &t.shards[i]
		s.mu.Lock()
		n += len(s.index)
		s.mu.Unlock()
	}
	return n
}

// alloc returns a free slot index, evicting the least recently used entry
// when the shard is full. Expired entries drift to the tail, so LRU eviction
// reclaims them first.
func (s *shard) alloc() int32 {
	if n := len(s.freeList); n > 0 {
		i := s.freeList[n-1]
		s.freeList = s.freeList[:n-1]
		return i
	}
	if int(s.free) < len(s.slots) {
		i := s.free
		s.free++
		return i
	}
	s.remove(s.tail)
	n := len(s.freeList)
	i := s.freeList[n-1]
	s.freeList = s.freeList[:n-1]
	return i
}

// remove unlinks a used slot, drops it from the index and frees it.
func (s *shard) remove(i int32) {
	sl := &s.slots[i]
	if !sl.used {
		return
	}
	delete(s.index, sl.key)
	if sl.prev >= 0 {
		s.slots[sl.prev].next = sl.next
	} else {
		s.head = sl.next
	}
	if sl.next >= 0 {
		s.slots[sl.next].prev = sl.prev
	} else {
		s.tail = sl.prev
	}
	*sl = slot{prev: -1, next: -1}
	s.freeList = append(s.freeList, i)
}

func (s *shard) pushFront(i int32) {
	sl := &s.slots[i]
	sl.prev = -1
	sl.next = s.head
	if s.head >= 0 {
		s.slots[s.head].prev = i
	}
	s.head = i
	if s.tail < 0 {
		s.tail = i
	}
}

func (s *shard) moveFront(i int32) {
	if s.head == i {
		return
	}
	sl := &s.slots[i]
	if sl.prev >= 0 {
		s.slots[sl.prev].next = sl.next
	}
	if sl.next >= 0 {
		s.slots[sl.next].prev = sl.prev
	} else {
		s.tail = sl.prev
	}
	s.pushFront(i)
}
