# Model-Aware Schema Intelligence (MASI): developer guide

**Status: experimental. Off by default. Not live-verified on the current code.** See also [experimental features](../reference/experimental-features.md).

## What it does

For one explicitly enabled model and runtime combination, Baton changes the
*model-facing* copy of an OpenAI Chat request's tool schemas. Today that means
one change: removing `additionalProperties:false` from the root of each tool's
`parameters`. The client's original schema stays the *authoritative contract*,
and every tool call the model generates is validated against that original
schema before anything is delivered, streaming included.

## What it does not do

- It does not rewrite model output. A literal `\n` in arguments stays literal.
- It makes no extra model calls, retries or repairs, and it never calls an LLM.
- It does not apply to other Qwen models, quantizations, vLLM versions, tool
  parsers, hosted endpoints or protocols.
- It does not authorize tool execution. Schema-valid is not the same as safe.
- It does not learn from traffic. Profiles are compiled in and versioned.

## Enabling the one experimental profile

```yaml
model:
  id: qwen2.5-7b-instruct-awq        # must be this Baton model profile
  execution: native                  # required
reliability:
  regeneration: {enabled: false}     # required (extra inference)
  tool_argument_repair: {enabled: false}  # required (confounds attribution)
schema_intelligence:
  mode: experimental                 # off | experimental ("auto" is reserved and rejected)
  profile: qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false
  runtime:                           # operator declaration, matched exactly
    backend: vllm
    backend_version: "0.10.2"
    tool_parser: hermes
    model_revision: "<HF revision you serve>"   # recorded, not matched yet
```

Startup fails if any of these don't match, or if the model profile's
`chat_template_sha256` isn't the profile's digest. Baton cannot see the
backend's version, parser or template over the wire. **The runtime block is
your assertion.** Don't make it for a server you haven't checked
(`GET /version`, launch flags, the served tokenizer's template).

## When a request is transformed

All of these must hold, or the request goes upstream byte for byte unchanged
(an *abstention*):

| Condition | Abstain reason |
|---|---|
| OpenAI Chat front door, native backend forwards the client's bytes | `not_passthrough_path` |
| Only verified top-level fields (no `response_format`, `chat_template*`, `guided_*`, ...) | `unverified_request_field` |
| `tool_choice` absent or `"auto"` | `tool_choice_not_auto` |
| No tool has `strict` other than `false` | `strict_requested` |
| Every tool is `type: function` | `unsupported_tool_type` |
| Root schema has `type: "object"` | `unsupported_schema_location` |
| Original schema compiles with **zero** unenforced keywords, and the validator itself rejects extra top-level properties (no root `$ref`) | `validation_incomplete` |
| Output re-decodes and equals the input minus exactly the removed members | `self_check_failed` |

If any tool fails a condition, the whole request abstains. There is no
partial application. Nested `additionalProperties`, `true`, and schema-valued
`additionalProperties` are never touched.

## How original enforcement works

The gateway compiles the client's tool contracts once (`reliability.BuildToolSet`
over the request IR, which is parsed from the original bytes and never
modified). The upstream request uses the transformed bytes. Native tool calls
are buffered in full, streaming included, and validated against the original
contract. Only a fully valid batch is released. An invalid call yields the
existing `schema_invalid` error (HTTP 502 before streaming starts, or an SSE
error event once text has streamed), with `X-Baton-Schema-*` headers attached.

## Diagnosing

- Response headers: `X-Baton-Schema-Profile`, `X-Baton-Schema-Outcome`
  (`applied` / `no_change` / `abstained`), `X-Baton-Schema-Abstain`,
  `X-Baton-Schema-Tools-Transformed`.
- Metrics: `baton_schema_intelligence_total{profile,outcome,reason}` (bounded
  labels) and `baton_schema_intelligence_us{outcome}`.
- Trace span attributes: `masi_profile`, `masi_outcome`, `masi_reason`,
  `masi_tools_transformed`, `masi_bytes_removed`.
- No schema text, arguments or prompts are recorded.

## Disabling and rollback

Set `schema_intelligence.mode: off`, or remove the block. That's the default.
With it off, the code path is one nil-pointer check, and benchmarks show the
same allocations as before MASI existed.

## Limitations

- Evidence is one 16-task GPU pilot through the LiteLLM path. The direct
  intervention arm (Condition B) has not been run; see
  `tools/gpu_p10/RUNBOOK.md`.
- The evidence run did not record the weights revision or the served template digest.
- The transform costs about 28 µs and 392 allocations on a 1 KB request (two
  strict decodes, one of them the self-check).
- A regenerated native attempt would currently resend the same bytes (a
  known limitation). That's why MASI requires
  regeneration off.

## Reproducing

```bash
go test ./internal/schemaintel/ ./internal/gateway/ -run 'MASI|Phase9|Abstention|Relaxation|Escapes'
go test ./internal/schemaintel/ -run '^$' -fuzz FuzzApply -fuzztime 60s
go test ./internal/gateway/ -run '^$' -bench MASI -benchmem -count 10
go run ./tools/phase10/masi_corpus reports/live-qualification-round1/evidence/tool_schema_corpus.jsonl
python3 reports/phase10/evidence/scripts/diff_arms.py reports/phase9/evidence/gpu_causal
```
