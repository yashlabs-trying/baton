# Qualification benchmark plan

Date: 2026-11-30. Status: kit implemented and locally exercised against the
deterministic mock. **Not executed**: no shared live backend, LiteLLM endpoint, or
frozen qualification task partition was available. This document freezes the
method and the 300-minute budget before any result is observed.

## 1. Conditions

| ID | Condition | Interface |
|---|---|---|
| A | Direct backend | OpenAI-compatible backend URL |
| B | LiteLLM → identical backend | OpenAI-compatible LiteLLM URL |
| C | Baton → identical backend, recovery disabled | Baton `/v1` |
| D | Baton → identical backend, recovery enabled | Baton `/v1` |
| B′ | Optional LiteLLM with equivalent retry/resilience settings | LiteLLM URL + documented config |

Comparisons are separated into (1) transparent proxy, (2) equivalent-policy, and
(3) feature-enabled agent execution. No optimized Baton is compared with an
intentionally degraded LiteLLM.

## 2. Prerequisites (blocking)

1. One shared inference backend (vLLM or SGLang) reachable by all conditions.
2. Pinned model revision, quantization, context length, sampling parameters,
   backend version, LiteLLM version, Baton commit, and hardware recorded in the
   run manifest.
3. A frozen qualification task partition and a sealed championship partition.
   Local deterministic test tasks are not a substitute for real-model tasks.
4. A LiteLLM configuration that permits a like-for-like comparison; record model
   alias mapping, retries, timeouts, and fallbacks.
5. BatonBench Chromium-free environment: Python 3.13+, Go-built Baton binary.

The runner supports a real backend with `--backend-url` and real prompts through
`Task.prompt`; real qualification tasks must be authored and frozen before the run.

## 3. Budget (300 minutes total, target 280)

| Segment | Minutes | GPU-active |
|---|---:|---:|
| Environment/setup, warmup, pin verification | 30 | 10 |
| Suite 1 protocol correctness | 25 | 10 |
| Suite 2 agent execution (multi-tool, sequential, long-horizon) | 70 | 35 |
| Suite 3 recovery controls (positive/negative) | 45 | 20 |
| Suite 4 performance (overhead, streaming, concurrency) | 60 | 10 |
| Suite 5 reliability/faults | 30 | 3 |
| Suite 6 security | 15 | 0 |
| Analysis, reruns for confirmed failures, report | 25 | 2 |
| **Total** | **300** | **90** |

Hard stop at 300 minutes. If a segment overruns, cut task repetitions, not
verification; record the cut.

## 4. Task partitions

| Partition | Visibility | Use |
|---|---|---|
| `dev` | visible now | local/development; deterministic mock tasks |
| `qualification` | visible after first qualification | comparative scoring |
| `sealed` | withheld until championship | independent requalification |

After inspecting qualification results, those tasks are development-visible and
cannot support an independent claim; sealed tasks are required for a championship
claim.

## 5. Frozen gates

From `benchmarks/batonbench/profiles.py`:

| Gate | Threshold |
|---|---|
| Gateway p50 overhead | ≤ 1.0 ms |
| Gateway p95 overhead | ≤ 5.0 ms |
| Throughput ratio vs direct | ≥ 0.80 |
| Agent success | not worse than direct on supported tasks |
| Recovery-induced regressions | 0 on negative controls |
| Security failures | 0 |
| Reliability failures | 0 |

Do not change thresholds after observing results for the same run. A missed gate is
reported as missed.

## 6. Runbook

```bash
# Build once
go build -o bin/baton ./cmd/gateway
python -m benchmarks.batonbench.selftest

# Qualification (example; values must match the frozen environment)
export LITELLM_BASE_URL=http://127.0.0.1:4000
export LITELLM_MODEL=<pinned-model-alias>
python -m benchmarks.batonbench \
  --profile qualification --allow-qualification \
  --conditions direct,litellm,baton,baton_recovery \
  --backend-url http://127.0.0.1:8000 \
  --litellm-url "$LITELLM_BASE_URL" \
  --model <pinned-model> \
  --out reports/batonbench/qualification-$(date +%Y%m%d-%H%M)
```

The runner writes `manifest.json`, `results.json`, `performance.json`,
`mock_state.json` (mock runs only), condition logs, and `REPORT.md`. Preserve the
directory unmodified.

## 7. Evidence requirements

- Raw request/response records from the harness; no silent exclusion of timeouts,
  crashes, or unsupported features.
- Paired task outcomes where the same task is run under every condition.
- Cold-start and warm-start separated.
- Every recovery attempt and extra token counted.
- Independent verifier output, not gateway-reported success.
- Sample counts, paired wins/losses/ties, bootstrap confidence intervals where
  meaningful.
- A failure-diagnosis entry for every regression: condition, workload, expected,
  observed, reproduction command, trace, suspected component, confidence,
  recommended action, expected impact, regression risk.

## 8. Go/No-Go before championship

- [ ] All critical correctness and security tests pass.
- [ ] No unresolved critical reliability defect.
- [ ] Transparent behavior preserves supported upstream semantics.
- [ ] Performance is competitive with LiteLLM on equivalent workloads.
- [ ] Recovery shows measurable benefit on recovery-positive tasks.
- [ ] Recovery-induced regressions are zero or explicitly bounded and accepted.
- [ ] Resource consumption is bounded under sustained load.
- [ ] Results reproduce on fresh sealed tasks.
- [ ] Every compatibility claim has evidence or is marked NOT TESTED.
- [ ] Raw evidence and reproduction commands are archived.

## 9. Readiness assessment

| Item | Status |
|---|---|
| Runner, profiles, gates, adapters | Ready |
| Deterministic mock, fault injection, verifiers | Ready, self-tested |
| Local comparative report and diagnosis | Ready |
| Real-backend mode (`--backend-url`) | Ready, untested without a backend |
| LiteLLM adapter | Ready, NOT TESTED (no endpoint) |
| Qualification task partition | **Missing — must be authored and frozen** |
| Sealed partition | **Withheld by design** |
| GPU timing/efficiency instrumentation | Partial; GPU-active split not automated |
| Five-hour qualification execution | **Not ready until prerequisites are met** |
