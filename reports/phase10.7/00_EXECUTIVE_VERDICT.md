# Executive verdict

**Causal: BIDIRECTIONAL CAUSAL MECHANISM CONFIRMED for the tested Qwen runtime. Intelligence: NARROW TASK-SPECIFIC IMPROVEMENT. Efficiency: strong on the historical partition, inconclusive fresh. Safety: PASS WITH CONDITIONS. Competitive: NOT TESTED. Profile: REMAIN DISABLED. Championship: DO NOT INITIATE.**

Live results on the frozen 16 historical tasks:

| Arm | Success | Prompt+completion tokens | Model turns | Wall s |
|---|---:|---:|---:|---:|
| A direct original | 2/16 | 13,275 | 33 | 77.1 |
| D Baton MASI off | 1/16 | 13,275 | 33 | 76.8 |
| E Baton MASI on | 15/16 | 12,320 | 32 | 73.4 |
| F direct transformed | 15/16 | 12,320 | 32 | 75.4 |

A vs F: 14 wins, 1 loss, 1 tie-success; +81.25 pp (exact one-sided McNemar p=0.00049). D vs E: 15 wins, 1 loss; +87.5 pp (p=0.00049). E and F normalized first-turn inputs were equal on 16/16 tasks, both 15/16, and 15/16 tasks produced actual newlines versus 14/16 literal backslash-n for A and 15/16 for D.

Fresh affected partition, first 16: D 8/16, E 9/16; E +1 win, 0 losses, 8 both-success, 7 both-failure; p=0.5. This does not establish fresh generalization. Escape controls: 0/16 both arms. General subset: 0/16 both. B/G and C were not run; no LiteLLM competitive claim is possible.

**Critical production caveat:** the frozen binary's `ModelOverride=profile.BackendModel` makes `ForwardsRawBody` false, so MASI abstains in the frozen production profile. Arm E used a qualification-only profile copy with `backend_model` empty. The direct mechanism is confirmed, but the frozen production activation path is broken and must be fixed before promotion.

**Sandbox caveat:** bwrap user namespaces are denied on the GPU host. No generated code was executed there. All generated code ran in the local WSL bwrap sandbox (29/30 adversarial tests; S28 backend connectivity not applicable); inference was remote through an SSH tunnel for every arm. Timing includes tunnel overhead.
