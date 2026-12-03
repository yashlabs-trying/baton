# 13 — Live resource request

**Status:** request only. Nothing live has been spent. The machine-readable version is `evidence/resource_estimate.json`.

## How the figures were derived

- First-call prompt tokens: exact, from the Qwen tokenizer on every development task.
- Calls per episode (3.85) and per-call growth: from the 13.6 Direct trajectories, plus the file contents each family reads.
- Wall time: the 13.6 mean of 10.3 s per episode, scaled by prompt size.
- Prices: the Phase 12 AICredits catalog snapshot. **These must be re-queried before spending.**
- Hosted token counts carry +20% on prompts and +50% on completions.

## Request

| Item | Tier 0: decisive screening | Tier 1: full Qwen campaign (B–E) | Tier 2: + cross-model |
|---|---|---|---|
| GPU | 1× ≥ 16 GB (RTX 2000 Ada as before) or 24 GB (L4/A10/4090) | same | same |
| Rental duration | **≈ 8 h** (6.7 h run + 1.5 h setup) | **≈ 20 h** (18.4 h + 1.5 h) | ≈ 20 h |
| Models | Qwen2.5-7B-Instruct-AWQ (vLLM 0.10.2, hermes) | same | + `qwen/qwen3-30b-a3b-instruct-2507`, `google/gemini-3.1-flash-lite` (optional: `mistralai/ministral-8b-2512`, `deepseek/deepseek-v3.2`) |
| Inference calls | 3,157 | 8,641 | + 2,818 (1,409 per hosted model) |
| Prompt tokens | 11.5 M (local) | 31.5 M (local) | + 12.3 M hosted |
| Completion tokens | 0.28 M | 0.76 M | + 0.37 M hosted |
| AICredits | INR 0 | INR 0 | **INR ≈ 242 core** (Qwen3-30B 65, Gemini Flash-Lite 177). With a 50% margin, request INR 363. Optional models add INR 261. |
| Composio connections | 0 | 0 | 0 required. Optionally 1 read-only GitHub connection, no writes. |
| Planned experiments | 16 Stage B conditions | + ≤ 8 replications, 3–5 holdout finalists, 1 combination | + cross-model check of finalists |
| Matched episodes | 784 paired task-repeats | 2,146 | + 700 |

## Notes

- The **lc** (large-catalog) family dominates tokens: 13.2 K prompt tokens on the first call. It is required for the T hypotheses. Hosted cost falls by about 70% if lc is excluded from the cross-model check.
- The last recorded AICredits balance (Phase 13.6) was **INR 191.60**. That is below the Tier 2 core estimate. Either top up the balance, or run Tier 2 with Qwen3-30B only (≈ INR 65).
- **Power:** at Stage D, 126 paired units per finalist detect only large effects. For example, a discordant split of 20:6 gives p ≈ 0.009. An effect of +5 pp is *not* reliably detectable.
- The harness refuses to start without an authorization file that names the endpoints, the models and the ceilings, and carries the exact confirmation string (`plans/authorization.TEMPLATE.json`).
