// Command faultmatrix runs the preregistered network fault matrix
// (tools/apex/faultkit) against the Baton release binary: one gateway
// process per profile, real TCP, real signals for graceful restart.
//
//	faultmatrix -baton bin/baton -profiles profiles/models -out fault_matrix.jsonl
//	faultmatrix -prereg   # print the expectation table and exit
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yashlabs-opensource/baton/tools/apex/faultkit"
)

const modelID = "qwen2.5-0.5b-instruct"

type proc struct {
	cmd  *exec.Cmd
	addr string
	log  string
	done chan error
}

type binTarget struct {
	bin, profiles, dir string
	mu                 sync.Mutex
	procs              map[string]*proc
}

func freeAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer ln.Close()
	return ln.Addr().String(), nil
}

func (b *binTarget) config(p faultkit.Profile, addr string) string {
	rt := ""
	if p.RequestTimeout > 0 {
		rt = fmt.Sprintf("  request_timeout: %s\n", p.RequestTimeout)
	}
	return fmt.Sprintf(`server:
  addr: %q
  profiles_dir: %q
  shutdown_timeout: 15s
%sauth:
  required: true
  tokens:
    - token_env: BATON_FAULT_TOKEN
      id: fault
      tenant: fault
model:
  id: %s
  execution: native
backend:
  name: vllm
  type: openai
  base_url: %q
  api_key_env: BATON_FAULT_UPSTREAM_KEY
  model: m
  timeout: %s
  idle_conn_timeout: %s
  max_retries: 0
security:
  rate_limit_rps: 0
  max_concurrent: %d
  max_concurrent_per_tenant: %d
  allowed_backend_hosts: [127.0.0.1, baton-faultkit.invalid]
reliability:
  regeneration:
    enabled: false
sessions:
  enabled: false
`, addr, b.profiles, rt, modelID, p.BackendURL, p.BackendTimeout, p.IdleConnTimeout, p.MaxConcurrent, p.MaxConcurrent)
}

func (b *binTarget) launch(p faultkit.Profile, addr string) (string, error) {
	if addr == "" {
		var err error
		if addr, err = freeAddr(); err != nil {
			return "", err
		}
	}
	cfgPath := filepath.Join(b.dir, p.Name+".yaml")
	if err := os.WriteFile(cfgPath, []byte(b.config(p, addr)), 0o600); err != nil {
		return "", err
	}
	logPath := filepath.Join(b.dir, p.Name+".log")
	lf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	cmd := exec.Command(b.bin, "-config", cfgPath)
	cmd.Env = append(os.Environ(), "BATON_FAULT_TOKEN="+faultkit.ClientToken, "BATON_FAULT_UPSTREAM_KEY="+faultkit.Secret)
	cmd.Stdout, cmd.Stderr = lf, lf
	if err := cmd.Start(); err != nil {
		lf.Close()
		return "", err
	}
	pr := &proc{cmd: cmd, addr: addr, log: logPath, done: make(chan error, 1)}
	go func() { pr.done <- cmd.Wait(); lf.Close() }()
	for i := 0; i < 200; i++ {
		resp, err := http.Get("http://" + addr + "/healthz")
		if err == nil {
			resp.Body.Close()
			b.mu.Lock()
			b.procs[p.Name] = pr
			b.mu.Unlock()
			return "http://" + addr, nil
		}
		select {
		case err := <-pr.done:
			log, _ := os.ReadFile(logPath)
			return "", fmt.Errorf("baton exited (%v): %s", err, log)
		case <-time.After(25 * time.Millisecond):
		}
	}
	cmd.Process.Kill()
	return "", fmt.Errorf("baton %s did not become healthy", p.Name)
}

func (b *binTarget) Start(p faultkit.Profile) (string, error) { return b.launch(p, "") }

// Restart sends SIGTERM, waits for the graceful exit and starts again on the
// same address: Baton has no hot reload, so a restart is how configuration
// changes take effect.
func (b *binTarget) Restart(name string, p faultkit.Profile) (string, error) {
	b.mu.Lock()
	pr := b.procs[name]
	b.mu.Unlock()
	addr := ""
	if pr != nil {
		addr = pr.addr
		pr.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-pr.done:
			if err != nil {
				return "", fmt.Errorf("graceful exit failed: %v", err)
			}
		case <-time.After(20 * time.Second):
			pr.cmd.Process.Kill()
			return "", fmt.Errorf("baton did not exit within 20s of SIGTERM")
		}
	}
	return b.launch(p, addr)
}

func procStat(pid int) (fds, threads, rss float64) {
	if es, err := os.ReadDir(fmt.Sprintf("/proc/%d/fd", pid)); err == nil {
		fds = float64(len(es))
	}
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, _ := strings.Cut(sc.Text(), ":")
		n, _ := strconv.ParseFloat(strings.Fields(v + " 0")[0], 64)
		switch k {
		case "Threads":
			threads = n
		case "VmRSS":
			rss = n
		}
	}
	return
}

func (b *binTarget) Resources() map[string]float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]float64{}
	for _, pr := range b.procs {
		f, t, r := procStat(pr.cmd.Process.Pid)
		out["fds"] += f
		out["threads"] += t
		out["rss_kb"] += r
	}
	return out
}

func (b *binTarget) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, pr := range b.procs {
		pr.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-pr.done:
		case <-time.After(5 * time.Second):
			pr.cmd.Process.Kill()
		}
	}
}

func main() {
	bin := flag.String("baton", "", "Baton binary")
	profiles := flag.String("profiles", "profiles/models", "model profiles directory")
	out := flag.String("out", "", "JSONL results (default stdout)")
	only := flag.String("only", "", "comma-separated case names")
	prereg := flag.Bool("prereg", false, "print the preregistered expectation table and exit")
	soak := flag.Duration("soak", 0, "run the adversarial network soak for this long instead of the matrix")
	workers := flag.Int("workers", 16, "soak concurrency")
	interval := flag.Duration("sample", 10*time.Second, "soak resource sampling interval")
	flag.Parse()
	if *prereg {
		os.Stdout.Write(faultkit.Preregistration())
		return
	}
	if *bin == "" {
		fmt.Fprintln(os.Stderr, "need -baton")
		os.Exit(2)
	}
	dir, err := os.MkdirTemp("", "faultmatrix")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	abs, _ := filepath.Abs(*profiles)
	faultkit.Model = modelID
	t := &binTarget{bin: *bin, profiles: abs, dir: dir, procs: map[string]*proc{}}
	r, err := faultkit.NewRunner(t)
	if err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		t.Close()
		os.Exit(2)
	}
	w := os.Stdout
	if *out != "" {
		if w, err = os.Create(*out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	sel := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n != "" {
			sel[n] = true
		}
	}
	if *soak > 0 {
		ok := r.Soak(*soak, *workers, *interval, func(m map[string]any) {
			b, _ := json.Marshal(m)
			fmt.Fprintln(w, string(b))
			if m["phase"] == "summary" {
				fmt.Fprintln(os.Stderr, string(b))
			}
		})
		r.Close()
		if !ok {
			os.Exit(1)
		}
		return
	}
	failed := 0
	pass := r.Run(sel, func(res faultkit.Result) {
		b, _ := json.Marshal(res)
		fmt.Fprintln(w, string(b))
		status := "PASS"
		if !res.Pass {
			status, failed = "FAIL", failed+1
		}
		fmt.Fprintf(os.Stderr, "%s %s %v\n", status, res.Case, res.Failures)
	})
	r.Close()
	fmt.Fprintf(os.Stderr, "fault matrix: %d failed; logs in %s\n", failed, dir)
	if !pass {
		os.Exit(1)
	}
}
