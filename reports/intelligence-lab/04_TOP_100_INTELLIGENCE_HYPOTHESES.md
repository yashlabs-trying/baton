# 04 — Intelligence hypotheses (81)

**Status:** Stage A complete. `evidence/hypothesis_registry.json` holds every field: mechanism, target, scores, offline evidence, extra inference, contract and risk.

- 81 hypotheses in total, **38 original to this lab**.
- By family: G 23, T 16, C 12, E 18, P 12.
- By level: 17 at Level 1, 44 at Level 2, 20 at Level 3.
- Every hypothesis is **UNTESTED_LIVE** unless the table says otherwise. Offline verdicts decide which ones are screened; they show no benefit.

| ID | Fam | Lvl | Hypothesis | Origin | Offline verdict | Priority |
|---|---|---|---|---|---|---:|
| G1a | G | 2 | Required properties first in tool schemas | Sclar 2024 | ADVANCE_LOW | 4.0 |
| G1b | G | 2 | Scalar properties before nested | Sclar 2024 | ADVANCE_LOW | 2.0 |
| G2a | G | 2 | Stable deterministic tool order | PagedAttention/SGLang prefix reuse | MEASURE_ONLY | 60.0 |
| G2b | G | 2 | Relevance-ordered tools | Lost in the Middle | ADVANCE_LOW | 5.33 |
| G3a | G | 1 | Strip root additionalProperties:false in model view (validate on return) | Phase 9 LiteLLM parity; MASI schema half | MEASURE_ONLY | 50.0 |
| G3b | G | 2 | Enum/nullable normalization | JSONSchemaBench | ADVANCE_LOW | 4.0 |
| G4a | G | 2 | Concise tool descriptions | Less-is-More; Anthropic tool docs | MEASURE_ONLY | 16.0 |
| G4b | G | 2 | Composio schema compaction (drop title/examples) | **original** | ADVANCE | 80.0 |
| G5a | G | 1 | Arguments rendered as objects, not strings | Qwen2.5 template source | MEASURE_ONLY | 50.0 |
| G6a | G | 2 | Grammar-constrained tool arguments (auto tool choice) | XGrammar; DOMINO; Tam 2024 | ADVANCE_LOW | 2.67 |
| G6b | G | 3 | Typed artifact field closes the constraint gap | **original** | ADVANCE | 20.0 |
| G7a | G | 1 | MASI recover mode (generation relaxed, validation strict) | Phase 13.7 | ADVANCE | 50.0 |
| G7b | G | 1 | MASI always-on | Phase 12/13 | ELIMINATED_EVIDENCE | 30.0 |
| G8a | G | 2 | Reasoning-budget configuration | Snell 2024 | ADVANCE_LOW | 3.0 |
| G9a | G | 3 | Client-declared output contract | MAST | ADVANCE | 18.0 |
| G10a | G | 3 | Interaction: MASI recover x typed artifact | spec G10 | ADVANCE_LOW | 3.0 |
| M14a | G | 2 | Python-literal JSON normalization for *.json writes | **original** | ADVANCE | 80.0 |
| M14b | G | 2 | Explicit JSON output reminder in write_file description | **original** | ADVANCE | 24.0 |
| T1 | T | 1 | Full catalog baseline | spec | MEASURE_ONLY | 0.0 |
| T2 | T | 2 | Oracle catalog subset (upper bound) | Less-is-More | ADVANCE | 25.0 |
| T3 | T | 2 | Client-authorized subset (allowlist header) | spec T3 | MEASURE_ONLY | 48.0 |
| T4a | T | 2 | Lexical relevance pruning (BM25 over name/description/params) | Less-is-More; Gorilla | ADVANCE | 40.0 |
| T4b | T | 2 | Pruning with safe restore | **original** | ADVANCE | 16.0 |
| T5 | T | 2 | Dependency expansion | spec T5 | ADVANCE_LOW | 4.0 |
| T6a | T | 3 | Deferred discovery (search_tools) in client | Anthropic tool search | ADVANCE | 10.67 |
| T6b | T | 2 | Gateway-emulated deferred discovery | **original** | ADVANCE_LOW | 12.0 |
| T7a | T | 2 | Context-feasibility guard | **original** | ADVANCE | 80.0 |
| T8a | T | 2 | Sticky subset across turns | **original** | MEASURE_ONLY | 48.0 |
| T9a | T | 3 | Parallel tool-call enablement | LLMCompiler | ADVANCE_LOW | 2.67 |
| T10a | T | 2 | Argument grounding check | BFCL | ADVANCE_LOW | 6.0 |
| C1a | C | 2 | Observation masking keep-last-2 | Complexity Trap 2025 | ADVANCE_LOW | 20.0 |
| C1b | C | 2 | Cache-aligned masking (mask in batches at block boundaries) | **original** | MEASURE_ONLY | 48.0 |
| C2a | C | 2 | Repeated observation dedup | **original** | MEASURE_ONLY | 32.0 |
| C3a | C | 3 | Structured tool-result filtering | spec C3 | ADVANCE_LOW | 2.0 |
| C4a | C | 3 | Actionable error representation | SWE-agent ACI | ADVANCE | 9.0 |
| C5a | C | 2 | Instruction re-anchoring | Lost in the Middle | ADVANCE_LOW | 8.0 |
| C6a | C | 2 | Long-horizon growth cap | MemGPT | ADVANCE_LOW | 2.67 |
| C7a | C | 2 | Lossless JSON compaction of tool outputs | **original** | MEASURE_ONLY | 32.0 |
| C8a | C | 3 | Client-declared context contract | spec C8 | ADVANCE_LOW | 6.0 |
| C9a | C | 2 | LLMLingua-style compression | LLMLingua 2023 | ELIMINATED_SCOPE | 1.0 |
| C10a | C | 2 | Context interaction (masking x pruning x cache) | spec C10 | MEASURE_ONLY | 18.0 |
| E1a | E | 3 | Completion contract: one corrective continuation when the declared artifact is missing | **original** | ADVANCE | 24.0 |
| E1b | E | 2 | Premature-termination detector without contract | **original** | ADVANCE_LOW | 12.0 |
| E2a | E | 3 | Deterministic verifier feedback | Self-Debug 2023 | ADVANCE | 8.0 |
| E3a | E | 2 | Repeated invalid action detection | MAST | ADVANCE_LOW | 8.0 |
| E4a | E | 2 | Turn-budget progress signal | **original** | ADVANCE_LOW | 12.0 |
| E5a | E | 2 | Intrinsic self-check prompt | Huang et al. 2023 | ELIMINATED_EVIDENCE | 8.0 |
| E5b | E | 3 | Reflexion-lite bounded retry on verified failure | Reflexion | ADVANCE_LOW | 4.5 |
| E6a | E | 1 | Corrective inference suppression | Phase 13.7 waste ledger | MEASURE_ONLY | 30.0 |
| E7a | E | 2 | Termination policy: stop hopeless episodes | **original** | ADVANCE_LOW | 18.0 |
| E8a | E | 3 | Tool-executor feedback: missing module hint | **original** | ADVANCE_LOW | 12.0 |
| E8b | E | 3 | Tool-confusion guard | **original** | ADVANCE_LOW | 6.0 |
| E9a | E | 2 | Compute-offload nudge | Toolformer | ELIMINATED_EVIDENCE | 4.0 |
| E10a | E | 2 | Recovery economics gate | **original** | MEASURE_ONLY | 18.0 |
| P1a | P | 1 | Physical attempt elimination (stale replay off) | Phase 13.7 + lab fix 9846f62 | MEASURE_ONLY | 100.0 |
| P2a | P | 1 | Cache-preserving representation | **original** | MEASURE_ONLY | 75.0 |
| P3a | P | 1 | Native cache controls passthrough | provider docs | ADVANCE_LOW | 20.0 |
| P4a | P | 1 | Cached vs uncached accounting | spec P4 | MEASURE_ONLY | 40.0 |
| P5a | P | 2 | Adaptive max_tokens | **original** | ADVANCE_LOW | 8.0 |
| P6a | P | 2 | Reasoning expenditure caps | Snell 2024 | ADVANCE_LOW | 4.0 |
| P7a | P | 1 | Repeated computation detection | **original** | MEASURE_ONLY | 15.0 |
| P8a | P | 1 | Backend-aware cancellation | Phase 13.7 | MEASURE_ONLY | 40.0 |
| P9a | P | 1 | Workload-aware admission | Phase 13.7 admission | ADVANCE_LOW | 15.0 |
| P10a | P | 1 | KV-event-aware routing | Mooncake; vLLM KV events | ELIMINATED_SCOPE | 1.0 |
| O01 | G | 3 | Nested-serialization burden is the common root of escape and literal failures | **original** | ADVANCE | 15.0 |
| O02 | G | 3 | Raw-content channel | **original** | ADVANCE | 10.0 |
| O03 | T | 2 | Catalog token cost is dominated by non-semantic schema annotations | **original** | MEASURE_ONLY | 80.0 |
| O04 | P | 2 | Observation masking and prefix caching conflict | **original** | MEASURE_ONLY | 80.0 |
| O05 | E | 3 | Missing-artifact stops cluster in tool-calling and data tasks | **original** | MEASURE_ONLY | 27.0 |
| O06 | T | 2 | Context feasibility frontier | **original** | MEASURE_ONLY | 80.0 |
| O07 | G | 1 | Gateway parity is the norm for model-intrinsic failures | **original** | MEASURE_ONLY | 60.0 |
| O08 | E | 3 | Tool-error stops are informationless dead ends | **original** | ADVANCE | 9.0 |
| O09 | P | 1 | Exact token accounting enables cost-only claims without live inference | **original** | MEASURE_ONLY | 75.0 |
| O10 | E | 2 | Recovery is economic only above a break-even rescue rate | **original** | MEASURE_ONLY | 48.0 |
| O11 | G | 3 | Single-quote substitution is an escaping-avoidance strategy | **original** | ADVANCE | 18.0 |
| O12 | T | 2 | Pruning must be prefix-stable to save compute | **original** | MEASURE_ONLY | 48.0 |
| O13 | E | 3 | Expression-not-printed failure | **original** | ADVANCE_LOW | 12.0 |
| O14 | E | 3 | Silent-output hint | **original** | ADVANCE_LOW | 12.0 |
| O15 | G | 2 | Representation-only interventions are free on tokens when they reorder | **original** | MEASURE_ONLY | 40.0 |
| O16 | C | 1 | Truncated-observation logging hides the cost of long outputs | **original** | MEASURE_ONLY | 50.0 |
| O17 | T | 2 | Schema-example tokens are paid on every turn | **original** | MEASURE_ONLY | 60.0 |

Classifications other than UNTESTED_LIVE come only from earlier live phases or from exact measurement showing the intervention has no target:
- G7b (MASI always-on): NO MEASURABLE BENEFIT. Phase 13.6 measured 7/27 vs 10/27.
- G5a: NO MEASURABLE BENEFIT. vLLM already renders arguments as objects, so there is nothing to change.
