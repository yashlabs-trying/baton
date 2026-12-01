# Security remediation — upstream topology disclosure

## Defect

Qualification 1 returned:

```
Post "[upstream]": dial tcp 127.0.0.1:9000: connect: connection refused
```

The URL was redacted, but the dial target exposed the internal host and port.
This was a P1 information disclosure.

## Fix

`internal/security/security.go::RedactUpstream` now removes:

- `http(s)://…` URLs
- `dial tcp|udp <addr>`
- IPv4 addresses with optional ports
- `lookup <host>`
- x509 `certificate is valid for …` host names

The upstream HTTP status class (429/500/502/503/504) and legitimate
`Retry-After` are preserved. Request correlation remains `X-Request-ID`; detailed
diagnostics stay in internal logs.

## Regression tests

`TestRedactUpstreamTopology` covers connection refused, IP:port, DNS failure,
TLS hostname mismatch, reset through a proxy. The gateway body test asserts no
`127.0.0.1`, URL, or `host:port` reaches the client.

## Residual

- Internal logs may contain upstream details; they are not client-visible.
- No authentication or data-corruption defect was found.
- Security gate is **GO locally** after this fix; Q2 security re-test is still
  required with real endpoints.
