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
