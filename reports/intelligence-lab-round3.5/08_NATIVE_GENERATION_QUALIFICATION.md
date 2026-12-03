# Native generation qualification

Round 3 independent replication (retained, not rerun in 3.5):

| Condition | Valid JSON | Semantic correct | Tokens |
|---|---:|---:|---:|
| Ordinary | 0/24 | 0/24 | 1,572 |
| Guided JSON | 23/24 | 20/24 | 1,836 |

The structural benefit is independently replicated on Qwen2.5-7B. Four semantic/shape failures remain (code formatting, embedded JSON string, empty object, array wording). Grammar compilation/TTFT and cross-model behavior were not measured. **Not integrated.**
