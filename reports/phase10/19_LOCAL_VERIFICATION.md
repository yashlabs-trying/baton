# 19: Local verification

## Environment caveat (read first)

This sandbox cannot reach `proxy.golang.org`, `gopkg.in`, `modernc.org` or
`golang.org`. To build the full tree:

1. `gopkg.in/yaml.v3 v3.0.1` was cloned from github.com/go-yaml/yaml tag
   v3.0.1. Its Go module hash, computed with the `dirhash` H1 algorithm,
   **equals the repository's go.sum** (`h1:fxVm/GzAzEWqLHuvctI91KS9hhNmmWOoWu0XTYJS7CA=`).
   It was used through a temporary `-modfile` with a `replace`. The
   repository's `go.mod` and `go.sum` are not modified.
2. The `modernc.org/sqlite` driver import was dropped through `-overlay` (a
   copy of `storage/sqlite.go` without the blank import). Everything
   compiles, and only tests that open SQLite fail at runtime.

**Re-run everything below on the development machine before relying on it.**

## Results

| Check | Result |
|---|---|
| `go build ./...` | pass |
| `go vet ./...` | pass |
| Full suite, baseline (before Phase 10) | all pass except 3 SQLite tests (`TestGatewaySessionSignal`, `TestRecordTurnAndSignals`, `TestDifferentArgsNoSignal`) |
| Full suite, Phase 10 | **identical**: same 3 SQLite failures, everything else passes (`evidence/full_suite_results.txt`) |
| MASI tests (unit + integration) | 52/52 pass (`evidence/masi_test_results.json`) |
| Race: schemaintel, gateway (×3, excluding the SQLite test), schema, reliability, backend, controlplane | clean (`evidence/race_results.txt`) |
| Fuzz `FuzzApply` | 90 s, 3,898,502 executions, 0 failures |
| Mutation checks | disabling the completeness gate fails 3 subtests; disabling the `tool_choice` check fails 4 subtests |
| ProviderBench LOCAL | 803 pass / 0 fail / 2 unsupported of 805 cases (`evidence/providerbench_local.json`) |
| Conformance suite | pass |
| Corpus run | report 14 |
| Benchmarks | report 17 |
| gofmt | Phase 10 files clean. Three pre-existing files are unformatted (`compat/proto_anthropic.go`, `compat/proto_cohere_ollama.go`, `tools/live_round1/schemacheck/main.go`). |

Side effect noted: `tests/providerconformance` rewrites
`reports/phase7/baton_verification.json` on every run. It was reverted, so
Phase 10 doesn't modify it.

## Local findings in pre-existing code (not changed in Phase 10)

1. Native regeneration resends the original `RawBody`, so the escalation is
   lost (report 12).
2. The Gemini audit split is nondeterministic, and the keyword walker can
   misfire on property names (report 13).
3. An ECMA lookahead `pattern` fails the whole request with
   `invalid_tool_schema` (8 of 2,782 schemas).
4. Nested `$defs` name collisions, and `$ref` ignoring sibling keywords
   (report 6).
5. `tools/phase8/schema_audit` panics (index out of range) after printing its
   result.
