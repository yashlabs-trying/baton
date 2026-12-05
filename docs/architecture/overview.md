# Architecture overview

Baton is a single-process Go program between agent clients and an
OpenAI-compatible inference server. This page describes its components and the
rules they enforce. The path of one request is in
[request lifecycle](request-lifecycle.md); performance-relevant implementation
details, with source references, are in the [deep dive](deep-dive.md).

## Why this shape

An inference gateway for agents must be correct about delivery, not clever
about generation. The inference engine already owns batching, kernels,
tokenization and most model-specific syntax. Baton owns:

1. one canonical request representation (AgentIR) for every client protocol,
2. one validated delivery contract for tool calls,
3. bounded, recorded repair and recovery,
4. tenant and resource boundaries,
5. failure semantics a client can act on, and observability that never records content.

It is one binary with one configuration file and one third-party module
(`gopkg.in/yaml.v3`). There is no database, queue or sidecar; state is in
memory and bounded ([ADR 0001](adr/0001-modular-monolith.md)).

## Component map

```mermaid
flowchart LR
    subgraph cmd
        GW["cmd/gateway<br/>process, HTTP server, signals"]
        CTL["cmd/gatewayctl<br/>batonctl tools"]
    end
    subgraph internal
        CP["controlplane<br/>config load and validation"]
        G["gateway<br/>HTTP surfaces, admission, streaming, commit"]
        P["protocol<br/>AgentIR, OpenAI / Anthropic / Responses wire types, SSE"]
        PA["parser<br/>JSON scanner, Hermes parser, repair"]
        S["schema<br/>JSON Schema compiler and validator"]
        R["reliability<br/>validation, transaction, budgets, repairs"]
        B["backend<br/>transport, OpenAI-compatible client, replica pool"]
        SEC["security<br/>auth, rate limit, gates, allowlists, redaction"]
        T["telemetry<br/>metrics, trace context"]
        M["model<br/>profiles, pinned renderer"]
        X["compat · toolselect · schemaintel<br/>experimental engines"]
    end
    GW --> CP & G
    G --> P & R & B & SEC & T & M
    R --> PA & S
    G -.-> X
```

| Package | Responsibility |
|---|---|
| `cmd/gateway` | wiring, HTTP server, TLS, SIGTERM drain, optional pprof |
| `cmd/gatewayctl` | `batonctl`: `configcheck`, `render`, `validate`, `profiles`, `version` |
| `internal/controlplane` | YAML loading with unknown keys rejected; startup validation of every cross-field rule |
| `internal/gateway` | `/v1/*` handlers, admission, execution-path choice, stream assembly, commit, invalid-output policy, recovery ladder |
| `internal/protocol` | AgentIR; strict single-pass decoders for client requests; response and SSE encoders |
| `internal/parser` | incremental JSON scanner, Hermes tool-block parser, structural repair |
| `internal/schema` | JSON Schema subset compiler and validator |
| `internal/reliability` | tool-call validation, transaction state machine, schema cache, session budgets, opt-in repairs and coercion |
| `internal/backend` | pooled HTTP transport with dispatch tracing, OpenAI-compatible client, replica routing |
| `internal/security` | bearer auth, token-bucket limiter, global and per-tenant gates, allowlists, URL validation, redaction |
| `internal/telemetry` | Prometheus text exposition, W3C trace context, OTLP/HTTP JSON spans |
| `internal/storage` | in-memory repeated-call counters, optional JSONL journal |
| `internal/model` | model profiles, pinned chat-template renderer for the raw path |
| `internal/compat`, `toolselect`, `schemaintel`, `affinity` | hosted-provider engine, tool-catalog selection, schema transforms, replica placement (experimental or optional) |

## Design rules enforced in code

**Admission before work.** Authentication, rate limiting, memory admission and
the concurrency gate run before the request body is read. Over-limit requests
cost almost nothing.

**One strict decode.** The request body is scanned once: duplicate keys at any
depth, invalid UTF-8 and non-RFC-8259 numbers are rejected, and unknown fields
are rejected unless allowlisted. Unsupported semantics (`n > 1`, stateful
Responses features) return typed capability errors rather than being ignored.

**Declared capabilities, no silent fallback.** Whether the upstream parses
tool calls (`native`) or Baton renders the template and parses them (`raw`)
follows from declared capabilities. There is no fallback that changes tool
semantics ([upstreams](../configuration/upstreams.md#execution-paths)).

**Tool calls are a transaction.** Text streams through. Tool-call fragments are
buffered, parsed, validated against the request's schemas, then committed and
released as a unit ([ADR 0002](adr/0002-transactional-commit.md)). The state
machine is `idle → generating → buffering → validating → commit_ready →
committed → delivered`, with `failed` and `uncertain_delivery` branches:

- commit precedes the first tool-call byte;
- regeneration is impossible after any text or tool byte was delivered;
- an upstream failure after delivery marks the turn `uncertain_delivery`, with
  no retry and no regeneration.

**Explicit invalid-output policy.** An invalid model call is delivered
unchanged with diagnostic headers (default), rejected with 422, or regenerated
within a bound, as configured. Calls that break the credential's allowlist or
the client's own contract are never delivered.

**Bounded everything.** Body size, buffered tool bytes, calls per response,
JSON depth, declared tools, schema size, compiled-schema cache, tracked
sessions and queue lengths all have limits, and each limit has a typed error.

**No content in telemetry.** Logs and metrics carry ids, codes, counts, sizes
and hashes. Prompts, completions and tool arguments are never logged, and
`allow_prompt_persistence: true` is rejected.

## Validation and repair

- Duplicate JSON keys are rejected at every depth; "last wins" is never used.
- Numbers follow RFC 8259 (no `NaN`, `Infinity` or leading zeros); UTF-8 is
  validated incrementally, including runes split across chunks.
- Schema validation covers `type`, `properties`, `required`,
  `additionalProperties`, `items`, `enum`, `const`, numeric and length bounds,
  `pattern`, array bounds and uniqueness, `anyOf`/`oneOf`/`allOf`/`not`, and
  local `$ref`. Unknown assertion keywords compile with a warning instead of
  being treated as enforced.
- Structural repairs (R1) are recorded and re-validated: BOM strip, outer
  whitespace, escaping raw control characters inside strings, trailing-comma
  removal, and closing containers truncated at end of input when no partial
  token is pending. Baton never guesses paths, commands, destinations or
  missing required arguments, and never substitutes a tool.
- Type coercion (`"10"` → `10`) and the `write_file` escape repair exist but
  are off by default ([agent optimizations](agent-optimizations.md)).

Details: [parser](parser.md) · [streaming and recovery ladder](streaming.md).

## Backends

`backend.Backend` exposes non-streaming chat, streaming chat as canonical
events, raw completion streaming for the raw path, health, and declared
capabilities. The implementation is an OpenAI-compatible HTTP client used for
vLLM, SGLang, llama.cpp server and other compatible servers. It propagates
cancellation, bounds response and event sizes, and maps upstream failures to
typed errors that record whether the request was dispatched.

A replica pool chooses among identical servers; it never changes what runs.

## Sessions and storage

Session state is in memory. The only value read back at runtime is the count
of identical tool calls per (session, tool name, argument SHA-256), held in an
LRU table bounded to 65,536 keys. Optional session budgets are bounded
separately (`max_tracked_sessions`, idle TTL). Optionally,
`sessions.journal_path` appends one JSONL record per turn (file mode 0600):
session id (tenant-scoped HMAC), tenant, request id, model, counts, finish
reason, latency, prompt HMAC, recovery class, failure code, and per tool call
the name and SHA-256 of the validated arguments. No raw prompt or argument is
written. Rotate the journal externally.

Repeated identical tool calls raise a signal from the third occurrence.
Signals are metrics and log outputs; they never rewrite a call. With
`budgets.max_repeated_calls`, later requests in that session are rejected.

## Observability

- Prometheus text at `/metrics`: requests, errors, invalid output, tool calls,
  schema violations, repairs, recovery, latency histograms (TTFT, gateway
  pre/post-backend work, upstream time), admission and cache counters
  ([metrics reference](../reference/metrics.md)).
- Structured JSON logs: startup, shutdown, one `request_failed` record per 5xx,
  one `model_output_invalid` record per invalid output, and with
  `transport_trace` one record per upstream attempt.
- W3C `traceparent` propagation and optional OTLP/HTTP JSON span export.
- Observed values (backend-reported cached tokens) are kept apart from
  estimates; cache residency is never claimed without backend evidence.

## Security boundaries

Summarized in [security](../security.md); the full analysis is the
[threat model](threat-model.md). Baton is not a sandbox for tool execution,
cannot make an external executor idempotent, and does not claim exactly-once
side effects.

## Non-goals

- Running or optimizing models; kernel, batching or KV-cache work.
- Stateful Responses objects, hosted tools, Anthropic thinking signatures and token counting.
- Token-exact context accounting (no tokenizer in the hot path).
- Multimodal rendering on the raw path.
- Claiming that a schema-valid tool call is semantically correct.
- LLM calls inside the gateway hot path ([ADR 0006](adr/0006-no-llm-hot-path.md)).
