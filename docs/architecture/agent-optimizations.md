# Agent optimizations

Baton's agent-specific behaviour falls into three groups. Only the first is
on by default.

## On by default

| Behaviour | Why it matters for agents | Evidence |
|---|---|---|
| Tool-call transaction (buffer → parse → validate → commit) | an agent never receives half a tool call or a call that breaks its own schema without being told | live qualification; streaming/whole-input equivalence tests |
| Strict JSON (duplicate keys, number grammar, UTF-8, truncation) | ambiguous arguments are detected, never resolved by "last key wins" | parser corpora, fuzzing |
| Structural repairs R1/R2 (control-character escaping, trailing commas, closing truncated containers, one decode of double-encoded arguments) | common syntax slips are fixed only when the fix is unambiguous; every repair is re-validated and reported in `X-Baton-Repairs` | repair tests; [streaming spec](streaming.md#5-recovery-ladder) |
| `invalid_output: deliver` | the agent gets the model's call and a precise diagnosis, so its own recovery loop works exactly as it would against vLLM directly | replay of 18 recorded live events: 36/36 delivered byte-identical, 0 × 502 |
| Typed failures with dispatch state | an agent can tell "the model produced bad output" (422) from "the upstream failed" (502, and whether it was dispatched) from "slow down" (429) | fault matrix 27/27 |
| Upstream cancellation | an abandoned agent turn stops burning GPU time | live: running requests back to 0 within 0.22 s |
| Keep-alive-safe pool defaults | bursty agent traffic does not hit the upstream close race | R-4 reproduction 23/960 → 0/960 |
| Compiled-schema cache | agents resend the same tool catalog every turn; it is compiled once per tenant | — |

## Optional (stable, off until configured)

| Feature | Config | What it does | Evidence and limits |
|---|---|---|---|
| Reject invalid output | `reliability.invalid_output: reject` | invalid model calls become 422 with per-call violations | for clients that prefer failing the turn |
| Bounded regeneration | `reliability.regeneration` | re-asks the model (R3 `tool_choice=required` on native, R4 explicit instruction on raw) before any byte is sent; at most 3 | changes the conversation on the raw path; exclusive with `backend.max_retries` |
| Lossless schema coercion | `reliability.schema_coercion` | converts a value to the schema's type only when the conversion is lossless (`"10"` → `10`, enum case) | recorded as a repair; per-tool |
| Session budgets | `reliability.budgets` | caps turns, duration, tokens and repeated identical calls per session | in memory; reset on restart |
| Cache isolation | `backend.cache_isolation` | per-tenant vLLM `cache_salt` | live: other tenant 0 vs 2,432 hit tokens; own reuse kept |
| Structured-output validation | `generation.response_format_validation: enforce` | rejects content that breaks the client's `response_format` schema (422) | never regenerated |

## Experimental (off by default)

Each is documented with its evidence and failure modes in
[experimental features](../reference/experimental-features.md):

- **Large tool-catalog selection** (`tool_catalog`) — a lexical shortlist for
  catalogs that do not fit the context. It changes only the model-facing tool
  list; validation still uses the full catalog.
- **`write_file` escape repair** (`reliability.tool_argument_repair`) — fixes
  one model-specific failure: a whole file emitted with literal `\n` escapes.
- **Model-aware schema transforms** (`schema_intelligence`) — profile-pinned
  schema rewrites for one model/runtime.
- **Hosted-provider engine** (`providers`, `routes`) — routes extra model names
  to hosted APIs through translation adapters.
- **Stale-connection replay** (`backend.connection_replay`) — replays a
  request lost to a closed pooled connection; may duplicate inference.

## What Baton deliberately does not do

- It does not rewrite a tool call to something the model did not say (no tool
  substitution, no guessed paths, commands or required arguments).
- It does not retry or regenerate after any byte reached the client.
- It does not claim a schema-valid call is the right action.
- It does not execute tools or make their side effects exactly-once.
- It does not improve prefix-cache hit rates on a single replica: live runs
  showed identical cache hits through every arm.
