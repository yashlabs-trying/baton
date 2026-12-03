package controlplane

import "testing"

func TestMaxToolsCeilingDependsOnToolCatalog(t *testing.T) {
	c := Default()
	c.Model.ID, c.Backend.BaseURL = "m", "http://127.0.0.1:8000"
	c.Reliability.MaxTools = 5000
	if err := c.Validate(); err == nil {
		t.Fatal("5000 tools without tool_catalog must be rejected")
	}
	c.ToolCatalog = ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 8, Core: []string{"read_file"}}
	if err := c.Validate(); err != nil {
		t.Fatalf("5000 tools with tool_catalog: %v", err)
	}
	c.Reliability.MaxTools = 9000
	if err := c.Validate(); err == nil {
		t.Fatal("above 8192 must be rejected")
	}
}
