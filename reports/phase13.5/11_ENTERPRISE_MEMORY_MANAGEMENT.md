# Enterprise memory management

Memory a request actually allocates (in-process handler, Phase 13 candidate, median bytes per request; the body
itself is included):

| request body | allocated per request | multiple of body |
|---|---:|---:|
| 1KiB | 0.03 MB | 31.3x |
| 100KiB | 0.60 MB | 5.8x |
| 1MiB | 3.65 MB | 3.5x |
| 8MiB | 27.40 MB | 3.3x |

Lifecycle: the body buffer lives for the whole request (it is forwarded raw); the IR holds unquoted strings
(about 1.2x the content); the skeleton, scanner keys and compiled-schema lookups are small and short-lived;
streaming responses are relayed incrementally. Peak RSS also includes GC headroom (GOGC=100), so the observed
process multiple under load is about 3-4x the bodies in flight (Phase 13 report 10).

Mechanism (commit 006eaba, opt-in `server.memory_admission`): charges body x cost_factor (default 4, from the
multiples above), reserved from Content-Length before any byte is read and before the concurrency gate; queues FIFO
for at most max_wait (2 s) with at most max_waiters (128), then refuses with 503; bodies up to 64 KiB are never
charged or delayed; unknown-length bodies are charged as they grow without waiting. Cancellation and timeout leave
no reservation (race-tested). Exposed: `X-Baton-Admission-Wait-Ms`, `baton_memory_admission_wait_ms`,
`baton_memory_admission_rejected_total`. Overhead when disabled: one nil check.
