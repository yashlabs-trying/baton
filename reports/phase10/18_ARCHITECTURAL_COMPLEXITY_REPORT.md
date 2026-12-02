# 18: Architectural complexity report

Production Go: **+566 / −3 lines** across 9 files, 465 of them in two new
files that are mostly comments and rule tables. Tests: +861. Offline tools:
+330 (corpus) and +20 (registry snapshot), plus the Python GPU bundle (226). One new package. No new
dependency, goroutine, lock, cache, transport or service.

| New element | Problem it solves | Why existing code couldn't | Cost | Could it be smaller? |
|---|---|---|---|---|
| package `schemaintel` | Keep the evidence-scoped rules, splice and self-check in one testable place with no gateway dependency | No existing package owned model-facing request edits | 360 lines | The self-check (~40 lines) could go after more fuzzing. A Gemini path would reuse the gate, not duplicate it. |
| `Profile`, `Runtime` types | Exact identity to match against | The model `Profile` describes rendering, not runtime evidence | ~20 lines | A plain struct literal. No loader, no YAML. |
| `Decision` | One record that feeds headers, metrics and spans | — | 8 fields | — |
| `SchemaIntelligenceConfig` (2 structs) | Operator opt-in and runtime declaration | — | +66 lines incl. validation | — |
| `rawBodyForwarder` (unexported interface) | Prove the edited bytes will actually be sent | The fast-path condition lived inside `buildChatBody` | 3 lines; `buildChatBody` now calls the same method, so there's one source of truth | — |
| `Schema.RootRejectsAdditionalProperties` | Completeness predicate tied to how this validator actually behaves | Internals are unexported | 13 lines | — |
| `chatContext.toolSet` | Compile the contract once | Previously compiled inside the handler | 1 field | — |

Execution paths: still one request lifecycle. MASI is a single conditional
call during request preparation. The disabled path is one pointer comparison.
