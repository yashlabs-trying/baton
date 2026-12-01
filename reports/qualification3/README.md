# Qualification 3 ? unified consolidation

Candidate: `c30a255` (`qualification/round3-unified`), built on Phase 7
`b8bf927`, foundation `81d38f4`. Qualification 2 untouched.

## Reports

| File | Contents |
|---|---|
| `UNIFIED_ARCHITECTURE.md` | one lifecycle, consolidation, security boundaries |
| `PHASE7_INTEGRATION_AUDIT.md` | build/vet/test/race/deps, Phase 7 reproduction, Q2 incorporation |
| `PROVIDER_COMPATIBILITY_REPORT.md` | 605 conformance + 798 local cases |
| `GATEWAY_PERFORMANCE_REPORT.md` | A?E arms, latency, CPU, RSS, overload |
| `RELIABILITY_AND_SECURITY.md` | 127 tests, race, fuzz, tenant/URL/secret controls |
| `LITELLM_COMPARATIVE_ANALYSIS.md` | Q2 transcript, exact request diff, 1.111.1 probes |
| `LIVE_PROVIDER_BENCHMARK.md` | $5 plan and preflight; no spend |
| `AGENT_EXECUTION_RESULTS.md` | Q2 reference, fresh Q3 GPU manifest, arms |
| `COMPUTATIONAL_EFFICIENCY.md` | 10% inference claim assessment |
| `REMAINING_WEAKNESSES.md` | exact gaps |
| `PRIORITIZED_OPTIMIZATION_BACKLOG.md` | post-freeze order |
| `CHAMPIONSHIP_READINESS.md` | gates and verdict |
| `SCORECARD.json` | machine-readable scorecard |

## Machine-readable evidence

- `evidence/frozen_registry.json` ? 114 definitions, 105 unique, SHA.
- `evidence/conformance_report.json`, `baton_verification.json`.
- `evidence/providerbench_local.json`, `providerbench_live_plan.json`.
- `evidence/gateway_performance.json` + `perf/raw/`.
- `evidence/bench_compat.txt`, `bench_gateway.txt`, `bench_gateway_66.txt`.
- `evidence/race.log`, `fuzz_run.log`, `test_all.log`, `vet.log`, `deps.txt`.
- `evidence/reliability_security.log`.
- `tools/qual3/*.json` ? LiteLLM 1.111.1 escape/proxy/request probes and Q2
  transcript analysis.
- `q3_gpu_manifest.json` ? 160 fresh tasks, not run.
- `bundle/` and `baton-q3-bundle.tar.gz` ? reproducible deployment candidate.

## Reproduce

```bash
go build ./...
go vet ./...
go test ./...
go test ./tests/providerconformance/ -count=1
go run ./benchmarks/providerbench -profile local
go run ./benchmarks/providerbench -profile live   # preflight only
go run ./tools/qual3/registry_export > /tmp/registry.json
```

Race, fuzz, Stage C and LiteLLM probes: see `tools/qual3/*.sh` and
`LIVE_PROVIDER_BENCHMARK.md`. No paid API or GPU call is included.

## Verdict

**Local qualification: pass. Championship readiness: not ready.** See
`CHAMPIONSHIP_READINESS.md`.

## Deep intelligence pass (00?29)

`00_EXECUTIVE_VERDICT.md` through `29_FINAL_QUALIFICATION_REPORT.md` extend the
frozen Q3 artifacts with architecture, call graph, Q2 forensic analysis,
first-divergence and failure taxonomy, efficiency/waste, security, root causes,
opportunity map, roadmap and championship gates. They do not modify source or
previous evidence. `29_FINAL_QUALIFICATION_REPORT.md` answers all 40 required
questions; `evidence/analysis/` holds the derived matrices and pairs.
