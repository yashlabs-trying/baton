# Tool-argument repair validation

Date: 2026-11-30.

## 1. Scope

One observed model behaviour: Python-style single-quoted string values inside
tool arguments. The repair is a restricted grammar, not general Python and not a
quote-replacement pass.

Files:

- `internal/parser/pyliteral.go` — converter and Hermes envelope recovery.
- `internal/parser/hermes.go` — retains malformed block bytes for repair.
- `internal/reliability/validate.go` — tries conversion before R1 structural
  repair, records the repair, then revalidates schema.
- `internal/gateway/stream.go`, `nonstream.go` — raw-path candidate recovery.

## 2. Grammar and safety properties

Accepted: objects with quoted keys, arrays, single/double-quoted strings, JSON
numbers, true/false/null, Python True/False/None, escapes `\\ \' \" \/ \n \r \t
\b \f \uXXXX \xNN`, backslash-newline, literal control characters inside strings.

Rejected, with no partial output:

- unquoted object keys
- duplicate keys at any depth
- trailing commas
- unterminated strings, unknown escapes, mixed/invalid quote sequences
- trailing data, non-JSON numbers, ambiguous literal sequences
- depth above 64, input above 8 MiB, output growth above 3x + 1 KiB

Never performed: eval, expression evaluation, identifier lookup, global quote
substitution, value invention, tool-name substitution. Valid JSON is not passed
through the converter (it is only called after strict decoding fails).

## 3. Tests

`internal/parser/pyliteral_test.go`

| Case | Result |
|---|---|
| All five recorded `sealed-addfn-*` envelopes | 5/5 recovered, path/content exact |
| Single-quoted values | pass |
| Apostrophes inside strings | pass |
| Escaped quotes / backslashes / tabs / CRLF | pass |
| Multiline content and `\n` escapes | pass |
| Unicode (accented, CJK, emoji) | pass |
| Nested objects and arrays | pass |
| Python True/False/None | pass |
| Duplicate keys | rejected |
| Unquoted key / trailing comma | rejected |
| Unterminated / unknown escape / trailing junk | rejected |
| Deep input (>64) | rejected |
| Valid JSON | untouched (converter declines) |
| Envelope missing name/arguments, extra members, duplicate arguments | rejected |

`internal/gateway/phase65_test.go`

| Case | Result |
|---|---|
| Raw path with recorded single-quote form, write_file schema | 200, exact tool args, R2 repair metric |
| Raw path with unterminated string | 502, abstains |
| Valid response | unchanged |

## 4. End-to-end harness result

The research mock's `badargs` mode sends a tool call missing the closing `}`.
Baton already repaired it with R1 (`close_containers`) and delivered valid args;
the basic functional matrix records `valid: 2/2` in both baseline and optimized
Baton. The new converter specifically addresses single-quoted strings, which the
old parser classified as `unexpected_token` and never delivered.

The harness does not contain a raw-path single-quote mode, so the five-task
fixture test and the gateway raw-path test are the direct evidence. No GPU run was
performed in Phase 6.5.

## 5. What is not fixed

- The native path still receives `tool_calls: []` plus a `<tool_call>` envelope in
  assistant content. Baton forwards that content unchanged; it does not parse
  content into a tool call. This is deliberate until a bounded detector and
  schema-gated policy are reviewed. F therefore still fails the five addfn tasks.
- No claim of verified real-agent success after repair.
- The five tasks are development-visible; they cannot be used as sealed evidence.
