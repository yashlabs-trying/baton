# Architecture reconstruction (request path)

1. `admit` (internal/gateway/protocol_http.go): request id, trace context, timeout, content-type, auth, rate limit,
   concurrency gate, then body read (Phase 13: `readBody` with optional body budget; previously `io.ReadAll`).
2. Decode (internal/protocol): `DecodeOpenAIChatRequestAllow` -> `DecodeOpenAIChatRequest`. Phase 13: one strict scan
   (`parser.Scanner`: syntax, UTF-8, duplicate keys at every depth, depth, number grammar, trailing data) that records
   spans, then the typed decode (`DisallowUnknownFields`) of a skeleton. Previously: a full strict scan, then a full
   typed decode of the whole body.
3. `ToAgentIR`: roles, content (string via `parser.UnquoteString`), tool calls (arguments compacted once).
4. `prepare`: model resolution, tool limits, allowlist, sampling checks; tool set compiled (Phase 13: per-tenant cache).
5. Schema intelligence (MASI): may edit `RawBody` for the bound runtime only.
6. Backend: `OpenAIBackend` forwards `RawBody` byte for byte when the model matches; `UniversalBackend` + `compat`
   translate for other providers (Gemini schema translation lives here).
7. Validation of returned calls against the client's original schemas (`reliability`), repair/regeneration policy.
8. `finishTurn`: metrics, session record (prompt hash, SQLite) when sessions are enabled.

Body passes per request, 1 MiB agent payload (in-process stage profile):
baseline = read (ReadAll growth) + strict scan + full typed decode + content re-parse (json.Unmarshal) +
json.Valid + json.Compact for arguments + prompt-hash marshal. Phase 13 = sized read + one strict scan + skeleton
decode (KBs) + one unquote per lifted string + one compact + streamed hash.
