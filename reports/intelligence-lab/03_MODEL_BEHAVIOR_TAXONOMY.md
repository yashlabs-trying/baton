# 03 — Model behavior taxonomy

**Status:** complete for historical evidence on Qwen2.5-7B-Instruct-AWQ. Hosted evidence is thin: 24 trajectories.

## Behaviours observed in traces

| ID | Behaviour | Where seen | Count (dedup trajectories) | Root (hypothesis) |
|---|---|---|---:|---|
| B1 | Doubled escapes (`\\n` followed by indentation) in code written via a JSON string argument | qualification3, GPU diagnostics | 422 | Nested serialization (O01) |
| B2 | Python-literal JSON (`{'k': 'v'}`) written via a JSON string argument | q2_sequential, 13.6 l01–l03 (all arms), d04/d05 (MASI) | ≥ 59 | Avoiding escapes (O11) |
| B3 | Final answer after a lookup or read, before the required write | 13.6 t03, d02, d03, d04 | 20 (16 with turns left) | Premature termination (O05) |
| B4 | Stop after an informationless error ("file not found", traceback) | 13.6 | 15 | Dead-end observations (O08) |
| B5 | Bare final expression in `run_python`, so nothing is printed, then a stop | 13.6 d04 | 1+ | Silent output (O13) |
| B6 | Agent tool called inside `run_python` code (`write_file(...)`) | 13.6 d05 | 1+ | Tool confusion (E8b) |
| B7 | Correct procedure, wrong value (e.g. total 39.5 vs 40) | qualification3, 13.6 | 252 | Reasoning or data errors; not representation |
| B8 | Wrong code that compiles but fails tests | all | 139 | Capability |
| B9 | Prose answer instead of a lookup (r01: "Completely Fair Scheduler" vs "Aurora") | 13.6, hosted | small | Parametric override of instructions |

## Arm invariance

- B2 and B3 occur identically in Direct, LiteLLM and transparent Baton.
- This is consistent with 13.7's finding: a transparent gateway does not change model behaviour.
- Only representation changes moved outcomes. MASI moved d04/d05 into B2 with the wrong shape.

## Gateway-controllability

Behaviours B1–B5 sit at the boundary between the model and the tool interface, where a gateway or agent can act. B7–B9 are capability limits: only external feedback (E2a, extra inference) or a different model can address them.
