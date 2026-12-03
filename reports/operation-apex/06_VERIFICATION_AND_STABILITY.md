# 06 — Verification and stability

Final source: tag `baton-apex-rc1` (code verified at `af5792a`; later commits change
only reports and evidence). The fuzz campaign and the soak ran on `22e90c6`. The two
later code commits (prompt-HMAC skip, observe-mode schema handling) touch no fuzz
target; the soak was not repeated after them. Raw logs are in the evidence archive under
`final/`; `summary.txt` records the commit and Go version.

## Final regression (after the last source change)

| Step | Scope | Result |
|---|---|---|
| build, vet, test, race (`CGO_ENABLED=1 -race`) | real dependencies: parser, protocol, compat, backend, affinity, schema, schemaintel, reliability, toolselect, storage, security, telemetry, agentpayload, version, tests/providerconformance, benchmarks, tools/apex/seldiff | **all exit 0** |
| build, vet `./...` | whole module, yaml stub | exit 0 |
| test, race `./...` | whole module, yaml stub | 14 packages ok, including **gateway and storage**; controlplane and model fail only in the 10 tests that parse YAML (every failure message is the stub's `yaml.v3 unavailable`) |
| `go mod verify` | — | **BLOCKED** (no module cache) |

The 10 YAML tests are `TestLoadConfig`, `TestTokenEnv`, `TestConfigBudgetsValid`,
`TestConfigRetryDefaults`, `TestContextModeValidation`,
`TestNativeContentRecoveryDefaultOff`, `TestP137TransportReliabilityConfig`,
`TestHistoryToolArgumentsObjectVsEncoded`, `TestTemplateEquivalence` and
`TestProfileDigest`. They must pass with real yaml.v3 before any GO.

## Research equivalence

13,000 differential cases, 0 mismatches, rerun on the final source. Mutation
sensitivity: 4/4. See 03.

## Fuzzing (20 targets × 90 s, 2 CPUs, 33.6M executions)

All 20 targets ran: compat (6), gateway (2, stub build), parser (4), protocol (4),
schema (1), schemaintel (1) and toolselect (2). Two failures were found, both in test
harnesses, with no production defect:

1. `FuzzScanTopLevel`: the oracle accepted `null` as an object. Fixed; the input is
   kept; re-fuzzed 90 s clean (1.15M executions).
2. `FuzzPlan`: the helper indexed `tools[1]` with n=1. Fixed; the input is kept;
   re-fuzzed 90 s clean (280k executions).

Per-target counts: `evidence/fuzz_results.json`. Execution counts measure effort,
not correctness.

## Sustained load (`TestApexSoak`, in-process, stub build)

30 min mixed + 10 min adversarial, 32 concurrent clients, 16 authenticated tenants,
2,000 session ids, 64 churning catalogs of 20–300 tools, structured output under
enforce (25% deliberately invalid), streaming, 60k–720 KB bodies, and in the
adversarial phase 10% backend 503s, 10% slow upstream and 10% 1–3 ms client deadlines.
242 samples at 10 s intervals.

| | Before | Peak | After (idle, 2 GCs) |
|---|---|---|---|
| Goroutines | 3 | 192 | **3** |
| Live heap | 3.9 MB | 79.1 MB | 9.5 MB (= 7.2 MB catalog cache + 4,096 session keys, both at bound) |
| Process `Sys` | 12.6 MB | 156.3 MB | 156.3 MB (retained heap pages, not live) |
| Catalog cache | 0 | 256 entries | 256 (bound) |
| Session keys | 0 | 4,096 | 4,096 (bound) |

There were 1,300,004 successes and 1,563,934 upstream calls. Non-2xx responses are
explained by the workload: `too_many_tools` for catalogs over 128 (default
`max_tools`), deliberate `response_format_violation`s, and adversarial-phase backend
errors. In the mixed phase, 94 client timeouts (10 s) occurred only during 9-second
windows when fuzz builds saturated both CPUs. After the fuzzer stopped there were
none, and p50/p99 settled at 13/79 ms. The test's recovery assertions passed:
goroutines returned to baseline, bounds held, and live heap stayed under 256 MB.
`TestApexSoak` PASS (2,403 s).

Not covered: configuration reload under load, backend replacement, process
restart, and file-descriptor or connection counts (the in-process harness does not
see the process's fds).

## Qualification smoke

Direct arms A and G: 15/15 checks pass with the recording mock. Baton arms C–F:
**not executed** (the binary needs YAML). See 08.
