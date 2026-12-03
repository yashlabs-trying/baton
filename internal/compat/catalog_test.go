package compat

import "testing"

func TestCatalogCompiles(t *testing.T) {
	c, err := NewCatalog()
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if c.Definitions < 100 {
		t.Errorf("definitions = %d, want >= 100", c.Definitions)
	}
	if c.UniqueProviders < 100 {
		t.Errorf("unique providers = %d, want >= 100", c.UniqueProviders)
	}
	seen := map[string]bool{}
	for _, n := range c.Registry.Names() {
		if seen[n] {
			t.Errorf("duplicate definition %q", n)
		}
		seen[n] = true
	}
	// Aliases must resolve to a registered definition.
	for alias, canon := range c.Aliases {
		if _, ok := c.Registry.Get(alias); !ok && alias != "custom_openai" {
			// Some alias names are not registered as definitions; that is fine,
			// but a registered alias must point at a real provider.
			if _, canonOK := c.Registry.Get(canon); !canonOK {
				t.Errorf("alias %q -> missing canonical %q", alias, canon)
			}
		}
	}
	if got := CanonicalProvider("ai21_chat"); got != "ai21" {
		t.Errorf("CanonicalProvider(ai21_chat) = %q", got)
	}
}

func TestExtraProvidersHaveProvenance(t *testing.T) {
	for _, p := range ExtraProviders {
		if p.Name == "" || p.Source == "" {
			t.Errorf("provider %q missing provenance", p.Name)
		}
		if p.Verification == "live_verified" {
			t.Errorf("provider %q claims live verification without a live run", p.Name)
		}
	}
}

func TestVertexURLTemplating(t *testing.T) {
	c, err := NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := c.Registry.Get("vertex_ai")
	if !ok {
		t.Fatal("vertex_ai not registered")
	}
	u, err := p.URL(&Credentials{APIKey: "t", Region: "us-central1", Project: "proj-1"}, "gemini-2.0-flash", false)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://us-central1-aiplatform.googleapis.com/v1/projects/proj-1/locations/us-central1/publishers/google/models/gemini-2.0-flash:generateContent"
	if u != want {
		t.Fatalf("url = %q, want %q", u, want)
	}
}
