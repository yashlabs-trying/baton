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
	"syscall"

	"github.com/yashlabs-opensource/baton/internal/backend"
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

	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: cfg.Backend.Name, BaseURL: cfg.Backend.BaseURL, APIKey: cfg.Backend.APIKey,
		Timeout: cfg.Backend.Timeout, Caps: cfg.BackendCaps(), Model: cfg.Backend.Model,
		ModelOverride: profile.BackendModel, MaxResponseBytes: cfg.Backend.MaxResponseBytes,
		Retries: cfg.Backend.MaxRetries, RetryBackoff: cfg.Backend.RetryBackoff,
	})
	if err != nil {
		return err
	}

	var store *storage.Store
	if cfg.Sessions.Enabled {
		store, err = storage.Open(cfg.Sessions.SQLitePath)
		if err != nil {
			return err
		}
		defer store.Close()
	}

	metrics := telemetry.NewMetrics()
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

	gw, err := gateway.New(gateway.Options{
		Config: cfg, Profile: profile, Renderer: renderer, Backend: bk,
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
	go func() {
		log.Info("baton listening", "addr", cfg.Server.Addr, "model", profile.ID,
			"backend", bk.Name(), "execution", cfg.Model.Execution, "mode", cfg.Reliability.Mode,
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
