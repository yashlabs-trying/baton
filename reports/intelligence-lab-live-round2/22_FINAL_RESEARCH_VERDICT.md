# Final research verdict

## Strongest defensible claim
A bounded lexical tool-catalog shortlist with full-catalog restoration can substantially improve verified success and reduce tokens per success on large-catalog lookup workloads for Qwen2.5-7B:
- discovery 24/24 vs 10/24;
- independent confirmation 24/24 vs 15/24;
- 10,501 vs 31,895 tokens per success (-67.1%);
- 3.0 vs 3.6 calls per success;
- zero confirmation losses.

This is a **replicated development result**, not a production or sealed-holdout result.

## Other outcomes
- JSON reminder failed exact Stage C replication; reject.
- Python-literal normalization is a safe, narrow Level 3 recovery (3 wins/0 losses, one task family).
- Guided JSON is a strong structural-generation signal in an adversarial cohort (0/8 ordinary raw valid; 7/8 guided valid/semantic), but not yet replicated.
- Oracle subset is diagnostic and shows a large prompt/decision gap; deployable policies do not reach it.
- Completion, typed JSON, field-weighted and token-budget mechanisms are not justified.
- Cross-model and cache claims are absent.

## Production
No production integration. Freeze only the research lexical policy; preserve the sealed holdout for a separately authorized qualification.

**GPU termination is not confirmed.**
