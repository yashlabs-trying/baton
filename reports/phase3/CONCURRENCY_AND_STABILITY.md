# Phase 3 — Concurrency and Stability

Date: 2026-11-29. Mock-backend CPU load; no claim of real inference throughput.

| Concurrency | Errors | p50 | p95 | p99 | RPS | Heap growth |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 0 | 0.23 ms | 0.41 ms | 0.76 ms | 3,886 | 0.96 MB |
| 8 | 0 | 0.24 ms | 1.32 ms | 1.88 ms | 19,891 | 1.13 MB |
| 32 | 0 | 1.62 ms | 5.80 ms | 18.13 ms | 12,854 | 1.33 MB |
| 64 | 0 | 2.61 ms | 15.26 ms | 20.73 ms | 14,469 | 1.64 MB |
| 128 | 0 | 6.85 ms | 21.56 ms | 29.06 ms | 14,369 | 2.29 MB |

- 1,000 requests per level, gateway concurrency raised to 256 for the measurement.
- Goroutines returned to baseline (2) after each server close.
- With shipped admission limits, excess load is rejected with 503 rather than unbounded
  queueing (`CONCURRENCY_MOCK_ADMISSION.json`).
- Streaming cancellation and malformed SSE are covered by existing tests; real-GPU
  sustained load was not repeated in Phase 2/3.

## Missing

- Post-Phase-2 Anthropic/Responses load tests.
- Real GPU concurrency at 8/32/64.
- Slow-client backpressure under a real streaming model.
- Session cleanup under multi-hour operation.
