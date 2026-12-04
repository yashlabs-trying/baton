# Operation Ascension — corrected competitive baseline

Original evidence is preserved unchanged (`championship/results/`,
`championship/evidence/` in the championship worktree). This file records
which claims derived from it are withdrawn and why. Public documentation must
not repeat a withdrawn claim.

| Claim (as previously reported) | Status | Why | Evidence |
|---|---|---|---|
| Baton used 7.6% fewer prompt tokens than Direct/LiteLLM on the 20-task cohort (RTX 2000 Ada) | **WITHDRAWN as an efficiency claim** | The entire 2,169-token difference is task `q2_fix_052`: Baton returned `502 unknown_tool` for a hallucinated `import_module` call and the harness ended an already-successful task; Direct and LiteLLM ran two more turns. An error path, not an optimization. | `reports/ascension/evidence/task_matrix.json` |
| MASI reduced tokens 33% and wall time 29% | **WITHDRAWN as a general improvement** | Success fell 8/20 → 7/20; savings come largely from early failures (e.g. `sequential_126`: 681 vs 4,384 prompt tokens, failed in both). One run per task. | `task_matrix.json`, ASC-007 |
| Baton warm latency 19.9% lower than Direct / 10.7% lower than LiteLLM (Baton-specific cache advantage) | **WITHDRAWN** | One sample per arm per state over an internet SSH tunnel; every arm received exactly 960 cached tokens from vLLM; Baton performed no cache-specific action. | `championship/results/cache_results.jsonl` |
| Live tool calls: Baton 9.0 RPS vs Direct 4.2 RPS (and A40 latency advantage) | **WITHDRAWN** | Fixed arm order (Direct always first) with identical inputs; the first arm is systematically slowest in 2 of 3 runs. | `championship/agents/live_tool_calls.py`, `evidence/a40_*`, `rtx50_*` |
| Gateway 1 KiB c=32: Baton 84.3% more throughput / 46.4% lower p95 than LiteLLM (A40) | **UNQUALIFIED** | Three sequential rounds per arm over a shared SSH tunnel, no interleaving, no A/A control; host and path variance not separated. Not withdrawn as data, not usable as a claim. | `championship/results/gateway_1k_3rounds.jsonl` |
| Gateway RTX: Baton ≈ Direct (27.8 vs 28.2 RPS median) | **UNQUALIFIED, and reported with its failure** | Baton got 5 rounds vs 3; round r3 had 12 × 502 and 7.4 RPS (ASC-001). The median hides it. | `rtx_gateway_1k_3rounds.jsonl` |
| 5,001/5,001 schema-valid live tool calls | **Kept, scoped** | Correct as stated: structural validity, one model, one prompt template, identical across arms. Not evidence that Baton improves tool calling. | `rtx5k_summary.json` |
| 150,000/150,000 validator agreement | **Kept, scoped** | Synthetic corpus against `jsonschema` 4.26.0; corpus diversity and oracle independence still to be inspected (brief §60). | `validator_150k.json` |

README "Phase 6.5" mock-backed comparisons against LiteLLM are historical,
mock-backed and were not re-run in Operation Ascension; they are superseded by
the matched local benchmark in `05_PERFORMANCE_AND_COMPUTATIONAL_EFFICIENCY.md`.
