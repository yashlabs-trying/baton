# SDK retry amplification mitigation

Tested client: `openai-python 3.19.2`, `max_retries=2`, deterministic 502.

| Condition | Physical requests |
|---|---:|
| no header | 3 |
| `X-Should-Retry: false` | 1 |
| `X-Should-Retry: true` | 3 |

Baton now sets `X-Should-Retry: false` on model-tool-call errors while preserving the actionable 502 and `schema_invalid` body/headers. This is an SDK-recognized non-standard header, not a universal mechanism. Other clients were not tested. Genuine 429/500/503/network failures keep their existing retry behavior. No status-code abuse or request deduplication was introduced.

Demonstrated local saving: two fewer physical requests for this tested failure. No monetary or total-inference savings are claimed; error frequency is unmeasured.
