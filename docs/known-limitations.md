# Known limitations

Deliberate or verified limitations of `0.3.0-rc.1`. These are facts about the
current release, not roadmap promises; what is planned is in the
[roadmap](roadmap.md). The engineering record behind each item is in
[`reports/release-candidate/REMAINING_LIMITATIONS.md`](../reports/release-candidate/REMAINING_LIMITATIONS.md).

## Evidence

- **One model, one GPU type, one host.** Live evidence covers
  Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0 on one RTX 2000 Ada 16 GB, about
  70 minutes of live load. Other models, runtimes, GPUs and multi-replica
  setups are unqualified.
- **The release build was not run on a GPU.** Live numbers come from the
  qualification build; the release passed a gateway-only regression gate,
  replays and fault tests instead.
- **The unmodified Dockerfile** was not built in the release sandbox (a
  TLS-intercepting proxy broke `apk`); it must be built once on a normal host
  before the image is published.
- **macOS and Windows binaries** are cross-compiled; tests and evidence are from Linux.
- **TensorZero and Agentgateway** were not measured.
- **The twelve historical 502s (ASC-001)** from an earlier SSH-tunnel run
  remain unattributed. The keep-alive mechanism was reproduced and is
  mitigated by the default pool timeout.

## Protocol

- Anthropic Messages and OpenAI Responses are documented subsets; real Claude
  Code and Codex clients have not been run through them.
- No tokenizer in the hot path: `context_limit` is not enforced and raw-path
  token counts are zero when the upstream does not report usage. The upstream
  rejects prompts above its context.
- `n > 1`, stored Responses state and hosted tools are rejected.
- No reasoning-field translation between `reasoning` and `reasoning_content`.
- `X-Request-ID` is not forwarded upstream.
- An unauthenticated request with a non-JSON content type gets 415 before 401.

## Tool calls

- Schema validity is not semantic correctness. Delivered calls must still be
  authorized by the agent before execution.
- With `invalid_output: deliver`, if the model streamed text before an invalid
  call, the response headers are already sent; the event is recorded only in
  the `model_output_invalid` log record and `baton_invalid_output_total`.
- JSON Schema support is a documented subset; unknown assertion keywords
  compile with a warning and are not enforced.
- The raw path supports one template family (Qwen2.5 ChatML) and one tool
  syntax (Hermes).
- Tool selection (experimental) keeps 97.4% of required tools at 100 tools
  (k=16), not 99%.
- The escape repair (experimental) is qualified for one model/runtime and
  misses some real cases on purpose.

## Recovery

- No retry or regeneration after any byte reached the client.
- Native regeneration (R3) relies on `tool_choice=required`; it was tested with
  mocks, not live. Raw regeneration (R4) adds an instruction to the
  conversation.
- No exactly-once tool execution (Baton never executes tools).

## Operations

- Single process; sessions, budgets and limits are in memory and per
  instance, not distributed, and reset on restart.
- No per-request access log for successful requests.
- `/metrics`, `/healthz`, `/readyz` and `/v1/models` are unauthenticated.
- Tokens are read at startup; rotation needs a restart.
- No RBAC beyond token → tenant → tool allowlist; no mTLS.
- The optional JSONL journal is not rotated by Baton.
- OTLP export is best-effort JSON over HTTP with a bounded queue.
- No package-manager distributions, Helm chart or Kubernetes manifests.
- `go install` does not work (module path differs from the repository path).
- The live qualification and the release-candidate regression runs used a
  go1.24.7 build; the release is built with go1.26.11 and was re-verified
  with the test suite, race detector, fuzzing, fault matrix and a gateway-only
  performance comparison, not live.
