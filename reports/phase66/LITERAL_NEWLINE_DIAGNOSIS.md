# Literal-newline coding failure diagnosis

## Q1 evidence

| Arm | Literal-newline failures |
|---|---:|
| Direct native | 12 |
| LiteLLM native | 12 |
| Baton native | 10 |
| Baton raw | 10 |

Failure files contained a single line like
`def create_010():\n    return 102` with a **literal backslash-n**, which is a
Python syntax error.

## Byte-level classification

- Correct JSON: `"content":"def f():\n    return 1"` decodes to an actual newline.
- Model defect: `"content":"def f():\\n    return 1"` decodes to two characters
  `\` and `n`, producing invalid Python.
- Intentional raw strings/regex/Windows paths may legitimately contain `\n` or
  other backslash sequences and must not be rewritten.

The failure occurs in every arm, including direct inference and LiteLLM, so it is
model argument generation, not a Baton parser/transport defect. No Baton code
currently transforms it.

## Decision

No automatic `\n` replacement was implemented. A global replacement would
corrupt raw strings, regexes, Windows paths, JSON payloads and source literals.
The diagnostic only classifies; it does not mutate.

`benchmarks/claude_harness/qual2/literal_newline_diagnostic.py` contains positive
and negative controls: correct multiline JSON, double-escaped content, intentional
raw string, regex escape, Windows path, Unicode, JSON string literal, plain text.
All eight controls pass (`reports/phase66/fixtures/literal_newline_results.json`).

## Next experiment

Q2 should measure whether a schema/prompt constraint reduces double escaping
without changing task content. Any opt-in correction must be schema-aware,
abstain on ambiguity, and be evaluated on originally correct negative controls.
