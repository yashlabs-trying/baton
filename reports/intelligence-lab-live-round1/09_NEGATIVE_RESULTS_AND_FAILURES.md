# Negative results and failures

- **Operational configuration failure:** the first gateway run used the lab adapter's default `EMPTY` key, so LiteLLM/Baton returned 401 on 84 calls. Those rows have zero tokens and are excluded from model comparisons. The corrected rerun is authoritative.
- **Native guided JSON:** no benefit on 8 easy JSON tasks; ordinary and guided both 8/8 valid and 6/8 semantic.
- **Completion contract:** 9 triggers, 0 extra successes, +31,006 tokens, +11 calls.
- **Typed JSON tool:** 8/24 vs 7/24, 7 wins/6 losses, +26,215 tokens, +8 calls; no defensible net gain.
- **Compact schemas:** 3/4 vs 2/4 but tokens/success worsened (29,953 vs 26,172).
- **MASI recover:** fresh-partition parity 8/28; no generic gain.
- Direct failures were mostly missing final artifacts (10), invalid JSON (4), wrong code/values (5) and two transport/interface errors. These are model/agent limitations, not automatically gateway-controllable.
- No claim is made that the JSON reminder, pruning, normalization or any other screened mechanism generalizes beyond this development set.
