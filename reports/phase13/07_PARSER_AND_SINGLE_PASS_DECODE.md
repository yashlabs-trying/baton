# Parser and single-pass decode

- Strict scanner (internal/parser/jsonparse.go): a string fast path, then an 8-byte SWAR plain-run classifier
  (internal/parser/swar.go). The word test may only over-report above a true match; flagged words are re-checked byte
  by byte. It is tested exhaustively for every byte value at every offset of a 17-byte window and for all 65,536
  adjacent pairs, and fuzzed.
- Correctness fix (516a4b5): a UTF-8 sequence split across `Feed` calls and followed by `"` was accepted. This is
  reachable through chunked feeding (the byte-wise tool-call parser). Found by the new independent-oracle fuzzer.
- Single pass (internal/protocol/openai_fastdecode.go): one scan validates and records spans of
  `messages[i].content` and `tool_calls[j].function.arguments` strings of 64 bytes or more, plus the `messages` span.
  `encoding/json` (unchanged rules: unknown fields rejected, types enforced) decodes a skeleton where those strings
  are `""`. Content is attached as a capacity-limited alias of the body; arguments are unquoted once.
- Case folding: `encoding/json` binds field names case-insensitively, including Unicode folds (for example a key
  spelled with a long s binds to `messages`). Any key that folds to a spliced path name without being that exact name
  forces the former full decode.
- Differential testing: the pre-Phase-13 decoder is kept verbatim as a test reference.
  `FuzzSinglePassDecodeMatchesReference` (random bodies, 4.8M execs) and `FuzzSinglePassStructured` (hostile
  literals at lifted positions, 4.3M execs) check identical accept/reject, decoded struct and AgentIR.
  `FuzzUnquoteStringMatchesEncodingJSON`, `FuzzCompactRejectsExactlyInvalid` and
  `FuzzScannerMatchesIndependentOracle` cover the components.
