# 10 — Execution intelligence experiments (E1–E10)

**Status:** offline opportunity sizing and economics complete. Rescue rates are **PENDING LIVE**.

## OX08: completion contracts (E1) and recovery economics (E10)

Across the 4 fresh 13.6 arms (Direct, LiteLLM, Baton-off, MASI):
- There were 69 failures without a transport error.
- In **20** of them, the model gave a final answer while the required artifact was missing.
- In **16** of those 20, turns were left in the budget, so a continuation was possible. That is 4 per arm: t03, d02, d03 and d04 dominate.

| Arm | Successes / 27 | Tokens per verified success | Eligible triggers | Est. continuation tokens | Break-even rescue fraction |
|---|---:|---:|---:|---:|---:|
| Direct | 10 | 8,967 | 4 | 4,722 | 13.2% |
| LiteLLM | 10 | 8,967 | 4 | 4,722 | 13.2% |
| Baton-off | 8 | 9,383 | 4 | 4,722 | 12.6% |
| MASI | 7 | 11,761 | 4 | 6,329 | 13.5% |

**Reading the table:**
- A single corrective continuation lowers tokens per verified success if it rescues at least about 13% of triggered episodes, i.e. 1 of 4 per arm here.
- The maximum gain is +4 tasks per arm (+15 pp), which is an upper bound.
- Per Huang et al., a continuation can only help when the signal is external. Here the signal is that the declared artifact does not exist, which is external and deterministic.

## Tool feedback (E8, C4) and silent output (O13/O14)

- 15 failures ended on a tool-error observation: 6 "file not found" and 9 tracebacks.
- The lab's `actionable_errors` executor flag appends the workspace file list to "file not found". On an empty `run_python` output it returns "use print()".
- This changes the client's tool executor, so it is Level 3.

## OX09: compute-offload nudge (E9a) eliminated

- Of 7 wrong-value failures, 4 came after `run_python` was used.
- The 3 without code were r03, a retrieval task where code cannot help.
- The nudge has no target in this corpus.

## Live experiments planned

| Condition | Hypotheses | Families | Extra inference |
|---|---|---|---|
| `completion_contract` | E1a, O05, O10 | ja, lr, dp, tc, er, lc, cf | ≤ 1 call per episode, only when triggered |
| `actionable_errors` | C4a, O08, O14 | er, dp, ja, cf | none |

The `er` family exists specifically to test O08: the instruction names a file that does not exist under that name.

**Not planned:**
- E2a (verifier feedback): its fairness rules with respect to the hidden verifier are unresolved (report 05).
- E5b (Reflexion-lite): ADVANCE_LOW, expensive.
