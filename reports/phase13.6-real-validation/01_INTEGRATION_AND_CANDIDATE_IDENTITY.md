# Integration and candidate identity

## Verified inputs
- Phase 13.5 bundle SHA-256: `19f2e37397542b06c0e2d8a38620589a30ca722b3114a68b2452fadc8f11fa64`
- Phase 13.5 patches SHA-256: `5c484149fd427c5402d9d9bf1b2da5956cc6e2c5c49a7bf195f7378f62ae0588`
- Phase 13.5 reports SHA-256: `ae2c14a21664839117e943b91c8a87b005e737ac36db6eb87b06c9080a2a48ae`
- `PACKAGE_README` SHA-256: `475ce764154379b0fddd104064b8a721ba4614ba53b61c806b71fb894df7fd8b`
- Phase 13 bundle / patches / reports: `c659a84a...fd6bc`, `abf18dae...946bf`, `e7cdbb08...ce5e9`.
- Phase 13.5 branch head `87a660d`; expected tree `b467c8756ecd4116acd4c310bd7c685d5147a6d0`.
- Integrated branch `qualification/phase13.6-real-agent-validation`, base `4672f65`. Production source matches the supplied tree; 53/53 supplied report files were byte-identical.
- The exported snapshot had no original Git ancestry, so it was reproduced from the supplied commits rather than merging unrelated histories. The same implementation was not applied twice.
- P0 fix commit: `877907f` — enforce `propertyNames` on every object key, including `pattern`, length, and boolean-schema cases.

## Build and tests
- `go build ./...`: pass.
- `go vet ./...`: clean.
- `go mod verify`: all modules verified; original dependencies retained; no new production dependency.
- Native Windows `go test ./...` was blocked by host Application Control on generated test executables, not by a test failure. Linux cross-compiled targeted tests passed:
  - `propertyNames` positive/negative fixtures: pass.
  - gateway cancellation, FIFO admission, regeneration guard: pass.
- Full race testing was not possible in this environment (`-race` requires cgo; Windows Go had no usable cgo toolchain). This is a verification gap, not a demonstrated pass.

## Candidate
Measured binary: `bin/baton_p13.6_linux_amd64`, profile `qwen2.5-7b-instruct-awq`, MASI profile `qwen25-7b-awq.vllm-0.10.2.hermes.drop-root-ap-false`. The model revision itself was not pinned; the chat template digest matched `cd8e9439...527f`.
