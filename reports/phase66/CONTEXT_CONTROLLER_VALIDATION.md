# Context controller validation

## Implemented state

`context.mode` is `off|observe`; `reject_early` is rejected at startup because a
reliable tokenizer is not integrated. Observe mode emits:

- `X-Baton-Context-Low` (conservative bytes/16 lower bound)
- `X-Baton-Context-Need` (low + requested max_tokens)
- `X-Baton-Context-Limit`
- `X-Baton-Context-Pressure`
- `baton_context_pressure{model}` metric

## Measured local behaviour

| Prompt bytes | Low | Need | Limit | Pressure | Result |
|---:|---:|---:|---:|---:|---|
| 100 | 7 | 71 | 32,768 | 0.002 | 200 |
| 10,000 | 626 | 690 | 32,768 | 0.021 | 200 |

Need = Low + max_tokens, monotonic with input; no rejection or truncation. This
is an estimate, not tokenizer truth.

## Session bounds

- 1,000,000 distinct session IDs through a 1,024-entry budget cap: resident
  entries never exceed cap (unit test).
- Explicit session identity is tenant-scoped by HMAC; same client ID across
  tenants does not alias.
- SQLite retention is separate from resident budget state.

## Not implemented

- Tokenizer-accurate preflight/rejection.
- Automatic compaction/observation masking.
- Context-capacity increase.
- Q1 context tasks were not overflow; see `CONTEXT_FAILURE_ANALYSIS.md`.

## Q2 requirements

Use backend/tokenizer accounting for exact or lower-bound rejection; test
zero false rejects on a tokenizer-accepted corpus; preserve system messages,
tool-call/result pairs and cache-friendly prefixes. No compaction by default.
