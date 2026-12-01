# First divergence analysis

## Discordant Q2 tasks (LiteLLM vs Baton native)

36 discordant tasks: 33 LiteLLM-only wins, 3 Baton-only wins.

| Earliest differing stage | Tasks | Confidence |
|---|---:|---|
| Assistant tool-argument escaping class | 26 | PLAUSIBLE (prompt identical; no upstream capture) |
| Model generation / verifier (same class) | 10 | UNRESOLVED |
| Requests before generation | 0 observed | ? |

Of the 26 escaping-divergent tasks, 24 are exactly double-escaped on Baton and
normal on LiteLLM: Baton 0/24, LiteLLM 23/24.

## Why generation is the earliest known stage

- Client request construction: same task, messages, tools and parameters.
- Provider transformation: the only body difference is omitted `content:null`.
- Prompt rendering: null and missing content render byte-identically on the
  pinned Qwen template.
- Therefore no request/prompt divergence is demonstrated for these tasks.
- Upstream request captures do not exist for Q2, so generation vs parsing cannot
  be separated from the frozen evidence alone.

## Parser replay

Not possible at the required level: Q2 persisted parsed tool calls, not the raw
model text/envelopes. Parser replay is marked NOT TESTED
(`evidence/parser_replay_results.jsonl`).

## Next experiment

A GPU capture proxy recording raw upstream request/response per attempt is
prepared (`tools/qual3/GPU_CAPTURE_PLAN.md`). It must label the earliest stage
per discordant task before any causal claim.
