<p align="center">
  <img src="assets/brand/header.svg" alt="Baton — the lightweight, agent-native AI inference gateway" width="880">
</p>

<p align="center">
  <a href="https://github.com/yashlabs-trying/baton/releases"><img alt="Release" src="https://img.shields.io/github/v/release/yashlabs-trying/baton?include_prereleases&sort=semver&label=release"></a>
  <a href="https://github.com/yashlabs-trying/baton/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/yashlabs-trying/baton/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="go.mod"><img alt="Built with Go 1.26" src="https://img.shields.io/badge/go-1.26-00ADD8"></a>
  <a href="docs/getting-started/installation.md"><img alt="Platforms: Linux, macOS, Windows" src="https://img.shields.io/badge/platforms-linux%20%7C%20macOS%20%7C%20windows-555"></a>
  <a href="docs/deployment/docker.md"><img alt="Container: ghcr.io" src="https://img.shields.io/badge/container-ghcr.io-555"></a>
</p>

# Baton

**The lightweight, agent-native AI inference gateway.**

Baton sits between your AI agents and the inference servers you run (vLLM,
SGLang, llama.cpp or any OpenAI-compatible server). It speaks the OpenAI API
on both sides and adds what agent traffic needs at that boundary: tool calls
that are parsed strictly and checked against the request's JSON Schema before
delivery, explicit handling of invalid model output, error codes a client can
act on, streams that never expose half a tool call, credential and tenant
limits, and bounded resource use.

Baton does not run models and does not make inference faster. With a real
model on a GPU it delivers the same throughput as calling vLLM directly and
adds about 1 ms to time-to-first-token at low concurrency, as a single static
Go binary that used about 20–30 MiB of memory under live load.

> **Status: public beta — `v0.3.0-rc.1`.** The default request path is
> qualified on live GPU inference. Optional and experimental features are
> labelled as such below. See [Status and roadmap](#status-and-roadmap).

[Why Baton](#why-baton) ·
[Architecture](#architecture) ·
[Capabilities](#capabilities) ·
[Performance](#performance) ·
[Quick start](#quick-start) ·
[Installation](#installation) ·
[Integrations](#integrations) ·
[Configuration](#configuration) ·
[Security and reliability](#security-and-reliability) ·
[Status and roadmap](#status-and-roadmap) ·
[Community](#community) ·
[Documentation](docs/README.md)

## Why Baton

A chat request is one round trip. An agent turn is not: one session calls the
model dozens of times, declares tens to hundreds of tools, streams partial
output, executes the model's tool calls against real systems and keeps going
for minutes. That changes what the layer in front of the model has to
guarantee.

| Agent requirement | What Baton does |
|---|---|
| **Tool-call correctness** | Buffers streamed tool-call fragments, parses them with a strict byte-level JSON scanner (duplicate keys, invalid numbers, invalid UTF-8 and truncation are detected, never guessed), validates arguments against the client's JSON Schema, then releases the calls together. |
| **Predictable handling of bad model output** | When a model calls an undeclared tool or breaks the schema, one explicit policy applies: deliver unchanged with diagnostic headers (default), reject with HTTP 422, or regenerate within a bound. No silent rewrite, no misleading 502. |
| **Errors a client can act on** | 422 for unusable model output, 429 per credential, 503 gateway overload, 504 deadlines, 502 only for upstream failures, each with a typed `error.code` and an `X-Baton-Dispatch` header saying whether the request reached the model. |
| **Streaming integrity** | Text streams through as it arrives; tool calls are released only after validation; a stream ends with `[DONE]` or a typed error event. |
| **Connection management** | Upstream pool defaults sized for self-hosted servers' short keep-alive. In a reproduction through an SSH tunnel, a 90 s pool produced 23 upstream 502s in 960 bursty requests; the default produced none. |
| **Resource efficiency** | One process and one third-party Go module; about 20–30 MiB RSS and ~15 ms of CPU per request under live load at 32 clients (that figure includes idle background CPU). |
| **Tenant isolation** | Per-credential tenants, tool allowlists, rate and concurrency limits; optional per-tenant prefix-cache isolation on vLLM. |
| **Agent-specific optimizations, opt-in** | Large tool-catalog selection, a model-specific tool-argument repair and schema transforms. Off by default, each with published evidence and limits. |

General-purpose AI gateways focus on provider breadth, API-key management,
budgets, and routing or caching across hosted providers, and several do that
well. Baton focuses on the narrow boundary between an agent and a model you
host: what a tool call may look like when it reaches your agent, and what each
failure means. It is meant to be small enough to read and cheap enough to put
in front of every inference server.

## Architecture

```mermaid
flowchart TB
    C["Agents and applications<br/>OpenAI · Anthropic Messages · Responses clients"] --> API
    subgraph B["Baton — one process"]
        direction TB
        API["HTTP API<br/>/v1/chat/completions · /v1/messages · /v1/responses · /v1/models"]
        ADM["Admission<br/>bearer auth · rate limit · global and per-tenant gates · body and memory budget"]
        DEC["Strict decode → AgentIR<br/>single-pass scan · duplicate-key rejection · cached schema compile"]
        EXE["Execution<br/>native: upstream parses tool calls · raw: Baton renders the template and parses"]
        VAL["Tool-call transaction<br/>buffer · parse · validate · deliver / reject / regenerate"]
        OUT["Response<br/>text streams through · calls released together · typed errors"]
        API --> ADM --> DEC --> EXE --> VAL --> OUT
        OBS["Observability<br/>/metrics · content-free failure records · transport trace"]
    end
    EXE <-->|"pooled HTTP/1.1, raw body forwarded when possible"| U["Inference servers<br/>vLLM · SGLang · llama.cpp · OpenAI-compatible"]
    X["Opt-in, off by default<br/>tool selection · escape repair · schema transforms<br/>regeneration · cache isolation · connection replay"] -.-> EXE
```

A request is authenticated and admitted before its body is read, decoded once
by a strict single-pass scanner into a canonical request (AgentIR), and sent
upstream over a pooled transport. In the common case Baton forwards the
client's own bytes; a model alias is spliced in place rather than re-encoded.
Text streams back as it arrives. Tool-call fragments are held, parsed and
validated, then released as one unit or handled by the invalid-output policy.
Nothing is retried or regenerated after the first byte reaches the client.

More: [architecture overview](docs/architecture/overview.md) ·
[request lifecycle](docs/architecture/request-lifecycle.md) ·
[deep dive with source references](docs/architecture/deep-dive.md).

## Capabilities

**Qualified** — on the default path, covered by tests plus live or replayed evidence:

| Capability | Evidence |
|---|---|
| OpenAI Chat Completions: streaming and non-streaming, tools, `tool_choice`, parallel calls, usage | live GPU qualification; test suite |
| Strict tool-call parsing and JSON-Schema validation before delivery | parser corpora and fuzzing; live qualification |
| Invalid-output policies `deliver` (default), `reject` (422), `regenerate` | replay of 18 recorded live events; fuzzing |
| HTTP semantics 422 / 429 / 503 / 504 / 502 with dispatch state | 27-case network fault matrix |
| Bearer auth, per-credential tenants and tool allowlists, rate, concurrency and memory admission | test suite; container smoke test |
| Upstream cancellation on client disconnect and deadline | live GPU (vLLM back to 0 running requests within 0.22 s); fault matrix |
| Graceful drain on SIGTERM | live stress test; container smoke test |
| vLLM upstream (Qwen2.5-7B-Instruct-AWQ, Hermes tool parser) | live qualification on vLLM 0.34.0 |

**Optional** — implemented and tested, off unless configured:

| Capability | Notes |
|---|---|
| TLS termination (TLS 1.2+) | or terminate at a reverse proxy |
| Model aliases | extra client-visible model names |
| Per-tenant prefix-cache isolation (`backend.cache_isolation`) | vLLM `cache_salt`; live-verified |
| Bounded regeneration (`reliability.regeneration`) | re-asks only before any byte is sent |
| Lossless schema coercion (`reliability.schema_coercion`) | e.g. `"10"` → `10` when the schema says integer |
| Session budgets and a JSONL turn journal | hashes and counts only, never prompt text |
| Anthropic Messages and OpenAI Responses (stateless subset) | fixture-tested; no live agent run |
| Replica pools; SGLang and llama.cpp upstreams | tested against mocks or on CPU; not GPU-qualified |

**Experimental** — off by default; read [experimental features](docs/reference/experimental-features.md) before enabling:

| Feature | What was measured | Main limit |
|---|---|---|
| Large tool-catalog selection (`tool_catalog`) | keeps 500–1,000-tool catalogs answerable in a 16k context | required-tool retention 97.4% at 100 tools (k=16), not 99% |
| `write_file` escape repair (`tool_argument_repair`) | verified agent tasks 20/60 → 32/60 for one model and runtime | model-specific; deliberately misses ambiguous cases |
| Model-aware schema transforms (`schema_intelligence`) | profile-pinned | one profile |
| Hosted-provider compatibility engine (`providers`, `routes`) | contract tests against mocks | not verified against live providers |
| Stale-connection replay (`backend.connection_replay`) | fault matrix | can run an inference twice |

**Not supported:** running models; KV-cache-aware multi-node routing;
per-key budgets and other governance features; MCP; a web UI; executing tools
(Baton never executes them).

## Performance

Four kinds of measurement, reported separately. Methodology, raw data and
reproduction steps: [docs/benchmarks](docs/benchmarks/README.md).

### 1. Live GPU inference

vLLM 0.34.0 with Qwen2.5-7B-Instruct-AWQ on one NVIDIA RTX 2000 Ada (16 GB);
all gateways on the same host; streaming, ~740-token prompt, 96 output tokens,
temperature 0; 2 rounds with shuffled arm order, 380 requests per arm.
**Measured on the qualification build** (`0.2.0-ascension-fq`, Go code
identical to commit `4433b7e`). Release `0.3.0-rc.1` has not had its own
live GPU run; its valid-output path is
unchanged and its gateway-only performance matched `4433b7e` on 60 of 60
checks.

<p align="center"><img src="assets/benchmarks/live_ttft_p50.svg" alt="Median time to first token by concurrency (1, 4, 8, 16, 32 clients): Direct vLLM 38, 56, 112, 155, 242 ms; Baton 39, 71, 110, 173, 280 ms; Bifrost 40, 72, 113, 166, 256 ms; LiteLLM 62, 126, 188, 297, 498 ms" width="760"></p>

| | Direct vLLM | Baton | Bifrost 2.7.0 | LiteLLM 1.112.1 |
|---|---|---|---|---|
| TTFT p50, 1 client | 38 ms | 39 ms | 40 ms | 62 ms |
| TTFT p50, 32 clients | 242 ms | 280 ms | **256 ms** | 498 ms |
| Throughput, 32 clients | 11.35 req/s | 11.39 req/s | 11.41 req/s | 9.00 req/s |
| Gateway RSS under load | — | **20–27 MiB** | 289–303 MiB | 550–552 MiB |
| Gateway CPU per request, 32 clients | — | **14.7 ms** | 27.3 ms | 73.2 ms |
| Streams completed | 380/380 | 380/380 | 380/380 | 380/380 |

Baton, Bifrost and direct vLLM are tied on throughput (within 0.5%; the GPU is
the bottleneck), and their latency differences are within run-to-run spread.
At 16 and 32 clients Bifrost's median TTFT was lower than Baton's in these
runs. LiteLLM ran as a default single-worker proxy and was slower here. Baton's
clear difference is memory and CPU. [Full results](docs/benchmarks/live-inference.md).

### 2. Gateway-only overhead (simulated upstream)

A mock upstream that answers immediately; one CPU core per gateway on a 2-vCPU
host. This measures only the gateway's own work and says nothing about
inference speed.

| 1 KiB request | Baton | Bifrost | LiteLLM |
|---|---|---|---|
| Added p50 latency, 1 client | 0.23 ms | 0.72 ms | 18.6 ms |
| Throughput, 32 clients (mock alone: 11,016 req/s) | 7,340 req/s | 1,805 req/s | 61 req/s |
| Idle RSS | 11 MiB | 321 MiB | 480 MiB |

Configurations differ: Bifrost ran with its default plugins and without auth,
LiteLLM with one worker. [Details and caveats](docs/benchmarks/gateway-performance.md).

### 3. Agent task completion

30 coding and data tasks × 2 repetitions, each verified by running the
produced files in a sandbox (Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0):

| Direct vLLM | LiteLLM | Baton, transparent | Baton + escape repair (opt-in) |
|---|---|---|---|
| 20/60 | 20/60 | 20/60 (0 wins, 0 losses vs Direct) | 32/60 (12 wins, 0 losses) |

The repair result is specific to this model and runtime; applying the same
rule in the client gave the same 32/60. It is not a general improvement.
[Details](docs/benchmarks/agent-correctness.md).

### 4. Release-candidate regression and stress (`0.3.0-rc.1`)

60/60 performance checks within pre-registered thresholds against the
qualification build; a 30-minute network soak of the release binary
(1.55 M requests, 0 failed); a 10-minute adversarial soak (75,839 requests
across 15 fault classes, 0 unexpected outcomes); 27/27 network fault cases;
reproducible release archives. [Details](docs/benchmarks/stress-and-regression.md).

## Quick start

Try Baton in a few minutes without a GPU, using the bundled mock upstream
(Python 3 standard library only). Run this from an extracted
[release archive](#installation), or from a source checkout after `make build`
(use `bin/baton` instead of `./baton`):

```bash
python3 examples/quickstart/mock_upstream.py &       # OpenAI-compatible mock on 127.0.0.1:8000

export BATON_TOKEN=dev-token
./baton -config examples/quickstart/baton.yaml &     # Baton on 127.0.0.1:8080

curl -s http://127.0.0.1:8080/v1/chat/completions \
  -H "Authorization: Bearer $BATON_TOKEN" -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5-0.5b-instruct","messages":[{"role":"user","content":"Hello Baton"}]}'
```

The response contains `"content":"Hello from the mock upstream. You said: Hello Baton"`.
Add `"stream":true` for server-sent events, add a `tools` array to get a
validated tool call, and put `bad-args` in the message to see an invalid call
delivered with `X-Baton-Invalid-Output: delivered`. Stop Baton with `kill %2`
(or Ctrl-C in its terminal); it drains in-flight requests and exits.

For a real model, point `backend.base_url` at your server — see
[examples/vllm](examples/vllm/README.md). Walkthrough:
[docs/getting-started/quickstart.md](docs/getting-started/quickstart.md).

## Installation

Each release has archives for **linux/amd64, linux/arm64, darwin/amd64,
darwin/arm64 and windows/amd64**. Each contains `baton`, `batonctl`, the
example configs, the model profiles and the quick-start example. A
`SHA256SUMS` file covers all archives.

```bash
VERSION=0.3.0-rc.1 OS=linux ARCH=amd64        # or OS=darwin, ARCH=arm64
BASE=https://github.com/yashlabs-trying/baton/releases/download/v$VERSION
curl -fsSLO "$BASE/baton_${VERSION}_${OS}_${ARCH}.tar.gz"
curl -fsSLO "$BASE/SHA256SUMS"
grep " baton_${VERSION}_${OS}_${ARCH}.tar.gz\$" SHA256SUMS | sha256sum -c -   # macOS: shasum -a 256 -c -
tar xzf "baton_${VERSION}_${OS}_${ARCH}.tar.gz" && cd "baton_${VERSION}_${OS}_${ARCH}"
./baton -version
```

**Docker** — published to GitHub Container Registry with each release
(linux/amd64 and linux/arm64), or built from a checkout:

```bash
docker pull ghcr.io/yashlabs-trying/baton:0.3.0-rc.1
docker build -t baton:local .
```

**From source** — Go 1.24 or newer (the `go` command fetches the pinned go1.26.11 toolchain automatically), no CGO:

```bash
git clone https://github.com/yashlabs-trying/baton && cd baton && make build   # → bin/baton, bin/batonctl
```

Windows, upgrading, uninstalling and running as a systemd service:
[docs/getting-started/installation.md](docs/getting-started/installation.md).
There are no package-manager distributions (Homebrew, apt, Scoop) yet.

## Integrations

Baton is an OpenAI-compatible endpoint: set the client's base URL to
`http://<baton-host>/v1` and its API key to a Baton token.

```python
import os
from openai import OpenAI

client = OpenAI(base_url="http://127.0.0.1:8080/v1", api_key=os.environ["BATON_TOKEN"])
```

| Integration | Status | Guide |
|---|---|---|
| OpenAI Python SDK, OpenAI JS/TS SDK, Go `net/http`, curl | tested for this release against the mock upstream | [examples](examples/README.md) |
| vLLM (Hermes tool parser) | live-qualified on vLLM 0.34.0 | [vLLM](docs/integrations/vllm.md) |
| SGLang, llama.cpp server | adapters tested against mocks or on CPU | [SGLang](docs/integrations/sglang.md) · [llama.cpp](docs/integrations/llamacpp.md) |
| OpenCode | one live task on a CPU model | [agent frameworks](docs/integrations/agent-frameworks.md) |
| Other frameworks that accept an OpenAI base URL (LangChain, LlamaIndex, …) | expected to work; not tested | [agent frameworks](docs/integrations/agent-frameworks.md) |
| Hosted providers through the compatibility engine | experimental; contract-tested against mocks only | [hosted providers](docs/integrations/hosted-providers.md) |

Baton needs a model profile for the model it serves. Five are shipped
(Qwen2.5 0.5B, 7B and Coder 7B; Llama 3.1 8B; Hermes 3 8B), and a native-only
profile for another model is a few lines of YAML
([example](examples/configurations/custom-model/)).

## Configuration

```yaml
server:  { addr: "127.0.0.1:8080" }
auth:    { required: true, tokens: [ { token_env: BATON_TOKEN, id: app, tenant: app } ] }
model:   { id: qwen2.5-7b-instruct-awq }              # a profile under profiles/models
backend: { type: openai, base_url: "http://127.0.0.1:8000", model: qwen2.5-7b-instruct-awq,
           allowed_backend_hosts: ["127.0.0.1"] }
```

Everything else has a documented default. Unknown keys are rejected, and
`batonctl configcheck -config <file>` validates a file without starting the
server. Reference: [docs/configuration](docs/configuration/reference.md) —
upstreams, aliases, authentication, timeouts, connection settings, limits,
logging, the invalid-output policy and experimental flags.

## Security and reliability

- **Credentials.** Client tokens and upstream keys come from environment
  variables, are compared in constant time, and are never forwarded or logged.
  Upstream error bodies are redacted. A leak scan of every gateway log from the
  qualification and the release container found no credentials.
- **Authentication and limits.** Bearer tokens map to tenants. Per-tenant tool
  allowlists apply to every request, including under the `deliver` policy.
  Rate, concurrency and body-size limits apply before the body is read.
- **Failures.** Typed errors, `X-Baton-Dispatch` on upstream failures, one
  content-free `request_failed` log record per 5xx, no retry after the first
  byte, no replay unless enabled.
- **Cancellation.** Client disconnects and deadlines cancel the upstream generation.
- **Streaming.** Tool calls are never streamed before they validate. A stream
  can still end with an error event after text was sent; clients must handle it.
- **Limits of the guarantee.** Baton does not execute tools, sandbox anything,
  or establish that a schema-valid call is the right action. Your agent must
  still authorize each call before executing it.

Do not expose Baton to the internet without authentication, TLS and an
`allowed_backend_hosts` list:
[production checklist](docs/deployment/production-checklist.md) ·
[security model](docs/security.md) · report vulnerabilities through
[SECURITY.md](SECURITY.md).

## Status and roadmap

Baton is in **public beta**. The default path — admission, strict decoding,
native execution against vLLM, tool-call validation, the invalid-output
policies, streaming and error semantics — has live GPU evidence and a
release-gate regression suite. Features marked optional or experimental have
narrower evidence. The evidence behind every claim, including failed
experiments, is in [`reports/`](reports/README.md).

Planned, without dates: a live re-qualification of the release build;
forwarding `X-Request-ID` upstream; better tool-selection recall; live
qualification of SGLang and a second model family; a module path that
matches the repository so `go install` works.
[Roadmap](docs/roadmap.md) · [known limitations](docs/known-limitations.md).

## Community

- **Bugs and feature requests:** [GitHub issues](https://github.com/yashlabs-trying/baton/issues) (templates provided).
- **Benchmark results and reproductions:** use the *Benchmark report* issue
  template. How to reproduce each published number:
  [docs/benchmarks/reproducibility.md](docs/benchmarks/reproducibility.md).
- **Code:** see [CONTRIBUTING.md](CONTRIBUTING.md). `make verify` runs the
  same Go checks as CI.
- **Security:** report privately; see [SECURITY.md](SECURITY.md).
- **Conduct:** [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

Licensed under the [Apache License 2.0](LICENSE).
