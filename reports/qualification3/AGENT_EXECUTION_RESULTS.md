# Agent execution — Stage F (prepared, not activated)

No GPU was activated. No new task-success evidence is claimed.

## Frozen reference results (Qualification 2, not new Q3 evidence)

| Arm | Success |
|---|---:|
| Direct native | 52/160 |
| LiteLLM native | 82/160 |
| Baton native | 52/160 |
| Direct raw (object history) | 52/160 |
| Baton raw no-repair | 78/160 |
| Baton raw repair | 78/160 |

Q2 verdict remains **CONDITIONAL FAIL**: raw gain replicated, repair inert,
efficiency target missed on calls, raw reliability regressed, gateway load not
measured. Q3 does not overturn it.

## Q3 preparation

Fresh task partition generated for later GPU use:

- Manifest: `q3_gpu_manifest.json`
- Seed: `20261202`
- Tasks: **160** (coding 80, structured 30, agent 30, context 20)
- SHA-256: `282234B92D951D3C95174CFD4A32931108E121475FAACBDA2D35718013F9DCCE`
- Not sealed; championship partition must remain separate.

## Proposed arms

Primary paired comparisons only:

1. Direct native.
2. LiteLLM native 1.111.1.
3. Unified Baton native.
4. Equivalent direct raw.
5. Unified Baton raw.
6. Unified Baton raw with encoded history (experimental).
7. Unified Baton native with allowlisted double-escape repair (experimental).

Arms 6/7 are secondary; do not replace the primary five. Use identical prompts,
tools, sampling, tasks and verifier. Capture exact upstream request/response
bytes for the escaping question.

## Required measurements

- Verified success (paired McNemar exact).
- Tokens and model calls per successful task, including failed-task resources.
- Wall time and time per success.
- Gateway CPU/RSS and error counts.
- Long-context tasks with measured token pressure.

## Why GPU is required

The Q2 escaping correlation (24 tasks; Baton 0/24 vs LiteLLM 23/24) cannot be
resolved on a mock. The controlled LiteLLM 1.111.1 probes show no client-side
normalization, so the next step is a real-backend run with byte capture, not
another local hypothesis.
