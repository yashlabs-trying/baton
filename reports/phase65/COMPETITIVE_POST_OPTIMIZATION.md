# Competitive post-optimization comparison

Date: 2026-11-30. Same harness, seeds, CPU pinning and mock as the baseline.
Raw evidence: `reports/phase65/raw/`.

## 1. Defects fixed (before → after)

| Finding | Before | After | Evidence |
|---|---|---|---|
| Index-less streamed parallel calls | merged slot, HTTP 502, 0 calls | 2 calls, 4/4 valid | `functional_matrix_baseline` vs `optimized_baton_all` |
| 429/500/503 class | 502 gateway error | **429/500/503 preserved**, Retry-After on 429 | same matrix; `retry_optimized.json` |
| R4 default | enabled in baton/sglang/docker configs | **off**; opt-in only | config diffs; config tests |
| Stacked retry layers | backend retries + regeneration possible | startup rejects both | `TestRecoveryLayersAreMutuallyExclusive` |
| Upstream URL in errors | URL could appear in `backend_unreachable` | redacted to `[upstream]` | `TestUpstreamAddressNotDisclosed` |
| Session identity | client ID used directly for storage/budget | tenant-scoped HMAC key | `TestSessionIdentityIsTenantScoped` |
| Python-style single quotes | parser abstained / 0 success | 5/5 recorded fixtures repaired; raw E2E pass | `TOOL_REPAIR_VALIDATION.md` |
| Context pressure | none | observe headers + metric | `CONTEXT_AND_SESSION_VALIDATION.md` |

## 2. Baton before/after (same mock, same machine)

### Non-stream (1 KiB prompt)

| Metric | Baseline | Optimized | Delta |
|---|---:|---:|---:|
| p50 | 0.274 ms | 0.229 ms | −0.045 ms |
| p95 | 0.494 ms | 0.416 ms | −0.078 ms |
| p99 | 0.725 ms | 0.636 ms | −0.089 ms |
| CPU/request | 0.223 ms | 0.192 ms | −0.031 ms |
| RPS c=1 | 3,142 | 3,666 | +16.7% |

### Streaming `okslow`, c=500

| Metric | Baseline | Optimized | Delta |
|---|---:|---:|---:|
| Streams/s | 329.6 | 391.3 | +18.7% |
| p50 | 1,340.8 ms | 1,252.5 ms | −88 ms |
| p99 | 1,821.8 ms | 1,326.0 ms | −496 ms |
| CPU/stream | 3.27 ms | 2.61 ms | −20% |
| Peak RSS | 128 MiB | 119 MiB | −9 MiB |

### Overload at 2,400 req/s offered

| Metric | Baseline | Optimized |
|---|---:|---:|
| Goodput | 2,325.6 ok/s | 2,354.1 ok/s |
| p99 | 385.2 ms | 227.9 ms |
| Explicit 503 | 1,006 | 444 |

The baseline/optimized difference is partly run-to-run variance; the direction
is consistent for CPU and streaming and the functional changes are deterministic.

## 3. Baton vs direct and LiteLLM (optimized, matched CPU)

| Workload | Baton | goref (Go floor) | LiteLLM B |
|---|---:|---:|---:|
| Non-stream p50 c=1 | 0.229 ms | 0.201 ms | 16.9 ms |
| Non-stream CPU/req | 0.192 ms | 0.146 ms | 19.8 ms |
| Non-stream RPS c=1 | 3,666 | 4,305 | 57.7 |
| Stream c=500 | 391/s, 2.61 CPU ms | 379/s, 1.56 ms | 0/s |
| Overload 4x | 2,354 ok/s, p99 228 ms | linear | collapses |
| Retry SDK=2 dead 503 | 3 attempts, 1.27 s | 3, 1.37 s | **9, 15.15 s** |
| Sessions 20x60 | 2.6 s, 39 MiB | 2.0 s, 14 MiB | 29.0 s, 533 MiB |
| 4 MiB prompt c=4 | 19.0 req/s, 149 MiB | 41.6 req/s, 95 MiB | 19.9 req/s, 873 MiB |

## 4. Where Baton wins

- No streamed tool-call corruption in the tested index-less corpus; LiteLLM
  merges and corrupts.
- Preserves 429/5xx and Retry-After; LiteLLM renames/hides.
- No retry amplification; one request-wide layer. LiteLLM C reaches 9 attempts.
- Admission keeps goodput at ~98% of peak at 4x offered load; LiteLLM collapses.
- ~100x lower CPU and ~30x lower RSS than LiteLLM B on the same mock.
- Deterministic single-quote repair without an extra inference call.
- Tenant-scoped sessions and bounded session state.

## 5. Where Baton loses

- **Byte preservation and large bodies:** Baton is ~2x slower than goref on
  1–4 MiB prompts and uses more RSS, because it parses and re-encodes. No
  transparent byte path is implemented.
- **Streaming CPU:** 2.61 ms/stream at c=500 vs goref 1.56 ms (1.7x), though
  goodput is equal or slightly higher.
- **Native content tool-call recovery:** F does not recover the five addfn
  failures because the malformed block is assistant content.
- **Context early rejection:** not implemented without a tokenizer.
- **Prefix-affine routing:** not implemented (single backend).
- **LiteLLM provider breadth/governance:** outside Baton's target scope.

## 6. Honest interpretation

Baton's defensible advantages are semantic (tool integrity, error fidelity,
bounded recovery/admission) and resource efficiency versus LiteLLM, not raw
byte-forwarding speed. The Go reference remains faster on transparent large-body
workloads. No GPU task success or GPU-seconds claim is made from these CPU runs.
