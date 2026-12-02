# Phase 7 reports

| File | Contents |
|---|---|
| `ARCHITECTURE.md` | actual Baton integration seams, consolidation, one lifecycle |
| `PROVIDER_COVERAGE.md` | definitions vs unique providers, aliases, provenance |
| `CONFORMANCE.md` | 605-case suite results and expanded local contracts |
| `SECURITY.md` | URL/credential/tenant guards, fuzzing, auth mechanisms |
| `PERFORMANCE.md` | Phase 6.6 vs 7, 4 MiB path, binary/dependency growth |
| `DEPENDENCIES.md` | dependency inventory, licenses, source size |
| `PROVIDERBENCH.md` | LOCAL executed results, LIVE preflight and budget gate |
| `UNSUPPORTED.md` | explicit remaining gaps |
| `FINAL_VERDICT.md` | verdict and claims |

Raw evidence:

- `conformance_report.json` — every conformance row.
- `baton_verification.json` — registered / locally verified / live verified.
- `providerbench_local.json` — 798 local contract cases.
- `providerbench_live_plan.json` — credential/model readiness and budget.

Reproduce:

```bash
go test ./...
go test ./tests/providerconformance/ -count=1
go run ./benchmarks/providerbench -profile local
go run ./benchmarks/providerbench -profile live   # preflight, no spend
```
