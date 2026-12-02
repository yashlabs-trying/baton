# Phase 8.5 live regression

| Area | Result |
|---|---|
| Responses outbound text | direct 200, Baton 200 |
| Responses outbound tool | Baton emitted 1 tool call; direct response emitted 0 in this sample |
| Responses streaming | Baton 200, 3 events |
| Gemini union schema | Baton 502 `unsupported_capability`, explicit `additionalProperties` reason, before upstream |
| Gemini simple schema | Baton 200 text |
| Extension allowlist | frozen Phase8 **FAIL** (not wired); qual4 fix allowed `foo` (200), denied `bar` 400 |
| Tool-error SDK retry | 3 upstream hits with max_retries=2 |

No claim of direct OpenAI provider verification; AICredits is aggregator-mediated.
