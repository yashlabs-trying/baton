# 09 Top 30 opportunities

`evidence/optimization_register.json` holds all 30 with their evidence. They are ranked by failure frequency, verified waste, evidence, gateway controllability, cost, risk and generality.

## Implemented this phase (ranks 1–10)

| Rank | Opportunity | Commit |
|---:|---|---|
| 1 | Stale-connection replay with dispatch classification | `fdf8784` |
| 2 | Stop unsafe retries of dispatched-unknown requests | `fdf8784` |
| 3 | Per-backend idle timeout | `fdf8784` |
| 4 | Failure-conditioned MASI recovery (experimental) | `4334c4d` |
| 5 | Size-aware memory admission | `2fdc95e` |
| 6 | patternProperties enforcement | `1d845b2` |
| 7 | Runtime-qualified regeneration suppression | `24ce8c2` |
| 8 | Content-free transport trace | `fdf8784` |
| 9 | Harness import fix (live runner) | `7fe994b` |
| 10 | Sealed, validated holdout with preregistered analysis | `7fe994b` |

## Prepared, needs authorization

- 11: live A–F holdout.
- 15: two-replica routing.
- 19: warm-latency protocol.
- 20: multi-tenant admission run.

## Hypotheses, not implemented

| Rank | Opportunity | Why not now |
|---:|---|---|
| 12 | Client-authorized tool subsets | ~18% of prompt tokens; needs a client contract |
| 13 | Final-artifact contract | Largest failure family; not gateway-decidable |
| 14 | KV-event residency | New dependency |
| 16 | Observation masking | Low value on this workload |
| 17 | Constrained decoding | No observed failure it would fix |
| 22 | Session-scoped recovery abstention | Untested |

## Open or blocked

- 18: escape-literal family; MASI gives no lever.
- 24: direct-path proximity.
- 26: Composio, blocked without an account.
- 27: hosted coverage, blocked without authorized spend.
- 28: 500 / 1,000 concurrency soak.
- 30: pin the model weights revision.
