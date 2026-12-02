# Tenant cache isolation

Local tests pass for stable per-tenant salts, distinct tenant salts, client-controlled `cache_salt` rejection, and preserving MASI model-facing bytes with salt appended last. `cache_salt` is a vLLM-specific field and is injected only through the configured backend.

Gateway salt generation and wire injection are verified locally. Actual engine enforcement, cross-tenant timing isolation and hosted-provider behavior remain **NOT TESTED**.
