# Cache and backend awareness

- Every arm preserved the native vLLM prefix: 1,187-1,193 queried tokens, 1,184 cache-hit tokens on the repeated request.
- Latency in the measured cache cell: Direct cold/warm **2,341/537 ms**; LiteLLM **3,913/2,216 ms**; Baton **5,378/920 ms**. Baton's warm path was faster than LiteLLM but slower than Direct; its cold path was slowest.
- Earlier 2,730-token probe: Direct 5,597→643 ms; Baton 1,823→274 ms; usage objects reported cached_tokens=0, so the vLLM metrics deltas are the actual evidence.
- vLLM `/metrics` exposed running/waiting and prefix-cache counters. Single-backend behavior only.
- Phase 13.5 backend telemetry/expected-completion routing was **NOT TESTED live**. A single backend cannot establish multi-replica routing superiority. No claim is made.
