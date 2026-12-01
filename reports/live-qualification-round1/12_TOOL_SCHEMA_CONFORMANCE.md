# Tool schema conformance

1,000 Composio schemas passed through six shared engines with strict local checks:

| Engine | Preserved | Missing | Required changed | Properties changed | Ref lost | Union lost |
|---|---:|---:|---:|---:|---:|---:|
| OpenAI | 1000 | 0 | 0 | 0 | 0 | 0 |
| Anthropic | 1000 | 0 | 0 | 0 | 0 | 0 |
| Gemini | 1000 | 0 | 0 | 0 | 0 | **1** |
| Cohere v2 | 1000 | 0 | 0 | 0 | 0 | 0 |
| Ollama | 1000 | 0 | 0 | 0 | 0 | 0 |
| Bedrock | 1000 | 0 | 0 | 0 | 0 | 0 |

The single Gemini loss is a union construct, a documented protocol restriction. No tool name, required list or property count was lost. This is schema transport, not live model execution.
