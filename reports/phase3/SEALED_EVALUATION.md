# Phase 3 — Sealed Evaluation

Date: 2026-11-29.

## Status: BLOCKED

No sealed live task set was run. The original 50 tasks were used during design and the
Phase 1.5 causal experiment; they are **development data**, not held-out evidence.

## Frozen task artifact

enchmarks/agent/sealed_tasks.py contains 25 sealed tasks (create, fix, add-function,
config, syntax), distinct from the development set. Frozen prompt-manifest SHA-256:
99f88d5786e311ba18b4854cafeb29bd9b7005b93694cb14dc0b7ac7b90397ff.
Run with gpu_agent_eval.py --task-source sealed.

## Frozen protocol prepared (not executed)

To run when a GPU is authorized:

1. Freeze 25 new tasks before any gateway change; store prompts, setup code, and
   independent verifiers in a signed manifest.
2. Use the same model, vLLM version, sampling (seed 123, temperature 0), turn budget, and
   tool schemas.
3. Run A (direct native), B (direct raw + equivalent R4), F (Baton native), E (Baton raw)
   once. Do not tune after seeing sealed outcomes.
4. Report shared successes/failures, Baton-only, baseline-only, and McNemar intervals.
5. Keep the failure-injection corpus separate from the real-task corpus.

## Why not run

- No usable GPU session: the prior pod was released, and the new pod endpoint
  (81.27.69.179:49479) was reachable only intermittently on 2026-11-29 before SSH
  timed out; a later pod (213.173.108.14:12753) had Jupyter on port 8888 reachable
  through the RunPod proxy but its SSH port was closed and the Jupyter token was not
  available. No experiment could be started.
- A sealed set must be authored and frozen before measurement; running the existing
  development tasks and calling them sealed would be dishonest.
- No new paid GPU session was authorized for this step.

## What can be claimed now

Only development-task results: 40/50 native/raw-without-recovery, 47/50 Baton raw,
48/50 direct raw+recovery. No generalization claim beyond these tasks.
