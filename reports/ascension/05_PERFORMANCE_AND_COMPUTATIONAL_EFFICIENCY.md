# Operation Ascension — performance, competitive comparison and local gates (Priority One)

## 1. Competitor source research (pinned)

| Project | Pinned commit | Language / license | Request path | What it has that Baton does not | Tool-call contract validation found in source? |
|---|---|---|---|---|---|
| Bifrost (maximhq/bifrost) | `1b9b36d` (transports 2.7.0) | Go, Apache-2.0 | fasthttp + bytedance/sonic; middleware chain (security headers, CORS, recovery, decompression, tracing, Prometheus, governance, transport interceptors); per-provider worker queues | MCP gateway with code mode; governance (virtual keys, budgets, teams); semantic cache plugin; complexity-based model routing (embedding/LLM classifiers); per-request cost computation from a model catalog; OTel; UI | No: `santhosh-tekuri/jsonschema` is used for config validation only |
| LiteLLM (BerriAI) | PyPI 1.112.1 | Python, MIT | FastAPI/uvicorn proxy, router with retries/fallbacks/cooldowns | 100+ providers; key/spend management (Postgres); Redis-backed rate limits; very broad ecosystem | Opt-in `enable_json_schema_validation` for `response_format` output, not tool calls |
| TensorZero | `62eb8f6` | Rust, Apache-2.0 | Rust gateway (claims <1 ms p99 overhead) with ClickHouse/Postgres observability | Feedback/metrics store, A/B and bandit experimentation, DICL, fine-tuning workflows, evaluations | Function schemas for structured outputs (not inspected in depth) |
| Agentgateway | `6d2d08f` | Rust, Apache-2.0 | Proxy for LLM, MCP and A2A traffic; Kubernetes Gateway API | MCP federation (stdio/HTTP/SSE/streamable), A2A, OAuth, OpenAPI-to-MCP | Not inspected in depth |
| llm-d | docs | Go/K8s | Endpoint picker with load and prefix-cache scorers | **Precise prefix-cache routing from vLLM/SGLang KV events** (block stored/removed) | n/a |

Not built: TensorZero and Agentgateway (Rust; release downloads blocked here
with HTTP 403; source builds not attempted on 2 vCPUs). They are
**UNQUALIFIED** in every performance row below.

Where Baton is distinct, as far as the pinned sources show: validation of
model tool calls against the client's original schema with a bounded repair
ladder and explicit dispatch certainty; deterministic large-catalog
shortlisting with restore; a single static binary with one external Go
module. Where competitors are ahead: governance/budgets/keys (Bifrost,
LiteLLM), MCP/A2A (Agentgateway, Bifrost), feedback-driven optimization and
experimentation (TensorZero), provider breadth (LiteLLM), precise cache-aware
routing (llm-d).

## 2. Matched local benchmark

**Setup.** One 2-vCPU host. Gateways pinned to CPU 0; the `perfmock`
upstream and the apex `loadgen` (validates every success) pinned to CPU 1.
Same mock for every arm. Each scenario: 3 rounds × 10 s (+2 s warm-up), arm
order reshuffled every round. Configurations: Baton `0.2.0-ascension-p1`
(bearer auth on, metrics on, strict mode); Baton-intel = same plus
`tool_catalog` experimental (k=8); Bifrost 2.7.0 built from `1b9b36d`,
default plugins, config/log stores off, auth off (Bifrost's auth needs a
config store); LiteLLM 1.112.1, one worker, master key on. Bifrost tuned
with its published t3.medium settings (`initial_pool_size` 10,000,
`buffer_size` 15,000) was measured separately (interleaved, 3 rounds) and was within 5% of default.

Medians of 3 rounds (`evidence/competitive_local_benchmark_summary.json`;
every run in `…_runs.jsonl`). 0 failed requests in all 90 runs.

| Scenario | Metric | Direct | Baton | Baton-intel | Bifrost | LiteLLM |
|---|---|---:|---:|---:|---:|---:|
| 1 KiB, c=1 | added p50 vs Direct | — | 0.23 ms | 0.24 ms | 0.72 ms | 18.6 ms |
| | gateway CPU per success | — | 0.24 ms | 0.25 ms | 0.93 ms | 23.3 ms |
| 1 KiB, c=32 | req/s (one gateway core) | 11,016 | 7,340 | 7,759 | 1,805 | 61 |
| | p99 | 7.5 ms | 11.2 ms | 10.9 ms | 50.3 ms | 590 ms |
| 1 KiB + 1 tool, c=32 (Baton validates the call) | req/s | 10,660 | 5,853 | 5,710 | 1,407 | 61 |
| 64-chunk stream, c=32 | streams/s | 1,004 | 653 | 897 | 362 | 19 |
| 1 MiB, c=8 | req/s | 545 | 354 | 358 | 84 | 41 |
| | gateway CPU per success | — | 3.3 ms | 3.3 ms | 14.0 ms | 29.5 ms |
| 200-tool catalog, c=8 | req/s | 1,645 | 253 | 262 | 123 | 37 |
| Idle RSS after start | | — | 11.2 MiB | — | 321 MiB | 480 MiB |

Reading and limits:

- On this host, under these configurations, Baton added the least latency
  and used the least CPU per request of the three gateways in every
  scenario, with Bifrost second and LiteLLM far behind. This is a
  mock-backed, single-host, one-core-per-gateway measurement; it is not an
  inference-throughput result and not a ranking of the products.
- Bifrost's default path runs tracing spans, Prometheus middleware and a
  per-request cost calculation (profile: ~8% of its CPU in
  `datasheet.CalculateCostBreakdown`); those are features, not
  misconfiguration, and they are part of what its deployment buys.
- Bifrost's published overhead (≈11–59 µs) is measured inside its request
  path; the figures above are end-to-end client-observed, including HTTP
  parsing on both sides, so they are not comparable to that claim.
- Streaming results are low-confidence: the upstream/load-generator core is
  saturated at ~1,000 streams/s, and Baton vs Baton-intel differed by
  20–30% in repeated A/B runs with no streaming-relevant config difference
  (open item; not claimed in either direction).
- Bifrost binary: 269 MB unstripped CGO build from source; not comparable to
  its release images. Baton static binary: 9.5 MB stripped.

## 3. Profiles and optimizations

| Path | Profile finding | Action | Before → after (interleaved A/B, same config) |
|---|---|---|---|
| 1 MiB request, served-name alias | 79% of CPU in `encoding/json` re-encoding message content (`BuildOpenAIChatBody`) | splice only the `model` member into the client bytes (`compat.PatchTopLevel`) | 92 → 353 req/s; p50 80 → 21 ms; 1 KiB unchanged within noise |
| 200-tool catalog request | 76% of CPU in request decode: a strict scan (`parser.Scanner`) plus a second `encoding/json` decode of the same bytes | **not changed**: merging the two passes touches the strict front door (duplicate-key, depth, UTF-8 rejection). Recorded as the next optimization candidate | — |
| 1 KiB c=32 | syscalls 17%, GC/malloc ~14%, JSON compaction ~5%; no single avoidable hot spot | none | — |

Profiles were taken from the production binary via the new opt-in
`BATON_PPROF_ADDR` listener (loopback only, off by default).

## 4. Large requests and catalogs

- 1 MiB aliased requests: fixed above.
- Tool-catalog selection on 200 tools costs no measurable extra over the
  transparent path (Baton 253 vs Baton-intel 262 req/s); the selector's
  cached index works. The cost of large catalogs is in request decoding
  (§3), not selection.

## 5. Cache experiments

Plan in `08_PRIORITY_ONE_STATUS_AND_AUTHORIZATION.md` §4. Nothing measured in
this phase (needs a GPU).

## 6. Local gates

| Gate | Result |
|---|---|
| `go build ./...`, `go vet ./...` | pass |
| `go mod tidy -diff`, `go mod verify` | no diff; all modules verified |
| Full `go test ./...` | all packages ok |
| Full `go test -race ./...` | see `evidence/race_full.txt` |
| Focused fuzz | `FuzzDoubleEscapeSafety` 60 s, `FuzzCoerceNeverReturnsInvalid` 45 s: no failures |
| Container | runtime image built from the repo Dockerfile's runtime stage with a locally built static binary (the build stage's `apk add` cannot reach Alpine mirrors from this sandbox, so the in-image build stage is **not** verified). Smoke in the container: healthz 200, readyz 200, models 200, chat 200, stream 200, missing auth 401, valid tool call 200, undeclared tool 502 `unknown_tool` with a `request_failed` record, malformed JSON 400, `docker stop` graceful exit 0 in 0.08 s |
| Release binary smoke | every benchmark and repro run used the production binary |
| Fault injection | repro502 S1–S3 (§ reliability report) |
| Performance regression certification | not run as a gated suite; the A/B above is the evidence for the one change |
