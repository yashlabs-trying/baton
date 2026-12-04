package gateway

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
	"github.com/yashlabs-opensource/baton/tools/apex/faultkit"
)

// inprocTarget runs gateways in this process, wired like cmd/gateway (one
// shared transport, OpenAI backend, real http.Server on a real TCP port,
// graceful Shutdown on restart).
type inprocTarget struct {
	t   *testing.T
	mu  sync.Mutex
	srv map[string]*http.Server
	adr map[string]string
}

func (it *inprocTarget) serve(p faultkit.Profile, addr string) (string, error) {
	cfg := controlplane.Default()
	cfg.Model.ID, cfg.Model.Execution = "m", "native"
	cfg.Auth.Required = true
	cfg.Auth.Tokens = []controlplane.AuthToken{{Token: faultkit.ClientToken, ID: "fault", Tenant: "fault"}}
	cfg.Sessions.Enabled = false
	cfg.Security.RateLimitRPS = 0
	cfg.Security.MaxConcurrent, cfg.Security.MaxConcurrentPerTenant = p.MaxConcurrent, p.MaxConcurrent
	cfg.Server.RequestTimeout = p.RequestTimeout
	cfg.Backend.BaseURL, cfg.Backend.APIKey, cfg.Backend.Model = p.BackendURL, faultkit.Secret, "m"
	cfg.Backend.Timeout, cfg.Backend.MaxRetries = p.BackendTimeout, 0
	cfg.Backend.IdleConnTimeout = p.IdleConnTimeout
	cfg.Reliability.Regeneration = controlplane.RegenerationConfig{}
	prof := &model.Profile{ID: "m", Family: "qwen2.5", BackendModel: "m", ContextLimit: 32768}
	tr := backend.NewTransport(backend.TransportOptions{Timeout: cfg.Backend.Timeout, Retries: 0,
		IdleConnTimeout: cfg.Backend.IdleConnTimeout, StaleReplays: cfg.Backend.StaleReplays()})
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{Name: cfg.Backend.Name, BaseURL: p.BackendURL, APIKey: faultkit.Secret,
		Timeout: cfg.Backend.Timeout, Caps: cfg.BackendCaps(), Model: "m", ModelOverride: "m", Transport: tr})
	if err != nil {
		return "", err
	}
	g, err := New(Options{Config: cfg, Profile: prof, Backend: bk, Metrics: telemetry.NewMetrics()})
	if err != nil {
		return "", err
	}
	var ln net.Listener
	for i := 0; i < 100; i++ {
		if ln, err = net.Listen("tcp", addr); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		return "", err
	}
	srv := &http.Server{Handler: g.Routes(), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	it.mu.Lock()
	it.srv[p.Name], it.adr[p.Name] = srv, ln.Addr().String()
	it.mu.Unlock()
	return "http://" + ln.Addr().String(), nil
}

func (it *inprocTarget) Start(p faultkit.Profile) (string, error) { return it.serve(p, "127.0.0.1:0") }

func (it *inprocTarget) Restart(name string, p faultkit.Profile) (string, error) {
	it.mu.Lock()
	srv := it.srv[name]
	it.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	it.mu.Lock()
	addr := it.adr[name]
	it.mu.Unlock()
	if srv != nil {
		_ = srv.Shutdown(ctx) // graceful: waits for in-flight requests
	}
	return it.serve(p, addr)
}

func (it *inprocTarget) Resources() map[string]float64 {
	runtime.GC()
	return map[string]float64{"goroutines": float64(runtime.NumGoroutine())}
}

func (it *inprocTarget) Close() {
	it.mu.Lock()
	defer it.mu.Unlock()
	for _, s := range it.srv {
		s.Close()
	}
}

// TestApexFaultMatrix runs the preregistered network fault matrix against
// in-process gateways over real TCP. The same matrix runs against the
// release binary in scripts/apex_final_verify.sh (step fault_matrix).
func TestApexFaultMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("fault matrix takes ~20s")
	}
	it := &inprocTarget{t: t, srv: map[string]*http.Server{}, adr: map[string]string{}}
	r, err := faultkit.NewRunner(it)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var out *os.File
	if p := os.Getenv("BATON_FAULT_OUT"); p != "" {
		if out, err = os.Create(p); err != nil {
			t.Fatal(err)
		}
		defer out.Close()
	}
	r.Run(nil, func(res faultkit.Result) {
		b, _ := json.Marshal(res)
		if out != nil {
			out.Write(append(b, '\n'))
		}
		if !res.Pass {
			t.Errorf("%s: %v\n  got %s", res.Case, res.Failures, b)
		} else {
			t.Logf("PASS %s", res.Case)
		}
	})
}

// TestApexAdversarialNetworkSoak runs the adversarial network soak in
// process. Opt-in: BATON_APEX_NETSOAK=<duration> (e.g. 20s, 10m).
func TestApexAdversarialNetworkSoak(t *testing.T) {
	d, err := time.ParseDuration(os.Getenv("BATON_APEX_NETSOAK"))
	if err != nil || d <= 0 {
		t.Skip("set BATON_APEX_NETSOAK")
	}
	it := &inprocTarget{t: t, srv: map[string]*http.Server{}, adr: map[string]string{}}
	r, err := faultkit.NewRunner(it)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ok := r.Soak(d, 16, 5*time.Second, func(m map[string]any) {
		b, _ := json.Marshal(m)
		t.Log(string(b))
	})
	if !ok {
		t.Fatal("adversarial soak failed")
	}
}
