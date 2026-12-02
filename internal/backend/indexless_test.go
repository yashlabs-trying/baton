package backend

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Index-less parallel tool calls must be slotted by id, never by position in
// the current chunk. This is the corruption reproduced in LiteLLM v1.111.1.
func TestIndexlessParallelToolCalls(t *testing.T) {
	lines := []string{
		`{"id":"r","choices":[{"index":0,"delta":{"tool_calls":[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}`,
		`{"id":"r","choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":"{\"city\":\"Tai"}}]}}]}`,
		`{"id":"r","choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":"pei\"}"}}]}}]}`,
		`{"id":"r","choices":[{"index":0,"delta":{"tool_calls":[{"id":"call_b","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}`,
		`{"id":"r","choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":"{\"city\":\"Kaohsiung\"}"}}]}}]}`,
		`{"id":"r","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, l := range lines {
			fmt.Fprintf(w, "data: %s\n\n", l)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "m", BaseURL: srv.URL, Timeout: time.Second,
		Caps: Capabilities{NativeToolParsing: true}, Model: "m"})
	calls := map[int]*strings.Builder{}
	names := map[int]string{}
	ids := map[int]string{}
	_, _, err := b.ChatStream(context.Background(), testRequest(), func(ev protocol.StreamEvent) error {
		if ev.ToolCall == nil {
			return nil
		}
		i := ev.ToolCall.Index
		switch ev.Type {
		case protocol.EventToolCallStart:
			calls[i] = &strings.Builder{}
			names[i] = ev.ToolCall.Name
			ids[i] = ev.ToolCall.ID
		case protocol.EventToolCallArgs:
			calls[i].WriteString(ev.ToolCall.ArgumentsDelta)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("calls=%d", len(calls))
	}
	want := map[int]string{0: `{"city":"Taipei"}`, 1: `{"city":"Kaohsiung"}`}
	for i, w := range want {
		if calls[i] == nil || calls[i].String() != w {
			t.Fatalf("call %d args=%q want %q", i, calls[i].String(), w)
		}
		if names[i] != "get_weather" || ids[i] == "" {
			t.Fatalf("call %d name=%q id=%q", i, names[i], ids[i])
		}
	}
}

// TestIndexlessFragmentation runs 10,000 deterministic fragmentations of an
// index-less two-call stream and requires two valid, distinct calls each time.
func TestIndexlessFragmentation(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	type payload struct{ text string }
	payloads := make([]payload, 10000)
	for i := range payloads {
		a := randJSONSplit(rng, `{"city":"Taipei"}`, 5)
		b := randJSONSplit(rng, `{"city":"Kaohsiung"}`, 5)
		var sb strings.Builder
		sb.WriteString(`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"id":"call_a","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}` + "\n\n")
		for _, p := range a {
			sb.WriteString(`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":` + jsonQuote(p) + `}}]}}]}` + "\n\n")
		}
		sb.WriteString(`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"id":"call_b","type":"function","function":{"name":"get_weather","arguments":""}}]}}]}` + "\n\n")
		for _, p := range b {
			sb.WriteString(`data: {"choices":[{"index":0,"delta":{"tool_calls":[{"function":{"arguments":` + jsonQuote(p) + `}}]}}]}` + "\n\n")
		}
		sb.WriteString(`data: {"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n")
		sb.WriteString("data: [DONE]\n\n")
		payloads[i] = payload{sb.String()}
	}
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(n.Add(1)) - 1
		if i >= len(payloads) {
			i = len(payloads) - 1
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, payloads[i].text)
	}))
	defer srv.Close()
	b, _ := NewOpenAIBackend(OpenAIOptions{Name: "m", BaseURL: srv.URL, Timeout: time.Second,
		Caps: Capabilities{NativeToolParsing: true}, Model: "m"})
	for i := 0; i < len(payloads); i++ {
		calls := map[int]*strings.Builder{}
		_, _, err := b.ChatStream(context.Background(), testRequest(), func(ev protocol.StreamEvent) error {
			if ev.ToolCall == nil {
				return nil
			}
			if ev.Type == protocol.EventToolCallStart {
				calls[ev.ToolCall.Index] = &strings.Builder{}
			}
			if ev.Type == protocol.EventToolCallArgs && calls[ev.ToolCall.Index] != nil {
				calls[ev.ToolCall.Index].WriteString(ev.ToolCall.ArgumentsDelta)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if len(calls) != 2 {
			t.Fatalf("case %d: %d calls", i, len(calls))
		}
		if calls[0].String() != `{"city":"Taipei"}` || calls[1].String() != `{"city":"Kaohsiung"}` {
			t.Fatalf("case %d: args %q / %q", i, calls[0].String(), calls[1].String())
		}
	}
}

func randJSONSplit(rng *rand.Rand, s string, maxParts int) []string {
	n := 1 + rng.Intn(maxParts)
	cut := make([]int, 0, n-1)
	seen := map[int]bool{}
	for len(cut) < n-1 && len(s) > 1 {
		i := 1 + rng.Intn(len(s)-1)
		if !seen[i] {
			seen[i] = true
			cut = append(cut, i)
		}
	}
	out := make([]string, 0, len(cut)+1)
	prev := 0
	for _, c := range cut {
		if c <= prev {
			continue
		}
		out = append(out, s[prev:c])
		prev = c
	}
	out = append(out, s[prev:])
	return out
}

func jsonQuote(s string) string {
	b := strings.Builder{}
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
