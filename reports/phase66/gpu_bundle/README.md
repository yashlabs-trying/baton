# Qualification 2 GPU bundle

Frozen deployment for the 90-minute Q2 GPU block. Do not edit after activation.

## Layout

- `bin/` — linux/amd64 Baton phase 6.6 + batonctl
- `configs/` — Baton native / native-envelope / raw no-repair / raw deterministic,
  LiteLLM minimal/resilience
- `qual2/` — fresh 160-task manifest, native runner, direct-raw runner, verifier,
  tool schemas
- `profiles/models/qwen2.5-7b-instruct-awq` — pinned Qwen template for direct raw
- `scripts/` — setup, start, smoke, run, retrieve, cleanup

## Arms

A direct native, B LiteLLM minimal, C Baton native, D **direct raw** (Jinja
template + `/v1/completions`), E LiteLLM raw where supported, F Baton raw
no-repair, G Baton raw deterministic, H Baton native envelope recovery.

Direct raw uses the same pinned template, tool objects, arguments-as-object
assistant history, generation parameters and verifier as Baton raw. It does not
use Baton at runtime.

## Run

1. Upload bundle; `scripts/setup.sh`.
2. `scripts/start_vllm.sh`, `scripts/start_litellm.sh`, `scripts/start_baton.sh`.
3. `scripts/smoke.sh`; verify native tool call and direct-raw render.
4. Calibrate with `LIMIT=3 scripts/run_agent.sh`; choose tier from time only.
5. Run paired arms; keep direct/raw/native ordering counterbalanced.
6. `scripts/retrieve.sh`; verify SHA; `scripts/cleanup.sh`; terminate pod.

Single 16 GB GPU, vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, max-model-len 16384.
Do not start a second backend or model.
