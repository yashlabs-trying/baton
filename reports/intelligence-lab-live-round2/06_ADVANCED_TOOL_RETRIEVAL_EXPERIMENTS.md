# Advanced tool retrieval experiments

Discovery cohort: 24 new large-catalog tasks, catalogs 20/50/80, local Composio schemas, no external accounts.

| Condition | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Direct | 10/24 | 217,635 | 44 | 21,763.5 |
| Lexical k=8 + restore | 24/24 | 254,252 | 72 | 10,593.8 |
| Field-weighted k=12 | 24/24 | 377,963 | 72 | 15,748.5 |
| Token-budget 6k | 23/24 | 443,838 | 70 | 19,297.3 |
| Oracle | 23/24 | 38,280 | 70 | 1,664.3 |

Planting: lexical +14 wins, 0 losses (p=0.000122); field +14/0 but 48% more tokens; token-budget +13/0; oracle +13/0.
