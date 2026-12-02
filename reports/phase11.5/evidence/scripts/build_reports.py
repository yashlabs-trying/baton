from pathlib import Path
out=Path('reports/phase11.5'); out.mkdir(parents=True,exist_ok=True)
R={}
R['00_EXECUTIVE_VERDICT.md']="""# Executive verdict

**Integration: PASS WITH CONDITIONS. Correctness: PASS WITH CONDITIONS. Security: PASS WITH CONDITIONS. Cache intelligence: EXPERIMENTAL. Context intelligence: PASS WITH CONDITIONS. MASI production activation: PASS LOCALLY. Waste elimination: PASS WITH CONDITIONS. Gateway performance: PASS WITH CONDITIONS. Competitive readiness: INCONCLUSIVE. Live inference: BLOCKED (no GPU authorized).**

All three supplied artifacts matched their SHA-256 hashes. The bundle verified and exposed the expected 14-commit Phase 11 branch. Claude's snapshot baseline is tree-equivalent to our Phase 10.7 worktree except for two `__pycache__` files; the patch series applied cleanly with `git am --keep-cr`. The reports archive is byte-identical to the patched `reports/phase11` tree.

The integrated candidate passes the original dependency suite: **773 pass, 0 fail, 7 skipped**, full race suite pass, ProviderBench **803/805** with two explicit unsupported. Production MASI replay now applies on **16/16** historical requests with bytes equal to live Arm E/F on **16/16**, using the unmodified production profile.

Independent integration defects found and fixed: (1) a changed prefix could still receive an optimistic warm-cache cost; (2) process-local maphash keys prevented cross-gateway affinity; (3) session identity was not model-scoped; (4) older completions could overwrite newer session observations. Session keys now use deterministic FNV, warm placement requires a stable prefix and non-decreasing input, scope includes the model, and completions are ordered.

No GPU or paid hosted inference was used. The complete five-hour extreme campaign and LiteLLM/Bifrost comparisons are **NOT RUN/BLOCKED**; the supplied simulation is not a GPU measurement.
"""
R['01_ARTIFACT_AND_SOURCE_INTEGRITY.md']="""# Artifact and source integrity

Verified hashes:

- bundle `2689cf5b...d9148e8e`: match; `git bundle verify` ok; head `292a69e`.
- patches `7e52535d...82d2a53`: match; 14 ordered patches.
- reports `3f56ab57...0ad5a`: match; 72 files, 0 differences against patched `reports/phase11`.

The bundle's `3c363a7` baseline is tree-equivalent to our `49bc1ec` Phase 10.7 worktree except two generated `__pycache__` files. The patch series applied cleanly. Reports archive was not duplicated into a second mutable tree.
"""
R['02_BASELINE_RECONCILIATION.md']="""# Baseline reconciliation

Claude baseline `3c363a7`; our pre-integration `49bc1ec`. Production files are identical; only `benchmarks/agent/__pycache__/{gpu_agent_eval,sealed_tasks}.cpython-313.pyc` differ. Those generated files were removed from the integrated candidate.

The 14 patch commits were applied on a clean branch from `49bc1ec`; there were no source conflicts. The resulting production tree matches Claude's final tree except for our four independent fixes and the removed pycache files.
"""
R['03_INTEGRATION_CHANGE_MANIFEST.md']="""# Integration change manifest

Applied Claude's 14 commits: MASI override forwarding, evidence immutability, non-streaming usage, agent session headers, bounded affinity table/fingerprints, replica pool, session signals/placement, tenant cache salt, unified physical-attempt accounting, cost-model routing, replay/simulation tooling, soak, reports, and report corrections.

Independent corrections: deterministic cross-process keys, conservative prefix warmth, model-scoped sessions, ordered completion updates. Final code commit `ac9281b`; final tree before report commit `a2c0af4f...`; binary SHA-256 `24b778c1...fee0`.
"""
R['04_INDEPENDENT_ARCHITECTURE_AUDIT.md']="""# Independent architecture audit

The new features keep one request lifecycle: the gateway observes execution at admission, optional MASI runs before dispatch, a Pool implements the existing Backend interface, and the existing attempt/validation/delivery path is unchanged. Context observation is advisory and does not rewrite history (except MASI's authorized schema splice).

State is bounded: a fixed-capacity sharded affinity table (~121 B plus our completion-sequence field), per-replica atomics, and tenant salt memoization. No new dependency or service was added.

Main design risk remains that cache residency is inferred from placement and previous usage, not observed KV events. The code labels estimates as estimates.
"""
R['05_FULL_REGRESSION_AND_DEPENDENCIES.md']="""# Full regression and dependencies

Environment: Go 1.24.7 linux/amd64, real `modernc.org/sqlite`, `GOPROXY=off` module cache. `go mod verify`, `go build ./...`, `go vet ./...`: pass.

`go test ./...`: **773 pass, 0 fail, 7 benchmark/soak-gated skips**. `go test -race ./...`: pass. ProviderBench LOCAL: **803/805**, 2 unsupported, 106 unique providers. The Phase 7 evidence rewrite test is fixed and ordinary tests did not change frozen evidence; `BATON_WRITE_EVIDENCE` is the explicit opt-in.

Four new integration tests cover changed-prefix routing, model-scoped session keys, deterministic cross-process keys, and completion ordering.
"""
R['06_MASI_PRODUCTION_ACTIVATION.md']="""# MASI production activation

`tools/phase11/masi_binding_replay` on the frozen Phase 10.7 captures, the unmodified production profile, and a real `OpenAIBackend` with `ModelOverride=profile.BackendModel`:

- MASI applied **16/16** (previously abstained on the override).
- Outbound bytes equal recorded live Arm F **16/16**.
- Outbound bytes equal recorded live Arm E **16/16**.
- Equal to recorded Arm D **0/16**.
- HTTP 200 **16/16**.

This fixes the qualification-only-profile workaround at the production binding. It does not create new model evidence; the Phase 10.7 live result remains the behavioral evidence.
"""
R['07_CACHE_PREFIX_CORRECTNESS.md']="""# Cache prefix correctness

Independent defect found: `observeExecution` used the previous observed prompt count and `LastReplica` for a warm cost even when tools or the leading system/developer prefix changed. A session with a new system prompt could therefore be treated as cache-warm.

Fixed by requiring `LastPrefix == Shape.PrefixHash`, `LastPrefixTool == Shape.ToolsHash`, and non-decreasing input bytes before using `Preferred`/`WarmCost`. The prefix hash now includes the first non-system message so a changed task is not confused with append-only turns. `TestChangedPrefixDoesNotClaimStickyWarmPlacement` passes.

Residual: later-history replacement/branching cannot be fully proven from byte length; it is conservatively not warm when input shrinks, but same-length replacement remains an estimate.
"""
R['08_CACHE_ROUTING_AND_RESIDENCY.md']="""# Cache routing and residency

Local simulator (`tools/phase11/routesim`, 315 rows, five seeds) is labeled SIMULATED. At S1 moderate load, cache_load and session affinity both reached ~93.1% hit ratio and p95 ~7.45 s; round-robin ~50% / ~38.2 s. At S7 small-cache pressure, cache_load reached ~43.5% / p95 ~40.4 s; round-robin ~22.3% / ~110.2 s; session affinity ~37.2%.

These are model outputs, not GPU measurements. The simulator's fixed block size, serialized prefill, cache capacity and arrival assumptions materially affect absolute values; cache_load is directionally supported, not proven in production.
"""
R['09_CROSS_GATEWAY_AFFINITY.md']="""# Cross-gateway affinity

Claude used process-local `maphash` seeds for session and prefix-group keys, so independent gateway processes could not agree on rendezvous placement. The integrated candidate uses deterministic FNV-based `SessionKey`, `PrefixGroupKey`, and shape hashes.

Independent keyprobe run in two separate processes produced byte-identical session key, prefix key, tool hash and prefix hash (diff exit 0). This fixes the local determinism defect; actual multi-gateway routing remains untested.
"""
R['10_CONTEXT_AND_SESSION_INTELLIGENCE.md']="""# Context and session intelligence

Actual context replay over 354 requests / 166 sessions of vLLM-reported prompt tokens:

- byte heuristic: MAE 54.15% (n=166)
- session anchored: MAE 8.50% (n=159)
- session calibrated: MAE 2.75% (n=29)
- legacy 16B/token lower-bound violations: 0/354

The 2.75% figure is the small calibrated subset, not a universal claim. Session state is keyed by tenant + model + session; older completions cannot overwrite newer observations. Cache estimates are advisory.
"""
R['11_TENANT_CACHE_ISOLATION.md']="""# Tenant cache isolation

Local tests pass for stable per-tenant salts, distinct tenant salts, client-controlled `cache_salt` rejection, and preserving MASI model-facing bytes with salt appended last. `cache_salt` is a vLLM-specific field and is injected only through the configured backend.

Gateway salt generation and wire injection are verified locally. Actual engine enforcement, cross-tenant timing isolation and hosted-provider behavior remain **NOT TESTED**.
"""
R['12_RETRY_AND_ATTEMPT_ACCOUNTING.md']="""# Retry and attempt accounting

The existing Phase 11 tests reproduce the nested-retry defect: transport failure no longer gets a second identical retry layer; the reported case is 6 ? 3 physical requests. `TestPoolFailoverUsesTheSingleRetryBudget` verifies failover stays within one budget. Every physical dispatch increments the request counter and is exposed in `X-Baton-Physical-Attempts`.

Live retry frequency and production latency were not measured in this phase.
"""
R['13_CANCELLATION_AND_RESOURCE_CLEANUP.md']="""# Cancellation and resource cleanup

Existing cancellation tests pass: client disconnect cancels the upstream context and load accounting returns to zero. The secure local sandbox also demonstrates process cleanup for generated code. Real GPU cancellation, queued-request cancellation and slow-downstream cleanup remain **NOT TESTED**.
"""
R['14_STREAMING_AND_TOOL_INTEGRITY.md']="""# Streaming and tool integrity

The existing streaming/parser/reliability suites pass, including fragmented arguments, duplicate/invalid calls, parallel validation, original-schema enforcement and the MASI barrier. No new streaming code path was introduced by Phase 11.

Live SSE behavior, slow clients and GPU-side cancellation remain **NOT TESTED**.
"""
R['15_HOT_PATH_CPU_FORENSICS.md']="""# Hot-path CPU forensics

Measured local microbenchmarks:

- `ShapeOf`: ~47.6 ?s / 150 KB, 0 allocs (deterministic FNV after the cross-process fix; slower than Claude's process-local maphash report).
- affinity table update: ~102 ns, 0 allocs.
- pool selection: ~66 ns at 2 replicas, ~154 ns at 8, 0 allocs.
- long agent request: ~693 ?s context off, ~742 ?s observe, ~739 ?s pool3.
- MASI disabled ~50 ?s; applied ~82 ?s on the small fixture.

No CPU profile was captured in this integration; the reported 67% JSON-processing claim is historical and not independently re-profiled.
"""
R['16_JSON_PROCESSING_AND_HISTORY_COST.md']="""# JSON processing and history cost

The integration does not implement single-pass JSON decoding or incremental history reuse. The historical profile identified duplicate strict validation, `checkValid`, per-message RawMessage decoding and full-history marshaling as the main costs. They remain in the backlog; no unsafe parser replacement was attempted. `promptHash` still marshals full history where used.
"""
R['17_EXTREME_GATEWAY_PERFORMANCE.md']="""# Extreme gateway performance

Local data: disabled MASI path ~50 ?s, applied ~82 ?s on the benchmark fixture; long agent request ~693?742 ?s; shape fingerprint ~47.6 ?s at 150 KB; pool selection 66?154 ns; table update ~102 ns. These are same-host, interleaved measurements, not a controlled 1 KiB?8 MiB campaign and not GPU latency.

No material ordinary-path regression was observed in the pre-existing suite, but a full matched campaign is NOT RUN.
"""
R['18_CONCURRENCY_AND_OVERLOAD.md']="""# Concurrency and overload

Race suite passes. Existing pool tests cover cooldown, fail-open, load accounting and failover within one budget. No 500-concurrency or overload campaign was executed in this integration phase; mark goodput/p99 behavior NOT TESTED beyond the existing suite.
"""
R['19_LONG_SESSION_MEMORY_SOAK.md']="""# Long-session memory soak

The Phase 11 soak test is opt-in (`BATON_SOAK=1`) and was skipped in the normal suite. The table is hard-capped and the unit test measures the per-entry budget; a full 10/50/100/500-turn and thousands-of-session soak was **NOT RUN**. No unbounded table growth was found in code review.
"""
R['20_CACHE_SIMULATION_INDEPENDENT_VALIDATION.md']="""# Cache simulation independent validation

The supplied simulator was run independently (315 rows, five seeds). It reproduces the direction of Claude's reported result: cache_load/session affinity reduce re-prefill and p95 versus round-robin in shared-prefix workloads; cache_load is more robust under skew; unique-prompt workloads can favor simpler policies. The simulator's absolute latency depends on its prefill/queue/cache model, so these are **SIMULATED**, not GPU results. A two-replica live experiment is required.
"""
R['21_AGENT_FAILURE_INTELLIGENCE.md']="""# Agent failure intelligence

The Phase 10.7 live evidence remains the reference: historical A/D failures were literal-backslash-n file content; fresh failures included invented undeclared tool names; general failures were read-modify-write omissions; escape tasks failed in both arms. The integrated gateway can detect/reject invalid tool calls and prevent duplicate retries, but cannot supply missing model reasoning. No new live model-intelligence experiment was run.
"""
R['22_COMBINED_MECHANISM_ABLATION.md']="""# Combined mechanism ablation

The full seven-arm local/Gauntlet ablation was NOT RUN. What was measured: deterministic key fix, conservative prefix warm test, MASI production replay, context accuracy, simulation, retry tests and performance microbenchmarks. The cache mechanisms remain independently configurable; MASI remains disabled by default.
"""
R['23_LITELLM_COMPETITIVE_SCORECARD.md']="""# LiteLLM competitive scorecard

**NOT TESTED.** No verified pinned LiteLLM proxy was available in this integration run; B/G and the earlier B/G live arms remain unexecuted. No claim that Baton beats LiteLLM is supported. The only demonstrated advantage is local original-contract enforcement around the MASI transformation.
"""
R['24_BIFROST_COMPARISON.md']="""# Bifrost comparison

**NOT TESTED / BLOCKED.** Bifrost was not installed or benchmarked. No comparative claim is made.
"""
R['25_SECURITY_AND_CORRECTNESS.md']="""# Security and correctness

Local correctness: authoritative schema tests, MASI replay 16/16, tenant salt tests, retry accounting and session scoping pass. The secure benchmark sandbox remains local and was not re-run on a GPU host in this phase.

Open security conditions: actual vLLM `cache_salt` enforcement and cross-tenant timing isolation are unverified; a silent backend restart can leave stale placement state; generated-code sandbox must be verified on the eventual host.
"""
R['26_ARCHITECTURAL_COMPLEXITY.md']="""# Architectural complexity

Production delta from baseline: 15 non-test files, +1,564/?36 lines (net +1,528), no new dependency. Claude reported +1,486 net; our fixes add approximately 42 net lines. Added state is bounded; no new service, transport or inference runtime. The dominant complexity is the new affinity table/pool plus the existing multi-pass JSON path; the latter is unchanged.
"""
R['27_LIVE_GPU_QUALIFICATION_PLAN.md']="""# Live GPU qualification plan

**NOT AUTHORIZED / NOT RUN.** Prepare two identical replicas with pinned Qwen2.5-7B-Instruct-AWQ, vLLM 0.10.2 + prefix caching + prompt token details, same template/tokenizer/generation settings. Arms: single caching off/on, two-replica round-robin, least-loaded, session affinity, cache_load. A/B separates engine-native caching; C?F isolates Baton placement.

Minimum pilot: 90 minutes if throughput allows; full: 3?4 hours. Measure actual cached/uncached prompt tokens, prefix-cache queries/hits, TTFT/ITL/e2e p50/p95/p99, goodput, GPU-seconds and verified success. Retain the local sandbox if the GPU host denies bwrap namespaces.
"""
R['28_REMAINING_ENGINEERING_BACKLOG.md']="""# Remaining engineering backlog

1. Two-replica GPU cache-routing qualification.
2. Single-pass strict JSON decoding / avoid duplicate request parsing.
3. Incremental agent-history processing.
4. Backend/metrics cache residency and restart invalidation.
5. Replica identity by stable ID rather than array index across reorder/restart.
6. LiteLLM and Bifrost fair competitive runs.
7. Real cancellation and 500-concurrency campaigns.
8. Calibrated general/escape task partitions.
9. Provider prompt-cache hints and usage capture.
10. Full soak (`BATON_SOAK=1`) and original-module regression evidence.
"""
R['29_FINAL_INTEGRATED_VERDICT.md']="""# Final integrated verdict

**Integration: PASS WITH CONDITIONS. Correctness: PASS WITH CONDITIONS. Security: PASS WITH CONDITIONS. Cache intelligence: EXPERIMENTAL. Context intelligence: PASS WITH CONDITIONS. MASI production activation: PASS LOCALLY. Waste elimination: PASS WITH CONDITIONS. Gateway performance: PASS WITH CONDITIONS. Competitive: INCONCLUSIVE. Live inference: BLOCKED (no GPU).**

The 14-commit implementation is integrated and locally functional. The critical production MASI defect is fixed and replayed against live bytes 16/16. Four additional integration defects were corrected: changed-prefix warm cost, cross-process key nondeterminism, model-unsafe session scope, and out-of-order completion overwrites.

The candidate is ready for more controlled local testing and a two-replica inference qualification, but not for production promotion. LiteLLM/Bifrost, real GPU routing, actual cache isolation, silent restart invalidation and full overload/soak behavior remain unproven.

No GPU or paid inference was used. Do not initiate the championship.
"""
R['README.md']="""# Phase 11.5 unified integration

Artifacts verified; 14 Claude commits integrated; four independent correctness fixes applied. Local suite: 773 pass, 0 fail, 7 skip, race pass. MASI production replay 16/16. GPU/competitive work is NOT RUN. See `00`, `06`, `07`, `09`, `20`, and `29`.
"""
for n,b in R.items(): (out/n).write_text(b,encoding='utf-8',newline='\n')
print(len(R))
