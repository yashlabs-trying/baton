# Multi-model hosted results

Only two model families completed; this is a compatibility sample, not a 6-10 model ranking.

| Model | Arm | Verified tasks | Tokens in+out | Cached tokens | Wall s |
|---|---|---:|---:|---:|---:|
| Gemini 3.1 Flash Lite | Direct | 3/4 | 9,385+879 | 0 | 23.09 |
| Gemini 3.1 Flash Lite | LiteLLM | 3/4 | 9,385+879 | 0 | 22.56 |
| Gemini 3.1 Flash Lite | Baton | 3/4 | 9,385+879 | 0 | 21.58 |
| Ministral 3B | Direct | 4/4 | 10,071+882 | 7,296 | 13.73 |
| Ministral 3B | LiteLLM | 3/4 | 12,147+1,238 | 10,496 | 19.38 |
| Ministral 3B | Baton | 4/4 | 9,028+902 | 7,936 | 13.79 |

- Gemini's `r01` research task failed in every arm with a non-JSON answer; this is a model/format failure, not a gateway difference.
- On Ministral, Baton matched Direct success with 10.4% fewer total tokens and 25.7% fewer than LiteLLM, but this is four tasks only.
- Qwen 3.5 9B requests timed out on both Direct and LiteLLM and returned 502 through Baton; excluded from comparison. Other families were not tested.
- Hosted spend: **INR 1.317184** actual account delta. Direct model names had to match AICredits upstream names; Baton routes used the same names. AICredits-mediated success is not direct-provider integration proof.
