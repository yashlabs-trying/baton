# GPU causal pilot

Live four-arm pilot on 2026-12-01, using the first 16 tasks of `q2_pilot_manifest.json`.

- GPU: NVIDIA RTX 4000 Ada Generation, 20,475 MiB
- Runtime: vLLM 0.10.2, torch 2.8.0+cu129, transformers 4.56.2
- Model: Qwen2.5-7B-Instruct-AWQ, served as `qwen2.5-7b-instruct-awq`
- Decoding: temperature 0, seed 123, max_tokens 1024, native tool calls, Hermes parser
- Arms: direct vLLM, LiteLLM OpenAI shim, Baton c30 native, Baton Phase 8 native
- Capture: byte-level request and raw upstream response JSONL for every arm

## Results

| Arm | Success | Prompt tokens | Completion tokens | Wall s |
|---|---:|---:|---:|---:|
| Direct vLLM | 1/16 | 11,883 | 1,392 | 23.98 |
| LiteLLM shim | 15/16 | 10,940 | 1,380 | 25.13 |
| Baton c30 native | 1/16 | 11,883 | 1,392 | 24.30 |
| Baton Phase 8 native | 1/16 | 11,883 | 1,392 | 23.82 |

Fifteen failures in each direct/Baton arm are `SyntaxError: unexpected character after line continuation character`, caused by literal `\n` inside the generated file content.

## Causal observation

For task `q2_create_001`, direct and both Baton arms send `additionalProperties:false` in each tool schema. LiteLLM strips it. The raw upstream responses differ:

- Direct/Baton raw arguments contain `def q2_create_001():\\n    return 155`; one JSON parse yields literal backslash-n.
- LiteLLM raw arguments contain `def q2_create_001():\n    return 155`; parsing yields a real newline.

This is an upstream model-generation effect, not client-side post-processing: the captured response is what vLLM returned to LiteLLM. The only semantic prompt difference observed is LiteLLM's removal of `additionalProperties:false`, saving 15 prompt tokens on the first turn (323 vs 308). Strict schema fidelity therefore triggers Qwen 2.5 AWQ to double-escape newlines in tool arguments under this runtime.

## Interpretation

This reproduces the historical direction and magnitude (16-task pilot: 6.25% vs 93.75%) and identifies the mechanism at high confidence for this checkpoint/runtime. It does not yet isolate the effect with a direct, non-LiteLLM sanitized-schema arm, nor reproduce the historical vLLM 0.34.0 stack. The historical 24-task 0/24 vs 23/24 result remains the stronger sample.

## Files

- `direct_native.jsonl`, `litellm_native.jsonl`, `c30_native.jsonl`, `p8_native.jsonl`: per-task outcomes
- `direct.jsonl`, `litellm.jsonl`, `c30n.jsonl`, `p8n.jsonl`: captured upstream requests/responses
- `causal_finding.json`: machine-readable summary
- `environment.txt`: runtime and GPU details
