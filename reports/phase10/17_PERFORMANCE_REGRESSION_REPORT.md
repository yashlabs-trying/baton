# 17: Performance regression report

Machine: a shared 2-vCPU sandbox (Xeon @ 2.10 GHz), go1.24.7. Handler-level
benchmark with an in-process backend, so no network is involved. Request:
the Phase 9 first-turn body (1,010 bytes, 3 tools). Raw runs and summary:
`evidence/perf_*`.

## Disabled path: Phase 8 baseline vs Phase 10, 10 interleaved rounds × 4,000 iterations

| Benchmark | Baseline median | Phase 10 median | Δ | allocs/op (base → p10) | B/op (base → p10) |
|---|---:|---:|---:|---|---|
| non-stream | 56.2 µs (σ 5.3) | 56.8 µs (σ 2.8) | +1.0% | 446 → 446 | 40,309 → 40,322 |
| stream | 64.5 µs (σ 5.1) | 62.4 µs (σ 5.9) | −3.2% | 484 → 484 | 44,034 → 44,051 |

Both deltas are inside the noise. Allocation counts are identical. The +13
to +17 bytes per request is one added pointer field on the request context.
**No material disabled-path regression.**

## Phase 10 paths, 10 runs × 4,000 iterations

| Path | Median | σ | allocs/op | B/op |
|---|---:|---:|---:|---:|
| A disabled, non-stream | 59.2 µs | 6% | 446 | 40,325 |
| A disabled, stream | 64.1 µs | 7% | 484 | 44,048 |
| B enabled, unmatched (`tool_choice` required) | 78.3 µs | 7% | 627 | 51,465 |
| C matched, no change | 76.6 µs | 13% | 599 | 49,952 |
| D applied, non-stream | 103.5 µs | 8% | 853 | 64,763 |
| E applied, stream | 104.6 µs | 6% | 900 | 69,942 |
| `Apply` alone | 27.6 µs | 5% | 392 | 23,314 |

The applied path costs about +40–45 µs per request on this machine. Of that,
the transform is about 28 µs (two strict decodes, one of which is the
self-check). The rest is per-request bookkeeping: metrics, span attributes
and response headers. Compiling the contract is not extra cost, because the
handler reuses it. Path B (unmatched) still pays one full decode before it
can abstain, which accounts for about +19 µs. The total is
negligible next to ~0.5 s of inference, but it isn't "tiny" in gateway
terms. A single-pass scanner is in the backlog. The self-check stays until
fuzzing on a larger corpus justifies removing it.

Binary (stripped): 8,696,100 → 8,732,964 bytes (+36,864, +0.42%).
Dependencies: `go.mod` and `go.sum` unchanged.

**Caveat:** absolute numbers come from a shared sandbox. Rerun on the Phase 8
benchmark host before citing them externally.
