# Security and tenant isolation

## Tenant KV isolation

`backend.cache_isolation: {mode: tenant, key_env: ...}` adds `cache_salt = base64url(HMAC-SHA256(key, "baton/cache-salt/v1\0" || tenant))` (43 chars, 256 bits) to every chat and raw-completion request. vLLM mixes the salt into block 0's hash, so blocks are reusable within a tenant and never across tenants, which also removes the cross-tenant timing channel described by Gu et al. (ICML 2025). Guards: key ≥ 32 bytes from an environment variable (stable across restarts and gateway instances); allowlisting a client `cache_salt` is rejected while isolation is on; the salt is appended after MASI, so model-facing bytes are unchanged; the client's `RawBody` is never mutated. Baton's own tenant-scoped keys do not, by themselves, isolate anything inside a shared engine — this is why the salt exists.

**Requirements the backend must meet:** a vLLM version that accepts `cache_salt` on the endpoints used; other engines need an equivalent or separate deployments per tenant. Not verified on GPU.

## Other checks

| Threat | Result |
|---|---|
| session id aliasing across tenants (agent headers) | HMAC-scoped; tested |
| credential headers configured as session identity | rejected at config load |
| unbounded session state / memory exhaustion | hard cap; 200k-session soak |
| cache-key collisions | 128-bit keys; routing/advisory only, never authorization; per-process seeds |
| transformed body on an incompatible replica | pool forwards raw only if every replica would |
| stale or down replica | cooldown; fail-open documented |
| MASI eligibility broadened by the fix | alias requests still abstain (tested) |

Residual: with `auth.required: false` all clients are tenant `anonymous` and share one salt; intra-tenant timing differences remain by design; the secure generated-code sandbox (Phase 10.7.1) was not touched and no model-generated code was executed in Phase 11.
