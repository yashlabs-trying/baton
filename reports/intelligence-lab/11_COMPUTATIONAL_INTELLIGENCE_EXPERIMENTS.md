# 11 — Computational intelligence experiments (P1–P10)

**Status:** exact offline measurement complete. No live compute was measured.

## OX01: exact prompt-token accounting (O09)

**Method.**
- Requests were rendered with the pinned Qwen2.5 chat template (sha256 `cd8e9439…`).
- They were tokenized with `qwen.tiktoken` from the dashscope 1.24.0 wheel (151,643 ranks, sha256 `b2b1b8df…`) plus Qwen2.5's 22 added tokens.
- The results were compared with vLLM 0.10.2's `usage.prompt_tokens` for 347 captured Phase 12 calls. The captures contain the full request and response bodies.

**Result: 347 of 347 exact**, including all 184 multi-turn calls.

**How the last discrepancy was found.** The first calibration left a systematic residual:
- +9 tokens on single-turn requests with 3 tools;
- +5 tokens for every tool-call round.

The cause was that `<tool_call>` and `</tool_call>` are *single added tokens* in Qwen2.5 (ids 151657/151658). Tokenized as ordinary text they cost 3 tokens more per occurrence. With all 22 added tokens registered, the residual is zero.

**Historical trajectories.** Only 20 of 66 comparable 13.6 trajectories reproduce exactly. All 46 residuals are positive (median +118 tokens), which is consistent with two logging gaps in the 13.6 runner:
- assistant prose was not logged;
- outputs were truncated to 1,000 characters (O16).

**Consequence.** Token effects of request *representation* (schemas, catalogs, ordering, masking) are computed exactly offline, without inference. Only quality needs live runs.

## Results by family

| ID | Measurement | Result |
|---|---|---|
| P1a | Duplicate inference from stale replay | Reproduced: 2 executions by default before the fix, 1 after (`9846f62`) |
| P2a / G2a / O12 | Block-reusable prefix, stable vs shuffled tools | 67.7% vs 7.5% (OX05) |
| P2a / O04 | Uncached tokens under masking | +18.4% (keep 2) |
| G4b / O17 | Composio title/examples share | 16.0% of schema tokens (OX11) |
| T2 / T6a | Episode tokens, full vs oracle vs deferred | Table in report 08 |
| P4a | Cached-token accounting | `cached_tokens` is recorded per attempt in the lab (`physical_attempts.jsonl`) |
| P8a | Backend-aware cancellation | Implemented in 13.7; not re-measured |

## Not claimed

- No VERIFIED COMPUTATIONAL SAVINGS label is assigned. That label requires a live run showing non-inferior quality.
- The measurements above are exact token arithmetic on fixed requests.
