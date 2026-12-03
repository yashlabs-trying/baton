# Context and token optimization

Research basis:
- Observation masking vs LLM summarization: JetBrains Research, "The Complexity Trap" (arXiv 2508.21433,
  NeurIPS 2025 DL4C workshop). In SWE-agent on SWE-bench Verified, simply masking older environment observations
  halved cost relative to the raw agent while matching the solve rate of LLM summarization. Observations were about
  84% of an average turn's tokens in their preliminary runs.
- Prompt compression changes content and needs per-task validation.
- Engine prefix caching reuses computation without changing content.

Decision for Phase 13.5: no context-changing mechanism was implemented. Reasons:
- The recorded traces show waste dominated by failed trajectories, not oversized context (report 02).
- Cache-aware cost: shortening a prompt whose prefix is cached can cost more prefill than sending it unchanged. With
  the evidence hierarchy (report 04) Baton can now report cached vs uncached tokens per turn, which any future
  compaction policy needs to be evaluated on prefill cost rather than token count.
- Any removal of instructions, evidence or tool results changes model behaviour and must be client-authorised and
  validated live.

Prepared mechanism (not implemented): client-declared discardable observations, a per-message marker the client
sets (for example a tool result it no longer needs), honoured only when the marked content lies after the last cached
prefix, so caching is preserved. Measures: tokens, uncached tokens, verified success.
