# Baton

An agent-native inference gateway, built around one rule: **a tool call is a
transaction, not a stream of hopeful fragments.**

Baton sits between agent clients (OpenCode, custom coding/research agents) and
inference engines (vLLM, llama.cpp, other OpenAI-compatible servers). It keeps the
canonical request, buffers tool-call candidates, validates them against the client's
JSON Schema, and only then commits them to the client. Text can stream; unvalidated
calls cannot.

Status: **Phase 6.5 competitive integration complete locally; live qualification pending**. Phase 1 is
live-verified on vLLM 0.34.0 with Qwen2.5-7B-AWQ and on CPU with llama.cpp. Phase 1.5
closed the causal question: the 40/50 -> 47/50 difference is bounded R4 recovery, not
parser or generation. Phase 2 added Anthropic Messages and OpenAI Responses boundaries
over the same execution engine, SGLang adapter profile, and native-only Llama profile.
Phases 3–6 add bounded session budgets, failure taxonomy, server/request timeouts,
bounded pre-header retries, terminal-stream detection, startup config validation,
TLS 1.2 minimum, readiness draining, inflight/upstream/failure metrics, and an
independent BatonBench qualification kit.

Only OpenAI Chat/OpenCode/vLLM have live task evidence. SGLang, Claude Code, Codex, a
second family, GPU recovery, and sealed tasks remain blocked; see
`reports/phase2/FINAL_VERDICT.md`, `reports/phase3/FINAL_VERDICT.md`, and
`reports/LOCAL_VALIDATION_REPORT.md`.

Phase 7 (local) adds a native universal-provider compatibility engine: 105
canonical providers over six shared wire engines, routed through the existing
admission, recovery, session and streaming lifecycle with no LiteLLM or Python
runtime dependency. The supplied 605-case conformance suite has zero mismatches;
ProviderBench LOCAL passes 796 executable contract cases. Nothing is
live-verified. See `reports/phase7/`.

**Operation Apex (`0.2.0-apex-rc1`, not yet a release candidate).** One module
dependency (`yaml.v3`; SQLite removed), a research-equivalent tool-catalog
shortlist (13,000-case differential vs the frozen Python reference), reversible
Gemini tool names, and enforceable `response_format` contracts. Historical
`reports/` paths cited below are preserved byte-for-byte at git tag
`apex-baseline`. Status and open gates: `reports/operation-apex/`. The full test
suite with real dependencies, binaries and the container are not yet verified for
this source; run `scripts/verify.sh` first.

## Why

OpenAI-compatible engines stream tool-call argument fragments as they are generated. If
the model truncates or malforms the JSON, the client may already have received a
partial call, and the stream can still end with `finish_reason: "tool_calls"`. Baton
changes the delivery contract:

- duplicate JSON keys are rejected, not last-wins,
- truncation is classified, not repaired by guesswork,
- every call is validated against the request's tool schema before delivery,
- repairs are structural, enumerated, revalidated, and recorded,
- regeneration is forbidden after any byte reaches the client,
- failures before delivery are typed HTTP errors with schema evidence.

## Quick start (vLLM, GPU host)

```bash
vllm serve Qwen/Qwen2.5-0.5B-Instruct \
  --served-model-name qwen2.5-0.5b-instruct \
  --enable-auto-tool-choice --tool-call-parser hermes

export BATON_TOKEN=dev-token
export VLLM_API_KEY=local
go run ./cmd/gateway -config configs/baton.yaml
```

Point an OpenAI-compatible agent at `http://127.0.0.1:8080/v1` with
`Authorization: Bearer $BATON_TOKEN`. An OpenCode example lives in
`examples/opencode/opencode.json`.

## Quick start (CPU, llama.cpp raw path)

```bash
python -m llama_cpp.server --model qwen2.5-0.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8001 --n_ctx 4096 --n_threads 4

baton -config configs/llamacpp.yaml -addr 127.0.0.1:8090
```

This uses gateway-owned Qwen2.5 ChatML rendering and Hermes parsing; the pinned
template is byte-compared with `transformers.apply_chat_template` in tests.

## Architecture in one screen

```
agent ──HTTP/SSE──> admission ──> AgentIR ──> path selection
                                               ├─ native: vLLM parser (text streams)
                                               └─ raw: Baton renderer + Hermes parser
                                                        │
                                          tool calls buffered
                                                        │
                                   strict JSON + schema + R1/R2
                                                        │
                                   commit ──> atomic tool-call SSE
                                                        │
                         in-memory session counters (+ optional JSONL journal)
```

See `docs/ARCHITECTURE.md`, `docs/AGENT_IR_SPEC.md`, `docs/STREAMING_SPEC.md`, and
`docs/PARSER_SPEC.md`.

## Measured Phase 1 evidence

| Measurement | Result |
|---|---|
| Labeled parser fixtures | 1,227 (766 valid / 461 invalid) across chunk sizes 1–7 |
| Baton parser on corpus | 1,227/1,227 correct, 0 false-valid calls |
| Pinned upstream vLLM Hermes parser, same bytes | 1,088/1,227 correct, **97 false-valid**, 42 missed (whole-input) |
| Random streaming arrangements | 10,000, zero divergence |
| Fuzzing | 810,878 executions, no panic; 167 adversarial protocol scenarios |
| Template equivalence | Byte-exact over 12 structured cases |
| Hot-path end-to-end p95 | 0.39–1.34 ms above direct backend client across runs (2,000 requests; internal gateway work mean 0.08–0.19 ms) |
| TTFT cost of `strict_full` | 41.3 ms (`strict`) vs 122.8 ms (`strict_full`) with a backend pausing 40 ms/chunk |
| Live CPU agent tasks | 5/10 custom harness + 1/1 OpenCode; 0 protocol errors, 2 invalid calls blocked |
| Live GPU 50 tasks (7B AWQ) | direct native 40/50; Baton native 40/50; raw without recovery 40/50; raw + R4 47/50; direct raw + R4 48/50 |
| Live GPU overhead (p95) | +0.54 to +1.06 ms versus direct vLLM across non-stream/TTFT, tools/no-tools |
| Live GPU GPU-s per success | 2.14–2.29 s |

Full reports, including negative results and sample sizes, are in `reports/`.

## Phase 1.5 (current)

Phase 1.5 audited the hot path, removed 93 production lines of dead/unused options, and
kept dependencies, services, and processes unchanged. Request admission decode for an
8-tool request fell from 169 us / 99 KB / 1,750 allocs to 84-93 us / 55 KB / 699 allocs.
The controlled causal matrix is closed: parser/validation alone leaves success at 40/50;
bounded R4 recovery raises it to 47/50 (Baton) and 48/50 (direct raw with the same
recovery), at ~5–6% more GPU-seconds per success. SGLang and second-model validation
remain blocked. See 
eports/phase15/FINAL_VERDICT.md.

## Phase 6.5 evidence-driven results (actual Baton in Claude's harness)

| Measurement | Baseline Baton | Optimized Baton | Comparator |
|---|---:|---:|---:|
| Index-less parallel streamed tool calls | 0 valid (502) | 4/4 valid | LiteLLM: 0 valid (merged invalid JSON) |
| Upstream 429/500/503 class | 502 gateway error | preserved | goref/LiteLLM preserve |
| Non-stream p50, 1 KiB prompt | 0.27–0.28 ms | 0.23 ms | goref 0.20 ms; LiteLLM 16.6–16.9 ms |
| Non-stream CPU/request | 0.22–0.26 ms | 0.19 ms | goref 0.15 ms; LiteLLM 19.7 ms |
| 64-chunk stream at c=500 | 330 streams/s, 3.27 CPU ms | 391 streams/s, 2.61 CPU ms | goref 379/s, 1.56 ms; LiteLLM 0/s |
| Overload at 2,400 req/s | 2,326 ok/s, p99 385 ms | 2,354 ok/s, p99 228 ms | LiteLLM 0 ok/s at 1,200+ |
| Retry attempts, SDK max_retries=2 | 3 | 3 | LiteLLM resilience 9 (15 s) |
| 20x60 agent sessions | — | 2.6 s, 39 MiB peak | goref 2.0 s/14 MiB; LiteLLM 29 s/533 MiB |
| Deterministic single-quote repair | parser abstained | 5/5 recorded fixtures repaired | LiteLLM passes malformed args |

Full evidence: `reports/phase65/` and `benchmarks/claude_harness/`.

## Phase 4–6 local validation (CPU, mock backend)

| Measurement | Result |
|---|---|
| Gateway pre+post-backend work (in-process mock) | 0.07–0.16 ms mean; 5,000 requests |
| End-to-end mock p50 (Linux/WSL, client + httptest included) | 0.34 ms; p95 0.80 ms; p99 1.98 ms |
| Concurrency sweep, Linux/WSL | 0 errors through 1,000 concurrent; ~8.6k RPS at 1,000 |
| 20 s soak, Linux/WSL | 133k requests, 0 errors, heap +0.26 MB, goroutines stable |
| BatonBench local, OpenAI Chat | protocol 7/7, agent 3/3, recovery 6/6, reliability 6/6, security 4/4 per Baton condition |
| Recovery controls | Baton recovery 2/2 recovered; recovery disabled 0/2; negative control unchanged |
| BatonBench p50 overhead (Python mock) | +0.37–0.40 ms; local RPS informational (0.73 ratio, Python GIL / extra hop) |

The Python-mock RPS ratio is a harness limitation, not an inference result. Raw local
evidence is in `reports/phase4/`, `reports/phase5/`, and
`reports/batonbench/local/REPORT.md`.

## What is not claimed

Operation Ascension withdrew several championship-derived claims (a 7.6%
prompt-token saving, a broad MASI efficiency gain, a 19.9% Baton-specific
warm-cache advantage, and an order-affected tool-call throughput advantage).
See `reports/ascension/01_CORRECTED_BASELINE.md`; do not cite them.

- No broad GPU superiority claim: on a clean native vLLM 7B workload, Baton native
  matched direct success (40/50) with sub-millisecond overhead. The controlled causal
  experiment shows the raw path's 47/50 comes from bounded **R4 recovery** (10 attempts,
  1 failure), not parser or generation superiority; direct raw + the same recovery
  scores 48/50. Recovery costs ~5–6% more GPU-seconds per success.
- No SGLang comparison; no multi-replica or KV-cache-aware routing.
- No semantic correctness claim: a schema-valid call can still be the wrong action.
- No exactly-once tool execution.
- No model-intelligence improvement.
- No replacement for sandboxing tools.

## Repository map

```
cmd/gateway, cmd/gatewayctl   process and operator tooling
internal/*                    protocol, parser, schema, reliability, backend, gateway,
                              storage, security, telemetry, controlplane
profiles/                     pinned model, backend, agent, policy manifests
tests/fixtures                parser corpus + template equivalence cases
benchmarks/batonbench/        independent comparative qualification kit
benchmarks/                   differential, agent, live scripts
reports/operation-apex/       current release evidence (history: separate archive)
docs/                         architecture, specs, threat model, ADRs
deploy/                       Dockerfile/compose
```

## License

Apache-2.0 (see `LICENSE`).

