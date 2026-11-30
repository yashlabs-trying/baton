# Phase 3 — Competitive Results

Date: 2026-11-29. Same controlled 7B matrix as Phase 1.5; no new SGLang run.

| Condition | Success | GPU-s/success |
|---|---:|---:|
| Direct vLLM native | 40/50 | 2.16 |
| Baton native | 40/50 | 2.18 |
| Direct raw, upstream parser | 40/50 | 2.14 |
| Baton raw, no recovery | 40/50 | 2.14 |
| Direct raw + R4 | 48/50 | 2.25 |
| Baton raw + R4 | 47/50 | 2.26 |

- Baton native is pass-through-equivalent but not faster.
- Recovery is the only success-changing intervention; direct raw+recovery is one task
  ahead of Baton on this corpus and 0.01 GPU-s/success cheaper.
- No SGLang/SGLang Model Gateway comparison exists.
- No second-family or real Claude Code/Codex evidence.

Conclusion: Baton is a compatibility/safety layer with validated bounded recovery, not a
demonstrated efficiency or task-success leader. No superiority claim is supported.
