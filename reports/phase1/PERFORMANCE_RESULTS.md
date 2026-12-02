# Phase 1 — Performance Results

All numbers are from the development laptop (Windows 11 / WSL2, Intel i5-1155G7, 4C/8T,
15.7 GB RAM) and a user-supplied RTX 2000 Ada 16 GB GPU host (vLLM 0.34.0,
Qwen2.5-7B-AWQ). Timings exclude external network; all tiers are localhost.

## 1. Hot-path overhead (no tools, mock vLLM SSE)

`TestHotPathLatency` (2,000 sequential requests, mock backend with immediate chunks):

| Run | Direct backend client p50 / p95 | Gateway end-to-end p50 / p95 | p95 difference |
|---|---:|---:|---:|
| 1 | 0.434 / 1.824 ms | 0.808 / 3.160 ms | 1.336 ms |
| 2 | 0.209 / 0.483 ms | 0.404 / 0.873 ms | 0.390 ms |
| 3 | 0.239 / 0.759 ms | 0.472 / 1.916 ms | 1.157 ms |
| 4 (final code) | 0.387 / 0.883 ms | 0.693 / 1.511 ms | 0.628 ms |

Gateway-internal processing histograms (run 4): pre-backend mean **0.073 ms**,
post-backend mean **0.081 ms** (total ≈ **0.154 ms**). Run 2 showed total ≈ 0.079 ms;
earlier runs ≈ 0.19 ms. These exclude backend inference and client/network time.

Interpretation: the extra gateway hop measured end-to-end at p95 was **0.39–1.34 ms**
across runs, within the directive's 2 ms stretch target for small hot-path requests.
WSL/Windows scheduling noise is visible (direct p95 moved 0.48–1.82 ms between runs), so
report ranges rather than a single figure. The internal pre/post means are the more
stable estimate of gateway work.

## 2. Buffering / TTFT cost

Mock backend pauses 40 ms between the role chunk, content chunk, tool-name chunk, and
argument chunk. 20 requests per mode.

| Mode | Mean TTFT | Visibility |
|---|---:|---|
| `strict` | 41.3 ms | first text chunk streamed |
| `strict_full` | 122.8 ms | nothing visible until tool validation |

Cost of atomic-turn buffering on this workload: **~81.6 ms**, approximately the
remaining backend delay. This is the measured trade-off, not a hidden one. Tool-call
commit latency is not separately claimed beyond this test.

## 3. Parser throughput

Corpus: 1,227 fixtures, ~240 KB raw. Go benchmark, linux/amd64, 8 threads available.

| Mode | ns/op (corpus) | Throughput | Allocations |
|---|---:|---:|---:|
| Whole input | 11.2 ms | 21.4 MB/s | 5.88 MB, 79k allocs |
| Byte-by-byte chunks | 15.4 ms | 15.6 MB/s | 5.88 MB, 104k allocs |

This is sufficient for tool-call-sized payloads (hundreds of bytes to tens of KB) but is
not a document parser. Allocation reduction is a known optimization item.

## 4. Live CPU inference path

Qwen2.5-0.5B-Instruct Q4_K_M, llama.cpp server, 4 threads, gateway raw path.

| Metric | Value |
|---|---:|
| Agent requests | 17 |
| Mean latency | 2.50 s |
| Min / max | 1.13 s / 5.62 s |
| Protocol smoke, non-stream | ~11.2 s (160 max tokens; model stop earlier) |
| Tool-call validation overhead | not isolated (dominated by generation) |

Token usage is unavailable on the llama.cpp streaming-completions path used here, so
tokens/second and cost/task are not reported rather than estimated. The gateway reports
zeros with no cache-observed flag for this backend.

## 5. Live GPU measurements

A user-supplied RTX 2000 Ada (16 GB) ran vLLM 0.34.0 with Qwen2.5-7B-Instruct-AWQ.
Full details: `reports/phase1/GPU_RESULTS.md`.

| Mode | Direct p95 | Gateway p95 | p95 delta |
|---|---:|---:|---:|
| non-stream, no tools | 33.10 ms | 33.64 ms | +0.54 ms |
| non-stream, tools | 38.82 ms | 39.43 ms | +0.61 ms |
| streaming TTFT, no tools | 33.59 ms | 34.57 ms | +0.98 ms |
| streaming TTFT, tools | 39.12 ms | 40.18 ms | +1.06 ms |

300 paired requests per mode. The 2 ms p95 target is met on real GPU inference for
these small requests. Task-level (50 tasks, 7B): direct 40/50 at 2.14-2.17 GPU-s per
success; Baton native 40/50 at 2.17; Baton raw 47/50 at 2.27-2.29. The raw delta is
concentrated in multi-turn add-function tasks and is not fully attributed.

Still not measured: SGLang conditions, multi-replica concurrency, KV-cache-aware
routing, speculative/MTP effects, and cost per success (no GPU price was provided;
GPU-seconds are reported instead).

## 6. Target assessment

| Target | Status |
|---|---|
| < 2 ms p95 gateway processing overhead (small requests) | **Met in measured runs** (end-to-end p95 delta 0.39–1.34 ms; internal pre+post 0.08–0.19 ms) |
| ≥ 99.9% extraction correctness on labeled fixtures | **Met** (1,227/1,227) |
| 100% streaming/non-streaming equivalence on corpus | **Met** (fixtures at chunk 1–7 + 10,000 random arrangements) |
| 50% reduction in recoverable tool-call failures | **Not established**. Native vLLM emitted malformed tool calls as text in 10/10 affected 7B tasks; Baton never delivered one. The observed success delta (40 -> 47) is not fully attributed. |
| 30% reduction in wasted turns | **Not established**; Baton raw used more turns (147 vs 130) while succeeding more. |
| 20% latency reduction | **No**; Baton adds 0.5-1.1 ms p95 overhead. |
| No verified task-success regression | **Met on native path** (40/50 = 40/50). Raw path improved 40 -> 47 on this suite. |
