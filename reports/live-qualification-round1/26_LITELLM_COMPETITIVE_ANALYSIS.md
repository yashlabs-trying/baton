# LiteLLM competitive analysis

| Area | Result |
|---|---|
| Agent success | Parity 18/20 each |
| Tokens/calls per success | Parity within 2% |
| Tool/stream/structured live | Parity on tested cases |
| GPT-6 Luna | LiteLLM 400 on temperature=0; direct/Baton pass |
| Unknown fields | LiteLLM accepts; Baton 400 |
| Gateway overhead | LiteLLM ~25? slower / ~10? RSS locally |
| Provider auth/catalog | LiteLLM broader historically |

LiteLLM's live advantage here is not model intelligence; it is permissive request handling and catalog/auth breadth. Baton's is gateway efficiency and strict validation. Q2's agent advantage remains unresolved and is not reproduced in this 20-task hosted suite.
