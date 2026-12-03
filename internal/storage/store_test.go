package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordTurnAndSignals(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		sig, err := s.RecordTurn(ctx, TurnRecord{
			SessionID: "s1", Tenant: "t", RequestID: "r", Model: "m",
			ToolCalls: 1, ToolCallHashes: []ToolCallRecord{{Name: "edit", ArgsSHA256: "abc", Valid: true}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if i < 2 && len(sig) != 0 {
			t.Fatalf("unexpected signal at %d: %+v", i, sig)
		}
		if i == 2 && len(sig) != 1 {
			t.Fatalf("expected signal: %+v", sig)
		}
	}
	n, err := s.SignalCount(ctx, "s1", "repeated_tool_call")
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func TestDifferentArgsNoSignal(t *testing.T) {
	s, _ := Open(":memory:")
	defer s.Close()
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		_, err := s.RecordTurn(ctx, TurnRecord{SessionID: "s", Tenant: "t",
			ToolCallHashes: []ToolCallRecord{{Name: "edit", ArgsSHA256: string(rune('a' + i)), Valid: true}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	n, _ := s.SignalCount(ctx, "s", "repeated_tool_call")
	if n != 0 {
		t.Fatalf("unexpected signal %d", n)
	}
}

func TestBoundedTracking(t *testing.T) {
	s, err := OpenBounded("", 4)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		s.RecordTurn(ctx, TurnRecord{SessionID: "s", ToolCallHashes: []ToolCallRecord{{Name: "x", ArgsSHA256: fmt.Sprint(i)}}})
	}
	if n := s.Tracked(); n != 4 {
		t.Fatalf("tracked=%d want 4", n)
	}
}

func TestSessionsAreIndependent(t *testing.T) {
	s, _ := Open("")
	ctx := context.Background()
	for _, sess := range []string{"a", "b", "a", "b"} {
		sig, _ := s.RecordTurn(ctx, TurnRecord{SessionID: sess, ToolCallHashes: []ToolCallRecord{{Name: "e", ArgsSHA256: "h"}}})
		if len(sig) != 0 {
			t.Fatalf("signal after 2 calls in session %s", sess)
		}
	}
}

func TestJournalAppendsJSONL(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "turns.jsonl")
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := s.RecordTurn(ctx, TurnRecord{SessionID: "s", Tenant: "t", PromptHash: "ph",
			ToolCallHashes: []ToolCallRecord{{Name: "e", ArgsSHA256: "h", Valid: true}}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(p)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("journal mode %v err %v", st.Mode().Perm(), err)
	}
	b, _ := os.ReadFile(p)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines=%d", len(lines))
	}
	var last struct {
		Signals []Signal `json:"signals"`
		Calls   []ToolCallRecord
	}
	if err := json.Unmarshal([]byte(lines[2]), &last); err != nil || len(last.Signals) != 1 || len(last.Calls) != 1 {
		t.Fatalf("last=%+v err=%v", last, err)
	}
	if strings.Contains(string(b), "prompt\"") {
		t.Fatal("journal must not contain prompts")
	}
}

func TestJournalingReportsPersistence(t *testing.T) {
	mem, _ := Open("")
	if mem.Journaling() {
		t.Fatal("in-memory store must not report journaling")
	}
	j, _ := Open(filepath.Join(t.TempDir(), "j.jsonl"))
	defer j.Close()
	if !j.Journaling() {
		t.Fatal("journal store must report journaling")
	}
}

func TestJournalCapStopsOnceAndCountersContinue(t *testing.T) {
	p := filepath.Join(t.TempDir(), "j.jsonl")
	s, err := OpenWith(Options{JournalPath: p, JournalMaxBytes: 600})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	stops := 0
	for i := 0; i < 20; i++ {
		sig, err := s.RecordTurn(ctx, TurnRecord{SessionID: "s", Tenant: "t", ToolCallHashes: []ToolCallRecord{{Name: "e", ArgsSHA256: "h"}}})
		if errors.Is(err, ErrJournalStopped) {
			stops++
		} else if err != nil {
			t.Fatal(err)
		}
		if i >= 2 && len(sig) != 1 {
			t.Fatalf("turn %d: repeat counter stopped working after journal cap", i)
		}
	}
	st, _ := os.Stat(p)
	if stops != 1 || st.Size() > 600 || s.JournalStopped() == "" || s.Journaling() {
		t.Fatalf("stops=%d size=%d reason=%q", stops, st.Size(), s.JournalStopped())
	}
}

func TestJournalTightensExistingPermissionsAndSurvivesCopyTruncate(t *testing.T) {
	p := filepath.Join(t.TempDir(), "j.jsonl")
	if err := os.WriteFile(p, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := OpenWith(Options{JournalPath: p, JournalMaxBytes: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
	ctx := context.Background()
	s.RecordTurn(ctx, TurnRecord{SessionID: "s"})
	if err := os.Truncate(p, 0); err != nil { // copy-truncate rotation
		t.Fatal(err)
	}
	if _, err := s.RecordTurn(ctx, TurnRecord{SessionID: "s"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if n := strings.Count(string(b), "\n"); n != 1 || b[0] != '{' {
		t.Fatalf("after truncate: %q", b)
	}
}

// Session counters are advisory and process-local by contract.
func TestCountersResetAcrossRestart(t *testing.T) {
	p := filepath.Join(t.TempDir(), "j.jsonl")
	ctx := context.Background()
	rec := TurnRecord{SessionID: "s", ToolCallHashes: []ToolCallRecord{{Name: "e", ArgsSHA256: "h"}}}
	a, _ := Open(p)
	a.RecordTurn(ctx, rec)
	a.RecordTurn(ctx, rec)
	a.Close()
	b, _ := Open(p)
	defer b.Close()
	if sig, _ := b.RecordTurn(ctx, rec); len(sig) != 0 {
		t.Fatal("journal must not be replayed into counters after restart")
	}
}
