package main

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"strings"
	"time"
)

// startPprof serves net/http/pprof on BATON_PPROF_ADDR when, and only when,
// that variable is set. It uses its own mux (never the gateway's), and refuses
// non-loopback addresses unless BATON_PPROF_ALLOW_REMOTE=1, because profiles
// expose memory contents. Off by default: nothing is imported into the
// serving path.
func startPprof(log *slog.Logger) {
	addr := os.Getenv("BATON_PPROF_ADDR")
	if addr == "" {
		return
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		log.Error("pprof disabled: bad BATON_PPROF_ADDR", "error", err.Error())
		return
	}
	if ip := net.ParseIP(host); (ip == nil || !ip.IsLoopback()) && !strings.EqualFold(host, "localhost") && os.Getenv("BATON_PPROF_ALLOW_REMOTE") != "1" {
		log.Error("pprof disabled: BATON_PPROF_ADDR must be a loopback address")
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Info("pprof listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("pprof server stopped", "error", err.Error())
		}
	}()
}
