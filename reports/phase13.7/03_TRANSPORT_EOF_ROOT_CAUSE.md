# 03 Transport EOF root cause

**Verdict:** the upstream closed a reused keep-alive connection while a request was being written on it. vLLM runs on uvicorn, which closes idle connections after 5 s by default, and the WAN `ssh -L` tunnel delays the close notification. Go does not replay a non-idempotent POST that was already written, so Baton returned `502 Post "[upstream]": EOF`.

The same race hit Direct, where the OpenAI SDK reports it as `APIConnectionError`. In the measured configuration Baton had no layer that retried: `max_retries` was 0, and the gateway's attempt loop runs only when regeneration is enabled.

- **Mechanism:** CONFIRMED by reproduction.
- **Attribution of the seven 13.6 events:** STRONG EVIDENCE. Field logs that would pin each event are missing (report 01).

## Field evidence (13.6)

- **Locations:**
  - Baton-MASI fresh: c01 (call 5), r03 (call 1).
  - Baton-off fresh: c01 (call 5), c09 (call 3), d06 (call 1), t01 (call 2).
  - Historical: Baton-MASI q2_create_014; Baton-off q2_create_013 and q2_create_025.
  - Direct historical had 2 `APIConnectionError`s (q2_create_021 and q2_create_025).
- **Speed:** every failure returned quickly. Tasks d06 and r03 failed in 176 and 227 ms of total task time, so these were not timeouts.
- **Rates:** Direct 2/135 calls vs Baton 9/254 calls, Fisher exact p = 0.34. The difference is not statistically significant.
- **Topology:** the GPU's vLLM sat behind `ssh -L 18000:127.0.0.1:8000` over the WAN. The same tunnel showed 13–34 s stalls for short completions in every arm.

## Source analysis (go1.24.7 and go1.27.0, identical code paths)

`persistConn.shouldRetryRequest` replays only in two cases:
- nothing was written and the body can be rewound; or
- the request is replayable, meaning an idempotent method or an `Idempotency-Key` header.

A POST that was written and then received EOF on a reused connection surfaces as `Post "url": EOF`. A fresh connection that closes yields the same string, so the message alone cannot tell the two apart. Dispatch status, which Baton now records (report 04), can.

## Reproduction on a real stack

Rig: uvicorn 0.55 (h11) upstream, behind an OpenSSH 9.6 `ssh -L` tunnel, with WAN delay injected by an ssh ProxyCommand. Tools are in `tools/phase13_7/transport/`.

| Run | Client | Failures | Error string |
|---|---|---:|---|
| keep-alive 1.0 s, 40 ms delay, 150 req | Direct (OpenAI SDK, max_retries=0) | 13 | `APIConnectionError: Connection error.` |
| same seed | Baton 13.6 | 13 | `502 … Post "[upstream]": EOF` |
| same seed | LiteLLM 1.112.0 | 0 | none (race-window latency 980 ms median: hidden retries) |
| keep-alive 0.25 s, 20 ms delay, 2,000 req | Direct | 341 | `APIConnectionError` |
| same | Baton 13.6 | 335 | `502 EOF` |

Additional observations:
- Both clients failed on the **identical set of idle gaps** (0.93–0.99 s against a 1.0 s server timeout), each within 20–70 ms.
- Failed requests never reached the application: the upstream's trusted counter rose only by the successes.

## Hypotheses A–O

Raw TCP fixtures are in `tools/phase13_7/transport/eofrepro`; results are in `evidence/transport_fault_results.jsonl`.

| Hypothesis | Result |
|---|---|
| A | Reused keep-alive closed as the request is written. **CONFIRMED cause.** Baseline 1,000/1,000 fail. |
| A′ | Idle close already seen by Go. No error: Go discards the connection. |
| B | Fresh connection reset. Fails at dial (`not_dispatched`), with a different string. |
| C | Partial body then reset. Write error (`not_dispatched`). |
| D | Full request then close. **Indistinguishable from A on a fresh connection.** With `max_retries=2` the baseline re-executed inference 600 times. |
| E | Close after headers. `unexpected EOF`, not the observed string. |
| F | SSE cut. Stream error. Not observed. |
| G | Tunnel close propagation is the amplifier, reproduced with a real tunnel. A channel-open failure would give B or D: not excluded for the field events, UNRESOLVED without the tunnel log. |
| H | Deadline. `canceled`, not EOF. |
| I | Restart. `connection refused`. |
| J | Protocol mismatch. `malformed HTTP response`. |
| K | Pool exhaustion. None; 3,840 concurrent requests, 0 errors. |
| L | Body lifetime. 0 corruptions; the body hash is checked on every attempt. |
| M | Shared health/metrics. No poller was configured in 13.6; the concurrent fixture shows 0 errors. **REFUTED.** |
| N | Retry abstention. **CONFIRMED contributing:** no layer retried. |
| O | Harness. Direct and Baton used the same SDK settings. The difference was in how failures surfaced, not in their rate. |
