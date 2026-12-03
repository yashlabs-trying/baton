package reliability

import (
	"sync"
	"time"
)

// BudgetPolicy bounds agent-session resource use. A zero field means the limit
// is not enforced. The policy is opt-in: callers construct a BudgetTracker only
// when the operator configured budgets, so the default path pays nothing.
type BudgetPolicy struct {
	MaxTurns         int
	MaxDuration      time.Duration
	MaxTotalTokens   int
	MaxRepeatedCalls int
	MaxTracked       int
	IdleTTL          time.Duration
}

// BudgetError is returned when a session has exhausted a configured limit. It
// is observable and never rewrites a response.
type BudgetError struct {
	Code    string
	Message string
}

func (e *BudgetError) Error() string { return e.Message }

var (
	ErrTurnsExhausted    = &BudgetError{Code: "session_turn_budget_exhausted", Message: "session turn budget exhausted"}
	ErrDurationExhausted = &BudgetError{Code: "session_duration_budget_exhausted", Message: "session duration budget exhausted"}
	ErrTokensExhausted   = &BudgetError{Code: "session_token_budget_exhausted", Message: "session token budget exhausted"}
	ErrRepeatsExhausted  = &BudgetError{Code: "session_repeat_budget_exhausted", Message: "session repeated-action budget exhausted"}
)

type sessionUsage struct {
	turns     int
	tokens    int
	repeated  int
	firstSeen time.Time
	lastSeen  time.Time
}

// BudgetTracker is a bounded, in-memory per-session counter. It stores no
// prompts and no tool arguments: only counts, timestamps, and repeat counts
// supplied by the caller. Entries expire after IdleTTL and the map is capped at
// MaxTracked so it cannot grow without bound.
type BudgetTracker struct {
	mu       sync.Mutex
	policy   BudgetPolicy
	sessions map[string]*sessionUsage
	order    []string
	now      func() time.Time
}

func NewBudgetTracker(p BudgetPolicy) *BudgetTracker {
	if p.MaxTracked <= 0 {
		p.MaxTracked = 4096
	}
	if p.IdleTTL <= 0 {
		p.IdleTTL = time.Hour
	}
	return &BudgetTracker{policy: p, sessions: map[string]*sessionUsage{}, now: time.Now}
}

// Admit checks a session before a turn starts. It does not mutate counters;
// Record applies the completed turn's usage.
func (b *BudgetTracker) Admit(sessionID string) error {
	if b == nil || sessionID == "" {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.evictLocked()
	s := b.sessions[sessionID]
	if s == nil {
		return nil
	}
	if b.policy.MaxTurns > 0 && s.turns >= b.policy.MaxTurns {
		return ErrTurnsExhausted
	}
	if b.policy.MaxDuration > 0 && b.now().Sub(s.firstSeen) >= b.policy.MaxDuration {
		return ErrDurationExhausted
	}
	if b.policy.MaxTotalTokens > 0 && s.tokens >= b.policy.MaxTotalTokens {
		return ErrTokensExhausted
	}
	if b.policy.MaxRepeatedCalls > 0 && s.repeated >= b.policy.MaxRepeatedCalls {
		return ErrRepeatsExhausted
	}
	return nil
}

// Record applies one completed turn. repeated is the highest identical-tool-call
// count observed in the turn (0 when none).
func (b *BudgetTracker) Record(sessionID string, tokens, repeated int) {
	if b == nil || sessionID == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.evictLocked()
	now := b.now()
	s := b.sessions[sessionID]
	if s == nil {
		s = &sessionUsage{firstSeen: now}
		b.sessions[sessionID] = s
		b.order = append(b.order, sessionID)
	}
	s.turns++
	if tokens > 0 {
		s.tokens += tokens
	}
	if repeated > s.repeated {
		s.repeated = repeated
	}
	s.lastSeen = now
	b.evictLocked()
}

// Usage returns a snapshot for tests and diagnostics.
func (b *BudgetTracker) Usage(sessionID string) (turns, tokens, repeated int, ok bool) {
	if b == nil {
		return 0, 0, 0, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.sessions[sessionID]
	if s == nil {
		return 0, 0, 0, false
	}
	return s.turns, s.tokens, s.repeated, true
}

func (b *BudgetTracker) evictLocked() {
	now := b.now()
	// Drop expired entries from the front of the insertion order. Insertion
	// order is only used as a bounded FIFO, not as an LRU.
	for len(b.order) > 0 {
		id := b.order[0]
		s := b.sessions[id]
		if s != nil && now.Sub(s.lastSeen) < b.policy.IdleTTL {
			break
		}
		delete(b.sessions, id)
		b.order = b.order[1:]
	}
	for len(b.order) > b.policy.MaxTracked {
		id := b.order[0]
		delete(b.sessions, id)
		b.order = b.order[1:]
	}
}

// Tracked reports the number of live sessions for bounded-growth assertions.
func (b *BudgetTracker) Tracked() int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.sessions)
}
