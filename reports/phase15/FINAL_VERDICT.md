# Phase 1.5 — Final Verdict

Date: 2026-11-29. Controlled GPU evidence: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ,
RTX 2000 Ada, seed 123, temperature 0, same 50 tasks.

## Verdict summary

| Dimension | Verdict | Basis |
|---|---|---|
| Architecture simplicity | **GO** | 93 production lines removed; 0 new deps/services/processes |
| Code quality | **GO** | Tests, vet, race pass; scanner waste removed; dead options removed |
| Causal attribution | **GO** | Recovery-attributed: 40→47/48 only with R4; parsers equal |
| Protocol reliability | **GO** | 1,227 fixtures, 0 false-valid; 940k fuzz; adversarial SSE/requests |
| Streaming correctness | **GO** | Every-byte SSE tests; commit gate; stream/non-stream equivalence |
| Recovery safety | **GO** | 10 live R4 attempts, 1 R5, 0 invalid calls delivered; bounded/pre-delivery |
| Real-agent success | **CONDITIONAL GO** | 1/1 verified OpenCode task; 50-task custom harness only |
| Execution efficiency | **NO GO** | 2.25–2.26 GPU-s/success vs 2.14–2.18; target 1.85 not met |
| GPU efficiency | **INCONCLUSIVE** | Only elapsed service time captured; no GPU-active/prefill/decode split |
| Gateway overhead | **GO** | +0.54–1.06 ms p95; admission allocation down 44% |
| Competitive differentiation | **CONDITIONAL GO** | Recovery gain is real (p=0.0078–0.0156); no cross-engine evidence |
| Cross-model generalization | **BLOCKED** | Qwen family only |
| Cross-engine generalization | **BLOCKED** | No SGLang / Model Gateway run |
| Production readiness | **NO GO** | Single node, no HA/RBAC/distributed limits |

**Overall: CONDITIONAL GO.** The causal question is closed. The remaining work is
efficiency of recovery, cross-engine/model validation, and production hardening—not
another protocol rewrite.

## Decisive causal result

| Condition | Success | Interpretation |
|---|---:|---|
| Direct native | 40/50 | baseline |
| Baton native | 40/50 | no task effect from the gateway |
| Direct raw, upstream parser | 40/50 | generation is not the cause |
| Baton raw, **no regeneration** | 40/50 | parser/validation alone is not the cause; 10 typed R5 |
| Direct raw + R4 instruction | **48/50** | recovery is sufficient with the upstream parser |
| Baton raw + R4 | **47/50** | recovery is the intervention; 10 R4, 1 R5 |

All A-vs-baseline differences are in the ten `addfn` tasks. The model emits malformed
single-quoted arguments; native vLLM silently returns them as content, Baton returns a
typed failure, and one bounded pre-delivery retry recovers 7–8 of 10. The Phase 1
"generation divergence" was an instrumentation artifact: non-stream recovery was not
counted. The metric is fixed (`E_METRICS.txt`).

## Performance

- Gateway hot-path overhead on GPU: +0.54/+0.61 ms non-stream, +0.98/+1.06 ms streaming
  TTFT at p95.
- Request admission decode: 169→84–93 µs, 99→55 KB, 1,750→699 allocs.
- Recovery cost: +17 turns, ~20.8 GPU-s for +7 tasks; marginal ~3.0 GPU-s/success.
- Stripped binary 11.37 MB; idle RSS 12.3 MB.

## What changed in Phase 1.5

- Removed dead/misleading options and code: `fast`, unimplemented partial batch, type
  coercion, unused capabilities, transaction buffer APIs, unused helpers. −93 production
  LOC, no dependency/service growth.
- Scanner validates but does not materialize string values; keys use a strict small
  unescaper. This is the measured hot-path win.
- Fixed non-stream recovery instrumentation and corrected R3/R4 labels.
- Added offline causal replay, task-pair analysis, profiles, load tests, and runbooks.

## Remaining, explicitly

1. **Recovery efficiency**: test a narrower recovery (schema-aware constrained retry or
   a restricted, non-eval single-quote literal parser) on sealed tasks. Adopt only if it
   preserves 47–48/50 and reduces GPU-s/success.
2. **SGLang + SGLang Model Gateway** on the same checkpoint.
3. **Second model family** (7–8B AWQ) native-only profile.
4. **OpenCode multi-task suite** and a frozen sealed 25-task set.
5. **Production hardening**: HA, distributed limits, RBAC, cache isolation, load/security
   testing.

No paid resources were initiated by this work; the user supplied the pod. The remaining
GPU-dependent items are documented in `GPU_RUNBOOK.md`.
