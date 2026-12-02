# Phase 1.5 — Competitive Validation

Date: 2026-11-29. Controlled GPU runs: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ,
seed 123, temperature 0, 50 tasks.

## 1. Measured matrix

| Condition | Success | GPU-s/success |
|---|---:|---:|
| A direct vLLM native | 40/50 | 2.16 |
| F Baton native | 40/50 | 2.18 |
| B direct raw (Baton prompt, upstream parser) | 40/50 | 2.14 |
| E_noregen Baton raw, no R4 | 40/50 | 2.14 (10 typed R5) |
| B + R4 recovery | 48/50 | 2.25 |
| E full Baton raw (R4) | 47/50 | 2.26 |

No competitor was weakened: native vLLM used the stock served model and its Hermes
parser; B used the same vLLM `/v1/completions` endpoint with the pinned upstream parser.
The recovery instruction in B+regen is the exact instruction Baton appends.

## 2. What this establishes

- **Baton native is outcome-identical to direct vLLM** and costs +0.02 GPU-s/success
  (noise-level).
- **Baton raw without recovery is outcome-identical** to direct native/raw; it trades
  silent malformed content for 10 typed R5 errors.
- **Recovery is the only measured intervention that raises task success**: 47–48/50.
  It is pre-delivery, bounded to one retry, and costs +5–6% GPU-s/success.
- The 94% figure from Phase 1 is reproducible, but it is **recovery-attributed**, not
  parser- or generation-attributed.

## 3. SGLang / Model Gateway / second model

**BLOCKED.** No SGLang or SGLang Model Gateway run was performed in this session. The
pod is single-GPU (16 GB), and the remaining authorized scope was used for causal
closure. No cross-engine or cross-family superiority is claimed.

## 4. Conclusion

Baton is a near-zero-overhead protocol layer on clean native generation, a safer
failure boundary for malformed output, and a measured task-success improver through
bounded R4 recovery. It is **not** demonstrated to be a more efficient GPU system:
recovery costs 5–6% more GPU-seconds per success on this suite. Competitive claims must
be limited to those statements; broad gateway/engine superiority remains unmeasured.
