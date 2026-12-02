# Phase 1.5 — Causal Attribution

Date: 2026-11-29. Controlled GPU run: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ,
RTX 2000 Ada, **seed=123, temperature=0**, same 50 tasks, prompts, tools, turn budget,
and verifiers. Raw artifacts: `task_pairs.json`, `CONDITION_B*.json`,
`GPU_A_seed42.json`, `GPU_F_seed42.json`, `GPU_E_noregen.json`, `GPU_E_final2.json`,
`E_METRICS.txt`.

## 1. Result matrix

| Condition | Success | Turns | Calls | Recovery attempts | Gateway errors | GPU-s/success |
|---|---:|---:|---:|---:|---:|---:|
| A direct vLLM native | 40/50 | 130 | 80 | 0 | 0 | 2.16 |
| F Baton native | 40/50 | 130 | 80 | 0 | 0 | 2.18 |
| B Baton prompt → direct completions, upstream parser | 40/50 | 130 | 80 | 0 | 0 | 2.14 |
| E_noregen Baton raw, regeneration disabled | 40/50 | 130 | 80 | 0 | 10 (R5) | 2.14 |
| B+regen same as B, plus R4 recovery instruction | **48/50** | 147 | 98 | 10 | 0 | 2.25 |
| E full Baton raw (R4 enabled) | **47/50** | 147 | 97 | **10** | 1 (R5) | 2.26 |

Paired comparisons (same 50 tasks, McNemar exact):

| Pair | Shared success | First-only | Second-only | Shared failure | p |
|---|---:|---:|---:|---:|---:|
| A vs F | 40 | 0 | 0 | 10 | 1.0 |
| A vs B | 40 | 0 | 0 | 10 | 1.0 |
| A vs E_noregen | 40 | 0 | 0 | 10 | 1.0 |
| A vs E | 40 | 0 | 7 | 3 | 0.015625 |
| A vs B+regen | 40 | 0 | 8 | 2 | 0.0078125 |
| E_noregen vs E | 40 | 0 | 7 | 3 | 0.015625 |

## 2. Causal conclusion

**The improvement is recovery-attributed (R4).**

- Native, Baton native, direct raw with the upstream parser, and Baton raw without
  regeneration all score exactly 40/50. Parsing and validation do **not** change task
  success.
- Adding the same pre-delivery recovery instruction raises direct raw (upstream parser)
  to 48/50 and Baton raw to 47/50. The intervention is retrying an invalid call before
  delivery, not parsing it.
- The seven/eight rescued tasks are all `addfn`. With seed 123 and temperature 0, the
  model emits the same malformed single-quoted `arguments` on turn 1 in all of them.
  B stops with content; E_noregen returns a typed R5 and executes nothing; recovery
  produces a second valid trajectory.
- The one-task difference between B+regen (48) and E (47) is a recovery outcome/parser
  handling difference, not a task-level parser advantage. E's single R5 is addfn-0.
- Parser/validation have a **safety and error-clarity** value: E_noregen emits 10 typed
  R5 failures instead of silently returning malformed text as native vLLM does. They do
  not create successful tasks by themselves.
- The **native path cannot trigger recovery** for this failure: vLLM's parser returns the
  malformed call as ordinary content, so Baton sees no invalid tool-call candidate. F
  therefore stays at 40/50. Only the raw path exposes the bytes to Baton's parser, where
  R4 can act. Enabling raw execution is a model/profile decision, not a global default.

## 3. Instrumentation defect found and fixed

Phase 1 reported no R4 recovery because the **non-streaming** path performed regeneration
without incrementing `baton_recovery_total`. The streaming path did increment it. This
made the earlier causal story look like generation divergence. The metric is now added
to the non-streaming loop and the level label distinguishes native R3 from raw R4. After
the fix, the controlled E run reports 10 R4 attempts and 1 R5, matching the observed
two-call traces.

This was an observability bug, not a task-correctness bug: regeneration itself was
bounded and pre-delivery. It is fixed and covered by metrics in `E_METRICS.txt`.

## 4. Attribution categories

| Category | Verdict |
|---|---|
| Recovery-attributed | **Yes**: +7 tasks with Baton R4; +8 with B+regen |
| Parser-attributed task success | **No**: 40/50 with either parser, no recovery |
| Validation-attributed task success | **No**: same 40/50; safety/error clarity only |
| Repair-attributed | **No**: single quotes rejected; no repair applied |
| Rendering-attributed | **No**: Baton prompt reproduces the same malformed output |
| Generation-configuration-attributed | **No** at fixed seed/temperature; no gain |
| Agent-interaction-attributed | Contributing: recovery's valid call leads to another agent turn |
| Mixed | Native parser failure + recovery; recovery is the necessary intervention |

## 5. Cost

Recovery costs 17 extra turns (130→147) and ~20 GPU-seconds, i.e. ~2.5–3.0 GPU-s per
rescued task. Aggregate GPU-s/success rises from 2.14–2.18 to 2.25–2.26 (+4–6%). This
is a genuine success/cost trade-off; the 1.85 target is not met.

## 6. What is still unresolved

- Whether a narrower recovery (e.g., schema-aware fallback without a second full turn)
  can keep 47–48 successes at lower cost. This is the next optimization experiment.
- Whether the R4 recovery instruction generalizes beyond Qwen2.5-7B and this task set.
- SGLang and second-family generalization remain BLOCKED (no additional engine/model
  run in this session).
