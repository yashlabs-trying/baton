# Live API compatibility

## Status: NOT TESTED

No live provider request was made. `evidence/live_api_results.jsonl` records the
empty state. Spending ledger: $0.00 estimated and confirmed.

## Preflight

- Credential presence checked by environment variable name only; no value read
  or printed (`evidence/live_credential_preflight.json`).
- Ready providers: **0**.
- ProviderBench LIVE plan: 12 no credentials, 92 no configured live model,
  10 not live-capable, 0 ready.
- Budget $5.00; worst case $0.00; authorization false.

## Frozen design (when authorized)

- 100 paired cases -> 200 initial requests before retries.
- Distribution: 15 basic, 15 structured, 15 single tool, 15 multi-turn history,
  10 parallel tools, 15 streaming, 5 reasoning, 5 moderate context, 5 error.
- Adjust only for declared provider capabilities before execution; freeze the
  allocation.
- Reserve worst-case cost from prompt estimate + max output + retry budget
  before dispatch.
- Classify missing credentials as NOT TESTED, never PASS.
- Direct provider only; routing through OpenRouter or LiteLLM does not verify the
  original provider.

## What a successful case must prove

Valid upstream request, correct endpoint/model/auth, preserved roles/tools/tool
history, valid structured output, complete stream, preserved finish reason,
accurate usage, and an independent semantic verifier. HTTP 200 alone is not a
pass.

## Evidence required at execution

`live_api_results.jsonl` with per-request contract checks, usage, latency split
(gateway vs provider), errors, estimated/confirmed cost, and secrets stripped.
