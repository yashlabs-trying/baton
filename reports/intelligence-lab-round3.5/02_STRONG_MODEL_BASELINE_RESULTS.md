# Strong-model baseline results

Frozen 12-task homogeneous large-catalog subset.

| Model / arm | Success | Tokens | Calls | Tokens/success |
|---|---:|---:|---:|---:|
| Gemini full (sanitized) | 12/12 | 177,778 | 36 | 14,814.8 |
| Gemini k8 | 12/12 | 97,290 | 53 | 8,107.5 |
| Gemini k2 | 12/12 | 40,359 | 53 | 3,363.2 |
| Qwen3-30B full | 11/12 | 598,304 | 40 | 54,391.3 |
| Qwen3-30B k8 | 11/12 | 165,165 | 40 | 15,015.0 |
| Qwen3-30B k2 | 11/12 | 60,039 | 40 | 5,458.1 |

Strong models escape the 1/60 local floor. Qwen3-30B had one failure across all arms (not caused by pruning); Gemini sanitized had none. Pruning preserves success and reduces tokens substantially.
