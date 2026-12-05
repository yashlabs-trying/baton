# Claims allowed — release candidate 0.3.0-rc.1

Supersedes `reports/final-qualification/CLAIMS_ALLOWED.md` for the release.
Live claims are scoped to Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0, one RTX 2000
Ada 16 GB, gateway on the same host (final qualification, Baton `4433b7e`;
the RC changes no valid-output path, see `FINAL_BENCHMARKS.md`).

## Allowed

| Claim | Evidence |
|---|---|
| Transparent mode does not change agent task outcomes compared with calling vLLM directly. | FQ Phase B: 0 wins / 0 losses in 60 paired runs |
| Adds about 1 ms time-to-first-token at concurrency 1 on live inference and delivers the same throughput as direct vLLM at concurrency 1–32. | FQ Phase D |
| Same live latency and throughput as Bifrost; lower latency and higher throughput than LiteLLM's default proxy in the same setup. | FQ Phase D |
| Uses about 20–30 MiB of memory under live load (Bifrost ~290–300 MiB, LiteLLM ~550 MiB in the same setup). | FQ Phase D |
| Invalid model tool calls are returned to the agent unchanged and flagged by default, never turned into a 5xx; calls a credential may not use are never delivered. | RC replay of 18 recorded events (0 × 502, 36/36 delivered byte-identical); fuzzing |
| HTTP semantics: 422 for unusable model output, 429 per credential, 503 gateway overload, 504 deadlines, 502 only for upstream failures. | RC tests, fault matrix 27/27 |
| Client disconnects and deadlines cancel the upstream generation. | FQ G3/G4; RC fault matrix (`UpstreamCanceled`) |
| The default upstream pool setting prevents the keep-alive close race that produces 502s through SSH tunnels with vLLM's 5 s keep-alive (0/960 vs 23/960 with a 90 s pool). | RC R-4 tunnel reproduction |
| Optional per-tenant cache isolation removes cross-tenant prefix-cache reuse on vLLM. | FQ Phase F |
| Optional escape repair raised verified agent tasks from 20/60 to 32/60 for this model/runtime, with 0 false repairs on a 2,258-case held-out corpus. | FQ Phase B; RC R-5 |
| Experimental tool selection keeps 500–1,000-tool catalogs answerable in a 16k context. | FQ Phase E |
| Gateway-only overhead (simulated instant upstream): sub-millisecond added p50 at low concurrency — always labelled "gateway-only, simulated upstream". | Ascension P1; RC gate |

## Not allowed

| Claim | Why |
|---|---|
| Any inference speed-up over vLLM, or an N× speed-up over another gateway on inference | live throughput equals direct vLLM; mock-upstream numbers measure gateway work only |
| Improved prefix-cache hit rate or cached latency | identical hits through every arm |
| "Fixes tool-call errors" in general | delivery of invalid calls is not a fix; the escape repair covers one pattern for one model/runtime, opt-in |
| "≥ 99% tool retention" or "selection without accuracy loss" | 97.4% at 100 tools (k16); not a target met |
| "The championship 502s are fixed" | mechanism reproduced and mitigated; the historical event is unattributed |
| "Safer than direct" for tool execution | Baton never executes tools; delivered invalid calls must still be validated by the client |
| Anything measured live on the RC binary | no live GPU run of the RC |
| Production-proven; other models, GPUs, multi-replica; TensorZero/Agentgateway | not measured |
