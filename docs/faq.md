# FAQ

**Does Baton make inference faster?**
No. Baton does not run models. With a real model it delivers the same
throughput as calling vLLM directly and adds about 1 ms to time-to-first-token
at low concurrency. Its gateway-only numbers (thousands of requests per
second against a mock) measure the gateway's own cost, not inference speed.

**Why put a gateway in front of vLLM at all?**
For what vLLM does not do at the agent boundary: strict validation of tool
calls against the request's schemas before delivery, explicit handling of
invalid model output, error codes that tell an agent what to do next,
credentials and tenants with tool allowlists and limits, upstream
cancellation, and content-free observability. If you need none of that, call
vLLM directly.

**How is it different from LiteLLM, Bifrost or other AI gateways?**
Those focus on breadth: many hosted providers, keys and budgets, routing,
caching, governance, and in some cases MCP. Baton focuses on the boundary
between agents and models you host, with a small codebase and footprint. On
live inference Baton and Bifrost were tied on latency and throughput, and
Bifrost's median TTFT was lower at 16–32 clients in our runs; Baton used about
a tenth of the memory. Both have the features the other lacks. See
[benchmarks](benchmarks/README.md).

**Does Baton fix bad tool calls?**
Mostly it detects them. It applies only unambiguous structural repairs
(trailing commas, unescaped control characters, truncated closing brackets),
each recorded and re-validated. Everything else is delivered flagged
(default), rejected with 422, or regenerated, as you configure. The one
semantic repair (`write_file` escapes) is experimental, off by default and
model-specific.

**What happens when the model calls a tool that does not exist?**
With the default policy the call is returned exactly as the model produced it,
with `X-Baton-Invalid-Output: delivered` and `X-Baton-Error-Code: unknown_tool`,
so your agent can respond as it would against vLLM directly. With
`invalid_output: reject` the request fails with 422. A tool outside the
credential's allowlist is never delivered.

**Which models are supported?**
Any model your inference server can serve with tool parsing, through a
native-only profile (a few lines of YAML). Five profiles are shipped. Live
evidence exists for Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0 only.

**Does it work with SGLang, llama.cpp, TGI, Ollama?**
SGLang and llama.cpp have adapters and shipped configs, tested against mocks
or on CPU; neither is GPU-qualified. Other servers with an OpenAI-compatible
`/v1/chat/completions` should work on the native path but are untested.

**Can clients use Anthropic or Responses-API SDKs?**
Baton has `/v1/messages` and `/v1/responses` front doors implementing
documented subsets, tested with fixtures. Real Claude Code or Codex traffic
has not been run through them.

**Does Baton log prompts?**
No. Logs and metrics contain ids, codes, counts and hashes only, and prompt
persistence cannot be enabled.

**Can I run several Baton instances?**
Yes, behind any load balancer. Each instance enforces its own limits and
budgets; nothing is shared between instances.

**Is it production-ready?**
It is a public beta. The default path has live GPU and stress evidence on one
model and GPU type; see [known limitations](known-limitations.md) and the
[production checklist](deployment/production-checklist.md) before you rely on it.

**Which Go version?**
Release binaries and the image are built with Go 1.26.11. The module's
language line is `go 1.24`, so any Go 1.24+ can build it; the `go` command
fetches the pinned toolchain automatically.

**Why can't I `go install` it?**
The Go module path (`github.com/yashlabs-opensource/baton`) differs from the
repository path, so `go install` cannot resolve it. Use a release archive, the
container image or `make build` from a clone.
