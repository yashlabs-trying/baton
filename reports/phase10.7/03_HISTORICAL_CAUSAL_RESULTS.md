# Historical causal results

Frozen 16 tasks: A 2/16, D 1/16, E 15/16, F 15/16.

- A vs F: F 14 wins, A 1 win, 1 both-success; +81.25 pp; exact one-sided McNemar p=0.00049.
- D vs E: E 15 wins, D 1 win; +87.5 pp; exact one-sided p=0.00049.
- E vs F: 15 both-success, 1 both-failure; 0 discordant; normalized first-turn inputs equal on 16/16.
- A vs D: D lost one task, one both-success, 14 both-failure; D did not improve disabled behavior.

E/F used identical effective tools and messages after normalizing generated tool-call IDs; see `live_analysis.json` and `upstream_requests.jsonl`.
