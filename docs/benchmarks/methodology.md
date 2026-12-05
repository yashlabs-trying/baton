# Benchmark methodology

Rules every published Baton number follows:

1. **Live and simulated numbers are separate.** Only live runs (a real model
   generating tokens) say anything about latency or throughput a user sees.
   Mock-upstream runs measure gateway work only and are always labelled
   "gateway-only".
2. **Same conditions for every arm.** Same host, same upstream, same request
   set; arm order shuffled per round; medians or pooled results over
   repeated rounds.
3. **Correctness is part of the measurement.** A request counts as successful
   only if it completed correctly (streams: `[DONE]`, a finish reason, no
   error frame, non-empty text; agent tasks: the produced files pass a verifier
   run in a sandbox).
4. **Pre-registration where a decision depends on it.** Agent-task arms, the
   escape-repair rule and the release regression thresholds were frozen
   before the runs that judged them.
5. **Results where another system wins are published.** If a competitor is
   faster on a metric, the table says so.
6. **Raw data is kept.** Every number links to raw files in `reports/`,
   including failed experiments and runs that were discarded with a reason.

## Live inference (final qualification, Phase D)

| Item | Value |
|---|---|
| Hardware | one RunPod pod, 1× NVIDIA RTX 2000 Ada Generation 16 GB |
| Inference | vLLM 0.34.0, prefix caching on, CUDA graphs on, `--max-model-len 16384`, Hermes tool parser |
| Model | Qwen2.5-7B-Instruct-AWQ (weights pinned by SHA-256 in the reproducibility record) |
| Arms | Direct vLLM; Baton `0.2.0-ascension-fq` (transparent config); Bifrost 2.7.0 (`1b9b36d`, CGO build); LiteLLM 1.112.1 (proxy, 1 worker, defaults) |
| Placement | gateways, vLLM and load generator on the same pod (shared CPU, equal for all arms) |
| Workload | streaming chat, ~740-token prompt, `max_tokens` 96, temperature 0, `stream_options.include_usage` |
| Concurrency | 1, 4, 8, 16, 32 closed-loop workers; 10/12/24/48/96 requests per run |
| Rounds | 2, arm order shuffled per (round, concurrency), seed 20261205 |
| Metrics | TTFT, inter-token latency, end-to-end latency, req/s, output tok/s; gateway CPU (`/proc` utime+stime of the gateway process tree / successful requests, includes idle background CPU) and RSS |

Not run: TensorZero and Agentgateway (not operational on the pod).

## Gateway-only overhead (Operation Ascension P1)

| Item | Value |
|---|---|
| Host | 2 vCPU; each gateway pinned to CPU 0, mock upstream and load generator to CPU 1 |
| Upstream | `perfmock`, answers immediately |
| Load generator | `tools/apex/loadgen`, validates every response |
| Arms | Direct (mock alone), Baton `0.2.0-ascension-p1` (auth on, metrics on, strict), Baton + tool catalog, Bifrost 2.7.0 (default plugins, config and log stores off, auth off — its auth needs a config store), LiteLLM 1.112.1 (1 worker, master key on) |
| Design | 3 rounds × 10 s (+2 s warm-up) per scenario, arm order reshuffled per round, medians |
| Check | Bifrost with its published tuning (`initial_pool_size` 10,000, `buffer_size` 15,000) measured separately: within 5% of default |

## Agent task correctness (final qualification, Phase B)

| Item | Value |
|---|---|
| Tasks | 30 file-producing coding and data tasks (20 original + 10 fresh controls frozen before the run) |
| Repetitions | 2 per arm, cyclic Latin-square order |
| Arms | A Direct; B LiteLLM; C Baton transparent; D Baton + escape repair; E Direct + the same repair client-side; F Direct + `parallel_tool_calls=false`; S2 Baton + `parallel_tool_calls=false` |
| Sampling | temperature 0, seed 123 (vLLM batching makes outputs not bit-reproducible; outcomes were identical across repetitions) |
| Verification | unmodified verifier in a bubblewrap sandbox on a separate host (the pod forbids user namespaces); no generated code ran on the pod |
| Statistics | Wilson 95% intervals; paired win/loss/tie against A; exact sign test on distinct discordant tasks |

## Release regression gate

`scripts/release_gate.sh` with `BASE_REF` set to the qualification commit
builds both binaries identically, runs them against the same mock upstream in
randomized order (3 repetitions × 10 s per point) and compares against
pre-registered thresholds in `tools/apex/perf_thresholds.json`: throughput ≥
0.95×, p50 ≤ 1.05× + 0.2 ms, p99 ≤ 1.15× + 1 ms. The gate also runs the full
test suite, the race detector, fuzzing, the network fault matrix, the
qualification smoke, the selector differential, the container smoke and the
reproducible release build.

## Known limitations of the evidence

- One model, one GPU type, one host, about 70 minutes of live load.
- Gateways shared the CPU with vLLM and the load generator in live runs;
  gateway-only runs used a 2-vCPU host.
- Gateway-only streaming numbers are low-confidence (the upstream core
  saturates near 1,000 streams/s; Baton A/B runs differed by 20–30%).
- Live numbers belong to the qualification build, not the release build.
