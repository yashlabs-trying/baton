// Package conformance compares three things for every provider:
//
//	A. the official API contract (spec assertions, spec_test.go)
//	B. what LiteLLM 1.83.14 actually put on the wire / returned (captured fixtures)
//	C. what Baton's native engine produces
//
// All upstream traffic is replayed from deterministic local fixtures.
package conformance

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

const fixturesDir = "fixtures"

type HTTPReq struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Query   string            `json:"query"`
	Headers map[string]string `json:"headers"`
	BodyRaw string            `json:"body_raw"`
	Body    any               `json:"body"`
	Family  string            `json:"family"`
	Stream  bool              `json:"stream"`
}

type Case struct {
	CaseID       string         `json:"case_id"`
	Provider     string         `json:"provider"`
	Model        string         `json:"model"`
	Scenario     string         `json:"scenario"`
	Stream       bool           `json:"stream"`
	Kwargs       map[string]any `json:"kwargs"`
	Messages     []any          `json:"messages"`
	Outcome      string         `json:"outcome"`
	Response     any            `json:"response"`
	Assembled    any            `json:"assembled"`
	Exception    map[string]any `json:"exception"`
	HTTPRequests []HTTPReq      `json:"http_requests"`
}

func loadCases(name string) ([]Case, error) {
	b, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		return nil, err
	}
	var f struct {
		Cases []Case `json:"cases"`
	}
	return f.Cases, json.Unmarshal(b, &f)
}

func wire(family, kind string, stream bool) ([]byte, error) {
	mode := "json"
	if stream {
		mode = "stream"
	}
	return os.ReadFile(filepath.Join(fixturesDir, "wire", fmt.Sprintf("%s_%s_%s.bin", family, kind, mode)))
}

// Tools exactly as the Python harness sent them (run_litellm_capture.TOOLS).
var harnessTools = []any{map[string]any{"type": "function", "function": map[string]any{
	"name": "get_weather", "description": "Get current weather for a city",
	"parameters": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}},
		"required": []any{"city"}}}}}

// clientBody reconstructs the OpenAI-format request an agent would send to
// Baton for this case (same content LiteLLM was given).
func clientBody(c *Case) []byte {
	b := map[string]any{"model": c.Model, "messages": c.Messages, "temperature": 0.2, "max_tokens": 256}
	if c.Scenario != "plain" {
		b["tools"] = harnessTools
		b["tool_choice"] = "auto"
	}
	if c.Stream {
		b["stream"] = true
		b["stream_options"] = map[string]any{"include_usage": true}
	}
	out, _ := json.Marshal(b)
	return out
}

// ------------------------------------------------------------ semantic JSON diff

func canon(v any) any {
	switch t := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(t))
		for k, x := range t {
			m[k] = canon(x)
		}
		return m
	case []any:
		l := make([]any, len(t))
		for i, x := range t {
			l[i] = canon(x)
		}
		return l
	case float64:
		if t == math.Trunc(t) {
			return t
		}
		return math.Round(t*1e9) / 1e9
	}
	return v
}

// diffJSON returns human-readable differences (empty when equal).
func diffJSON(path string, a, b any, out *[]string) {
	a, b = canon(a), canon(b)
	switch at := a.(type) {
	case map[string]any:
		bt, ok := b.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: litellm=%s baton=%s", path, short(a), short(b)))
			return
		}
		keys := map[string]bool{}
		for k := range at {
			keys[k] = true
		}
		for k := range bt {
			keys[k] = true
		}
		ks := make([]string, 0, len(keys))
		for k := range keys {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			av, aok := at[k]
			bv, bok := bt[k]
			switch {
			case !aok:
				*out = append(*out, fmt.Sprintf("%s.%s: only in baton = %s", path, k, short(bv)))
			case !bok:
				*out = append(*out, fmt.Sprintf("%s.%s: only in litellm = %s", path, k, short(av)))
			default:
				diffJSON(path+"."+k, av, bv, out)
			}
		}
	case []any:
		bt, ok := b.([]any)
		if !ok || len(at) != len(bt) {
			*out = append(*out, fmt.Sprintf("%s: litellm=%s baton=%s", path, short(a), short(b)))
			return
		}
		for i := range at {
			diffJSON(fmt.Sprintf("%s[%d]", path, i), at[i], bt[i], out)
		}
	default:
		if !reflect.DeepEqual(a, b) {
			*out = append(*out, fmt.Sprintf("%s: litellm=%s baton=%s", path, short(a), short(b)))
		}
	}
}

func short(v any) string {
	b, _ := json.Marshal(v)
	s := string(b)
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

func jsonEqualStrings(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	}
	return reflect.DeepEqual(canon(x), canon(y))
}

