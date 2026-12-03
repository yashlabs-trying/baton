package toolselect

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// benchCatalog builds a realistic catalog: ~60-word descriptions and a small
// object schema per tool, matching captured agent catalogs in shape.
func benchCatalog(n int) []protocol.Tool {
	tools := make([]protocol.Tool, n)
	for i := range tools {
		tools[i] = protocol.Tool{
			Name:        fmt.Sprintf("svc%d_op_%d", i%37, i),
			Description: fmt.Sprintf("Fetch or update record %d in service %d. Use when the user asks about customers, invoices, orders, tickets or accounts; returns JSON with fields id, status, owner, created_at and updated_at.", i, i%37),
			Parameters:  json.RawMessage(fmt.Sprintf(`{"type":"object","properties":{"id":{"type":"string","description":"record id %d"},"limit":{"type":"integer","minimum":1,"maximum":100}},"required":["id"]}`, i)),
		}
	}
	tools[0].Name, tools[1].Name = "read_file", "write_file"
	return tools
}

func BenchmarkPlan(b *testing.B) {
	for _, n := range []int{20, 100, 500, 1000, 5000} {
		ir := &protocol.Request{Tools: benchCatalog(n), Messages: []protocol.Message{
			{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "update the overdue invoice for customer 4411 and email the owner"}}}}}
		opt := Options{MinTools: 20, K: 8, Core: []string{"read_file", "write_file", "list_files", "run_python"}}
		b.Run(fmt.Sprint("tools=", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if d := Plan(ir, opt); !d.Applied {
					b.Fatal(d.Reason)
				}
			}
		})
	}
}

func BenchmarkPlanCached(b *testing.B) {
	for _, n := range []int{20, 100, 500, 1000, 5000} {
		ir := &protocol.Request{Tools: benchCatalog(n), Messages: []protocol.Message{
			{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "update the overdue invoice for customer 4411 and email the owner"}}}}}
		opt := Options{MinTools: 20, K: 8, Core: []string{"read_file", "write_file", "list_files", "run_python"}}
		cache := NewCache(16, 0)
		b.Run(fmt.Sprint("tools=", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				cat, reason, _ := cache.Get("tenant", ir.Tools)
				if reason != "" {
					b.Fatal(reason)
				}
				if d := cat.Plan(ir, opt); !d.Applied {
					b.Fatal(d.Reason)
				}
			}
		})
	}
}
