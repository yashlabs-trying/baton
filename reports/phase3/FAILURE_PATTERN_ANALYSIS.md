# Phase 3 — Failure Pattern Analysis

Date: 2026-11-29. Evidence: controlled GPU matrix and captured transcripts.

## 1. Observed pattern

| Pattern | Frequency | Source |
|---|---|---|
| Malformed `<tool_call>` with Python single-quoted arguments | 10/10 `addfn` tasks | `debug_A_addfn.json`, `CONDITION_B_REGEN.json` |
| Native backend hides malformed call as assistant content | 10/10 affected | native transcripts |
| Raw parser without recovery returns typed R5, executes nothing | 10/10 affected | `GPU_E_noregen.json` |
| One R4 retry recovers | 7/10 Baton, 8/10 direct raw + R4 | `GPU_E_final2.json`, `CONDITION_B_REGEN.json` |
| Recovery still fails | 1 R5 + 2 semantic content failures | E run |
| All other 40 tasks | no protocol failure | matrix |

The malformed form is not random JSON corruption; it is a specific model behavior
(single-quoted Python-like argument literals) under this prompt/template. It is
deterministic at seed 123/T=0.

## 2. Categories

- **Model generation failure:** invalid JSON literal.
- **Native parser/backend protocol failure:** silently exposes it as content.
- **Raw parser:** correctly rejects; typed failure.
- **Recovery:** one pre-delivery retry produces a valid alternative in most cases.
- **Agent:** consumes the valid recovery turn; two failures are semantic content errors,
  not protocol.

## 3. Prevention candidates

- Native structured generation / grammar constraints: not tested on this endpoint.
- Template/prompt change: would alter model behavior; not permitted without ablation.
- Restricted single-quote literal parser: offline probe parses 10/10, but not implemented
  because it interprets model text and needs a reviewed grammar; R4 already recovers
  7–8/10.
- Shorter/defect-specific recovery instruction: prototyped, not live-validated; reverted
  to the validated generic instruction.

## 4. Signal quality

The failure is directly observable in raw bytes and has a deterministic class
(`unexpected_token`). Detection precision on captured cases is 10/10; false positives on
ordinary text are avoided by requiring the Hermes envelope. No session-level automatic
suppression was introduced.
