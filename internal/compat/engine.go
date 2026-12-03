package compat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Engine is one shared wire-protocol implementation. Engines are stateless;
// per-request state lives in StreamDecoder values.
type Engine interface {
	Protocol() Protocol
	DefaultPath(stream bool) string
	// EncodeRequest appends the provider-native request body for req to dst.
	EncodeRequest(dst []byte, req *ChatRequest, p *Provider, upstreamModel string) ([]byte, error)
	// DecodeResponse converts a provider-native non-stream body into the canonical response.
	DecodeResponse(body []byte, p *Provider, upstreamModel string) (*ChatResponse, error)
	// NewStreamDecoder returns a per-request decoder for the provider's stream.
	NewStreamDecoder(p *Provider, upstreamModel string) StreamDecoder
	// StaticHeaders the protocol always needs (e.g. anthropic-version).
	ProtocolHeaders() []Header
}

var engines = map[Protocol]Engine{}

func registerEngine(e Engine)     { engines[e.Protocol()] = e }
func engineFor(p Protocol) Engine { return engines[p] }

// Outbound is everything Baton's existing transport needs to send the request.
// Baton keeps ownership of connection pooling, retries, timeouts, recovery.
type Outbound struct {
	Method        string
	URL           string
	Header        http.Header
	Body          []byte
	Stream        bool
	Provider      *Provider
	UpstreamModel string
	ClientModel   string
	// Passthrough means the body bytes are the client's bytes (zero-copy) and
	// the response can be relayed unchanged.
	Passthrough bool
	// Translated means the response must go through the protocol engine.
	Translated bool
	// DroppedParams are reported back to the caller (Baton can surface them as a header).
	DroppedParams []string
	// SchemaChanges lists tool-schema translations and relaxations applied
	// for the target protocol (none on the passthrough path).
	SchemaChanges []SchemaChange
	// ToolNames maps provider-facing tool names back to the client's original
	// names (nil when no name was translated).
	ToolNames *ToolNameMap

	buf *[]byte // pooled body buffer, released by Release()
}

var bufPool = sync.Pool{New: func() any { b := make([]byte, 0, 16<<10); return &b }}

// Release returns pooled memory. Call after the upstream request body has been sent.
func (o *Outbound) Release() {
	if o.buf != nil {
		if cap(*o.buf) <= 8<<20 { // match Baton's default body limit; sync.Pool is GC-cleared
			*o.buf = (*o.buf)[:0]
			bufPool.Put(o.buf)
		}
		o.buf = nil
	}
}

// Options control policy decisions that LiteLLM hard-codes.
type Options struct {
	// Now is injected for deterministic signing in tests.
	Now func() time.Time
	// TrustedIngress must be true only when the caller has already performed a
	// strict, duplicate-key-rejecting parse of body (Baton's ingress does). It
	// skips a redundant full-body json.Valid on the same-protocol fast path.
	// It does not skip duplicate top-level key detection in this package.
	TrustedIngress bool
	// SchemaRelaxation selects what a provider adapter may drop from a tool's
	// *generation* schema when the provider dialect cannot express it:
	//   ""/"none"        exact translations only (default);
	//   "closed_objects" additionally drop "additionalProperties": false.
	// Every relaxation is recorded in Outbound.SchemaChanges. Baton's gateway
	// always validates returned calls against the client's original schema
	// (reliability.mode is strict or strict_full), so a relaxed generation
	// schema never relaxes the contract the client sees.
	SchemaRelaxation string
	// NullableDialect mirrors reliability.nullable_dialect ("openapi" or the
	// default json_schema) so provider translation gives "nullable" the same
	// meaning the gateway's validator enforces.
	NullableDialect string
}

type Compat struct {
	Reg  *Registry
	Opts Options
}

func New(reg *Registry, opts Options) *Compat {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Compat{Reg: reg, Opts: opts}
}

var ErrUnsupported = errors.New("unsupported by target provider")

// Prepare turns an OpenAI-format request body into the upstream request for
// provider p. body is not modified; on the fast path Outbound.Body aliases it.
func (c *Compat) Prepare(p *Provider, upstreamModel string, body []byte, cred *Credentials) (*Outbound, error) {
	if p.Protocol == ProtoOpenAIChat && !c.Opts.TrustedIngress && !json.Valid(body) {
		return nil, errors.New("request is not valid JSON")
	}
	if p.Quirks&QuirkStripConverseModelPrefix != 0 {
		upstreamModel = strings.TrimPrefix(upstreamModel, "converse/")
	}
	out := &Outbound{Method: http.MethodPost, Provider: p, UpstreamModel: upstreamModel,
		Header: make(http.Header, 6)}
	out.Header.Set("Content-Type", "application/json")

	stream := false
	if p.Protocol == ProtoOpenAIChat {
		nb, dropped, passthrough, st, err := openAIFastPath(p, upstreamModel, body, out)
		if err != nil {
			return nil, err
		}
		out.Body, out.DroppedParams, out.Passthrough, stream = nb, dropped, passthrough, st
	} else {
		req, err := decodeChatRequest(body)
		if err != nil {
			return nil, fmt.Errorf("decode request: %w", err)
		}
		if c.Opts.SchemaRelaxation == "closed_objects" {
			req.schemaPolicy = geminiRelaxClosedObjects
		}
		req.openapiNullable = c.Opts.NullableDialect == "openapi"
		skeleton, err := p.engine.EncodeRequest(nil, req, p, upstreamModel)
		if err != nil {
			return nil, err
		}
		out.SchemaChanges = req.schemaChanges
		out.ToolNames = req.toolNames
		bp := bufPool.Get().(*[]byte)
		nb := req.raw.splice(skeleton, (*bp)[:0])
		*bp = nb
		out.buf = bp
		out.Body = nb
		out.Translated = true
		out.ClientModel = req.Model
		stream = req.Stream
	}
	out.Stream = stream

	u, err := p.URL(cred, upstreamModel, stream)
	if err != nil {
		return nil, err
	}
	out.URL = u
	for _, h := range p.engine.ProtocolHeaders() {
		out.Header.Set(h.Name, h.Value)
	}
	for _, h := range p.StaticHeaders {
		out.Header.Set(h.Name, h.Value)
	}
	if err := applyAuth(out.Header, p.Auth, cred); err != nil {
		return nil, fmt.Errorf("provider %s: %w", p.Name, err)
	}
	if p.Auth.Kind == AuthSigV4 {
		if err := SignSigV4(out.Header, out.Method, out.URL, out.Body, p.Auth.Service, cred, c.Opts.Now()); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// openAIFastPath decides, with one linear key scan and without decoding nested
// JSON, whether the client body can be forwarded as-is; if not it splices only
// the top-level members that must change.
func openAIFastPath(p *Provider, upstreamModel string, body []byte, out *Outbound) (nb []byte, dropped []string, passthrough, stream bool, err error) {
	var ops []PatchOp
	var msgSpan []byte
	sawStream, sawUsage := false, false
	var spanBuf [24]KeySpan
	spans := spanBuf[:0]
	err = ScanTopLevel(body, func(k KeySpan) bool {
		spans = append(spans, k)
		switch k.Key {
		case "model":
			v := body[k.ValStart:k.ValEnd]
			if len(v) < 2 || string(v[1:len(v)-1]) != upstreamModel {
				q, _ := json.Marshal(upstreamModel)
				ops = append(ops, PatchOp{Key: "model", Value: q})
			}
			return true
		case "messages":
			msgSpan = body[k.ValStart:k.ValEnd]
			return true
		case "stream":
			sawStream = true
			stream = string(body[k.ValStart:k.ValEnd]) == "true"
		case "usage":
			sawUsage = true
		}
		if !p.hasOps {
			return true
		}
		for _, d := range p.DropParams {
			if d == k.Key {
				ops = append(ops, PatchOp{Key: d, Delete: true})
				dropped = append(dropped, strings.Clone(k.Key))
				return true
			}
		}
		for _, r := range p.RenameParams {
			if r.From == k.Key {
				ops = append(ops, PatchOp{Key: r.From, RenameTo: r.To})
				return true
			}
		}
		return true
	})
	if err != nil {
		return nil, nil, false, false, fmt.Errorf("request is not a JSON object: %w", err)
	}
	if len(msgSpan) == 0 || msgSpan[0] != '[' {
		return nil, nil, false, false, errors.New("request has no messages array")
	}
	// Duplicate top-level keys are ambiguous: a rewriter could patch one copy
	// while an upstream parser reads the other. Reject them before any splice.
	// (Baton's ingress scanner already rejects duplicates; this keeps the
	// library safe when used directly.)
	for i := range spans {
		for j := i + 1; j < len(spans); j++ {
			if spans[i].Key == spans[j].Key {
				return nil, nil, false, false, errors.New(fmt.Sprintf("request contains duplicate top-level key %q", spans[i].Key))
			}
		}
	}
	// Trigger-gated message quirks: only pay for message rewriting when the
	// cheap byte test says the quirk can actually apply.
	if q := p.Quirks; q&(QuirkDeveloperToSystem|QuirkFlattenContent|QuirkStripNullMessageFields) != 0 {
		dev, nulls, lists, err := messageTriggers(msgSpan)
		if err != nil {
			return nil, nil, false, false, err
		}
		trig := (q&QuirkDeveloperToSystem != 0 && dev) || (q&QuirkFlattenContent != 0 && lists) ||
			(q&QuirkStripNullMessageFields != 0 && nulls)
		if trig {
			nm, rerr := rewriteMessages(msgSpan, q)
			if rerr != nil {
				return nil, nil, false, false, rerr
			}
			ops = append(ops, PatchOp{Key: "messages", Value: nm})
		}
	}
	if p.Quirks&QuirkStreamFalseExplicit != 0 && !sawStream {
		ops = append(ops, PatchOp{Key: "stream", Value: []byte("false")})
	}
	if p.Quirks&QuirkOpenRouterUsage != 0 && !sawUsage {
		ops = append(ops, PatchOp{Key: "usage", Value: []byte(`{"include":true}`)})
	}
	if len(ops) == 0 {
		return body, nil, true, stream, nil // zero-copy passthrough
	}
	bp := bufPool.Get().(*[]byte)
	nb = PatchSpans(body, spans, ops, (*bp)[:0])
	*bp = nb
	out.buf = bp
	// Response is still OpenAI wire format, so it can be relayed untouched.
	return nb, dropped, true, stream, nil
}

// messageTriggers walks only the top level of each message object (role,
// content type, null members). Message strings are hopped over with memchr, so
// the cost is proportional to the number of messages, not their length.
func messageTriggers(span []byte) (developer, nulls, listContent bool, err error) {
	i := skipSpace(span, 0)
	if i >= len(span) || span[i] != '[' {
		return false, false, false, errors.New("messages is not an array")
	}
	i = skipSpace(span, i+1)
	for i < len(span) && span[i] != ']' {
		var end int
		var e error
		if span[i] == '{' {
			end, e = scanObjectAt(span, i, func(k KeySpan) bool {
				v := span[k.ValStart:k.ValEnd]
				switch {
				case len(v) == 4 && string(v) == "null":
					nulls = true
				case len(k.Key) == 4 && k.Key == "role" && string(v) == `"developer"`:
					developer = true
				case k.Key == "content" && len(v) > 0 && v[0] == '[':
					listContent = true
				}
				return true
			})
		} else {
			end, e = skipValue(span, i)
		}
		if e != nil {
			return false, false, false, e
		}
		i = skipSpace(span, end)
		if i < len(span) && span[i] == ',' {
			i = skipSpace(span, i+1)
		}
	}
	return developer, nulls, listContent, nil
}

func rewriteMessages(span []byte, q Quirk) ([]byte, error) {
	var msgs []map[string]json.RawMessage
	if err := json.Unmarshal(span, &msgs); err != nil {
		return nil, fmt.Errorf("messages: %w", err)
	}
	for _, m := range msgs {
		if q&QuirkDeveloperToSystem != 0 && string(m["role"]) == `"developer"` {
			m["role"] = json.RawMessage(`"system"`)
		}
		if q&QuirkFlattenContent != 0 {
			if c, ok := m["content"]; ok && len(bytes.TrimSpace(c)) > 0 && bytes.TrimSpace(c)[0] == '[' {
				if txt, ok := ContentText(c); ok {
					b, _ := json.Marshal(txt)
					m["content"] = b
				}
			}
		}
		if q&QuirkStripNullMessageFields != 0 {
			for k, v := range m {
				if string(bytes.TrimSpace(v)) == "null" {
					delete(m, k)
				}
			}
		}
	}
	return json.Marshal(msgs)
}

// TranslateResponse converts a non-stream upstream body into the OpenAI wire
// format. On passthrough it returns the body unchanged.
func (o *Outbound) TranslateResponse(body []byte) ([]byte, *Usage, error) {
	if !o.Translated {
		return body, sniffUsage(body), nil
	}
	resp, err := o.Provider.engine.DecodeResponse(body, o.Provider, o.UpstreamModel)
	if err != nil {
		return nil, nil, err
	}
	if resp.Model == "" {
		resp.Model = o.UpstreamModel
	}
	if o.ToolNames != nil {
		for i := range resp.Choices {
			for j := range resp.Choices[i].Message.ToolCalls {
				f := &resp.Choices[i].Message.ToolCalls[j].Function
				f.Name = o.ToolNames.Original(f.Name)
			}
		}
	}
	b, err := json.Marshal(resp)
	return b, resp.Usage, err
}

func sniffUsage(body []byte) *Usage {
	raw, ok := TopLevelValue(body, "usage")
	if !ok {
		return nil
	}
	var u Usage
	if json.Unmarshal(raw, &u) != nil {
		return nil
	}
	return &u
}

// deterministicToolCallID derives a stable id for providers that do not return
// one (Gemini, Ollama) so session replay and caching stay reproducible.
// LiteLLM uses random UUIDs here.
func deterministicToolCallID(seed string, index int) string {
	var h uint64 = 1469598103934665603
	for i := 0; i < len(seed); i++ {
		h ^= uint64(seed[i])
		h *= 1099511628211
	}
	h ^= uint64(index + 1)
	h *= 1099511628211
	return "call_" + strconv.FormatUint(h, 36)
}

// compactJSON returns the compact form of a JSON value (tool arguments).
func compactJSON(raw []byte) string {
	var b bytes.Buffer
	if json.Compact(&b, raw) != nil {
		return string(raw)
	}
	return b.String()
}

// finish reason vocabulary shared by the engines (superset of LiteLLM's table,
// plus Cohere TOOL_CALL which LiteLLM leaves unmapped).
func mapFinish(reason string, hasToolCalls bool) string {
	if hasToolCalls {
		switch reason {
		case "", "stop", "STOP", "end_turn", "tool_use", "TOOL_CALL", "tool_calls", "COMPLETE":
			return "tool_calls"
		}
	}
	switch reason {
	case "stop", "end_turn", "stop_sequence", "STOP", "COMPLETE", "STOP_SEQUENCE", "eos", "eos_token", "":
		return "stop"
	case "length", "max_tokens", "MAX_TOKENS", "model_context_window_exceeded":
		return "length"
	case "tool_use", "tool_calls", "TOOL_CALL":
		return "tool_calls"
	case "content_filter", "content_filtered", "refusal", "guardrail_intervened", "SAFETY", "RECITATION",
		"BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "ERROR_TOXIC", "LANGUAGE", "IMAGE_SAFETY":
		return "content_filter"
	}
	return "stop"
}
