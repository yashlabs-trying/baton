# GPU runtime verification

Verified: RTX A5000 24 GB, driver 595.112.07, Python 3.12.3, vLLM **0.10.2**, torch **2.8.0+cu128**, transformers **4.56.2**, Qwen2.5-7B-Instruct-AWQ AWQ 4-bit, tokenizer template SHA-256 `cd8e9439...527f`, Hermes parser, max model length 16,384, prefix caching and prompt-token details enabled.

Weight revision was not pinned; this is a **matched-runtime replication**, not a byte-identical historical reproduction. Production MASI activated 16/16 without a profile workaround.
