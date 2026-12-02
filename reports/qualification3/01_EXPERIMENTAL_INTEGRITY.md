# Experimental integrity

## Identity verified before analysis

| Item | Value |
|---|---|
| Candidate source | `c30a255` on `qualification/round3-unified` |
| Artifact commit | `3796f68` |
| Phase 7 preserved | `b8bf927` |
| Foundation | `81d38f4` |
| Bundle SHA-256 | `a7fdd8c646fcd3d9c5b47803a096ad5e650d03fd55586b753559b1d4005c0c68` |
| Q3 manifest SHA-256 | `282234B92D951D3C95174CFD4A32931108E121475FAACBDA2D35718013F9DCCE` |
| Registry canonical SHA-256 | `4a5a238954e22f73f4af240160bd0d1f587aafa4105c6d8f413ed77ffce36c4d` |

Git status was clean at artifact freeze. Production source was not modified
during Q3 analysis; only `tools/qual3` analysis code and reports were added.

## Environment

- Windows 11 host; WSL2 Ubuntu for Linux builds, race, and Stage C.
- Go 1.27.0 windows/amd64 and linux/amd64.
- Intel Core i5-1155G7, 8 threads. Shared laptop host; WSL loopback.
- LiteLLM 1.111.1 installed in an isolated venv for local probes.
- No GPU. vLLM was not started.
- No paid provider call.

## Budgets and actuals

| Category | Limit | Actual |
|---|---:|---:|
| Campaign active work | 5 h | ~4 h estimated (not wall-clock instrumented) |
| GPU window | 90 min | 0 |
| Hosted API | $5.00 | $0.00 |
| Paid calls | ? | 0 |

`evidence/runtime_budget.json` and `evidence/spending_ledger.json` are the
machine-readable records. Because elapsed time was not instrumented per phase,
the time values are estimates and labelled as such.

## Matched conditions

- Stage C used one loopback mock, sequential arms, identical request sizes and
  concurrency, 2 repetitions per cell. Warm-up was not separated; results are
  medians and labelled noisy.
- Q2 comparisons are reused frozen evidence, not re-executed; they are
  development-visible and never presented as fresh Q3 task evidence.
- LiteLLM probes used a fixed loopback response and no external network.
- Arm order effects were not randomized for the already-completed Stage C;
  this is a limitation, not a hidden correction.

## Exclusions and corrections

- Q1 contaminated concurrent run remains excluded from Q1 evidence.
- Q2 evidence remains as frozen; Q3 adds analysis, not reinterpretation.
- Q3 local Linux binaries and race used a build-only `x/sys v0.47.0`
  substitution because the `v0.22.0` archive was unavailable offline. Repository
  `go.mod` is unchanged; Windows binaries use declared dependencies.
- No task, verifier or previously reported result was changed.

## Statistical posture

- Paired Q2 tests use exact McNemar; no equivalence claim is made from
  nonsignificance.
- Stage C differences below ~10?15% are treated as host noise.
- All subgroup and first-divergence labels remain exploratory unless a
  controlled GPU replay confirms them.

## Frozen hypotheses and margins

Primary/secondary hypotheses and margins are fixed in
`evidence/frozen_hypotheses.json` before any GPU/live execution. They must not be
changed after observing Q3 outcomes.
