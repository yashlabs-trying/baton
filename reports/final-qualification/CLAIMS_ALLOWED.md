# Claims allowed for launch

Scope for every claim: Qwen2.5-7B-Instruct-AWQ on vLLM 0.34.0, one RTX 2000
Ada 16 GB, gateway on the same host, Baton 0.2.0-ascension-fq (21cfcbb).
Claims about other models, runtimes or hardware need their own runs.

## Allowed (with the evidence that supports each)

| Claim | Evidence |
|---|---|
| Baton in transparent mode does not change agent task outcomes compared with calling vLLM directly. | Phase B: 60 paired runs, 0 wins / 0 losses vs Direct (`AGENT_CORRECTNESS.md`) |
| Adds about 1 ms to time-to-first-token at concurrency 1 on live inference, and delivers the same throughput as Direct vLLM at concurrency 1–32. | Phase D: TTFT p50 39 vs 38 ms; RPS within 0.5% (`COMPETITIVE_BENCHMARK.md`) |
| Same live latency and throughput as Bifrost; lower latency and higher throughput than LiteLLM's default proxy (TTFT p50 +24 ms vs +1 ms at c=1; −21% throughput for LiteLLM at c=32). | Phase D |
| Uses about 20–27 MiB of memory under live load, versus about 290–300 MiB for Bifrost and 550 MiB for LiteLLM in this setup. | Phase D `/proc` RSS |
| Streams correctly: 1,520 of 1,520 live streamed requests completed with `[DONE]` and full output. | Phase D |
| Optional `write_file` escape repair raised verified task success from 20/60 to 32/60 on the qualification tasks, with no task lost, for this model and runtime. Off by default. | Phase B, pre-registered rule met; same result client-side (arm E) |
| Optional per-tenant cache isolation removes cross-tenant prefix-cache reuse on vLLM while keeping each tenant's own reuse. | Phase F: other tenant 0 vs 2,432 hit tokens |
| Keeps tool catalogs of 500–1,000 tools answerable inside a 16k context (experimental): 75–86% exact tool choice with k16 where sending the full catalog fails 100% of the time. | Phase E |
| Client disconnects and backend timeouts cancel the upstream generation (vLLM running requests back to 0 within 0.22 s / 1.5 s). | Phase G3/G4 |
| Returns structured 400/401/413 errors for malformed, unauthenticated and oversized requests, and does not echo credentials in error bodies. | Phase G5, leak scan |

## Not allowed

| Claim | Why |
|---|---|
| "Baton makes inference faster" / any N× speed-up over vLLM or Bifrost | Live throughput equals Direct; the 7,340 vs 1,805 req/s figures are mock-upstream gateway-only numbers and must always be labelled that way |
| "Improves prefix-cache hit rate" or "lowers cached latency" | Phase F: identical hits through every arm; no Baton cache mechanism on one replica |
| "Fixes tool-call errors" in general | Only the double-escaped `write_file.content` pattern, opt-in, for one model/runtime; 6/1,326 false repairs on single-line content |
| "Tool selection without accuracy loss" or "≥ 99% tool retention" | Retention 91–97% (k16) at 100–1,000 tools; k8 loses accuracy at 20 tools |
| "Safer for agents than calling the model directly" | Strict mode ends agent loops with HTTP 502 on invalid model tool calls that Direct would deliver (F-1) |
| "Eliminates 502s" / "the championship 502s are fixed" | ASC-001 is unresolved; not reproduced, not attributed |
| "Production-proven" | One pod, one model, ~70 minutes of live load |
| Anything about TensorZero or Agentgateway | Not measured |
