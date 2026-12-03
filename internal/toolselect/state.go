package toolselect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// CatalogHash is a stable identity for an authorized tool catalog.
func CatalogHash(tools []protocol.Tool) string {
	b, _ := json.Marshal(tools)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:16])
}

// ReferencedToolNames returns names requested by assistant messages. It is
// used only to detect a prior turn that asked for a pruned tool; it does not
// execute or authorize anything.
func ReferencedToolNames(msgs []protocol.Message) []string {
	var out []string
	for _, m := range msgs {
		if m.Role != protocol.RoleAssistant {
			continue
		}
		for _, c := range m.ToolCalls {
			if c.Name != "" {
				out = append(out, c.Name)
			}
		}
	}
	return out
}

type stateEntry struct {
	order []string
	at    time.Time
}

// State is a bounded, tenant/session-scoped sticky-shortlist table. Callers
// must include tenant/model/catalog identity in the key.
type State struct {
	mu      sync.Mutex
	max     int
	ttl     time.Duration
	entries map[string]stateEntry
}

func NewState(max int, ttl time.Duration) *State {
	if max <= 0 {
		max = 4096
	}
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &State{max: max, ttl: ttl, entries: map[string]stateEntry{}}
}

func (s *State) Get(key string) ([]string, bool) {
	if s == nil || key == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[key]
	if !ok || time.Since(e.at) > s.ttl {
		delete(s.entries, key)
		return nil, false
	}
	e.at = time.Now()
	s.entries[key] = e
	return append([]string(nil), e.order...), true
}

func (s *State) Put(key string, order []string) {
	if s == nil || key == "" || len(order) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.entries) >= s.max {
		// Evict the oldest entry; bounded state, no background goroutine.
		var oldestKey string
		var oldest time.Time
		for k, e := range s.entries {
			if oldestKey == "" || e.at.Before(oldest) {
				oldestKey, oldest = k, e.at
			}
		}
		if oldestKey != "" {
			delete(s.entries, oldestKey)
		}
	}
	s.entries[key] = stateEntry{order: append([]string(nil), order...), at: time.Now()}
}
