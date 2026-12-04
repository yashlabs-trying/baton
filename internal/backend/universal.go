package backend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/yashlabs-opensource/baton/internal/compat"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// UniversalBackend adapts one compiled compat provider to Baton's Backend
// contract. It owns no retry, pool, session or accounting state: those remain in
// Transport and the gateway lifecycle.
type UniversalBackend struct {
	name           string
	provider       *compat.Provider
	engine         *compat.Compat
	upstream       string
	creds          compat.Credentials
	tr             *Transport
	caps           Capabilities
	policy         compat.CapabilityPolicy
	includeRF      bool
	onPrepare      func(PrepareStats)
	tokenSource    compat.TokenSource
	credsForTenant func(string) (compat.Credentials, bool)
}

// PrepareStats exposes the fast-path decision for telemetry. It contains no
// request content or credentials.
type PrepareStats struct {
	Provider     string
	Passthrough  bool
	Translated   bool
	Dropped      []string
	RequestBytes int
	// SchemaChanges are the provider tool-schema translations and recorded
	// relaxations applied to this request.
	SchemaChanges []compat.SchemaChange
}

type UniversalOptions struct {
	Name      string
	Provider  *compat.Provider
	Engine    *compat.Compat
	Upstream  string
	Creds     compat.Credentials
	Transport *Transport
	Caps      Capabilities
	// CapabilityPolicy defaults to allow_unknown for self-hosted/open models.
	CapabilityPolicy compat.CapabilityPolicy
	// IncludeResponseFormat is true only when the provider contract preserves it.
	IncludeResponseFormat bool
	OnPrepare             func(PrepareStats)
	TokenSource           compat.TokenSource
	// CredentialsForTenant, when set, must return tenant-scoped credentials.
	// Returning false rejects the request rather than falling back to another
	// tenant's key.
	CredentialsForTenant func(tenant string) (compat.Credentials, bool)
}

func NewUniversalBackend(opt UniversalOptions) (*UniversalBackend, error) {
	if opt.Provider == nil || opt.Engine == nil {
		return nil, errors.New("universal backend requires a provider and engine")
	}
	if opt.Transport == nil {
		opt.Transport = NewTransport(TransportOptions{})
	}
	if opt.CapabilityPolicy == "" {
		opt.CapabilityPolicy = compat.PolicyAllowUnknown
	}
	if opt.Name == "" {
		opt.Name = opt.Provider.Name
	}
	return &UniversalBackend{
		name: opt.Name, provider: opt.Provider, engine: opt.Engine,
		upstream: opt.Upstream, creds: opt.Creds, tr: opt.Transport,
		caps: opt.Caps, policy: opt.CapabilityPolicy, includeRF: opt.IncludeResponseFormat,
		onPrepare: opt.OnPrepare, tokenSource: opt.TokenSource, credsForTenant: opt.CredentialsForTenant,
	}, nil
}

func (b *UniversalBackend) Name() string { return b.name }

// Capabilities reports StructuredOutput only when response_format is actually
// forwarded, so the gateway refuses a contract this backend would drop.
func (b *UniversalBackend) Capabilities() Capabilities {
	c := b.caps
	if !b.includeRF {
		c.StructuredOutput = false
	}
	return c
}

// Health performs no billable call. Provider URL and credential shape are
// validated at construction; liveness is observed by real requests.
func (b *UniversalBackend) Health(ctx context.Context) error {
	if b.provider.BaseURL == "" && b.creds.BaseURL == "" {
		return &Error{Code: "backend_unconfigured", Message: "provider requires a base URL"}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (b *UniversalBackend) capabilityRequest(ir *protocol.Request) compat.CapabilityRequest {
	cr := compat.CapabilityRequest{
		Model: b.upstream, Tools: len(ir.Tools) > 0, ToolChoice: ir.ToolChoice != nil,
		ParallelToolCalls: ir.ParallelToolCalls != nil,
		ResponseSchema:    ir.ResponseFormat != nil && ir.ResponseFormat.Mode == protocol.ResponseFormatJSONSchema,
		NativeStreaming:   ir.Stream,
	}
	for _, m := range ir.Messages {
		if m.Role == protocol.RoleSystem || m.Role == protocol.RoleDeveloper {
			cr.SystemMessages = true
		}
		if m.Reasoning != "" {
			cr.Reasoning = true
		}
		for _, c := range m.Content {
			switch c.Type {
			case protocol.ContentImage:
				cr.Vision = true
			case protocol.ContentInputAudio:
				cr.AudioInput = true
			}
		}
	}
	return cr
}

func (b *UniversalBackend) prepare(ctx context.Context, req *protocol.Request, stream bool) (*compat.Outbound, error) {
	if _, err := compat.CheckCapabilities(b.capabilityRequest(req), b.policy); err != nil {
		return nil, &protocol.CapabilityError{Feature: "provider_capability", Detail: err.Error()}
	}
	var body []byte
	if b.provider.Protocol == compat.ProtoOpenAIChat && len(req.RawBody) > 0 && req.Stream == stream {
		// Preserve the client's exact bytes; Prepare only splices the members
		// that must change.
		body = req.RawBody
	} else {
		var err error
		body, err = protocol.BuildOpenAIChatBody(req, stream, b.upstream, b.includeRF)
		if err != nil {
			return nil, err
		}
	}
	creds := b.creds
	if b.credsForTenant != nil {
		c, ok := b.credsForTenant(TenantFromContext(ctx))
		if !ok {
			return nil, &Error{Code: "auth_tenant_credentials_missing", Message: "no credentials configured for this tenant"}
		}
		creds = c
	}
	if b.tokenSource != nil {
		tok, err := b.tokenSource.Token(ctx)
		if err != nil {
			return nil, &Error{Code: "auth_token_error", Message: "credential refresh failed", Cause: err}
		}
		creds.APIKey = tok
	}
	out, err := b.engine.Prepare(b.provider, b.upstream, body, &creds)
	if err != nil {
		return nil, mapCompatPrepareError(err)
	}
	if b.onPrepare != nil {
		b.onPrepare(PrepareStats{
			Provider: b.provider.Name, Passthrough: out.Passthrough, Translated: out.Translated,
			Dropped: out.DroppedParams, RequestBytes: len(body), SchemaChanges: out.SchemaChanges,
		})
	}
	return out, nil
}

func mapCompatPrepareError(err error) error {
	if errors.Is(err, compat.ErrUnsupported) {
		return &protocol.CapabilityError{Feature: "provider_contract", Detail: err.Error()}
	}
	return &Error{Code: "provider_prepare_error", Message: err.Error(), Cause: err, Retryable: false}
}

func (b *UniversalBackend) send(ctx context.Context, out *compat.Outbound) (*http.Response, error) {
	// Body must outlive every pre-header retry; release only after this returns.
	secrets := credentialValues(out.Header)
	resp, err := b.tr.Post(ctx, out.URL, out.Header, out.Body)
	out.Release()
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		ue := compat.NormalizeError(out.Provider, resp.StatusCode, resp.Header, raw)
		return nil, &Error{
			Status: ue.Status, Code: "provider_" + ue.Kind.String(), Message: scrub(ue.Message, secrets),
			Retryable: ue.Retryable, RetryAfter: ue.RetryAfter,
		}
	}
	return resp, nil
}

func (b *UniversalBackend) Chat(ctx context.Context, req *protocol.Request) (*protocol.Response, error) {
	out, err := b.prepare(ctx, req, false)
	if err != nil {
		return nil, err
	}
	resp, err := b.send(ctx, out)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, b.tr.MaxResponseBytes()))
	if err != nil {
		return nil, &Error{Code: "backend_read_error", Message: err.Error(), Cause: err, Retryable: false}
	}
	canonical, usage, err := out.TranslateResponse(raw)
	if err != nil {
		return nil, &Error{Code: "provider_response_error", Message: err.Error(), Cause: err}
	}
	var wire protocol.OpenAIChatResponse
	if err := json.Unmarshal(canonical, &wire); err != nil {
		return nil, &Error{Code: "backend_bad_json", Message: err.Error(), Cause: err}
	}
	ir, err := protocol.OpenAIResponseToAgentIR(&wire)
	if err != nil {
		return nil, err
	}
	if usage != nil && (ir.Usage.PromptTokens == 0 && ir.Usage.CompletionTokens == 0) {
		ir.Usage = usageFromCompat(usage)
	}
	if ir.Usage.Source == "" {
		if usage != nil {
			ir.Usage.Source = "backend"
		} else {
			ir.Usage.Source = "unknown"
		}
	}
	return ir, nil
}

func (b *UniversalBackend) ChatStream(ctx context.Context, req *protocol.Request, emit func(protocol.StreamEvent) error) (*protocol.Usage, protocol.FinishReason, error) {
	out, err := b.prepare(ctx, req, true)
	if err != nil {
		return nil, "", err
	}
	secrets := credentialValues(out.Header)
	resp, err := b.send(ctx, out)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	dec := out.Provider.Engine().NewStreamDecoder(out.Provider, out.UpstreamModel)
	var usage protocol.Usage
	finish := protocol.FinishStop
	sawTerminal := false
	slots := newToolSlotTracker()

	chunkEmit := func(ch *compat.ChatChunk) error {
		if ch.Usage != nil {
			usage = usageFromCompat(ch.Usage)
			if err := emit(protocol.StreamEvent{Type: protocol.EventUsage, Usage: &usage}); err != nil {
				return err
			}
		}
		for _, choice := range ch.Choices {
			d := choice.Delta
			if d.Content != nil && *d.Content != "" {
				if err := emit(protocol.StreamEvent{Type: protocol.EventContentDelta, Content: *d.Content}); err != nil {
					return err
				}
			}
			if d.ReasoningContent != "" {
				if err := emit(protocol.StreamEvent{Type: protocol.EventReasoningDelta, Reasoning: d.ReasoningContent}); err != nil {
					return err
				}
			}
			for _, tc := range d.ToolCalls {
				idx := tc.Index
				slot, id, isNew := slots.assign(&idx, tc.ID)
				if isNew {
					if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallStart, ToolCall: &protocol.ToolCallStream{Index: slot, ID: id, Name: out.ToolNames.Original(tc.Function.Name)}}); err != nil {
						return err
					}
				}
				if tc.Function.Arguments != "" {
					if err := emit(protocol.StreamEvent{Type: protocol.EventToolCallArgs, ToolCall: &protocol.ToolCallStream{Index: slot, ID: id, ArgumentsDelta: tc.Function.Arguments}}); err != nil {
						return err
					}
				}
			}
			if choice.FinishReason != nil && *choice.FinishReason != "" {
				finish = protocol.FinishReason(*choice.FinishReason)
				sawTerminal = true
				if err := emit(protocol.StreamEvent{Type: protocol.EventFinish, Finish: finish}); err != nil {
					return err
				}
			}
		}
		return nil
	}
	res, err := compat.DecodeStream(dec, resp.Body, chunkEmit)
	if err != nil {
		return nil, "", scrubErr(mapCompatStreamError(err), secrets)
	}
	if res.FinishReason != "" {
		finish = protocol.FinishReason(res.FinishReason)
		sawTerminal = true
	}
	if !sawTerminal {
		return nil, "", &Error{Code: "backend_stream_incomplete", Message: "upstream stream ended without a finish reason", Retryable: false}
	}
	if usage.Source == "" {
		usage.Source = "backend"
	}
	if usage.TotalTokens == 0 {
		usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
	}
	return &usage, finish, nil
}

func mapCompatStreamError(err error) error {
	var ue *compat.UpstreamError
	if errors.As(err, &ue) {
		return &Error{Status: ue.Status, Code: "provider_" + ue.Kind.String(), Message: ue.Message, Retryable: ue.Retryable, RetryAfter: ue.RetryAfter}
	}
	if errors.Is(err, compat.ErrUnsupported) {
		return &protocol.CapabilityError{Feature: "provider_stream", Detail: err.Error()}
	}
	return &Error{Code: "backend_stream_error", Message: err.Error(), Cause: err}
}

func usageFromCompat(u *compat.Usage) protocol.Usage {
	out := protocol.Usage{
		Source: "backend", PromptTokens: u.PromptTokens, CompletionTokens: u.CompletionTokens,
		TotalTokens: u.TotalTokens,
	}
	if u.PromptTokensDetails != nil {
		out.CachedTokens = u.PromptTokensDetails.CachedTokens
		out.CacheObserved = true
	}
	if u.CompletionTokensDetails != nil {
		out.ReasoningTokens = u.CompletionTokensDetails.ReasoningTokens
	}
	if out.TotalTokens == 0 {
		out.TotalTokens = out.PromptTokens + out.CompletionTokens
	}
	return out
}

func (b *UniversalBackend) RawCompletionStream(ctx context.Context, prompt string, sampling protocol.Sampling, emit func(string) error) (*protocol.Usage, protocol.FinishReason, error) {
	return nil, "", &protocol.CapabilityError{Feature: "raw_completion", Detail: "provider " + b.name + " is chat-only"}
}
