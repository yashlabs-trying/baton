# Changelog

## 0.3.0-rc.1 — release candidate (not yet published)

Branch `feature/final-release-candidate`, based on the final-qualification
commit `4433b7e`. Evidence: `reports/release-candidate/`.

### Changed (behaviour visible to clients)

- **Invalid model tool calls are delivered by default** (`reliability.invalid_output`,
  new). When the model calls an undeclared tool, violates the tool schema or
  emits unparseable arguments, Baton now returns the model's calls unchanged
  with HTTP 200 and `X-Baton-Invalid-Output: delivered` (plus
  `X-Baton-Error-Code`, `X-Baton-Tool-Name`, `X-Baton-Invalid-Calls`,
  `X-Baton-Tool-Call-Executed: false`) and logs a content-free
  `model_output_invalid` record. Agents recover exactly as they would against
  vLLM directly. Previously every such response was a terminal HTTP 502.
  - `invalid_output: reject` returns **HTTP 422** with the same structured
    error body as before (code `unknown_tool`, `schema_invalid`, …).
  - `invalid_output: regenerate` keeps the bounded regeneration ladder
    (requires `regeneration.enabled`), then returns 422.
  - Empty means `regenerate` when `regeneration.enabled` is true, otherwise
    `deliver`. `deliver`/`reject` combined with `regeneration.enabled` is a
    configuration error.
  - Never delivered under any policy: names outside `security.tool_allowlist`
    or a token's `tools`, `tool_choice` / `parallel_tool_calls` violations,
    too many or oversized calls, unparseable raw-path output.
- **All model-output rejections are 422, not 502** (including
  `too_many_tool_calls`, `tool_call_too_large`, `buffer_limit_exceeded`,
  `response_format_violation`, `tool_calls_forbidden`,
  `tool_choice_violation`, `parallel_tool_calls_disabled`). 502 now means an
  upstream/transport failure only.
- **Deadlines return 504** (`server.request_timeout`, `backend.timeout`),
  with `X-Baton-Dispatch` unchanged. Previously 502.
- **Per-tenant limits return 429** with `Retry-After: 1` and code
  `concurrency_limit_exceeded` (per-tenant concurrency and per-tenant
  admission-queue share). Gateway-wide overload stays 503 `overloaded`.
- **Escape repair (opt-in) abstains on single-line mentions of `\n`.** A `\n`
  escape directly after a space/tab, or before a single space and a
  letter/digit, is treated as prose; a value with exactly one `\n` escape is
  repaired only at a block boundary (`:` `{` `(` `[` `,` `=>` followed by
  indentation). Still off by default.
- Shipped configs set `invalid_output: deliver` explicitly and recommend
  `tool_catalog.k: 16` (selection stays off by default).

### Unchanged on purpose

- Transport, pooling, retry and replay behaviour (`idle_conn_timeout` 4 s for
  self-hosted upstreams, replay off).
- Tool selection policy (`round2_large_catalog_lexical_prune_v1`): variants
  were evaluated (`reports/release-candidate/raw/r6_*`), none reached the
  99% retention target at 100 tools, so the frozen policy is unchanged.

### Verification

See `reports/release-candidate/REGRESSION_RESULTS.md`.

## 0.2.0-ascension-fq — final GPU qualification

Live A–F qualification, competitive benchmark, cache, tool selection and
reliability on vLLM 0.34.0. Verdict CONDITIONAL GO.
`reports/final-qualification/`.

## 0.2.0-apex-final and earlier

See `reports/` (phase reports, Operation Apex, Operation Ascension).
