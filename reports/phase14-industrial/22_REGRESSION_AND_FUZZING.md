# Regression and fuzzing

- `go build ./...`, `go vet ./...`, `go mod verify`: pass.
- Linux test binaries: controlplane, gateway, reliability, schema, toolselect: pass.
- Full native `go test ./...`: blocked by host Application Control on generated test executables.
- Race: not run (cgo unavailable). Fuzzing: not run. Do not claim a complete green suite.
