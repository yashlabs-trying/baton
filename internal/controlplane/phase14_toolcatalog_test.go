package controlplane

import "testing"

func TestToolCatalogValidation(t *testing.T) {
	c := &Config{}
	if err := c.validateToolCatalog(); err != nil {
		t.Fatal(err)
	}
	c.ToolCatalog = ToolCatalogConfig{Mode: "experimental", MinTools: 20, K: 8, Core: []string{"read_file"}}
	if err := c.validateToolCatalog(); err != nil {
		t.Fatal(err)
	}
	c.ToolCatalog.K = 0
	if err := c.validateToolCatalog(); err == nil {
		t.Fatal("accepted k=0")
	}
	c.ToolCatalog = ToolCatalogConfig{Mode: "experimental", MinTools: 19, K: 8, Core: []string{"read_file"}}
	if err := c.validateToolCatalog(); err == nil {
		t.Fatal("accepted min_tools=19")
	}
}
