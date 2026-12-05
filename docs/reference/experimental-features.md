# Experimental features

Every feature on this page is **off by default**, has narrower evidence than
the default path, and can change or be removed in a minor release. Turning one
on is a deliberate decision: read its limits first. With all of them off, the
request path is exactly the one described in the
[architecture docs](../architecture/request-lifecycle.md).

| Feature | Key | Default | Live evidence |
|---|---|---|---|
| [Large tool-catalog selection](#large-tool-catalog-selection) | `tool_catalog.mode` | off | yes, one model |
| [`write_file` escape repair](#write_file-escape-repair) | `reliability.tool_argument_repair.enabled` | off | yes, one model |
| [Model-aware schema intelligence (MASI)](#model-aware-schema-intelligence) | `schema_intelligence.mode` | off | no (on current code) |
| [Hosted-provider engine](#hosted-provider-engine) | `providers`, `routes` | empty | no |
| [Stale-connection replay](#stale-connection-replay) | `backend.connection_replay.mode` | off | no |

Optional stable features (cache isolation, regeneration, coercion, budgets)
are listed in [agent optimizations](../architecture/agent-optimizations.md#optional-stable-off-until-configured).

## Large tool-catalog selection

**What it does.** When a request declares at least `min_tools` tools, Baton
sends the model only a lexical (BM25) shortlist of `k` tools plus the `core`
tools, ranked against the conversation. Validation still uses the full
catalog, so a call to a tool outside the shortlist is still valid if the
client declared it. Headers `X-Baton-Tool-Catalog*` report what was sent.

```yaml
tool_catalog:
  mode: experimental
  min_tools: 100       # do not shorten catalogs that fit
  k: 16
  core: [read_file, write_file]
```

**Evidence** (Qwen2.5-7B-Instruct-AWQ, vLLM 0.34.0, 16k context; BFCL-derived
catalogs; `reports/final-qualification/TOOL_SELECTION.md`):

| Catalog size | All required tools kept, k=16 | Full catalog fits in 16k? |
|---|---|---|
| 20 | 99.7% | yes |
| 100 | 97.4% | yes |
| 500 | 93.6% | no |
| 1,000 | 91.1% | no |

At 500 and 1,000 tools, sending the full catalog failed every request (prompt
above 16,384 tokens) while k=8/16 shortlists produced the exact right tool
choice in 69–86% of live requests.

**Limits.** Retention is below 99% at 100+ tools, and about a third of misses
share no word with the request, so lexical selection cannot close the gap.
`k: 8` lost accuracy where the catalog fit (20 tools). Use it only when the
full catalog does not fit the model's context.

## `write_file` escape repair

**What it does.** Some models, in some runtimes, emit a whole file in a string
argument with literal `\n` and `\"` escapes instead of real newlines (the
argument is valid JSON, so schema validation passes). For allowlisted tools
and fields only, Baton decodes that one extra layer when the result is
unambiguous, records it in `X-Baton-Repairs`, and re-validates.

```yaml
reliability:
  tool_argument_repair:
    enabled: true
    tools: [write_file]
    fields: [content]
```

**Evidence.** On 30 agent tasks × 2 with Qwen2.5-7B-Instruct-AWQ on vLLM
0.34.0, verified task success went from 20/60 to 32/60, with 12 wins and 0
losses against the transparent configuration; applying the same rule in the
client gave the same 32/60. On a 2,258-case held-out corpus of legitimate
content (regular expressions, escaped quotes, code that contains `\n` on
purpose) it made 0 false repairs.

**Limits.** It addresses one failure pattern of one model/runtime. It abstains
whenever a `\n` could be intentional, so it misses some real cases on
purpose. It cannot prove the repaired text is what the model meant. Do not
enable it for tools whose string fields carry escaped data by design.

## Model-aware schema intelligence

**What it does.** Applies one registered, profile-pinned set of tool-schema
transforms for a specific model and runtime that the operator declares
(`schema_intelligence.runtime`). If the declared runtime does not match the
profile field for field, it abstains. Validation always uses the client's
original schema.

**Evidence and limits.** Developed on one model with offline and earlier live
evidence; not live-verified on the current code. Requires regeneration off.
Details: [schema intelligence](../architecture/schema-intelligence.md).

## Hosted-provider engine

**What it does.** `providers` declares hosted or OpenAI-compatible APIs with
server-side credentials, and `routes` maps client model names to them. Baton
translates requests and responses (including tool schemas) for each
provider's wire format and still validates every tool call against the
client's schema. Clients can never supply provider credentials or URLs.
Example: [configs/providers.example.yaml](../../configs/providers.example.yaml).

**Evidence and limits.** Contract tests against mock servers for each adapter
(`tests/providerconformance`). **No adapter has been verified against a live
provider API.** Provider behaviour, error formats and model capabilities
change often; treat this as a starting point.

## Stale-connection replay

**What it does.** With `backend.connection_replay.mode: stale_only`, a request
lost to the keep-alive close race (written on a reused connection the
upstream closed before any response byte) is sent once more on a new
connection.

**Limits.** Baton cannot prove the upstream did not start the request, so a
replay can run an inference twice. The 4 s default pool timeout already
prevents the race it addresses; prefer that.
