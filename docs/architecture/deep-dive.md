# Architecture deep dive

How Baton keeps per-request cost low while validating everything, with
references to the source. Function names are given rather than line numbers so
the references survive edits. Measurements quoted here come from the reports
named next to them; none of them is an inference-speed claim.

## 1. The hot path at a glance

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant A as admit()
    participant D as decode
    participant P as prepare()
    participant B as backend
    participant U as Upstream
    C->>A: POST /v1/chat/completions (headers only)
    A->>A: content type, auth, rate limit, memory admission, gate
    A->>D: read body (MaxBytesReader, charged to budget)
    D->>D: one strict scan + typed decode → AgentIR
    D->>P: model, limits, allowlist, schemas (cached), session
    P->>B: build upstream body (raw bytes / alias splice / rebuild)
    B->>U: pooled HTTP/1.1, httptrace dispatch tracking
    U-->>B: SSE chunks
    B-->>C: text deltas immediately
    B-->>P: tool-call fragments → buffer
    P->>P: parse + validate + commit
    P-->>C: tool calls as complete deltas, finish, [DONE]
```

## 2. Admission: reject before reading

`Gateway.admit` in [`internal/gateway/protocol_http.go`](../../internal/gateway/protocol_http.go)
runs in this order, and only the last step touches the body:

1. `Content-Type` must be JSON (415).
2. `Authenticator.Authenticate` ([`internal/security/security.go`](../../internal/security/security.go)):
   constant-time comparison against every configured token (no early exit, so
   timing does not reveal which token matched).
3. `Limiter.Allow`: a per-tenant token bucket under one mutex (429, `Retry-After: 1`).
4. Memory admission (`memAdmission.acquire`, [`internal/gateway/memadmit.go`](../../internal/gateway/memadmit.go)),
   when `server.memory_admission.budget_bytes` is set: reserves
   `Content-Length × cost_factor` **before** the body is read, in a bounded
   FIFO queue that lets small requests overtake a large head a bounded number
   of times (`max_bypass`). It runs before the concurrency gate, so requests
   waiting for memory never hold slots that small requests need.
5. `Gate.Acquire`: buffered channels for the global limit and per tenant,
   **non-blocking** — a full gate answers immediately (503 global, 429
   tenant) instead of queueing work the inference server cannot run anyway.
6. Body read through `http.MaxBytesReader` (413); bodies of unknown length are
   charged to the memory budget as they grow.

An over-limit request therefore costs a header parse and a few
compare-and-swap operations.

## 3. Decode: one strict pass

[`internal/protocol/openai_fastdecode.go`](../../internal/protocol/openai_fastdecode.go),
`DecodeOpenAIChatRequest`:

- `scanChatRequest` runs the strict scanner (`parser.Scanner`,
  [`internal/parser/jsonparse.go`](../../internal/parser/jsonparse.go)) once
  over the body. It rejects syntax errors, invalid UTF-8, duplicate keys at
  any depth, excessive depth, non-RFC-8259 numbers and trailing data, and in
  the same pass records the byte spans of large message contents and tool-call
  argument strings.
- The typed decoder (unknown fields rejected, types enforced) then runs over a
  *skeleton* with those large strings lifted out, and the strings are attached
  afterwards without a second generic scan. Message content keeps its exact
  raw literal. Differential tests compare every field with the former
  scan-then-decode path.
- The scanner is non-recursive (an explicit frame stack), so deeply nested
  input cannot exhaust the goroutine stack; depth is capped by
  `reliability.max_json_depth`.
- Inside strings it skips runs of plain bytes eight at a time with a SWAR word
  test (`plainRun`, [`internal/parser/swar.go`](../../internal/parser/swar.go)).
  A flagged word is re-examined byte by byte, so the result is exact.

The decoded request becomes AgentIR ([AgentIR spec](agent-ir.md)), the one
representation every front door (OpenAI, Anthropic Messages, Responses) maps to.

## 4. Prepare: cached schemas, explicit limits

`Gateway.prepare` resolves the model name (`resolveModel`), enforces
`max_tools` and `max_tool_schema_bytes`, checks tool allowlists
(`security.CheckToolAllowlist` — a disallowed declared tool fails the request;
tools are never silently removed), and compiles tool schemas through
`reliability.SchemaCache` ([`internal/reliability/schemacache.go`](../../internal/reliability/schemacache.go)).
The cache is per tenant and bounded by entries and bytes, so an agent that
resends the same 100-tool catalog on every turn compiles it once.

## 5. Upstream body: forward the client's bytes when possible

`OpenAIBackend.buildChatBody` in [`internal/backend/openai.go`](../../internal/backend/openai.go)
chooses the cheapest correct body:

1. **Raw bytes** (`ForwardsRawBody`): the client named exactly the served model
   and the stream mode matches — the validated client bytes go upstream unchanged.
2. **Alias splice**: only the model name differs — `compat.PatchTopLevel`
   ([`internal/compat/jsonscan.go`](../../internal/compat/jsonscan.go))
   rewrites that one top-level member and copies every other byte. Profiling
   showed 79% of CPU on 1 MiB aliased requests in `encoding/json`
   re-encoding message content; the splice took that case from 92 to 353
   req/s, p50 80 → 21 ms (gateway-only, mock upstream;
   `reports/ascension/05_PERFORMANCE_AND_COMPUTATIONAL_EFFICIENCY.md`).
3. **Rebuild** (`protocol.BuildOpenAIChatBody`) for anything else — a
   different protocol front door, the raw path, or an opt-in transform.

With cache isolation on, `chatBody` appends `cache_salt` as the last
top-level member, so the bytes the model sees are unchanged.

## 6. Transport: know whether a request was dispatched

[`internal/backend/transport.go`](../../internal/backend/transport.go):

- One shared `http.Transport` with keep-alive pooling. `idle_conn_timeout`
  defaults to 4 s for self-hosted upstreams, below uvicorn's 5 s keep-alive,
  which removes the race where Baton reuses a connection the server is
  closing (R-4 reproduction: 23/960 failures at a 90 s pool, 0/960 at 4 s;
  `reports/release-candidate/REGRESSION_RESULTS.md`).
- `postOnce` attaches an `httptrace.ClientTrace` (`attemptTrace`): got
  connection (new or reused, idle age), request written, first response byte.
  `attemptTrace.dispatch` turns that into `not_dispatched`,
  `dispatched_unknown` or `response_started`, returned to clients in `X-Baton-Dispatch` and logged in
  `request_failed`. Retries (`backend.max_retries`, off by default) are only
  allowed for requests that provably never reached the upstream, unless
  `retry_unknown_dispatch` is set.
- Request contexts are tied to the client connection and deadlines, so a
  disconnect cancels the upstream request and the engine stops generating.

## 7. Streaming and the tool-call transaction

`Gateway.handleStreaming` ([`internal/gateway/stream.go`](../../internal/gateway/stream.go)):

- Text deltas are encoded and flushed as they arrive (`sink.emitText`).
- Tool-call deltas go into a bounded `callBuffer` (`max_tool_calls`,
  `max_buffer_bytes`). Nothing from them is written to the client yet.
- At the upstream finish, `reliability.ValidateCalls`
  ([`internal/reliability/validate.go`](../../internal/reliability/validate.go))
  parses each call strictly, validates it against the compiled schema, and
  applies only recorded, re-validated structural repairs.
- `reliability.Transaction` ([`internal/reliability/transaction.go`](../../internal/reliability/transaction.go))
  enforces ordering: `Commit` precedes the first tool byte; `MayRegenerate` is
  false once anything was delivered.
- Invalid output goes through `deliverableInvalid` / `noteInvalidOutput`
  ([`internal/gateway/invalidoutput.go`](../../internal/gateway/invalidoutput.go)):
  deliver with headers, reject (422), or regenerate.
- On the raw path, `parser.HermesParser` ([`internal/parser/hermes.go`](../../internal/parser/hermes.go))
  extracts `<tool_call>` blocks with a byte-level state machine that accepts
  any fragmentation; a closing tag inside a JSON string cannot end a block.

Measured cost of buffering: in `strict` mode text is not delayed; in
`strict_full` (whole turn buffered) first visible content waits for
validation ([streaming spec](streaming.md#7-buffering-cost-measured)).

## 8. Memory

- Request bodies are read once and kept as one slice; the decoder references
  large strings in place rather than copying them.
- Every buffer has a cap: body (`max_body_bytes`), tool-call bytes
  (`max_buffer_bytes`), non-streaming upstream body (`max_response_bytes`),
  SSE event size, compiled-schema cache, repeated-call table (65,536 keys),
  budget sessions (`max_tracked_sessions`).
- Optional admission budgets bound memory across requests:
  `max_inflight_body_bytes` (raw body bytes) and `memory_admission`
  (estimated working memory, with a queue).
- Measured: 11 MiB idle RSS with a mock upstream; 20–27 MiB under live load at
  1–32 concurrent streams on the qualification pod
  (`reports/final-qualification/COMPETITIVE_BENCHMARK.md`).

## 9. Concurrency and shutdown

- One goroutine per connection (Go's `net/http`); no worker pools to size.
- Shared state is small and lock-protected: limiter buckets, gate channels,
  schema cache, session tables, metrics.
- On SIGTERM/SIGINT ([`cmd/gateway/main.go`](../../cmd/gateway/main.go)) the
  gateway marks itself draining (`/readyz` → 503), stops accepting
  connections and waits up to `server.shutdown_timeout` for in-flight
  requests. A restart was ready 36 ms after launch in the live stress test
  (`reports/final-qualification/RELIABILITY_RESULTS.md`).

## 10. Stable versus experimental code

Experimental engines are separate packages entered through one check each,
and they are not constructed unless configured:

| Package | Feature | Entry |
|---|---|---|
| `internal/toolselect` | large tool-catalog selection | `internal/gateway/toolcatalog.go` |
| `internal/schemaintel` | model-aware schema transforms | `internal/gateway/schemaintel.go` |
| `internal/compat` (providers, routes) | hosted-provider engine | `cmd/gateway/main.go` `buildBackends` |
| `internal/reliability/doubleescape.go` | `write_file` escape repair | `reliability.ValidateCalls` policy |
| `internal/backend/transport.go` replay | stale-connection replay | `connection_replay.mode` |

With them off, the request path is the one described above. See
[experimental features](../reference/experimental-features.md).
