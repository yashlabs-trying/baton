# GPU Runbook — Phase 1.5 Remaining Experiments

Status: causal matrix **completed** on 2026-11-29 (vLLM 0.34.0, RTX 2000 Ada). The
remaining items are recovery-cost optimization, a sealed set, real OpenCode tasks, and
optional SGLang/second-model validation. No GPU is currently allocated.

## Required environment

- 1× CUDA GPU, ≥16 GB VRAM, 50–100 GB disk.
- vLLM 0.34.0 (or the exact version under comparison) and `Qwen/Qwen2.5-7B-Instruct-AWQ`.
- Repository copy; Go 1.24; `/tmp/batonctl`.
- No change to model precision, sampling, task manifests, or verifiers between
  conditions.

## 1. Reproduce with full traces (30 min)

```bash
vllm serve Qwen/Qwen2.5-7B-Instruct-AWQ \
  --served-model-name qwen2.5-7b-instruct-awq \
  --enable-auto-tool-choice --tool-call-parser hermes \
  --max-model-len 8192 --gpu-memory-utilization 0.9 --seed 42

go build -o /tmp/baton ./cmd/gateway
go build -o /tmp/batonctl ./cmd/gatewayctl
/tmp/baton -config configs/pod7bg.yaml &          # native :8080
/tmp/baton -config configs/pod7bg_raw.yaml &      # raw :8091

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8000/v1 \
  --model qwen2.5-7b-instruct-awq --condition A --trace-dir reports/phase15/traces \
  --out reports/phase15/GPU_A_trace.json

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8080/v1 \
  --token gputest --model qwen2.5-7b-instruct-awq --condition F \
  --trace-dir reports/phase15/traces --out reports/phase15/GPU_F_trace.json

python3 benchmarks/agent/gpu_agent_eval.py --base-url http://127.0.0.1:8091/v1 \
  --token gputest --model qwen2.5-7b-instruct-awq --condition E \
  --trace-dir reports/phase15/traces --out reports/phase15/GPU_E_trace.json
```

Acceptance: A/F ≈ 40/50, E ≈ 47/50. If reproduction differs, report the deviation; do
not substitute a favorable run.

## 2. Decisive condition B — COMPLETED

Result: direct raw without recovery 40/50; with the same R4 instruction 48/50; Baton raw
with R4 47/50. The improvement is recovery-attributed. See

eports/phase15/CAUSAL_ATTRIBUTION.md. The commands below are retained for reproduction.

For each turn: take the exact messages, render with the pinned template, POST directly to
vLLM `/v1/completions` (no gateway), parse with the upstream Hermes parser, execute
tools, verify. Use the same task manifest and turn budget. This distinguishes:

- B ≈ 47 → generation/endpoint path explains the delta.
- B ≈ 40 → Baton's validation/recovery is necessary; run E/F/G isolation.

Artifacts: `CONDITION_B.json`, raw prompts and completions.

## 3. Fixed-seed divergence (15 min)

For `addfn-1` and one shared-success task, capture the same rendered prompt via:
- `/v1/chat/completions` with `return_prompt_text`, `return_token_ids`;
- `/v1/completions` with the same prompt and `return_token_ids`.

Repeat 5× at `seed=42`, temperature 0.1 and 0. Record prompt token IDs, output token IDs,
stop IDs, effective sampling, finish reason, logprobs. Compare first-divergence index.

## 4. Sealed + OpenCode (30 min)

- Freeze 25 new tasks before any gateway change; run A/F/E once; report separately from
  the original 50.
- Run 5–8 OpenCode tasks (inspect, edit, multi-file, bug fix, tests, multi-turn). Use
  `X-Baton-Session-Id`; record success, turns, calls, GPU seconds.

## 5. Cross-engine/model (optional, 1–2 h)

- SGLang same checkpoint, direct + Baton; strongest supported tool/structured config.
- One different-family 7–8B AWQ model, native profile only.
- SGLang Model Gateway only if it runs without new Baton architecture; otherwise BLOCKED.

## 6. Stop and account

```bash
pkill -x baton
pkill -f '[v]llm'
nvidia-smi --query-gpu=memory.used --format=csv
```

Record GPU wall time and, if a price is supplied, cost. Do not start paid resources
without explicit authorization.
