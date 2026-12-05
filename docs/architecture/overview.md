# Baton Architecture (Phase 2-6)

Status: Phase 2-6 implemented and locally validated. Single-process modular monolith in Go.
Scope: OpenAI Chat Completions, OpenAI Responses (stateless subset), Anthropic Messages,
SGLang/OpenAI-compatible backends, pinned Qwen2.5 profiles plus native-only Llama,
native vLLM and gateway-owned raw generation, strict transactional tool-call delivery.

## 1. Why this shape

An inference gateway for agents must be correct about delivery, not clever about
generation. The engine already owns batching, kernels, tokenization, and most
model-specific syntax. Baton owns:

1. a canonical request representation (AgentIR),
2. one validated delivery contract for tool calls,
3. bounded, evidence-producing repair and recovery,
4. session-scoped observability,
5. tenant and resource boundaries.

Phase 1 deliberately avoids Kubernetes, Redis, multi-replica scheduling, and a
frontend. Those are Phase 4/6 concerns and would add failure modes before the
protocol contract is proven.

## 2. Component map

```
cmd/gateway              process wiring, HTTP server, signals
cmd/gatewayctl           render/validate/parse/configcheck/profile tools
internal/protocol        AgentIR, OpenAI chat, Anthropic Messages, Responses wire types, SSE
internal/model           profile registry, pinned template, Python-compatible JSON writer
internal/parser          incremental JSON scanner, Hermes block parser, repair, strict decoder
internal/schema          JSON Schema subset compiler and validator
internal/reliability     schema validation, R0-R2, transaction lifecycle,
                         bounded session budgets, failure taxonomy
internal/backend         capability-aware interface, OpenAI-compatible HTTP/SSE client
internal/gateway         HTTP surfaces (Chat/Anthropic/Responses), stream encoders,
                         assembly, recovery ladder, sessions
internal/session         (implemented in storage) session/turn/tool-call persistence
internal/storage         in-memory repeat counters, optional JSONL journal, signals
internal/security        auth, rate limit, concurrency gate, allowlists, redaction
internal/telemetry       Prometheus text, W3C trace context, OTLP/HTTP JSON spans
internal/controlplane    YAML config load/startup validation
benchmarks/batonbench    independent comparative qualification kit (stdlib Python)
profiles/*               pinned model/backend/agent/policy manifests
```

Modules are created only where Phase 1 has working code. Future subsystems
(scheduler, optimization, cache intelligence) are documented in the differentiation
matrix but not stubbed with empty packages.

## 3. Request flow

### 3.1 Admission

1. Assign/propagate request ID and W3C traceparent.
2. Authenticate bearer token in constant time against configured tokens.
3. Apply per-tenant token-bucket rate limit and global/per-tenant concurrency gate.
4. Enforce `server.max_body_bytes` with `http.MaxBytesReader`.
5. Decode the OpenAI request with unknown fields rejected.
6. Translate to AgentIR; unsupported semantics return typed capability errors.
7. Enforce tool count, schema size, model alias, and tool allowlist.
8. Resolve an explicit session ID or a conservative inferred hash (labeled inferred).

### 3.2 Execution-path selection

Capabilities are declared by the backend, not assumed:

- `execution=native`: tools require `native_tool_parsing`.
- `execution=raw`: requires `raw_completion` and a pinned renderer.
- `execution=auto`: native when no tools or native parsing is available; otherwise
  raw if available; otherwise a typed capability error.

There is no silent fallback that changes tool semantics.

### 3.3 Native path (vLLM)

1. AgentIR is rendered to OpenAI wire messages by the backend adapter.
2. vLLM owns chat-template rendering and native tool parsing.
3. Backend SSE chunks are decoded into canonical events.
4. Text is streamed immediately in `strict` mode, or buffered in `strict_full`.
5. Tool-call name/ID/argument deltas are **always buffered**; nothing is forwarded
   before validation.
6. At backend finish, every call is parsed strictly, validated against the request's
   tool schema, optionally repaired at R1/R2, and then committed atomically.
7. If invalid and nothing has been delivered, a bounded R3/R4 regeneration may run.
   Delivery of text or any tool call forbids regeneration.

### 3.4 Raw path (llama.cpp / backends without a trusted parser)

1. Baton renders the pinned Qwen2.5 ChatML template byte-for-byte and calls
   `/v1/completions`.
2. The Hermes parser consumes raw text with a byte-level state machine.
3. Text outside tool blocks streams; tool blocks are buffered and validated exactly
   as in the native path.
4. The template renderer is the only renderer on this path; the native path never
   invokes it. Template digest is verified at profile load.

### 3.5 Transaction lifecycle

```
idle -> generating -> buffering -> validating -> commit_ready -> committed -> delivered
                                   \-> failed
                                   \-> uncertain_delivery
```

Rules enforced in code:

- `MayRegenerate()` is false after any text/tool byte is delivered, after commit, or
  after an uncertain delivery.
- `Commit` precedes the first tool-call byte.
- Backend failure after delivery marks `uncertain_delivery`; no retry or regeneration.
- If failure happens before any delivery, the client gets a typed HTTP 502 with
  machine-readable schema evidence.

## 4. Validation and repair

- Duplicate JSON keys are rejected at every depth; `last-wins` is never used.
- Depth, call count, per-call bytes, and total buffer bytes are capped.
- Numbers follow RFC 8259 (no `NaN`, `Infinity`, leading zeros).
- UTF-8 is validated incrementally, including split runes.
- Schema validation covers `type`, `properties`, `required`, `additionalProperties`,
  `items`, `enum`, `const`, numeric/length bounds, `pattern`, array bounds/unique,
  `anyOf/oneOf/allOf/not`, and local `$ref`.
- Unknown assertion keywords compile with warnings rather than being silently treated
  as enforced. Supported assertions are listed in the compiler.
- R1 repairs are structural only and revalidated: BOM strip, outer whitespace, escaping
  raw control characters inside strings, trailing-comma removal, and closing unclosed
  containers at EOF when no partial token is pending. Every repair is recorded.
- R2 alternatives: one unambiguous decode of double-encoded arguments, and the
  documented `parameters` synonym handled by the parser.
- No type coercion by default. The flag exists but is a no-op in Phase 1.

## 5. Backends

`backend.Backend` exposes:

- `Chat` (non-streaming),
- `ChatStream` (canonical events),
- `RawCompletionStream`,
- `Health`,
- declared capabilities.

The Phase 1 implementation is an OpenAI-compatible HTTP client used for vLLM and
llama.cpp-server. It propagates context cancellation through the HTTP request,
bounds response/event sizes, and maps upstream status/error payloads to typed errors.

The gateway runs independently of the GPU server and requires no shared memory.

## 6. Sessions and storage

Session state is in memory. The only value read back at runtime is the count of
identical tool calls per (scoped session, tool name, argument SHA-256), held in an
LRU table bounded to 65,536 keys. Optionally, `sessions.journal_path` appends one
JSONL record per turn (mode 0600):

- session id (tenant-scoped HMAC or inferred flag), tenant, request id, model,
- counts, finish reason, latency, prompt HMAC, recovery class, failure code,
- tool calls (name + SHA-256 of validated arguments, validity/repair flags),
- signals raised on that turn.

Raw prompts and raw tool arguments are not persisted by default. A configuration
that asks for prompt persistence is rejected rather than half-implemented.

Repeated identical tool calls produce a signal from the third observation. Signals
are metrics/log outputs and never rewrite a call. If `budgets.max_repeated_calls` is
configured, the session's highest repeat count is fed to the budget tracker, which
then rejects later requests in that session with `session_repeat_budget_exhausted`.
Evicted keys restart their count, so at extreme key cardinality detection
under-counts (fails open) rather than over-blocking.

## 7. Observability

- Prometheus text exposition: request/error/tool/schema/repair/recovery counters,
  latency histograms, TTFT, pre/post-backend processing, token counts.
- W3C `traceparent` propagation and OTLP/HTTP JSON span export when configured.
- Structured JSON logs with request/session IDs and redacted secrets.
- Measurements distinguish observed values (e.g., backend-reported cached tokens) from
  estimates; cache residency is not claimed without backend KV events.

## 8. Security boundaries

- Client identity is a tenant-scoped bearer token; tokens are compared in constant time.
- Global and per-tenant concurrency, plus token-bucket rate limiting.
- Tool allowlists deny the request; they never silently remove tools.
- Backend destinations are operator-configured and optionally host-allowlisted.
- Model output, tool results, and incoming messages are treated as untrusted bytes.
- Parser and buffer limits are enforced before schema compilation/validation.
- Secrets are redacted from error/log strings.

Baton is not a sandbox for tool execution. It cannot make an external executor
idempotent, and it does not claim exactly-once side effects.

## 9. Explicit non-goals

- Stateful Responses objects, hosted tools, Anthropic thinking signatures, token counting.
- Multi-replica scheduling, KV-cache-aware routing, admission queues.
- Adaptive policy search or self-modifying configuration.
- Token exact context accounting (no tokenizer integration on the raw path).
- Multimodal rendering on the raw path.
- Claiming semantic correctness of a schema-valid tool call.


