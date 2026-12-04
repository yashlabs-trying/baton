package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/gateway"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/storage"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
	"github.com/yashlabs-opensource/baton/internal/version"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		configPath = flag.String("config", "configs/baton.yaml", "path to YAML config")
		addr       = flag.String("addr", "", "override server listen address")
		logLevel   = flag.String("log-level", "", "override log level (debug|info|warn|error)")
		showVer    = flag.Bool("version", false, "print version")
	)
	flag.Parse()
	if *showVer {
		fmt.Println("baton", version.String())
		return nil
	}

	cfg, err := controlplane.Load(*configPath)
	if err != nil {
		return err
	}
	if *addr != "" {
		cfg.Server.Addr = *addr
	}
	if *logLevel != "" {
		cfg.Telemetry.LogLevel = *logLevel
	}
	log := newLogger(cfg.Telemetry.LogLevel)
	startPprof(log)

	reg, err := model.LoadRegistry(cfg.Server.ProfilesDir)
	if err != nil {
		return err
	}
	profile, ok := reg.Get(cfg.Model.ID)
	if !ok {
		return fmt.Errorf("model profile %q not found (available: %v)", cfg.Model.ID, reg.IDs())
	}
	var renderer model.Renderer
	if cfg.Model.Execution == "raw" || cfg.Model.Execution == "auto" {
		renderer, err = model.NewRenderer(profile)
		if err != nil {
			if cfg.Model.Execution == "raw" {
				return err
			}
			log.Warn("no gateway-owned renderer; raw path disabled", "error", err.Error())
		}
	}

	metrics := telemetry.NewMetrics()
	metrics.Describe("baton_transport_replays_total", "Requests replayed after the upstream closed a reused keep-alive connection before any response byte.")
	topt := backend.TransportOptions{
		Timeout: cfg.Backend.Timeout, Retries: cfg.Backend.MaxRetries,
		RetryBackoff: cfg.Backend.RetryBackoff, MaxResponseBytes: cfg.Backend.MaxResponseBytes,
		IdleConnTimeout: cfg.Backend.IdleConnTimeout, StaleReplays: cfg.Backend.StaleReplays(),
		StaleWindow: cfg.Backend.ConnectionReplay.Window, RetryUnknownDispatch: cfg.Backend.RetryUnknownDispatch,
		OnReplay: func() { metrics.Inc("baton_transport_replays_total", telemetry.Labels{"reason": "stale_connection"}) },
	}
	if cfg.Telemetry.TransportTrace {
		topt.OnAttempt = func(r backend.AttemptRecord) {
			log.Info("transport_attempt", "attempt", r.Attempt, "replay", r.Replay, "reused", r.Reused,
				"idle_ms", r.IdleMs, "conn_ms", r.ConnWaitMs, "wrote_ms", r.WroteMs, "first_byte_ms", r.FirstByteMs,
				"status", r.Status, "dispatch", r.Dispatch, "stale", r.Stale, "error", r.Error)
		}
	}
	sharedTransport := backend.NewTransport(topt)
	bk, err := buildDefaultBackend(cfg, profile, sharedTransport, metrics)
	if err != nil {
		return err
	}

	var store *storage.Store
	if cfg.Sessions.Enabled {
		store, err = storage.OpenWith(storage.Options{JournalPath: cfg.Sessions.JournalPath, JournalMaxBytes: cfg.Sessions.JournalMaxBytes})
		if err != nil {
			return err
		}
		defer store.Close()
	}

	metrics.Describe("baton_requests_total", "Inference requests handled by the gateway.")
	metrics.Describe("baton_ttft_ms", "Time to first content byte delivered to the client, including backend latency.")
	metrics.Describe("baton_gateway_prebackend_ms", "Gateway work before the backend call returns headers.")
	metrics.Describe("baton_gateway_postbackend_ms", "Gateway validation/commit work after backend completion.")
	metrics.Describe("baton_request_duration_ms", "End-to-end request duration.")
	metrics.Describe("baton_tool_calls_total", "Validated tool calls by result.")
	metrics.Describe("baton_schema_violations_total", "JSON Schema violations by code.")
	metrics.Describe("baton_repairs_total", "Deterministic repairs by level and kind.")
	metrics.Describe("baton_recovery_total", "Recovery ladder outcomes.")
	metrics.Describe("baton_upstream_ms", "Upstream backend call duration.")
	metrics.Describe("baton_inflight_requests", "Requests currently admitted and executing.")
	metrics.Describe("baton_failures_total", "Failures by observable class.")
	metrics.Describe("baton_budget_rejections_total", "Session budget rejections by limit.")
	metrics.Describe("baton_tracked_sessions", "Agent sessions currently tracked by budgets.")
	tracer := telemetry.NewTracer(cfg.Telemetry.ServiceName, cfg.Telemetry.OTLPEndpoint)

	var hashKey [32]byte
	if env := cfg.Sessions.HashKeyEnv; env != "" {
		if v := os.Getenv(env); v != "" {
			copy(hashKey[:], v)
		}
	}
	if hashKey == [32]byte{} {
		_, _ = rand.Read(hashKey[:])
	}

	backends, err := buildBackends(cfg, bk, sharedTransport, metrics)
	if err != nil {
		return err
	}
	gw, err := gateway.New(gateway.Options{
		Config: cfg, Profile: profile, Renderer: renderer, Backend: bk, Backends: backends,
		Metrics: metrics, Tracer: tracer, Store: store, Logger: log, HashKey: hashKey[:],
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           gw.Routes(),
		ReadHeaderTimeout: cfg.Server.ReadHeaderTimeout,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		IdleTimeout:       cfg.Server.IdleTimeout,
		MaxHeaderBytes:    cfg.Server.MaxHeaderBytes,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	defaultName := "universal"
	if bk != nil {
		defaultName = bk.Name()
	}
	go func() {
		log.Info("baton listening", "addr", cfg.Server.Addr, "model", profile.ID,
			"backend", defaultName, "routes", len(cfg.Routes), "execution", cfg.Model.Execution, "mode", cfg.Reliability.Mode,
			"version", version.String())
		var err error
		if cfg.Server.TLSCertFile != "" && cfg.Server.TLSKeyFile != "" {
			err = srv.ListenAndServeTLS(cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	gw.SetDraining(true)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	tracer.Flush()
	return nil
}

// buildDefaultBackend builds the default model's backend: one OpenAI-
// compatible server, or a replica pool of identically configured servers
// sharing one transport. It returns nil when only universal routes exist.
func buildDefaultBackend(cfg *controlplane.Config, profile *model.Profile, tr *backend.Transport, metrics *telemetry.Metrics) (backend.Backend, error) {
	var salt func(string) string
	if cfg.Backend.CacheIsolation.Mode == "tenant" {
		salt = backend.TenantCacheSalt([]byte(os.Getenv(cfg.Backend.CacheIsolation.KeyEnv)))
	}
	one := func(baseURL string) (*backend.OpenAIBackend, error) {
		return backend.NewOpenAIBackend(backend.OpenAIOptions{
			Name: cfg.Backend.Name, BaseURL: baseURL, APIKey: cfg.Backend.APIKey,
			Timeout: cfg.Backend.Timeout, Caps: cfg.BackendCaps(), Model: cfg.Backend.Model,
			ModelOverride: profile.BackendModel, MaxResponseBytes: cfg.Backend.MaxResponseBytes,
			Retries: cfg.Backend.MaxRetries, RetryBackoff: cfg.Backend.RetryBackoff,
			Transport: tr, CacheSalt: salt,
		})
	}
	if len(cfg.Backend.Replicas) == 0 {
		if cfg.Backend.BaseURL == "" {
			return nil, nil
		}
		return one(cfg.Backend.BaseURL)
	}
	reps := make([]backend.Backend, 0, len(cfg.Backend.Replicas))
	names := make([]string, 0, len(cfg.Backend.Replicas))
	for _, r := range cfg.Backend.Replicas {
		b, err := one(r.BaseURL)
		if err != nil {
			return nil, err
		}
		reps = append(reps, b)
		names = append(names, r.Name)
	}
	metrics.Describe("baton_route_decisions_total", "Replica placements by replica and reason.")
	rt := cfg.Backend.Routing
	pool, err := backend.NewPool(backend.PoolOptions{
		Name: cfg.Backend.Name, Replicas: reps, Names: names, Policy: rt.Policy,
		SwitchMargin: rt.SwitchMarginTokens, Cooldown: rt.Cooldown,
	})
	if err == nil && rt.Telemetry.Enabled {
		metrics.Describe("baton_backend_telemetry_scrapes_total", "Replica telemetry scrapes by outcome.")
		metrics.Describe("baton_backend_restarts_detected_total", "Replica restarts detected from counter resets.")
		pool.StartTelemetry(context.Background(), backend.TelemetryOptions{
			Interval: rt.Telemetry.Interval, Path: rt.Telemetry.Path, StaleAfter: rt.Telemetry.StaleAfter,
			OnScrape: func(replica string, ok, restarted bool) {
				metrics.Inc("baton_backend_telemetry_scrapes_total", telemetry.Labels{"replica": replica, "ok": strconv.FormatBool(ok)})
				if restarted {
					metrics.Inc("baton_backend_restarts_detected_total", telemetry.Labels{"replica": replica})
				}
			},
		})
	}
	return pool, err
}

// buildBackends compiles the provider catalog and binds each configured route
// to one UniversalBackend. All routes share one Transport, so retries, pools
// and response limits are not duplicated.
func buildBackends(cfg *controlplane.Config, def backend.Backend, tr *backend.Transport, metrics *telemetry.Metrics) (*backend.Registry, error) {
	if len(cfg.Routes) == 0 && len(cfg.Providers) == 0 {
		return backend.NewRegistry(def, nil)
	}
	cat, err := compat.NewCatalog()
	if err != nil {
		return nil, err
	}
	providers := make(map[string]controlplane.ProviderConfig, len(cfg.Providers))
	for _, p := range cfg.Providers {
		providers[p.Name] = p
	}
	metrics.Describe("baton_compat_requests_total", "Requests prepared by the native compatibility engine.")
	metrics.Describe("baton_compat_dropped_params_total", "Parameters intentionally dropped for a provider contract.")
	routes := make(map[string]backend.Backend, len(cfg.Routes))
	for _, rt := range cfg.Routes {
		pc, ok := providers[rt.Provider]
		if !ok {
			return nil, fmt.Errorf("route %q references undeclared provider %q", rt.Model, rt.Provider)
		}
		specName := pc.Provider
		if specName == "" {
			specName = pc.Name
		}
		prov, ok := cat.Registry.Get(specName)
		if !ok {
			return nil, fmt.Errorf("provider %q is not in the compatibility catalog", specName)
		}
		upstream := rt.UpstreamModel
		if upstream == "" {
			upstream = pc.UpstreamModel
		}
		if upstream == "" {
			return nil, fmt.Errorf("route %q has no upstream_model", rt.Model)
		}
		policy := compat.CapabilityPolicy(pc.CapabilityPolicy)
		defaultCreds := providerCredentials(pc)
		resolver := func(tenant string) (compat.Credentials, bool) {
			if len(pc.Tenants) == 0 {
				return defaultCreds, true
			}
			tc, ok := pc.Tenants[tenant]
			if !ok {
				return compat.Credentials{}, false
			}
			return tenantCredentials(tc), true
		}
		ub, err := backend.NewUniversalBackend(backend.UniversalOptions{
			Name: pc.Name + ":" + upstream, Provider: prov, Engine: compat.New(cat.Registry, compat.Options{TrustedIngress: true, SchemaRelaxation: pc.SchemaRelaxation, NullableDialect: cfg.Reliability.NullableDialect}),
			Upstream:             upstream,
			Creds:                defaultCreds,
			CredentialsForTenant: resolver,
			Transport:            tr, Caps: backend.Capabilities{
				NativeToolParsing: true, StructuredOutput: true, Usage: true, Cancellation: true,
			},
			CapabilityPolicy: policy, IncludeResponseFormat: true,
			OnPrepare: func(s backend.PrepareStats) {
				path := "translated"
				if s.Passthrough {
					path = "passthrough"
				}
				metrics.Inc("baton_compat_requests_total", telemetry.Labels{"provider": s.Provider, "path": path})
				for _, p := range s.Dropped {
					metrics.Inc("baton_compat_dropped_params_total", telemetry.Labels{"provider": s.Provider, "param": p})
				}
				for _, c := range s.SchemaChanges {
					metrics.Inc("baton_compat_schema_changes_total", telemetry.Labels{"provider": s.Provider, "kind": c.Kind, "exact": strconv.FormatBool(c.Exact)})
				}
			},
		})
		if err != nil {
			return nil, err
		}
		routes[rt.Model] = ub
	}
	return backend.NewRegistry(def, routes)
}

func providerCredentials(p controlplane.ProviderConfig) compat.Credentials {
	return compat.Credentials{
		APIKey: p.APIKey, AccessKeyID: p.AccessKeyID, SecretAccessKey: p.SecretAccessKey,
		SessionToken: p.SessionToken, Region: p.Region, Project: p.Project,
		APIVersion: p.APIVersion, BaseURL: p.BaseURL,
	}
}

func tenantCredentials(p controlplane.TenantProviderConfig) compat.Credentials {
	return compat.Credentials{
		APIKey: p.APIKey, AccessKeyID: p.AccessKeyID, SecretAccessKey: p.SecretAccessKey,
		SessionToken: p.SessionToken, Region: p.Region, Project: p.Project,
		APIVersion: p.APIVersion, BaseURL: p.BaseURL,
	}
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
