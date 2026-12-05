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
