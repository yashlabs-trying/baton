# Reliability and security — Stage D

## Executed gates

| Area | Result |
|---|---|
| Full test suite | pass (exit 0) |
| Targeted gateway/protocol/reliability/security/backend/compat | **127 pass, 0 fail, 6 skip** |
| Race detector, 5 packages | pass |
| Fuzz, 3 targets, 60 s | 1,184,626 execs, no failure |
| Conformance corruption check | 0 mismatches; no valid tool-call corruption observed |
| Tenant credential isolation | pass (per-tenant key test) |
| Duplicate top-level key rejection | pass |
| Trailing-garbage rejection | pass (regression from Phase 7 fuzz find) |

## Reliability behaviours covered

- Parallel calls, interleaved fragments and index-less streams.
- Fragmented SSE, truncated calls, malformed JSON, duplicate keys and
  adversarial Unicode/numbers.
- Backend outage classes 429/500/503, timeout, cancellation.
- Bounded pre-header retry; no retry after bytes reach the client.
- Overload returns typed 503 at admission; no unbounded queue.
- Stream completion requires a terminal finish or `[DONE]`.
- Schema validation before commit; no rewriting of truncation/content-filter
  reasons into `tool_calls`.

## Security behaviours

- Upstream URL is config-only; client bytes cannot redirect it.
- Missing base URL fails before network; no OpenAI fallback.
- Credentials are header-only; tests assert sentinel key/AWS secret never appear
  in a body.
- Tenant-scoped credential resolver rejects an unlisted tenant.
- Errors pass through existing redaction at the gateway boundary.
- Token refresh is mutex-coalesced with expiry and refresh-ahead tests.
- Buffer ownership: request bytes live through every pre-header retry, pooled
  buffer released only after the final send; stream bodies are never pooled.
- Performance never bypasses duplicate-key detection; `TrustedIngress` only
  skips a second full `json.Valid` after Baton's strict ingress parse.

## Q2 finding safety

A new opt-in repair handles literal backslash-n in allowlisted tool argument
fields. It abstains on regexes (`\d`), doubled backslashes, paths and mixed
escapes. Default is off; tests cover positive, negative and scope controls. This
is not enabled in the frozen candidate.

## Known limits

- No external penetration test. "No known critical defect" is scoped to this
  test corpus and code review.
- Race used the build-only x/sys substitution; repository dependencies unchanged.
- 6 skipped tests are environment/feature skips, not failures.
- GPU/live fault injection not run.
