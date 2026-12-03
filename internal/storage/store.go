// Package storage keeps conservative agent session metadata. Raw prompts and
// tool arguments are never stored: only hashes, counts and classifications.
//
// The only state the gateway reads back is the number of identical tool calls
// per session, which feeds the repeated_tool_call budget signal. That lives in
// a bounded in-memory table. Turn records can optionally be appended to a
// JSONL journal for offline analysis; nothing reads the journal at runtime.
package storage

import (
	"bufio"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// DefaultMaxTracked bounds the distinct (session, tool, arguments) keys kept
// for repeat detection. Least recently seen keys are evicted first.
const DefaultMaxTracked = 1 << 16

// DefaultJournalMaxBytes caps the optional journal file.
const DefaultJournalMaxBytes = 256 << 20

// ErrJournalStopped is returned once, by the turn that stops the journal
// (size cap reached or a write failed). Later turns keep the in-memory
// counters and skip the journal silently, so a full disk cannot flood logs.
var ErrJournalStopped = errors.New("session journal stopped")

// Options configures a Store.
type Options struct {
	// JournalPath "" or ":memory:" keeps state in memory only.
	JournalPath string
	// MaxTracked bounds repeat-detection keys (default DefaultMaxTracked).
	MaxTracked int
	// JournalMaxBytes caps the journal file size (default
	// DefaultJournalMaxBytes). The size is re-read before every record, so
	// external copy-truncate rotation resumes writing.
	JournalMaxBytes int64
}

// Store holds advisory session state: repeat counters live in memory, are
// bounded, and reset when the process restarts (the journal is write-only and
// is never replayed). They feed loop-protection budgets; nothing that must be
// exact across restarts (billing, authorization) depends on them.
type Store struct {
	mu       sync.Mutex
	max      int
	ll       *list.List
	calls    map[callKey]*list.Element
	journal  *os.File
	w        *bufio.Writer
	maxBytes int64
	stopped  string // reason the journal stopped, "" while active or absent
}

type callKey struct {
	session string
	name    string
	args    string
}

type callEntry struct {
	key   callKey
	count int
}

type TurnRecord struct {
	SessionID        string
	Tenant           string
	RequestID        string
	Model            string
	PromptTokens     int
	CompletionTokens int
	FinishReason     string
	ToolCalls        int
	Repaired         bool
	Recovery         string
	FailureCode      string
	LatencyMS        int64
	PromptHash       string
	InferredSession  bool
	ToolCallHashes   []ToolCallRecord
}

type ToolCallRecord struct {
	Name       string `json:"name"`
	ArgsSHA256 string `json:"args_sha256"`
	Valid      bool   `json:"valid"`
	Repaired   bool   `json:"repaired"`
}

type Signal struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Count  int    `json:"count"`
}

// Open returns a store. journalPath "" (or ":memory:") keeps state in memory
// only; otherwise turn records are appended to that JSONL file (mode 0600).
func Open(journalPath string) (*Store, error) {
	return OpenWith(Options{JournalPath: journalPath})
}

// OpenBounded is Open with an explicit bound on tracked call keys.
func OpenBounded(journalPath string, maxTracked int) (*Store, error) {
	return OpenWith(Options{JournalPath: journalPath, MaxTracked: maxTracked})
}

// OpenWith returns a store configured by o. The journal is for one process:
// records are single appends, but concurrent writers from several processes
// are not coordinated. A crash or full disk can leave a torn last line;
// readers must skip a final line that does not parse.
func OpenWith(o Options) (*Store, error) {
	if o.MaxTracked <= 0 {
		o.MaxTracked = DefaultMaxTracked
	}
	if o.JournalMaxBytes <= 0 {
		o.JournalMaxBytes = DefaultJournalMaxBytes
	}
	s := &Store{max: o.MaxTracked, ll: list.New(), calls: map[callKey]*list.Element{}, maxBytes: o.JournalMaxBytes}
	if p := o.JournalPath; p != "" && p != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return nil, fmt.Errorf("session journal dir: %w", err)
		}
		f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return nil, fmt.Errorf("session journal: %w", err)
		}
		// O_CREATE's mode applies only to new files: tighten an existing one.
		if err := f.Chmod(0o600); err != nil {
			f.Close()
			return nil, fmt.Errorf("session journal permissions: %w", err)
		}
		s.journal, s.w = f, bufio.NewWriterSize(f, 16<<10)
	}
	return s, nil
}

// JournalStopped reports why the journal stopped ("" if active or absent).
func (s *Store) JournalStopped() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopped
}

// stopJournal disables the journal for the rest of the process. Caller holds mu.
func (s *Store) stopJournal(reason string) error {
	s.stopped = reason
	_ = s.w.Flush()
	_ = s.journal.Close()
	s.journal, s.w = nil, nil
	return fmt.Errorf("%w: %s", ErrJournalStopped, reason)
}

// Close flushes and closes the journal, if any.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.journal == nil {
		return nil
	}
	err := s.w.Flush()
	if cerr := s.journal.Close(); err == nil {
		err = cerr
	}
	s.journal, s.w = nil, nil
	return err
}

type journalLine struct {
	TS               int64            `json:"ts"`
	SessionID        string           `json:"session_id"`
	Tenant           string           `json:"tenant"`
	Inferred         bool             `json:"inferred,omitempty"`
	RequestID        string           `json:"request_id,omitempty"`
	Model            string           `json:"model,omitempty"`
	PromptTokens     int              `json:"prompt_tokens"`
	CompletionTokens int              `json:"completion_tokens"`
	FinishReason     string           `json:"finish_reason,omitempty"`
	ToolCalls        int              `json:"tool_calls"`
	Repaired         bool             `json:"repaired,omitempty"`
	Recovery         string           `json:"recovery,omitempty"`
	FailureCode      string           `json:"failure_code,omitempty"`
	LatencyMS        int64            `json:"latency_ms"`
	PromptHash       string           `json:"prompt_hash,omitempty"`
	Calls            []ToolCallRecord `json:"calls,omitempty"`
	Signals          []Signal         `json:"signals,omitempty"`
}

// RecordTurn counts the turn's tool calls and returns observational signals:
// repeated_tool_call once an identical call (same session, name and argument
// hash) has been seen three or more times. It never rewrites agent behavior.
func (s *Store) RecordTurn(_ context.Context, r TurnRecord) ([]Signal, error) {
	if strings.TrimSpace(r.SessionID) == "" {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var signals []Signal
	for _, tc := range r.ToolCallHashes {
		k := callKey{r.SessionID, tc.Name, tc.ArgsSHA256}
		var e *callEntry
		if el, ok := s.calls[k]; ok {
			s.ll.MoveToFront(el)
			e = el.Value.(*callEntry)
		} else {
			for s.ll.Len() >= s.max {
				back := s.ll.Back()
				s.ll.Remove(back)
				delete(s.calls, back.Value.(*callEntry).key)
			}
			e = &callEntry{key: k}
			s.calls[k] = s.ll.PushFront(e)
		}
		e.count++
		if e.count >= 3 {
			signals = append(signals, Signal{Kind: "repeated_tool_call",
				Detail: fmt.Sprintf("identical tool call observed %d times", e.count), Count: e.count})
		}
	}
	if s.w == nil {
		return signals, nil
	}
	b, err := json.Marshal(journalLine{
		TS: time.Now().Unix(), SessionID: r.SessionID, Tenant: r.Tenant, Inferred: r.InferredSession,
		RequestID: r.RequestID, Model: r.Model, PromptTokens: r.PromptTokens, CompletionTokens: r.CompletionTokens,
		FinishReason: r.FinishReason, ToolCalls: r.ToolCalls, Repaired: r.Repaired, Recovery: r.Recovery,
		FailureCode: r.FailureCode, LatencyMS: r.LatencyMS, PromptHash: r.PromptHash, Calls: r.ToolCallHashes,
		Signals: signals,
	})
	if err != nil {
		return signals, err
	}
	b = append(b, '\n')
	st, err := s.journal.Stat()
	if err != nil {
		return signals, s.stopJournal("stat: " + err.Error())
	}
	if st.Size()+int64(len(b)) > s.maxBytes {
		return signals, s.stopJournal(fmt.Sprintf("size cap %d bytes reached", s.maxBytes))
	}
	if _, err := s.w.Write(b); err != nil {
		return signals, s.stopJournal("write: " + err.Error())
	}
	if err := s.w.Flush(); err != nil {
		return signals, s.stopJournal("write: " + err.Error())
	}
	return signals, nil
}

// SignalCount returns how many repeated_tool_call signals a session has
// produced among the keys still tracked. Diagnostic: O(tracked keys).
func (s *Store) SignalCount(_ context.Context, sessionID, kind string) (int, error) {
	if kind != "repeated_tool_call" {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k, el := range s.calls {
		if k.session == sessionID {
			if c := el.Value.(*callEntry).count; c >= 3 {
				n += c - 2
			}
		}
	}
	return n, nil
}

// Journaling reports whether turn records are persisted. Callers skip
// computing journal-only fields (such as the prompt hash) when it is false.
func (s *Store) Journaling() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w != nil
}

// Tracked is the number of call keys currently held.
func (s *Store) Tracked() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ll.Len()
}
