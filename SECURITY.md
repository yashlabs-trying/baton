# Security policy

## Supported versions

Baton is in public beta. Security fixes are made on the latest release only.

| Version | Supported |
|---|---|
| 0.3.x (latest release candidate or release) | yes |
| older | no |

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report privately through GitHub: on the repository's **Security** tab choose
**Report a vulnerability** (private vulnerability reporting). Include:

- the Baton version (`baton -version`) and how it is deployed;
- the configuration involved, with secrets removed;
- steps to reproduce, and the impact you expect;
- whether the issue is already public anywhere.

What to expect:

- acknowledgement within 7 days;
- an assessment and, if confirmed, a plan and expected timeline;
- a fix released as a new version, with a GitHub security advisory crediting
  you unless you prefer otherwise.

Please give us a reasonable time to fix the issue before disclosing it.

## Scope

In scope: the `baton` and `batonctl` binaries, the container image, shipped
configurations and example configurations as documented.

Particularly relevant: authentication or allowlist bypass; credential or
prompt content leaking into logs, metrics, error bodies or upstream requests;
request smuggling or parser differentials; resource exhaustion that bypasses
the documented limits; cross-tenant data or cache exposure; anything that lets
a client influence the upstream URL or credentials.

Out of scope: vulnerabilities in the inference server or model behind Baton;
deployments that disable authentication or expose `/metrics` or pprof
publicly against the [documented guidance](docs/deployment/production-checklist.md);
denial of service that requires exceeding limits you configured; findings in
`research/` or `reports/` material that is not shipped.

## Security model

What Baton protects and what it assumes: [docs/security.md](docs/security.md)
and the [threat model](docs/architecture/threat-model.md).
