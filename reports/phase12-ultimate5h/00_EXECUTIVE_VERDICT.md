# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the historical Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong historical, fresh inconclusive. Safety: PASS WITH CONDITIONS. Competitive: INCONCLUSIVE. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live GPU results on the frozen 16 historical tasks:

| Arm | Success | Tokens | Turns | Wall |
|---|---:|---:|---:|---:|
| A direct original | 2/16 | 13,275 | 33 | 77.0 s |
| D Baton MASI off | 2/16 | 13,275 | 33 | 59.0 s |
| E Baton MASI on | 15/16 | 12,320 | 32 | 56.0 s |
| F direct transformed | 15/16 | 12,320 | 32 | 51.8 s |

A vs F: F wins 14, A wins 1, one tie-success; +81.25 pp. D vs E: E wins 14, D wins 1, one tie-success; +81.25 pp. E and F both 15/16; normalized first-turn inputs equal 16/16. Production MASI now applies without the old backend_model workaround (16/16 applied). Fresh 16: D 7/16, E 8/16 (E +2 wins, D +1 win, 6 both-success, 7 both-failure; not significant). Escape and general subsets: 0/16 both arms.

Actual cache: with vLLM prefix caching, a repeated 1,773-token prompt used 1,760 cached tokens and dropped from 2.33 s to 0.82 s. Baton preserved a repeated prefix (1,216 cached tokens) while adding 2 prompt tokens; direct had 1,220 prompt tokens. No multi-replica routing test was possible.

The GPU host was a 24 GB RTX A5000. Generated code ran in the local WSL bwrap sandbox; inference crossed an SSH tunnel. No LiteLLM or Bifrost comparator was available. No hosted spend beyond the AICredits tool matrix (actual account delta ₹0.301566). The GPU pod is still billing unless the user terminates it.
