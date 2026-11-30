# Baton

An agent-native inference gateway, built around one rule: **a tool call is a
transaction, not a stream of hopeful fragments.**

Baton sits between agent clients (OpenCode, custom coding/research agents) and
inference engines (vLLM, llama.cpp, other OpenAI-compatible servers). It keeps the
canonical request, buffers tool-call candidates, validates them against the client's
JSON Schema, and only then commits them to the client. Text can stream; unvalidated
calls cannot.

Status: **Phase 2/3**. Phase 1 is live-verified on vLLM 0.34.0 with Qwen2.5-7B-AWQ and
on CPU with llama.cpp. Phase 1.5 closed the causal question: the 40/50 -> 47/50 difference
is bounded R4 recovery, not parser or generation. Phase 2 adds Anthropic Messages and
OpenAI Responses boundaries over the same execution engine, an SGLang adapter profile,
and a native-only Llama profile. Only OpenAI Chat/OpenCode/vLLM have live task evidence;
SGLang, Claude Code, Codex, a second family, and sealed tasks remain blocked. See

eports/phase2/FINAL_VERDICT.md and 
eports/phase3/FINAL_VERDICT.md.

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
                                SQLite session/tool metadata (hashes, counts)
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

## What is not claimed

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
benchmarks/                   differential, agent, live scripts
reports/                      raw results and engineering reports
docs/                         architecture, specs, threat model, ADRs
deploy/                       Dockerfile/compose
```

## License

Apache-2.0 (see `LICENSE`).
