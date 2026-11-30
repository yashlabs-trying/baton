# Qualification readiness (five-hour BatonBench)

Date: 2026-11-30.

## 1. Integrated system

- **Primary entrypoint:** `benchmarks/batonbench/` (deterministic correctness,
  agent, recovery, reliability, security, comparative report, diagnosis).
- **CPU performance/overload/retry harness:** `benchmarks/claude_harness/`
  (vendored round-2 mock/loadgen/goref + Phase 6.5 Baton adapters).
- Both use the same Baton binary and HTTP interfaces; BatonBench does not import
  Baton. The actual binary was wired in this phase.

Arms available:

| Arm | Harness |
|---|---|
| A direct mock | BatonBench + Claude harness |
| B LiteLLM minimal | Claude harness (1.111.1) |
| C LiteLLM resilience | Claude harness |
| D LiteLLM Rust gateway | supported non-stream/no-tools only; 501 otherwise |
| E Baton transparent (deterministic repair, recovery off) | both |
| F Baton advanced recovery (opt-in) | BatonBench |
| G goref | Claude harness, reference only |

## 2. 300-minute budget (frozen)

| Block | Minutes |
|---|---:|
| CPU correctness/protocol/agent/recovery/security (BatonBench + harness) | 90 |
| CPU performance, overload, retry, sessions, large bodies | 90 |
| GPU real-agent, streaming overhead, context, recovery arms | 90 |
| Contingency / rerun one failed arm | 30 |
| **Total** | **300** |

GPU block is not executed in Phase 6.5 and no credits were consumed.

## 3. Real-agent design

- Paired tasks: direct inference vs Baton transparent vs Baton recovery, same
  vLLM/SGLang server, fixed model/quantization/context/sampling.
- Include direct and recovery-disabled arms so recovery is causally attributed.
- Calibrate task count to the 90-minute GPU budget; freeze the manifest before
  the run. Current estimate: 20–30 tool-use tasks at temperature 0 with
  programmatic verifiers, one run per arm; cut to 20 if the GPU block overruns.
- A separate sealed championship manifest is withheld; the five addfn tasks are
  development-visible and cannot count as sealed evidence.

## 4. Readiness checklist

| Item | Status |
|---|---|
| Actual Baton wired into independent harness | **yes** |
| Matched LiteLLM 1.111.1 baseline (CPU) | **yes** |
| LiteLLM commit SHA verified | **no** — GitHub unreachable; wheel hash recorded |
| LiteLLM Rust gateway tested on supported slice | **yes** (non-stream/no-tools) |
| BatonBench local profile | **pass** (correctness/recovery/reliability/security GO) |
| CPU perf/overload/retry/session evidence | **yes** |
| Tool repair fixtures | **5/5** deterministic; native content path open |
| Streaming integrity 1,000+ cases | **10,000** index-less fragmentations pass |
| Recovery budget enforcement | **yes** (one layer; regen off default) |
| Error-class/Retry-After fidelity | **yes** |
| Overload bounded | **yes** (goodput ~98% peak) |
| Real qualification task partition frozen | **no** — must be authored/frozen |
| GPU block executed | **no** — not permitted this phase |
| Sealed championship manifest | **no** — reserved |

## 5. Commands

```bash
# correctness / agent / recovery / security (local deterministic)
python -m benchmarks.batonbench --profile local \
  --conditions direct,baton,baton_recovery

# CPU overhead, streaming, overload, retry, sessions (WSL harness)
python3 benchmarks/claude_harness/phase65/phase65_bench.py optimized \
  direct,baton,baton_recovery
python3 benchmarks/claude_harness/phase65/phase65_overload.py optimized baton
/home/yashs/baton65-research/venv-litellm/bin/python \
  benchmarks/claude_harness/phase65/phase65_retry.py optimized 4 baton

# qualification (only with a live shared backend, LiteLLM, frozen tasks)
python -m benchmarks.batonbench --profile qualification --allow-qualification \
  --conditions direct,litellm,baton,baton_recovery \
  --backend-url "$INFERENCE_BASE_URL" --litellm-url "$LITELLM_BASE_URL"
```

## 6. Verdict

The kit is **structurally ready and locally calibrated** but **not executable as
a qualification claim** until (a) LiteLLM commit provenance is verified or
accepted as a wheel-pinned limitation, (b) a real qualification task partition is
frozen, and (c) the GPU block is authorized. It is ready to run the CPU block now.
