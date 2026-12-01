# Native outbound protocol validation

| Adapter | Evidence | Status |
|---|---|---|
| OpenAI Chat | Round 1 live route + Round 2 route | LIVE (AICredits-mediated) |
| Anthropic Messages | native `/v1/messages` body captured; text/tool/stream passed | LIVE via auth bridge |
| Gemini GenerateContent | native `generateContent` body captured; text/stream passed | LIVE via auth bridge |
| Gemini streaming | `streamGenerateContent` + `alt=sse` captured and parsed | LIVE via auth bridge |
| OpenAI Responses outbound | no engine in `internal/compat`; only client ingress exists | **MISSING** |

Baton Anthropic body included `system` blocks, `tools[].input_schema`, `max_tokens`; Gemini body included `system_instruction`, `contents`, `function_declarations`, `toolConfig`. Destination/body hashes are in `evidence/outbound_requests.jsonl`. AICredits remains the upstream; no direct native provider claim.
