# Security validation

## Boundaries

| Risk | Control |
|---|---|
| Arbitrary upstream URL from client | Upstream URL is derived only from the compiled provider spec plus deployment config. A request body cannot change it. Missing base URL fails before any socket. |
| Unintended endpoint | Self-hosted providers with no base URL fail fast; no OpenAI fallback. |
| Credential in body | Credentials are set on headers after request construction; tests assert the sentinel key and AWS secret never appear in the body. |
| Cross-tenant key reuse | When a provider declares tenants, the authenticated tenant is read from request context; an unlisted tenant is rejected (`auth_tenant_credentials_missing`). |
| Duplicate JSON keys | Top-level duplicates are rejected before any splice. Baton's ingress scanner rejects duplicates before a request reaches the backend. |
| Trailing garbage | Found by fuzzing (`{"messages":00}00`) and fixed: `ScanTopLevel` now requires the document to end after the object. |
| Malformed/adversarial JSON | Scanner and prepare fuzzed; invalid bodies are rejected when `TrustedIngress` is false (library default). |
| Security bypass for speed | Baton ingress performs the strict parse; `TrustedIngress` only skips a redundant second full-body `json.Valid`. Duplicate-key detection still runs in compat. |
| Secret leakage in errors | Upstream messages pass through existing `security.Redact`/`RedactUpstream` at the gateway boundary. |
| Token refresh races | `CachedTokenSource` coalesces concurrent refreshes under one mutex; refresh-ahead and expiry covered by tests. |

## Fuzzing (independent targets, Go native fuzzer)

| Target | Executions | Result |
|---|---:|---|
| `FuzzScannerSafety` | 341,612 | pass |
| `FuzzPrepareSafety` | 476,779 | pass after fixing the trailing-garbage bug |
| `FuzzDecodeSafety` | 450,642 | pass |

Seed corpus includes duplicate keys, invalid UTF-8, lone surrogates, NUL escapes,
huge numbers, deep nesting and 1 KiB string payloads. The failing prepare input
is retained at `internal/compat/testdata/fuzz/FuzzPrepareSafety/`.

`go vet ./...` is clean. `-race` is unavailable in this environment because cgo
is disabled; the token-source concurrency test exercises 64 concurrent callers
and asserts one refresh.

## Authentication coverage

- Bearer tokens.
- Custom API-key headers (`AuthHeader` template).
- Azure `api-key`.
- AWS SigV4 (re-signs LiteLLM's exact Bedrock request byte-for-byte in the
  conformance suite).
- OAuth/IAM: generic `TokenSource` + `CachedTokenSource` in `compat/token.go`
  with expiry, refresh-ahead and single-refresh concurrency. Vertex uses a
  Bearer access token supplied by the deployment credential seam. Device-code
  flows for ChatGPT/GitHub Copilot were not implemented and are not claimed.
