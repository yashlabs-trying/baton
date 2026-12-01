// ProviderBench LOCAL: exercises every registered provider against
// deterministic mock endpoints and independent protocol contracts. No external
// network and no paid API calls.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yashlabs-opensource/baton/internal/backend"
	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

var fixturesDir = filepath.Join("tests", "providerconformance", "fixtures", "wire")

type scenario struct {
	ID     string
	Stream bool
	Tools  bool
	Kind   string // text|tool|structured|error
}

var scenarios = []scenario{
	{ID: "text", Kind: "text"},
	{ID: "tools", Kind: "tool", Tools: true},
	{ID: "multiturn", Kind: "tool", Tools: true},
	{ID: "structured", Kind: "text"},
	{ID: "stream", Kind: "text", Stream: true},
	{ID: "stream_tools", Kind: "tool", Stream: true, Tools: true},
	{ID: "error", Kind: "error"},
}

type result struct {
	Provider  string   `json:"provider"`
	Family    string   `json:"family"`
	Scenario  string   `json:"scenario"`
	Status    string   `json:"status"` // pass|fail
	Checks    int      `json:"checks"`
	Failures  []string `json:"failures,omitempty"`
	LatencyUS float64  `json:"latency_us"`
}

type mockState struct {
	mu       sync.Mutex
	contract map[string][]string
}

func (m *mockState) add(key string, failures ...string) {
	if len(failures) == 0 {
		return
	}
	m.mu.Lock()
	m.contract[key] = append(m.contract[key], failures...)
	m.mu.Unlock()
}

func (m *mockState) failures(key string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.contract[key]))
	copy(out, m.contract[key])
	return out
}

func main() {
	profile := flag.String("profile", "local", "local|live")
	out := flag.String("out", filepath.Join("reports", "phase7", "providerbench_local.json"), "result path")
	filter := flag.String("providers", "", "comma-separated provider filter")
	budget := flag.Float64("budget", 5.0, "hard live budget in USD")
	approve := flag.Bool("approve-live-spend", false, "explicitly approve paid live calls")
	cases := flag.Int("live-cases", 100, "paired live cases (2 requests each)")
	flag.Parse()

	if *profile == "live" {
		if err := runLive(*budget, *approve, *cases, *out); err != nil {
			fmt.Fprintln(os.Stderr, "live preflight:", err)
			os.Exit(2)
		}
		return
	}
	if err := runLocal(*filter, *out); err != nil {
		fmt.Fprintln(os.Stderr, "local:", err)
		os.Exit(1)
	}
}

func runLocal(filter, outPath string) error {
	cat, err := compat.NewCatalog()
	if err != nil {
		return err
	}
	state := &mockState{contract: map[string][]string{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveMock(cat, state, w, r)
	}))
	defer srv.Close()

	names := cat.Registry.Names()
	if filter != "" {
		want := map[string]bool{}
		for _, f := range strings.Split(filter, ",") {
			want[strings.TrimSpace(f)] = true
		}
		var keep []string
		for _, n := range names {
			if want[n] {
				keep = append(keep, n)
			}
		}
		names = keep
	}

	var results []result
	for _, name := range names {
		p, _ := cat.Registry.Get(name)
		for _, sc := range scenarios {
			key := name + "|" + sc.ID
			if sc.ID == "structured" && (p.Protocol == compat.ProtoAnthropicMessages || p.Protocol == compat.ProtoBedrockConverse) {
				results = append(results, result{Provider: name, Family: p.Protocol.String(), Scenario: sc.ID, Status: "unsupported", Failures: []string{"protocol has no response_format; fail-fast by design"}})
				continue
			}
			start := time.Now()
			fails, checks, err := runCase(cat, p, srv.URL, sc, state, key)
			us := float64(time.Since(start).Microseconds())
			if err != nil {
				fails = append(fails, err.Error())
			}
			st := "pass"
			if len(fails) > 0 {
				st = "fail"
			}
			results = append(results, result{Provider: name, Family: p.Protocol.String(), Scenario: sc.ID, Status: st, Checks: checks, Failures: fails, LatencyUS: us})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Provider != results[j].Provider {
			return results[i].Provider < results[j].Provider
		}
		return results[i].Scenario < results[j].Scenario
	})
	pass, fail, unsupported := 0, 0, 0
	byFamily := map[string][2]int{}
	for _, r := range results {
		if r.Status == "pass" {
			pass++
			v := byFamily[r.Family]
			v[0]++
			byFamily[r.Family] = v
		} else if r.Status == "unsupported" {
			unsupported++
		} else {
			fail++
			v := byFamily[r.Family]
			v[1]++
			byFamily[r.Family] = v
		}
	}
	rep := map[string]any{
		"profile": "LOCAL", "providers": len(names), "cases": len(results),
		"pass": pass, "fail": fail, "unsupported": unsupported, "unique_providers": cat.UniqueProviders,
		"definitions": cat.Definitions, "results": results, "by_family": byFamily,
		"note": "Deterministic mock endpoints and independent protocol contracts. No external network, no paid calls.",
	}
	b, _ := json.MarshalIndent(rep, "", " ")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("ProviderBench LOCAL: providers=%d cases=%d pass=%d fail=%d unsupported=%d unique=%d\n", len(names), len(results), pass, fail, unsupported, cat.UniqueProviders)
	for fam, v := range byFamily {
		fmt.Printf("  %-30s pass=%d fail=%d\n", fam, v[0], v[1])
	}
	if fail > 0 {
		fmt.Println("failures:")
		shown := 0
		for _, r := range results {
			if r.Status == "fail" && shown < 40 {
				fmt.Printf("  %s/%s: %s\n", r.Provider, r.Scenario, strings.Join(r.Failures, "; "))
				shown++
			}
		}
	}
	return nil
}

func runCase(cat *compat.Catalog, p *compat.Provider, base string, sc scenario, state *mockState, key string) ([]string, int, error) {
	creds := compat.Credentials{
		APIKey: "sk-SENTINEL-KEY", AccessKeyID: "AKIDEXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		Region:          "us-east-1", Project: "bench-project", APIVersion: "2024-10-21",
		BaseURL: base + "/" + p.Name + "/" + sc.ID,
	}
	upstream := "bench-model"
	ub, err := backend.NewUniversalBackend(backend.UniversalOptions{
		Name: p.Name, Provider: p, Engine: compat.New(cat.Registry, compat.Options{TrustedIngress: false}),
		Upstream: upstream, Creds: creds, Transport: backend.NewTransport(backend.TransportOptions{Timeout: 5 * time.Second}),
		Caps:                  backend.Capabilities{NativeToolParsing: true, StructuredOutput: true, Usage: true, Cancellation: true},
		IncludeResponseFormat: true,
	})
	if err != nil {
		return nil, 0, err
	}
	ir := requestFor(sc)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	checks := 0
	if sc.ID == "error" {
		_, err := ub.Chat(ctx, ir)
		var be *backend.Error
		if err == nil {
			return []string{"error scenario returned success"}, 1, nil
		}
		if !asBackendError(err, &be) {
			return []string{"error is not typed: " + err.Error()}, 1, nil
		}
		var fails []string
		if be.Status != http.StatusTooManyRequests {
			fails = append(fails, fmt.Sprintf("status=%d want 429", be.Status))
		}
		if !be.Retryable {
			fails = append(fails, "429 not marked retryable")
		}
		return fails, 2, nil
	}

	if sc.Stream {
		var sawContent, sawTool, sawFinish bool
		_, _, err := ub.ChatStream(ctx, ir, func(ev protocol.StreamEvent) error {
			switch ev.Type {
			case protocol.EventContentDelta:
				sawContent = true
			case protocol.EventToolCallArgs:
				sawTool = true
			case protocol.EventFinish:
				sawFinish = true
			}
			return nil
		})
		checks = 4
		var fails []string
		if err != nil {
			fails = append(fails, "stream: "+err.Error())
		}
		if sc.Tools {
			if !sawTool {
				fails = append(fails, "no tool-call delta")
			}
		} else if !sawContent {
			fails = append(fails, "no content delta")
		}
		if !sawFinish {
			fails = append(fails, "no finish event")
		}
		fails = append(fails, state.failures(key)...)
		return fails, checks, nil
	}
	resp, err := ub.Chat(ctx, ir)
	checks = 3
	var fails []string
	if err != nil {
		fails = append(fails, "chat: "+err.Error())
	} else {
		if resp.Message.Text() == "" && len(resp.Message.ToolCalls) == 0 {
			fails = append(fails, "empty response")
		}
		if resp.Finish == "" {
			fails = append(fails, "missing finish reason")
		}
	}
	fails = append(fails, state.failures(key)...)
	return fails, checks, nil
}

func asBackendError(err error, target **backend.Error) bool {
	for err != nil {
		if be, ok := err.(*backend.Error); ok {
			*target = be
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func requestFor(sc scenario) *protocol.Request {
	msgs := []protocol.Message{{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hello"}}}}
	if sc.ID == "multiturn" {
		msgs = []protocol.Message{
			{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "weather in Paris?"}}},
			{Role: protocol.RoleAssistant, ToolCalls: []protocol.ToolCall{{ID: "call_1", Name: "get_weather", Arguments: json.RawMessage(`{"city":"Paris"}`)}}},
			{Role: protocol.RoleTool, ToolCallID: "call_1", Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: `{"temp":21}`}}},
			{Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "and tomorrow?"}}},
		}
	}
	ir := &protocol.Request{
		Model: "bench-model", Stream: sc.Stream,
		Messages: msgs,
		Sampling: protocol.Sampling{Temperature: ptr(0.2), MaxTokens: ptr(128), TopP: ptr(0.9)},
	}
	ir.StreamOptions.IncludeUsage = true
	if sc.Tools {
		ir.Tools = []protocol.Tool{{Name: "get_weather", Description: "weather", Parameters: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)}}
		ir.ToolChoice = &protocol.ToolChoice{Mode: protocol.ToolChoiceAuto}
	}
	if sc.ID == "structured" {
		ir.ResponseFormat = &protocol.ResponseFormat{Mode: protocol.ResponseFormatJSONSchema, Name: "out", Schema: json.RawMessage(`{"type":"object","properties":{"answer":{"type":"string"}}}`), Strict: true}
	}
	return ir
}

func ptr[T any](v T) *T { return &v }
