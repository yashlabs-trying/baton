package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

var (
	reg *compat.Registry
	eng *compat.Compat

	mu      sync.Mutex
	results []Result
)

// Result is one row of conformance_report.json.
type Result struct {
	Suite      string   `json:"suite"`
	Provider   string   `json:"provider"`
	CaseID     string   `json:"case_id,omitempty"`
	Scenario   string   `json:"scenario,omitempty"`
	Stream     bool     `json:"stream"`
	Status     string   `json:"status"` // match | documented_deviation | mismatch | litellm_failed_baton_ok | skipped
	Diffs      []string `json:"diffs,omitempty"`
	Deviations []string `json:"documented_deviations,omitempty"`
}

func record(r Result) {
	mu.Lock()
	results = append(results, r)
	mu.Unlock()
}

func TestMain(m *testing.M) {
	var err error
	reg, err = compat.Compile(compat.AllProviders())
	if err != nil {
		fmt.Println("registry compile:", err)
		os.Exit(2)
	}
	fixed := time.Date(2026, 12, 1, 5, 51, 58, 0, time.UTC)
	eng = compat.New(reg, compat.Options{Now: func() time.Time { return fixed }})
	code := m.Run()
	writeReports()
	os.Exit(code)
}

func creds(c *Case, p *compat.Provider) *compat.Credentials {
	cr := &compat.Credentials{APIKey: "sk-SENTINEL-KEY", BaseURL: "http://127.0.0.1:9/cap/" + c.CaseID,
		Region: "us-east-1", AccessKeyID: "AKIDEXAMPLE", SecretAccessKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		APIVersion: "2024-10-21"}
	if p.Name == "gemini" {
		cr.APIKey = "AIza-SENTINEL-KEY"
	}
	return cr
}

func prepare(c *Case) (*compat.Provider, *compat.Outbound, error) {
	p, upstream, err := reg.Resolve(c.Model)
	if err != nil {
		return nil, nil, err
	}
	out, err := eng.Prepare(p, upstream, clientBody(c), creds(c, p))
	return p, out, err
}

// ------------------------------------------------------------ documented deviations

// normalise applies the *documented* differences between LiteLLM and Baton
// before diffing, and returns a note for each one that actually fired.
func normalise(provider string, lit, bat any) (any, any, []string) {
	var notes []string
	lm, _ := lit.(map[string]any)
	bm, _ := bat.(map[string]any)
	if lm == nil || bm == nil {
		return lit, bat, nil
	}
	stripNulls := func(m map[string]any) bool {
		fired := false
		msgs, _ := m["messages"].([]any)
		for _, x := range msgs {
			if mm, ok := x.(map[string]any); ok {
				for k, v := range mm {
					if v == nil {
						delete(mm, k)
						fired = true
					}
				}
			}
		}
		return fired
	}
	if stripNulls(bm) {
		notes = append(notes, "null-valued message fields: Baton forwards client bytes verbatim (spec-valid); LiteLLM strips them globally (utils.py:7905 cleanup_none_field_in_message)")
	}
	stripNulls(lm)
	if provider == "deepinfra" {
		if _, inL := lm["tool_choice"]; !inL {
			if v, inB := bm["tool_choice"]; inB && (v == "auto" || v == "none") {
				delete(bm, "tool_choice")
				notes = append(notes, "DeepInfra: Baton forwards tool_choice auto/none (documented as supported); LiteLLM never assigns tool_choice (deepinfra/chat/transformation.py:101-115), so tool_choice='none' is silently lost")
			}
		}
	}
	if _, ok := lm["max_retries"]; ok {
		if _, inB := bm["max_retries"]; !inB {
			delete(lm, "max_retries")
			notes = append(notes, "LiteLLM leaks the client-side max_retries kwarg into the upstream body; Baton does not")
		}
	}
	if provider == "ollama_chat" {
		if msgs, ok := lm["messages"].([]any); ok {
			for _, x := range msgs {
				if mm, ok := x.(map[string]any); ok {
					if im, ok := mm["images"].([]any); ok && len(im) == 0 {
						delete(mm, "images")
					}
				}
			}
		}
		if msgs, ok := bm["messages"].([]any); ok {
			for _, x := range msgs {
				if mm, ok := x.(map[string]any); ok {
					_, a := mm["tool_calls"]
					_, b := mm["tool_name"]
					if a || b {
						delete(mm, "tool_calls")
						delete(mm, "tool_name")
						notes = append(notes, "Baton keeps assistant tool_calls and tool_name in Ollama history; LiteLLM drops them (ollama/chat/transformation.py:261-300) - intentional fix")
					}
				}
			}
		}
	}
	return lm, bm, dedupe(notes)
}

func firstN(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func dedupe(s []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range s {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

var credentialHeaders = []string{"authorization", "x-api-key", "api-key", "x-goog-api-key", "anthropic-version"}

func compareRequest(c *Case, p *compat.Provider, out *compat.Outbound) (diffs, notes []string) {
	lit := c.HTTPRequests[0]
	u, err := url.Parse(out.URL)
	if err != nil {
		return []string{"bad url " + out.URL}, nil
	}
	path := strings.TrimPrefix(u.EscapedPath(), "/cap/"+c.CaseID)
	if path != lit.Path {
		diffs = append(diffs, fmt.Sprintf("path: litellm=%s baton=%s", lit.Path, path))
	}
	lq, _ := url.ParseQuery(lit.Query)
	bq := u.Query()
	if fmt.Sprint(lq) != fmt.Sprint(bq) {
		diffs = append(diffs, fmt.Sprintf("query: litellm=%v baton=%v", lq, bq))
	}
	if out.Method != lit.Method {
		diffs = append(diffs, "method")
	}
	for _, h := range credentialHeaders {
		lv := lit.Headers[h]
		bv := out.Header.Get(h)
		if p.Auth.Kind == compat.AuthSigV4 && h == "authorization" {
			// signature covers body bytes (key order differs); the signer itself is
			// verified byte-for-byte in TestSigV4MatchesBotocore.
			lv, bv = strings.SplitN(lv, "Signature=", 2)[0], strings.SplitN(bv, "Signature=", 2)[0]
		}
		if lv != bv {
			if p.Name == "azure" && h == "authorization" && bv == "" {
				notes = append(notes, "Azure: OpenAI SDK (LiteLLM) also sends Authorization: Bearer <key>; Baton sends only the documented api-key header")
				continue
			}
			diffs = append(diffs, fmt.Sprintf("header %s: litellm=%q baton=%q", h, lv, bv))
		}
	}
	var lb, bb any
	if err := json.Unmarshal(out.Body, &bb); err != nil {
		return append(diffs, "baton body not JSON: "+err.Error()), notes
	}
	if json.Unmarshal([]byte(lit.BodyRaw), &lb) != nil {
		notes = append(notes, fmt.Sprintf("LITELLM_WIRE_INVALID: LiteLLM sent a non-JSON body (content-type %q, starts %q); Baton sends JSON",
			lit.Headers["content-type"], firstN(lit.BodyRaw, 40)))
		return diffs, notes
	}
	lb, bb, n := normalise(p.Name, lb, bb)
	notes = append(notes, n...)
	diffJSON("body", lb, bb, &diffs)
	return diffs, notes
}

// ------------------------------------------------------------ request conformance

// Cases whose LiteLLM reference is not a like-for-like comparison.
var sweepExclusions = map[string]string{
	"azure": "sweep picked azure/command-r-plus, which LiteLLM silently re-routes to provider=openai (get_llm_provider_logic.py:142 _is_non_openai_azure_model); Azure OpenAI is covered by the traces suite",
}

func runRequestSuite(t *testing.T, suite string, cases []Case) {
	for i := range cases {
		c := &cases[i]
		if len(c.HTTPRequests) == 0 || strings.HasPrefix(c.Scenario, "err") {
			continue
		}
		if why, ok := sweepExclusions[c.Provider]; ok && suite == "sweep" {
			record(Result{Suite: suite + ":request", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: "skipped", Deviations: []string{why}})
			continue
		}
		p, _, err := reg.Resolve(c.Model)
		if err != nil {
			continue // provider not generated (custom / token exchange) - reported by generator
		}
		_ = p
		t.Run(fmt.Sprintf("%s/%s/%s/stream=%v", suite, c.Provider, c.Scenario, c.Stream), func(t *testing.T) {
			p, out, err := prepare(c)
			if err != nil {
				record(Result{Suite: suite + ":request", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: "mismatch", Diffs: []string{"prepare: " + err.Error()}})
				t.Errorf("prepare: %v", err)
				return
			}
			defer out.Release()
			diffs, notes := compareRequest(c, p, out)
			st := "match"
			if len(notes) > 0 {
				st = "documented_deviation"
			}
			for _, n := range notes {
				if strings.HasPrefix(n, "LITELLM_WIRE_INVALID") {
					st = "litellm_failed_baton_ok"
				}
			}
			if len(diffs) > 0 {
				st = "mismatch"
				t.Errorf("%d diffs:\n  %s", len(diffs), strings.Join(diffs, "\n  "))
			}
			record(Result{Suite: suite + ":request", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: st, Diffs: diffs, Deviations: notes})
		})
	}
}

func TestRequestConformanceTraces(t *testing.T) {
	cases, err := loadCases("litellm_traces.json")
	if err != nil {
		t.Fatal(err)
	}
	runRequestSuite(t, "traces", cases)
}

func TestRequestConformanceSweep(t *testing.T) {
	cases, err := loadCases("litellm_sweep.json")
	if err != nil {
		t.Fatal(err)
	}
	runRequestSuite(t, "sweep", cases)
}

// ------------------------------------------------------------ SigV4

func TestSigV4MatchesBotocore(t *testing.T) {
	cases, _ := loadCases("litellm_traces.json")
	n := 0
	for _, c := range cases {
		if c.Provider != "bedrock" || len(c.HTTPRequests) == 0 {
			continue
		}
		r := c.HTTPRequests[0]
		ts, err := time.Parse("20060102T150405Z", r.Headers["x-amz-date"])
		if err != nil {
			t.Fatal(err)
		}
		h := http.Header{}
		h.Set("Content-Type", r.Headers["content-type"])
		rawURL := "http://" + r.Headers["host"] + "/cap/" + c.CaseID + r.Path
		err = compat.SignSigV4(h, "POST", rawURL, []byte(r.BodyRaw), "bedrock", &compat.Credentials{
			AccessKeyID: "AKIDEXAMPLE", SecretAccessKey: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", Region: "us-east-1"}, ts)
		if err != nil {
			t.Fatal(err)
		}
		st := "match"
		var diffs []string
		if h.Get("Authorization") != r.Headers["authorization"] {
			st = "mismatch"
			diffs = []string{"litellm=" + r.Headers["authorization"], "baton=" + h.Get("Authorization")}
			t.Errorf("SigV4 mismatch for %s:\n litellm %s\n baton   %s", c.CaseID, r.Headers["authorization"], h.Get("Authorization"))
		}
		record(Result{Suite: "sigv4", Provider: "bedrock", CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: st, Diffs: diffs})
		n++
	}
	if n == 0 {
		t.Fatal("no bedrock captures")
	}
}

// ------------------------------------------------------------ response conformance

type norm struct {
	Content string
	Tools   []compat.ToolCall
	Finish  string
	Usage   [3]int
}

func fromLiteLLM(m map[string]any) norm {
	var n norm
	ch := m["choices"].([]any)[0].(map[string]any)
	n.Finish, _ = ch["finish_reason"].(string)
	msg := ch["message"].(map[string]any)
	n.Content, _ = msg["content"].(string)
	if tcs, ok := msg["tool_calls"].([]any); ok {
		for _, x := range tcs {
			tc := x.(map[string]any)
			fn := tc["function"].(map[string]any)
			id, _ := tc["id"].(string)
			name, _ := fn["name"].(string)
			args, _ := fn["arguments"].(string)
			n.Tools = append(n.Tools, compat.ToolCall{ID: id, Function: compat.FunctionCall{Name: name, Arguments: args}})
		}
	}
	if u, ok := m["usage"].(map[string]any); ok {
		n.Usage = [3]int{int(u["prompt_tokens"].(float64)), int(u["completion_tokens"].(float64)), int(u["total_tokens"].(float64))}
	}
	return n
}

func fromBaton(r *compat.ChatResponse) norm {
	var n norm
	if len(r.Choices) > 0 {
		n.Finish = r.Choices[0].FinishReason
		if r.Choices[0].Message.Content != nil {
			n.Content = *r.Choices[0].Message.Content
		}
		n.Tools = r.Choices[0].Message.ToolCalls
	}
	if r.Usage != nil {
		n.Usage = [3]int{r.Usage.PromptTokens, r.Usage.CompletionTokens, r.Usage.TotalTokens}
	}
	return n
}

// providers whose upstream returns no tool-call id (Baton derives a deterministic one)
var idlessFamilies = map[string]bool{"gemini": true, "ollama": true}

func batonResponse(out *compat.Outbound, family, kind string, stream bool) (*compat.ChatResponse, error) {
	wb, err := wire(family, kind, stream)
	if err != nil {
		return nil, err
	}
	model := "mock-model"
	wb = bytes.ReplaceAll(wb, []byte("{model}"), []byte(model))
	if !stream {
		b, _, err := out.TranslateResponse(wb)
		if err != nil {
			return nil, err
		}
		var r compat.ChatResponse
		return &r, json.Unmarshal(b, &r)
	}
	var buf bytes.Buffer
	if out.Translated {
		dec := out.Provider.Engine().NewStreamDecoder(out.Provider, out.UpstreamModel)
		if _, err := compat.TranslateStream(dec, bytes.NewReader(wb), &buf, nil, true); err != nil {
			return nil, err
		}
	} else {
		if _, err := compat.PassthroughStream(bytes.NewReader(wb), &buf, nil); err != nil {
			return nil, err
		}
	}
	return compat.AssembleStream(&buf)
}

// documented finish-reason differences (Baton is right per the provider's own contract)
func finishDeviation(provider, family string, stream bool, lit, bat string) (string, bool) {
	if lit == "stop" && bat == "tool_calls" {
		switch {
		case family == "cohere_v2":
			return "Cohere finish_reason TOOL_CALL: LiteLLM maps unknown values to 'stop' (core_helpers.py:109); Baton maps to 'tool_calls'", true
		case family == "ollama" && stream:
			return "Ollama streams tool_calls before the done chunk; LiteLLM only checks the done chunk and reports 'stop'; Baton reports 'tool_calls'", true
		}
	}
	return "", false
}

func compareNorm(provider, family string, stream bool, l, b norm) (diffs, notes []string) {
	if l.Content != b.Content {
		diffs = append(diffs, fmt.Sprintf("content: litellm=%q baton=%q", l.Content, b.Content))
	}
	if len(l.Tools) != len(b.Tools) {
		diffs = append(diffs, fmt.Sprintf("tool_calls: litellm=%d baton=%d", len(l.Tools), len(b.Tools)))
	} else {
		for i := range l.Tools {
			lt, bt := l.Tools[i], b.Tools[i]
			if lt.Function.Name != bt.Function.Name {
				diffs = append(diffs, "tool name")
			}
			if !jsonEqualStrings(lt.Function.Arguments, bt.Function.Arguments) {
				diffs = append(diffs, fmt.Sprintf("tool args: litellm=%s baton=%s", lt.Function.Arguments, bt.Function.Arguments))
			} else if lt.Function.Arguments != bt.Function.Arguments {
				notes = append(notes, "tool arguments re-serialised compactly by Baton (LiteLLM uses json.dumps spacing for object-typed args); JSON-equal")
			}
			if idlessFamilies[family] {
				if bt.ID == "" {
					diffs = append(diffs, "baton tool id empty")
				}
				notes = append(notes, "provider returns no tool-call id: LiteLLM generates a random UUID, Baton a deterministic id")
			} else if lt.ID != bt.ID {
				diffs = append(diffs, fmt.Sprintf("tool id: litellm=%s baton=%s", lt.ID, bt.ID))
			}
		}
	}
	if l.Finish != b.Finish {
		if note, ok := finishDeviation(provider, family, stream, l.Finish, b.Finish); ok {
			notes = append(notes, note)
		} else {
			diffs = append(diffs, fmt.Sprintf("finish_reason: litellm=%s baton=%s", l.Finish, b.Finish))
		}
	}
	if l.Usage != b.Usage {
		diffs = append(diffs, fmt.Sprintf("usage: litellm=%v baton=%v", l.Usage, b.Usage))
	}
	return diffs, dedupe(notes)
}

func TestResponseConformance(t *testing.T) {
	cases, err := loadCases("litellm_traces.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := range cases {
		c := &cases[i]
		if len(c.HTTPRequests) == 0 {
			continue
		}
		if _, _, err := reg.Resolve(c.Model); err != nil {
			continue
		}
		family := c.HTTPRequests[0].Family
		kind := "tool"
		if c.Scenario == "text" {
			kind = "text"
		}
		t.Run(fmt.Sprintf("%s/%s/stream=%v", c.Provider, c.Scenario, c.Stream), func(t *testing.T) {
			_, out, err := prepare(c)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Release()
			br, err := batonResponse(out, family, kind, c.Stream)
			if err != nil {
				record(Result{Suite: "response", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: "mismatch", Diffs: []string{err.Error()}})
				t.Fatalf("baton decode: %v", err)
			}
			bn := fromBaton(br)
			lm, _ := c.Response.(map[string]any)
			if c.Stream {
				lm, _ = c.Assembled.(map[string]any)
			}
			if c.Outcome != "ok" || lm == nil {
				// LiteLLM could not parse this upstream response; Baton could.
				st := "litellm_failed_baton_ok"
				exp := norm{Finish: "tool_calls", Usage: [3]int{42, 11, 53}}
				if kind == "text" {
					exp = norm{Content: "Paris: 18C and cloudy.", Finish: "stop", Usage: [3]int{42, 11, 53}}
				}
				if bn.Content != exp.Content || bn.Finish != exp.Finish || bn.Usage != exp.Usage || (kind == "tool" && len(bn.Tools) != 1) {
					st = "mismatch"
					t.Errorf("baton result wrong: %+v", bn)
				}
				msg := ""
				if c.Exception != nil {
					msg = fmt.Sprint(c.Exception["class"])
				}
				record(Result{Suite: "response", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: st, Deviations: []string{"LiteLLM raised " + msg}})
				return
			}
			diffs, notes := compareNorm(c.Provider, family, c.Stream, fromLiteLLM(lm), bn)
			st := "match"
			if len(notes) > 0 {
				st = "documented_deviation"
			}
			if len(diffs) > 0 {
				st = "mismatch"
				t.Errorf("diffs: %v", diffs)
			}
			record(Result{Suite: "response", Provider: c.Provider, CaseID: c.CaseID, Scenario: c.Scenario, Stream: c.Stream, Status: st, Diffs: diffs, Deviations: notes})
		})
	}
}

// ------------------------------------------------------------ errors

var expectedKind = map[string]compat.ErrKind{
	"err400ctx": compat.ErrContextWindow, "err401": compat.ErrAuthentication, "err429": compat.ErrRateLimited,
	"err500": compat.ErrServer, "err503": compat.ErrOverloaded,
}

func TestErrorNormalisation(t *testing.T) {
	cases, err := loadCases("litellm_errors.json")
	if err != nil {
		t.Fatal(err)
	}
	traces, _ := loadCases("litellm_traces.json")
	famOf := map[string]string{}
	for _, c := range traces {
		if len(c.HTTPRequests) > 0 {
			famOf[c.Provider] = c.HTTPRequests[0].Family
		}
	}
	raw, err := os.ReadFile(fixturesDir + "/wire/errors.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]map[string]struct {
		Status  int               `json:"status"`
		Body    json.RawMessage   `json:"body"`
		Headers map[string]string `json:"headers"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		p, _, err := reg.Resolve(c.Model)
		if err != nil {
			continue
		}
		fam := famOf[c.Provider]
		f := fx[fam][c.Scenario]
		h := http.Header{}
		for k, v := range f.Headers {
			h.Set(k, v)
		}
		e := compat.NormalizeError(p, f.Status, h, f.Body)
		want := expectedKind[c.Scenario]
		lit := fmt.Sprintf("%v(%v)", c.Exception["class"], c.Exception["status_code"])
		st := "match"
		var diffs []string
		if e.Kind != want {
			st = "mismatch"
			diffs = []string{fmt.Sprintf("want %s got %s", want, e.Kind)}
			t.Errorf("%s %s: want %s got %s (%s)", c.Provider, c.Scenario, want, e.Kind, e.Message)
		}
		if e.Status != f.Status {
			diffs = append(diffs, "status not preserved")
			st = "mismatch"
		}
		record(Result{Suite: "errors", Provider: c.Provider, Scenario: c.Scenario, Status: st, Diffs: diffs,
			Deviations: []string{fmt.Sprintf("upstream=%d litellm=%s baton=%s retryable=%v", f.Status, lit, e.Kind, e.Retryable)}})
	}
}

// ------------------------------------------------------------ capability validation & fail-fast

func TestUnsupportedCapabilities(t *testing.T) {
	type tc struct {
		provider, body  string
		wantUnsupported bool
	}
	msgs := `"messages":[{"role":"user","content":"hi"}]`
	for _, x := range []tc{
		{"anthropic", `{"model":"anthropic/claude-sonnet-4-20250514",` + msgs + `,"n":2}`, true},
		{"bedrock", `{"model":"bedrock/anthropic.claude-3-5-sonnet-20240620-v1:0","messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"https://x/y.png"}}]}]}`, true},
		{"gemini", `{"model":"gemini/gemini-2.0-flash",` + msgs + `,"tool_choice":"sometimes"}`, true},
		{"ollama_chat", `{"model":"ollama_chat/llama3.1","messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"https://x/y.png"}}]}]}`, true},
		{"anthropic", `{"model":"anthropic/claude-sonnet-4-20250514",` + msgs + `}`, false},
	} {
		p, up, err := reg.Resolve(strings.SplitN(x.body[10:], `"`, 2)[0])
		if err != nil {
			t.Fatal(err)
		}
		_, err = eng.Prepare(p, up, []byte(x.body), &compat.Credentials{APIKey: "k", Region: "us-east-1", AccessKeyID: "a", SecretAccessKey: "b", BaseURL: "http://x"})
		got := errors.Is(err, compat.ErrUnsupported)
		if got != x.wantUnsupported {
			t.Errorf("%s: unsupported=%v want %v (err=%v)", x.provider, got, x.wantUnsupported, err)
		}
		st := "match"
		if got != x.wantUnsupported {
			st = "mismatch"
		}
		record(Result{Suite: "capabilities", Provider: x.provider, Status: st, Deviations: []string{fmt.Sprint(err)}})
	}
	// self-hosted provider with no base URL must fail fast (LiteLLM dials api.openai.com)
	p, _ := reg.Get("hosted_vllm")
	_, err := eng.Prepare(p, "m", []byte(`{"model":"m",`+msgs+`}`), &compat.Credentials{APIKey: "k"})
	if err == nil {
		t.Error("hosted_vllm without base url must fail")
	}
	record(Result{Suite: "capabilities", Provider: "hosted_vllm", Status: map[bool]string{true: "match", false: "mismatch"}[err != nil],
		Deviations: []string{"fail-fast without base URL: " + fmt.Sprint(err)}})
}

// ------------------------------------------------------------ reports

func writeReports() {
	mu.Lock()
	defer mu.Unlock()
	sort.Slice(results, func(i, j int) bool {
		if results[i].Suite != results[j].Suite {
			return results[i].Suite < results[j].Suite
		}
		if results[i].Provider != results[j].Provider {
			return results[i].Provider < results[j].Provider
		}
		return results[i].CaseID < results[j].CaseID
	})
	summary := map[string]map[string]int{}
	per := map[string]map[string]int{}
	for _, r := range results {
		if summary[r.Suite] == nil {
			summary[r.Suite] = map[string]int{}
		}
		summary[r.Suite][r.Status]++
		if per[r.Provider] == nil {
			per[r.Provider] = map[string]int{}
		}
		per[r.Provider][r.Status]++
	}
	// provider verification status for the generator
	type pv struct {
		Status string         `json:"status"`
		Counts map[string]int `json:"counts"`
	}
	ver := map[string]pv{}
	for _, name := range reg.Names() {
		c := per[name]
		st := "registered"
		if c != nil {
			if c["mismatch"] > 0 {
				st = "mismatch"
			} else if c["match"]+c["documented_deviation"]+c["litellm_failed_baton_ok"] > 0 {
				st = "locally_verified"
			}
		}
		ver[name] = pv{Status: st, Counts: c}
	}
	rep, _ := json.MarshalIndent(map[string]any{"summary_by_suite": summary, "results": results}, "", " ")
	// Frozen Phase 7 evidence is rewritten only on explicit request; an
	// ordinary `go test ./...` must not mutate tracked historical reports.
	if os.Getenv("BATON_WRITE_EVIDENCE") != "1" {
		return
	}
	_ = os.WriteFile("../../reports/phase7/conformance_report.json", rep, 0o644)
	vb, _ := json.MarshalIndent(map[string]any{
		"note":      "locally_verified = every captured LiteLLM case for this provider matched Baton (exactly or with a documented deviation) against deterministic local fixtures. Not live-verified.",
		"providers": ver}, "", " ")
	_ = os.WriteFile("../../reports/phase7/baton_verification.json", vb, 0o644)
}
