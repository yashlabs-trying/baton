# Configuration examples

All files pass `batonctl configcheck -config <file>` (environment variables
named by `token_env`/`api_key_env` are not needed for the check).

| File | Use |
|---|---|
| [`production.yaml`](production.yaml) | One self-hosted vLLM upstream behind a TLS proxy: timeouts, limits, backend allowlist |
| [`multi-tenant.yaml`](multi-tenant.yaml) | Two credentials with separate tenants, per-credential tool allowlists and concurrency shares |
| [`reject-invalid-output.yaml`](reject-invalid-output.yaml) | Reject invalid model tool calls with HTTP 422 instead of delivering them |
| [`custom-model/`](custom-model/) | Serve a model that has no shipped profile (native-only profile) |
| [`../../configs/tool-catalog.example.yaml`](../../configs/tool-catalog.example.yaml) | Experimental large tool-catalog selection |
| [`../../configs/providers.example.yaml`](../../configs/providers.example.yaml) | Hosted-provider routes (compatibility engine; not live-verified) |

Every key and default: [`docs/configuration/reference.md`](../../docs/configuration/reference.md).
