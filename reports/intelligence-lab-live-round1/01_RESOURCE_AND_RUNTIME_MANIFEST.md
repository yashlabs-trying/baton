# Resource and runtime manifest

- GPU: **NVIDIA RTX 2000 Ada Generation**, 16380 MiB, driver 595.112.07, CUDA 13.2.
- Inference: **vLLM 0.10.2**, Qwen2.5-7B-Instruct-AWQ, AWQ 4-bit, Hermes parser, native prefix caching, served as `qwen2.5-7b-instruct-awq`.
- Configured context limit: **16384** (not the offline 32K assumption). Chat-template SHA-256: `cd8e9439f0570856fd70470bf8889ebd8b5d1107207f67a5efb46e342330527f`. Model revision was not pinned.
- GPU observed 08:51:00–09:49:49 UTC (**58.8 min**); stopped services; GPU memory 2 MiB after stop. Termination not confirmed.
- Two live runs: main intervention screen (509 physical calls) and corrected gateway rerun (336 calls). The failed gateway configuration added 84 refused calls (401) with no inference; constrained JSON added 16 calls.
- AICredits expenditure: **INR 0**. Composio expenditure: **INR 0**; no external account operations were attempted.
- The corrected B/C/E arms used `api_key=local`. The first B/C/E run was discarded: 84 HTTP 401 responses, 0 tokens, 0 successful tasks, due to the lab adapter default `EMPTY` key.
