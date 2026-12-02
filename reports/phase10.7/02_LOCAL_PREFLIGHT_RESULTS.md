# Local preflight results

Rerun on the frozen tag with Go 1.24.7 (WSL, CGO enabled, real SQLite):

- `go mod verify`: pass; build: pass; vet: pass.
- `go test ./...`: **731 pass, 0 fail, 6 benchmark-gated skips**.
- `go test -race ...`: pass.
- ProviderBench LOCAL: **803/805 pass**, 2 explicit unsupported.
- Corrected capture proxy: capture-only exact; drop exact; restore preserves original key order; 2.1 MB request captured in full.
- Local transform benchmark: ~25.6 µs, 392 allocs, 23.3 KB; disabled gateway ~54.4 µs, applied gateway ~91.6 µs (shared noisy machine).

Critical blocker: generated-code verifier isolation is **BLOCKED** (`verifier_sandbox_audit.json`).
