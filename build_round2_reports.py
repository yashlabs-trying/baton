#!/usr/bin/env python3
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OUT = ROOT / "reports/intelligence-lab-live-round2"
EV = OUT / "evidence"
S = {n: json.loads((EV / f"{n}_summary.json").read_text()) for n in ["stage_c", "generation_variants", "tool_variants", "tool_confirmation", "combined", "oracle"]}
S["stage_c"] = json.loads((EV / "stage_c_summary.json").read_text())
SC = json.loads((EV / "stage_c_exact_replication.json").read_text())
OG = json.loads((EV / "oracle_gap_analysis.json").read_text())
SG = json.loads((EV / "structured_generation_summary.json").read_text())
FP = json.loads((EV / "frozen_policy_manifest.json").read_text())

R = {}
R["00_EXECUTIVE_DISCOVERY_VERDICT.md"] = f"""# Round 2 executive discovery verdict

**The dominant Round 2 result is tool-catalog intelligence, not the JSON reminder. Lexical catalog pruning with restoration was independently confirmed on two new large-catalog development cohorts. The original JSON reminder failed exact Stage C replication.**

- **Lexical pruning k=8 + restore:** discovery **24/24 vs 10/24**; independent confirmation **24/24 vs 15/24**. Confirmation tokens/success **10,501 vs 31,895** (-67.1%), calls/success **3.0 vs 3.6**. Nine confirmation wins, zero losses.
- **Oracle sufficient subset:** 24/24, **1,696 tokens/success**, but it is diagnostic only.
- **JSON reminder:** Stage C exact replication **3/72 vs 6/72 baseline; 0 wins, 3 losses**. It did not replicate. In screening it was 11/24 vs 7/24, but that signal is not stable. Do not promote it.
- **Python-literal normalization:** Stage C **9/72 vs 6/72; 3 wins, 0 losses**, all three from R_dp01; zero extra calls. Narrow but safe development signal.
- **Native guided JSON:** targeted adversarial cohort: ordinary generation **0/8 valid JSON**, guided_json **7/8 valid and semantic** (one transient connection error). This is the strongest generation-side signal and needs replication.
- **Combined policy:** no additive benefit. Lexical 23/24; JSON+lexical 23/24 with one regression; JSON alone 9/24. JSON reminder interferes with catalog-only tasks.
- **Completion/typed-tool:** rejected from Round 1; not repeated.
- **Cross-model:** NOT TESTED; no hosted spend was authorized in this round.
- **Sealed holdout:** untouched.
- GPU services stopped at **11:12:21 UTC** after **63.35 minutes**; 1 MiB after stop. **Pod termination is not confirmed.**
"""

R["01_ROUND1_EVIDENCE_RECONSTRUCTION.md"] = """# Round 1 evidence reconstruction

- Verified artifact identities: reports `25f3c900...55ed6`, evidence `eccdd0da...44f87`, bundle `20882730...151e`.
- Round 1 code state: branch `research/intelligence-discovery-v1`, HEAD `c6e96a8`; Round 2 is a separate worktree/branch.
- The Round 1 JSON reminder was appended only to the `write_file` tool description:
  ` For .json paths, content must be valid JSON (double quotes).`
- Five Round 1 wins were S_dp00/S_dp01 (invalid Python/JSON output recovered) and S_ja00/S_ja01/S_ja02 (missing config artifact recovered). The one regression was S_er01: baseline wrote count.json; reminder stopped after reading. Round 1 also had a 401 gateway configuration failure, excluded from model comparisons.
- Round 1 lexical pruning recovered all four lc tasks; oracle used the privileged `oracle_tools` list and cannot be deployed.
- Round 1 guided JSON screen had 8/8 valid and 6/8 semantic in both conditions; it was structurally saturated.
- The Round 2 reconstruction uses these exact conditions and preserves the sealed holdout.
"""

R["02_EXACT_STAGE_C_REPLICATION.md"] = f"""# Exact Stage C replication

Preregistered replication on the 28-task R partition, three repeats, exact Round 1 interventions.

| Condition | Units | Baseline success | Candidate success | Wins | Losses | Candidate tokens | Baseline tokens |
|---|---:|---:|---:|---:|---:|---:|---:|
| JSON reminder | {SC['D+json_reminder']['units']} | {SC['D+json_reminder']['baseline_success']} | {SC['D+json_reminder']['intervention_success']} | {SC['D+json_reminder']['wins']} | {SC['D+json_reminder']['losses']} | {SC['D+json_reminder']['intervention_tokens']} | {SC['D+json_reminder']['baseline_tokens']} |
| Python-literal normalization | {SC['D+python_literal_json']['units']} | {SC['D+python_literal_json']['baseline_success']} | {SC['D+python_literal_json']['intervention_success']} | {SC['D+python_literal_json']['wins']} | {SC['D+python_literal_json']['losses']} | {SC['D+python_literal_json']['intervention_tokens']} | {SC['D+python_literal_json']['baseline_tokens']} |
| Lexical prune k=8 + restore | {SC['D+lexical_prune_k8_restore']['units']} | {SC['D+lexical_prune_k8_restore']['baseline_success']} | {SC['D+lexical_prune_k8_restore']['intervention_success']} | {SC['D+lexical_prune_k8_restore']['wins']} | {SC['D+lexical_prune_k8_restore']['losses']} | {SC['D+lexical_prune_k8_restore']['intervention_tokens']} | {SC['D+lexical_prune_k8_restore']['baseline_tokens']} |

- The JSON reminder **failed replication**: the same R_lr03 regression occurred in all three repeats (read app.log, then stopped without writing answer.json); R_dp01 produced a malformed `[&#34;regions&#34;: ...]` wrapper instead of JSON.
- Normalization recovered R_dp01 in all three repeats; no losses; one task family only.
- Lexical pruning recovered R_lc01 in all three repeats; no losses; only four lc tasks.
- Equal aggregate success is not statistical equivalence; the paired CIs are in `paired_statistics.json`.
"""

R["03_JSON_REMINDER_CAUSAL_ANALYSIS.md"] = """# JSON reminder causal analysis

## Exact intervention
The reminder was appended to the `write_file` tool description only; no system/user instruction was changed. The reminder makes representation requirements more salient but also adds tokens and changes the tool-selection prompt.

## Round 2 screening variants
| Variant | Success | Tokens/success | Calls/success |
|---|---:|---:|---:|
| Direct | 7/24 | 14,414 | 9.71 |
| Original reminder | 11/24 | 9,078 | 6.36 |
| Minimal reminder | 10/24 | 9,893 | 6.90 |
| Precise JSON/Python distinction | 9/24 | 10,585 | 7.00 |
| Parameter-level reminder | 11/24 | 10,519 | 6.45 |
| Python-literal normalization | 8/24 | 12,613 | 8.50 |

The screening signal is real on this cohort but is not stable on the R partition. The best screening variant (original/parameter) does not justify production: original Stage C was negative. The likely cause is task-specific attention/stop behavior, not a general formatting repair: R_lr03 stopped before the final write, and R_dp01 produced a different malformed wrapper.

**Verdict: PROMISING SCREENING ONLY; EXACT REPLICATION FAILED. Reject for production.**
"""

R["04_ADVANCED_GENERATION_INTERVENTIONS.md"] = f"""# Advanced generation interventions

## Screening (24 paired JSON-artifact tasks)
| Variant | Success | Tokens | Calls |
|---|---:|---:|---:|
| Direct | 7/24 | 100,898 | 68 |
| Original reminder | 11/24 | 99,856 | 70 |
| Minimal reminder | 10/24 | 98,927 | 69 |
| Precise distinction | 9/24 | 95,265 | 63 |
| Parameter-level reminder | 11/24 | 115,711 | 71 |
| Python-literal normalization | 8/24 | 100,905 | 68 |

- Minimal and precise reminders reduce tokens but do not beat the original success count.
- Parameter placement is no better and costs more tokens.
- None of these variants is an independently replicated improvement.
- The negative Stage C result is the controlling evidence.
"""

R["05_TOOL_CATALOG_ORACLE_GAP_ANALYSIS.md"] = f"""# Tool-catalog oracle gap analysis

Independent confirmation cohort, 24 large-catalog lookup tasks, catalogs 25/50/75 tools.

| Condition | Success | Tokens | Calls | Tokens/success | Calls/success |
|---|---:|---:|---:|---:|---:|
| Direct full catalog | {OG['baseline']['success']}/24 | {OG['baseline']['tokens']:,} | {OG['baseline']['calls']} | {OG['baseline']['tokens']/OG['baseline']['success']:,.1f} | {OG['baseline']['calls']/OG['baseline']['success']:.2f} |
| Lexical prune k=8 + restore | {OG['lexical']['success']}/24 | {OG['lexical']['tokens']:,} | {OG['lexical']['calls']} | {OG['lexical']['tokens']/OG['lexical']['success']:,.1f} | {OG['lexical']['calls']/OG['lexical']['success']:.2f} |
| Oracle sufficient subset | {OG['oracle']['success']}/24 | {OG['oracle']['tokens']:,} | {OG['oracle']['calls']} | {OG['oracle']['tokens']/OG['oracle']['success']:,.1f} | {OG['oracle']['calls']/OG['oracle']['success']:.2f} |

- The oracle gap is largely **prompt-catalog token expenditure** and decision simplification: oracle uses about 6.2x fewer tokens per success than lexical pruning and 18.8x fewer than full catalog on this cohort.
- Physical calls are essentially equal (3.0 per success); the dominant difference is prompt context, not extra model turns.
- This is a **retrieval-quality opportunity**, not a claim that a deployable selector can reach oracle performance.
- The oracle has privileged `oracle_tools`; it is diagnostic only.
"""

R["06_ADVANCED_TOOL_RETRIEVAL_EXPERIMENTS.md"] = f"""# Advanced tool retrieval experiments

Discovery cohort: 24 new large-catalog tasks, catalogs 20/50/80, local Composio schemas, no external accounts.

| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | {S['tool_variants']['A_direct']['success']}/24 | {S['tool_variants']['A_direct']['tokens']:,} | {S['tool_variants']['A_direct']['calls']} | {S['tool_variants']['A_direct']['tokens_per_success']:,} |
| Lexical k=8 + restore | {S['tool_variants']['D+lexical_prune_k8_restore']['success']}/24 | {S['tool_variants']['D+lexical_prune_k8_restore']['tokens']:,} | {S['tool_variants']['D+lexical_prune_k8_restore']['calls']} | {S['tool_variants']['D+lexical_prune_k8_restore']['tokens_per_success']:,} |
| Field-weighted k=12 | {S['tool_variants']['D+field_weighted_prune_k12']['success']}/24 | {S['tool_variants']['D+field_weighted_prune_k12']['tokens']:,} | {S['tool_variants']['D+field_weighted_prune_k12']['calls']} | {S['tool_variants']['D+field_weighted_prune_k12']['tokens_per_success']:,} |
| Token-budget 6k | {S['tool_variants']['D+token_budget_prune_6k']['success']}/24 | {S['tool_variants']['D+token_budget_prune_6k']['tokens']:,} | {S['tool_variants']['D+token_budget_prune_6k']['calls']} | {S['tool_variants']['D+token_budget_prune_6k']['tokens_per_success']:,} |
| Oracle | {S['tool_variants']['D+oracle_subset']['success']}/24 | {S['tool_variants']['D+oracle_subset']['tokens']:,} | {S['tool_variants']['D+oracle_subset']['calls']} | {S['tool_variants']['D+oracle_subset']['tokens_per_success']:,} |

Planting: lexical +14 wins, 0 losses (p=0.000122); field +14/0 but 48% more tokens; token-budget +13/0; oracle +13/0.
"""

R["07_DEPENDENCY_AWARE_TOOL_SELECTION.md"] = """# Dependency-aware tool selection

**NOT EXECUTED.**

- No trusted tool-dependency metadata was available for this corpus.
- No dependency-expansion mechanism was frozen before the live run.
- The existing lexical policy keeps the four core tools and restores the full catalog on a pruned-tool call; that is a fallback, not a validated dependency model.
- Do not infer required-tool recall or dependency coverage from this round.
- Next step: construct a trusted dependency graph for the local fixture catalog, then measure recall and restore frequency separately.
"""

R["08_TOKEN_BUDGETED_CATALOG_OPTIMIZATION.md"] = f"""# Token-budgeted catalog optimization

- `token_budget_prune_6k` uses a greedy BM25 shortlist under an approximate 6,000-token budget, with full-catalog restore on a pruned-tool call.
- Discovery: 23/24, 443,838 tokens, 19,297 tokens/success; lexical k=8 was 24/24, 254,252 tokens, 10,594 tokens/success.
- Confirmation: 24/24, 478,302 tokens, 19,929 tokens/success; lexical 24/24, 252,020 tokens, 10,501 tokens/success.
- The token-budget policy did **not** outperform fixed top-k lexical selection on this corpus; its approximate cost model kept too many tools or retained irrelevant ones.
- A production selector should use actual tokenizer costs and a quality guard; those were not established here.
"""

R["09_SEMANTIC_NORMALIZATION_AND_SECURITY.md"] = """# Semantic normalization and security

- `python_literal_json` only rewrites `write_file` content for `.json` paths when the content is not JSON but is a **lossless** Python literal (dict/list/scalars), and never executes input.
- Stage C: 9/72 vs 6/72 baseline; 3 wins, 0 losses; all three wins are R_dp01 repeated. No additional calls. The normalized Python dict became valid JSON and passed the independent verifier.
- Four rewrites occurred in Round 1; three remained semantically wrong. The mechanism can fix representation, not reasoning.
- Adversarial structured outputs: ordinary generation produced markdown-fenced JSON (0/8 raw valid); after a **counterfactual** fence-stripping replay, 8/8 parsed and 6/8 were semantically correct. This is evidence for a separate agent-assisted envelope normalizer, not permission for a gateway to rewrite arbitrary content.
- Boundaries: no eval, no expressions/constructors/imports, no duplicate keys, no NaN/Inf, no non-string keys, no lossy containers, bounded size/depth, abstain when ambiguous. The original contract remains authoritative.
- **Verdict: narrow Level 3 normalization candidate; not a transparent gateway feature.**
"""

R["10_STRUCTURED_GENERATION_ADVERSARIAL_RESULTS.md"] = f"""# Structured-generation adversarial results

Eight targeted cases: nested object, array of objects, escaped code, nullable, enum, similar field names, embedded JSON string, long array.

| Condition | Valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|
| Ordinary generation | {SG['ordinary']['valid']}/8 | {SG['ordinary']['semantic']}/8 | {SG['ordinary']['tokens']} |
| vLLM `guided_json` | {SG['guided_json']['valid']}/8 | {SG['guided_json']['semantic']}/8 | {SG['guided_json']['tokens']} |

- Ordinary outputs were mostly markdown-fenced JSON; raw JSON validity was 0/8. A counterfactual fence-strip gives 8/8 parseable and 6/8 semantically correct, but this requires an agent/output-envelope normalizer.
- Guided JSON produced 7/8 valid and semantic; one embedded-JSON case hit a transient API connection error. The guided condition is a strong structural-generation signal, not yet a replicated success-rate improvement.
- Two ordinary semantic failures were genuine value/shape errors (wrong key `userId`, embedded object instead of a string), not envelope-only.
- No grammar preparation/TTFT overhead was measured; this was a single-turn probe.
"""

R["11_COMBINED_INTELLIGENCE_EXPERIMENTS.md"] = f"""# Combined intelligence experiments

24 large-catalog tasks, one repeat:

| Policy | Success | Tokens | Tokens/success | Calls |
|---|---:|---:|---:|---:|
| Direct | {S['combined']['A_direct']['success']}/24 | {S['combined']['A_direct']['tokens']:,} | {S['combined']['A_direct']['tokens_per_success']:,} | {S['combined']['A_direct']['calls']} |
| Lexical prune | {S['combined']['D+lexical_prune_k8_restore']['success']}/24 | {S['combined']['D+lexical_prune_k8_restore']['tokens']:,} | {S['combined']['D+lexical_prune_k8_restore']['tokens_per_success']:,} | {S['combined']['D+lexical_prune_k8_restore']['calls']} |
| Field prune | {S['combined']['D+field_weighted_prune_k12']['success']}/24 | {S['combined']['D+field_weighted_prune_k12']['tokens']:,} | {S['combined']['D+field_weighted_prune_k12']['tokens_per_success']:,} | {S['combined']['D+field_weighted_prune_k12']['calls']} |
| JSON reminder | {S['combined']['D+json_reminder']['success']}/24 | {S['combined']['D+json_reminder']['tokens']:,} | {S['combined']['D+json_reminder']['tokens_per_success']:,} | {S['combined']['D+json_reminder']['calls']} |
| JSON + lexical | {S['combined']['D+json_reminder+lexical']['success']}/24 | {S['combined']['D+json_reminder+lexical']['tokens']:,} | {S['combined']['D+json_reminder+lexical']['tokens_per_success']:,} | {S['combined']['D+json_reminder+lexical']['calls']} |
| JSON + field | {S['combined']['D+json_reminder+field']['success']}/24 | {S['combined']['D+json_reminder+field']['tokens']:,} | {S['combined']['D+json_reminder+field']['tokens_per_success']:,} | {S['combined']['D+json_reminder+field']['calls']} |

- No additive gain: lexical alone 23/24; adding JSON 23/24 but one regression (N_lc00). JSON alone 9/24.
- The JSON reminder is not a tool-catalog intervention and should not be activated on catalog-only requests.
- The strongest combined policy remains lexical pruning alone; normalization is a separate artifact-surface mechanism.
"""

R["12_INTERVENTION_INTERFERENCE_ANALYSIS.md"] = """# Intervention interference analysis

- **JSON reminder + lexical pruning:** 23/24 vs lexical 23/24; one baseline success (N_lc00) became a failure. No benefit and a regression. Do not add reminder to catalog-only requests.
- **JSON reminder + field pruning:** 21/24 vs field 22/24; negative.
- **JSON reminder alone on large catalogs:** 9/24 vs 10/24; no benefit.
- **Normalization + JSON reminder:** not run as a combined live condition; normalization is response-side and reminder is request-side. The Stage C evidence already rejects the reminder.
- **Tool pruning + normalization:** not run on the same tool cohort. They target different surfaces; no additive claim.
- **Cache:** all tool pruning changes the prefix at every turn; no cached-token details were available. A production selector must measure cache loss, not only prompt-token reduction.
"""

R["13_CROSS_MODEL_GENERALIZATION.md"] = """# Cross-model generalization

**NOT TESTED.**

- This round used local Qwen2.5-7B-Instruct-AWQ only.
- No AICredits or other hosted spend was authorized; no prices were re-queried.
- The lexical pruning signal may be Qwen- and 7B-specific. Stronger models may not fail on large catalogs.
- No claim of cross-model generalization is made.
- Next step (separately authorized): Gemini Flash-Lite, one stronger Qwen, and one Mistral/DeepSeek family, with fully paired large-catalog and JSON-artifact cohorts.
"""

R["14_ACTUAL_INFERENCE_ECONOMICS.md"] = """# Actual inference economics

## Stage C exact replication
| Condition | Tasks | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|---:|
| Direct | 84 | 9 | 271,318 | 246 | 30,146 |
| JSON reminder | 72 | 3 | 198,612 | 180 | 66,204 |
| Normalization | 72 | 9 | 244,164 | 207 | 27,129 |
| Lexical prune (lc) | 12 | 3 | 108,057 | 33 | 36,019 |

## Confirmed catalog cohort (24 tasks)
| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | 15/24 | 478,419 | 54 | 31,895 |
| Lexical prune | 24/24 | 252,020 | 72 | 10,501 |
| Field prune | 23/24 | 377,935 | 71 | 16,432 |
| Token-budget | 24/24 | 478,302 | 72 | 19,929 |
| Oracle (diagnostic) | 24/24 | 40,705 | 72 | 1,696 |

- The confirmed catalog policy reduces tokens per verified success by **67.1%** vs Direct and adds only 18 calls overall because of restore/extra turns.
- JSON reminder reduces tokens per success only by failing faster; it is not an efficiency win.
- Normalization is token-neutral and saves no calls in aggregate; its value is narrow recovery.
- Round 2 physical calls across all experiments: **2,125** (including 16 constrained-generation probes); AICredits/Composio: **INR 0**; GPU observed **63.35 min**, cost unavailable.
"""

R["15_CACHE_AND_COMPUTATION_ANALYSIS.md"] = """# Cache and computation analysis

- Cached-token details were not returned in the vLLM usage objects and prefix-cache metrics were not captured before shutdown. **CACHE=UNKNOWN** for this round; the zero `cached_tokens` fields are not evidence of no cache.
- Tool pruning changes the effective prompt at the first turn and on restore; it can destroy reusable prefixes. The token counts are fallback-inclusive, but uncached prefill was not isolated.
- The oracle gap is primarily prompt-catalog size, not decode length or call count: calls/success are approximately 3.0 for lexical and oracle.
- JSON reminder increases prompt length; any cache benefit would have to be demonstrated, not assumed.
- No prefill/decode duration, TTFT or GPU utilization attribution was captured. No computation-savings claim beyond billed/model-visible tokens.
"""

R["16_COMPLETE_REGRESSION_FORENSICS.md"] = """# Complete regression forensics

- **R_lr03 / JSON reminder (all 3 repeats):** baseline read app.log and wrote answer.json; reminder read app.log then stopped after 2 turns. Earliest divergence: model termination after observation, not tool execution or verifier.
- **R_dp01 / JSON reminder:** baseline wrote Python dict and failed; reminder wrote `[\"regions\": ...]` and failed. The reminder did not produce valid JSON and changed the failure shape.
- **N_lc00 / JSON + lexical:** baseline success became failure with combined policy; lexical alone had no loss. Catalog pruning plus an unrelated reminder is unsafe.
- **R_lc01 / lexical:** baseline made no usable call (prompt/context failure); lexical selected lookup and wrote the correct answer in all three repeats.
- **R_dp01 / normalization:** baseline Python literal failed; normalization rewrote to JSON and passed in all three repeats.
- No baseline loss was observed for lexical pruning on the 24 discovery or 24 confirmation tasks.
- Unknown/stochastic behavior remains; one seed/temperature does not prove determinism.
"""

R["17_NEGATIVE_RESULTS_AND_REJECTED_MECHANISMS.md"] = """# Negative results and rejected mechanisms

- **JSON reminder:** rejected for production; Stage C 0 wins, 3 losses. Screening signal did not replicate.
- **Completion contract:** rejected from Round 1; no repeat because the mechanism is economically negative.
- **Typed JSON tool:** rejected from Round 1; added tokens/calls without net success.
- **Field-weighted pruning:** 23-24/24 but 48-55% more tokens than lexical; no reason to prefer it.
- **Token-budget pruning:** no better than lexical; approximate token costs kept too much context.
- **Failure-conditioned MASI:** fresh-task parity; keep only as a narrow historical control.
- **Dependency expansion:** not tested; do not claim.
- **Cross-model:** not tested; do not claim.
- **Cache:** unknown; do not claim.
"""

R["18_INTELLIGENCE_PARETO_FRONTIER.md"] = """# Intelligence Pareto frontier

On the independent 24-task confirmation cohort:

- **Lexical prune + restore:** 24/24, 10,501 tokens/success, 3.0 calls/success. **Dominated only by oracle.**
- **Oracle:** 24/24, 1,696 tokens/success, 3.0 calls/success. Diagnostic only.
- **Direct:** 15/24, 31,895 tokens/success, 3.6 calls/success.
- **Field-weighted:** 23/24, 16,432 tokens/success; worse than lexical on both dimensions.
- **Token-budget:** 24/24, 19,929 tokens/success; same quality, worse tokens.

The candidate is on the useful frontier; the oracle gap is a retrieval/context opportunity. No JSON or completion mechanism is on the frontier.
"""

R["19_FROZEN_COMBINED_POLICY.md"] = f"""# Frozen combined policy

**Research candidate only; no production integration.**

```json
{json.dumps(FP, indent=1)}
```

Activation: an explicitly authorized request with at least 20 tools, where catalog selection is allowed. Apply sticky BM25 shortlist plus the four core tools; if the model requests a pruned tool, restore the complete authorized catalog for the next turn. Validate every call against the client's original tool schema. No JSON reminder, no completion contract, no typed tool, no MASI in this policy.

The policy is frozen for later sealed validation. It is not authorized for production and has not been evaluated on the sealed 42-task holdout.
"""

R["20_EVIDENCE_SUPPORTED_ARCHITECTURE_PROPOSAL.md"] = """# Evidence-supported architecture proposal

Only one component has strong Round 2 evidence: **bounded, authorized tool-catalog selection with restoration**.

Minimal proposed research architecture:
1. Compile a per-request tool capability index from names, descriptions and parameter names.
2. Select a sticky BM25 shortlist within an authorized tool-count/token budget.
3. Always retain the four basic workspace tools and require explicit client authorization.
4. If the model requests a pruned tool, restore the full catalog for the next turn.
5. Validate every call against the original schema; never change the original contract.
6. Record catalogue size, selected tools, restore events, tokens and outcome.

Do not add: JSON reminder, completion continuation, typed JSON tool, dependency graph, cross-model policy, or cache-management claims until independently supported. No production Go implementation in this round.
"""

R["21_SEALED_QUALIFICATION_READINESS.md"] = """# Sealed qualification readiness

**NOT READY to open the sealed holdout.**

Reasons:
- The lexical policy has two new development cohorts and Stage C lc support, but no independent sealed evaluation.
- Catalog diversity is limited: local lookup tasks, not multi-step, ambiguous, parallel or real external workflows.
- Cross-model generalization is untested.
- Dependency-aware selection and token-budget policies are not validated.
- Cache effects of pruning are unknown.
- JSON reminder failed replication; no substitute generation policy is frozen.
- The policy's production ownership and authorization contract need review.

The sealed 42-task holdout remains untouched. A separately authorized Stage D should evaluate only the frozen lexical policy after additional catalog-family development.
"""

R["22_FINAL_RESEARCH_VERDICT.md"] = """# Final research verdict

## Strongest defensible claim
A bounded lexical tool-catalog shortlist with full-catalog restoration can substantially improve verified success and reduce tokens per success on large-catalog lookup workloads for Qwen2.5-7B:
- discovery 24/24 vs 10/24;
- independent confirmation 24/24 vs 15/24;
- 10,501 vs 31,895 tokens per success (-67.1%);
- 3.0 vs 3.6 calls per success;
- zero confirmation losses.

This is a **replicated development result**, not a production or sealed-holdout result.

## Other outcomes
- JSON reminder failed exact Stage C replication; reject.
- Python-literal normalization is a safe, narrow Level 3 recovery (3 wins/0 losses, one task family).
- Guided JSON is a strong structural-generation signal in an adversarial cohort (0/8 ordinary raw valid; 7/8 guided valid/semantic), but not yet replicated.
- Oracle subset is diagnostic and shows a large prompt/decision gap; deployable policies do not reach it.
- Completion, typed JSON, field-weighted and token-budget mechanisms are not justified.
- Cross-model and cache claims are absent.

## Production
No production integration. Freeze only the research lexical policy; preserve the sealed holdout for a separately authorized qualification.

**GPU termination is not confirmed.**
"""

for name, text in R.items():
    (OUT / name).write_text(text.strip() + "\n", encoding="utf-8", newline="\n")
print("wrote", len(R), "reports")
