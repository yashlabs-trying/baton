# Security model

What Baton protects, what it assumes, and what it does not do. The detailed
analysis (assets, trust boundaries, threats and mitigations) is the
[threat model](architecture/threat-model.md). To report a vulnerability, see
[SECURITY.md](../SECURITY.md).

## Trust boundaries

```mermaid
flowchart LR
    C["Clients and agents<br/>(untrusted input)"] -->|bearer token| B[Baton]
    B -->|operator-configured URL<br/>optional upstream key| U["Inference server<br/>(trusted to run the model,<br/>its output is untrusted)"]
    O["Operator<br/>(config, env, profiles)"] --> B
```

- **Clients are untrusted.** Every request is authenticated, rate-limited,
  size-limited and strictly decoded before any work is done.
- **Model output is untrusted.** Tool calls are parsed and validated as
  untrusted bytes; a schema-valid call is still only *shape*-valid.
- **The operator is trusted.** Configuration, environment variables and model
  profiles come from the operator; clients can never choose the upstream URL,
  credentials or profiles.

## What Baton enforces

| Area | Control |
|---|---|
| Authentication | bearer tokens compared in constant time; tokens from environment variables; a missing token variable stops startup |
| Authorization | per-token and gateway-wide tool allowlists, enforced on declared tools and on every model call, under every invalid-output policy |
| Resource limits | rate (429), per-tenant and global concurrency (429/503), body size (413), memory admission, tool count, schema size, JSON depth, buffered tool bytes, response size |
| Input strictness | duplicate keys at any depth, invalid UTF-8, invalid numbers and unknown fields are rejected |
| Upstream destinations | operator-configured only; `security.allowed_backend_hosts` makes startup fail for any other host; only `http`/`https` |
| Secrets in output | the upstream key is never sent to clients; error messages and logs pass through redaction; upstream URLs appear as `[upstream]` |
| Content in telemetry | logs and metrics contain ids, codes, counts and hashes — never prompts, completions or tool arguments; prompt persistence cannot be enabled |
| Tenant cache isolation | optional per-tenant vLLM `cache_salt` (`backend.cache_isolation`) |
| Transport | optional TLS termination with TLS 1.2 minimum |
| Process | static binary, no CGO; container runs as non-root on a distroless base |

Verification: credential-leak scans of every gateway log in the live
qualification and of the release container log found no credentials; the
release fault matrix includes an upstream that echoes credentials in its
error bodies.

## What you must still do

- **Authorize tool calls in your agent.** Baton checks that a call is
  well-formed and allowed for the credential. It does not know whether
  deleting that file or sending that email is the right action. Under the
  default `deliver` policy, invalid calls reach your agent flagged with
  `X-Baton-Invalid-Output: delivered`; never execute those.
- **Protect unauthenticated endpoints.** `/metrics`, `/healthz`, `/readyz`
  and `/v1/models` need no token. `/metrics` reveals tenant names and traffic
  volumes; keep it private.
- **Use TLS** for anything beyond loopback.
- **Restrict the inference server** so it is reachable only from Baton.
- **Set `allowed_backend_hosts`.** Empty means any host; that is a
  configuration-mistake risk rather than a client-controlled one, but there is
  no reason to leave it open.
- **Keep `BATON_PPROF_ALLOW_REMOTE` unset.** pprof is off unless
  `BATON_PPROF_ADDR` is set, and loopback-only by default.

## What Baton does not do

- It does not sandbox or execute tools and does not make side effects
  exactly-once.
- It does not detect prompt injection or judge content.
- It does not provide RBAC beyond token → tenant → tool allowlist, mTLS,
  key rotation without restart, or distributed rate limits.
- It does not isolate tenants' KV cache unless `cache_isolation` is enabled
  (vLLM only).

## Supply chain

- One third-party Go module: `gopkg.in/yaml.v3`. Everything else is the Go
  standard library.
- `govulncheck` reports no vulnerabilities in the release build (go1.26.11);
  it runs in CI on every change. Evidence: `reports/launch/`.
- Release archives are reproducible and published with `SHA256SUMS`.
- The Go toolchain is pinned in `go.mod` (`toolchain go1.26.11`, a supported
  Go release with current standard-library security fixes). The `go 1.24`
  language line is kept, so Go's compatibility settings (GODEBUG defaults)
  are those Baton was qualified with. `govulncheck` runs in CI.
