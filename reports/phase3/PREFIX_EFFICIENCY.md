# Phase 3 — Prefix Efficiency

Date: 2026-11-29. Analysis of Baton-rendered raw prompts from
`CONDITION_B_REGEN.json`. Native chat prompt prefixes are owned by vLLM and were not
captured with token IDs; no claim about native KV residency is made.

## 1. Measured byte prefixes

| Task | Turn transition | Previous len | New len | Common prefix |
|---|---|---:|---:|---:|
| addfn-1 | 0→1 | 1,280 | 1,479 | 1,280 (100% of previous) |
| addfn-1 | 1→1 recovery | 1,479 | 1,678 | 1,469 |
| addfn-1 | recovery→2 | 1,678 | 1,877 | 1,678 (100%) |
| addfn-1 | 2→3 | 1,877 | 2,141 | 1,877 (100%) |
| fix-0 | 0→1 | 1,303 | 1,507 | 1,303 (100%) |
| fix-0 | 1→2 | 1,507 | 1,744 | 1,507 (100%) |
| create-0 | 0→1 | 1,252 | 1,464 | 1,252 (100%) |

Normal turns append to the previous prompt; Baton does not rewrite earlier content.
Recovery appends a user instruction at the end, so only the final assistant-prefix segment
diverges (10 bytes before the appended text in this sample). That is inherent to changing
the conversation, not a gateway transformation of prior messages.

## 2. Native path

The native path forwards messages and tools to vLLM and does not render or reorder them.
The gateway performs no prompt compression, summarization, tool filtering, or
re-instruction. Therefore it does not alter the native prefix beyond what the client sent.

## 3. Cache claims

- No KV-cache residency is claimed; backend cache events are not integrated.
- No tokenizer-level prefix fingerprint is computed for the native path.
- No distributed cache routing or cache-event replication exists in Phase 3.

## 4. Conclusion

Baton preserves exact payload prefixes for normal turns. Recovery necessarily mutates the
tail. No optimization was added; measuring backend-reported cached tokens with the vLLM
metrics endpoint is the next step when a GPU is available.
