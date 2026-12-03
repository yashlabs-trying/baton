# Full regression and security

- `go build ./...`, `go vet ./...` and `go test -race ./...`: vet clean; 15 packages pass, 0 fail, 20 without tests; 943 tests/subtests pass, 0 fail, 10 skipped.
- Dependencies: the repository's own, from the verified local module proxy (`go mod verify`); 0 changed lines in
  go.mod/go.sum since Phase 13.
- Oracles: schema translation (report 15, part 2); authoritative validator (report 15, part 1); the parser
  differential fuzzers from Phase 13 still pass in the suite.
- Session concurrency and tenant isolation: the existing race tests, the affinity tenant-scoping tests, and the
  schema-cache tenant partition.
- Backend invalidation: telemetry restart-epoch tests and AssessReuse epoch/horizon tests.
- Retry accounting: the Phase 11 physical-attempt tests and the new regeneration-guard tests (streaming and
  non-streaming).
- Large-request resources: memory-admission FIFO/bounds/cancellation race tests and the readBody fuzz tests.
- Security: no new network listener, no outbound call per request (telemetry is a bounded periodic scrape, off by
  default), no prompt retention, bounded state everywhere (fingerprints per request, one scrape per replica,
  bounded waiter queue), and local JSON pointers only (never fetched; at most 256 targets).
- Secure generated-code execution: Phase 13.5 executed no generated code; the WSL Bubblewrap sandbox is unchanged.
- ProviderBench: the provider protocol suites under internal/compat run in the regression suite; live provider runs
  were not authorised.
