# Full regression and dependencies

Environment: Go 1.24.7 linux/amd64, real `modernc.org/sqlite`, `GOPROXY=off` module cache. `go mod verify`, `go build ./...`, `go vet ./...`: pass.

`go test ./...`: **773 pass, 0 fail, 7 benchmark/soak-gated skips**. `go test -race ./...`: pass. ProviderBench LOCAL: **803/805**, 2 unsupported, 106 unique providers. The Phase 7 evidence rewrite test is fixed and ordinary tests did not change frozen evidence; `BATON_WRITE_EVIDENCE` is the explicit opt-in.

Four new integration tests cover changed-prefix routing, model-scoped session keys, deterministic cross-process keys, and completion ordering.
