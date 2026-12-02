# Competitive scorecard

No competitor was executed in Phase 11; LiteLLM normal/reversal arms from Phase 10.7 remain unrun. Rows are capability comparisons from source inspection (`competitive_scorecard.json`).

| Capability | Baton (Phase 11) | LiteLLM 1.113.0 | SGLang router | Dynamo | llm-d |
|---|---|---|---|---|---|
| Replica placement with cache + load cost | yes (simulated evidence) | strategies without a token cost model; provider cache pinning | yes | yes (KV events) | yes (scorers) |
| Engine-level residency | estimated | — | indexer | events | approximate index / precise mode |
| Agent session headers | yes (opt-in) | not examined | sticky header | yes | session scorer |
| Tenant KV isolation | `cache_salt` (opt-in) | not found | not examined | not examined | not examined |
| Provider prompt-cache hints | **no** | **yes** | n/a | n/a | n/a |
| Transactional tool-call validation | yes | no equivalent examined | no | no | no |
| Gateway latency/memory vs LiteLLM | historical only (Phase 6–9), not re-measured | — | — | — | — |

Baton demonstrably outperforms LiteLLM on: nothing newly measured in this phase. LiteLLM is ahead on provider prompt caching and routing breadth.
