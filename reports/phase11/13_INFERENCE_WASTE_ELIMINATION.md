# Inference waste elimination

## Unified physical-attempt accounting

An `AttemptCounter` rides in the existing tenant context value (no extra allocation); `Transport.postOnce` increments it per HTTP dispatch. Reported as `X-Baton-Physical-Attempts` (success and error responses) and `baton_physical_attempts_per_request`. Attribution now available per request: gateway attempts (`X-Baton-Attempts`), physical dispatches, replica placements (`RouteResult.Placements`). SDK retries are visible only as separate requests (and are discouraged for model-argument errors by the existing `X-Should-Retry: false`).

## One retry layer

The gateway attempt loop retries a transport failure only when `backend.max_retries == 0`; otherwise the transport has already spent its budget.

| Scenario (upstream always 503) | Physical requests per client request |
|---|---:|
| `max_retries=2`, regeneration +1 — before | **6** |
| same — after | **3** |
| `max_retries=0`, regeneration +1 | 2 (gateway retry kept) |
| replica pool, one replica down, regeneration +1 | 2: failed replica + failover to a different replica; `X-Baton-Replica` reports the server that answered |

Legitimate transient recovery is preserved (one layer still retries).

## Failure classes and cheapest response (unchanged behaviour, audited)

Transient network/overload → bounded retry in one layer; rate limit → `Retry-After` propagated; invalid client request/unsupported capability → immediate typed 4xx; invalid model arguments → bounded repair, optional regeneration (off by default), `X-Should-Retry: false`; context exhaustion → upstream error surfaced (no early rejection without a tokenizer); client cancellation → no retry (verified); truncated stream → typed error, never regenerated after delivery.

## Non-streaming budget defect

Successful non-streaming native turns recorded 0 tokens in `BudgetTracker`; `max_total_tokens` never triggered. Fixed; regression test.

## Measured savings

Only the local failure-injection numbers above. Real savings depend on production failure rates, which are unmeasured.
