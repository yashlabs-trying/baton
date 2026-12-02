# Phase 6.6 final verdict

Scope: local engineering only. No GPU, no championship. Production baseline
`eacc46a`; development branch `feature/phase6.6-agent-efficiency`.

## What was established

1. **Raw-path effect is real but not yet causal.** Raw succeeded on 23 tasks
   native failed; all are multi-turn file-edit tasks. The pinned template is
   identical to the model's HF template, but native history carries tool-call
   arguments as a JSON string while Baton raw (and the prepared direct raw
   baseline) carries an object. This is the leading isolated difference; the
   parser is not assumed responsible.
2. **Deterministic repair had zero net effect** on Q1 (67/67, identical 90/90)
   because no recoverable single-quote defect occurred. It remains safe in
   fixtures and is not enabled by inference.
3. **P1 upstream disclosure is fixed** and regression-tested.
4. **Raw token accounting is implemented** (usage request/source/headers) and
   locally tested; Q1's raw zeros were an instrumentation defect.
5. **Native content-envelope recovery is implemented opt-in**, exact-envelope
   only, non-stream/strict_full only; no GPU claim.
6. **Literal-newline failures are model double-escaping**, present in every arm;
   no global transformation was added.
7. **Q1 context failures were not overflow** (323/32,768 tokens, 1 turn, 0 tool
   calls); preserved as regressions.
8. **Large-body fast path** improves 4 MiB from 13.3 to 21.6 req/s (+62%) but the
   30 req/s target is not met; 1 MiB +17%, small body within host noise.
9. **Q2 is prepared**: fresh 160-task manifest, direct raw baseline, eight arms,
   frozen margins, GPU bundle.

## Verdicts

| Dimension | Verdict |
|---|---|
| Raw causal attribution | **CONDITIONAL / INCONCLUSIVE** — leading mechanism isolated, direct raw needed |
| Token accounting | **GO locally** (GPU verification pending) |
| Security P1 disclosure | **GO locally** |
| Literal-newline diagnosis | **GO** (model cause; no unsafe repair) |
| Native envelope recovery | **CONDITIONAL** (opt-in, local tests; live unverified) |
| Context management | **CONDITIONAL** (observe only; Q1 not overflow) |
| Precision recovery | **INCONCLUSIVE** (zero natural defects in Q1) |
| Large-body optimization | **CONDITIONAL** (+62% at 4 MiB; 30/s target missed) |
| Local regression | **GO** (build/vet/test/race) |
| Qualification 2 readiness | **CONDITIONAL GO**; do not activate GPU without authorization |

## What must happen next

1. Authorize and run Q2 GPU: direct native, LiteLLM, Baton native, **direct raw**,
   Baton raw no-repair, Baton raw deterministic, optional envelope.
2. Verify raw usage on the real endpoint; if absent, record unknown.
3. Use transcripts/prompt hashes for parser replay and direct causal attribution.
4. Add tokenizer-backed context control only if Q2 context workloads justify it.
5. Revisit large-body after correctness and paired raw evidence.

Do not claim Baton caused the raw improvement, do not enable R4 by default, and
do not proceed to the championship on current evidence.
