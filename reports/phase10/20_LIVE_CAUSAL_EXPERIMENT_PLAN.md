# 20: Live causal experiment plan

Bundle: `tools/gpu_p10/` (`RUNBOOK.md`, `schema_edit_proxy.py`,
`make_partitions.py`, `baton_p10_masi_off.yaml`, `baton_p10_masi_on.yaml`).
**Not executed. Needs separate GPU authorization.**

Seven arms on one vLLM 0.10.2 server: A direct, B LiteLLM, C Baton Phase 8,
D Phase 10 with MASI off, E Phase 10 with MASI on, F direct with the
identical transform (Condition B), G LiteLLM with the constraint restored
(Condition D, diagnostic). Arms F and G are produced by a capture proxy that
makes exactly one edit and records it. Tested locally against the real
Phase 9 requests: F's output is semantically equal to LiteLLM's upstream
request, and G restores exactly the direct tools.

| Partition | Tasks | Source | Arms |
|---|---:|---|---|
| A historical | 36 | Q2 pilot (Phase 9 ran 16) | all 7 |
| B development | 40 | Phase 9 dev | debugging only, never cited |
| C fresh multiline | 60 | new, seed 20261210, sha `0f19a7d2…` | A, D, E, F |
| D adversarial | — | local deterministic tests | done (report 19) |
| E escape controls | 40 | new, seed 20261211, sha `b107ceeb…` | A, D, E, F |
| F general | 60 | Phase 9 sealed holdout, still sealed | D, E |

Hypotheses H1–H7 are frozen in `evidence/frozen_hypotheses.json` with their
tests. Factorial prompt-vs-decoding separation: on this runtime there is no
grammar to vary. A real factorial needs a second runtime, either
`tool_choice:"required"` or newer vLLM with strict tool calling, and is in the
backlog.

Stop rules: wrong runtime identity, D≠C on partition A by more than one task,
or any delivered call that violates the original schema.

Estimate: 772 task-runs, about 2 GPU-hours on the RTX 4000 Ada class (hard
stop at 3). No hosted credits needed.
