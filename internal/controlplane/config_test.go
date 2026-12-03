package controlplane

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func minimalConfig(extra string) string {
	return `server:
  addr: ":0"
  max_body_bytes: 1000
  profiles_dir: "profiles/models"
model:
  id: qwen2.5-0.5b-instruct
  execution: auto
backend:
  name: vllm
  base_url: "http://127.0.0.1:8000"
  model: m
  timeout: 5s
` + extra
}

func TestLoadConfig(t *testing.T) {
	cfg, err := Load(writeTemp(t, minimalConfig("")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Addr != ":0" || cfg.Model.ID != "qwen2.5-0.5b-instruct" || cfg.Server.MaxBodyBytes != 1000 {
		t.Fatalf("%+v", cfg)
	}
	if cfg.Backend.Timeout != 5*time.Second {
		t.Fatalf("timeout %v", cfg.Backend.Timeout)
	}
}

func TestConfigRejectsUnknownField(t *testing.T) {
	if _, err := Load(writeTemp(t, minimalConfig("unknown_top: 1\n"))); err == nil {
		t.Fatal("unknown top-level field accepted")
	}
}

func TestConfigValidation(t *testing.T) {
	cases := []string{
		`server: {addr: ""}
model: {id: m}
backend: {base_url: "http://127.0.0.1:1"}`,
		`server: {addr: ":1", max_body_bytes: 10}
model: {id: ""}
backend: {base_url: "http://127.0.0.1:1"}`,
		`server: {addr: ":1", max_body_bytes: 10}
model: {id: m, execution: magic}
backend: {base_url: "http://127.0.0.1:1"}`,
		`server: {addr: ":1", max_body_bytes: 10}
model: {id: m}
backend: {base_url: "http://169.254.169.254"}
security: {allowed_backend_hosts: ["127.0.0.1"]}`,
		`server: {addr: ":1", max_body_bytes: 10}
model: {id: m}
backend: {base_url: "http://127.0.0.1:1"}
auth: {required: true}`,
	}
	for i, c := range cases {
		if _, err := Load(writeTemp(t, c)); err == nil {
			t.Fatalf("case %d accepted", i)
		}
	}
}

func TestConfigAllowedHosts(t *testing.T) {
	cfg := minimalConfig(`security:
  allowed_backend_hosts: ["localhost"]
`)
	if _, err := Load(writeTemp(t, cfg)); err == nil {
		t.Fatal("non-allowlisted host accepted")
	}
}

func TestTokenEnv(t *testing.T) {
	t.Setenv("BATON_TEST_TOKEN", "envsecret")
	cfg := minimalConfig(`auth:
  required: true
  tokens:
    - token_env: BATON_TEST_TOKEN
      tenant: t
      id: i
`)
	loaded, err := Load(writeTemp(t, cfg))
	if err != nil {
		t.Fatal(err)
	}
	toks := loaded.Tokens()
	if len(toks) != 1 || toks[0].Token != "envsecret" || toks[0].Tenant != "t" {
		t.Fatalf("%+v", toks)
	}
}

func TestConfigValidationHardening(t *testing.T) {
	base := `server:
  addr: ":1"
  max_body_bytes: 1000
model:
  id: m
backend:
  base_url: "http://127.0.0.1:1"
`
	cases := []struct {
		name  string
		extra string
	}{
		{"unpaired tls", "server: {addr: \":1\", max_body_bytes: 1000, tls_cert_file: a.pem}\nmodel: {id: m}\nbackend: {base_url: \"http://127.0.0.1:1\"}\n"},
		{"bad log level", base + "telemetry: {log_level: loud}\n"},
		{"bad otlp", base + "telemetry: {otlp_endpoint: \"ftp://x\"}\n"},
		{"bad backend type", base + "backend: {type: grpc, base_url: \"http://127.0.0.1:1\", timeout: 5s}\n"},
		{"native without cap", base + "model: {id: m, execution: native}\nbackend: {base_url: \"http://127.0.0.1:1\", timeout: 5s, capabilities: {native_tool_parsing: false}}\n"},
		{"raw without cap", base + "model: {id: m, execution: raw}\nbackend: {base_url: \"http://127.0.0.1:1\", timeout: 5s, capabilities: {raw_completion: false}}\n"},
		{"tenant over global", base + "security: {max_concurrent: 2, max_concurrent_per_tenant: 3}\n"},
		{"bad retries", base + "backend: {base_url: \"http://127.0.0.1:1\", timeout: 5s, max_retries: 9}\n"},
		{"duplicate tokens", base + "auth: {required: true, tokens: [{token: same}, {token: same}]}\n"},
		{"budgets no limits", base + "reliability: {budgets: {enabled: true}}\n"},
		{"budgets negative", base + "reliability: {budgets: {enabled: true, max_turns: -1}}\n"},
	}
	for _, c := range cases {
		if _, err := Load(writeTemp(t, c.extra)); err == nil {
			t.Errorf("%s: accepted invalid config", c.name)
		}
	}
}

func TestConfigBudgetsValid(t *testing.T) {
	cfg := minimalConfig("reliability:\n  budgets:\n    enabled: true\n    max_turns: 10\n    max_total_tokens: 10000\n    max_duration: 1h\n    max_tracked_sessions: 128\n    idle_ttl: 30m\n")
	loaded, err := Load(writeTemp(t, cfg))
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Reliability.Budgets.Enabled || loaded.Reliability.Budgets.MaxTurns != 10 {
		t.Fatalf("%+v", loaded.Reliability.Budgets)
	}
}

func TestConfigRetryDefaults(t *testing.T) {
	loaded, err := Load(writeTemp(t, minimalConfig("")))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Backend.MaxResponseBytes != 32<<20 || loaded.Backend.MaxRetries != 0 || loaded.Backend.RetryBackoff <= 0 {
		t.Fatalf("%+v", loaded.Backend)
	}
	if loaded.Server.MaxHeaderBytes <= 0 || loaded.Server.ReadTimeout <= 0 {
		t.Fatalf("%+v", loaded.Server)
	}
}

func TestRecoveryLayersAreMutuallyExclusive(t *testing.T) {
	cfg := minimalConfig("backend:\n  base_url: \"http://127.0.0.1:1\"\n  timeout: 5s\n  max_retries: 1\nreliability:\n  regeneration:\n    enabled: true\n    max_attempts: 1\n")
	if _, err := Load(writeTemp(t, cfg)); err == nil {
		t.Fatal("accepted stacked retry layers")
	}
}

func TestRegenerationIsOffByDefault(t *testing.T) {
	c := Default()
	if c.Reliability.Regeneration.Enabled {
		t.Fatal("regeneration must be opt-in")
	}
}

func TestContextModeValidation(t *testing.T) {
	cfg := minimalConfig("context:\n  mode: reject_early\n")
	if _, err := Load(writeTemp(t, cfg)); err == nil {
		t.Fatal("accepted early rejection without a tokenizer")
	}
	cfg = minimalConfig("context:\n  mode: observe\n")
	if _, err := Load(writeTemp(t, cfg)); err != nil {
		t.Fatal(err)
	}
}

func TestNativeContentRecoveryDefaultOff(t *testing.T) {
	c := Default()
	if c.Reliability.NativeContentRecovery {
		t.Fatal("native content recovery must be opt-in")
	}
	cfg := minimalConfig("reliability:\n  native_content_recovery: true\n")
	loaded, err := Load(writeTemp(t, cfg))
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Reliability.NativeContentRecovery {
		t.Fatal("native content recovery not enabled")
	}
}
