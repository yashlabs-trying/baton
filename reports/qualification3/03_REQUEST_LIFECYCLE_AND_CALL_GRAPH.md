# Request lifecycle and call graph

```
client
  POST /v1/chat/completions
    -> withRecovery
    -> admit: content-type, auth, tenant, rate limit, gate, MaxBytesReader, trace
    -> DecodeOpenAIChatRequest: scanner duplicate/trailing check + strict decode
    -> ToAgentIR: roles, content, tools, tool_choice, sampling, response_format
    -> prepare: model allow-list, tool count/schema limits, allowlist, max_tokens,
       session resolve + HMAC scope, budget admit, context observe
    -> backends.ForModel
       [default] OpenAIBackend
       [route]   UniversalBackend -> capability check -> Prepare -> Transport
    -> pathFor: native vs raw from backend capabilities
    -> native: Chat/ChatStream; raw: render template + Hermes parser
    -> assembly: text/reasoning, tool slots, finish, usage
    -> ValidateCalls: R2 double-encoded, R1 structural, schema, tool_choice
    -> recovery loop (bounded): transport retry or regeneration
    -> commit: only validated calls; then finish and usage
    -> finishTurn: tool hashes, prompt HMAC, session SQLite, budgets, metrics
```

## Encoding / copying map

| Operation | Where | Necessary? |
|---|---|---|
| Full request JSON decode | ingress | yes for strict validation/AgentIR |
| Top-level scan only | compat fast path | avoids second full decode |
| Raw body forwarding | `OpenAIBackend.buildChatBody` when model matches | safe and retained |
| AgentIR -> OpenAI JSON | cross-protocol or model rewrite | yes |
| Compat placeholder splice | cross-protocol strings | avoids unescape/re-escape |
| Chunk JSON decode | both backend streams | one per chunk in the selected path |
| Response JSON decode | non-stream validation | yes |
| Tool schema compile | per request `BuildToolSet` | repeated work; candidate |
| Prompt hash marshal | per turn `promptHash` | repeated work; candidate |
| Session turn write | per turn | optional; ~0.2 ms |

## Duplication status

- Request serialiser: one (`protocol.BuildOpenAIChatBody`) for both backends.
- Transport: one (`backend.Transport`).
- Tool slot/id mapping: one (`toolSlotTracker`) after Q3 consolidation.
- Provider engines: six shared; no per-provider parser fork.
- Remaining structural duplication: compat SSE event types and protocol chunk
  types both decode OpenAI chunks. This is type duplication, not two protocol
  implementations; each path decodes once.

## Fast-path eligibility

Fast path applies when the provider protocol is OpenAI Chat, the client body is
available (`RawBody`), and the ingress parse has validated it. It is lost for
cross-protocol providers, Anthropic/Responses client origins, or when Baton must
materialise a new body. Model rewrite/drops are splices, not full decodes.

## Per-request locks and state

- Admission: limiter and gate (tenant-scoped).
- Transport: connection pool internal locks.
- Session/budget: store/budget locks only when enabled.
- No global request lock; registry and capability table are immutable.
