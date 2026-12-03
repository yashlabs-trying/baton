#!/usr/bin/env python3
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OUT = ROOT / "reports/intelligence-lab-live-round1"
EV = OUT / "evidence"
E = json.loads((EV / "intervention_economics.json").read_text())
R = json.loads((EV / "discovery_rankings.json").read_text())
J = json.loads((EV / "constrained_generation_summary.json").read_text())
RT = json.loads((EV / "runtime_identity.json").read_text())
F = json.loads((EV / "final_verdict.json").read_text())


def money(x):
    return "INR %s" % x


reports = {}
reports["00_EXECUTIVE_DISCOVERY_VERDICT.md"] = f"""# Live round 1: executive discovery verdict

**No new production-ready intelligence mechanism was established. One screening signal deserves replication: adding an explicit JSON-content reminder to the `write_file` description improved development success from 7/24 to 11/24 (+16.7 pp), with 5 intervention wins and 1 regression. The CI crosses zero (p=0.219), so this is a screening result, not a discovery claim.**

- Historical MASI remains a strong, narrow result. On this fresh 28-task screening partition, corrected Direct, LiteLLM, Baton transparent and Baton MASI-recover were all **8/28**; MASI gave no benefit on tasks without the historical failure signature.
- The first gateway comparison was invalid: the lab adapter sent an empty key and B/C/E returned 401 on all 28 tasks. That run is preserved as an operational failure and excluded. The corrected rerun is the source of the gateway parity result.
- Native vLLM `guided_json` on 8 JSON tasks produced **8/8 valid JSON and 6/8 semantic correctness**, exactly matching ordinary generation: **no measurable benefit** in this saturated screen.
- Safe Python-literal normalization recovered **1** additional verified task (8/24 vs 7/24), with **0** regressions, **4** rewrites, and no extra inference. Three rewrites remained semantically wrong. It is a promising low-risk screening result, not a broad improvement.
- Large-catalog pruning showed the largest token reduction on four tasks: lexical prune with restore **4/4 vs 2/4** and oracle subset **4/4 vs 2/4**. Oracle is diagnostic only; lexical pruning is a screening candidate. Compact schema annotations did not improve tokens/success in this small cohort.
- Completion-aware execution activated **9** times, produced **no** additional success, and consumed **+31,006 tokens / +11 calls**: negative economics in this round.
- Typed JSON tool added calls and tokens (8/24 vs 7/24, 7 wins/6 losses) with no defensible net gain.
- **Sealed holdout untouched.** No Stage C replication, no Stage D evaluation and no production architecture claim.
- GPU services stopped at **09:49:49 UTC** after about **58.8 minutes**; 2 MiB remained. **Pod termination is not confirmed.** No AICredits or paid Composio inference was used.
"""

reports["01_RESOURCE_AND_RUNTIME_MANIFEST.md"] = f"""# Resource and runtime manifest

- GPU: **{RT['gpu']}**, {RT['vram_mib']} MiB, driver {RT['driver']}, CUDA {RT['cuda']}.
- Inference: **vLLM {RT['vllm']}**, Qwen2.5-7B-Instruct-AWQ, AWQ 4-bit, Hermes parser, native prefix caching, served as `{RT['served_model']}`.
- Configured context limit: **{RT['context_limit']}** (not the offline 32K assumption). Chat-template SHA-256: `{RT['chat_template_sha256']}`. Model revision was not pinned.
- GPU observed 08:51:00–09:49:49 UTC (**58.8 min**); stopped services; GPU memory 2 MiB after stop. Termination not confirmed.
- Two live runs: main intervention screen (509 physical calls) and corrected gateway rerun (336 calls). The failed gateway configuration added 84 refused calls (401) with no inference; constrained JSON added 16 calls.
- AICredits expenditure: **INR 0**. Composio expenditure: **INR 0**; no external account operations were attempted.
- The corrected B/C/E arms used `api_key=local`. The first B/C/E run was discarded: 84 HTTP 401 responses, 0 tokens, 0 successful tasks, due to the lab adapter default `EMPTY` key.
"""

reports["02_NATIVE_CONSTRAINED_GENERATION.md"] = f"""# Native constrained generation

## Result

| Condition | Tasks | Valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|---:|
| Ordinary JSON instruction | 8 | 8/8 | 6/8 | {J['ordinary']['tokens']} |
| vLLM `guided_json` | 8 | 8/8 | 6/8 | {J['guided_json']['tokens']} |

The request used the actual vLLM OpenAI endpoint with `extra_body={{"guided_json": <config-object schema>}}`; the server accepted it without error. Both conditions produced byte-equivalent answers, including the same two semantic errors (`name` included the word "Service"). This is a **NO MEASURABLE BENEFIT** screening result.

## Interpretation
- Structural validity was already saturated; the screen does not test whether guided decoding prevents malformed outputs on a model that would otherwise fail.
- All tasks were easy, one-turn JSON extraction; this is not evidence against constrained decoding in code/tool argument paths.
- No grammar-preparation overhead or TTFT difference was measured because this was a small direct request probe, not an agent episode.
- Native constrained generation remains a candidate for a targeted adversarial screen with schemas requiring nested arrays, typed fields and strict additional-properties control.
"""

reports["03_SAFE_REPRESENTATION_NORMALIZATION.md"] = f"""# Safe representation normalization

- `python_literal_json` was authorized as a Level 2 response-only transform for `write_file` targets ending in `.json`. It parses only lossless Python literals, rewrites to JSON, abstains on tuples/sets/bytes/non-string keys/NaN, and never executes input.
- Matched result: **8/24 vs 7/24** baseline; **1 intervention win, 0 baseline wins**, both-success 7, both-failure 16; difference **+4.17 pp**; exact McNemar p=1.0; Newcombe 95% CI **[-7.6%, +16.0%]**.
- Tokens: **96,951 vs 96,919**; calls: **67 vs 67**. It saved no physical attempt in aggregate because the one recovered task was not on a retry path.
- Four literal rewrites occurred; **three still produced semantically wrong values**. The normalization did not manufacture correctness and did not introduce a false acceptance in this sample.
- The historical offline evidence remains the stronger motivation: 59 Python-literal failures and 12/18 candidates that would pass after semantic-preserving serialization. This round confirms only one live recovery.

**Classification: PROMISING SCREENING RESULT; zero extra inference; needs adversarial negative controls and Stage C replication.**
"""

reports["04_TOOL_CATALOG_INTELLIGENCE.md"] = f"""# Tool catalog intelligence

The large-catalog (`lc`) family had four screening tasks and a large tool catalog. Results:

| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct full catalog | 2/4 | 52,344 | 8 | 26,172 |
| Compact schema annotations | 3/4 | 89,859 | 10 | 29,953 |
| Lexical prune k=8 + restore | 4/4 | 59,925 | 12 | 14,981 |
| Oracle sufficient subset (diagnostic) | 4/4 | 6,535 | 12 | 1,634 |

- Lexical pruning gave **+50 pp** and reduced tokens/success by about 43% versus the four-task baseline, but it uses 12 physical calls versus 8 because all four tasks needed a restore or extra action.
- Oracle subset is a **diagnostic upper bound only**; it is not a deployable policy.
- Compact annotation removal did **not** reduce tokens/success in this cohort (29,953 vs 26,172) and increased calls; do not promote it.
- These are four tasks, one repeat. Required-tool recall across unseen tasks is unresolved. Full-catalog fallback behaviour must be tested before any production claim.
- Real Composio execution was not attempted; the schemas were local fixtures and no external account was connected.

**Classification: lexical pruning = PROMISING SCREENING RESULT; compact schemas = NO MEASURABLE BENEFIT in this screen.**
"""

reports["05_COMPLETION_AWARE_EXECUTION.md"] = """# Completion-aware execution

- Completion contract activated **9** times, as recorded in the trajectories.
- Verified success was **8/28 with and without** the contract.
- It added **31,006 tokens** and **11 physical calls** with no additional success.
- The intervention therefore had negative economics in this round: additional inference did not rescue a task.
- The contract did not trigger on tasks that exhausted turns before a final answer; the detector only sees final answers. Several failures were max-turn/tool-loop failures, not premature prose stops.
- No hidden verifier feedback was given to the model; the continuation only stated that a declared required artifact was missing.

**Classification: NO MEASURABLE BENEFIT / negative economics in this screen. It must not be promoted; retest on tasks with triggered premature stops and compare against a budget-matched generic continuation.**
"""

reports["06_MASI_CONTROL_RESULTS.md"] = """# MASI control results

- Corrected gateway rerun: Direct **8/28**, LiteLLM **8/28**, Baton transparent **8/28**, Baton MASI-recover **8/28**. All paired differences are **0**, with 8 both-success and 20 both-failure.
- This fresh partition does not contain the historical literal-escaping signature that produced the 15/16 versus 1/16 result. MASI recover therefore has nothing to recover here.
- No historical MASI rerun was performed in this round; the Phase 13.6 15/16 result and the 13.7 forensic analysis remain historical evidence, not a new live claim.
- MASI recover is not a general intelligence improvement. Its value is conditional on the exact failure signature and model/runtime profile.

**Classification: no fresh-partition benefit; historical mechanism remains task-specific.**
"""

reports["07_ACTUAL_INFERENCE_ECONOMICS.md"] = """# Actual inference economics

All attempted episodes, including failures, are included. `D+` conditions use Direct + the lab intervention.

| Condition | Tasks | Success | Tokens | Calls | Tokens/success | Calls/success |
|---|---:|---:|---:|---:|---:|---:|
| Direct | 28 | 8 | 110,571 | 84 | 13,821 | 10.50 |
| JSON reminder | 24 | 11 | 99,842 | 70 | 9,077 | 6.36 |
| Python-literal normalization | 24 | 8 | 96,951 | 67 | 12,119 | 8.38 |
| Typed JSON tool | 24 | 8 | 123,134 | 75 | 15,392 | 9.38 |
| Completion contract | 28 | 8 | 141,577 | 95 | 17,697 | 11.88 |
| Compact schemas (lc) | 4 | 3 | 89,859 | 10 | 29,953 | 3.33 |
| Lexical prune + restore (lc) | 4 | 4 | 59,925 | 12 | 14,981 | 3.00 |
| Oracle subset (lc) | 4 | 4 | 6,535 | 12 | 1,634 | 3.00 |

- JSON reminder is the only general-purpose condition with both a higher success count and lower tokens/calls per success. Its 95% CI still includes zero and its task sample is 24; this is screening evidence only.
- Python-literal normalization is nearly token-neutral and saved no calls in aggregate; its value is one rescued episode plus no regression.
- Completion and typed-tool conditions consumed more resources without a defensible success gain.
- The large-catalog results are four-task upper bounds; do not compare their per-success means as if they generalized.
- Hosted and Composio expenditure was zero. GPU rental time is 58.8 minutes; per-task GPU time is not attributable.
"""

reports["08_PRELIMINARY_REPLICATION.md"] = """# Preliminary replication

- No Stage C replication was run. This round is a **Stage B screening** with one repeat per condition.
- The corrected A/B/C/E rerun confirms gateway parity: 8/28 each and identical token counts. The first B/C/E run was not valid because of a missing adapter key; it is recorded separately.
- The strongest direct intervention signal (JSON reminder) has **5 wins, 1 regression**, p=0.219; this is not replicated and does not survive multiplicity correction.
- Lexical pruning (4/4 vs 2/4) and normalization (1 win, 0 regressions) require different development tasks and repeated runs.
- The sealed holdout was not opened; its commitment remains `sealed_holdout_commitment.json`.
- No result in this round should be described as independently replicated or production-ready.
"""

reports["09_NEGATIVE_RESULTS_AND_FAILURES.md"] = """# Negative results and failures

- **Operational configuration failure:** the first gateway run used the lab adapter's default `EMPTY` key, so LiteLLM/Baton returned 401 on 84 calls. Those rows have zero tokens and are excluded from model comparisons. The corrected rerun is authoritative.
- **Native guided JSON:** no benefit on 8 easy JSON tasks; ordinary and guided both 8/8 valid and 6/8 semantic.
- **Completion contract:** 9 triggers, 0 extra successes, +31,006 tokens, +11 calls.
- **Typed JSON tool:** 8/24 vs 7/24, 7 wins/6 losses, +26,215 tokens, +8 calls; no defensible net gain.
- **Compact schemas:** 3/4 vs 2/4 but tokens/success worsened (29,953 vs 26,172).
- **MASI recover:** fresh-partition parity 8/28; no generic gain.
- Direct failures were mostly missing final artifacts (10), invalid JSON (4), wrong code/values (5) and two transport/interface errors. These are model/agent limitations, not automatically gateway-controllable.
- No claim is made that the JSON reminder, pruning, normalization or any other screened mechanism generalizes beyond this development set.
"""

reports["10_INTELLIGENCE_DISCOVERY_RANKING.md"] = """# Intelligence discovery ranking

| Rank | Mechanism | Result | Classification |
|---:|---|---|---|
| 1 | JSON reminder in `write_file` description | 11/24 vs 7/24; 5 wins/1 loss; 9,077 vs 13,846 tokens/success | PROMISING SCREENING |
| 2 | Lexical prune k=8 + restore | 4/4 vs 2/4 on lc; 14,981 vs 26,172 tokens/success | PROMISING SCREENING (4 tasks) |
| 3 | Oracle subset | 4/4 vs 2/4; 1,634 tokens/success | DIAGNOSTIC UPPER BOUND |
| 4 | Python-literal normalization | 8/24 vs 7/24; 1 win/0 loss; zero extra calls | PROMISING SCREENING (weak) |
| 5 | Native guided JSON | 6/8 semantic both; structural saturation | NO MEASURABLE BENEFIT |
| 6 | Typed JSON tool | 8/24 vs 7/24; 7 wins/6 losses; +26k tokens | NO MEASURABLE BENEFIT |
| 7 | Completion contract | 8/28 both; +31k tokens; 9 triggers no rescue | NEGATIVE ECONOMICS |
| 8 | Compact schemas | 3/4 vs 2/4; tokens/success worse | NO MEASURABLE BENEFIT |
| 9 | Failure-conditioned MASI | 8/28 parity | NO FRESH BENEFIT |
| 10 | Baton/LiteLLM transparent | 8/28 parity after auth correction | NO INTELLIGENCE DIFFERENCE |

**No mechanism is production-ready.** JSON reminder and pruning are the only candidates worth a larger independent replication. The historical MASI effect remains separate and narrow.
"""

reports["11_NEXT_STAGE_RESOURCE_REQUIREMENTS.md"] = """# Next-stage resource requirements

## Required next round
- **Stage C replication** on the 28-task replication partition, three repeats, paired against Direct.
- Finalists: JSON reminder, lexical prune with restore, Python-literal normalization, and a compact-schema control. Add a direct-transformed MASI control only on historical-like tasks.
- Add a **triggered completion-contract** cohort, because the current 28-task screen produced only 9 triggers and no rescue.
- Run a **constrained-generation adversarial cohort** with nested objects/arrays, required fields and a model prompted to produce prose or Python literals; the current easy screen saturated.
- Keep the sealed 42-task holdout closed until mechanisms are frozen.

## Estimate
- Stage C: about 8 GPU hours, 28 tasks × 3 repeats × 5 conditions (≈420 episodes), plus transport and sandbox overhead.
- A small adversarial constrained-generation block: about 1 GPU hour.
- Stage D: 4 finalists × 42 sealed tasks × 1-2 repeats, about 4-6 GPU hours.
- AICredits: **INR 0** for this local Qwen round. No hosted model is required to decide the next step.
- Composio: **0** required for the current mechanisms; real application workflows remain a separate authorization.

Do not start Stage C until the exact intervention versions and the new task partition are frozen. Do not open the sealed holdout.

## Explicit non-goals
- No new production Go architecture.
- No large gateway benchmark.
- No hosted spend.
- No claim of production-ready intelligence from this screening round.
"""

reports["README.md"] = """# Intelligence Lab live discovery round 1

Status: **Stage B screening completed; no production-ready intelligence claim.**

Start with `00_EXECUTIVE_DISCOVERY_VERDICT.md`. The strongest screening signal is an explicit JSON-content reminder in the `write_file` tool description (+16.7 pp, 5 wins/1 loss, p=0.219), followed by large-catalog lexical pruning (4/4 vs 2/4 on 4 tasks). Native guided JSON, typed JSON tool, completion feedback and failure-conditioned MASI produced no defensible fresh-task benefit.

The first gateway rerun was invalid due to a missing adapter key and is preserved as an operational failure. The corrected rerun shows Direct/LiteLLM/Baton parity at 8/28. The sealed holdout was not opened. See `11_NEXT_STAGE_RESOURCE_REQUIREMENTS.md` for the Stage C request.
"""

for name, text in reports.items():
    (OUT / name).write_text(text.strip() + "\n", encoding="utf-8", newline="\n")
print("wrote", len(reports), "reports")
