# Changelog

All notable changes to Baton. Versions follow [Semantic Versioning](https://semver.org/);
before 1.0, minor versions may change behaviour, and such changes are listed
under **Changed**.

## 0.3.0-rc.1 — first public release candidate (public beta)

Based on the live-qualified commit `4433b7e`. Evidence:
`reports/release-candidate/` (engineering) and `reports/launch/` (release
preparation). Release `0.3.0-rc.1` has not been re-run on a GPU; live results
belong to the qualification build.

### Upgrade notes

- Clients that relied on Baton to block invalid model tool calls must set
  `reliability.invalid_output: reject` (now HTTP 422 instead of 502).
- Code that treated 502 as "model output was invalid" must handle 422; 504
  now means a deadline and 429 a per-credential limit.
- Validate existing configs with `batonctl configcheck` before upgrading.

### Added

- Release archives for linux/amd64, linux/arm64, darwin/amd64, darwin/arm64
  and windows/amd64, each with both binaries, configs, model profiles and the
  quick-start example; reproducible builds with `SHA256SUMS` and a build manifest.
- Container image build for linux/amd64 and linux/arm64 (GitHub Container Registry on release).
- `examples/`: quick start with a standard-library mock upstream, Python,
  JavaScript, Go and curl clients, an agent tool-calling loop, Docker
  Compose, vLLM, OpenCode, and configuration examples (production,
  multi-tenant, reject policy, custom model profile).
- Documentation tree under `docs/` (getting started, configuration,
  architecture, integrations, deployment, benchmarks, reference, security,
  troubleshooting, FAQ, roadmap) and generated benchmark charts.
- Contribution guide, security policy, code of conduct, issue and pull
  request templates, CI and release workflows.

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

### Repository

- Lab and phase-specific configurations, scripts, research notes and
  benchmark harnesses moved to `research/` (nothing deleted; evidence in
  `reports/` unchanged). `configs/phase14-tool-catalog.example.yaml` is now
  `configs/tool-catalog.example.yaml`; `scripts/apex_final_verify.sh` is now
  `scripts/release_gate.sh` (default baseline `4433b7e`).
- Built with Go 1.26.11 (`toolchain go1.26.11` in `go.mod`; language line
  `go 1.24` unchanged). Go 1.24 no longer receives security fixes, and
  `govulncheck` found 25 reachable standard-library vulnerabilities in a
  go1.24.13 build (HTTP/1 and HTTP/2 server, TLS, X.509, URL parsing); the
  go1.26.11 build has none. The container build stage is `golang:1.26.11-alpine`.
- Formatting-only `gofmt` fixes.
- `deploy/docker-compose.yaml` pins `vllm/vllm-openai:v0.34.0`, binds vLLM's
  port to loopback and builds the gateway image locally.

### Verification

See `reports/release-candidate/REGRESSION_RESULTS.md` and
`reports/launch/FINAL_RELEASE_CHECKLIST.md`.

## 0.2.0-ascension-fq — final GPU qualification

Live A–F qualification, competitive benchmark, cache, tool selection and
reliability on vLLM 0.34.0. Verdict CONDITIONAL GO.
`reports/final-qualification/`.

## 0.2.0-apex-final and earlier

See `reports/` (phase reports, Operation Apex, Operation Ascension).
