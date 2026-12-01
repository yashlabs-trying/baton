# 16: Computational efficiency analysis

**Nothing in this report is a measured saving.** Phase 10 adds no inference,
so any saving would have to come from fewer failed trajectories, and that
needs live runs.

What exists today (Phase 9 pilot, 16 selected tasks, verbatim from `gpu_causal/README.md`):

| Arm | Success | Prompt tok | Completion tok | Tokens / success |
|---|---:|---:|---:|---:|
| Direct | 1 | 11,883 | 1,392 | 13,275 |
| LiteLLM | 15 | 10,940 | 1,380 | 821 |

On these 16 selected tasks, tokens per verified success differ by about 16×.
**This is not an estimate for a general workload.** The tasks were chosen
because they had failed before.

The primary metrics for Phase 10 live runs (frozen in
`evidence/frozen_hypotheses.json`) are total tokens, model calls, tool calls
and wall time per verified success, with failed trajectories counted in the
numerator. GPU time per success only if GPU-seconds are instrumented. Cost
per success only with real billing.

**Zero extra inference:** MASI makes no model calls. Config forbids
regeneration and repair while it's on.

**Gateway cost:** see report 17. The transform is about 28 µs on a 1 KB
request, against Phase 9's mean upstream latency of about 0.5 s per call.

**An efficiency finding outside MASI:** native regeneration resends identical
bytes (report 12), so with regeneration on, each regenerated attempt at
temperature 0 is pure waste.
