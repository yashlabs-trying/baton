# Production candidate integrity

Production source is unchanged from `31b8a5e`; the qualification tag is `ff891ed`. `git diff 31b8a5e ff891ed` is empty for `internal/`, `cmd/`, `profiles/`, `configs/`, `go.mod` and `go.sum`.

Changes are confined to benchmark infrastructure (`benchmarks/claude_harness/qual2`), tests/evidence and reports. The frozen Linux gateway binary is hash-recorded. No MASI transformation, validator, adapter, regeneration, SDK retry or transport change was made.
