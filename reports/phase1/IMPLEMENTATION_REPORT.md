# Phase 1 — Implementation Report

## 1. What was built

A working Go gateway (modular monolith, ~11k lines including tests) with:

| Area | Implementation |
|---|---|
| HTTP surface | `POST /v1/chat/completions`, `GET /v1/models`, `/healthz`, `/readyz`, `/metrics` |
| Protocols | OpenAI Chat Completions (stream + non-stream); AgentIR v1 |
| Execution paths | native vLLM; gateway-owned raw completions + Qwen2.5 ChatML rendering |
| Parser | incremental JSON scanner, strict decoder, Hermes block parser, repair engine |
| Validation | JSON Schema subset compiler/validator with typed paths and codes |
| Delivery | transactional buffering, commit-before-tool-bytes, R0–R5 ladder |
| Backends | OpenAI-compatible client (vLLM, llama.cpp-server), capability negotiation, cancellation |
| Sessions | SQLite; hashed prompt identity; turn/tool metadata; repeated-call signal |
| Security | constant-time bearer auth, tenant mapping, rate limit, concurrency gate, tool allowlist, redaction |
| Telemetry | Prometheus text exposition, W3C traceparent, optional OTLP/HTTP JSON spans |
| Config | strict YAML with timeouts, limits, backend allowlist, capability flags |
| Tooling | `batonctl render/validate/parse/configcheck/profiles` |
| Deploy | multi-stage Dockerfile, compose (GPU profile), Makefile, OpenCode example |

## 2. Repository inventory

```
cmd/gateway              process wiring and graceful shutdown
cmd/gatewayctl           operator/dev CLI (render, validate, parse, configcheck)
internal/protocol         AgentIR, OpenAI wire types, SSE
internal/parser           scanner, decoder, Hermes parser, repair
internal/schema           schema compiler/validator
internal/reliability      validation policy + transaction lifecycle
internal/backend          backend interface + OpenAI-compatible client
internal/gateway          handler, stream assembly, recovery, sessions
internal/storage          SQLite
internal/security         auth/limits/allowlists/redaction
internal/telemetry        metrics/tracing
internal/controlplane     config load/validation
profiles/                 model/backend/agent/policy manifests
tests/fixtures            parser corpus + template equivalence
benchmarks/               differential, agent evaluation, live scripts
reports/                  raw results and reports
docs/                     architecture, specs, threat model, ADRs
deploy/                   Dockerfile/compose
```

## 3. Verification

| Level | Evidence |
|---|---|
| Build | `go build ./...` passes (Go 1.24.6, linux/amd64 in WSL) |
| Vet | `go vet ./...` clean |
| Unit/integration | 104 test functions + 2 fuzz targets; all pass |
| Race | `go test -race` passes for gateway/parser/reliability/schema/backend |
| Corpus | 1,227 labels; 0 parser false-valid, 0 misses |
| Fragmentation | 10,000 randomized arrangements, zero divergence |
| Fuzz | 810,878 executions in 20 s, no panic |
| Template | Byte-exact vs `transformers.apply_chat_template` (12 cases) |
| Live CPU | 22 gateway requests, 5/10 custom tasks + 1/1 OpenCode task, 9 executed calls, 0 argument parse errors, 2 invalid calls blocked |
| Live GPU | vLLM 0.34.0 + Qwen2.5-7B-AWQ; 50 tasks: direct 40/50, Baton native 40/50, Baton raw 47/50 (repeatable); p95 overhead 0.5–1.1 ms |

## 4. Verified behaviors worth calling out

1. **No unvalidated tool call reaches the client in `strict`/`strict_full`.**
   Integration tests assert that truncated/malformed calls produce no tool-call chunks,
   and that HTTP 502 is returned when nothing was delivered.
2. **No post-commit regeneration.**
   After text is streamed, an invalid call produces a typed SSE error, and the backend
   is called exactly once (test `TestGatewayStrictStreamsTextThenError`).
3. **Repairs are structural and recorded.**
   Trailing comma and control-char repairs are revalidated; the emitted argument bytes
   are the repaired JSON, not a reserialization. Repair metrics fire with level/kind.
4. **Argument bytes are preserved.**
   With the live model, `{"path": "/home/user/programming/hello.go", "line": 1, ...}`
   was delivered with its original spacing, then schema-validated.
5. **Schema-valid is not semantic success.**
   The live model called `edit` with a hallucinated path. Baton accepted it because it
   matched the declared schema; reports label it semantically unverified.
6. **Invalid calls are blocked, not executed.**
   The live agent emitted `write_file` with an `additionalProperties` key and another
   call naming tool `function`; both were rejected with typed errors.

## 5. Deliberate deviations from the directive

| Directive | Phase 1 choice | Why |
|---|---|---|
| Anthropic/Responses + Claude Code/Codex | deferred to Phase 2 | Phase 1 scope says OpenAI Chat/OpenCode/vLLM/Qwen |
| Distributed scheduler/cache intelligence | interfaces only, no mock packages | no multi-replica environment; avoid placebo components |
| OTel SDK | W3C traceparent + OTLP/HTTP JSON exporter without SDK | minimal dependencies; OTLP-compatible payload |
| SQLite | pure-Go `modernc.org/sqlite` | no cgo/toolchain dependency |
| Tokenizer enforcement | not implemented | avoids adding a tokenizer runtime before evaluating need; limitation documented |
| `fast` mode | still validates calls | never expose unvalidated calls |
| R3/R4 | implemented and mock-tested | direct vLLM `tool_choice=required` was run as condition B; Baton's R3 regeneration itself was not triggered live |

## 6. Self-critique

- Parser throughput (~13 MB/s, ~24× allocations) is adequate for tool calls but not
  optimized; a production release should reduce per-byte allocations.
- `strict_full` TTFT cost is material (41.7 → 124.3 ms in the artificial delayed test).
  Deployments must choose per workload.
- Validation is a schema subset. Unknown assertion keywords warn rather than enforce;
  this is honest but means a complex schema can be under-validated.
- The live agent evaluation is small and CPU-limited; it proves the protocol path, not
  task superiority.
- The gateway cannot detect a schema-valid but task-wrong action, by design.

## 7. Artifacts

- Source, tests, fixtures, scripts, profiles, deploy files.
- Raw results: `reports/phase0/DIFFERENTIAL_RESULTS.json`,
  `reports/phase0/baton_*.jsonl`, `reports/phase1/*_RAW.json`,
  `reports/phase1/live_*.log`, `reports/phase1/LIVE_CPU_AGENT_RESULTS.json`.
- Specs: `docs/ARCHITECTURE.md`, `docs/AGENT_IR_SPEC.md`, `docs/STREAMING_SPEC.md`,
  `docs/PARSER_SPEC.md`, `docs/MODEL_PROFILE_SPEC.md`, `docs/THREAT_MODEL.md`.
