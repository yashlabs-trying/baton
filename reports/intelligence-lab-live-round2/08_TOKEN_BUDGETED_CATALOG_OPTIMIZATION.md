# Token-budgeted catalog optimization

- `token_budget_prune_6k` uses a greedy BM25 shortlist under an approximate 6,000-token budget, with full-catalog restore on a pruned-tool call.
- Discovery: 23/24, 443,838 tokens, 19,297 tokens/success; lexical k=8 was 24/24, 254,252 tokens, 10,594 tokens/success.
- Confirmation: 24/24, 478,302 tokens, 19,929 tokens/success; lexical 24/24, 252,020 tokens, 10,501 tokens/success.
- The token-budget policy did **not** outperform fixed top-k lexical selection on this corpus; its approximate cost model kept too many tools or retained irrelevant ones.
- A production selector should use actual tokenizer costs and a quality guard; those were not established here.
