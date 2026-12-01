# Qualification 2 test plan

Frozen manifest: `qualification2_manifest.json`, 160 fresh tasks, SHA-256
`d197f5e9…`. Q1 tasks are development-visible and are not reused.

## Arm design

| Arm | Purpose |
|---|---|
| A direct native | model floor |
| B LiteLLM minimal | competitor |
| C Baton native | native parity |
| D direct raw | **causal baseline** using Baton's exact rendered prompt |
| E LiteLLM raw | only if the endpoint supports an equivalent raw path |
| F Baton raw no-repair | raw path without deterministic repair |
| G Baton raw deterministic | repair effect |
| H Baton native envelope recovery | opt-in content-envelope effect |

Separate policies are compared within feature level: B/C/native vs D/F/G/raw;
H is an optional feature arm. No optimized Baton is compared with degraded LiteLLM.

## Hypotheses and frozen margins

| ID | Hypothesis | Frozen decision rule |
|---|---|---|
| H1 | Baton native preserves verified success | non-inferiority margin 5 pp (one-sided 95%) |
| H2 | Raw generation improves success vs native | paired improvement; report exact McNemar; target ≥10 pp |
| H3 | Baton raw adds benefit over direct raw | non-inferiority margin 3 pp, gate on correctness |
| H4 | Recovery improves naturally occurring recoverable failures | net benefit > 0 with 0 negative-control damage |
| H5 | Baton reduces tokens/calls per success | target −10%; report parity otherwise |
| H6 | Gateway CPU/RSS/reliability advantage retained | ≥3x CPU and memory where measured; no reliability regression |
| H7 | Context mechanisms improve long-horizon work | no task-success loss; report tokens/TTFT |

Margins are frozen before execution. No threshold changes after observing
results. If a target is missed, it is reported.

## Runtime budget (300 min)

| Block | Minutes |
|---|---:|
| CPU correctness/protocol/security/recovery controls | 90 |
| GPU bootstrap/smoke/calibration | 20 |
| Primary native + direct raw + Baton arms | 100 |
| Recovery/context/streaming targeted | 50 |
| Retrieval/contingency | 40 |

Choose 160/120/80 task tiers from calibration time only, never success. Complete
a smaller fully paired run over a larger incomplete run.

## Execution order

CPU gates → GPU smoke → direct raw vs Baton raw calibration → counterbalanced
primary arms → recovery-specific fault suite (separate) → context/streaming →
retrieve → stop. Do not activate GPU in Phase 6.6.

## Statistics

Paired McNemar exact for success; paired bootstrap 95% CI for time/tokens;
report wins/losses/ties, medians and tails, not a single aggregate score.
Empty/unknown usage is labeled; no estimate is passed off as measured.

## Task partitions

- Development: Q1 90 tasks (visible).
- Qualification 2: 160 fresh tasks above.
- Fault injection: separate suite, not mixed into ordinary agent comparisons.
- Championship: separate sealed partition, not created here.
