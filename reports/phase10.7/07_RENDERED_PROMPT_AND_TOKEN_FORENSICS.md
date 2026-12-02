# Rendered prompt and token forensics

Actual backend-rendered prompts and token IDs were not captured; vLLM's internal template/tokenizer interface was not exposed. Input/output token counts are recorded. E/F first-turn requests were JSON-normalized equal on 16/16 tasks after removing generated tool-call IDs. No claim of prompt-token identity is made beyond this normalized request evidence.
