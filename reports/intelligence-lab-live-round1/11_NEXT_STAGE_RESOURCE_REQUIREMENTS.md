# Next-stage resource requirements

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
