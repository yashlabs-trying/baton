# Task-Level Analysis

Controlled run: vLLM 0.34.0, Qwen2.5-7B-Instruct-AWQ, seed 123, temperature 0,
same 50 tasks. `A` native, `F` Baton native, `B` Baton-rendered prompt direct to
vLLM completions with the upstream parser, `E_noregen` Baton raw with regeneration
disabled, `E` full Baton raw. `B+regen` applies the same recovery instruction with
the upstream parser. Raw artifacts: `task_pairs.json`, condition JSONs in this directory.

## Condition matrix

| Condition | Success | Turns | Calls | R4 attempts | Gateway errors | GPU-s/success |
|---|---:|---:|---:|---:|---:|---:|
| A | 40/50 | 130 | 80 | — | 0 | 2.16 |
| F | 40/50 | 130 | 80 | — | 0 | 2.18 |
| B | 40/50 | 130 | 80 | — | 0 | 2.14 |
| E_noregen | 40/50 | 130 | 80 | — | 10 | 2.14 |
| B+regen | 48/50 | 147 | 98 | 10 | 0 | 2.25 |
| E | 47/50 | 147 | 97 | 10 | 1 | 2.26 |

Paired outcomes (McNemar exact, same 50 tasks):

| Pair | Shared success | First-only | Second-only | Shared failure | p |
|---|---:|---:|---:|---:|---:|
| A vs F | 40 | 0 | 0 | 10 | 1.00000 |
| A vs B | 40 | 0 | 0 | 10 | 1.00000 |
| A vs E_noregen | 40 | 0 | 0 | 10 | 1.00000 |
| A vs E | 40 | 0 | 7 | 3 | 0.01562 |
| A vs B+regen | 40 | 0 | 8 | 2 | 0.00781 |
| E_noregen vs E | 40 | 0 | 7 | 3 | 0.01562 |

## Category outcomes

| Category | n | A | F | B | E_noregen | B+regen | E |
|---|---:|---:|---:|---:|---:|---:|---:|
| addfn | 10 | 0 | 0 | 0 | 0 | 8 | 7 |
| config | 10 | 10 | 10 | 10 | 10 | 10 | 10 |
| create | 10 | 10 | 10 | 10 | 10 | 10 | 10 |
| fix | 10 | 10 | 10 | 10 | 10 | 10 | 10 |
| syntax | 10 | 10 | 10 | 10 | 10 | 10 | 10 |

## First divergence and attribution

- A, F, B, and E_noregen all score **40/50**. All ten `addfn` tasks fail.
- B and E_noregen both see the same malformed single-quoted tool call on turn 1.
  B silently stops with content; E_noregen returns ten typed R5 errors and does not
  execute an invalid call.
- B+regen and E both append the same recovery instruction and retry before delivery.
  B+regen succeeds 48/50; E succeeds 47/50. The difference is one recovery outcome,
  not a parser success difference.
- The seven extra successes are therefore **recovery-attributed**, not parser-,
  validation-, rendering-, or generation-attributed.
- The earlier Phase 1 conclusion "raw generation diverged" was an instrumentation
  artifact: the non-stream path performed R4 but did not increment a recovery metric.
  That metric is now fixed and the controlled experiment shows 10 R4 attempts.

No A-only wins, no native-only wins. Native and raw parsers agree on the malformed
input; recovery is the intervention that changes task outcomes.
