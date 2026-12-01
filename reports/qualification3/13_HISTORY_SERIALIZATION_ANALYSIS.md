# History serialization analysis

## Q2 controlled ablation (80 paired coding tasks)

| History | Success | Tokens/task |
|---|---:|---:|
| Object arguments | 11/80 = 13.75% | 989 |
| Encoded-string arguments | 25/80 = 31.25% | 980 |
| Delta | **+17.5 pp** (95% CI 7.5?27.5) | ?1% |

This is a model-behavior effect on the tested Qwen2.5-7B/Qwen template, not a
protocol requirement.

## Prompt matrix (local, pinned template)

| Case | SHA-256 | Length |
|---|---|---:|
| Object arguments | `8cff269b...` | 964 |
| Encoded-string arguments | `17ede018...` | 973 |
| None content | `181e9aba...` | 928 |
| Missing content | `181e9aba...` | 928 |

Encoded history changes prompt bytes; null vs missing does not.

## Current implementation

- Profile option `history_tool_arguments: object|encoded`, default object.
- Native OpenAI-wire history remains a JSON string as required by the wire.
- Raw renderer selects the representation per profile; no global switch.
- Tests verify both renderings and template equivalence remains unchanged for
  the default.

## Decision

Do not adopt encoded history globally. It may generalize across Qwen-family
coding tasks but requires another model family and a fresh GPU run. Use as a
secondary Q3 GPU arm only.
