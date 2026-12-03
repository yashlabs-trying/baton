package reliability

import (
	"errors"
	"sync"
	"time"
)

// State is the transactional lifecycle of one inference response. Regeneration
// is only permitted in states before Commit.
type State string

const (
	StateIdle              State = "idle"
	StateGenerating        State = "generating"
	StateBuffering         State = "buffering"
	StateValidating        State = "validating"
	StateCommitReady       State = "commit_ready"
	StateCommitted         State = "committed"
	StateDelivered         State = "delivered"
	StateFailed            State = "failed"
	StateUncertainDelivery State = "uncertain_delivery"
)

// Transaction tracks whether any bytes have been exposed to the client and
// whether regeneration is still safe. It is the single gate that prevents
// post-commit regeneration.
type Transaction struct {
	mu sync.Mutex

	state State

	textDelivered  bool
	callsDelivered bool
	committedCalls int
	uncertain      bool

	started       time.Time
	commitAt      time.Time
	firstDelivery time.Time

	regenerations int
}

var (
	ErrPostCommit        = errors.New("response already committed; regeneration is not permitted")
	ErrBufferLimit       = errors.New("response buffer limit exceeded")
	ErrUncertainDelivery = errors.New("delivery is uncertain")
)

func NewTransaction() *Transaction {
	return &Transaction{state: StateIdle, started: time.Now()}
}

func (t *Transaction) State() State {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

func (t *Transaction) Begin() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state == StateIdle {
		t.state = StateGenerating
	}
}

func (t *Transaction) MarkBuffering() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state == StateGenerating {
		t.state = StateBuffering
	}
}

func (t *Transaction) MarkValidating() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.state = StateValidating
}

func (t *Transaction) MarkTextDelivered(n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if n <= 0 {
		return
	}
	t.textDelivered = true
	if t.firstDelivery.IsZero() {
		t.firstDelivery = time.Now()
	}
}

// Commit locks the response: tool calls have been validated and may now be
// delivered. After Commit, regeneration is forbidden even if the client
// disconnects before receiving all bytes.
func (t *Transaction) Commit(calls int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.committedCalls = calls
	t.state = StateCommitted
	t.commitAt = time.Now()
}

func (t *Transaction) MarkCallsDelivered(calls int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if calls > 0 {
		t.callsDelivered = true
	}
	if t.firstDelivery.IsZero() {
		t.firstDelivery = time.Now()
	}
	if t.state == StateCommitted {
		t.state = StateDelivered
	}
}

// MarkUncertain is used when a backend or SSE failure occurs after any bytes
// reached the client. No retry may follow.
func (t *Transaction) MarkUncertain() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.uncertain = true
	t.state = StateUncertainDelivery
}

// MayRegenerate reports whether a retry could still produce a coherent
// response. Any delivered text or tool call is terminal.
func (t *Transaction) MayRegenerate() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.uncertain || t.textDelivered || t.callsDelivered {
		return false
	}
	switch t.state {
	case StateIdle, StateGenerating, StateBuffering, StateValidating:
		return true
	}
	return false
}

func (t *Transaction) Regenerate() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.textDelivered || t.callsDelivered || t.uncertain {
		return ErrPostCommit
	}
	switch t.state {
	case StateIdle, StateGenerating, StateBuffering, StateValidating, StateCommitReady:
		t.regenerations++
		t.state = StateGenerating
		return nil
	}
	return ErrPostCommit
}

func (t *Transaction) Regenerations() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.regenerations
}

type Snapshot struct {
	State          State     `json:"state"`
	TextDelivered  bool      `json:"text_delivered"`
	CallsDelivered bool      `json:"calls_delivered"`
	CommittedCalls int       `json:"committed_calls"`
	Uncertain      bool      `json:"uncertain"`
	Regenerations  int       `json:"regenerations"`
	Started        time.Time `json:"started"`
	CommittedAt    time.Time `json:"committed_at,omitempty"`
	FirstDelivery  time.Time `json:"first_delivery,omitempty"`
}

func (t *Transaction) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	return Snapshot{
		State: t.state, TextDelivered: t.textDelivered, CallsDelivered: t.callsDelivered,
		CommittedCalls: t.committedCalls, Uncertain: t.uncertain,
		Regenerations: t.regenerations, Started: t.started,
		CommittedAt: t.commitAt, FirstDelivery: t.firstDelivery,
	}
}
