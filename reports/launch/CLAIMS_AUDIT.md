# Claims audit — public documentation for 0.3.0-rc.1

Every quantitative or comparative claim in the README, the docs and the launch
drafts, checked against `reports/release-candidate/CLAIMS_ALLOWED.md` (which
supersedes `reports/final-qualification/CLAIMS_ALLOWED.md`) and the raw data.

Result: **all published claims are allowed and sourced. No disallowed claim
appears.** Three wordings were corrected during the audit (listed at the end).

## Claims and their evidence

| Claim (as published) | Where | Evidence | Allowed? |
|---|---|---|---|
| Same throughput as direct vLLM at 1–32 clients (within 0.5%) | README, benchmarks, announcements | FQ Phase D table (`COMPETITIVE_BENCHMARK.md`): 0.46/1.78/3.42/6.48/11.39 vs 0.46/1.79/3.42/6.50/11.35 req/s | yes (RC allowed #2) |
| Adds about 1 ms TTFT at 1 client (39 vs 38 ms p50) | README, docs, announcements | Phase D c=1 | yes |
| Tied with Bifrost on latency and throughput; Bifrost's median TTFT lower at 16 and 32 clients (166 vs 173, 256 vs 280 ms) | README, benchmarks, announcements | Phase D | yes (RC allowed #3) — the unfavourable rows are published, as §8 requires |
| LiteLLM default single-worker proxy slower: +24 ms TTFT at 1 client, −21% throughput at 32 | README, benchmarks | Phase D | yes; always labelled "default single-worker proxy" |
| Memory about 20–30 MiB under live load (measured 20–27); Bifrost 289–303; LiteLLM 550–552 | README, docs, announcements ("~25 MiB") | Phase D `/proc` RSS | yes (RC allowed #4) |
| Gateway CPU per request at 32 clients: 14.7 / 27.3 / 73.2 ms | README, benchmarks | Phase D; labelled "includes idle background CPU" | yes (measured value, with method caveat) |
| 1,520/1,520 live streams completed | README, benchmarks | Phase D | yes (FQ allowed) |
| Gateway-only: added p50 0.23 / 0.72 / 18.6 ms; 7,340 / 1,805 / 61 req/s; idle RSS 11 / 321 / 480 MiB | README, benchmarks | Ascension P1 `competitive_local_benchmark_summary.json` | yes — always labelled "gateway-only, simulated upstream", config differences stated (RC allowed #12) |
| Transparent mode: 20/60 = Direct, 0 wins / 0 losses | README, benchmarks, announcements | FQ Phase B | yes (RC allowed #1) |
| Escape repair 20/60 → 32/60, 12 wins / 0 losses, same as client-side; model-specific; 0 false repairs on 2,258 held-out cases | README, experimental features, announcements | FQ Phase B; RC R-5 | yes (RC allowed #10), never presented as universal |
| Tool selection keeps 500–1,000-tool catalogs answerable in 16k context; retention 97.4% at 100 tools (k=16); 69–86% exact choice | README, experimental features | FQ Phase E, `TOOL_SELECTION.md` | yes (RC allowed #11); the 99% non-claim is stated |
| Cache isolation: other tenant 2,432 → 0 hit tokens | docs | FQ Phase F | yes (RC allowed #9) |
| Identical cache hits through every arm; Baton does not improve cache hit rates | docs | FQ Phase F | yes — stated as a non-claim |
| Cancellation: vLLM running requests back to 0 within 0.22 s | README, docs | FQ G4 | yes (FQ allowed; RC allowed #7) |
| Keep-alive race: 23/960 failures with a 90 s pool, 0/960 with the 4 s default (SSH-tunnel reproduction) | README, docs | RC R-4 | yes (RC allowed #8); docs state it was **not** reproduced live and that the historical event is unattributed |
| Invalid-output replay: 18 events, 0 × 502, 36/36 delivered byte-identical | docs | RC R-1 | yes (RC allowed #5) |
| HTTP semantics 422/429/503/504/502 | README, docs | RC tests, fault matrix 27/27 | yes (RC allowed #6) |
| RC regression: 60/60 perf checks; 1.55 M soak requests, 0 failed; 75,839 adversarial, 0 unexpected; 27/27 faults; reproducible archives | README, benchmarks | `REGRESSION_RESULTS.md`, `FINAL_BENCHMARKS.md` | yes (engineering record) |
| Restart ready in 36 ms; 8/8 in-flight streams completed on SIGTERM; 5,020/5,020 stress requests | docs | FQ Phase H | yes (measured, labelled qualification build) |
| Alias splice 92 → 353 req/s on 1 MiB requests | deep dive, article draft | Ascension profile table | yes — labelled gateway-only |
| Leak scans found no credentials | README, security | FQ leak scan; RC container log scan | yes |
| One third-party Go module | README, docs | `go.mod` | yes |
| `govulncheck`: no vulnerabilities in the release build (go1.26.11) | security doc, changelog | `reports/launch/ARTIFACT_VERIFICATION.md` | yes (launch evidence) |

## Disallowed claims — checked absent

| Disallowed | Status |
|---|---|
| Baton makes inference faster / any N× speed-up (incl. "120× faster") | absent; README and FAQ state the opposite explicitly |
| Gateway-only numbers presented as inference performance | absent; every gateway-only table carries the label |
| Improved prefix-cache hit rate or cached latency | absent; stated as a non-claim |
| "Fixes tool-call errors" in general / escape repair as universal | absent; repair always labelled model-specific and opt-in |
| "≥ 99% tool retention" / selection without accuracy loss | absent; 97.4% stated |
| "The championship 502s are fixed" | absent; stated as mitigated, unattributed |
| "Safer than direct" for tool execution | absent; docs say Baton never executes tools and agents must authorize calls |
| Anything measured live on the RC binary | absent; every live number is labelled as the qualification build, and the docs say the RC was not re-run |
| "Production-proven"; other models/GPUs/multi-replica; TensorZero or Agentgateway results | absent; "public beta"; unmeasured systems named as not measured |
| Marketing superlatives (revolutionary, world's fastest, unbeatable, blazing, …) | absent (grep of README, docs, examples, .github, launch drafts) |

## Corrections made during the audit

1. The live keep-alive row in `docs/benchmarks/live-inference.md` first said
   the 90 s pool "reproduced" the race live; the raw data shows it did not
   (240/240 at this sample size). Corrected; the reproduction is the SSH-tunnel
   run.
2. The live build is described precisely: binary `0.2.0-ascension-fq` from
   `21cfcbb`, Go code identical to the frozen qualification commit `4433b7e`.
3. A parser-corpus case count and a provider contract-case count were removed
   from the README because no report states them.
