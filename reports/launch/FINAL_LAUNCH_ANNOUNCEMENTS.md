# Final launch communications — owner review

The GitHub pre-release is published. These announcement drafts have not been
posted to HN, X, LinkedIn or a blog. All live measurements refer to the earlier
qualification build.

## 1. GitHub release announcement

Baton is a lightweight, agent-native AI inference gateway: a single Go binary
between your agents and the inference servers you run (vLLM, SGLang,
llama.cpp, any OpenAI-compatible server). It validates tool calls against the
request's JSON Schema before delivery, makes invalid model output explicit,
returns error codes an agent can act on, and enforces credentials, tenants
and limits — with about 20–30 MiB of memory under live load.

This is the **first public release candidate (public beta)**.

## Highlights

- **Tool-call transaction.** Streamed tool-call fragments are buffered, parsed
  by a strict byte-level JSON scanner, validated against the client's schema,
  and released together. Text streams through without delay.
- **Explicit invalid-output policy.** `deliver` (default): the model's call is
  returned unchanged with `X-Baton-Invalid-Output: delivered` and a precise
  error code. `reject`: HTTP 422 with per-call violations. `regenerate`:
  bounded re-asks before any byte is sent.
- **Error semantics.** 422 unusable model output · 429 per credential · 503
  gateway full · 504 deadline · 502 only for upstream failures, with
  `X-Baton-Dispatch` saying whether the request reached the model.
- **Operational basics.** Bearer tokens mapped to tenants with tool
  allowlists, rate and concurrency limits, upstream cancellation on
  disconnect, graceful drain, Prometheus metrics, content-free logs.

## Measured (see docs/benchmarks)

Live, on the qualification build (`0.2.0-ascension-fq`, Go code identical to
`4433b7e`): vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, one RTX 2000 Ada 16 GB.

- Same throughput as direct vLLM at 1–32 clients; +1 ms median TTFT at 1 client.
- Throughput effectively tied with Bifrost 2.7.0; Bifrost recorded lower
  median TTFT at 16–32 clients. LiteLLM 1.112.1 single-worker proxy was slower.
- Gateway memory 20–27 MiB vs 289–303 MiB (Bifrost) and ~550 MiB (LiteLLM).
- Agent tasks: transparent by default (20/60 = Direct, 0 wins / 0 losses); the
  opt-in `write_file` escape repair reached 32/60 for this model and runtime.
  Applying the same repair in the client produced the same improvement.

This release was **not** re-run on a GPU. It passed a gateway-only regression
gate against the qualification build (60/60 checks), a 30-minute network soak
(1.55 M requests, 0 failed), a 27-case network fault matrix, fuzzing and a
replay of every recorded live invalid-output event.

## Upgrade notes (from 0.2.x)

- Invalid model tool calls are now **delivered and flagged by default**
  instead of failing with 502. Set `reliability.invalid_output: reject` to
  block them (HTTP 422).
- Deadlines now return **504**, per-credential limits **429**.
- Built with Go 1.26.11 (standard-library security fixes; the `go 1.24`
  language line is unchanged).

## Install

```bash
VERSION=0.3.0-rc.1 OS=linux ARCH=amd64     # darwin / arm64; Windows: .zip
curl -fsSLO https://github.com/yashlabs-trying/baton/releases/download/v$VERSION/baton_${VERSION}_${OS}_${ARCH}.tar.gz
curl -fsSLO https://github.com/yashlabs-trying/baton/releases/download/v$VERSION/SHA256SUMS
grep " baton_${VERSION}_${OS}_${ARCH}.tar.gz\$" SHA256SUMS | sha256sum -c -
```

Container: `docker pull ghcr.io/yashlabs-trying/baton:0.3.0-rc.1` (linux/amd64, linux/arm64).

Quick start without a GPU: [walkthrough](https://github.com/yashlabs-trying/baton/blob/main/docs/getting-started/quickstart.md).

## Known limitations

Live evidence covers one model family on one GPU type. Tool selection and the
escape repair are experimental and off by default. Anthropic Messages and
Responses front doors are fixture-tested subsets. Full list:
[known limitations](https://github.com/yashlabs-trying/baton/blob/main/docs/known-limitations.md).

Full changelog: [CHANGELOG](https://github.com/yashlabs-trying/baton/blob/main/CHANGELOG.md).

The later Go toolchain comparison initially passed 59/60 checks (0.94×
against a 0.95× throughput threshold). A ten-repetition confirmation measured
0.985×; both results are preserved.

Windows native execution was blocked by the verification host's Application
Control policy. macOS and ARM64 binaries were not executed on native hosts.


Release: https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1

## 2. Show HN

**Title:** Show HN: Baton, a lightweight Go inference gateway for AI agents

Hi HN. Baton sits between AI agents and self-hosted OpenAI-compatible inference
servers. It parses tool-call JSON, checks arguments against the request's
schema, buffers streamed tool fragments, and makes invalid output explicit.
The default policy delivers invalid model calls unchanged with diagnostic
headers; operators can instead reject or regenerate within a bound.

I wanted a small, inspectable inference boundary for repeated agent requests,
with clear errors, per-credential limits and low resource use. Baton does not
run models or execute tools. A schema-valid call is not necessarily the right
action, and callers remain responsible for tool execution.

In an earlier qualification build on vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ and
one RTX 2000 Ada, Baton used 20–27 MiB of gateway memory. Live throughput was
effectively tied with direct vLLM and Bifrost; Bifrost recorded lower median
TTFT at higher concurrency. These are scoped measurements, not a claim of
inference acceleration.

One opt-in repair improved task success from 20/60 to 32/60 in that setup.
Applying the same repair in the client gave the same improvement. It remains
off by default, along with the other experimental features.

This is a public beta under Apache-2.0. The final RC was not re-run on a GPU.
Linux/WSL and public Docker onboarding passed; Windows native execution was
blocked by this verification host's policy, and macOS/ARM64 have no native
execution qualification yet. Raw results, failed experiments and limitations
are included. I'd particularly value benchmark reports from other models
and hardware, including results where Baton does worse.

Release: https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1
GPU-free quick start: https://github.com/yashlabs-trying/baton/blob/main/docs/getting-started/quickstart.md

## 3. X single post

Baton 0.3.0-rc.1 is out: a lightweight Go inference gateway for AI agents. Tool-call schema checks, streaming, explicit errors and tenant limits. Public beta; no GPU needed for the mock quick start.
https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1

## 4. X technical thread

1/ Baton 0.3.0-rc.1 is a public beta: one Go binary between AI agents and self-hosted inference servers. Apache-2.0.
https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1

2/ Agent traffic is repeated inference plus executable tool calls. Baton checks tool-call JSON and arguments against the schema the client sent. Streamed tool fragments are buffered until validation; ordinary text streams through.

3/ Invalid model output has an explicit policy: deliver unchanged with diagnostic headers (default), reject with 422, or bounded regeneration. Baton does not execute tools, and schema validity does not establish that an action is safe or correct.

4/ Earlier qualification build: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, one RTX 2000 Ada. Baton used 20–27 MiB gateway memory; Bifrost 289–303 MiB; LiteLLM about 550 MiB. These results are scoped to that setup.

5/ Live throughput was effectively tied with direct vLLM and Bifrost. Bifrost had lower median TTFT at higher concurrency. Baton added about 1 ms median TTFT at one client. It does not accelerate GPU inference.

6/ Optional escape repair improved 20/60 to 32/60 task runs in that setup, with no paired losses. The same repair in the client did equally well. The improvement comes from the algorithm, not a universal gateway intelligence advantage.

7/ The final RC was not re-run on a GPU. Linux/WSL and public Docker onboarding passed. Windows execution was blocked by host policy; native macOS and ARM64 execution remain unverified. Experimental features stay off by default.

8/ Start with the GPU-free mock, inspect the raw evidence, or send a benchmark report from your setup—especially where Baton loses.
https://github.com/yashlabs-trying/baton/blob/main/docs/getting-started/quickstart.md

## 5. LinkedIn

I've released Baton 0.3.0-rc.1, a lightweight Go inference gateway for AI agents
using self-hosted models.

It focuses on the boundary between an agent and an inference server: parsing
tool-call JSON, checking arguments against the client's schema, handling
streaming, exposing invalid-output policies, and enforcing credentials and
limits. It does not execute tools or decide whether an action is safe.

In the earlier qualification build, a controlled vLLM/Qwen2.5-7B-AWQ test on
one RTX 2000 Ada measured 20–27 MiB gateway memory. Live throughput was
effectively tied with direct vLLM and Bifrost. Bifrost had lower median TTFT
at higher concurrency. Baton does not accelerate GPU inference.

This is a public beta under Apache-2.0. The final release candidate was not
re-run on a GPU. Linux/WSL and public Docker onboarding are verified;
Windows execution was blocked by host policy, and native macOS/ARM64 testing
remains outstanding. Experimental features are disabled by default.

The repository includes the methodology, raw evidence, failed experiments
and a quick start that needs no GPU. Feedback from other models and hardware
would be useful, especially measurements that challenge these results.

https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1

## 6. Technical launch article

**Title: A small inference boundary for agents: launching Baton**

An agent can make dozens of model calls during one task. It sends tool
schemas, receives streamed fragments, executes calls and feeds results back
to the model. A failure at the inference boundary can leave the caller with
an incomplete tool call, an opaque error, or uncertainty about whether a
request reached the upstream server.

Baton is a Go gateway for that boundary. It sits in front of self-hosted
OpenAI-compatible servers, with one third-party Go module and a deliberately
small operating footprint. Version 0.3.0-rc.1 is a public beta.

### Tool-call handling

Baton buffers streamed tool-call fragments, parses JSON strictly and checks
arguments against the schema supplied by the client. Ordinary text streams
through as it arrives. Duplicate keys, malformed numbers and truncation are
handled explicitly rather than silently guessed.

Validation does not mean every returned call is valid. The default invalid-
output policy delivers the model's call unchanged with diagnostic headers,
allowing the agent to recover. Operators can choose rejection with HTTP 422
or bounded regeneration. Authorization restrictions still apply. Baton does
not execute tools, and it cannot establish that a schema-valid action is safe.

### Failure semantics

The release distinguishes unusable model output (422), per-credential limits
(429), gateway overload (503), deadlines (504) and upstream failures (502).
Dispatch headers provide evidence about whether the upstream request was
sent; callers must use that evidence and their own operation semantics when
deciding to retry. Client disconnects cancel upstream work, and shutdown
drains requests within the configured limit.

### What the measurements show

The live results come from the earlier qualification build, on vLLM 0.34.0,
Qwen2.5-7B-Instruct-AWQ and one RTX 2000 Ada with 16 GB memory. At concurrency
32, measured throughput was 11.35 requests/s direct, 11.39 through Baton,
11.41 through Bifrost and 9.00 through the tested LiteLLM configuration.
These results put Baton, Bifrost and direct vLLM effectively level on throughput.

At concurrency 1, median TTFT was 38 ms direct, 39 ms through Baton, 40 ms
through Bifrost and 62 ms through LiteLLM. At concurrency 32, Bifrost's
256 ms median was lower than Baton's 280 ms. Baton's clearest measured
advantage was gateway resource use: 20–27 MiB RSS versus 289–303 MiB for
Bifrost and about 550 MiB for LiteLLM in this setup.

Gateway-only benchmarks use a simulated upstream and measure a different
thing. They must not be presented as GPU inference acceleration.

On the agent-task qualification, default transparent Baton changed no outcome:
20/60 successful runs, matching direct vLLM. Optional escape repair reached
32/60 with zero paired losses. The same repair applied by the client produced
the same improvement. Its value lies in a specific algorithm for a specific
failure pattern, not in universal gateway intelligence.

### What is qualified for this beta

The final RC was not live GPU-tested. Its evidence includes a 60/60 gateway
regression gate, a 1.55-million-request network soak with zero failures, and
the fault and qualification checks recorded in the repository. The later Go
toolchain comparison initially passed 59/60 checks: one throughput result
was 0.94× against a 0.95× threshold. A ten-repetition confirmation measured
0.985×. Both results remain available.

The public release archives were built twice in CI and independently rebuilt
locally: all five were byte-identical to the tagged release artifacts. Linux
under WSL and the publicly pulled Docker image passed onboarding checks.
Windows native execution was blocked by host Application Control, and native
macOS/ARM64 execution remains unverified. Tool selection, escape repair,
MASI, provider compatibility, replay and cache isolation remain off by default.

### Try it

The bundled mock upstream requires no model download or GPU. Start there,
then inspect the configuration and known limitations before connecting your
own inference server. Reproductions from other models and hardware are the
most useful next evidence, including cases where Baton is slower or fails.

Release: https://github.com/yashlabs-trying/baton/releases/tag/v0.3.0-rc.1
Quick start: https://github.com/yashlabs-trying/baton/blob/main/docs/getting-started/quickstart.md
Benchmarks: https://github.com/yashlabs-trying/baton/tree/main/docs/benchmarks
Architecture: https://github.com/yashlabs-trying/baton/blob/main/docs/architecture/overview.md
