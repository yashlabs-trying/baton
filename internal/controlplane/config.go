// Package controlplane loads and validates gateway configuration, then wires
// the runtime together.
package controlplane

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/security"
)

type Config struct {
	Server      ServerConfig      `yaml:"server"`
	Auth        AuthConfig        `yaml:"auth"`
	Model       ModelConfig       `yaml:"model"`
	Backend     BackendConfig     `yaml:"backend"`
	Reliability ReliabilityConfig `yaml:"reliability"`
	Security    SecurityConfig    `yaml:"security"`
	Sessions    SessionConfig     `yaml:"sessions"`
	Telemetry   TelemetryConfig   `yaml:"telemetry"`
}

type ServerConfig struct {
	Addr              string        `yaml:"addr"`
	MaxBodyBytes      int64         `yaml:"max_body_bytes"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
	ProfilesDir       string        `yaml:"profiles_dir"`
	TLSCertFile       string        `yaml:"tls_cert_file"`
	TLSKeyFile        string        `yaml:"tls_key_file"`
}

type AuthConfig struct {
	Required bool        `yaml:"required"`
	Tokens   []AuthToken `yaml:"tokens"`
}

type AuthToken struct {
	Token    string   `yaml:"token"`
	TokenEnv string   `yaml:"token_env"`
	ID       string   `yaml:"id"`
	Tenant   string   `yaml:"tenant"`
	Tools    []string `yaml:"tools"`
}

type ModelConfig struct {
	ID        string   `yaml:"id"`
	Execution string   `yaml:"execution"` // auto|native|raw
	Aliases   []string `yaml:"aliases,omitempty"`
}

type BackendConfig struct {
	Name         string                    `yaml:"name"`
	Type         string                    `yaml:"type"`
	BaseURL      string                    `yaml:"base_url"`
	APIKey       string                    `yaml:"api_key"`
	APIKeyEnv    string                    `yaml:"api_key_env"`
	Model        string                    `yaml:"model"`
	Timeout      time.Duration             `yaml:"timeout"`
	Capabilities BackendCapabilitiesConfig `yaml:"capabilities"`
}

type BackendCapabilitiesConfig struct {
	NativeToolParsing bool `yaml:"native_tool_parsing"`
	StructuredOutput  bool `yaml:"structured_output"`
	RawCompletion     bool `yaml:"raw_completion"`
	Usage             bool `yaml:"usage"`
	Cancellation      bool `yaml:"cancellation"`
}

type ReliabilityConfig struct {
	Mode           string             `yaml:"mode"` // strict|strict_full
	MaxBufferBytes int64              `yaml:"max_buffer_bytes"`
	MaxToolCalls   int                `yaml:"max_tool_calls"`
	MaxJSONDepth   int                `yaml:"max_json_depth"`
	MaxTools       int                `yaml:"max_tools"`
	Regeneration   RegenerationConfig `yaml:"regeneration"`
	Repair         RepairConfig       `yaml:"repair"`
}

type RegenerationConfig struct {
	Enabled     bool `yaml:"enabled"`
	MaxAttempts int  `yaml:"max_attempts"`
}

type RepairConfig struct {
	EscapeControlChars  bool `yaml:"escape_control_chars"`
	RemoveTrailingComma bool `yaml:"remove_trailing_comma"`
	CloseContainers     bool `yaml:"close_containers"`
	MaxClosers          int  `yaml:"max_closers"`
}

type SecurityConfig struct {
	MaxConcurrent          int      `yaml:"max_concurrent"`
	MaxConcurrentPerTenant int      `yaml:"max_concurrent_per_tenant"`
	RateLimitRPS           float64  `yaml:"rate_limit_rps"`
	RateLimitBurst         float64  `yaml:"rate_limit_burst"`
	AllowedBackendHosts    []string `yaml:"allowed_backend_hosts"`
	ToolAllowlist          []string `yaml:"tool_allowlist"`
	MaxToolSchemaBytes     int      `yaml:"max_tool_schema_bytes"`
	AllowPromptPersistence bool     `yaml:"allow_prompt_persistence"`
}

type SessionConfig struct {
	Enabled       bool   `yaml:"enabled"`
	SQLitePath    string `yaml:"sqlite_path"`
	InferSessions bool   `yaml:"infer_sessions"`
	HashKeyEnv    string `yaml:"hash_key_env"`
}

type TelemetryConfig struct {
	LogLevel     string `yaml:"log_level"`
	Metrics      bool   `yaml:"metrics"`
	OTLPEndpoint string `yaml:"otlp_endpoint"`
	ServiceName  string `yaml:"service_name"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Addr: ":8080", MaxBodyBytes: 8 << 20,
			ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second,
			ShutdownTimeout: 15 * time.Second, ProfilesDir: "profiles/models",
		},
		Model: ModelConfig{Execution: "auto"},
		Backend: BackendConfig{
			Name: "vllm", Type: "openai", Timeout: 10 * time.Minute,
			Capabilities: BackendCapabilitiesConfig{
				NativeToolParsing: true, StructuredOutput: true, RawCompletion: true,
				Usage: true, Cancellation: true,
			},
		},
		Reliability: ReliabilityConfig{
			Mode: "strict", MaxBufferBytes: 8 << 20, MaxToolCalls: 32,
			MaxJSONDepth: 64, MaxTools: 128,
			Regeneration: RegenerationConfig{Enabled: true, MaxAttempts: 1},
			Repair:       RepairConfig{EscapeControlChars: true, RemoveTrailingComma: true, CloseContainers: true, MaxClosers: 8},
		},
		Security:  SecurityConfig{MaxConcurrent: 64, MaxConcurrentPerTenant: 16, RateLimitRPS: 50, RateLimitBurst: 100, MaxToolSchemaBytes: 512 << 10},
		Sessions:  SessionConfig{Enabled: true, SQLitePath: "baton.db", InferSessions: false},
		Telemetry: TelemetryConfig{LogLevel: "info", Metrics: true, ServiceName: "baton"},
	}
}

func Load(path string) (*Config, error) {
	return load(path, true)
}

// LoadStructure validates config shape and values without resolving secret
// environment variables. Used by batonctl configcheck.
func LoadStructure(path string) (*Config, error) {
	return load(path, false)
}

func load(path string, resolveEnv bool) (*Config, error) {
	cfg := Default()
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		dec := yaml.NewDecoder(f)
		dec.KnownFields(true)
		if err := dec.Decode(cfg); err != nil {
			return nil, fmt.Errorf("config: %w", err)
		}
	}
	if resolveEnv {
		if err := cfg.applyEnv(); err != nil {
			return nil, err
		}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyEnv() error {
	if c.Backend.APIKey == "" && c.Backend.APIKeyEnv != "" {
		// An unset backend key is allowed: local inference servers commonly
		// run without authentication. The gateway simply omits the header.
		c.Backend.APIKey = os.Getenv(c.Backend.APIKeyEnv)
	}
	for i := range c.Auth.Tokens {
		t := &c.Auth.Tokens[i]
		if t.Token == "" && t.TokenEnv != "" {
			t.Token = os.Getenv(t.TokenEnv)
			if t.Token == "" {
				return fmt.Errorf("auth token env %s is empty", t.TokenEnv)
			}
		}
	}
	return nil
}

func (c *Config) Validate() error {
	if c.Server.Addr == "" {
		return fmt.Errorf("server.addr is required")
	}
	if c.Server.MaxBodyBytes <= 0 {
		return fmt.Errorf("server.max_body_bytes must be positive")
	}
	if c.Model.ID == "" {
		return fmt.Errorf("model.id is required")
	}
	switch c.Model.Execution {
	case "auto", "native", "raw":
	default:
		return fmt.Errorf("model.execution must be auto, native, or raw")
	}
	if c.Backend.BaseURL == "" {
		return fmt.Errorf("backend.base_url is required")
	}
	if err := security.ValidateBackendURL(c.Backend.BaseURL, c.Security.AllowedBackendHosts); err != nil {
		return err
	}
	switch c.Reliability.Mode {
	case "strict", "strict_full":
	default:
		return fmt.Errorf("reliability.mode must be strict, strict_full, or fast")
	}
	if c.Reliability.MaxBufferBytes <= 0 || c.Reliability.MaxToolCalls <= 0 || c.Reliability.MaxJSONDepth <= 0 {
		return fmt.Errorf("reliability limits must be positive")
	}
	if c.Auth.Required && len(c.Auth.Tokens) == 0 {
		return fmt.Errorf("auth.required is true but no tokens are configured")
	}
	if c.Sessions.Enabled && c.Sessions.SQLitePath == "" {
		return fmt.Errorf("sessions.sqlite_path is required when sessions are enabled")
	}
	if c.Security.AllowPromptPersistence {
		return fmt.Errorf("prompt persistence is not implemented in Phase 1; refusing unsafe configuration")
	}
	return nil
}

// Tokens resolves static tokens for the authenticator.
func (c *Config) Tokens() []security.StaticToken {
	out := make([]security.StaticToken, 0, len(c.Auth.Tokens))
	for _, t := range c.Auth.Tokens {
		out = append(out, security.StaticToken{Token: strings.TrimSpace(t.Token), ID: t.ID, Tenant: t.Tenant, Tools: t.Tools})
	}
	return out
}

// BackendCaps maps config to backend capabilities.
func (c *Config) BackendCaps() backend.Capabilities {
	b := c.Backend.Capabilities
	return backend.Capabilities{
		NativeToolParsing: b.NativeToolParsing,
		StructuredOutput:  b.StructuredOutput,
		RawCompletion:     b.RawCompletion,
		Usage:             b.Usage,
		Cancellation:      b.Cancellation,
	}
}
