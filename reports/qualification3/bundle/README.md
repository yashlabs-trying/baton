# Unified Baton Qualification 3 candidate bundle

Frozen source: `c30a255` on `qualification/round3-unified` (production code).
Phase 7 source: `b8bf927` on `feature/phase7-universal-compatibility`.
Foundation: `81d38f4`.

## Contents

- `bin/baton-windows-amd64.exe` — unified gateway, Windows build.
- `bin/baton-linux-amd64` — unified gateway, Linux build.
- `bin/providerbench-*` — local/live provider benchmark.
- `configs/providers.example.yaml` — provider routing example, including
  disabled experimental switches.
- `profiles/models/` — frozen model profiles and pinned templates.
- `manifests/` — fresh Q3 GPU manifest, LIVE budget plan, conformance fixture
  index and fixture hashes.
- `SHA256SUMS` — every bundled file.
- `FROZEN_MANIFEST.json` — digests, feature flags and build caveats.

## Reproduce

```bash
go build ./cmd/gateway
go test ./...
go test ./tests/providerconformance/ -count=1
go run ./benchmarks/providerbench -profile local
go run ./benchmarks/providerbench -profile live   # preflight only, no spend
```

Race:

```bash
CGO_ENABLED=1 go test -race ./internal/compat ./internal/backend \
  ./internal/reliability ./internal/gateway ./internal/controlplane
```

The Linux binaries in this bundle were built with the local module cache
substitution `golang.org/x/sys v0.22.0 => v0.47.0` because the v0.22.0 archive
was unavailable offline on the build host. The substitution is build-only and
does not alter repository `go.mod`. The Windows binary uses the declared
`v0.22.0` dependency.

## Not executed

No paid API calls and no GPU activation. Nothing is live-verified.
