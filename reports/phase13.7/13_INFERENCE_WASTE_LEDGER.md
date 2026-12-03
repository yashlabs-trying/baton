# 13 Inference waste ledger

Data: `evidence/inference_waste_ledger.jsonl` (172 trajectories) and `evidence/inference_waste_summary.json`. Every trajectory's tokens fall in exactly one category: useful, transport-lost, or failed (by family). Tool: `tools/phase13_7/waste/ledger.py`.

## The 84% figure, reconstructed

The 84% comes from Phase 12 arm A (Baton, MASI off) on the historical 16 tasks: 11,167 of 13,275 tokens were spent in failed trajectories (**84.1%**). Arm D (Direct) is identical. With MASI (arm F) or the same transform sent directly (arm E), the share is **6.2%**: 769 of 12,320 tokens, 821 tokens per success instead of 6,638.

## Phase 13.6 fresh block

| Arm | Success | Tokens | Failed-trajectory share | Tokens per success | Calls per success |
|---|---:|---:|---:|---:|---:|
| Direct | 10 | 89,670 | 52.9% | 8,967 | 10.4 |
| LiteLLM | 10 | 89,671 | 52.9% | 8,967 | 10.4 |
| Baton-off | 8 | 75,065 | 60.3% | 9,383 | 11.75 |
| Baton-MASI | 7 | 82,328 | 71.8% | 11,761 | 13.71 |

**Largest waste categories (Direct):**
- Stopped before the artifact: 19,996 tokens.
- Non-JSON output: 15,548.
- Wrong value: 7,937.
- Harness: 3,906.

Transport-lost tokens in Baton-off are 2,256, but the real cost of transport was 2 lost successes. Their counterfactual tokens appear in Direct's useful column.

**Repeated identical tool calls** (same arguments, same result) number 3–7 per arm. **Harness import failures** number 8–11 per arm.

## What Phase 13.7 removes

- **Transport:** the 2 lost Baton-off successes (counterfactual, CONFIRMED by identity).
- **MASI perturbation:** the 3 net lost tasks, expected under recover mode (offline estimate).
- **Unsafe duplicate inference** under `max_retries`: 600 duplicates in fixture D removed.

None of these is a live measurement.
