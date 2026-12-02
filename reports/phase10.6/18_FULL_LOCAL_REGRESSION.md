# Full local regression

Environment: Go 1.24.7 linux/amd64, WSL, CGO enabled, real `modernc.org/sqlite`, `GOPROXY=off`, module cache reused. Windows Application Control blocks Go test binaries in `%TEMP%`; WSL is the workaround, not a dependency substitution.

Results:

- `go mod verify`: pass;
- `go build ./...`: pass;
- `go vet ./...`: pass;
- `go test ./...`: **731 pass, 0 fail, 6 benchmark-gated skips**;
- `go test -race ./...`: pass;
- ProviderBench LOCAL: 115 providers, 805 cases, 803 pass, 0 fail, 2 unsupported, 106 unique;
- historical conformance: pass.

No test was excluded or converted from fail to skip.
