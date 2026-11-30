# Phase 2 — Competitive Results

Date: 2026-11-29. Controlled GPU: vLLM 0.34.0, Qwen2.5-7B-AWQ, seed 123, T=0.

| Condition | Success | GPU-s/success |
|---|---:|---:|
| Direct vLLM native | 40/50 | 2.16 |
| Baton native | 40/50 | 2.18 |
| Direct completions, upstream parser | 40/50 | 2.14 |
| Baton raw, no recovery | 40/50 | 2.14 |
| Direct raw + R4 | 48/50 | 2.25 |
| Baton raw + R4 | 47/50 | 2.26 |

## What is established

1. Baton native is outcome-identical to direct vLLM and adds <2 ms p95 overhead.
2. Baton's task gain requires R4 recovery; parser/validation alone is 40/50.
3. Direct raw with the same recovery reaches 48/50, so Baton is slightly behind the
   direct baseline (+1 task) on this corpus and costs 2.26 vs 2.25 GPU-s/success.
4. Baton's differentiation is therefore **packaging, safety and compatibility** (one
   consistent validated contract, sessions, limits, protocols), not a more efficient
   recovery implementation.

## Not established

- SGLang/SGLang Model Gateway comparison (no live run).
- Second model family.
- Real Claude Code/Codex compatibility.
- Any GPU efficiency advantage.
- Any universal-agent superiority.

## Honest conclusion

Baton is competitive but not superior on task success or GPU efficiency in this workload.
The strongest safe statement is: it matches direct vLLM on clean native traffic, prevents
delivery of invalid calls, and recovers 7–8/10 malformed-call tasks at measurable cost.
