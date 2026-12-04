package controlplane

import (
	"testing"
	"time"
)

func TestIdleConnTimeoutDefaultsBySelfHostedRuntime(t *testing.T) {
	cases := []struct {
		backend  string
		explicit time.Duration
		want     time.Duration
	}{
		{"vllm", 0, 4 * time.Second},
		{"SGLang", 0, 4 * time.Second},
		{" llamacpp ", 0, 4 * time.Second},
		{"vllm", 30 * time.Second, 30 * time.Second}, // explicit configuration wins
		{"openai", 0, 0},                             // hosted: transport keeps its 90s default
		{"anthropic", 0, 0},
	}
	for _, c := range cases {
		cfg := Default()
		cfg.Backend.Name = c.backend
		cfg.Backend.IdleConnTimeout = c.explicit
		cfg.applyTransportDefaults()
		if cfg.Backend.IdleConnTimeout != c.want {
			t.Fatalf("%q explicit=%v: idle_conn_timeout=%v want %v", c.backend, c.explicit, cfg.Backend.IdleConnTimeout, c.want)
		}
	}
}

func TestIdleConnTimeoutDefaultSkippedForMixedHostedProviders(t *testing.T) {
	cfg := Default()
	cfg.Backend.Name = "vllm"
	cfg.Providers = []ProviderConfig{{Name: "oai", Provider: "openai"}}
	cfg.applyTransportDefaults()
	if cfg.Backend.IdleConnTimeout != 0 {
		t.Fatalf("hosted provider shares the pool; want transport default, got %v", cfg.Backend.IdleConnTimeout)
	}
	cfg = Default()
	cfg.Backend.Name = "vllm"
	cfg.Providers = []ProviderConfig{{Name: "local-sglang", Provider: "sglang"}}
	cfg.applyTransportDefaults()
	if cfg.Backend.IdleConnTimeout != 4*time.Second {
		t.Fatalf("all self-hosted: want 4s, got %v", cfg.Backend.IdleConnTimeout)
	}
}
