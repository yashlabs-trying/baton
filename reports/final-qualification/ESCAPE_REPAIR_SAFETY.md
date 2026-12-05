# Escape-repair safety — Phase C

Subject: `reliability.tool_argument_repair` (double-escape correction for
`write_file.content`), binary 0.2.0-ascension-fq (21cfcbb), rules from commit
06e71d6: eligible only when the value contains no real line break, only `\n`,
`\t`, `\r` escapes, no escape inside a quoted string, no Windows-path or regex
shape; optional extension gate.

## Corpus (new, held out from the rule design)

`raw/escape_safety_corpus_expanded.json` (1,326 cases, generator
`raw/escape_safety_gen_expanded.py`, seed 20261205). For each of 8 formats it
takes real files from this machine (Python stdlib, Go stdlib, npm JS, JSON
from Go modules/npm, YAML, TOML, Markdown, plain-text docs):

- **real file** — first 25 lines of a real file; must never change;
- **real line with a backslash** — a real single line containing `\`; must never change;
- **simulated failure** — the same 25 lines collapsed onto one line with
  literal `\n` (the observed model failure); repair expected.

Plus 28 hand-written adversarial cases that must never change (regex, Windows
paths, Unicode, code comments, JSON/YAML/TOML escapes, printf, shell, LaTeX,
CSV, malformed output) and 3 hand-written collapsed positives (YAML, Markdown,
Unicode Python).

## Results (no extension gate — the configuration used in Phase B arm D)

| Format | Real files changed | Real single lines falsely repaired | Simulated collapses repaired | Collapses missed | Repaired to wrong content |
|---|---|---|---|---|---|
| Python | 0/60 | **2/60** | 15/60 | 45 | 0 |
| Go | 0/60 | **1/60** | 49/60 | 11 | 0 |
| JavaScript | 0/60 | 0/60 | 38/60 | 22 | 0 |
| JSON | 0/60 | 0/60 | 13/60 | 47 | 0 |
| YAML | 0/60 | 0/39 | 48/60 | 12 | 0 |
| TOML | 0/35 | 0/60 | 13/35 | 22 | 0 |
| Markdown | 0/60 | 0/60 | 18/60 | 42 | 0 |
| Text | 0/23 | 0/60 | 0/23 | 23 | 0 |

Adversarial must-not-change cases: regex 4/4, Windows paths 4/4, JSON escapes
2/2, YAML/TOML escapes 2/2, printf, shell, LaTeX, CSV, Markdown code span and
5/5 malformed outputs left unchanged; **Unicode 2 of 3 and code comments 1 of 3
falsely repaired**. Collapsed positives: 3/3 repaired correctly.

Totals: 1,326 cases · 197 correct repairs · 224 missed (safe) · **6 false
repairs** · 0 repairs to wrong content · 899 correct abstentions.

With the code-extension gate (`.py,.js,.ts,.go,.java,.rb,.rs,.c,.cpp,.sh`):
4 false repairs (the two Unicode prose cases disappear because they are `.md`
/ `.txt`), and every non-code collapse is missed by construction.

### The six false repairs

| Case | Content |
|---|---|
| python_line_7, _8 | `source -- the source string; may contain \n characters` |
| go_line_37 | `// Strip zero or more spaces followed by \n or a single space.` |
| adv_unicode_8 | `Café ☕ — 日本語のテキスト\n is shown literally in this doc.` |
| adv_unicode_10 | `emoji 🙂 then literal backslash-n: \n` |
| adv_comment_13 | `/* the separator is \n, never \r\n */` |

All six are **single-line** values that mention an escape in prose or a
comment, with no quote around it. The "no real line break" eligibility test
cannot tell these apart from a collapsed two-line file.

## Live evidence (Phase B)

12 activations in arm D, 12 in arm E, all on six tasks, all verified correct;
0 activations on the five fresh negative controls that carry intentional
escapes. The live failures are short: `def f():\n    return 155` holds **one**
literal `\n`.

## Counterfactual for a tighter rule (analysis only, not implemented)

| Extra condition | Corpus true repairs kept | Corpus false repairs left | Live Phase B repairs kept |
|---|---|---|---|
| none (current) | 197/197 | 6 | 12/12 |
| ≥ 2 literal `\n` | 197/197 | 1 | 2/12 (only f3_multi_006) |
| ≥ 3 literal `\n` | 196/197 | 0 | 2/12 |

Tightening the count removes the false repairs and also removes 10 of the 12
live wins. The rule cannot be made safe on single-line content by counting
escapes. That trade-off is the user's to make; it is recorded in
`FINAL_REPAIR_PLAN.md`, not applied.

## Verdict

Unsafe behaviour remains: 6/1,326 (0.45%) false repairs, all on single-line
prose or comments, 0 on multi-line real files across 8 formats. Per the brief,
the repair **stays disabled by default**. It is qualified as an explicit opt-in
for the evaluated model/runtime (see `AGENT_CORRECTNESS.md`), with the
documented single-line false-repair risk; every activation is visible in
`X-Baton-Repairs` and in the logs.
