# Phase 10.7 GPU qualification plan

**NOT AUTHORIZED / NOT RUN.** One appropriate NVIDIA GPU, 90-minute cap, corrected candidate `a81b6f5` plus this report branch. Use `tools/phase10_5/safe_capture_proxy.py` only.

Priority: (1) runtime identity and proxy smoke; (2) A/B/D/E/F/G on the historical 16; (3) D/E fresh multiline; (4) escape controls; (5) matched LiteLLM subset; (6) evidence and shutdown. Stop if any invalid original-contract call is delivered, any restored representation differs from the manifest, or runtime identity mismatches.

Full commands, arms and stop rules: `reports/phase10.5/GPU_CAMPAIGN_CHECKPOINT.md` (updated by this phase). Do not run the 772-task plan without throughput calibration.
