# GPU resource accounting

**GPU used once, provider cost not yet supplied.**

- GPU: NVIDIA RTX 4000 Ada Generation, 20,475 MiB, driver 595.112.07.
- Provider: user-supplied RunPod instance; external billing not visible in these artifacts.
- Services stopped: vLLM, four Baton arms, six capture proxies. GPU idle memory after stop: 2 MiB. Instance itself may still bill until the user terminates it.
- vLLM active interval measured during the successful run: approximately 18 minutes (API server process started 17:06, stopped 17:24).
- Campaign work: 16 tasks x 4 arms, 64 task executions, 195 upstream requests captured.
- Tokens by arm (prompt/completion): direct 11,883/1,392; LiteLLM 10,940/1,380; c30 11,883/1,392; Phase 8 11,883/1,392.
- GPU VRAM during service: model loaded with 0.85 utilization on a 20 GB card; exact peak not sampled continuously.
- Hosted API spend for this campaign: INR 0. Total hosted spend remains INR 5.67.

Stopping processes does not stop pod billing. The user must terminate the instance to end charges. Do not run another GPU campaign without a fresh cap.
