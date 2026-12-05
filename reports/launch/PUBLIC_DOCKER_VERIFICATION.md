# Public Docker verification

PASS: `ghcr.io/yashlabs-trying/baton:0.3.0-rc.1` was pulled anonymously using
a new isolated Docker configuration directory. Owner credentials were untouched.

Manifest digest: `sha256:ddf6e3b801daba41575add79aa9dd81af1ac25d8712322234669133fd75ce106`.
Manifest includes `linux/amd64` and `linux/arm64`; additional unknown/unknown
entries are attestation descriptors, not claimed runtime platforms.

`docker run --rm IMAGE -version` reports version 0.3.0-rc.1, the full approved
release commit and Go 1.26.11. Container BuildDate is `unknown` because the
Dockerfile does not stamp it; version and revision are correct.

The documented examples/docker Compose setup was run with BATON_IMAGE set to
the public image and `up --no-build`. Config validation, readiness, normal
response, streaming, tool calling and streamed tool calling all passed.
Compose stop emitted `shutting down`; container exit code was 0. Only this
test's containers and network were removed afterward.

AMD64 container execution is verified on local WSL Docker. ARM64 manifest
presence is verified; ARM64 native execution is not claimed. No `latest` tag
was created by this prerelease workflow.

Raw results: `raw/publication/docker-*`.
The package API could not be queried with the CLI token (read:packages scope
is absent); successful isolated anonymous pulling directly establishes public
distribution without changing account scopes or package visibility.
