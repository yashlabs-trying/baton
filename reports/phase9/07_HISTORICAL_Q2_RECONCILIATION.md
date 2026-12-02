# Historical Q2 reconciliation

Frozen Q2: direct 52/160, LiteLLM 82/160, Baton native 52/160, direct raw 52/160, Baton raw 78/160, repair 78/160. Pairings verified from source JSONL:
- Baton native vs direct: 52 both, 0/0.
- LiteLLM vs Baton: 49 both, 33 LiteLLM-only, 3 Baton-only.
- Baton raw vs native: 52 both, 26 raw-only.
- Repair vs no-repair: 78 both, 0/0.

36 discordant LiteLLM/Baton tasks; 26 differ first by assistant-argument escaping; 24 are double?normal (Baton 0/24, LiteLLM 23/24). Q2 raw reliability: 4 gateway errors. Unresolved.
