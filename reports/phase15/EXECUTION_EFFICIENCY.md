# Phase 1.5 — Execution Efficiency

Date: 2026-11-29. Controlled runs: seed 123, temperature 0, 50 tasks, 7B AWQ.
Raw artifacts: `task_pairs.json`, condition JSONs, `E_METRICS.txt`.

## 1. Time definition

`GPU-seconds` = serial wall-clock seconds of the run × 1 GPU. This is inference-service
elapsed time, not GPU-active kernel time. Raw-path usage was not reported by vLLM, so its
token counts are unavailable rather than estimated. No price per GPU-second is assumed.

## 2. Condition cost

| Condition | Success | Turns | Calls | Wall s | GPU-s/success | Tasks/GPU-h |
|---|---:|---:|---:|---:|---:|---:|
| A native | 40/50 | 130 | 80 | 86.2 | 2.16 | 1,670 |
| F native gateway | 40/50 | 130 | 80 | 87.1 | 2.18 | 1,653 |
| B direct raw, upstream parser | 40/50 | 130 | 80 | 85.8 | 2.14 | 1,679 |
| E raw, regeneration off | 40/50 | 130 | 80 | 85.4 | 2.14 | 1,685 |
| B + R4 recovery | 48/50 | 147 | 98 | 107.8 | 2.25 | 1,603 |
| E raw + R4 | 47/50 | 147 | 97 | 106.2 | 2.26 | 1,592 |

The seven extra E successes cost 20.8 extra GPU-seconds, a marginal **~3.0 GPU-s per
rescued task**. Aggregate GPU-s/success rises from 2.14–2.16 to 2.26 (+5–6%). The 1.85
target is **not met**.

## 3. Turn accounting

| Group | Tasks | A turns | E turns | A calls | E calls |
|---|---:|---:|---:|---:|---:|
| Shared success | 40 | 110 | 110 | 70 | 70 |
| E-only success | 7 | 14 | 28 | 7 | 21 |
| Shared failure | 3 | 6 | 9 | 3 | 6 |

- On the 40 shared successes, native and raw use identical turns/calls. The gateway adds
  no task-execution work.
- The 14 extra turns are productive recovery/agent turns on tasks native failed at
  turn 1. They are not gateway waste, but they are real GPU cost.
- No additional hidden regeneration is uncounted: E_METRICS shows 10 R4 attempts and
  1 R5, matching the two-call traces. The 147 client turns remain 147 client requests;
  recovery adds backend calls.
- Shared failures are semantic model errors (wrong file content), not gateway failures.

## 4. Why recovery helps and what it costs

Without recovery, both native and raw stop at 40/50: the model emits a malformed
single-quoted tool call on turn 1 in all ten addfn tasks. With R4, Baton retries once
before any delivery; 7 of 10 produce a valid trajectory. The cost is one extra model
turn per affected task plus one extra successful turn. This is a success/cost trade-off,
not an efficiency win.

## 5. Recommendations

1. Do not add caching/async infrastructure to chase 1.85; the gap is generation turns,
   not gateway CPU (0.08–0.19 ms per request).
2. Evaluate a narrower recovery: schema-aware detection + a single constrained retry
   with a smaller max_tokens, or a restricted literal fallback for unambiguous
   single-quoted arguments. Measure GPU-s on sealed tasks before adopting.
3. Keep the static model profile; no adaptive selector is justified by this data.
4. Report success and cost together. The raw path is +7 tasks at +5–6% GPU-s/success.

## 6. Missing

- GPU-active time, prefill/decode split, cached tokens.
- Sustained concurrency cost with real inference.
- Cost per successful task (requires a supplied GPU price).
- Long-horizon coding tasks.
