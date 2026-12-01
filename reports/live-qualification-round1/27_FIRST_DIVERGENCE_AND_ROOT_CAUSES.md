# First divergence and root causes

| Case | First divergence | Cause | Confidence |
|---|---|---|---|
| LiteLLM Luna 400 | LiteLLM parameter validation | temperature=0 vs reasoning=active rule | CONFIRMED (source message) |
| Baton Haiku parallel 502 | Tool validation | model omitted required `city`; Baton rejected | CONFIRMED |
| Unknown field | Baton ingress | strict `DisallowUnknownFields` | CONFIRMED |
| Gemini copy failures | Model output/verifier | omitted/changed bytes; all arms | CONFIRMED on this pair |
| Q2 24-task escaping | model generation / parser | unresolved; no live AICredits capture | UNRESOLVED |

No live case supports the claim that AICredits masks a Baton parser defect or vice versa.
