# Phase 1.5 — Generation Divergence (Resolved)

Date: 2026-11-29. Status: **resolved as an instrumentation artifact, not a generation
divergence**.

## Findings

1. The earlier Phase 1 raw-vs-native difference was reproduced with seed 123 and
   temperature 0: A native 40/50, F native gateway 40/50, B direct raw with the upstream
   parser 40/50, E raw with Baton parser 40/50 when regeneration is disabled.
2. With the **same** Baton-rendered prompt and direct `/v1/completions`, the model
   produces the same malformed single-quoted `arguments` as the native chat path. The
   prompt comparison was byte-identical (1,479 bytes) for the captured addfn turn.
3. The apparent raw-generation advantage came from R4 regeneration in the
   **non-streaming** gateway path, which was not instrumented. After fixing the metric,
   the clean E run reports **10 R4 attempts, 1 R5, 47/50**.
4. Applying the same recovery instruction to direct raw output (B+regen) gives 48/50.
   Thus the extra successes do not require the chat-vs-completions divergence.

## Supporting controlled runs

| Condition | Success | Notes |
|---|---:|---|
| A native, seed 123, T=0 | 40/50 | native parser |
| B direct raw, upstream parser, no recovery | 40/50 | same malformed outputs |
| E Baton raw, regeneration off | 40/50 | 10 typed R5; no invalid call executed |
| B + R4 instruction | **48/50** | upstream parser |
| E Baton raw + R4 | **47/50** | 10 R4 attempts, 1 R5 |

## Hypotheses status

| Hypothesis | Status |
|---|---|
| H1 sampling/seed | Not causal; fixed seed/T=0 still shows 40 vs 47 only when recovery differs |
| H2 stop tokens | Not causal |
| H3 tokenization | Prompt/token IDs not the differentiator; prompts byte-identical |
| H4 guided decoding | Not causal for task success |
| H5 request defaults | Not causal |
| H6 noise | Ruled out; repeated counts are deterministic |

## Remaining question

With the divergence question closed, the open optimization is **recovery cost**: can a
schema-aware, single-attempt fallback recover the same malformed single-quoted call
without a full second model turn? That is an optimization with a measurable GPU-s target,
not a generation mystery. It must first be evaluated offline and then on sealed tasks.

No evidence supports a claim that Baton's parser alone improves generation or task
success. The claim supported by data is: **Baton detects the malformed output and its
bounded R4 recovery converts 7/10 affected tasks into verified successes, at measurable
GPU cost.**
