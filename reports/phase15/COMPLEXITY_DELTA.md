# Phase 1.5 — Complexity Delta

Date: 2026-11-29. Baseline and after manifests are content hashes; the repo has no Git.

## 1. Production delta

| Dimension | Before | After | Delta |
|---|---:|---:|---:|
| Production LOC | 8,594 | 8,501 | **-93** |
| Production files | 28 | 28 | 0 |
| Direct dependencies | 2 | 2 | **0** |
| External services | 0 | 0 | 0 |
| Runtime processes | 1 | 1 | 0 |
| New model calls on healthy path | 0 | 0 | 0 |
| Persistent state | SQLite sessions | unchanged | 0 |
| Binary | not captured | 11.37 MB stripped | — |
| Idle RSS | not captured | 12.4 MB | — |

The -93 lines are dead code/config, not a reduction in capability:

- Removed `fast` mode (accepted but identical to `strict`).
- Removed `partial_batch`, `allow_type_coercion`, `require_all_calls_valid`,
  `require_no_delivery`, `health_interval`, `cache_events`, `reasoning`,
  `required_tools`, `sampling.n`, `chatContext.bodyLen`.
- Removed the no-op type-coercion path and its policy field.
- Removed unused transaction buffer APIs and token timestamp state.
- Removed unused parser/model helpers (`Value.Get`, `NormalizeJSONStringLiteral`,
  `Quote`, `pyToJSONValue`, `sortStrings`) and `RetryableError`,
  `Authenticator.Required`, `Store.SessionCount`, `Metrics.AddGauge`.
- Simplified transaction construction and regeneration signature.
- Removed unused capabilities from runtime config/backend declarations.

Scanner behavior was also simplified: values are validated but not materialized;
strings are only unescaped for keys and for explicit decodes.

## 2. Test/code additions

- 5 benchmark/load test files, +451 test LOC, +2 test functions.
- Offline causal replay script and task-pair analysis artifacts.
- No new production package, interface, worker, cache, or plugin system.

## 3. Rejected complexity

| Candidate | Measured benefit | Why rejected |
|---|---|---|
| Compiled-schema cache | 69 µs/8-tool request | 0.02% of a 660 ms turn; eviction/bounded-state cost |
| Rendered tool-prefix cache | 117 µs/turn | same; raw path is not the default |
| Async SQLite session writes | 160 µs only when session ID present | shutdown/loss semantics for negligible latency |
| Single-quote Python-literal recovery | 10/10 captured outputs parse offline | requires content-fallback semantics and full grammar/fuzz review |
| Adaptive native/raw selector | unknown until condition B | no evidence; static profile is sufficient |
| Parser rewrite | none measured after removing value storage | would risk correctness for no measured need |

## 4. Remaining complexity

- Two execution paths (native/raw) with one shared validation/commit layer. They are
  justified by different rendering/parsing ownership; merging them would be incorrect.
- SQLite for session metadata; local and optional.
- Metrics mutex: not shown to be a bottleneck.
- Test-only accessors remain in production packages but are linker-stripped.

## 5. Verdict

Production complexity did not increase. Dependencies, services, processes, and API
surface did not grow. The net change is a small deletion plus one contained hot-path
optimization. Further simplification should wait for condition B; removing the raw path
now would discard the only live task-success advantage before attribution is known.
