# Phase 13.6 executive verdict

**Measured verdict: historical causal advantage preserved; no fresh-task intelligence advantage demonstrated; gateway performance mixed; external tools blocked; not championship-ready.**

- Integrated Phases 13 and 13.5 into `baton-phase13.5-integrated` at `4672f65`; production source matched the supplied Phase 13.5 tree. Only the expected Phase 12 reports and two executable-mode differences remained.
- Added and committed one isolated P0 correctness fix before measurement: `propertyNames` enforcement (`877907f`). The bug was reproduced: four negative fixtures were accepted before the fix and rejected after it.
- Real GPU: RTX A4000 16 GB, driver 595.112.07, CUDA 13.2, vLLM 0.10.2, Qwen2.5-7B-Instruct-AWQ, Hermes, 16,384 context, native prefix caching. Chat-template SHA-256 matched the registered profile exactly.
- Historical 16-task partition: Direct **1/16**, LiteLLM **1/16**, Baton-off **1/16**, Baton MASI **15/16**. This is a large, reproduced causal effect of the model-facing schema transformation, not gateway overhead alone.
- Fresh 27-task matched block: Direct **10/27**, LiteLLM **10/27**, Baton MASI **7/27**, Baton-off **8/27**. Baton had 4 direct-only losses and only 1 Baton-only win. This is a negative fresh-task result. Two Baton runs hit a 502 `backend_unreachable`/EOF; four did in the Baton-off run.
- Hosted AICredits: only two model families completed. Gemini was 3/4 for all arms. Mistral was Direct 4/4, Baton 4/4, LiteLLM 3/4. Actual hosted spend was **INR 1.317184**.
- Cache: all arms issued 1,187-1,193 prompt tokens on the probe; every arm hit 1,184 cached tokens on repeat. Baton warm latency was 920 ms vs Direct 537 ms and LiteLLM 2,216 ms in the measured cell.
- Gateway: at 64-way concurrency, Direct 682/596/227 rps and Baton 608/483/182 rps for 1 KiB/100 KiB/1 MiB; one-worker LiteLLM 62/59/44 rps. Baton's p95 was higher than Direct's.
- Composio: **BLOCKED**. No Composio API key or connected account was supplied in this phase; zero real application workflows executed.
- Multireplica telemetry, live memory-admission head-of-line blocking, direct-transformed MASI control and the full schema oracle were not completed. These are explicit gaps, not passes.
- GPU services stopped at **05:33:19 UTC** after about **55 minutes**; memory returned to 1 MiB. **Pod termination is not confirmed.**

**Do not initiate the 12-hour championship.**
