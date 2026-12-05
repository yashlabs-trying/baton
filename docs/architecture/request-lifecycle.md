# Request lifecycle

What happens to one `POST /v1/chat/completions`, and what the client sees at
each point it can fail. Source references are in the [deep dive](deep-dive.md).

```mermaid
flowchart TD
    A[Request headers arrive] --> B{JSON content type?}
    B -- no --> E415[415 unsupported_media_type]
    B -- yes --> C{Valid bearer token?}
    C -- no --> E401[401 invalid_api_key]
    C -- yes --> D{Tenant rate limit}
    D -- exceeded --> E429a[429 rate_limit_exceeded]
    D -- ok --> M{Memory admission<br/>if configured}
    M -- budget exhausted --> E503a[503 overloaded]
    M -- ok --> G{Concurrency gate}
    G -- tenant full --> E429b[429 concurrency_limit_exceeded]
    G -- gateway full --> E503b[503 overloaded]
    G -- ok --> R[Read body ≤ max_body_bytes]
    R -- too large --> E413[413 request_too_large]
    R --> DEC[Strict decode → AgentIR]
    DEC -- malformed / duplicate key / unknown field --> E400[400 invalid_request]
    DEC -- unsupported feature --> E422c[422 unsupported_capability]
    DEC --> PREP[Resolve model · limits · allowlist · compile schemas · session]
    PREP -- bad model / schema / too many tools --> E400b[400]
    PREP -- tool not allowed --> E403[403 tool_not_allowed]
    PREP --> UP[Send upstream]
    UP -- unreachable / reset before response --> E502[502 + X-Baton-Dispatch]
    UP -- deadline --> E504[504 timeout]
    UP -- upstream 429/5xx --> PASS[status passed through]
    UP --> S[Stream text · buffer tool calls]
    S --> V{Calls valid?}
    V -- yes --> OK[200: calls released, finish, DONE]
    V -- no --> POL{invalid_output}
    POL -- deliver --> OK2[200 + X-Baton-Invalid-Output: delivered]
    POL -- reject --> E422[422 + per-call details]
    POL -- regenerate --> UP
```

## 1. Admission

Before the body is read: content type, authentication, the tenant's rate
limit, optional memory admission, then the global and per-tenant concurrency
gates. The gates do not queue: a full gate answers immediately (429 for the
tenant's share, 503 when the gateway is full), with `Retry-After: 1`. Each
admitted request gets a request id (`X-Request-Id`, also used in logs) and
W3C trace context.

## 2. Decode

The body is read through a size limit and decoded once by the strict scanner
and typed decoder into AgentIR. Rejected: malformed JSON, duplicate keys at
any depth, invalid UTF-8 and numbers, unknown top-level fields (unless listed
in `security.allowed_unknown_fields`). Unsupported semantics such as `n > 1`
return 422 `unsupported_capability` instead of being ignored.

## 3. Prepare

- The requested model must be one of the [served names](../configuration/upstreams.md#model-names-clients-may-send).
- Tool count and schema size limits apply; tool schemas are compiled (cached
  per tenant) and invalid schemas are rejected with 400 `invalid_tool_schema`.
- Declared tools must pass the token's and the gateway's allowlists (403).
- A session id is resolved (header, metadata, or inferred if enabled), and
  optional session budgets are checked.
- The execution path is chosen: `native` or `raw` ([execution paths](../configuration/upstreams.md#execution-paths)).

## 4. Upstream call

The upstream body is the client's own bytes when possible, otherwise a
minimal splice or a rebuild. The pooled transport records whether the request
was dispatched. Before any response byte reaches the client:

- connection failures → 502 with `X-Baton-Dispatch` (`not_dispatched` means
  it is safe to retry);
- deadlines (`server.request_timeout`, `backend.timeout`) → 504;
- upstream 429/500/503/504 → passed through with the upstream's class;
- optional pre-header retries (`backend.max_retries`, off by default) happen
  only here, only for requests that did not reach the model.

## 5. Response

- **Text** is forwarded as it arrives (`reliability.mode: strict`).
- **Tool calls** are buffered until the upstream finishes, then parsed,
  validated against the request's schemas, structurally repaired only where
  the repair is recorded and re-validated, committed, and released as
  complete deltas.
- **Invalid calls** follow `reliability.invalid_output`
  ([policy table](../configuration/reference.md#reliabilityinvalid_output)).
- **Streams** end with `data: [DONE]`. A failure after the first byte is sent
  as a typed SSE error event, and the turn is marked `uncertain_delivery`:
  no retry, no regeneration.
- **Non-streaming** responses carry `X-Baton-Attempts`,
  `X-Baton-Physical-Attempts` and, when repairs ran, `X-Baton-Repairs`.

## 6. Completion and cleanup

Gate slots and memory reservations are released, metrics are recorded
(request, latency, TTFT, tool calls, violations), and only failures are
logged (`request_failed` for 5xx, `model_output_invalid` for invalid output).
If the client disconnects at any point, the upstream request is cancelled.

## Shutdown

On SIGTERM or SIGINT: `/readyz` returns 503 `draining`, new connections are
refused, in-flight requests get up to `server.shutdown_timeout` (15 s) to
finish, then the process exits.
