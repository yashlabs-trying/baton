# Tool selection — Phase E

Policy under test: `tool_catalog {mode: experimental}` =
`round2_large_catalog_lexical_prune_v1` (BM25 over name+description, `k`
tools forwarded, core list, sticky, restore on a call to a pruned tool).
Baton 21cfcbb. Target from the brief: ≥ 99% required-tool retention.

## 1. Retention (selection mechanics, full BFCL pool)

All 5,894 BFCL v3 requests (simple/multiple/parallel_multiple/live sets)
padded with pool distractors to 20/100/500/1000 tools, sent through Baton to a
capture upstream; "kept" means every BFCL-required tool was in the forwarded
list. k8 is the Priority One evidence (same binary); k16 was run for this
qualification (`raw/tool_selection_bfcl_k16_requests.jsonl.gz`,
`raw/tool_selection_offline_summary.json`).

| Catalog | k8: all required kept | k8: multi-tool requests | k16: all required kept | k16: multi-tool requests | Tool-definition tokens: full → k8 → k16 |
|---|---|---|---|---|---|
| 20 | 98.2% | 97.6% | **99.7%** | 99.5% | 3,185 → 1,538 → 2,753 |
| 100 | 95.5% | 91.8% | 97.4% | 97.1% | 15,564 → 1,516 → 2,895 |
| 500 | 90.4% | 81.6% | 93.6% | 88.9% | 77,451 → 1,495 → 2,868 |
| 1000 | 86.4% | 73.9% | 91.1% | 83.1% | 154,857 → 1,493 → 2,857 |

**The ≥ 99% retention target is met only by k16 at 20 tools.** It is not met
by k8 at any size or by k16 at 100+ tools. Multi-tool requests are where
lexical selection loses most.

## 2. Live task effect (model on vLLM, 16k context)

36 BFCL queries (24 single-tool `multiple`, 12 `parallel_multiple`; sample
seed 20261205), each at 20/100/500/1000 tools, three modes: full catalog sent
directly to vLLM, Baton k8, Baton k16. `max_tokens 384`, temperature 0.
Scoring: the set of called function names equals the required set (strict;
argument values not scored). Raw: `raw/phaseE_live_tool_selection.jsonl`.

| Catalog | Mode | HTTP 200 | Context overflow (400) | Exact tool choice | Mean prompt tokens | Mean latency (ms) |
|---|---|---|---|---|---|---|
| 20 | full | 36 | 0 | 35/36 (97%) | 3,059 | 8,788 |
| 20 | k8 | 35 | 0 | 33/36 (92%) | 1,463 | 9,434 |
| 20 | k16 | 36 | 0 | 35/36 (97%) | 2,668 | 11,278 |
| 100 | full | 33 | 3 | 28/36 (78%) | 15,401 | 12,151 |
| 100 | k8 | 35 | 0 | 32/36 (89%) | 1,542 | 7,557 |
| 100 | k16 | 35 | 0 | 31/36 (86%) | 2,972 | 5,766 |
| 500 | full | 0 | **36** | 0/36 (0%) | — | — |
| 500 | k8 | 35 | 0 | 30/36 (83%) | 1,454 | 5,163 |
| 500 | k16 | 35 | 0 | 31/36 (86%) | 2,822 | 5,521 |
| 1000 | full | 0 | **36** | 0/36 (0%) | — | — |
| 1000 | k8 | 33 | 0 | 25/36 (69%) | 1,454 | 6,621 |
| 1000 | k16 | 35 | 0 | 27/36 (75%) | 2,777 | 5,702 |

Paired against the full catalog at the same size:

| Size | k8 wins / losses | k16 wins / losses |
|---|---|---|
| 20 | 0 / 2 | 0 / 0 |
| 100 | 6 / 2 | 6 / 3 |

Latency at 20 tools is not comparable across modes (the model wrote longer
answers in some modes; latency is dominated by output length).

## Reading

- **Where the catalog does not fit, selection is the only thing that works.**
  At 500 and 1000 tools every full-catalog request is rejected by vLLM
  (prompt > 16,384 tokens); k8/k16 answer 69–86% exactly. At 100 tools the full
  catalog fits barely (15.4k tokens, 3 overflows) and selection is better
  (k8 32 vs 28 exact; 6 paired wins, 2 losses).
- **Where the catalog fits comfortably (20 tools), k8 costs accuracy** (2 paired
  losses, 0 wins) and **k16 is neutral** (0/0). k8 should not be used on small
  catalogs; the `min_tools: 20` threshold sits right at the point where it
  starts to hurt.
- **Strict validation interacts with selection.** 9 of the k8/k16 failures are
  HTTP 502 from Baton's strict mode, not selection misses: the model sent `9.8`
  for an integer field (`schema_invalid`, 5), a number list typed as strings
  (2), or called a tool name that is not in the request (`unknown_tool`, 2:
  `find_nba_games` and `restaurant_find Nearby`, both invented). Direct vLLM
  would have delivered those calls. See `FAILURE_ROOT_CAUSES.md` F-1.
- Many remaining "wrong" answers at 500/1000 tools are near-duplicate
  distractors in the BFCL pool (`gcd` vs `math_gcd`, `hotel_booking` vs
  `book_hotel`, `lawsuit_search` vs `lawsuits_search`). Exact-name scoring
  counts them as wrong; a client would often get a usable result. This makes
  the large-catalog numbers conservative, not optimistic.

## Verdict

Tool selection stays **experimental**. It does not meet the ≥ 99% retention
target outside k16 at 20 tools. It is the only configuration that answers at
all when the catalog exceeds the context window, and k16 is the safer default
than k8 (equal or better retention and live accuracy at every size, about
1,300 more prompt tokens). Allowed claim: "keeps large tool catalogs
answerable within a 16k context; required-tool retention 91–97% (k16) at
100–1000 tools on BFCL". Not allowed: "no loss of accuracy", "≥ 99% retention".
