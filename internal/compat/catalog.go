package compat

// Catalog is the complete, compiled provider surface. Definitions include
// aliases and deployments; UniqueProviders counts canonical providers only.
type Catalog struct {
	Registry        *Registry
	Definitions     int
	UniqueProviders int
	Aliases         map[string]string
}

// AllProviders is the ordered definition set used by Baton. It never contains
// duplicate names; Compile rejects any collision at boot.
func AllProviders() []ProviderSpec {
	out := make([]ProviderSpec, 0, len(GeneratedProviders)+len(ExtraProviders))
	out = append(out, GeneratedProviders...)
	out = append(out, ExtraProviders...)
	return out
}

// aliasTargets maps non-canonical integration names to the canonical provider.
// Model names and deployments are not providers and are never counted twice.
var aliasTargets = map[string]string{
	"aiohttp_openai":      "openai",        // OpenAI-compatible HTTP client variant
	"ai21_chat":           "ai21",          // legacy alias
	"cohere_chat":         "cohere",        // legacy alias
	"litellm_proxy":       "openai",        // gateway deployment, not a provider
	"custom_openai":       "custom_openai", // user-supplied endpoint; unique configuration surface
	"ollama":              "ollama_chat",   // non-chat Generate endpoint alias
	"siliconflow_cn":      "siliconflow",   // regional deployment
	"vertex_ai_beta":      "vertex_ai",     // API version deployment
	"hosted_vllm":         "vllm",          // deployment of vLLM
	"docker_model_runner": "llamacpp",      // deployment of llama.cpp
	"bedrock_mantle":      "bedrock",       // AWS Bedrock OpenAI-compatible surface
}

// CanonicalProvider returns the provider identity used for unique counts.
func CanonicalProvider(name string) string {
	if c, ok := aliasTargets[name]; ok {
		return c
	}
	return name
}

// NewCatalog compiles all definitions and computes the unique count.
func NewCatalog() (*Catalog, error) {
	reg, err := Compile(AllProviders())
	if err != nil {
		return nil, err
	}
	unique := make(map[string]struct{}, reg.Len())
	for _, n := range reg.Names() {
		unique[CanonicalProvider(n)] = struct{}{}
	}
	return &Catalog{
		Registry: reg, Definitions: reg.Len(), UniqueProviders: len(unique),
		Aliases: aliasTargets,
	}, nil
}
