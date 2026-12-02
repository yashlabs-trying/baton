# Historical reproduction results

**EXECUTED (16-task GPU pilot).** Historical direction reproduced, not the full historical stack.

- Environment: vLLM 0.10.2, torch 2.8.0+cu129, transformers 4.56.2, Qwen2.5-7B-Instruct-AWQ, RTX 4000 Ada 20 GB.
- Decoding: temperature 0, seed 123, max_tokens 1024, native tool calls, Hermes parser.
- Manifest: first 16 of 36 `q2_pilot_manifest.json` tasks.

| Arm | Success | Prompt tokens | Completion tokens |
|---|---:|---:|---:|
| Direct vLLM | 1/16 | 11,883 | 1,392 |
| LiteLLM shim | 15/16 | 10,940 | 1,380 |
| Baton c30 native | 1/16 | 11,883 | 1,392 |
| Baton Phase 8 native | 1/16 | 11,883 | 1,392 |

All 15 failures per direct/Baton arm are the same literal-backslash-n syntax error. This matches the historical escaping direction and near-binary gap. It is not a claim of reproducing vLLM 0.34.0 or the full 36-task Q2 population.
