# Phase 3 — Complexity Delta

| Dimension | Phase 1.5 | Phase 2/3 | Delta |
|---|---:|---:|---:|
| Production LOC (cmd+internal) | 8,501 | 9,836 | **+1,335** |
| Test LOC | 3,710 | 3,927 | +217 |
| Test functions | 104 | 111 | +7 |
| Direct dependencies | 2 | 2 | **0** |
| Runtime processes | 1 | 1 | 0 |
| External services | 0 | 0 | 0 |
| Binary | 11.37 MB | 11.47 MB | +0.10 MB |
| Idle RSS | 12.3 MB | 12.5 MB | +0.2 MB |
| Execution pipelines | native/raw | same | 0 |
| New mandatory config | — | protocol routes, model aliases | minimal |

## Added

- Anthropic/Responses wire adapters and streaming encoders.
- Session `failure_code` column (one migration).
- SGLang profile/config, Llama native-only profile.
- Conformance tests and Phase 2/3 reports.

## Not added

- No new dependency, database, worker, cache, LLM classifier, or service.
- No adaptive runtime selector (no validated need).
- No sealed evaluation or SGLang live path (blocked).

## Assessment

The LOC growth is concentrated in protocol boundaries (two new protocols and their
streaming lifecycles), which is proportional to the compatibility goal. The execution
core remains single-path. Complexity per supported protocol is the unavoidable cost; no
model/agent combination multiplies it.
