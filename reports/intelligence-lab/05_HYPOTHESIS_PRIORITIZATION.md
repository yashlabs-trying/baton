# 05 — Hypothesis prioritization

**Status:** complete (offline).

**Scoring rule** (preregistered in `hypotheses.py`): priority = value × evidence × feasibility / cost, each scored 1–5.
- Value: size of the failure or expenditure class the hypothesis targets.
- Evidence: 1 speculative, 2 literature only, 3 historical traces, 4 offline counterfactual, 5 exact offline measurement.
- Feasibility: 5 transparent, 4 authorized transform, 3 client-declared contract, 2 agent change, 1 runtime change.
- Cost: the live inference needed to screen the hypothesis.

**Offline verdicts:**
- ADVANCE: 18, the Stage B screening set.
- ADVANCE_LOW: 29, screened only if budget remains.
- MEASURE_ONLY: 29. The cost effect is already exact offline; quality needs a non-inferiority check.
- Eliminated: 5.

## Stage B screening set (ranked)

| Rank | ID | Lvl | Priority | Hypothesis |
|---:|---|---|---:|---|
| 1 | G4b | 2 | 80.0 | Composio schema compaction (drop title/examples) |
| 2 | M14a | 2 | 80.0 | Python-literal JSON normalization for *.json writes |
| 3 | T7a | 2 | 80.0 | Context-feasibility guard |
| 4 | G7a | 1 | 50.0 | MASI recover mode (generation relaxed, validation strict) |
| 5 | T4a | 2 | 40.0 | Lexical relevance pruning (BM25 over name/description/params) |
| 6 | T2 | 2 | 25.0 | Oracle catalog subset (upper bound) |
| 7 | M14b | 2 | 24.0 | Explicit JSON output reminder in write_file description |
| 8 | E1a | 3 | 24.0 | Completion contract: one corrective continuation when the declared artifact is missing |
| 9 | G6b | 3 | 20.0 | Typed artifact field closes the constraint gap |
| 10 | G9a | 3 | 18.0 | Client-declared output contract |
| 11 | O11 | 3 | 18.0 | Single-quote substitution is an escaping-avoidance strategy |
| 12 | T4b | 2 | 16.0 | Pruning with safe restore |
| 13 | O01 | 3 | 15.0 | Nested-serialization burden is the common root of escape and literal failures |
| 14 | T6a | 3 | 10.67 | Deferred discovery (search_tools) in client |
| 15 | O02 | 3 | 10.0 | Raw-content channel |
| 16 | C4a | 3 | 9.0 | Actionable error representation |
| 17 | O08 | 3 | 9.0 | Tool-error stops are informationless dead ends |
| 18 | E2a | 3 | 8.0 | Deterministic verifier feedback |

## Eliminated offline

| ID | Reason |
|---|---|
| G7b | NO MEASURABLE BENEFIT historically: 7/27 vs Direct 10/27, p = 0.375 |
| E5a | Literature: intrinsic self-correction does not help reasoning |
| E9a | No target: wrong values mostly came *after* `run_python` (OX09) |
| C9a | Needs a mandatory extra LLM and rewrites user content lossily |
| P10a | Multi-replica only; out of single-GPU scope |

## Grouping into live conditions

Several ADVANCE hypotheses are tested by the same condition:
- O01 and O11 by `typed_json_tool` and `python_literal_json` on the JSON families;
- T2, T4a, T4b and G4b by `oracle_subset`, `lexical_prune` (with and without restore) and `compact_schemas` on the `lc` family;
- C4a and O08 by `actionable_errors`;
- G7a by the Baton MASI recover arm.

The Stage B plan has 16 conditions (`plans/stage_b_qwen_local.json`).

**Not yet implemented in the lab** (each needs a design decision before it can be screened):
- O02, raw-content channel: needs a protocol design and agent-side parsing;
- T6a, deferred discovery: needs a `search_tools` executor;
- T7a, context-feasibility guard: needs tasks with more than 84 Composio tools;
- E2a, verifier feedback: uses the hidden verifier, so its fairness rules must be settled first;
- G9a, client-declared output contract: overlaps E1a; validation hook still to be written.

All five are listed in report 13 as optional additions. None of them blocks the core campaign.
