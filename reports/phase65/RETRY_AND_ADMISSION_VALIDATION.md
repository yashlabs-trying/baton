# Retry and admission validation

Date: 2026-11-30. Actual Baton in the matched CPU harness.

## 1. Unified recovery budget

Changes:

- `reliability.regeneration` is **off by default** (defaults, `configs/baton.yaml`,
  Docker, SGLang).
- Startup rejects `reliability.regeneration.enabled` together with
  `backend.max_retries > 0`. One budget layer, not two.
- Pre-delivery gateway transport retry remains only when regeneration is enabled
  and the error is retryable; it never runs after a byte is delivered.
- Upstream 429/500/502/503/504 and `Retry-After` are preserved when failure occurs
  before delivery (`statusForBackendError`).
- `X-Baton-Attempts` is returned on non-streaming success and on streams where no
  text preceded commit.

What is still not implemented: an idempotency-key/request-identity budget shared
with client retries, and retry-ratio token buckets. These require a client
contract and were not added speculatively.

## 2. Measured retry amplification (OpenAI SDK, n=4)

| Arm | failure | SDK retries | attempts/logical | wall/logical | client class |
|---|---|---:|---:|---:|---|
| goref | dead 503 | 0 / 2 | 1 / 3 | 0.04 / 1.37 s | InternalServerError |
| Baton | dead 503 | 0 / 2 | 1 / 3 | 0.02 / 1.27 s | InternalServerError |
| LiteLLM C | dead 503 | 0 / 2 | 3 / **9** | 4.81 / **15.15 s** | InternalServerError |
| goref | dead 429 | 0 / 2 | 1 / 3 | 0 / 2.01 s | RateLimitError |
| Baton | dead 429 | 0 / 2 | 1 / 3 | 0 / 2.01 s | RateLimitError |
| LiteLLM C | dead 429 | 0 / 2 | 3 / **9** | 4.31 / **14.14 s** | RateLimitError |

Baton's own attempts are 1 per logical request when recovery is disabled; the
extra attempts are the SDK's, and its `Retry-After` is forwarded so the SDK waits
the server's hint. LiteLLM's resilience arm composes retries per fallback level
and reaches 9 attempts / 15 s.

The earlier Baton baseline returned 502 for 429/5xx, which changed the SDK error
class; that is fixed. Baseline error-class evidence:
`raw/functional/functional_matrix_baseline.jsonl` (502 rows).

## 3. Admission and overload

Baton's global/per-tenant concurrency gate rejects immediately at the ceiling
with 503 + `Retry-After: 1`; there is no wait queue.

| Offered/s (200 ms upstream) | Baton baseline | Baton optimized | LiteLLM B |
|---|---:|---:|---:|
| 200 | 198.1 ok/s, p99 203 ms | 198.0, p99 203 ms | 38.4, p99 29,774 ms |
| 600 | 594.0, p99 203 ms | 594.1, p99 203 ms | 12.4, p99 29,856 ms |
| 1,200 | 1,188.1, p99 215 ms | 1,188.0, p99 209 ms | 0 |
| 2,400 | 2,325.6, p99 385 ms, 1,006 x 503 | 2,354.1, p99 228 ms, 444 x 503 | 0 |

Measured peak is ~2,400 req/s at this workload. Goodput at 4x the lower rates
remains ~98% of peak; explicit 503s replace unbounded waiting. LiteLLM shows no
admission: latency grows until clients time out, then goodput collapses.

## 4. Verdict

- Retry amplification: **GO** for Baton (3 max with SDK default; 429 class and
  hint preserved). LiteLLM weakness reproduced.
- Overload: **GO** (goodput above 90% of peak, bounded p99, fast explicit
  rejection). A bounded wait queue was not added because the measured target is
  already met and the queue would add a second admission policy.
- Client-shared request identity remains an explicit non-goal until a client
  contract exists.
