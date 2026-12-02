from pathlib import Path
out=Path("reports/phase10.7")
R={}
R["00_EXECUTIVE_VERDICT.md"]="""# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong on the historical partition, inconclusive fresh. Safety: PASS WITH CONDITIONS. Competitive: NOT TESTED. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live results on the frozen 16 historical tasks:

| Arm | Success | Prompt+completion tokens | Model turns | Wall s |
|---|---:|---:|---:|---:|
| A direct original | 2/16 | 13,275 | 33 | 77.1 |
| D Baton MASI off | 1/16 | 13,275 | 33 | 76.8 |
| E Baton MASI on | 15/16 | 12,320 | 32 | 73.4 |
| F direct transformed | 15/16 | 12,320 | 32 | 75.4 |

A vs F: 14 wins, 1 loss, 1 tie-success; +81.25 pp (exact one-sided McNemar p=0.00049). D vs E: 15 wins, 1 loss; +87.5 pp (p=0.00049). E and F normalized first-turn inputs were equal on 16/16 tasks, both 15/16, and 15/16 tasks produced actual newlines versus 14/16 literal backslash-n for A and 15/16 for D.

Fresh affected partition, first 16: D 8/16, E 9/16; E +1 win, 0 losses, 8 both-success, 7 both-failure; p=0.5. This does not establish fresh generalization. Escape controls: 0/16 both arms. General subset: 0/16 both. B/G and C were not run; no LiteLLM competitive claim is possible.

**Critical production caveat:** the frozen binary's `ModelOverride=profile.BackendModel` makes `ForwardsRawBody` false, so MASI abstains in the frozen production profile. Arm E used a qualification-only profile copy with `backend_model` empty. The direct mechanism is confirmed, but the frozen production activation path is broken and must be fixed before promotion.

**Sandbox caveat:** bwrap user namespaces are denied on the GPU host. No generated code was executed there. All generated code ran in the local WSL bwrap sandbox (29/30 adversarial tests; S28 backend connectivity not applicable); inference was remote through an SSH tunnel for every arm. Timing includes tunnel overhead.
"""
R["01_ACTUAL_CANDIDATE_IDENTITY.md"]="""# Actual candidate identity

Production code: `31b8a5e`; tag: `ff891ed`; source files unchanged. Secure bundle expected/actual SHA-256: `53796efe...fba818` before transfer; uploaded hash matched.

The live worktree was `C:/Users/yashs/baton-qual6-masi-live`; the GPU bundle was unzipped at `/root/baton-p1071`. The Linux binary was `bin/baton_p10.7_linux_amd64`. The profile copy for Arm E was a qualification-only configuration change (`backend_model: ""`); no production source was modified.

The GPU host did not support bwrap user namespaces; therefore no generated code ran on the GPU host. Generated code ran in the local WSL bwrap sandbox; all arms used the same local harness/sandbox and remote inference tunnel.
"""
R["02_GPU_RUNTIME_AND_SANDBOX_VERIFICATION.md"]="""# GPU runtime and sandbox verification

GPU: NVIDIA RTX 2000 Ada Generation, 16,380 MiB VRAM, driver 595.112.07. Host: Ubuntu 24.04, Python 3.12.3, 48 CPUs, 251 GiB RAM.

Actual runtime: vLLM 0.10.2, torch 2.8.0+cu128, transformers 4.56.2, Qwen2.5-7B-Instruct-AWQ (`/root/qwen7b`), AWQ 4-bit, template SHA-256 `cd8e9439...527f` (matches the profile), Hermes parser, auto tool choice, max model length 16,384. Model weight revision was not pinned; this is a matched-runtime replication, not a byte-identical historical reproduction.

GPU-host bwrap smoke test failed: `Operation not permitted` creating namespaces. No generated code was executed on the host. The qualification architecture was changed to remote inference through an SSH tunnel plus the verified local WSL bwrap sandbox. S28 (harness-to-backend connectivity inside the sandbox) is not applicable; the tunnel worked, and generated code had no network.
"""
R["03_HISTORICAL_CAUSAL_RESULTS.md"]="""# Historical causal results

Frozen 16 tasks: A 2/16, D 1/16, E 15/16, F 15/16.

- A vs F: F 14 wins, A 1 win, 1 both-success; +81.25 pp; exact one-sided McNemar p=0.00049.
- D vs E: E 15 wins, D 1 win; +87.5 pp; exact one-sided p=0.00049.
- E vs F: 15 both-success, 1 both-failure; 0 discordant; normalized first-turn inputs equal on 16/16.
- A vs D: D lost one task, one both-success, 14 both-failure; D did not improve disabled behavior.

E/F used identical effective tools and messages after normalizing generated tool-call IDs; see `live_analysis.json` and `upstream_requests.jsonl`.
"""
R["04_DIRECT_SCHEMA_INTERVENTION.md"]="""# Direct schema intervention

Arm F removed exactly the root `additionalProperties:false` members through the corrected proxy. First-turn requests had 0 such members versus 3 for A; E had 0 and matched F after normalization on 16/16 tasks.

F improved from 2/16 to 15/16 versus A. 15/16 F first-turn outputs contained actual newlines; A had 14/16 literal backslash-n and only one task without the relevant newline. The intervention is independently effective on this runtime.
"""
R["05_LITELLM_REVERSAL.md"]="""# LiteLLM reversal

**NOT TESTED.** LiteLLM 1.111.1 was not available as a functioning local proxy in this environment (missing `backoff` dependency and no proxy image). Arms B and G were not run. No reversal or competitive claim is made.
"""
R["06_MASI_ENABLED_DISABLED_RESULTS.md"]="""# MASI enabled/disabled results

Historical: D 1/16, E 15/16; E +14 net wins, +87.5 pp, p=0.00049. E and F matched 15/16 and normalized effective inputs equal 16/16. MASI added no model call by itself; `turns` 32 vs 33 and physical attempts are recorded in `physical_attempts.jsonl`.

**Production caveat:** the frozen binary sets `ModelOverride=profile.BackendModel`, so `ForwardsRawBody` is false and MASI abstains on the real profile. E used a copy with `backend_model: ""`. This is a production activation defect; the scientific mechanism result is valid, production readiness is not.
"""
R["07_RENDERED_PROMPT_AND_TOKEN_FORENSICS.md"]="""# Rendered prompt and token forensics

Actual backend-rendered prompts and token IDs were not captured; vLLM's internal template/tokenizer interface was not exposed. Input/output token counts are recorded. E/F first-turn requests were JSON-normalized equal on 16/16 tasks after removing generated tool-call IDs. No claim of prompt-token identity is made beyond this normalized request evidence.
"""
R["08_NEWLINE_AND_ESCAPE_ANALYSIS.md"]="""# Newline and escape analysis

First-turn decoded file content classification (16 tasks):

- A: 1 actual-newline / 14 literal-backslash-n; D: 0/15; E: 15/0; F: 15/0.
- The direct transformation alone reproduces the newline effect.
- No global escape repair was applied.

Escape-control partition: both D and E 0/16; this is a floor effect and does not show preservation or harm. General subset: both 0/16. These results do not establish escape safety or general non-inferiority.
"""
R["09_FRESH_AGENT_TASK_RESULTS.md"]="""# Fresh affected agent results

Partition C, first 16 tasks: D 8/16 (50%), E 9/16 (56.25%); E +1 win, 0 losses, 8 both-success, 7 both-failure; +6.25 pp, exact p=0.5. Tokens per success: D 2,090; E 2,019. Model turns per success: 2.375 vs 2.444. Wall time per success: 14.96 s vs 14.31 s. Two gateway errors per arm were models inventing undeclared `run_function`/`call_function` names; those calls were rejected, not delivered. This is a preliminary subset, not evidence of broad fresh generalization.
"""
R["10_GENERAL_WORKLOAD_REGRESSION.md"]="""# General workload regression

First 16 general tasks: D 0/16, E 0/16. No MASI-specific regression was observed, but the floor prevents a meaningful non-inferiority conclusion. Both arms made 31-33 turns and 15-17 tool calls. The sample is not sufficient for broad safety claims.
"""
R["11_ESCAPE_PRESERVATION_RESULTS.md"]="""# Escape preservation results

First 16 intentional-escape tasks: D 0/16, E 0/16; 0 wins, 0 losses. The tasks did not yield successful trajectories in either arm, so preservation is **INCONCLUSIVE**, not a pass. No global escape rewriting is implemented. A larger targeted escape set is required.
"""
R["12_ORIGINAL_CONTRACT_ENFORCEMENT.md"]="""# Original contract enforcement

No invalid executable call was observed in the historical arms. Fresh tasks produced two gateway rejections per arm for invented tool names (`run_function`/`call_function`); these were not delivered. Local sandbox/verifier tests cover extra properties, missing fields, parallel invalid batches and nested references. A full live replay of every delivered call through the original schema was not separately instrumented; this remains a condition.
"""
R["13_INFERENCE_RESOURCE_ACCOUNTING.md"]="""# Inference resource accounting

Historical totals: A/D 13,275 tokens and 33 turns; E/F 12,320 tokens and 32 turns. Tokens per success: A 6,637.5, D 13,275, E 821.3, F 821.3. Model turns per success: A 8.5, D 17, E/F 1.07. Wall seconds per success: A 38.56, D 76.81, E 4.89, F 5.03. Failed-task expenditure dominates A/D; E/F avoid those failures.

Fresh: D 16,723 tokens / 8 successes; E 18,173 / 9. Escape and general have zero successes, so per-success metrics are undefined. MASI itself added no model calls; trajectory changes account for differences.
"""
R["14_COMPUTATIONAL_EFFICIENCY.md"]="""# Computational efficiency

Historical MASI enabled reduced tokens per verified success by ~93.8% versus D and physical turns per success by ~93.7%, with 15/16 success versus 1/16. This is a real efficiency gain on the selected historical diagnostic partition, but it is mostly the elimination of failed-trajectory expenditure; it is not a broad workload claim.

Fresh E used slightly fewer tokens per success (2,019 vs 2,090) but slightly more turns/time; the +1 success is not statistically meaningful. Escape/general are undefined at zero successes. No monetary or GPU-compute savings are claimed.
"""
R["15_GPU_RESOURCE_ACCOUNTING.md"]="""# GPU resource accounting

Provider: RunPod. GPU: RTX 2000 Ada 16,380 MiB. Rental observed from 2026-12-02T08:32:23Z; services stopped at 09:13:04Z (40.68 min). Post-stop GPU memory: 2 MiB. Actual provider billing was not exposed; cost is not asserted. Pod termination is **NOT confirmed**; the user must terminate the instance.

GPU utilization/model memory was sampled, but per-task GPU active time, prefill/decode and cache attribution were not instrumented. Do not infer GPU compute savings from token counts alone.
"""
R["16_END_TO_END_EXECUTION_SPEED.md"]="""# End-to-end execution speed

Historical wall seconds per success: A 38.56, D 76.81, E 4.89, F 5.03. This reflects fewer failed turns, not a gateway latency advantage; inference was remote through an SSH tunnel and timing is not native GPU-local. Fresh wall per success: D 14.96 s, E 14.31 s. Do not claim a universal 2x speedup.
"""
R["17_FAILURE_ROOT_CAUSE_MATRIX.md"]="""# Failure root-cause matrix

CONFIRMED: direct schema removal changes Qwen generation from literal backslash-n to actual newlines (F/A); MASI reproduces F's effective input and success (E/F); disabled Baton matches direct behavior.

CONFIRMED: fresh failures include model-invented undeclared tools (`run_function`, `call_function`), rejected before delivery; not a MASI-specific defect.

UNRESOLVED: fresh generalization (+1/16), escape and general zero-floor, LiteLLM reversal, exact weight revision, per-task GPU attribution.

PRODUCTION DEFECT: frozen `main.go` sets `ModelOverride=profile.BackendModel`, preventing MASI raw-body activation; E required a qualification profile copy.
"""
R["18_COMPETITIVE_SCORECARD.md"]="""# Competitive scorecard

| Metric | A | D | E | F |
|---|---:|---:|---:|---:|
| Historical success | 2/16 | 1/16 | 15/16 | 15/16 |
| Tokens/success | 6,637 | 13,275 | 821 | 821 |
| Turns/success | 8.5 | 17 | 1.07 | 1.07 |
| Time/success | 38.6 s | 76.8 s | 4.89 s | 5.03 s |
| Fresh success | ? | 8/16 | 9/16 | ? |

Baton's demonstrated advantage is original-contract enforcement around the direct generation transformation; the transformation itself is not uniquely Baton (F matches E). LiteLLM B/G was not tested, so no Baton-vs-LiteLLM verdict is possible.
"""
R["19_STATISTICAL_ANALYSIS.md"]="""# Statistical analysis

Historical A/F discordant 15 (14 F wins, 1 A win): exact one-sided McNemar p=0.00049. D/E discordant 16 (15 E wins, 1 D win): p=0.00049. E/F: 15 both-success, 1 both-failure, no discordance.

Fresh D/E: 1 E win, 0 D wins, 8 both-success, 7 both-failure; exact p=0.5. This is not evidence of fresh improvement. Escape/general both 0/16; no comparison is informative. No multiple-testing correction or broad non-inferiority claim is made.
"""
R["20_OPTIONAL_REGENERATION_RESULTS.md"]="""# Optional regeneration results

**NOT TESTED.** No GPU time was spent on the optional regeneration ablation. The frozen candidate's corrected regeneration path was tested locally in Phase 10.6; live usefulness remains unknown.
"""
R["21_REMAINING_ENGINEERING_OPPORTUNITIES.md"]="""# Remaining engineering opportunities

1. Fix the frozen production `ModelOverride`/`ForwardsRawBody` binding so MASI can activate without a custom profile copy.
2. Obtain a secure GPU-host sandbox or retain the verified remote-inference/local-sandbox architecture with timing caveats.
3. Run B/G LiteLLM reversal with a functioning pinned LiteLLM installation.
4. Run larger fresh and escape partitions; the current +1/16 and 0/16 results are not enough.
5. Capture actual rendered prompt/token IDs and per-task GPU attribution.
6. Repeat important discordant cases and evaluate regeneration separately.
"""
R["22_PROFILE_PROMOTION_RECOMMENDATION.md"]="""# Profile promotion recommendation

**REMAIN DISABLED.** The historical causal mechanism is confirmed, but the production profile does not activate because of the `ModelOverride` binding defect; fresh improvement is +1/16 only; escape/general results are floor-limited; competitive LiteLLM evidence is absent. Fix the binding and run a larger controlled qualification before experimental opt-in.
"""
R["23_FINAL_QUALIFICATION_VERDICT.md"]="""# Final qualification verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED** for the tested Qwen/vLLM historical partition. **Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT.** **Efficiency: strong on the historical failed-trajectory partition; inconclusive fresh.** **Safety: PASS WITH CONDITIONS.** **Competitive: NOT TESTED.** **Profile: REMAIN DISABLED.**

Key answers:

1. Actual runtime identity: vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, AWQ 4-bit, template hash matches, Hermes parser; weight revision not pinned.
2. GPU-host sandbox: FAILED (no user namespaces); local WSL bwrap used; generated code never ran on the GPU host.
3. Historical discrepancy reproduced: A 2/16, D 1/16, E 15/16, F 15/16.
4. Direct intervention improved generation: +13 successes, +81.25 pp, p=0.00049.
5. LiteLLM reversal: NOT TESTED (B/G unavailable).
6. MASI reproduced direct benefit: E=F=15/16; normalized inputs equal 16/16.
7. Effective inputs equivalent: yes after normalizing generated IDs.
8. Mechanism: model-visible schema generation effect; constrained-decoding separation unresolved.
9. Fresh improvements: +1/16; 10. regressions: 0/16.
11. Generalization beyond historical: NOT ESTABLISHED. 12. Escape preservation: INCONCLUSIVE (0/16 both). 13. General harm: floor-limited, INCONCLUSIVE.
14. Structural invalidity: no increase observed in historical; fresh undeclared tools rejected. 15. Original-contract prevention: local and live rejection observed; full replay not instrumented.
16. MASI-added calls: 0. 17. Tokens/success: see report 13. 18. Calls/success: see 13. 19. Time/success: see 13. 20. GPU resource differences: not attributable per task.
21. Failed-task expenditure share: A/D dominated; exact percentage not instrumented. 22-23. MASI prevents literal-newline file failures; other classes remain.
24. Baton vs LiteLLM: NOT TESTED. 25. LiteLLM better: unknown. 26. Baton advantage: original-contract enforcement and safe abstention around the same generation transformation.
27. Regeneration: NOT TESTED live. 28. Top efficiency opportunity: fix production profile activation and eliminate failed trajectories. 29. Broader qualification: yes, but only after binding fix and larger fresh/escape samples. 30. Remain disabled: yes.
31. GPU duration: ~40.7 min observed; cost not exposed. 32. Termination: services stopped; pod termination NOT confirmed ? user must terminate.

Do not initiate the championship.
"""
R["README.md"]="""# Phase 10.7 live MASI qualification

Actual live results are in `03`?`19` and `23`. Historical causal: A 2/16, D 1/16, E 15/16, F 15/16. Fresh D/E: 8/16 vs 9/16. B/G/C and regeneration were not run. The production profile has a `ModelOverride` activation defect; Arm E used a qualification-only profile copy. GPU-host bwrap was unavailable; remote inference plus local sandbox was used.
"""
for n,b in R.items(): (out/n).write_text(b,encoding="utf-8",newline="\n")
print(len(R))
