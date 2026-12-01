package compat

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Protocol identifies a shared wire-protocol engine. Every provider is bound
// to exactly one; adding a provider never adds a protocol.
type Protocol uint8

const (
	ProtoOpenAIChat Protocol = iota + 1
	ProtoOpenAIResponses
	ProtoAnthropicMessages
	ProtoGeminiGenerateContent
	ProtoBedrockConverse
	ProtoCohereV2Chat
	ProtoOllamaChat
)

func (p Protocol) String() string {
	switch p {
	case ProtoOpenAIChat:
		return "openai_chat"
	case ProtoOpenAIResponses:
		return "openai_responses"
	case ProtoAnthropicMessages:
		return "anthropic_messages"
	case ProtoGeminiGenerateContent:
		return "gemini_generate_content"
	case ProtoBedrockConverse:
		return "bedrock_converse"
	case ProtoCohereV2Chat:
		return "cohere_v2_chat"
	case ProtoOllamaChat:
		return "ollama_chat"
	}
	return "unknown"
}

// Quirk is a small, named behaviour that cannot be expressed as a parameter
// table. Each one is implemented once and shared by every provider that sets it.
type Quirk uint32

const (
	// QuirkDeveloperToSystem rewrites role "developer" to "system" (LiteLLM does this
	// for every provider, including OpenAI; Baton only for providers that need it).
	QuirkDeveloperToSystem Quirk = 1 << iota
	// QuirkFlattenContent turns list-of-parts message content into a plain string.
	QuirkFlattenContent
	// QuirkStripNullMessageFields removes null-valued keys inside messages (Groq rejects them).
	QuirkStripNullMessageFields
	// QuirkStreamFalseExplicit sends "stream": false on non-streaming requests (cosmetic parity).
	QuirkStreamFalseExplicit
	// QuirkOpenRouterUsage adds {"usage":{"include":true}} so OpenRouter returns token usage.
	QuirkOpenRouterUsage
	// QuirkStripConverseModelPrefix removes LiteLLM's "converse/" routing prefix from Bedrock model ids.
	QuirkStripConverseModelPrefix
)

type AuthKind uint8

const (
	AuthNone AuthKind = iota
	AuthBearer
	AuthHeader   // custom header, Template with {api_key}
	AuthSigV4    // AWS Signature Version 4
	AuthAzureKey // api-key header (Azure OpenAI)
)

type AuthSpec struct {
	Kind     AuthKind
	Header   string // AuthHeader: header name
	Template string // AuthHeader: value template containing {api_key}
	Service  string // AuthSigV4: signing service name
}

type Header struct{ Name, Value string }

type Rename struct{ From, To string }

// ProviderSpec is the declarative, reviewable description of one provider. It
// is generated from PROVIDER_BEHAVIOR_RULES.json by cmd/batongen and compiled
// into the binary: nothing is parsed at request time.
type ProviderSpec struct {
	Name          string
	Protocol      Protocol
	BaseURL       string
	APIKeyEnv     []string
	ChatPath      string // appended to the base URL; may contain {model} and {api_version}
	BaseSuffix    string // appended to the base URL when missing (e.g. Mistral normalises to .../v1)
	StreamPath    string // optional; defaults to ChatPath
	StreamQuery   string // optional extra query for streaming (e.g. "alt=sse")
	Auth          AuthSpec
	StaticHeaders []Header
	DropParams    []string // provider never accepts these top-level OpenAI params
	RenameParams  []Rename // provider spells these differently
	Quirks        Quirk
	// Evidence
	Classification string // config_only | param_transform | auth_variant | protocol_engine
	LiteLLMHooks   []string
	Verification   string // registered | locally_verified | live_verified
	Source         string // provenance (LiteLLM class + file:line)
}

// Provider is a compiled ProviderSpec plus its bound engine.
type Provider struct {
	ProviderSpec
	engine     Engine
	base       *url.URL
	hasOps     bool // any drop/rename at all -> fast path must scan keys
	needsScan  bool
	needsModel bool // path contains {model}
}

func (p *Provider) Engine() Engine { return p.engine }

// Registry is immutable after Compile; lookups are a single map access and
// safe for unlimited concurrent readers.
type Registry struct {
	byName map[string]*Provider
	names  []string
}

// Compile validates every spec once at startup. Errors here are configuration
// bugs and should fail Baton's boot, never a request.
func Compile(specs []ProviderSpec) (*Registry, error) {
	r := &Registry{byName: make(map[string]*Provider, len(specs))}
	for i := range specs {
		s := specs[i]
		if s.Name == "" {
			return nil, fmt.Errorf("spec %d: empty name", i)
		}
		if _, dup := r.byName[s.Name]; dup {
			return nil, fmt.Errorf("duplicate provider %q", s.Name)
		}
		eng := engineFor(s.Protocol)
		if eng == nil {
			return nil, fmt.Errorf("provider %q: no engine for protocol %d", s.Name, s.Protocol)
		}
		chatDefaulted := s.ChatPath == ""
		if chatDefaulted {
			s.ChatPath = eng.DefaultPath(false)
		}
		if s.StreamPath == "" {
			if chatDefaulted {
				s.StreamPath = eng.DefaultPath(true)
			} else {
				s.StreamPath = s.ChatPath // an explicit path applies to both modes
			}
		}
		if s.Protocol == ProtoGeminiGenerateContent && s.StreamQuery == "" {
			s.StreamQuery = "alt=sse"
		}
		var base *url.URL
		if s.BaseURL != "" {
			u, err := url.Parse(strings.ReplaceAll(s.BaseURL, "{region}", "region"))
			if err != nil || u.Scheme == "" || u.Host == "" {
				return nil, fmt.Errorf("provider %q: bad base url %q", s.Name, s.BaseURL)
			}
			base = u
		}
		if s.Auth.Kind == AuthHeader && (s.Auth.Header == "" || !strings.Contains(s.Auth.Template, "{api_key}")) {
			return nil, fmt.Errorf("provider %q: header auth needs name and {api_key} template", s.Name)
		}
		for _, d := range s.DropParams {
			if d == "model" || d == "messages" {
				return nil, fmt.Errorf("provider %q: refusing to drop %q", s.Name, d)
			}
		}
		p := &Provider{ProviderSpec: s, engine: eng, base: base}
		p.hasOps = len(s.DropParams) > 0 || len(s.RenameParams) > 0
		p.needsModel = strings.Contains(s.ChatPath, "{model}") || strings.Contains(s.StreamPath, "{model}")
		r.byName[s.Name] = p
		r.names = append(r.names, s.Name)
	}
	sort.Strings(r.names)
	return r, nil
}

func (r *Registry) Get(name string) (*Provider, bool) {
	p, ok := r.byName[name]
	return p, ok
}

func (r *Registry) Len() int        { return len(r.byName) }
func (r *Registry) Names() []string { return r.names }

// Resolve splits "provider/model" (LiteLLM's convention). Baton's own router may
// resolve differently; this is only the default.
func (r *Registry) Resolve(model string) (*Provider, string, error) {
	i := strings.IndexByte(model, '/')
	if i <= 0 {
		return nil, "", fmt.Errorf("model %q has no provider prefix", model)
	}
	p, ok := r.byName[model[:i]]
	if !ok {
		return nil, "", fmt.Errorf("unknown provider %q", model[:i])
	}
	return p, model[i+1:], nil
}

// Upstream URL for this request.
func (p *Provider) URL(cred *Credentials, model string, stream bool) (string, error) {
	base := p.BaseURL
	if cred.BaseURL != "" {
		base = cred.BaseURL
	}
	if base == "" {
		// Fail fast. LiteLLM silently falls back to api.openai.com for
		// self-hosted providers (see fixtures/litellm_probes.json).
		return "", fmt.Errorf("provider %q: no base url configured", p.Name)
	}
	if strings.Contains(base, "{region}") {
		if cred.Region == "" {
			return "", fmt.Errorf("provider %q: region required", p.Name)
		}
		base = strings.ReplaceAll(base, "{region}", cred.Region)
	}
	if strings.Contains(base, "{project}") {
		if cred.Project == "" {
			return "", fmt.Errorf("provider %q: project required", p.Name)
		}
		base = strings.ReplaceAll(base, "{project}", cred.Project)
	}
	if p.BaseSuffix != "" && !strings.HasSuffix(strings.TrimRight(base, "/"), p.BaseSuffix) {
		base = strings.TrimRight(base, "/") + p.BaseSuffix
	}
	apiVersion := cred.APIVersion
	path := p.ChatPath
	if stream {
		path = p.StreamPath
	}
	if path == "{verbatim}" { // provider expects the full endpoint URL as its base
		path = ""
	}
	if p.needsModel {
		m := url.PathEscape(model)
		if p.Protocol == ProtoBedrockConverse {
			m = strings.ReplaceAll(m, ":", "%3A") // botocore form; also what gets SigV4-signed
		}
		path = strings.ReplaceAll(path, "{model}", m)
	}
	if strings.Contains(path, "{api_version}") {
		path = strings.ReplaceAll(path, "{api_version}", url.QueryEscape(apiVersion))
	}
	u := strings.TrimRight(base, "/") + path
	if stream && p.StreamQuery != "" {
		if strings.Contains(u, "?") {
			u += "&" + p.StreamQuery
		} else {
			u += "?" + p.StreamQuery
		}
	}
	return u, nil
}
