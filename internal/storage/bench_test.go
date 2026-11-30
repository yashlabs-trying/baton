package storage

import (
	"context"
	"fmt"
	"testing"
)

func BenchmarkRecordTurn(b *testing.B) {
	s, err := Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := s.RecordTurn(ctx, TurnRecord{
			SessionID: "s", Tenant: "t", RequestID: fmt.Sprint(i), Model: "m",
			PromptTokens: 10, CompletionTokens: 2, FinishReason: "tool_calls",
			ToolCalls: 1, ToolCallHashes: []ToolCallRecord{{Name: "edit", ArgsSHA256: fmt.Sprint(i), Valid: true}},
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}
