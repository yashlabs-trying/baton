# vLLM

**Status: live-qualified** — vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, Hermes tool
parser, prefix caching, one NVIDIA RTX 2000 Ada 16 GB, Baton on the same host
(qualification build `4433b7e`). Other vLLM versions, models and GPUs have
not been qualified.

Step-by-step setup: [first deployment](../getting-started/first-deployment.md).
Config: [examples/vllm/baton.yaml](../../examples/vllm/baton.yaml).

## vLLM flags that matter

| Flag | Why |
|---|---|
| `--served-model-name <name>` | must equal `backend.model` in Baton |
| `--enable-auto-tool-choice --tool-call-parser <parser>` | required for tool calls on Baton's native path; the parser must match the model (`hermes` for Qwen2.5 and Hermes 3, `llama3_json` for Llama 3.1) |
| `--max-model-len` | Baton does not count tokens; vLLM rejects prompts above this |
| `--api-key` | optional; then set `backend.api_key_env` in Baton |
| `--host 127.0.0.1` | keep vLLM reachable only through Baton when they share a host |
| `--enable-prefix-caching` | agent turns resend long prefixes; Baton does not change cache behaviour |

## Baton settings that matter

- `model.execution: native` — vLLM renders the chat template and parses tool
  calls; Baton validates them.
- `backend.name: vllm` — selects the 4 s idle-connection timeout that avoids
  the keep-alive close race with vLLM's 5 s keep-alive.
- `security.max_concurrent` — size it near the number of sequences vLLM runs
  concurrently (`--max-num-seqs`); Baton answers 503 instead of queueing
  beyond it.
- `backend.cache_isolation.mode: tenant` (optional) — per-tenant `cache_salt`
  so tenants cannot share or probe each other's prefix cache.

## What was measured

TTFT and throughput equal to calling vLLM directly within run-to-run noise
(+1 ms TTFT p50 at 1 client); every one of 1,520 streamed requests across the
four arms completed; client disconnects stopped generation within 0.22 s.
Full results: [live inference](../benchmarks/live-inference.md).

## Raw path on vLLM

Baton's raw path (`execution: raw`: Baton renders the template and parses
Hermes blocks from `/v1/completions`) works with vLLM for the Qwen2.5
profiles, but it has not been live-tested on vLLM. Prefer `native`.
