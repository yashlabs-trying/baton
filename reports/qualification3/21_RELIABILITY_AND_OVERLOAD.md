# Reliability and overload

## Local evidence

- Full test suite pass; 127 targeted tests pass; 0 fail; 6 environment skips.
- Race detector pass for compat, backend, reliability, gateway, controlplane.
- 1,184,626 fuzz executions; no failure.
- 605 conformance cases; 0 mismatch; 798 local provider cases; 0 fail.
- Overload at 10,000 rps for 5 s: unified 18,170 200 + 29,985 503; no unbounded
  queue; p99 shortens because rejected requests terminate early.
- Retry: bounded pre-header retry in one transport; no retry after delivery.
- Cancellation/context propagation tested in gateway/backend suites.

## Q2 reliability defects

- 4 raw gateway errors: 2 undeclared-tool rejections, 2 incomplete raw envelopes.
- These are protective or invalid-output detections, not silent corruption, but
  they are real task failures and remain unfixed.

## Soak/long-term

- No Q3 soak. Prior Phase 4/5 soak evidence exists but is older.
- Buffer ownership: request body lives through all pre-header attempts; release
  after final send. Streamed bodies are not pooled.
- Credential refresh concurrency tested; long-duration refresh not.

## Verdict

Local reliability is strong. Long-term soak and GPU/live fault injection remain
NOT TESTED.
