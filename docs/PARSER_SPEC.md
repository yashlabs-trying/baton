# Parser Specification

The parser is a bounded, incremental, byte-level state machine. It is not a
regular-expression extractor.

## 1. Layers

1. **JSON Scanner** (`internal/parser/jsonparse.go`): absolute-offset structural
   events, duplicate-key rejection per open object, strict RFC 8259 numbers, UTF-8
   validation across chunk boundaries, depth and key-count limits.
2. **Strict Decoder** (`DecodeStrict`): ordered value tree for schema validation and
   envelope field extraction; rejects duplicate keys, trailing bytes, invalid escapes,
   control characters, and non-finite numbers.
3. **Hermes Block Parser** (`internal/parser/hermes.go`): detects `<tool_call>` with
   partial-marker holdback, feeds the envelope to the scanner, and only searches for
   `</tool_call>` **after** the envelope JSON is structurally complete. A closing tag
   inside a JSON string therefore cannot truncate a call.
4. **Envelope validation**: root object; string `name`; `arguments` (or documented
   `parameters` synonym) present; no unexpected envelope keys.
5. **Repair** (`internal/parser/repair.go`): R1/R2 transforms, each recorded and
   revalidated by the caller.

## 2. Complexity and bounds

- Whole-input scan is linear in bytes; argument streaming emits raw spans without
  re-serialization.
- Peak memory is bounded by the per-block buffer plus open-object key sets.
- Defaults: depth 64, 32 calls, 4 MiB total, 1 MiB per call. These are configurable
  but never zero/unbounded.
- Events are delivered as they become structurally safe: text immediately, arguments
  at completed member boundaries, the closing brace only on completion.

## 3. Classifications

- `duplicate_key`
- `truncated`, `truncated_before_name`, `truncated_before_arguments`
- `trailing_comma`, `control_char`, `invalid_escape`, `invalid_utf8`
- `invalid_number`, `unexpected_token`, `expected_key`, `expected_colon`, `expected_separator`
- `depth_exceeded`, `too_many_tool_calls`, `tool_call_too_large`, `input_too_large`
- `missing_name`, `missing_arguments`, `unexpected_envelope_key`, `name_not_string`
- `unexpected_after_envelope`, `truncated_tool_block`

Errors are typed with byte offsets. They are safe to return to clients (no prompt
content is included).

## 4. Repair rules

R1 (structure only, revalidated):

| Rule | Preconditions | Evidence |
|---|---|---|
| strip UTF-8 BOM | leading EF BB BF | length delta |
| trim outer whitespace | whitespace at ends | lengths |
| escape control chars | inside JSON strings | count, first offset |
| remove trailing comma | comma before `}`/`]` outside strings | offset |
| close containers | EOF with no partial token/string, ≤8 closers, scanner state token-boundary | added suffix |

R2 (unambiguous alternative):

| Rule | Preconditions |
|---|---|
| decode double-encoded arguments | arguments is a JSON string whose inner text is valid object/array |
| `parameters` synonym | envelope uses `parameters` instead of `arguments` |

Prohibited repairs: guessing missing values/paths/commands, inventing required
properties, choosing a different tool, resolving ambiguous quotes/intent, or coercing
types without an explicit authorization policy. Type coercion is disabled by default.

## 5. Validation order

1. envelope extraction (no tool exists yet)
2. strict JSON decode of arguments (duplicate keys rejected)
3. R1/R2 if structural failure
4. tool existence check
5. schema validation
6. commit / error

## 6. Tests

- 1,227 labeled fixtures (766 valid / 461 invalid), each parsed whole and at chunk
  sizes 1..7.
- 10,000 randomized chunk arrangements.
- Fuzz target with 810k+ executions, no panics.
- Differential replay against the upstream vLLM Hermes parser on identical bytes.

The corpus is labeled by construction (Python `json` + the generator's expected tool
arguments), not by the gateway parser.
