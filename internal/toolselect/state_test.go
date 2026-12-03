package toolselect

import (
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func TestStateBoundedAndCopies(t *testing.T) {
	s := NewState(2, time.Minute)
	s.Put("a", []string{"x", "y"})
	got, ok := s.Get("a")
	if !ok || len(got) != 2 {
		t.Fatal("state miss")
	}
	got[0] = "mutated"
	again, _ := s.Get("a")
	if again[0] != "x" {
		t.Fatal("state leaked caller slice")
	}
	s.Put("b", []string{"z"})
	s.Put("c", []string{"q"})
	if len(s.entries) > 2 {
		t.Fatal("state exceeded bound")
	}
}

func TestReferencedToolNames(t *testing.T) {
	msgs := []protocol.Message{{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{Name: "hidden_tool"}}}}
	got := ReferencedToolNames(msgs)
	if len(got) != 1 || got[0] != "hidden_tool" {
		t.Fatalf("got %v", got)
	}
}
