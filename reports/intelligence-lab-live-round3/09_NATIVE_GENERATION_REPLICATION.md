# Native generation replication

Independent 24-case structured cohort:

| Condition | Raw valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|
| Ordinary | 0/24 | 0/24 | 1572 |
| vLLM guided_json | 23/24 | 20/24 | 1836 |

- Ordinary outputs were markdown-fenced; raw validity was zero.
- Guided JSON prevented the envelope failures and achieved 23/24 valid and 20/24 semantic.
- Four guided cases remained semantically wrong or invalid: code indentation, embedded JSON-string interpretation, empty-object shape, and array string wording. Constraint validity is not semantic correctness.
- Guided used 1,836 vs 1,572 tokens (+16.8%) in this small probe; grammar compile time and TTFT were not captured.
- **Verdict: independently replicated structural-generation signal; not a production policy.**
