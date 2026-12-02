# End-to-end agent performance

GPU pilot, 16 Q2 tasks, Qwen2.5-7B-Instruct-AWQ:

| Arm | Success | Tokens/success | Wall s |
|---|---:|---:|---:|
| Direct vLLM | 1/16 (6.25%) | 13,275 | 23.98 |
| LiteLLM shim | 15/16 (93.75%) | 821 | 25.13 |
| Baton c30 native | 1/16 (6.25%) | 13,275 | 24.30 |
| Baton Phase 8 native | 1/16 (6.25%) | 13,275 | 23.82 |

Baton native exactly matches direct vLLM on successes, turns, tools and tokens; the Phase 8 arm adds no agent-outcome benefit here. LiteLLM's outcome advantage comes from schema stripping changing model generation, not from a Baton runtime feature. Latency is essentially identical.

Round 1 hosted parity remains 18/20 per arm; do not extrapolate gateway throughput claims from this pilot.
