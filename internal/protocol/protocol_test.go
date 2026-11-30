package protocol

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSSEWriterRoundTrip(t *testing.T) {
	rec := httptest.NewRecorder()
	w := NewOpenAISSEWriter(rec, "req_1", "m", true)
	w.WriteHeader()
	ctx := context.Background()
	_ = w.Emit(ctx, StreamEvent{Type: EventContentDelta, Content: "hi"})
	_ = w.Emit(ctx, StreamEvent{Type: EventToolCallStart, ToolCall: &ToolCallStream{Index: 0, ID: "c1", Name: "edit"}})
	_ = w.Emit(ctx, StreamEvent{Type: EventToolCallArgs, ToolCall: &ToolCallStream{Index: 0, ArgumentsDelta: `{"a":1}`}})
	_ = w.Emit(ctx, StreamEvent{Type: EventFinish, Finish: FinishToolCalls})
	_ = w.Emit(ctx, StreamEvent{Type: EventUsage, Usage: &Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5, CacheObserved: true, CachedTokens: 1}})
	if err := w.Finish(ctx); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if !strings.HasSuffix(body, "data: [DONE]\n\n") {
		t.Fatalf("missing done: %q", body)
	}
	// Decode every byte-split arrangement.
	for split := 1; split < len(body); split += 3 {
		dec := NewSSEDecoder(&slowReader{s: body, n: split}, 1<<20)
		var payloads [][]byte
		for {
			p, err := dec.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("split %d: %v", split, err)
			}
			payloads = append(payloads, p)
		}
		if len(payloads) < 5 {
			t.Fatalf("split %d: %d events", split, len(payloads))
		}
		if !IsDone(payloads[len(payloads)-1]) {
			t.Fatalf("split %d: last event %q", split, payloads[len(payloads)-1])
		}
	}
}

type slowReader struct {
	s string
	n int
	i int
}

func (r *slowReader) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := r.n
	if n > len(p) {
		n = len(p)
	}
	if r.i+n > len(r.s) {
		n = len(r.s) - r.i
	}
	copy(p, r.s[r.i:r.i+n])
	r.i += n
	return n, nil
}

func TestSSEDecoderCommentsAndMultiline(t *testing.T) {
	in := ": keepalive\n\ndata: {\"a\":\ndata: 1}\n\ndata: [DONE]\n\n"
	dec := NewSSEDecoder(strings.NewReader(in), 1024)
	p1, err := dec.Next()
	if err != nil || string(p1) != "{\"a\":\n1}" {
		t.Fatalf("p1=%q err=%v", p1, err)
	}
	p2, err := dec.Next()
	if err != nil || !IsDone(p2) {
		t.Fatalf("p2=%q err=%v", p2, err)
	}
}

func TestSSEDecoderLimit(t *testing.T) {
	dec := NewSSEDecoder(strings.NewReader("data: "+strings.Repeat("x", 100)+"\n\n"), 20)
	if _, err := dec.Next(); err == nil {
		t.Fatal("expected size error")
	}
}

func TestDecodeOpenAIStrict(t *testing.T) {
	good := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}],"temperature":0.2,"stop":["x"],"tools":[{"type":"function","function":{"name":"f","parameters":{"type":"object"}}}]}`)
	req, err := DecodeOpenAIChatRequest(good)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := req.ToAgentIR()
	if err != nil {
		t.Fatal(err)
	}
	if ir.Model != "m" || len(ir.Tools) != 1 || ir.Sampling.Temperature == nil || *ir.Sampling.Temperature != 0.2 {
		t.Fatalf("%+v", ir)
	}
	cases := []string{
		`{"model":"m","messages":[]}`,
		`{"model":"","messages":[{"role":"user","content":"x"}]}`,
		`{"model":"m","messages":[{"role":"wizard","content":"x"}]}`,
		`{"model":"m","messages":[{"role":"user","content":"x"}],"unknown_field":1}`,
		`{"model":"m","messages":[{"role":"user","content":"x"}],"n":2}`,
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[{"function":{"name":"f","arguments":"{"}}]}]}`,
	}
	for _, c := range cases {
		r, err := DecodeOpenAIChatRequest([]byte(c))
		if err == nil {
			if _, err = r.ToAgentIR(); err == nil {
				t.Fatalf("accepted invalid request: %s", c)
			}
		}
	}
}

func TestToOpenAIMessagesPreserves(t *testing.T) {
	msgs := []Message{
		{Role: RoleSystem, Content: []ContentBlock{{Type: ContentText, Text: "sys"}}},
		{Role: RoleUser, Content: []ContentBlock{{Type: ContentText, Text: "u"}}},
		{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "c1", Name: "f", Arguments: []byte(`{"x":1}`)}}},
		{Role: RoleTool, ToolCallID: "c1", Content: []ContentBlock{{Type: ContentText, Text: "result"}}},
	}
	out, err := ToOpenAIMessages(msgs)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 4 || out[2].ToolCalls[0].ID != "c1" || out[3].ToolCallID != "c1" {
		t.Fatalf("%+v", out)
	}
	if string(out[2].Content) != "null" && len(out[2].Content) != 0 {
		t.Fatalf("assistant content should be empty, got %s", out[2].Content)
	}
}

func TestUsageConversion(t *testing.T) {
	u := UsageFromOpenAI(&OpenAIUsage{PromptTokens: 5, CompletionTokens: 2, TotalTokens: 7,
		PromptTokensDetails: &OpenAIPromptTokenDetails{CachedTokens: 3}})
	if !u.CacheObserved || u.CachedTokens != 3 || u.TotalTokens != 7 {
		t.Fatalf("%+v", u)
	}
}
