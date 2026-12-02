package storage

import (
	"context"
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
