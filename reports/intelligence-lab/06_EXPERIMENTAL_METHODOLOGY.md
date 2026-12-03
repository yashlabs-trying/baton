# 06 — Experimental methodology (preregistered)

**Status:** preregistered. Fixed before any live run. Changing it after Stage B starts requires a dated amendment in this file.

## Stages

| Stage | What | Partition | Decision rule |
|---|---|---|---|
| A | Offline: exact token arithmetic, counterfactuals on recorded traces, harness self-tests | historical | Advance, measure-only, or eliminate (report 05) |
| B | Screening: 16 conditions, Qwen2.5-7B-AWQ, 3 repeats (2 for required_first; 1 for the LiteLLM and Baton identity arms) | screening (28 tasks, 7 families) | A survivor needs intervention wins > baseline wins, a paired difference > 0, and no family regressing by ≥ 2 tasks |
| C | Replication of ≤ 8 survivors | replication (28 tasks: disjoint templates and items, new seed) | Holm-adjusted exact McNemar p < 0.05 and a CI lower bound > −5 pp |
| D | 3–5 finalists, evaluated once | sealed holdout (42 tasks, secret seed; commitment `2a3d601c…`) | The same as C. No tuning afterwards. |
| E | Combination of finalists | replication | Interaction check: the combination is not worse than the best single finalist |
| X | Cross-model check of finalists | R + H, 1 repeat, 2 hosted models | Direction consistent with the Qwen result |

## Arms

The comparison arms are:
- **A** Direct (vLLM);
- **B** LiteLLM;
- **C** Baton transparent;
- **D** Direct plus a lab-applied intervention;
- **E** Baton plus an intervention, which exists today only for MASI recover.

Every arm uses identical request parameters:
- temperature 0, seed 1337;
- `max_tokens` and turn budget taken from the task;
- `tool_choice: auto`;
- `max_retries = 0`.

All conditions run back-to-back for each task, which keeps them paired and within the same backend-state window. vLLM batch-invariant mode should be enabled if the runtime supports it. Otherwise the repeats estimate run-to-run nondeterminism.

## Endpoints

**Primary endpoint:** verified task success. The verifier depends only on the task and the final workspace, never on the agent's claims.

**Secondary endpoints:**
- tokens per verified success;
- physical attempts per verified success;
- prompt tokens per episode;
- uncached prompt tokens (where `cached_tokens` is reported);
- first-tool correctness;
- end-to-end latency;
- adverse events: success turned into failure, and contract violations.

## Statistics

The unit is the paired (task, repeat).

**Reported for every comparison:**
- the number of paired units;
- intervention wins and baseline wins;
- both-success and both-failure counts;
- the difference;
- a 95% Newcombe paired CI (hybrid score);
- the exact McNemar p-value.

**Multiplicity:** Holm adjustment within each stage's family of comparisons.

**Non-inferiority** for unaffected workloads: margin **−5 pp**. It is declared when the CI lower bound is above −0.05.

**Tokens per success:** cluster bootstrap over tasks (2,000 resamples), so repeats and template variants are not treated as independent.

**Generalization rule:** no claim of broad generalization from many near-identical templates. Families are reported separately, and the holdout uses disjoint phrasing pools.

**Implementation and checks:** `lab/analysis.py`.
- The Newcombe paired interval reached 95.7% empirical coverage over 3,000 simulations at n = 40.
- McNemar and Holm have unit tests.

## Partitions

**Historical:** the 13.6 fresh and historical tasks (already executed; used for forensics only).

**Screening and replication:** the 7 lab families (`ja`, `lr`, `dp`, `tc`, `er`, `cf`, `lc`) with 4 tasks each.

**Sealed holdout:** 6 tasks per family.
- It is stored outside the repository. Only its SHA-256 is committed.
- Every task was validated: the reference solution passes and the initial workspace fails, in the Bubblewrap sandbox.

**Difficulty tiers:** provisional, taken from historical analog Direct success rates. They are recalibrated from Stage B Direct results (easy ≥ 0.67, moderate 0.34–0.66, difficult < 0.34).

## Classification mapping

| Outcome | Label |
|---|---|
| Stage B, wins > losses | PROMISING SCREENING RESULT |
| Stage C passes | REPLICATED DEVELOPMENT RESULT |
| Stage D passes | INDEPENDENT HOLDOUT IMPROVEMENT |
| CI entirely below 0 | REFUTED |
| Otherwise | NO MEASURABLE BENEFIT |
| Cost reduction measured live with non-inferior quality | VERIFIED COMPUTATIONAL SAVINGS |

**PRODUCTION-READY INTELLIGENCE** additionally requires all of the following:
- adverse-case tests;
- safe abstention;
- the gateway overhead budget (report 19);
- Level-appropriate authorization.

## Threats to validity

- **Shared authorship:** the lab author wrote the hypotheses, the task templates and the holdout pools. Independence comes from disjoint pools and secret instance values, not from blinded authorship.
- **Low power:** with 126 paired units per finalist, only large effects (roughly ≥ 10 pp with a strong discordant split) are detectable.
- **Arm D vs production:** arm D applies interventions in the client, not inside Baton. A Level 1/2 mechanism that passes must be re-run as arm E before any production claim.
