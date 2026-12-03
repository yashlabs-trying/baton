# 04 — Executable performance and resources

**Status: not measured.** No real-dependency binary can be built in this sandbox. I'm
not reporting stub-built or in-process numbers as executable results; Apex's
in-process numbers stay labeled as such.

## What the script measures (`performance` step)

- **Targets:** direct mock (`benchmarks/mockvllm`), `baton-apex-rc1` and the final
  candidate, built with the same toolchain and flags (`-trimpath -s -w`, plus
  unstripped sizes) on the same host.
- **Concurrency:** 1, 8, 32, 64, 128, 256, 500 and 1,000 on small requests, with
  `REPEATS=3` and every run recorded (`performance_samples.jsonl`). Only 2xx responses
  count toward throughput.
- **Body sizes:** 1 KiB to 32 MiB at concurrency 4. Streaming at concurrency 32 records
  TTFB, MiB/s and p50/p95/p99.
- **Intelligence overhead:** the same 120-tool request against the final binary with
  `tool_catalog` off vs on.
- **RSS:** idle and after each repeat, read from `/proc`.
- **Profiles:** `BenchmarkP13Handler` CPU and allocation profiles (`cpu_top.txt`,
  `alloc_top.txt`), plus selector and handler Go benchmarks with real dependencies.

The load generator (`tools/apex/loadgen`, stdlib only) was validated here against the
Go mock: about 30k req/s for small requests (p99 1.4 ms) and about 19.5k streams/s at
concurrency 8. These numbers characterize the harness, not Baton.

## Expected cost of this phase's changes

No new per-request work on paths without `response_format`. In enforce mode the schema
is compiled once before dispatch and once at validation; no other per-request work was
added. The script will show whether that matters.

## Targets to judge the run against

Transparent throughput ≥ 95% of direct on small requests, and ≤ 5% regression vs rc1
at each concurrency. Anything else gets investigated with the profiles before
acceptance.
