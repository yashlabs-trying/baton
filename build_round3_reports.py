#!/usr/bin/env python3
import json
from pathlib import Path

ROOT=Path(__file__).resolve().parent
OUT=ROOT/"reports/intelligence-lab-live-round3"
EV=OUT/"evidence"
G=json.loads((EV/"generalization_summary.json").read_text())
K2=json.loads((EV/"k2_generalization_summary.json").read_text())
SL=json.loads((EV/"shortlist_summary.json").read_text())
GS=json.loads((EV/"guided_generation_results.jsonl").read_text().splitlines()[0]) if False else json.loads((OUT/"guided_generation_summary.json").read_text())
OG=json.loads((EV/"oracle_gap_analysis.json").read_text())
REC=json.loads((EV/"required_tool_recall.json").read_text())
FP=json.loads((EV/"frozen_final_policy_manifest.json").read_text())
CACHE=json.loads((EV/"cache_observations.jsonl").read_text().splitlines()[0])

R={}
R["00_EXECUTIVE_FINAL_INTELLIGENCE_VERDICT.md"]=f"""# Round 3 executive final intelligence verdict

**No new universal intelligence policy is justified. The Round 2 lexical pruning policy remains the frozen reference; its apparent advantage did not generalize to a harder 60-task ambiguous/multi-step cohort. Native guided JSON was independently replicated as a structural-generation signal.**

- Generalization cohort: Direct **1/60**, lexical k=8 **2/60**, oracle **11/60**, k=2 **4/60**. The oracle still fails 49/60, so this cohort is floor-limited by model/tool orchestration, not only by catalog selection.
- The frozen k8 policy had a k8 required-tool recall of **100%** offline, but success remained **2/60**: availability of the required tool is not sufficient.
- k=2/4/6/12 all achieved **24/24** on the homogeneous Round 2 confirmation lookup cohort; k=2 reached **3,850 tokens/success** vs k=8 **10,501** and oracle **1,696**. However k=2 required recall is only **78.3% overall**, and **60% on multi-step tasks**. It is not a safe universal policy.
- Guided JSON replication: ordinary **0/24 raw valid and 0/24 semantic**; guided **23/24 valid and 20/24 semantic**. This is a strong structural-generation result, but 4 semantic failures and +16.8% tokens remain.
- Cross-model: **NOT TESTED**. Real enterprise tools: **BLOCKED**. Cache/compute: **UNKNOWN**. Selective restoration and dependency expansion: **NOT TESTED**.
- GPU services stopped at **12:34:25 UTC** after **54.4 minutes**; 2 MiB remains. **Termination not confirmed.**
- **Final policy remains round2_large_catalog_lexical_prune_v1; no production integration; sealed holdout untouched.**
"""

R["01_ROUND2_EVIDENCE_VERIFICATION.md"]="""# Round 2 evidence verification

- Round 2 reports zip SHA-256 `74ce2b23...c4bed`; evidence `4cd7a5a8...a6b4e`; harness `3844d0f6...84460`; bundle `0918f4e3...f7992` — verified.
- Round 2 worktree: `baton-intelligence-lab-round2`, branch `research/intelligence-discovery-round2`, HEAD `1d42a12`.
- Frozen policy `round2_large_catalog_lexical_prune_v1`: min 20 tools, k=8 BM25, core workspace tools, full restore on a pruned-tool request, original schemas/validation authoritative.
- Round 2 confirmation: 24/24 vs 15/24; 10,501 vs 31,895 tokens/success; 9 wins, 0 losses.
- Round 2 guided JSON: 7/8 valid/semantic in an 8-case adversarial probe; not independently replicated at that time.
- Round 2 JSON reminder failed Stage C; completion/typed tool/field/token-budget were not promoted.
- Round 3 preserves the Round 2 worktree and artifacts; no edits were made there.
"""

R["02_TOOL_GENERALIZATION_COHORT.md"]="""# Tool generalization cohort

60 constructed tasks, frozen before execution, six families:
- ambiguous selection (10)
- similar capabilities (10)
- multi-step search→retrieve (20)
- cross-application lookup (10)
- long-horizon repeated lookup (10)

Catalogs: 10 / 20 / 50 tools. Required-tool metadata is evaluation-only and never enters the selector. Initial files are empty; independent JSON verifier checks `answer.json`.

This cohort deliberately includes tasks the model may fail even with privileged tools. It is not a sealed holdout and has not been used to tune policy.
"""

R["03_AMBIGUOUS_TOOL_SELECTION_RESULTS.md"]=f"""# Ambiguous tool-selection results

| Arm | Success | Tokens | Calls |
|---|---:|---:|---:|
| Direct full catalog | {G['A_direct']['success']}/60 | {G['A_direct']['tokens']:,} | {G['A_direct']['calls']} |
| Frozen lexical k8 | {G['D+lexical_prune_k8_restore']['success']}/60 | {G['D+lexical_prune_k8_restore']['tokens']:,} | {G['D+lexical_prune_k8_restore']['calls']} |
| Oracle subset | {G['D+oracle_subset']['success']}/60 | {G['D+oracle_subset']['tokens']:,} | {G['D+oracle_subset']['calls']} |
| k2 shortlist | {K2['D+lexical_prune_k2']['success']}/60 | {K2['D+lexical_prune_k2']['tokens']:,} | {K2['D+lexical_prune_k2']['calls']} |

- Ambiguous and similar families were **0/10** in all arms; the model did not reliably execute the intended lookup/write even with the oracle tool list.
- The k8 policy produced **2 wins, 1 loss** vs Direct (p=1.0); not a generalization success.
- The oracle produced **11 wins, 1 loss** (p=0.0063), showing headroom but also that 49/60 tasks remained unsolved with privileged tools. This is a model/orchestration floor.
- Do not interpret k8's 100% offline required-tool recall as solved task intelligence; selection availability is not enough.
"""

R["04_MULTISTEP_AND_DEPENDENCY_RESULTS.md"]=f"""# Multi-step and dependency results

- Multi-step family: **0/20** for Direct, frozen k8 and k2; oracle **0/20** as well. The model did not complete search→retrieve→write reliably.
- Long-horizon family: Direct 0/10, k8 1/10, k2 3/10, oracle 7/10.
- Cross-application: Direct 1/10, k8 1/10, k2 1/10, oracle 1/10.
- Dependency expansion was **NOT TESTED**; no trusted dependency metadata was frozen.
- Required-tool recall was measured offline: k8 100%, k6 98.3%, k4 96.7%, k2 78.3%. k2's multi-step recall was 60%.
- A selector cannot be credited for success when the model fails after the required tools are visible. This cohort is floor-limited.
"""

R["05_ORACLE_GAP_DECOMPOSITION.md"]=f"""# Oracle gap decomposition

## Generalization cohort
| Arm | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | {G['A_direct']['success']}/60 | {G['A_direct']['tokens']:,} | {G['A_direct']['calls']} | {G['A_direct']['tokens_per_success']:,} |
| Lexical k8 | {G['D+lexical_prune_k8_restore']['success']}/60 | {G['D+lexical_prune_k8_restore']['tokens']:,} | {G['D+lexical_prune_k8_restore']['calls']} | {G['D+lexical_prune_k8_restore']['tokens_per_success']:,} |
| k2 | {K2['D+lexical_prune_k2']['success']}/60 | {K2['D+lexical_prune_k2']['tokens']:,} | {K2['D+lexical_prune_k2']['calls']} | {K2['D+lexical_prune_k2']['tokens_per_success']:,} |
| Oracle | {G['D+oracle_subset']['success']}/60 | {G['D+oracle_subset']['tokens']:,} | {G['D+oracle_subset']['calls']} | {G['D+oracle_subset']['tokens_per_success']:,} |

- Even oracle selection did not reach 50% success; the remaining gap is mostly model/tool orchestration and task difficulty, not catalog tokens alone.
- On the homogeneous Round 2 confirmation cohort, the gap is more interpretable: full 31,895, k8 10,501, k2 3,850, oracle 1,696 tokens/success. k2 closes most token distance but loses required-tool recall on multi-step tasks.
"""

R["06_SHORTLIST_OPTIMIZATION_EXPERIMENTS.md"]=f"""# Shortlist optimization experiments

Round 2 confirmation cohort, 24 homogeneous large-catalog lookups:

| K | Success | Tokens | Calls | Tokens/success | Required recall (diverse cohort, offline) |
|---:|---:|---:|---:|---:|---:|
| full | 15/24 | 478,419 | 54 | 31,895 | 100% |
| 2 | 24/24 | 92,409 | 72 | 3,850 | 78.3% |
| 4 | 24/24 | 169,717 | 72 | 7,072 | 96.7% |
| 6 | 24/24 | 203,342 | 72 | 8,473 | 98.3% |
| 8 (frozen) | 24/24 | 252,020 | 72 | 10,501 | 100% |
| 12 | 24/24 | 398,644 | 72 | 16,610 | 100% |
| oracle | 24/24 | 40,705 | 72 | 1,696 | Oracle |

- k2 is the strongest efficiency variant on homogeneous lookup tasks: **3.04x fewer tokens/success than frozen k8** and **8.3x fewer than full catalog**.
- k2 is **not safe universally**: 78.3% all-required recall, 60% on multi-step; it did only 4/60 on the diverse cohort (though better than k8's 2/60).
- k4/k6 preserve higher recall but still miss some multi-step required tools.
- No adaptive confidence/K policy was validated; no new K policy is frozen.
"""

R["07_SELECTIVE_RESTORATION_EXPERIMENTS.md"]="""# Selective restoration experiments

**NOT EXECUTED.** The frozen policy's full-catalog restore was used. Selective requested-tool restore, dependency restore and bounded expansion were not implemented or tested. No claim is made about their cost or correctness. The existing full-restore behavior remains the only tested fallback.
"""

R["08_REQUIRED_TOOL_RECALL.md"]=f"""# Required tool recall

Offline evaluation against the frozen generalization cohort (required-tool metadata never used by the selector):

| K | All-required recall |
|---:|---:|
| 2 | 78.3% |
| 4 | 96.7% |
| 6 | 98.3% |
| 8 | 100% |
| 12 | 100% |

By family: k2 multistep 60%, similar 70%, ambiguous 90%, long-horizon 90%, cross-app 100%. k8 was 100% in all five families.
The frozen k8 policy is recall-safe on this cohort but its task success remained 2/60; recall is necessary, not sufficient.
"""

R["09_NATIVE_GENERATION_REPLICATION.md"]=f"""# Native generation replication

Independent 24-case structured cohort:

| Condition | Raw valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|
| Ordinary | 0/24 | 0/24 | {GS['ordinary']['tokens']} |
| vLLM guided_json | 23/24 | 20/24 | {GS['guided_json']['tokens']} |

- Ordinary outputs were markdown-fenced; raw validity was zero.
- Guided JSON prevented the envelope failures and achieved 23/24 valid and 20/24 semantic.
- Four guided cases remained semantically wrong or invalid: code indentation, embedded JSON-string interpretation, empty-object shape, and array string wording. Constraint validity is not semantic correctness.
- Guided used 1,836 vs 1,572 tokens (+16.8%) in this small probe; grammar compile time and TTFT were not captured.
- **Verdict: independently replicated structural-generation signal; not a production policy.**
"""

R["10_GENERATION_APPLICABILITY_AND_OVERHEAD.md"]="""# Generation applicability and overhead

- Conservative activation would require an explicit structured-output requirement, backend support for `guided_json`, a known JSON-schema dialect, and an enforceable original contract.
- The mechanism is not suitable for ordinary conversational requests or tool-call streams where the runtime does not constrain the actual tool-argument grammar.
- Grammar compilation/cache and first-token overhead were not measured; do not claim positive latency economics.
- If the original contract requires exact bytes or a different envelope, abstain. Use deterministic normalization only under its separate Level 3 authorization.
"""

R["11_CROSS_MODEL_GENERALIZATION.md"]="""# Cross-model generalization

**NOT TESTED.** No hosted model spend was authorized for Round 3. Only Qwen2.5-7B-AWQ was run. No claim is made that pruning, k2 shortlists, or guided JSON generalize to Gemini, DeepSeek, Mistral, or stronger Qwen models. A separately authorized cross-model block is required.
"""

R["12_REAL_ENTERPRISE_TOOL_WORKFLOWS.md"]="""# Real enterprise tool workflows

**BLOCKED.** No authorized Composio account or credentials were supplied. All tool experiments used local fixture schemas and local executors. No external GitHub/Sheets/Drive execution occurred. Do not interpret local fixtures as enterprise validation.
"""

R["13_ACTUAL_CACHE_AND_COMPUTATION.md"]=f"""# Actual cache and computation

- Cache probe: two repeated 284-token requests; latency 1,389 → 840 ms; `prompt_tokens_details.cached_tokens=0`; prefix-cache metric deltas were 0.
- Therefore actual cached/uncached computation is **UNKNOWN**; the probe cannot establish cache savings or cache disruption.
- No prefill/decode duration, TTFT, GPU utilization attribution or GPU-hour throughput was captured.
- Token savings are model-visible billed/token counts, not proven GPU-compute savings. Do not claim 1.5–3x runtime speedup.
"""

R["14_USEFUL_WORK_THROUGHPUT.md"]="""# Useful work throughput

**NOT TESTED.** This round ran sequential paired episodes, not a concurrent useful-work workload. Wall times are recorded per episode, but tasks per GPU-hour, concurrent throughput and GPU service time are not established. The Round 2 task success economics remain the strongest available data.
"""

R["15_COMBINED_INTELLIGENCE_ABLATIONS.md"]="""# Combined intelligence ablations

**NOT EXECUTED in Round 3.** No Baton combined or Direct-equivalent combined arm was run. Round 2's combined test showed no additive benefit: JSON+lexical 23/24 vs lexical 23/24, with one regression; JSON alone 9/24. The final policy therefore excludes JSON reminder and completion mechanisms.
"""

R["16_ADVERSARIAL_CORRECTNESS_AND_SECURITY.md"]="""# Adversarial correctness and security

- Tool catalog fixtures used local, bounded schemas; original validation remains authoritative.
- Required-tool metadata is evaluation-only and does not enter selection.
- No unauthorized tool was executed; external accounts were unavailable.
- k2's 78.3% required recall is a correctness risk; it must not be promoted without an abstention/recall guard.
- Guided JSON improves structural validity but does not guarantee semantic correctness; 4/24 cases remained wrong.
- Normalization was not newly executed in Round 3; Round 2 constraints remain (no eval, no expressions, lossless only, abstain when ambiguous).
- Transport duplicate-replay safety remains the lab fix `9846f62`, verified in prior rounds.
- Sealed holdout untouched.
"""

R["17_COMPLETE_REGRESSION_FORENSICS.md"]="""# Complete regression forensics

- **Frozen k8 generalization:** 2 wins, 1 loss vs Direct; 57 both-failure. The single loss and low overall success are model/orchestration failures; the required tools were present (k8 recall 100%).
- **Oracle generalization:** 11 wins, 1 loss; 48 both-failure. Even privileged selection leaves a large model/tool-execution floor.
- **k2 generalization:** 4/60 vs 1/60; required recall only 78.3%, so some failures are selection-exclusion risks; others remain model failures.
- **Shortlist confirmation:** no losses; all K variants 24/24 on homogeneous lookup, so k2's efficiency is real but not general.
- **Guided JSON:** 23 valid, 20 semantic; four failures are semantic/shape issues, not just syntax.
- No cache or latency regression claim can be made because those metrics are unknown.
"""

R["18_FINAL_INTELLIGENCE_PARETO_FRONTIER.md"]="""# Final intelligence Pareto frontier

On the homogeneous 24-task confirmation cohort:
- Direct: 15/24, 31,895 tokens/success, 3.6 calls/success.
- Frozen k8: 24/24, 10,501, 3.0.
- k2: 24/24, 3,850, 3.0.
- Oracle: 24/24, 1,696, 3.0.

On the diverse 60-task cohort:
- Direct 1/60; k8 2/60; k2 4/60; oracle 11/60.

The frontier is conditional: k2 is efficient only on homogeneous lookup and is not recall-safe for diverse workflows. No universal policy dominates. Guided JSON is a separate structural-quality frontier, not combined with catalog pruning.
"""

R["19_FROZEN_FINAL_POLICY.md"]=f"""# Frozen final policy

```json
{json.dumps(FP, indent=1)}
```

**Final decision:** preserve the Round 2 k8 lexical policy as the research reference. Do not promote k2/k4/k6, JSON reminder, completion continuation, typed JSON tool, field-weighted or token-budget variants. Guided JSON is a separate Level 2 candidate requiring backend/applicability validation. No production integration.
"""

R["20_PRODUCTION_INTELLIGENCE_ARCHITECTURE.md"]="""# Production intelligence architecture

Evidence-supported components only:
1. A lightweight immutable per-request tool-capability index.
2. Explicit authorization for catalog pruning.
3. k8 lexical shortlist with core tool retention and full-catalog restoration.
4. Required-tool recall guard/abstention before pruning (needed because k2 was unsafe).
5. Original schema/validation enforcement and tenant isolation.
6. Optional native guided JSON only when the backend and explicit output contract support it.
7. No mandatory extra LLM, embedding service, vector DB, Redis, or online learning.

For diverse multi-step tasks, the evidence does not justify a stronger automatic policy. A production system should abstain or use the full catalog when recall confidence is insufficient.
"""

R["21_PRODUCTION_INTEGRATION_PLAN.md"]="""# Production integration plan

No production code changed. If later authorized:
- Add a catalog-index/selector behind explicit config and a recall guard.
- Reuse existing request lifecycle and validation; do not create a second transport.
- Bound index memory by tenant/catalog version; invalidate on catalog change.
- Instrument selector CPU, memory, selected-tool count, restore counts and outcome.
- Add a safe fallback to full catalog.
- Keep guided generation separate and off by default.
- Require tests for duplicate names, stale catalogs, unauthorized tools, dependency cycles and restoration.
- Gate on sealed qualification; no rollout before that.
"""

R["22_SEALED_QUALIFICATION_PLAN.md"]="""# Sealed qualification plan

Prepared, **not executed**. The original 42-task holdout remains closed and unmodified. A later separately authorized run should compare:
- Direct original
- LiteLLM original
- Baton transparent
- Baton frozen k8 lexical policy
- Direct with the identical policy

Use identical tasks, runtime, starting state, tools, permissions, verifier, budgets and deadlines. No tuning after opening. The current Round 3 result does not justify opening the holdout.
"""

R["23_FINAL_CHAMPIONSHIP_READINESS.md"]="""# Final championship readiness

**NOT READY.**

- No new universal intelligence policy survived the diverse cohort.
- Frozen k8 is strong on homogeneous large-catalog lookups but only 2/60 on the constructed ambiguous/multi-step cohort.
- k2 shows excellent token efficiency but unacceptable required-tool recall for multi-step tasks.
- Guided JSON is replicated structurally, not semantically robust (20/24), and its overhead is unmeasured.
- Cross-model, real enterprise tools, cache/compute, selective restoration and combined Baton arms are unexecuted.
- The sealed holdout must remain closed.

The strongest defensible claim remains the Round 2 lookup-specific lexical policy, not a championship-wide intelligence advantage.
"""

for n,t in R.items():
    (OUT/n).write_text(t.strip()+"\n",encoding="utf-8",newline="\n")
print("wrote",len(R))
