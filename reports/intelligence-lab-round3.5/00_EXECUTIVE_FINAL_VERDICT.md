# Round 3.5 executive final verdict

**Strong models solve the homogeneous large-catalog workload; catalog pruning preserves success and sharply reduces tokens. The adaptive policy did not improve on frozen k8. No new universal intelligence policy is justified.**

- Strong-model baselines: **Gemini 3.1 Flash Lite 12/12** after sanitizing provider-invalid tool names; **Qwen3-30B 11/12**. The earlier local Qwen2.5-7B floor was model-limited.
- Gemini sanitized token economics: full **14,815** tokens/success, k8 **8,108**, k2 **3,363**; all 12/12.
- Qwen3-30B: full **54,391**, k8 **15,015**, k2 **5,458**; all 11/12.
- Unsanitized Gemini full/k8 failed because Composio decoy tool names began with digits; this is a provider-compatibility/benchmark defect, not model intelligence. Sanitizing names produced 12/12.
- Adaptive rule selected k8-like behavior on the 24-task confirmation (24/24, 252,020 tokens) and **2/60** on the diverse cohort. It did not outperform frozen k8.
- k2 remains efficient on homogeneous catalogs but required recall is **78.3% overall / 60% multi-step**; not safe universally.
- Guided JSON remains a replicated structural signal from Round 3 (23/24 valid, 20/24 semantic); not integrated or cross-model qualified.
- Cache/compute, combined Baton, dependency/selective restoration and real enterprise workflows remain **NOT TESTED/BLOCKED**.
- AICredits actual delta: **INR 17.937144**; credits **INR 173.66**. Local GPU observed **30.4 min**. **GPU termination not confirmed.**
- **Final policy: round2 k8 reference; no production integration; sealed holdout untouched.**
