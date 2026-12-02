// Command masi_binding_replay verifies the production MASI activation path
// against recorded Phase 10.7 live evidence, without a GPU.
//
// It replays the recorded client first-turn requests (Arm A captures: the
// harness's original bytes) through an in-process Baton gateway that is
// constructed the way cmd/gateway/main.go constructs it — the real
// OpenAIBackend with ModelOverride=profile.BackendModel and the UNMODIFIED
// production model profile — and captures the exact outbound bytes at a local
// HTTP server standing in for vLLM. The captured bytes are compared with the
// recorded live upstream bytes of Arm E (Baton MASI on, qualification profile
// copy) and Arm F (direct transformed schema). The stand-in backend answers
// with the recorded live Arm E response for the same request, so original-
// contract validation runs on real model output.
//
// Evidence only; it never contacts a real inference server.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/controlplane"
	"github.com/yashlabs-opensource/baton/internal/gateway"
	"github.com/yashlabs-opensource/baton/internal/model"
	"github.com/yashlabs-opensource/baton/internal/telemetry"
)

type capture struct {
	Label          string          `json:"label"`
	OriginalSHA256 string          `json:"original_sha256"`
	RequestSHA256  string          `json:"request_sha256"`
	RequestB64     string          `json:"request_b64"`
	ResponseB64    string          `json:"response_b64"`
	Status         json.RawMessage `json:"status"`
}

type result struct {
	Task                  int    `json:"task"`
	ClientSHA256          string `json:"client_request_sha256"`
	OutboundSHA256        string `json:"baton_outbound_sha256"`
	ExpectedFSHA256       string `json:"recorded_arm_f_upstream_sha256"`
	ByteEqualArmF         bool   `json:"byte_equal_recorded_arm_f"`
	ByteEqualRecordedArmE bool   `json:"byte_equal_recorded_arm_e"`
	ByteEqualClient       bool   `json:"byte_equal_client_original"`
	ByteEqualRecordedArmD bool   `json:"byte_equal_recorded_arm_d"`
	MASIOutcome           string `json:"masi_outcome"`
	MASIAbstain           string `json:"masi_abstain_reason,omitempty"`
	ToolsTransformed      string `json:"masi_tools_transformed,omitempty"`
	Status                int    `json:"gateway_status"`
	ToolOutcome           string `json:"tool_outcome_header,omitempty"`
	ProfileBackendModel   string `json:"profile_backend_model"`
}

func load(path string) []capture {
	f, err := os.Open(path)
	must(err)
	defer f.Close()
	var out []capture
	dec := json.NewDecoder(f)
	for dec.More() {
		var c capture
		must(dec.Decode(&c))
		out = append(out, c)
	}
	return out
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func firstTurnWithTools(b []byte) bool {
	var j struct {
		Messages []json.RawMessage `json:"messages"`
		Tools    []json.RawMessage `json:"tools"`
	}
	return json.Unmarshal(b, &j) == nil && len(j.Messages) == 2 && len(j.Tools) > 0
}

func main() {
	var (
		capDir   = flag.String("captures", "reports/phase10.7/evidence/gpu/captures", "Phase 10.7 capture directory")
		armCfg   = flag.String("config", "reports/phase10.7/evidence/arms/baton_p10_masi_on.yaml", "Arm E gateway config")
		profiles = flag.String("profiles", "profiles/models", "production model profile directory")
		out      = flag.String("out", "", "JSONL output path (stdout if empty)")
	)
	flag.Parse()

	A := load(filepath.Join(*capDir, "A.jsonl"))
	E := load(filepath.Join(*capDir, "E.jsonl"))
	D := load(filepath.Join(*capDir, "D.jsonl"))
	dReq := map[string]bool{}
	for _, c := range D {
		dReq[c.RequestSHA256] = true
	}
	F := load(filepath.Join(*capDir, "F.jsonl"))
	fByOrig := map[string]capture{}
	for _, c := range F {
		fByOrig[c.OriginalSHA256] = c
	}
	eByReq := map[string]capture{}
	for _, c := range E {
		eByReq[c.RequestSHA256] = c
	}

	// Stand-in vLLM: capture bytes, answer with the recorded Arm E response.
	var mu sync.Mutex
	var last []byte
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = b
		mu.Unlock()
		if e, ok := eByReq[sum(b)]; ok {
			resp, _ := base64.StdEncoding.DecodeString(e.ResponseB64)
			w.Header().Set("Content-Type", "application/json")
			w.Write(resp)
			return
		}
		// Not a recorded upstream request: answer with a plain text reply so
		// the gateway completes; the mismatch is reported by the comparison.
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"x","object":"chat.completion","model":"qwen2.5-7b-instruct-awq","choices":[{"index":0,"message":{"role":"assistant","content":"unrecorded"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
	}))
	defer up.Close()

	cfg, err := controlplane.Load(*armCfg)
	must(err)
	cfg.Server.ProfilesDir = *profiles
	cfg.Backend.BaseURL = up.URL
	reg, err := model.LoadRegistry(cfg.Server.ProfilesDir)
	must(err)
	profile, ok := reg.Get(cfg.Model.ID)
	if !ok {
		must(fmt.Errorf("profile %s missing", cfg.Model.ID))
	}
	// Mirrors cmd/gateway/main.go backend construction exactly.
	tr := backend.NewTransport(backend.TransportOptions{Timeout: cfg.Backend.Timeout, MaxResponseBytes: cfg.Backend.MaxResponseBytes})
	bk, err := backend.NewOpenAIBackend(backend.OpenAIOptions{
		Name: cfg.Backend.Name, BaseURL: cfg.Backend.BaseURL, APIKey: cfg.Backend.APIKey,
		Timeout: cfg.Backend.Timeout, Caps: cfg.BackendCaps(), Model: cfg.Backend.Model,
		ModelOverride: profile.BackendModel, MaxResponseBytes: cfg.Backend.MaxResponseBytes,
		Transport: tr,
	})
	must(err)
	gw, err := gateway.New(gateway.Options{Config: cfg, Profile: profile, Backend: bk,
		Metrics: telemetry.NewMetrics(), Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	must(err)
	h := gw.Routes()

	seen := map[string]bool{}
	var results []result
	for _, a := range A {
		client, _ := base64.StdEncoding.DecodeString(a.RequestB64)
		if !firstTurnWithTools(client) || seen[a.RequestSHA256] {
			continue
		}
		seen[a.RequestSHA256] = true
		f, ok := fByOrig[a.RequestSHA256]
		if !ok {
			continue
		}
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(client))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer local")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		mu.Lock()
		sent := last
		mu.Unlock()
		_, inE := eByReq[sum(sent)]
		results = append(results, result{
			ClientSHA256: a.RequestSHA256, OutboundSHA256: sum(sent), ExpectedFSHA256: f.RequestSHA256,
			ByteEqualArmF: sum(sent) == f.RequestSHA256, ByteEqualRecordedArmE: inE,
			ByteEqualClient:       bytes.Equal(sent, client),
			ByteEqualRecordedArmD: dReq[sum(sent)],
			MASIOutcome:           rec.Header().Get("X-Baton-Schema-Outcome"),
			MASIAbstain:           rec.Header().Get("X-Baton-Schema-Abstain"),
			ToolsTransformed:      rec.Header().Get("X-Baton-Schema-Tools-Transformed"),
			Status:                rec.Code,
			ToolOutcome:           rec.Header().Get("X-Baton-Tool-Outcome"),
			ProfileBackendModel:   profile.BackendModel,
		})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].ClientSHA256 < results[j].ClientSHA256 })
	w := io.Writer(os.Stdout)
	if *out != "" {
		fh, err := os.Create(*out)
		must(err)
		defer fh.Close()
		w = fh
	}
	enc := json.NewEncoder(w)
	applied, eqF, eqE, eqD, ok200 := 0, 0, 0, 0, 0
	for i := range results {
		results[i].Task = i
		must(enc.Encode(results[i]))
		if results[i].MASIOutcome == "applied" {
			applied++
		}
		if results[i].ByteEqualArmF {
			eqF++
		}
		if results[i].ByteEqualRecordedArmE {
			eqE++
		}
		if results[i].ByteEqualRecordedArmD {
			eqD++
		}
		if results[i].Status == 200 {
			ok200++
		}
	}
	fmt.Fprintf(os.Stderr, "tasks=%d masi_applied=%d byte_equal_F=%d byte_equal_recorded_E=%d byte_equal_recorded_D=%d http200=%d profile.backend_model=%q\n",
		len(results), applied, eqF, eqE, eqD, ok200, profile.BackendModel)
}
