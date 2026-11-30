# Phase 2 — Complexity Delta

| Dimension | Phase 1.5 | Phase 2 | Delta |
|---|---:|---:|---:|
| Production LOC (cmd+internal) | 8,501 | 9,836 | **+1,335** |
| Test LOC | 3,710 | 3,927 | +217 |
| Test functions | 104 | 111 | +7 |
| Direct dependencies | 2 | 2 | **0** |
| Runtime processes | 1 | 1 | 0 |
| Mandatory external services | 0 | 0 | 0 |
| Binary (stripped) | 11.37 MB | 11.47 MB | +0.10 MB |
| Idle RSS | 12.3 MB | 12.5 MB | +0.2 MB |
| Execution pipelines | native/raw shared | same | 0 |
| Configuration options | — | aliases + protocols | minimal |

## Added code

- `internal/protocol/anthropic.go`, `responses.go` — wire types/conversion.
- `internal/gateway/adapters.go`, `adapters_anthropic.go`,
  `adapters_responses.go`, `protocol_http.go` — boundary handlers/encoders.
- Two tests files/test additions.
- SGLang backend profile/config, Llama native-only profile.

No new dependency, goroutine worker, database, cache, or service. The protocol adapters
feed the same execution/validation/commit engine; they do not duplicate inference
pipelines.

## Rejected additions

- Universal parser for Anthropic/Responses tool syntax (not needed; native parser).
- Token counting without a tokenizer (returns 501).
- Reasoning/thinking signature fabrication (rejected).
- SGLang-specific transport (OpenAI-compatible; profile only).
- Second-family private adapter (native profile only).

## Assessment

+1,335 production LOC is justified by two new protocol surfaces plus their streaming
lifecycles and conformance tests. Complexity growth is proportional to protocols, not to
model/agent combinations. No operational surface increased.
