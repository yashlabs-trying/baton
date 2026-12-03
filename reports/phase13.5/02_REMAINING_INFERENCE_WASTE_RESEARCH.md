# Remaining inference waste (recorded evidence)

Source: Phase 12 live GPU traces (reports/phase12-ultimate5h/evidence/gpu_*.jsonl), 16 historical tasks per
condition, one Qwen model on vLLM, greedy decoding. Analysed by tools/phase13_5/waste/analyze.py. Nothing was re-run.

| condition | verified successes | model calls | tokens | tokens / success | calls / success | tokens in failed trajectories |
|---|---:|---:|---:|---:|---:|---:|
| A (Baton, MASI off) | 2 | 33 | 13275 | 6637.5 | 16.5 | 84% |
| D (direct, original) | 2 | 33 | 13275 | 6637.5 | 16.5 | 84% |
| E (direct, transformed) | 15 | 32 | 12320 | 821.3 | 2.13 | 6% |
| F (Baton, MASI on) | 15 | 32 | 12320 | 821.3 | 2.13 | 6% |

Confirmed waste (measured in these traces):
- Failed trajectories dominate. With the original schema, 84% of all tokens went into
  trajectories that ended in a failed verification (14/16 tasks: the model wrote literal backslash-n sequences into
  source files, and the agent then reported success). The schema representation change removed most of it on
  this development partition (6637.5 -> 821.3 tokens and
  16.5 -> 2.13 calls per verified success).
  Caveat: this is the partition the transformation was found on; on fresh tasks Phase 12 measured 7/16 -> 8/16
  (not significant).
- Re-sent prompt prefixes: up to 6137 of 11883 prompt tokens (A) were re-sent
  from earlier turns: an upper bound on prefix-cache reuse. Actual reuse was not recorded (usage sources "unknown").

Not observed in these traces (so not claimed): retry amplification, ineffective regeneration, abandoned streams,
context exhaustion, repeated tool execution. Regeneration was off; the traces are single-replica and short (2 turns
per task on average). These remain plausible sources in longer agent runs and are the subject of report 20.
