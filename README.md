# Baton

An agent-native inference gateway for self-hosted models. Baton sits between
agent clients (OpenCode, custom coding/research agents, anything that speaks
the OpenAI Chat API) and inference engines (vLLM, SGLang, llama.cpp, other
OpenAI-compatible servers).

Its rule: **a tool call is a transaction, not a stream of hopeful fragments.**
Text streams through; tool calls are buffered, parsed strictly, validated
against the request's JSON Schema and committed as a unit, with every
decision visible in headers and logs.

Release candidate `0.3.0-rc.1` (not yet published). Status, evidence and open
limitations: `reports/release-candidate/`. Changes: `CHANGELOG.md`.

## What it does

- Strict tool-call handling: duplicate keys rejected, truncation classified,
  calls validated against the client's schema before delivery, repairs
  enumerated and recorded (`X-Baton-Repairs`).
- Invalid model tool calls are delivered unchanged and flagged
  (`X-Baton-Invalid-Output: delivered`) by default, so an agent recovers as it
  would against the backend directly; or rejected with 422, or regenerated.
- Typed failures with dispatch certainty (`X-Baton-Dispatch`), one
  content-free `request_failed` record per 5xx, no unsafe replays.
- Correct HTTP semantics: 422 for unusable model output, 429 per credential,
  503 gateway overload, 504 deadlines, 502 only for upstream failures.
- Authentication, per-credential tool allowlists, rate and concurrency limits,
  memory admission, request cancellation propagated upstream, graceful drain.
- Opt-in per-tenant prefix-cache isolation on vLLM (`cache_salt`).
- Single static Go binary, one module dependency (`yaml.v3`), ~20–30 MiB RSS
  under load.

## Quick start (vLLM)

```bash
vllm serve Qwen/Qwen2.5-0.5B-Instruct \
  --served-model-name qwen2.5-0.5b-instruct \
  --enable-auto-tool-choice --tool-call-parser hermes --enable-prefix-caching

export BATON_TOKEN=$(openssl rand -hex 16)   # what clients send
export VLLM_API_KEY=local                     # what Baton sends upstream
go run ./cmd/gateway -config configs/baton.yaml
# or: make build && bin/baton -config configs/baton.yaml
```

Point an OpenAI-compatible agent at `http://127.0.0.1:8080/v1` with
`Authorization: Bearer $BATON_TOKEN` and model `qwen2.5-0.5b-instruct` (edit
`model.id` / `backend.model` in the config to match your served name).
Health: `GET /healthz`, readiness: `GET /readyz`, metrics: `GET /metrics`.

Validate a config without starting: `go run ./cmd/gatewayctl configcheck -config configs/baton.yaml`.

### Docker

```bash
docker build -t baton:0.3.0-rc.1 .
docker run --rm -p 8080:8080 -e BATON_TOKEN -e VLLM_API_KEY \
  -v $PWD/configs/baton.docker.yaml:/app/configs/baton.docker.yaml:ro baton:0.3.0-rc.1
```

The image is distroless, runs as non-root and expects the backend at
`http://vllm:8000` (edit `backend.base_url`). `deploy/` has a compose file.

Configuration and environment variables: `docs/CONFIGURATION.md`.

## Performance — read the two tables separately

**Live GPU inference** (vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, one RTX 2000 Ada,
gateway on the same host, streaming, 96 output tokens; final qualification,
`reports/final-qualification/COMPETITIVE_BENCHMARK.md`):

| Concurrency | Direct vLLM | Baton | Bifrost 2.7.0 | LiteLLM 1.112.1 |
|---|---|---|---|---|
| TTFT p50, c=1 | 38 ms | 39 ms | 40 ms | 62 ms |
| Throughput, c=32 | 11.35 req/s | 11.39 req/s | 11.41 req/s | 9.00 req/s |
| Gateway RSS under load | — | 20–27 MiB | 289–303 MiB | 550 MiB |

With a real model the GPU is the bottleneck: Baton, Bifrost and direct vLLM
deliver the same throughput. **Baton does not make inference faster than
calling vLLM directly**; it adds about 1 ms to time-to-first-token.

**Gateway-only overhead** (simulated upstream that answers instantly, 2 vCPU,
`reports/ascension/05_PERFORMANCE_AND_COMPUTATIONAL_EFFICIENCY.md`): 1 KiB
requests at c=32 — Baton 7,340 req/s, Bifrost 1,805, LiteLLM 61; added p50 at
c=1 — 0.23 / 0.72 / 18.6 ms. These numbers measure only the gateway's own work.
They say how much headroom a gateway leaves, not how fast inference is.

Methodology, raw data and regression gates: `reports/final-qualification/`,
`reports/release-candidate/FINAL_BENCHMARKS.md`, `scripts/apex_final_verify.sh`.

## Experimental features (off by default)

| Feature | Config | Measured |
|---|---|---|
| Large tool-catalog selection | `tool_catalog.mode: experimental` | keeps 500–1,000-tool catalogs answerable in a 16k context (75–86% exact tool choice live, k=16); required-tool retention 97.4% at 100 tools, below a 99% target |
| `write_file` escape repair | `reliability.tool_argument_repair` | 20/60 → 32/60 verified agent tasks for Qwen2.5-7B-AWQ on vLLM 0.34.0; 0 false repairs on a 2,258-case held-out corpus; model/runtime specific |
| Schema intelligence (MASI) | `schema_intelligence` | profile-pinned; see `docs/MODEL_AWARE_SCHEMA_INTELLIGENCE.md` |

## What is not claimed

- No inference speed-up over vLLM, and no N× speed-up over other gateways on
  live inference. Gateway-only (simulated upstream) numbers are labelled as such.
- No prefix-cache improvement: cache hits through Baton equal direct vLLM.
- No semantic correctness: a schema-valid call can still be the wrong action.
- No exactly-once tool execution; Baton never executes tools.
- One model family and one GPU type have live evidence. Other models,
  runtimes and multi-replica routing are not qualified.
- Withdrawn earlier claims are listed in `reports/ascension/01_CORRECTED_BASELINE.md`.

## Architecture

```
agent ──HTTP/SSE──> admission (auth, limits, memory) ──> AgentIR ──> path
                                                         ├─ native: vLLM parser (text streams)
                                                         └─ raw: Baton renderer + Hermes parser
                                 tool calls buffered → strict JSON + schema + R1/R2(+opt-in R3)
                                 → deliver | reject | regenerate → atomic tool-call SSE
```

`docs/ARCHITECTURE.md`, `docs/STREAMING_SPEC.md`, `docs/PARSER_SPEC.md`,
`docs/THREAT_MODEL.md`, `docs/OPERATIONS.md`.

## Repository map

```
cmd/gateway, cmd/gatewayctl   server and operator tool
internal/*                    protocol, parser, schema, reliability, backend, gateway,
                              toolselect, security, telemetry, controlplane
configs/                      shipped configs (baton.yaml, baton.docker.yaml, …)
profiles/                     model, backend and agent profiles
reports/                      every qualification, including negative results
scripts/                      verify.sh, apex_final_verify.sh (release gate), build_release.sh
tools/                        benchmark, replay and corpus tools
```

## License

Apache-2.0 (see `LICENSE`).
