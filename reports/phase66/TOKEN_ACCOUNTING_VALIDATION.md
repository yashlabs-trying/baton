# Token accounting validation

## Defect in Qualification 1

Baton raw `/v1/completions` requests did not ask for usage and returned
zero prompt/completion tokens for all raw tasks. Q1 raw token efficiency was
therefore unmeasured; zero was not a real measurement.

## Changes

- Raw completion requests now send `stream_options.include_usage=true`.
- Raw stream parsing records backend usage when present.
- `protocol.Usage.Source` records `backend`, `tokenizer`, or `unknown`.
- Non-stream responses expose `X-Baton-Usage-Source` and
  `X-Baton-Usage-Measured`; raw unknown usage is explicitly labeled.
- Q2 native and raw runners record per-call `usage_sources`, request hashes and
  attempts, and the agent runner records `prompt_hashes`.
- Retries and recovery remain bounded; tokens are not double-counted because the
  gateway records the final backend usage object per call.

## Local validation

| Check | Result |
|---|---|
| `TestRawCompletionUsageIsMeasured` (mock stream usage) | pass: 11 prompt / 3 completion, source backend |
| `TestUsageSourceHeader` (gateway non-stream) | pass: source backend, measured true |
| Existing OpenAI/native usage tests | pass |
| Unknown usage path | labeled `unknown`, never silently converted to zero |

## Q2 accounting contract

Every model request has a logical task/condition, per-call prompt hash, attempt
index, usage source, prompt/completion tokens, cache details where reported, and
wall time. Failed-task consumption is included. Raw and native token counts are
reported separately; tokenizer estimates are only used when explicitly labeled.

GPU token efficiency remains unmeasured in Phase 6.6 because no GPU was used.
