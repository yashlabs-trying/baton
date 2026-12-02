# Agent workflow results

Clean throttled run: 10 tasks ? 2 model families ? 3 arms = 60 trajectories.

| Arm | Success | Tokens | Model calls | Tool calls |
|---|---:|---:|---:|---:|
| Direct | 18/20 | 33,471 | 61 | 46 |
| Baton | 18/20 | 33,587 | 61 | 46 |
| LiteLLM | 18/20 | 32,890 | 60 | 46 |

Exact task-level parity: 0 discordant tasks across arms. The two failures (Gemini exact-byte copy and list-then-copy) are model strictness failures, not gateway differences. Haiku: 10/10 all arms. An initial unthrottled run was contaminated by AICredits 429s and is preserved separately.
