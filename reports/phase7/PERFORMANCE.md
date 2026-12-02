# Performance before and after integration

Hardware: Windows 11, Intel Core i5-1155G7 (2.5 GHz, 8 threads), Go 1.27.
The machine is shared and noisy; medians over 3–5 runs are used, and differences
smaller than the run-to-run spread are not claimed as wins.

## Phase 6.6 vs Phase 7 gateway (same benchmark, same conditions)

`go test ./internal/gateway -bench 'BenchmarkGateway(NoTools|Tools)$' -benchmem`

| Condition | Phase 6.6 median | Phase 7 median | Allocs 6.6 -> 7 | Interpretation |
|---|---:|---:|---:|---|
| No tools | 546 µs | 472 µs | 225 -> 225 | inside noise; no allocation regression |
| Tools | 837 µs | 693 µs | 405 -> 405 | inside noise; no allocation regression |

Run-to-run spread was 0.25–0.81 ms, so the apparent speedup is not a stable
claim. The defensible result is **no added per-request allocations** and no
measurable CPU regression. The new work is one map lookup (~30 ns) plus the
provider preparation path, which is absent for the default single-backend route.

## Compatibility engine (trusted ingress, production path)

| Operation | 1 KiB | 100 KiB | 1 MiB | 4 MiB | 8 MiB | Allocs |
|---|---:|---:|---:|---:|---:|---:|
| OpenAI zero-copy passthrough | 1.7–3.4 µs | 45 µs | 425 µs | 0.55–1.98 ms | 1.2–3.5 ms | 14 |
| Groq model rewrite + drop (splice) | 7.8–10 µs | 156–199 µs | 1.5–1.9 ms | 6.9–8.1 ms | 11.2–11.5 ms | 7,361 |
| Provider lookup (1/78/1000 providers) | 25–44 ns | — | — | — | — | 0 |
| Stream passthrough usage sniff | 212–268 ns/event | — | — | — | — | 9/stream |

## What the fast path avoids at 4 MiB

| Approach | Time (4 MiB) | Memory |
|---|---:|---:|
| Full decode + re-encode (LiteLLM-style) | 55.6–61.7 ms | 20–26 MB |
| Untrusted-body validation (`json.Valid`) | 10.7–11.3 ms | 0.8 KB |
| **Trusted fast path (Baton ingress already parsed)** | **0.55–1.98 ms** | **0.8 KB** |
| Translating a provider that needs a model/param splice | 6.9–8.1 ms | 0.12–0.42 MB |

The 4 MiB request path is therefore bounded by Baton's existing ingress decode,
not by compatibility. The fast path is 28–110× faster than a full re-encode and
uses four orders of magnitude less transient memory. `TrustedIngress` is enabled
only after Baton's strict duplicate-rejecting parse; the library default still
validates the body.

## 4 MiB-adjacent buffer fix

The prototype pooled outbound buffers only up to 4 MiB, so every larger
rewritten request allocated the whole outbound body again. The retention limit
now matches Baton's default 8 MiB body limit. `sync.Pool` is GC-cleared, so this
does not create unbounded state.

| 8 MiB splice | Before | After |
|---|---:|---:|
| Time | 16–21 ms | 11.2–11.5 ms |
| Memory/op | 8.41 MB | 0.56–0.73 MB |

## Binary and dependency growth

| Metric | Phase 6.6 | Phase 7 | Delta |
|---|---:|---:|---:|
| Gateway binary | 18,714,112 B | 19,373,568 B | +659,456 B (+3.5%) |
| Go modules | 28 | 28 | 0 |
| Package deps of `cmd/gateway` | 246 | 247 | +1 |

The 3.5% size increase includes the 331 KB compiled capability table and ~40 KB
of provider definitions. No new third-party dependency was added.

## Concurrency

`BenchmarkParallel_Prepare` (2 cores saturated): passthrough 1.2–3.1 GB/s,
splice 1.0–1.7 GB/s, Anthropic translate 178–254 MB/s. Provider lookup remains
allocation-free at 1, 78 and 1,000 providers, so catalog growth does not change
ordinary request cost.
