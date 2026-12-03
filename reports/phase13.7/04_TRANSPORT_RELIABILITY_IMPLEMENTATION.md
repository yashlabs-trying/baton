# 04 Transport reliability implementation

Commit `fdf8784`. It keeps one transport and adds no new networking stack.

**Dispatch classification.** Each attempt installs three `httptrace` hooks: `GotConn`, `WroteRequest` and `GotFirstResponseByte`. A failure is classified as one of:
- `not_dispatched`: dial failure, or nothing or only part of the request written;
- `dispatched_unknown`: the full request was written and no response byte arrived;
- `response_started`.

The status travels in `backend.Error.Dispatch` and the `X-Baton-Dispatch` response header.

**Stale-connection replay.** A request is replayed once, immediately, on another connection, but only when all of the following hold:
- the failure is `dispatched_unknown`;
- the connection was reused;
- the error is a close (EOF, reset or broken pipe);
- the close arrived within `connection_replay.window` (default 1 s) of the write.

This is the narrow case Go itself replays for idempotent requests. A close later than the window means the upstream may have been generating, so there is no replay. Config: `backend.connection_replay: {mode: stale_only|off, max: 1..3, window}`.

**Safer generic retries.** `max_retries` no longer repeats `dispatched_unknown` failures: response-header timeouts, late closes and malformed responses. Before this change those re-ran inference. Opt back in with `backend.retry_unknown_dispatch: true`.

**One shared budget.** Physical attempts are at most 1 + max(max_retries, replay max). Each attempt increments `X-Baton-Physical-Attempts`, and replays are counted in `baton_transport_replays_total`.

**Prevention.** `backend.idle_conn_timeout` is now configurable (default 90 s). `configs/baton.yaml` sets 4 s for vLLM; it must stay below the upstream keep-alive minus the round trip.

**Diagnostics.** `telemetry.transport_trace` (off by default) logs one record per physical attempt:
- attempt number, replay flag, reuse and idle age;
- connection, write and first-byte timings;
- status, dispatch status and error class.

Records contain no URL, request content or credentials.

**Unchanged:**
- Streaming never retries after the first client byte.
- Partial streams are never concatenated.
- Tool actions are never replayed; Baton does not execute tools.

**Tests:** `internal/backend/phase137_transport_test.go` (7 tests) and `internal/controlplane/phase137_transport_config_test.go`. They pass with `-race`.
