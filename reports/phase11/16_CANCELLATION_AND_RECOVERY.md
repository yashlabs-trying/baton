# Cancellation and recovery

Path verified: client disconnect → Go server cancels the request context once the body is consumed → admission context (derived) → `Transport.Post` request context → upstream connection closed → vLLM `@with_cancellation` aborts generation (from source).

| Path | n | p50 release | max release | retries after cancel |
|---|---:|---:|---:|---:|
| non-streaming | 20 | 147.5 µs | 680.2 µs | 0 |
| streaming | 20 | 116.7 µs | 333.4 µs | 0 |

(local loopback, upstream that parses the body like a real engine; `evidence/cancellation_samples.jsonl`). A gateway-side close is not proof the engine freed its KV; that needs engine metrics (H in GPU plan).

Methodology note: a first version of the test used an upstream that never read the request body and appeared to show the non-streaming path holding the upstream open. Go's server (like ASGI servers) only observes a disconnect after the body is consumed; with a realistic upstream the release is immediate. No code change was needed.

Recovery changes: one retry layer; pool failover inside that single budget; cooldown on overload.
