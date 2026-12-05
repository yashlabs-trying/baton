# Executive verdict — Baton final GPU qualification

**Verdict: CONDITIONAL GO.**

Baton is ready to launch as a low-overhead, correct gateway in front of vLLM,
provided the conditions in `RELEASE_BLOCKERS.md` are met: claims limited to
`CLAIMS_ALLOWED.md`, the strict-mode 502 behaviour (F-1, P1) either fixed or
documented, and the escape repair and tool selection shipped off by default.
No P0 defect was found.

Run: 2026-12-05, one RunPod RTX 2000 Ada 16 GB, vLLM 0.34.0,
Qwen2.5-7B-Instruct-AWQ, Baton 0.2.0-ascension-fq (21cfcbb). About 67 minutes
of GPU time, inside the 60–90 minute target; estimated incremental cost under
$0.60 (cap $3). No extra paid resources. GPU processes were stopped at the end.

## Consolidated comparison (live inference)

| Measure | Direct vLLM | Baton | Bifrost 2.7.0 | LiteLLM 1.112.1 |
|---|---|---|---|---|
| Agent tasks verified (60 runs) | 20/60 | 20/60 transparent · **32/60 with repair** | not run | 20/60 |
| Paired vs Direct (W/L/T) | — | 0/0/60 transparent · 12/0/48 with repair | — | 0/0/60 |
| TTFT p50, c=1 | 38 ms | 39 ms (+1) | 40 ms (+3) | 62 ms (+24) |
| TTFT p50, c=32 | 242 ms | 280 ms (+38) | 256 ms (+14) | 498 ms (+256) |
| Throughput, c=32 | 11.35 req/s | 11.39 | 11.41 | 9.00 (−21%) |
| ITL p50, c=32 | 27.0 ms | 26.7 | 26.4 | 27.0 |
| Streams complete | 380/380 | 380/380 | 380/380 | 380/380 |
| Gateway RSS under load | — | **20–27 MiB** | 289–303 MiB | 550 MiB |
| Gateway CPU per request | — | **15–31 ms** | 27–56 ms | 73–159 ms |
| Warm-cache TTFT p50 | 49.5 ms | 50.5 ms | 51.8 ms | 72.7 ms |
| Cross-tenant cache isolation | no | **yes (opt-in)** | not tested | not tested |
| 10-min stress, 5,020 requests | — | 5,020 OK, flat RSS, clean drain, 36 ms restart | not run | not run |

## Wins, losses, ties

**Baton wins**
- Memory and CPU: about 10× less memory than Bifrost and 20× less than LiteLLM
  under the same live load; lowest CPU per request.
- vs LiteLLM: lower latency at every concurrency and 21% more throughput at c=32.
- Opt-in escape repair: +12 verified tasks out of 60, 0 losses, pre-registered
  promotion rule met (same effect as applying the repair in the client).
- Opt-in tenant cache isolation: closes the cross-tenant prefix-cache timing
  signal that every other arm has.
- Large tool catalogs: answers 75–86% of 500–1,000-tool requests exactly (k16)
  where the full catalog cannot be sent at all.

**Ties**
- Against Direct and Bifrost on live latency, ITL and throughput: differences
  are within run-to-run spread (GPU-bound).
- Agent outcomes in transparent mode: identical to Direct and LiteLLM.
- Prefix-cache behaviour: identical to Direct.

**Baton losses / gaps**
- Strict mode returns HTTP 502 for invalid model tool calls that Direct,
  LiteLLM and Bifrost pass through (F-1, P1).
- k8 tool selection costs accuracy on small catalogs; retention target (≥ 99%)
  not met except k16 at 20 tools.
- Escape repair still has a single-line false-repair risk (0.45% of the new
  corpus), so it cannot be on by default.
- Timeout and per-tenant-limit status codes (502, 503) are less conventional
  than 504 / 429.
- The twelve championship 502s remain unexplained (not reproduced; not fixed).

## Repair order

1. R-1 — deliver-or-reject choice for invalid model tool calls, non-502 status (P1)
2. R-2 — release notes stating current strict-mode behaviour and feature scopes
3. R-3 — 504 for backend timeouts
4. R-4 — re-run the SSH-tunnel topology with tracing to attribute ASC-001
5. R-5 — escape-repair false-repair fix validated on a fresh held-out corpus
6. R-6 — k16 default and a higher `min_tools` for tool selection
7. R-7 — 429 for per-tenant limits
8. R-8 — sandbox backend that works without user namespaces

Details: `FINAL_REPAIR_PLAN.md`. Evidence for every number: the per-phase
reports in this directory and `raw/`.
