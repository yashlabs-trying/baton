# Phase 1 — Reliability Results

Date: 2026-11-29. All measurements below are from this repository unless marked
BLOCKED.

## 1. Corpus and equivalence

| Metric | Result |
|---|---:|
| Labeled fixtures | 1,227 |
| Valid / invalid | 766 / 461 |
| Chunk sizes exercised per fixture | 1–7 and whole input |
| Baton correct | 1,227 (100%) |
| Baton false-valid calls | 0 |
| Baton missed valid calls | 0 |
| Randomized streaming arrangements | 10,000 |
| Divergences from whole-input parse | 0 |
| Adversarial protocol scenarios | 167 (100 malformed SSE streams, 67 malformed requests) |
| Invalid requests reaching the backend | 0 |

Per source (whole input):

| Source | Fixtures | Baton correct | Upstream vLLM correct |
|---|---:|---:|---:|
| shape-format | 700 | 700 | 660 |
| structure | 360 | 360 | 263 |
| truncation | 100 | 100 | 100 |
| multi-call | 32 | 32 | 31 |
| no-closing-tag | 12 | 12 | 11 |
| string-args | 16 | 16 | 16 |
| text-only | 5 | 5 | 5 |
| deep/many-keys | 2 | 2 | 2 |

The upstream parser's failures on `structure` (97) are not "missed" cases; they are
false-valid calls: duplicate keys, `NaN`, nested tags, and incomplete envelopes were
accepted and emitted as complete JSON. See `reports/phase0/BASELINE_VALIDATION.md`.

## 2. Fuzzing

```
go test ./internal/parser -run '^$' -fuzz FuzzHermesParser -fuzztime 20s
execs: 810,878
panics: 0
crashes: 0
```

The fuzz target feeds arbitrary byte chunks through the parser with caps enabled and
allows typed parse/limit errors. It does not treat malformed input as success.

## 2b. Adversarial protocol scenarios

- 100 malformed/pathological SSE streams (invalid JSON, duplicate DONE, comments,
  multiline data, oversized events, negative indices, huge indices, unterminated
  strings/escapes, brace floods) decoded at 1–5 byte splits without panic.
- 67 malformed/unsupported OpenAI requests (duplicate keys, unknown fields, bad roles,
  bad content parts, invalid tool shapes, duplicate tool names, tool count/schema size
  limits, `n>1`, `store=true`, bad `stop`, bad auth/model). All were rejected with a
  typed error before reaching the backend.
- Duplicate JSON keys in the **client request** are now rejected by a scanner pass
  before decoding; this closed a last-wins ambiguity observed during the adversarial
  suite.

## 3. Repair safety

Positive tests (`internal/parser/repair_test.go`):

- trailing comma removed and JSON value preserved,
- raw newline/tab escaped inside a string, value preserved,
- missing closing containers added only at safe EOF boundaries,
- BOM/outer whitespace normalization.

Negative tests (must not change):

- unterminated string, `{"a":`, trailing comma at EOF, partial `tru`, partial `-`,
  partial exponent, extra `}`, trailing garbage, invalid escape, duplicate keys.

Integration tests (`internal/reliability/validate_test.go`,
`internal/gateway/gateway_test.go`):

- missing required property is never synthesized; the failure is `schema_required`,
- unknown tool is never substituted,
- duplicate keys are rejected (`duplicate_key`),
- double-encoded arguments are decoded exactly once (R2) and then validated,
- repairs appear in the ledger and metrics,
- R2 repair does not appear when the argument is already an object.

## 4. Transaction and recovery safety

Tested invariants:

1. `MayRegenerate()` is false after text delivery, tool delivery, commit, or uncertain
   delivery.
2. Regeneration after commit returns an error.
3. A backend error after SSE headers marks `uncertain_delivery` and stops.
4. Client cancellation propagates to the backend context and no retry occurs.
5. A validation failure with no delivery returns HTTP 502 with `schema_invalid` or the
   parser code and machine-readable violations.
6. A validation failure after text delivery emits a typed SSE error and does not retry
   (backend called exactly once).
7. Native regeneration, when enabled, sets `tool_choice=required` and only runs before
   delivery.

## 5. Live protocol results (CPU, capability-limited)

19 requests through the real stack (llama.cpp + Qwen2.5-0.5B + Baton raw path):

| Metric | Value |
|---|---:|
| Requests | 19 |
| Validated tool calls | 10 |
| Invalid calls blocked | 2 |
| Argument JSON parse errors in the agent | 0 |
| Gateway error codes | `unknown_tool` ×1, `schema_invalid` ×1 |
| Repair events | 0 |
| Custom-harness agent tasks | 10 |
| Custom-harness tasks passed | 5 |
| OpenCode live tasks | 1 |
| OpenCode live tasks passed | 1 |
| Mean request latency | 2.50 s (range 1.13–5.62 s) |

Blocked calls:

- model emitted a call named `function` (envelope corruption) → `unknown_tool`;
- model included the schema keyword `additionalProperties` as an argument key →
  `schema_additional`.

Neither call was executed. A schema-valid call with a hallucinated path
(`/home/user/go/file.go`) **was** delivered and labeled semantically unverified. This is
the intended boundary: Baton validates structure/schema, not task intent.

## 6. Live GPU reliability observations

On the 50-task 7B GPU suite, native vLLM returned a malformed tool call (single-quoted
Python string inside the arguments JSON) as plain `content` with `finish_reason=stop`
in 10/10 add-function tasks. Baton never delivered that call: 3 cases failed with an
explicit R5 error and 7 completed with a different valid call sequence. No call
delivered by Baton failed JSON parsing or schema validation. The full causal isolation
of the 40/50 (native) vs 47/50 (raw) difference is not complete.

## 7. Not verified

- Baton R3 regeneration was not triggered live; direct vLLM `tool_choice=required` was
  tested as condition B.
- MTP/speculative-decoding effects on streaming arguments.
- Multi-request concurrency under sustained GPU load.
- Anthropic/Responses translation reliability — not implemented.
- Exactly-once tool side effects — not claimed.

## 7. Residual weaknesses

- Under-validated schemas: unknown assertion keywords warn, so complex schemas can be
  partially enforced.
- A parser limit violation aborts the response; there is no partial salvage.
- The live corpus and model are small; reliability rates on other model families need
  their own fixtures.
