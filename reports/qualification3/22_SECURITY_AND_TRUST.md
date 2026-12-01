# Security and trust

## Verified locally

- Tenant credential isolation: per-tenant resolver rejects unlisted tenant;
  test confirms alpha/beta keys never cross.
- Endpoint: config-only URL; client body cannot redirect; missing base URL fails
  before socket; no OpenAI fallback.
- Secrets: sentinel API key and AWS secret never appear in request bodies.
- Errors: redaction of internal host/port/URL/DNS/TLS names at gateway boundary.
- Duplicate JSON keys and trailing garbage rejected; malformed/Unicode fuzz clean.
- Body size, auth, rate limit, concurrency controls remain in front of routing.
- Selective transformation never disables duplicate-key checking.
- Race clean for five packages.

## Residual risk

- No external penetration test.
- Device-code OAuth and IAM exchange flows are not implemented; token-source
  abstraction only.
- 37 providers are registered/contract-tested but not live-tested; endpoint
  drift is possible.
- Linux bundle used a build-only x/sys substitution; source dependency unchanged.

## Trust classification

No known critical security defect in the tested scope. Do not claim formal
security certification.
