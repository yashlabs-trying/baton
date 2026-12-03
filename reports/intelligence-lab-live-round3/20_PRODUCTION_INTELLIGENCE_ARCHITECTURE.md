# Production intelligence architecture

Evidence-supported components only:
1. A lightweight immutable per-request tool-capability index.
2. Explicit authorization for catalog pruning.
3. k8 lexical shortlist with core tool retention and full-catalog restoration.
4. Required-tool recall guard/abstention before pruning (needed because k2 was unsafe).
5. Original schema/validation enforcement and tenant isolation.
6. Optional native guided JSON only when the backend and explicit output contract support it.
7. No mandatory extra LLM, embedding service, vector DB, Redis, or online learning.

For diverse multi-step tasks, the evidence does not justify a stronger automatic policy. A production system should abstain or use the full catalog when recall confidence is insufficient.
