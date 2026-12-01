# Context and long-session analysis

## What the prior evidence actually shows

- Q1 context tasks failed at ~323 prompt tokens against a 32,768 profile limit
  (actual vLLM limit 16,384 in Q1). They were **not** context-overflow tests.
- Q2 context: Baton native 70% = direct native 70%; direct raw 100%, Baton raw
  95%. Sample is 20 tasks and prompts were not near the real limit.
- No Q3 context experiment was run.

## What is not established

- Behavior at 25/50/75/90% of the real 16,384-token limit.
- Whether failures are model, template, context loss or backend truncation.
- Long-session metadata growth and SQLite cost under sustained load.
- Prefix-cache reuse and cache-aware routing (single replica not tested).

## Implemented vs not

- Observe-only context pressure headers and estimate exist; no early rejection.
- Session turn hashing and budgets exist when enabled.
- No compaction, externalization, duplicate-observation detection or cache-aware
  routing is implemented.

## Required experiment

Use actual tokenizer counts, not byte estimates. Run a context ladder with
reserved output budget at 25/50/75/90% and near-limit, paired arms, and record
prompt tokens, truncation/finish reason and verified success. No claim until then.
