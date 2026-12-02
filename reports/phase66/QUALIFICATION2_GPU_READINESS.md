# Qualification 2 GPU readiness

## Frozen artifacts

| Item | Value |
|---|---|
| Baton commit/branch | `eacc46a` + Phase 6.6 changes on `feature/phase6.6-agent-efficiency` |
| Linux binary SHA-256 | `986e4124…` |
| Q2 manifest | 160 tasks, SHA-256 `d197f5e9…` |
| GPU bundle | `qualification2_gpu_bundle.tar.gz`, SHA-256 `04ec51c0…` |
| Direct raw baseline | `agent_runner_raw.py`, Jinja prompt equal to Baton raw |
| LiteLLM | 1.111.1, wheel hash recorded; commit unverified |

## Local gates

| Gate | Status |
|---|---|
| Build/vet/unit/race | **pass** |
| Upstream host/port disclosure | **fixed** in local build/tests |
| Token accounting contracts | **implemented/tested**; Q2 must verify raw usage on GPU |
| Direct raw baseline | **implemented/prompt-equivalent**; not yet GPU-run |
| Native/raw request differences documented | **yes** |
| Parser replay of Q1 outputs | **not possible** — Q1 transcripts absent; Q2 records them |
| Recovery positive/negative controls | **pass locally**; natural-failure benefit unverified |
| Context accounting | observe-only, tested; tokenizer early reject not implemented |
| Streaming regressions | **none in tests** |
| Gateway performance regression | fast path improves 1–4 MiB; small-body noise; no unexplained regression |
| Fresh qualification partition | **frozen 160 tasks** |
| GPU deployment bundle | **ready** |

## Required GPU

One NVIDIA GPU ≥16 GB VRAM (RTX 2000 Ada class), CUDA 12.x, ≥30 GB free disk,
vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ. Single replica; no prefix-routing claim.

## Verdict

**CONDITIONAL GO for Qualification 2 GPU activation** — after the user
authorizes a GPU window. Do not activate automatically.

Remaining blockers/limitations:
- Direct raw runner must be smoke-tested on the real vLLM completions endpoint.
- Raw usage accounting must be verified on GPU; if absent, label unknown.
- Q1 parser replay is impossible; Q2 transcripts will enable it.
- Native envelope recovery and context rejection remain opt-in/unverified live.
- 4 MiB target 30 req/s not met (21.6 measured).

No GPU was started in Phase 6.6.
