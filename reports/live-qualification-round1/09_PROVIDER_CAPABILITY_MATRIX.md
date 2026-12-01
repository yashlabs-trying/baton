# Provider capability matrix (live, AICredits)

| Model | Chat | Tools | Multi-turn | Structured | Stream | Parallel |
|---|---|---|---|---|---|---|
| Gemini 2.5 Flash-Lite | pass | pass | pass | pass | pass | pass |
| Claude Haiku 5.5 | pass | pass | pass* | pass | pass | pass* |
| DeepSeek v3.2 | pass | pass | pass | pass | not run | not run |
| GPT-6 Luna | pass | pass | pass | pass | not run | pass |
| Claude Sonnet 5.5 | pass | pass | pass | pass | not run | not run |
| Mistral Small | pass | **404 unsupported** | n/a | n/a | n/a | n/a |

*Baton rejected one Haiku parallel call because the model omitted `city`; direct/LiteLLM accepted the invalid call. This is a validation difference, not lost parallelism.
