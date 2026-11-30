# Phase 1 — Final Verdict

Date: 2026-11-29. Scope: Phase 0 + Phase 1, including a live GPU run on a
user-supplied RunPod (RTX 2000 Ada 16 GB) with vLLM 0.34.0 and
Qwen2.5-7B-Instruct-AWQ. No paid resources were initiated by this work; the user
supplied the pod.

## Verdict summary

| Dimension | Verdict | Basis |
|---|---|---|
| Architecture correctness | **GO** | Working monolith; explicit state machine; capability negotiation; no unimplemented placeholders |
| Parser correctness | **GO** | 1,227/1,227 labeled fixtures; 0 false-valid; 10,000 chunk arrangements; 810k fuzz execs |
| Streaming reliability | **GO** | Every-byte SSE tests; commit-before-tool-bytes; stream/non-stream equivalence on mocks |
| Recovery safety | **CONDITIONAL GO** | R0–R5 implemented and tested; live native-vs-raw divergence is not fully isolated |
| OpenCode compatibility | **GO (single-task evidence)** | OpenCode 1.19.0 completed and verified a live task through Baton |
| vLLM integration | **GO** | Live native path on vLLM 0.34.0; 50-task runs; real GPU hot-path measured |
| Real-agent task performance | **CONDITIONAL GO** | 40/50 native = 40/50 gateway; raw path 47/50, delta not fully attributed |
| Inference efficiency | **GO (measurement)** | GPU p95 overhead 0.5–1.1 ms; GPU-seconds per success measured |
| Competitive differentiation | **CONDITIONAL GO** | Protocol-layer difference reproduced; task delta exists but causal isolation incomplete |
| Production readiness | **NO GO** | Single node, no HA/RBAC/distributed limits, no multi-model certification |

**Overall Phase 1: CONDITIONAL GO** for continued development and protocol-layer
use. The live GPU run removes the earlier BLOCKED status for vLLM integration and
efficiency measurement, but does not justify a production claim.

## Evidence by dimension

### Architecture correctness — GO

- All packages build; `go vet` clean; race tests pass.
- Flow matches `docs/ARCHITECTURE.md`: admission → AgentIR → capability path →
  buffered validation → commit → session record.
- Exactly one renderer per request is enforced by control flow.
- Unsupported semantics return typed capability errors.

### Parser correctness — GO (bounded claim)

- 766 valid / 461 invalid fixtures, parsed whole and at chunk sizes 1–7.
- 0 false-valid, 0 missed valid, 0 streaming divergences.
- 810,878 fuzz executions with no panic.
- Claims are limited to Hermes syntax and the documented schema subset.

### Streaming reliability — GO

- SSE encode/decode tested with every 3-byte split, comments, multi-line data,
  size limits, malformed events, and 100 adversarial streams.
- Commit gate, uncertain delivery, cancellation, and post-commit no-retry are
  covered by tests.
- 67 malformed request scenarios rejected before the backend.

### Recovery safety — CONDITIONAL GO

Implemented and tested: R1 structural repair, R2 unambiguous parse, R3 native
`tool_choice=required` regeneration (mock), R4 raw regeneration, R5 typed error.
No regeneration after delivery or commit. Live GPU evidence shows native vLLM
turning a malformed tool call into plain content (10/10 addfn tasks); Baton
rejected such calls (3 R5 cases) and never delivered an invalid call.

Why not GO: the 40→47 raw-path improvement is real and repeatable, but the exact
cause of the divergent generation at byte-identical prompts is not isolated.
Validation detection is proven; the claim "validation caused all 7 task gains" is
not.

### OpenCode compatibility — GO (single-task evidence)

OpenCode 1.19.0 connected through Baton, issued 3 streaming requests, Baton
validated 1 `write` tool call, and OpenCode created `src/hello.py` which was
independently verified. Only one trivial task was run.

### vLLM integration — GO

- Live vLLM 0.34.0 (note: source research was pinned to `e3844846`; live version
  differs and is recorded).
- Native path: 50 tasks, 130 turns, 80 tool calls, 0 gateway errors.
- Gateway overhead on real GPU (p95 delta): +0.54 ms non-stream/no-tools,
  +0.61 ms non-stream/tools, +0.98 ms streaming TTFT/no-tools, +1.06 ms
  streaming TTFT/tools.
- Cancellation, usage, and error mapping exercised by earlier tests and live runs.

### Real-agent task performance — CONDITIONAL GO

50 executable tasks, Qwen2.5-7B-AWQ, temperature 0.1, 4-turn budget:

| Condition | Success | GPU-s/success | Tasks/GPU-h |
|---|---:|---:|---:|
| A direct native (repeat) | 40/50, 40/50 | 2.14–2.17 | 1,658–1,683 |
| B direct constrained first turn | 39/50 | 2.25 | 1,598 |
| F Baton native | 40/50 | 2.17 | 1,662 |
| E Baton raw parser+validation (repeat) | 47/50, 47/50 | 2.27–2.29 | 1,575–1,589 |

- On a clean native path, task success is identical to direct vLLM and overhead is
  negligible at workload scale.
- On 0.5B, direct and gateway both scored 12/50; the gateway added ~30 ms mean
  latency. No task benefit, reported as a negative result.
- The 7-task raw-path delta is concentrated in multi-turn add-function tasks where
  native vLLM silently returned malformed JSON as text. The prompt bytes for a
  representative turn are identical; the delta must not be claimed as a complete
  validation win without further isolation.
- The suite is 50 small executable tasks, not SWE-bench; results do not generalize
  to open-ended coding.

### Inference efficiency — GO (measurement only)

- GPU-seconds per success measured (above). No dollar cost is assumed because no
  GPU price was provided.
- Throughput is dominated by the 7B model; gateway overhead is sub-millisecond at
  p95 for small requests.
- No multi-replica, cache-aware, or spec-decoding efficiency claim.

### Competitive differentiation — CONDITIONAL GO

- Reproducible protocol difference: upstream vLLM Hermes parser emitted 97
  false-valid calls vs 0 for Baton on 1,227 labeled bytes.
- Live evidence: native vLLM exposed a malformed tool call as plain text 10/10
  times in the affected task category; Baton never exposed one.
- No verified end-to-end GPU superiority claim; native and gateway tie on the
  clean 7B workload, and the raw-path gain needs causal isolation.

### Production readiness — NO GO

Missing: HA, distributed rate limits, RBAC beyond tenant tokens, cache isolation,
multi-model certification, security/load testing at scale, dashboards, and a
second independent GPU/model validation.

## Required to upgrade verdicts

1. Repeat the 50-task suite on a second model family and a second GPU.
2. Isolate chat-vs-completions generation divergence at identical prompts
   (token IDs, sampling state, guided decoding).
3. Run SGLang and SGLang Model Gateway reference conditions.
4. Expand to a frozen 50+ SWE-bench-class task set with independent verifiers.
5. Production hardening (Phase 6) before any production GO.

## Statement of limitations

- Live engine version (0.34.0) differs from the source-analysis pin (`e3844846`).
- The 50-task suite is small and synthetic-but-executable; confidence intervals
  are wide and tasks are not representative of large repositories.
- Raw-path token usage is unavailable on `/v1/completions`, so E's token counts
  are zero rather than estimated.
- The GPU was supplied by the user; no cost authorization or billing analysis was
  performed.
