# Benchmarks

Baton publishes four kinds of measurement and never mixes them:

| Kind | What it answers | What it cannot answer |
|---|---|---|
| [Live GPU inference](live-inference.md) | What does a client see with a real model behind Baton? | anything about other models, GPUs or runtimes |
| [Gateway-only overhead](gateway-performance.md) | How much work does the gateway itself do per request? | inference speed — the upstream is a mock that answers instantly |
| [Agent task correctness](agent-correctness.md) | Does Baton change whether agent tasks succeed? | general model quality |
| [Stress and regression](stress-and-regression.md) | Is the release as fast and as robust as the qualified build? | live behaviour of the release build |

How the runs were designed and what was controlled: [methodology](methodology.md).
How to rerun them: [reproducibility](reproducibility.md). Raw data lives in
[`reports/`](../../reports/README.md); every chart here is generated from it by
[`benchmarks/charts/make_charts.py`](../../benchmarks/charts/make_charts.py).

> **Build measured.** Live results come from the qualification build
> (`0.2.0-ascension-fq`, binary from commit `21cfcbb`; the frozen
> qualification commit `4433b7e` has identical Go code). Release
> `0.3.0-rc.1` was not re-run on a GPU. Its valid-output path is unchanged and
> it matched `4433b7e` on 60 of 60 gateway-only regression checks.

## Headline results

### Live inference: same latency and throughput as direct vLLM, a fraction of the memory

vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, one NVIDIA RTX 2000 Ada 16 GB, gateways
on the same host, streaming, 380 requests per arm.

<p align="center"><img src="../../assets/benchmarks/live_ttft_p50.svg" alt="Median time to first token by concurrency: Direct vLLM 38/56/112/155/242 ms, Baton 39/71/110/173/280 ms, Bifrost 40/72/113/166/256 ms, LiteLLM 62/126/188/297/498 ms at 1/4/8/16/32 clients" width="720"></p>

<p align="center"><img src="../../assets/benchmarks/live_throughput_c32.svg" alt="Throughput at 32 clients: Direct vLLM 11.35, Baton 11.39, Bifrost 11.41, LiteLLM 9.00 requests per second" width="720"></p>

<p align="center"><img src="../../assets/benchmarks/live_gateway_memory.svg" alt="Peak gateway RSS during the 32-client live runs: Baton 27 MiB, Bifrost 303 MiB, LiteLLM 552 MiB" width="720"></p>

<p align="center"><img src="../../assets/benchmarks/live_gateway_cpu.svg" alt="Gateway CPU per request at 32 clients: Baton 14.7 ms, Bifrost 27.3 ms, LiteLLM 73.2 ms" width="720"></p>

Where another gateway did better: **Bifrost's median TTFT was lower than
Baton's at 16 clients (166 vs 173 ms) and 32 clients (256 vs 280 ms)**; at
32 clients Baton's p95 was lower (301 vs 349 ms). These differences are within
the run-to-run spread; the GPU is the bottleneck for all three. Details and
per-concurrency tables: [live inference](live-inference.md).

### Gateway-only: lowest overhead of the gateways measured

<p align="center"><img src="../../assets/benchmarks/gateway_only_throughput.svg" alt="Gateway-only throughput, 1 KiB requests, 32 clients, one CPU core per gateway: mock upstream alone 11,016, Baton 7,340, Bifrost 1,805, LiteLLM 61 requests per second" width="720"></p>

Simulated upstream; one CPU core per gateway; Bifrost with default plugins and
no auth; LiteLLM with one worker. Not an inference result.
[Details and caveats](gateway-performance.md).

### Agent tasks: transparent by default; one opt-in repair helped one model

<p align="center"><img src="../../assets/benchmarks/agent_task_success.svg" alt="Verified agent task success out of 60: Direct vLLM 20, LiteLLM 20, Baton transparent 20, Baton with escape repair 32, Direct with the same repair in the client 32, Direct with sequential calls 22, Baton with sequential calls 22" width="720"></p>

Baton in its default configuration changed no task outcome (0 wins, 0 losses
in 60 paired runs). The opt-in `write_file` escape repair fixed one
model-specific failure; the same rule applied in the client gave the same
result. [Details](agent-correctness.md).

## What these results do not show

- Baton does not make inference faster; no result here is a speed-up over vLLM.
- One model family, one GPU type, one host. Other setups need their own runs.
- TensorZero and Agentgateway were not measured.
- No multi-replica, multi-node or long-running production measurement exists.
