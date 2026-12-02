# Prefix stability intelligence

## Does Baton damage prefixes?

| Risk | Finding |
|---|---|
| Re-encoding reorders tools / schema keys / history | Not on the 16 live requests: messages, tool order and schema key order identical; only top-level key order/whitespace changed (rendering-neutral for vLLM). After the MASI fix, exact-model requests forward the client's bytes. |
| MASI transformation inconsistent across turns | Deterministic byte splice of the same members every turn; prefix-stable per session. |
| Dynamic metadata near the start | Baton adds none to the body. `cache_salt` is appended as the **last** top-level member and is constant per tenant. |
| Provider representation changes | Anthropic→OpenAI translation drops `cache_control` (irrelevant to vLLM, relevant to hosted providers; report 11). |

Semantically equal JSON is not assumed to render equal tokens; the claim above is restricted to fields vLLM renders.

## New: client prefix-break detection

Per session Baton stores two 64-bit hashes: the tool catalog (names, descriptions, parameter bytes, in order) and the stable prefix (tool hash + leading system/developer messages). With `context.mode: observe`:

- `X-Baton-Prefix-Stable: true|false|unknown`
- `X-Baton-Prefix-Change: tools|system` and `baton_prefix_changes_total{part}`

This flags, for example, a timestamp in the system prompt or a reordered tool list — the patterns the "Don't Break the Cache" study and provider guidance identify as cache breakers. Baton never reorders or rewrites content to "fix" it. Test: `TestContextEstimateCalibratesFromBackendUsage` (system change detected on turn 3).

Cost: hashing is part of `ShapeOf` (≈5 µs for a 150 KB request; 0 allocations).

Needs real traces to establish how often agents break their own prefix.
