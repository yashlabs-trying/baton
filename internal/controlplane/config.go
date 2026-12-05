// Package controlplane loads and validates gateway configuration, then wires
// the runtime together.
package controlplane

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/reliability"
	"github.com/yashlabs-opensource/baton/internal/schemaintel"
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
	Context     ContextConfig     `yaml:"context"`
	Telemetry   TelemetryConfig   `yaml:"telemetry"`
	Providers   []ProviderConfig  `yaml:"providers"`
	Routes      []RouteConfig     `yaml:"routes"`

	SchemaIntelligence SchemaIntelligenceConfig `yaml:"schema_intelligence"`
	ToolCatalog        ToolCatalogConfig        `yaml:"tool_catalog"`
	Generation         GenerationConfig         `yaml:"generation"`
}

// GenerationConfig governs explicit structured-output contracts
// (response_format json_object / json_schema).
//
// Baton never invents a constraint: native guided decoding happens only when
// the client sends response_format and the backend declares
// structured_output. Runtime is the operator-declared backend runtime family;
// Baton cannot observe it on the wire, and it applies only to the primary
// backend block (backend.name), never to routed providers. "vllm-0.10" enables the known vLLM
// 0.10.x interaction rule (one guided-decoding constraint per request, and a
// tool-derived schema overrides response_format). Validation checks the final
// content against the client's original schema: off, observe (header and
// metric only, the default) or enforce (non-stream and buffered-stream
// violations become response_format_violation errors; never regenerated).
type GenerationConfig struct {
	Runtime    string `yaml:"runtime"`
	Validation string `yaml:"response_format_validation"`
}

// ToolCatalogConfig is the explicitly authorized, off-by-default large-catalog
// shortlist policy. It changes only the model-facing tool list; validation uses
// the original catalog.
type ToolCatalogConfig struct {
	Mode     string   `yaml:"mode"` // off|experimental
	MinTools int      `yaml:"min_tools"`
	K        int      `yaml:"k"`
	Core     []string `yaml:"core"`
}

// SchemaIntelligenceConfig controls Model-Aware Schema Intelligence (MASI).
// Off by default. "experimental" applies exactly one registered profile, and
// only when the operator-declared runtime matches that profile's evidenced
// runtime field for field. Baton cannot observe most of these fields on the
// wire, so the declaration is the operator's responsibility.
type SchemaIntelligenceConfig struct {
	Mode    string                    `yaml:"mode"` // off|experimental (auto is reserved)
	Profile string                    `yaml:"profile"`
	Runtime SchemaIntelligenceRuntime `yaml:"runtime"`
}

type SchemaIntelligenceRuntime struct {
	Backend        string `yaml:"backend"`
	BackendVersion string `yaml:"backend_version"`
	ToolParser     string `yaml:"tool_parser"`
	// ModelRevision is recorded for audit only; the Phase 9 evidence did not
	// pin a weights revision, so it cannot be matched yet.
	ModelRevision string `yaml:"model_revision"`
}

// ProviderConfig declares one compiled compatibility provider. Credentials are
// resolved from the environment or config; clients can never supply them or
// override the upstream URL.
type ProviderConfig struct {
	Name             string `yaml:"name"`
	Provider         string `yaml:"provider"` // compat catalog name; defaults to name
	BaseURL          string `yaml:"base_url"`
	APIKey           string `yaml:"api_key"`
	APIKeyEnv        string `yaml:"api_key_env"`
	UpstreamModel    string `yaml:"upstream_model"`
	Region           string `yaml:"region"`
	Project          string `yaml:"project"`
	APIVersion       string `yaml:"api_version"`
	AccessKeyID      string `yaml:"access_key_id"`
	SecretAccessKey  string `yaml:"secret_access_key"`
	SessionToken     string `yaml:"session_token"`
	AccessKeyEnv     string `yaml:"access_key_env"`
	SecretKeyEnv     string `yaml:"secret_key_env"`
	SessionTokenEnv  string `yaml:"session_token_env"`
	CapabilityPolicy string `yaml:"capability_policy"` // allow_unknown|strict
	// SchemaRelaxation: "" or "none" (exact tool-schema translations only)
	// or "closed_objects" (also drop additionalProperties:false from the
	// generation schema; the gateway still enforces it on every call).
	SchemaRelaxation string `yaml:"schema_relaxation"`
	// Tenants scopes credentials to authenticated tenant ids. When any tenant
	// is configured, an unlisted tenant is rejected rather than falling back.
	Tenants map[string]TenantProviderConfig `yaml:"tenants"`
}

// TenantProviderConfig overrides credentials for one tenant.
type TenantProviderConfig struct {
	APIKey          string `yaml:"api_key"`
	APIKeyEnv       string `yaml:"api_key_env"`
	BaseURL         string `yaml:"base_url"`
	Region          string `yaml:"region"`
	Project         string `yaml:"project"`
	APIVersion      string `yaml:"api_version"`
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	SessionToken    string `yaml:"session_token"`
	AccessKeyEnv    string `yaml:"access_key_env"`
	SecretKeyEnv    string `yaml:"secret_key_env"`
	SessionTokenEnv string `yaml:"session_token_env"`
}

// RouteConfig maps a client-visible model name to a provider. UpstreamModel
// overrides the provider default for that route.
type RouteConfig struct {
	Model         string `yaml:"model"`
	Provider      string `yaml:"provider"`
	UpstreamModel string `yaml:"upstream_model"`
}

// ContextConfig controls context-pressure signalling. Only observation is
// implemented: without a tokenizer Baton cannot establish a reliable lower
// bound on token count, so it must not reject early.
type ContextConfig struct {
	Mode string `yaml:"mode"` // off|observe
	// TrackSessions bounds the per-session state used for incremental token
	// estimates, prefix-stability signals and replica stickiness (about
	// 120 bytes per session). Zero uses 4096.
	TrackSessions  int           `yaml:"track_sessions"`
	SessionIdleTTL time.Duration `yaml:"session_idle_ttl"`
}

type MemoryAdmissionConfig struct {
	BudgetBytes int64         `yaml:"budget_bytes"`
	CostFactor  int64         `yaml:"cost_factor"` // default 4
	MaxWait     time.Duration `yaml:"max_wait"`    // default 2s
	MaxWaiters  int           `yaml:"max_waiters"` // default 128
	// MaxBypass bounds how often a fitting request may overtake a queue
	// head that does not fit (default 32; -1 = strict FIFO). Bypass also
	// stops once the head has waited max_wait/2.
	MaxBypass int `yaml:"max_bypass"`
	// MaxTenantWaiters bounds the queue slots one tenant may hold
	// (default 0 = unlimited).
	MaxTenantWaiters int `yaml:"max_tenant_waiters"`
}

type ServerConfig struct {
	Addr         string `yaml:"addr"`
	MaxBodyBytes int64  `yaml:"max_body_bytes"`
	// MaxInflightBodyBytes bounds the request-body bytes held by all
	// in-flight requests together. A request whose body would exceed the
	// budget is refused with 503 overloaded. Bodies up to 64 KiB are not
	// counted, so small requests are never starved by large ones. Zero
	// disables the budget (max_concurrent x max_body_bytes still bounds it).
	MaxInflightBodyBytes int64 `yaml:"max_inflight_body_bytes"`
	// MemoryAdmission (Phase 13.5) bounds estimated request memory (body x
	// cost_factor) instead of body bytes, reserving before the body is read
	// and queueing briefly (max_wait, at most max_waiters) instead of
	// rejecting at once. Bodies up to 64 KiB are exempt. Mutually exclusive
	// with max_inflight_body_bytes. budget_bytes 0 disables it.
	MemoryAdmission   MemoryAdmissionConfig `yaml:"memory_admission"`
	ReadHeaderTimeout time.Duration         `yaml:"read_header_timeout"`
	ReadTimeout       time.Duration         `yaml:"read_timeout"`
	// WriteTimeout bounds the whole response including streamed bodies. It is
	// disabled by default because agent turns can legitimately stream for
	// minutes; set it only for non-streaming deployments.
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	// RequestTimeout bounds one client request end to end. Zero disables it;
	// backend.timeout still bounds the upstream header wait.
	RequestTimeout time.Duration `yaml:"request_timeout"`
	MaxHeaderBytes int           `yaml:"max_header_bytes"`
	ProfilesDir    string        `yaml:"profiles_dir"`
	TLSCertFile    string        `yaml:"tls_cert_file"`
	TLSKeyFile     string        `yaml:"tls_key_file"`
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
	Name             string        `yaml:"name"`
	Type             string        `yaml:"type"`
	BaseURL          string        `yaml:"base_url"`
	APIKey           string        `yaml:"api_key"`
	APIKeyEnv        string        `yaml:"api_key_env"`
	Model            string        `yaml:"model"`
	Timeout          time.Duration `yaml:"timeout"`
	MaxResponseBytes int64         `yaml:"max_response_bytes"`
	// MaxRetries applies only to failures before upstream response headers are
	// received. It never retries after any byte has been streamed to the client.
	MaxRetries   int           `yaml:"max_retries"`
	RetryBackoff time.Duration `yaml:"retry_backoff"`
	// IdleConnTimeout closes pooled upstream connections idle this long.
	// Set it below the upstream's keep-alive timeout (vLLM/SGLang/uvicorn
	// default 5s) minus the round trip to avoid the keep-alive close race.
	// 0 means 4s when every upstream is a self-hosted runtime (vllm,
	// sglang, llamacpp, tgi, lmdeploy) and 90s otherwise.
	IdleConnTimeout time.Duration `yaml:"idle_conn_timeout"`
	// ConnectionReplay governs replay of requests lost to the keep-alive
	// close race (written on a reused connection that the upstream closed
	// before any response byte).
	ConnectionReplay ConnectionReplayConfig `yaml:"connection_replay"`
	// RetryUnknownDispatch lets max_retries also repeat requests whose
	// dispatch status is unknown (fully written, no response byte, not a
	// stale race). Off by default: they may already be running upstream.
	RetryUnknownDispatch bool                      `yaml:"retry_unknown_dispatch"`
	Capabilities         BackendCapabilitiesConfig `yaml:"capabilities"`
	// Replicas lists interchangeable servers for the default model. When
	// set, base_url must be empty. Every replica must run the same model,
	// weights, chat template, parser and engine version: the pool only
	// chooses where a request runs, never what runs.
	Replicas []ReplicaConfig `yaml:"replicas"`
	Routing  RoutingConfig   `yaml:"routing"`
	// CacheIsolation scopes backend prefix-cache reuse to the authenticated
	// tenant. "tenant" adds a per-tenant vLLM cache_salt to every request.
	CacheIsolation CacheIsolationConfig `yaml:"cache_isolation"`
}

type ReplicaConfig struct {
	Name    string `yaml:"name"`
	BaseURL string `yaml:"base_url"`
}

// RoutingConfig selects how a request is placed among replicas.
type RoutingConfig struct {
	Policy string `yaml:"policy"` // cache_load (default)|session|least_loaded|round_robin
	// SwitchMarginTokens is cache_load hysteresis: another replica must be
	// cheaper than the affinity target by more than this many estimated
	// tokens of work before a session moves.
	SwitchMarginTokens int64         `yaml:"switch_margin_tokens"`
	Cooldown           time.Duration `yaml:"cooldown"`
	// WarmHorizon bounds how long placement knowledge counts as cache
	// evidence (confidence decays linearly to zero over it). Default 10m.
	WarmHorizon time.Duration `yaml:"warm_horizon"`
	// Telemetry polls each replica's Prometheus endpoint on a fixed period
	// (never per request) for queue depth, KV utilisation and restarts.
	Telemetry RoutingTelemetryConfig `yaml:"telemetry"`
}

type RoutingTelemetryConfig struct {
	Enabled    bool          `yaml:"enabled"`
	Interval   time.Duration `yaml:"interval"`    // default 2s
	Path       string        `yaml:"path"`        // default /metrics
	StaleAfter time.Duration `yaml:"stale_after"` // default 3 x interval
}

type CacheIsolationConfig struct {
	Mode string `yaml:"mode"` // off (default)|tenant
	// KeyEnv names the environment variable holding the salt-derivation
	// secret. It must be stable across restarts and gateway instances, or
	// every restart would discard all reusable cache.
	KeyEnv string `yaml:"key_env"`
}

// HasDefaultBackend reports whether a default (non-universal) backend is
// configured, as one base_url or a replica list.
func (b BackendConfig) HasDefaultBackend() bool {
	return b.BaseURL != "" || len(b.Replicas) > 0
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
	// InvalidOutput decides what happens when the model's tool calls fail
	// validation (undeclared tool, schema violation, unparseable arguments):
	// deliver (default: return the model's calls unchanged, flagged in
	// X-Baton-Invalid-Output and the log, so the agent can recover as it
	// would against the backend directly), reject (HTTP 422
	// invalid_model_output) or regenerate (bounded regeneration, then
	// reject; requires regeneration.enabled). Empty means regenerate when
	// regeneration.enabled is true and deliver otherwise. Calls that break a
	// client contract (tool_choice, parallel_tool_calls, size limits) or name
	// a tool the credential may not use are never delivered.
	InvalidOutput         string                   `yaml:"invalid_output"`
	NativeContentRecovery bool                     `yaml:"native_content_recovery"`
	Repair                RepairConfig             `yaml:"repair"`
	Budgets               BudgetsConfig            `yaml:"budgets"`
	ToolArgumentRepair    ToolArgumentRepairConfig `yaml:"tool_argument_repair"`
	SchemaCoercion        SchemaCoercionConfig     `yaml:"schema_coercion"`
	// SchemaCacheEntries and SchemaCacheBytes bound the per-tenant cache of
	// compiled tool schemas (entries, and total raw schema bytes held).
	// Either set to 0 disables the cache.
	SchemaCacheEntries int   `yaml:"schema_cache_entries"`
	SchemaCacheBytes   int64 `yaml:"schema_cache_bytes"`
	// NullableDialect fixes how "nullable" (an OpenAPI 3.0 keyword that JSON
	// Schema does not define) is interpreted in tool schemas: json_schema
	// (default; an annotation, null only if "type" allows it) or openapi
	// (nullable: true adds null to the declared types). Provider schema
	// translation follows the same choice.
	NullableDialect string `yaml:"nullable_dialect"`
}

// ToolArgumentRepairConfig enables the narrow, opt-in correction for models
// that emit literal backslash-n inside allowlisted tool argument fields.
type ToolArgumentRepairConfig struct {
	Enabled bool     `yaml:"enabled"`
	Tools   []string `yaml:"tools"`
	Fields  []string `yaml:"fields"`
	// PathField and Extensions optionally restrict the correction to target
	// files with these extensions (e.g. [".py", ".js"]), read from the
	// sibling PathField argument (default "path").
	PathField  string   `yaml:"path_field"`
	Extensions []string `yaml:"extensions"`
}

// SchemaCoercionConfig enables R3: lossless, schema-guided fixes for tool
// arguments that parse as JSON but fail the tool schema on type or enum
// (for example "10" for an integer or "Celsius" for "celsius"). A coerced
// call is delivered only if it then passes the original schema with zero
// violations. Tools empty means every tool; DisableKinds switches off
// individual coercion kinds.
type SchemaCoercionConfig struct {
	Enabled      bool     `yaml:"enabled"`
	Tools        []string `yaml:"tools"`
	DisableKinds []string `yaml:"disable_kinds"`
}

func (s SchemaCoercionConfig) validate() error {
	if !s.Enabled {
		return nil
	}
	for i, t := range s.Tools {
		if strings.TrimSpace(t) == "" {
			return fmt.Errorf("reliability.schema_coercion.tools[%d] is empty", i)
		}
	}
	known := map[string]bool{}
	for _, k := range reliability.CoercionKinds {
		known[k] = true
	}
	for i, k := range s.DisableKinds {
		if !known[k] {
			return fmt.Errorf("reliability.schema_coercion.disable_kinds[%d]: unknown kind %q (known: %s)", i, k, strings.Join(reliability.CoercionKinds, ", "))
		}
	}
	return nil
}

// BudgetsConfig bounds agent-session resource use. It is disabled by default
// so the transparent gateway path stays unchanged. Limits are explicit and are
// enforced before a turn starts, never by rewriting a model response.
type BudgetsConfig struct {
	Enabled            bool          `yaml:"enabled"`
	MaxTurns           int           `yaml:"max_turns"`
	MaxDuration        time.Duration `yaml:"max_duration"`
	MaxTotalTokens     int           `yaml:"max_total_tokens"`
	MaxRepeatedCalls   int           `yaml:"max_repeated_calls"`
	MaxTrackedSessions int           `yaml:"max_tracked_sessions"`
	IdleTTL            time.Duration `yaml:"idle_ttl"`
}

// EffectiveInvalidOutput resolves the invalid-output policy.
func (r ReliabilityConfig) EffectiveInvalidOutput() string {
	if r.InvalidOutput != "" {
		return r.InvalidOutput
	}
	if r.Regeneration.Enabled {
		return "regenerate"
	}
	return "deliver"
}

type RegenerationConfig struct {
	Enabled     bool `yaml:"enabled"`
	MaxAttempts int  `yaml:"max_attempts"`
	// SuppressIneffective stops a regeneration when the model repeated an
	// identical invalid output, or (only on an attested deterministic
	// runtime, see DeterministicRuntime) when the regenerated request would
	// be identical to one already sent (default true; applies only when
	// regeneration is enabled).
	SuppressIneffective bool `yaml:"suppress_ineffective"`
	// DeterministicRuntime is the operator's attestation that the backend
	// produces the same output for the same request regardless of batching
	// (vLLM VLLM_BATCH_INVARIANT=1, SGLang --enable-deterministic-inference).
	// Temperature 0, top_k 1 or a seed alone do not make a batched server
	// deterministic, so without it an identical regeneration is allowed and
	// only an observed identical failure suppresses the next one.
	DeterministicRuntime bool `yaml:"deterministic_runtime"`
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
	// AllowedUnknownRequestFields is a deployment allowlist of harmless
	// top-level OpenAI Chat fields that the typed decoder may ignore and the
	// same-protocol path may forward. It is never client controlled. Sensitive
	// or routing fields are rejected at config load.
	AllowedUnknownRequestFields []string `yaml:"allowed_unknown_fields"`
	ToolAllowlist               []string `yaml:"tool_allowlist"`
	MaxToolSchemaBytes          int      `yaml:"max_tool_schema_bytes"`
	AllowPromptPersistence      bool     `yaml:"allow_prompt_persistence"`
}

type SessionConfig struct {
	Enabled bool `yaml:"enabled"`
	// JournalPath optionally appends one JSONL record per turn (hashes and
	// counts only). Empty keeps session state in memory only.
	JournalPath string `yaml:"journal_path"`
	// JournalMaxBytes caps the journal (default 256 MiB). When reached, the
	// journal stops (logged once, metric baton_session_journal_stopped_total)
	// and in-memory session state continues. Rotate with copy-truncate.
	JournalMaxBytes int64 `yaml:"journal_max_bytes"`
	// SQLitePath is the removed pre-Apex SQLite store. It is still parsed so
	// that existing configs fail with a migration message instead of an
	// unknown-field error; any non-empty value is rejected.
	SQLitePath    string `yaml:"sqlite_path"`
	InferSessions bool   `yaml:"infer_sessions"`
	HashKeyEnv    string `yaml:"hash_key_env"`
	// IdentityHeaders lists additional request headers that carry a client
	// session identifier, checked in order after X-Baton-Session-Id and
	// metadata.session_id. Values are tenant-scoped exactly like the Baton
	// header. Empty by default.
	IdentityHeaders []string `yaml:"identity_headers"`
	// AgentHeaders appends the session headers that common agents already
	// send (AgentSessionHeaders) to IdentityHeaders.
	AgentHeaders bool `yaml:"agent_headers"`
}

// AgentSessionHeaders are documented per-session identifiers sent by agent
// clients without any client change: Claude Code (X-Claude-Code-Session-Id),
// Codex (session-id) and OpenCode (X-Session-Id).
var AgentSessionHeaders = []string{"X-Claude-Code-Session-Id", "Session-Id", "X-Session-Id"}

// SessionHeaders returns the configured identity headers, agent headers
// appended, de-duplicated case-insensitively, in precedence order.
func (s SessionConfig) SessionHeaders() []string {
	var out []string
	seen := map[string]bool{}
	add := func(h string) {
		k := strings.ToLower(strings.TrimSpace(h))
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, strings.TrimSpace(h))
	}
	for _, h := range s.IdentityHeaders {
		add(h)
	}
	if s.AgentHeaders {
		for _, h := range AgentSessionHeaders {
			add(h)
		}
	}
	return out
}

// ConnectionReplayConfig bounds stale-connection replays. Mode is "off"
// (default) or "stale_only" (opt-in: may duplicate inference when an upstream
// closes right after accepting a request). Max is at most 3 and defaults to 1;
// Window (default 1s) is the longest write-to-close delay still treated as
// the keep-alive race.
type ConnectionReplayConfig struct {
	Mode   string        `yaml:"mode"`
	Max    int           `yaml:"max"`
	Window time.Duration `yaml:"window"`
}

type TelemetryConfig struct {
	LogLevel string `yaml:"log_level"`
	Metrics  bool   `yaml:"metrics"`
	// TransportTrace logs one content-free record per physical upstream
	// attempt (connection reuse, idle age, write/first-byte timing, dispatch
	// status). Diagnostic only; off by default.
	TransportTrace bool   `yaml:"transport_trace"`
	OTLPEndpoint   string `yaml:"otlp_endpoint"`
	ServiceName    string `yaml:"service_name"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Addr: ":8080", MaxBodyBytes: 8 << 20,
			ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
			IdleTimeout: 120 * time.Second, ShutdownTimeout: 15 * time.Second,
			MaxHeaderBytes: 32 << 10,
			ProfilesDir:    "profiles/models",
		},
		Model: ModelConfig{Execution: "auto"},
		Backend: BackendConfig{
			Name: "vllm", Type: "openai", Timeout: 10 * time.Minute,
			MaxResponseBytes: 32 << 20, RetryBackoff: 200 * time.Millisecond,
			Capabilities: BackendCapabilitiesConfig{
				NativeToolParsing: true, StructuredOutput: true, RawCompletion: true,
				Usage: true, Cancellation: true,
			},
		},
		Reliability: ReliabilityConfig{
			SchemaCacheEntries: 512, SchemaCacheBytes: 2 << 20,
			Mode: "strict", MaxBufferBytes: 8 << 20, MaxToolCalls: 32,
			MaxJSONDepth: 64, MaxTools: 128,
			Regeneration: RegenerationConfig{Enabled: false, MaxAttempts: 0, SuppressIneffective: true},
			Repair:       RepairConfig{EscapeControlChars: true, RemoveTrailingComma: true, CloseContainers: true, MaxClosers: 8},
			Budgets:      BudgetsConfig{MaxTrackedSessions: 4096, IdleTTL: time.Hour},
		},
		Security:   SecurityConfig{MaxConcurrent: 64, MaxConcurrentPerTenant: 16, RateLimitRPS: 50, RateLimitBurst: 100, MaxToolSchemaBytes: 512 << 10},
		Sessions:   SessionConfig{Enabled: true, InferSessions: false},
		Generation: GenerationConfig{Validation: "observe"},
		Context:    ContextConfig{Mode: "off"},
		Telemetry:  TelemetryConfig{LogLevel: "info", Metrics: true, ServiceName: "baton"},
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
	cfg.applyTransportDefaults()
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

// selfHostedIdleConnTimeout is the pooled-connection idle bound used for
// self-hosted inference runtimes when none is configured. vLLM, SGLang and
// other uvicorn/httplib servers close idle keep-alive connections after 5s;
// a pool that keeps them longer writes requests onto connections the server
// is closing and returns 502 dispatched_unknown (Operation Ascension
// repro502 S3: 182/960 bursty requests failed with the previous 90s default,
// 0/960 with 4s).
const selfHostedIdleConnTimeout = 4 * time.Second

var selfHostedRuntimes = map[string]bool{
	"vllm": true, "sglang": true, "llamacpp": true, "llama.cpp": true, "llama-cpp": true,
	"tgi": true, "lmdeploy": true, "mock": true,
}

// applyTransportDefaults fills transport settings whose safe value depends
// on the backend runtime. Explicit configuration always wins.
//
// All upstreams share one connection pool, so the idle bound is global. The
// 4s default applies only when every configured upstream is a self-hosted
// runtime: a hosted provider (TLS, keep-alive of a minute or more) would pay
// a new handshake after every 4s pause for no benefit. Mixed deployments
// keep the 90s transport default; set idle_conn_timeout explicitly, or
// enable connection_replay stale_only, there.
func (c *Config) applyTransportDefaults() {
	if c.Backend.IdleConnTimeout != 0 || !isSelfHosted(c.Backend.Name) {
		return
	}
	for _, p := range c.Providers {
		name := p.Provider
		if name == "" {
			name = p.Name
		}
		if !isSelfHosted(name) {
			return
		}
	}
	c.Backend.IdleConnTimeout = selfHostedIdleConnTimeout
}

func isSelfHosted(name string) bool {
	return selfHostedRuntimes[strings.ToLower(strings.TrimSpace(name))]
}

func (c *Config) applyEnv() error {
	if c.Backend.APIKey == "" && c.Backend.APIKeyEnv != "" {
		// An unset backend key is allowed: local inference servers commonly
		// run without authentication. The gateway simply omits the header.
		c.Backend.APIKey = os.Getenv(c.Backend.APIKeyEnv)
	}
	for i := range c.Providers {
		p := &c.Providers[i]
		if p.APIKey == "" && p.APIKeyEnv != "" {
			p.APIKey = os.Getenv(p.APIKeyEnv)
		}
		if p.AccessKeyID == "" && p.AccessKeyEnv != "" {
			p.AccessKeyID = os.Getenv(p.AccessKeyEnv)
		}
		if p.SecretAccessKey == "" && p.SecretKeyEnv != "" {
			p.SecretAccessKey = os.Getenv(p.SecretKeyEnv)
		}
		if p.SessionToken == "" && p.SessionTokenEnv != "" {
			p.SessionToken = os.Getenv(p.SessionTokenEnv)
		}
		for name, t := range p.Tenants {
			if t.APIKey == "" && t.APIKeyEnv != "" {
				t.APIKey = os.Getenv(t.APIKeyEnv)
			}
			if t.AccessKeyID == "" && t.AccessKeyEnv != "" {
				t.AccessKeyID = os.Getenv(t.AccessKeyEnv)
			}
			if t.SecretAccessKey == "" && t.SecretKeyEnv != "" {
				t.SecretAccessKey = os.Getenv(t.SecretKeyEnv)
			}
			if t.SessionToken == "" && t.SessionTokenEnv != "" {
				t.SessionToken = os.Getenv(t.SessionTokenEnv)
			}
			p.Tenants[name] = t
		}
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
	if ma := c.Server.MemoryAdmission; ma.BudgetBytes < 0 || ma.CostFactor < 0 || ma.MaxWait < 0 || ma.MaxWaiters < 0 {
		return fmt.Errorf("server.memory_admission values must not be negative")
	} else if ma.BudgetBytes > 0 && c.Server.MaxInflightBodyBytes > 0 {
		return fmt.Errorf("server.memory_admission and server.max_inflight_body_bytes are mutually exclusive")
	} else if ma.BudgetBytes > 0 && ma.BudgetBytes < c.Server.MaxBodyBytes {
		return fmt.Errorf("server.memory_admission.budget_bytes must be at least server.max_body_bytes")
	}
	if c.Server.MaxInflightBodyBytes < 0 {
		return fmt.Errorf("server.max_inflight_body_bytes must not be negative")
	}
	if c.Server.MaxInflightBodyBytes > 0 && c.Server.MaxInflightBodyBytes < c.Server.MaxBodyBytes {
		return fmt.Errorf("server.max_inflight_body_bytes must be at least server.max_body_bytes")
	}
	if c.Server.MaxHeaderBytes <= 0 {
		return fmt.Errorf("server.max_header_bytes must be positive")
	}
	if c.Server.ReadHeaderTimeout <= 0 {
		return fmt.Errorf("server.read_header_timeout must be positive")
	}
	if c.Server.ReadTimeout < 0 || c.Server.WriteTimeout < 0 || c.Server.RequestTimeout < 0 || c.Server.IdleTimeout < 0 || c.Server.ShutdownTimeout < 0 {
		return fmt.Errorf("server timeouts must not be negative")
	}
	if (c.Server.TLSCertFile == "") != (c.Server.TLSKeyFile == "") {
		return fmt.Errorf("server.tls_cert_file and server.tls_key_file must be set together")
	}
	if err := validateLogLevel(c.Telemetry.LogLevel); err != nil {
		return err
	}
	if c.Telemetry.OTLPEndpoint != "" {
		u, err := url.Parse(c.Telemetry.OTLPEndpoint)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("telemetry.otlp_endpoint must be an absolute http(s) URL")
		}
	}
	if c.Model.ID == "" {
		return fmt.Errorf("model.id is required")
	}
	switch c.Model.Execution {
	case "auto", "native", "raw":
	default:
		return fmt.Errorf("model.execution must be auto, native, or raw")
	}
	useUniversal := len(c.Providers) > 0 || len(c.Routes) > 0
	if !c.Backend.HasDefaultBackend() && !useUniversal {
		return fmt.Errorf("backend.base_url is required when no providers are configured")
	}
	if c.Backend.BaseURL != "" && len(c.Backend.Replicas) > 0 {
		return fmt.Errorf("backend: set either base_url or replicas, not both")
	}
	if c.Backend.HasDefaultBackend() {
		switch c.Backend.Type {
		case "openai", "":
		default:
			return fmt.Errorf("backend.type %q is not supported; only openai-compatible servers are implemented", c.Backend.Type)
		}
		if c.Backend.BaseURL != "" {
			if err := security.ValidateBackendURL(c.Backend.BaseURL, c.Security.AllowedBackendHosts); err != nil {
				return err
			}
		}
	}
	if err := c.Backend.validateReplicas(c.Security.AllowedBackendHosts); err != nil {
		return err
	}
	if c.Backend.Timeout <= 0 {
		return fmt.Errorf("backend.timeout must be positive")
	}
	if c.Backend.MaxResponseBytes <= 0 {
		return fmt.Errorf("backend.max_response_bytes must be positive")
	}
	if c.Backend.MaxRetries < 0 || c.Backend.MaxRetries > 5 {
		return fmt.Errorf("backend.max_retries must be between 0 and 5")
	}
	if c.Backend.RetryBackoff < 0 {
		return fmt.Errorf("backend.retry_backoff must not be negative")
	}
	if c.Backend.IdleConnTimeout < 0 || c.Backend.IdleConnTimeout > time.Hour {
		return fmt.Errorf("backend.idle_conn_timeout must be between 0 and 1h")
	}
	switch c.Backend.ConnectionReplay.Mode {
	case "", "stale_only", "off":
	default:
		return fmt.Errorf("backend.connection_replay.mode must be stale_only or off")
	}
	if c.Backend.ConnectionReplay.Max < 0 || c.Backend.ConnectionReplay.Max > 3 {
		return fmt.Errorf("backend.connection_replay.max must be between 0 and 3")
	}
	if c.Backend.ConnectionReplay.Window < 0 || c.Backend.ConnectionReplay.Window > 10*time.Second {
		return fmt.Errorf("backend.connection_replay.window must be between 0 and 10s")
	}
	if c.Model.Execution == "native" && c.Backend.HasDefaultBackend() && !c.Backend.Capabilities.NativeToolParsing {
		return fmt.Errorf("model.execution=native requires backend.capabilities.native_tool_parsing")
	}
	if c.Model.Execution == "raw" && c.Backend.HasDefaultBackend() && !c.Backend.Capabilities.RawCompletion {
		return fmt.Errorf("model.execution=raw requires backend.capabilities.raw_completion")
	}
	if err := c.validateProviders(); err != nil {
		return err
	}
	for i, h := range c.Security.AllowedBackendHosts {
		if strings.TrimSpace(h) == "" {
			return fmt.Errorf("security.allowed_backend_hosts[%d] is empty", i)
		}
	}
	switch c.Reliability.Mode {
	case "strict", "strict_full":
	default:
		return fmt.Errorf("reliability.mode must be strict or strict_full")
	}
	switch c.Reliability.NullableDialect {
	case "", "json_schema", "openapi":
	default:
		return fmt.Errorf("reliability.nullable_dialect must be json_schema or openapi")
	}
	if c.Reliability.SchemaCacheEntries < 0 || c.Reliability.SchemaCacheBytes < 0 {
		return fmt.Errorf("reliability.schema_cache_entries and schema_cache_bytes must not be negative")
	}
	if c.Reliability.MaxBufferBytes <= 0 || c.Reliability.MaxToolCalls <= 0 || c.Reliability.MaxJSONDepth <= 0 {
		return fmt.Errorf("reliability limits must be positive")
	}
	// Catalogs above 1024 tools are only useful with the authorized
	// shortlist: the model sees at most k+core tools while every original
	// schema is still compiled and kept for authorization and validation.
	maxTools := 1024
	if c.ToolCatalog.Mode == "experimental" {
		maxTools = 8192
	}
	if c.Reliability.MaxToolCalls > 1024 || c.Reliability.MaxTools > maxTools {
		return fmt.Errorf("reliability.max_tool_calls must not exceed 1024 and reliability.max_tools must not exceed %d (8192 requires tool_catalog.mode=experimental)", maxTools)
	}
	switch c.Reliability.InvalidOutput {
	case "":
	case "deliver", "reject":
		if c.Reliability.Regeneration.Enabled {
			return fmt.Errorf("reliability.invalid_output: %s conflicts with reliability.regeneration.enabled; use invalid_output: regenerate", c.Reliability.InvalidOutput)
		}
	case "regenerate":
		if !c.Reliability.Regeneration.Enabled {
			return fmt.Errorf("reliability.invalid_output: regenerate requires reliability.regeneration.enabled")
		}
	default:
		return fmt.Errorf("reliability.invalid_output must be deliver, reject or regenerate")
	}
	if c.Reliability.Regeneration.MaxAttempts < 0 {
		return fmt.Errorf("reliability.regeneration.max_attempts must not be negative")
	}
	if c.Reliability.Regeneration.MaxAttempts > 3 {
		return fmt.Errorf("reliability.regeneration.max_attempts must not exceed 3")
	}
	// One request-wide budget: do not stack the gateway regeneration ladder on
	// top of transport retries. Choose one layer explicitly.
	if c.Reliability.Regeneration.Enabled && c.Backend.MaxRetries > 0 {
		return fmt.Errorf("reliability.regeneration and backend.max_retries are mutually exclusive; use one recovery budget")
	}
	if c.Reliability.Repair.MaxClosers < 0 {
		return fmt.Errorf("reliability.repair.max_closers must not be negative")
	}
	if err := c.Reliability.Budgets.validate(); err != nil {
		return err
	}
	if err := c.validateSchemaIntelligence(); err != nil {
		return err
	}
	if err := c.validateToolCatalog(); err != nil {
		return err
	}
	switch c.Generation.Runtime {
	case "", "vllm-0.10":
	default:
		return fmt.Errorf("generation.runtime must be empty or vllm-0.10")
	}
	switch c.Generation.Validation {
	case "", "off", "observe", "enforce":
	default:
		return fmt.Errorf("generation.response_format_validation must be off, observe or enforce")
	}
	if err := c.Reliability.SchemaCoercion.validate(); err != nil {
		return err
	}
	if r := c.Reliability.ToolArgumentRepair; r.Enabled {
		if len(r.Tools) == 0 || len(r.Fields) == 0 {
			return fmt.Errorf("reliability.tool_argument_repair requires explicit tools and fields")
		}
		for i, t := range r.Tools {
			if strings.TrimSpace(t) == "" {
				return fmt.Errorf("reliability.tool_argument_repair.tools[%d] is empty", i)
			}
		}
		for i, f := range r.Fields {
			if strings.TrimSpace(f) == "" {
				return fmt.Errorf("reliability.tool_argument_repair.fields[%d] is empty", i)
			}
		}
		for i, e := range r.Extensions {
			if !strings.HasPrefix(e, ".") || len(e) < 2 || strings.ContainsAny(e, `/\ `) {
				return fmt.Errorf("reliability.tool_argument_repair.extensions[%d] must look like \".py\"", i)
			}
		}
	}
	if c.Auth.Required && len(c.Auth.Tokens) == 0 {
		return fmt.Errorf("auth.required is true but no tokens are configured")
	}
	seen := map[string]bool{}
	for i, t := range c.Auth.Tokens {
		if t.Token == "" && t.TokenEnv == "" {
			return fmt.Errorf("auth.tokens[%d] needs token or token_env", i)
		}
		if t.Token != "" {
			if seen[t.Token] {
				return fmt.Errorf("auth.tokens[%d] duplicates another token", i)
			}
			seen[t.Token] = true
		}
		if t.Tenant != "" && len(t.Tenant) > 128 {
			return fmt.Errorf("auth.tokens[%d].tenant is too long", i)
		}
	}
	if c.Sessions.JournalMaxBytes != 0 && c.Sessions.JournalMaxBytes < 1<<20 {
		return fmt.Errorf("sessions.journal_max_bytes must be at least 1048576 (1 MiB) when set")
	}
	if c.Sessions.SQLitePath != "" {
		return fmt.Errorf("sessions.sqlite_path is no longer supported: session state is in memory; set sessions.journal_path for an optional JSONL turn journal")
	}
	if hs := c.Sessions.SessionHeaders(); len(hs) > 8 {
		return fmt.Errorf("sessions.identity_headers: at most 8 headers")
	} else {
		for _, h := range hs {
			if !validHeaderName(h) {
				return fmt.Errorf("sessions.identity_headers: invalid header name %q", h)
			}
			switch strings.ToLower(h) {
			case "authorization", "proxy-authorization", "cookie", "x-api-key", "api-key":
				return fmt.Errorf("sessions.identity_headers: credential header %q cannot be a session identity", h)
			}
		}
	}
	if c.Security.AllowPromptPersistence {
		return fmt.Errorf("prompt persistence is not implemented; refusing unsafe configuration")
	}
	if c.Security.MaxConcurrent <= 0 || c.Security.MaxConcurrentPerTenant <= 0 {
		return fmt.Errorf("security concurrency limits must be positive")
	}
	if c.Security.MaxConcurrentPerTenant > c.Security.MaxConcurrent {
		return fmt.Errorf("security.max_concurrent_per_tenant must not exceed security.max_concurrent")
	}
	if c.Security.RateLimitRPS < 0 || c.Security.RateLimitBurst < 0 {
		return fmt.Errorf("security rate limits must not be negative")
	}
	if c.Security.MaxToolSchemaBytes <= 0 {
		return fmt.Errorf("security.max_tool_schema_bytes must be positive")
	}
	if err := validateUnknownFieldAllowlist(c.Security.AllowedUnknownRequestFields); err != nil {
		return err
	}
	switch c.Backend.CacheIsolation.Mode {
	case "", "off":
	case "tenant":
		if !c.Backend.HasDefaultBackend() {
			return fmt.Errorf("backend.cache_isolation requires a default backend")
		}
		if c.Backend.CacheIsolation.KeyEnv == "" || len(os.Getenv(c.Backend.CacheIsolation.KeyEnv)) < 32 {
			return fmt.Errorf("backend.cache_isolation.key_env must name an environment variable holding at least 32 bytes")
		}
		for _, f := range c.Security.AllowedUnknownRequestFields {
			if strings.EqualFold(f, "cache_salt") {
				return fmt.Errorf("security.allowed_unknown_fields: cache_salt is gateway-owned when backend.cache_isolation is tenant")
			}
		}
	default:
		return fmt.Errorf("backend.cache_isolation.mode must be off or tenant")
	}
	switch c.Context.Mode {
	case "", "off", "observe":
	default:
		return fmt.Errorf("context.mode must be off or observe; early rejection requires a tokenizer and is not implemented")
	}
	if c.Context.TrackSessions < 0 || c.Context.TrackSessions > 1<<22 {
		return fmt.Errorf("context.track_sessions must be between 0 and %d", 1<<22)
	}
	return nil
}

func (b BackendConfig) validateReplicas(allowed []string) error {
	if len(b.Replicas) == 0 {
		if b.Routing != (RoutingConfig{}) {
			return fmt.Errorf("backend.routing requires backend.replicas")
		}
		return nil
	}
	if len(b.Replicas) > 64 {
		return fmt.Errorf("backend.replicas: at most 64")
	}
	seen := map[string]bool{}
	for i, r := range b.Replicas {
		if r.Name == "" || seen[r.Name] {
			return fmt.Errorf("backend.replicas[%d]: name must be unique and non-empty", i)
		}
		seen[r.Name] = true
		if err := security.ValidateBackendURL(r.BaseURL, allowed); err != nil {
			return fmt.Errorf("backend.replicas[%d]: %w", i, err)
		}
	}
	switch b.Routing.Policy {
	case "", "cache_load", "session", "least_loaded", "round_robin", "expected_completion":
	default:
		return fmt.Errorf("backend.routing.policy %q is not supported", b.Routing.Policy)
	}
	if b.Routing.SwitchMarginTokens < 0 || b.Routing.Cooldown < 0 || b.Routing.WarmHorizon < 0 ||
		b.Routing.Telemetry.Interval < 0 || b.Routing.Telemetry.StaleAfter < 0 {
		return fmt.Errorf("backend.routing: negative values are not allowed")
	}
	return nil
}

func (c *Config) validateProviders() error {
	names := map[string]bool{}
	for i, p := range c.Providers {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("providers[%d].name is required", i)
		}
		if names[p.Name] {
			return fmt.Errorf("providers[%d].name %q is duplicated", i, p.Name)
		}
		names[p.Name] = true
		if p.BaseURL != "" {
			if err := security.ValidateBackendURL(p.BaseURL, c.Security.AllowedBackendHosts); err != nil {
				return fmt.Errorf("providers[%d].base_url: %w", i, err)
			}
		}
		switch p.CapabilityPolicy {
		case "", "allow_unknown", "strict":
		default:
			return fmt.Errorf("providers[%d].capability_policy must be allow_unknown or strict", i)
		}
		switch p.SchemaRelaxation {
		case "", "none", "closed_objects":
		default:
			return fmt.Errorf("providers[%d].schema_relaxation must be none or closed_objects", i)
		}
		for tenant, tc := range p.Tenants {
			if strings.TrimSpace(tenant) == "" {
				return fmt.Errorf("providers[%d].tenants has an empty tenant id", i)
			}
			if tc.BaseURL != "" {
				if err := security.ValidateBackendURL(tc.BaseURL, c.Security.AllowedBackendHosts); err != nil {
					return fmt.Errorf("providers[%d].tenants[%s].base_url: %w", i, tenant, err)
				}
			}
		}
	}
	models := map[string]bool{}
	for i, r := range c.Routes {
		if strings.TrimSpace(r.Model) == "" {
			return fmt.Errorf("routes[%d].model is required", i)
		}
		if models[r.Model] {
			return fmt.Errorf("routes[%d].model %q is duplicated", i, r.Model)
		}
		models[r.Model] = true
		if !names[r.Provider] {
			return fmt.Errorf("routes[%d].provider %q is not declared under providers", i, r.Provider)
		}
	}
	return nil
}

func validateUnknownFieldAllowlist(fields []string) error {
	forbidden := map[string]bool{
		"model": true, "messages": true, "stream": true, "tools": true, "tool_choice": true,
		"base_url": true, "url": true, "endpoint": true, "api_key": true, "authorization": true,
		"token": true, "headers": true, "backend": true, "tenant": true, "budget": true,
		"retries": true, "timeout": true, "api_base": true, "provider": true,
	}
	for i, f := range fields {
		if strings.TrimSpace(f) != f || f == "" || len(f) > 64 {
			return fmt.Errorf("security.allowed_unknown_fields[%d] is invalid", i)
		}
		for _, r := range f {
			if !(r == '_' || r == '-' || r == '.' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
				return fmt.Errorf("security.allowed_unknown_fields[%d] contains an invalid character", i)
			}
		}
		if forbidden[strings.ToLower(f)] || strings.HasPrefix(strings.ToLower(f), "x-baton") {
			return fmt.Errorf("security.allowed_unknown_fields[%d] %q is not safe to allow", i, f)
		}
	}
	return nil
}

func validateLogLevel(level string) error {
	switch strings.ToLower(level) {
	case "", "debug", "info", "warn", "error":
		return nil
	}
	return fmt.Errorf("telemetry.log_level must be debug, info, warn, or error")
}

func (b BudgetsConfig) validate() error {
	if !b.Enabled {
		return nil
	}
	if b.MaxTurns < 0 || b.MaxTotalTokens < 0 || b.MaxRepeatedCalls < 0 || b.MaxDuration < 0 {
		return fmt.Errorf("reliability.budgets limits must not be negative")
	}
	if b.MaxTurns == 0 && b.MaxTotalTokens == 0 && b.MaxRepeatedCalls == 0 && b.MaxDuration == 0 {
		return fmt.Errorf("reliability.budgets is enabled but no limit is set")
	}
	if b.MaxTrackedSessions <= 0 {
		return fmt.Errorf("reliability.budgets.max_tracked_sessions must be positive")
	}
	if b.IdleTTL <= 0 {
		return fmt.Errorf("reliability.budgets.idle_ttl must be positive")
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
// StaleReplays maps connection_replay to the transport option (negative
// disables replay).
func (b BackendConfig) StaleReplays() int {
	if b.ConnectionReplay.Mode != "stale_only" {
		return -1 // off unless explicitly enabled
	}
	if b.ConnectionReplay.Max <= 0 {
		return 1
	}
	return b.ConnectionReplay.Max
}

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

// validateSchemaIntelligence rejects any MASI configuration the evidence does
// not cover. Experimental mode must name a registered profile, declare the
// exact runtime it was evidenced on, use the native single-model path, and
// keep other generation-affecting mechanisms off so the effect stays
// attributable and no extra inference is introduced.
func (c *Config) validateSchemaIntelligence() error {
	si := c.SchemaIntelligence
	switch si.Mode {
	case "", schemaintel.ModeOff:
		return nil
	case schemaintel.ModeAuto:
		return fmt.Errorf("schema_intelligence.mode auto is reserved: no profile has been promoted")
	case schemaintel.ModeExperimental, schemaintel.ModeRecover:
	default:
		return fmt.Errorf("schema_intelligence.mode must be off, experimental or recover")
	}
	p, ok := schemaintel.Lookup(si.Profile)
	if !ok {
		return fmt.Errorf("schema_intelligence.profile %q is not registered (known: %s)", si.Profile, strings.Join(schemaintel.IDs(), ", "))
	}
	rt := si.Runtime
	if rt.Backend != p.Runtime.Backend || rt.BackendVersion != p.Runtime.BackendVersion || rt.ToolParser != p.Runtime.ToolParser {
		return fmt.Errorf("schema_intelligence.runtime must declare backend=%s backend_version=%s tool_parser=%s for profile %s",
			p.Runtime.Backend, p.Runtime.BackendVersion, p.Runtime.ToolParser, p.ID)
	}
	if c.Model.ID != p.Runtime.ModelProfileID {
		return fmt.Errorf("schema_intelligence profile %s requires model.id %s", p.ID, p.Runtime.ModelProfileID)
	}
	if c.Model.Execution != "native" {
		return fmt.Errorf("schema_intelligence experimental mode requires model.execution native")
	}
	if c.Reliability.Regeneration.Enabled {
		return fmt.Errorf("schema_intelligence experimental mode requires reliability.regeneration.enabled=false")
	}
	if c.Reliability.ToolArgumentRepair.Enabled {
		return fmt.Errorf("schema_intelligence experimental mode requires reliability.tool_argument_repair.enabled=false")
	}
	return nil
}

func (c *Config) validateToolCatalog() error {
	tc := c.ToolCatalog
	switch tc.Mode {
	case "", "off":
		return nil
	case "experimental":
	default:
		return fmt.Errorf("tool_catalog.mode must be off or experimental")
	}
	if tc.MinTools < 20 {
		return fmt.Errorf("tool_catalog.min_tools must be at least 20")
	}
	if tc.K < 1 || tc.K > 32 {
		return fmt.Errorf("tool_catalog.k must be between 1 and 32")
	}
	if len(tc.Core) == 0 {
		return fmt.Errorf("tool_catalog.core must list mandatory tools")
	}
	seen := map[string]bool{}
	for _, n := range tc.Core {
		if strings.TrimSpace(n) == "" || seen[n] {
			return fmt.Errorf("tool_catalog.core contains an empty or duplicate name")
		}
		seen[n] = true
	}
	if c.SchemaIntelligence.Mode != "" && c.SchemaIntelligence.Mode != schemaintel.ModeOff {
		return fmt.Errorf("tool_catalog experimental mode is mutually exclusive with schema_intelligence")
	}
	return nil
}

// validHeaderName accepts RFC 7230 token characters only.
func validHeaderName(h string) bool {
	if h == "" || len(h) > 64 {
		return false
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return true
}
