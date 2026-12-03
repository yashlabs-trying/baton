# Regression and fuzzing

- `go build ./...`, `go vet ./...`, `go mod verify`: pass.
- Linux test binaries: controlplane, gateway, reliability, schema, toolselect: pass.
- Full Linux `go test ./...`: PASS in Docker `golang:1.24`.
- `go test -race ./...`: PASS in Docker with `CGO_ENABLED=1`.
- Fuzzing and sustained soak: not run. Do not claim those gates.
