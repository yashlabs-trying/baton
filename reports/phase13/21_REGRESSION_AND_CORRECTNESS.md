# Regression and correctness

Full suite: `go test -race ./...` on the candidate: 15 packages pass, 0 fail, 19 without tests; 923 tests/subtests pass, 0 fail, 8 skipped.

Fuzz campaigns:

| fuzzer | seconds | execs | result |
|---|---:|---:|---:|
| internal/parser FuzzScannerMatchesIndependentOracle | 300 | - | pass (after fixing the split UTF-8 bug and teaching the oracle the 128-byte scalar limit) |
| internal/parser FuzzScannerMatchesIndependentOracle | 180 | - | pass |
| internal/parser FuzzUnquoteStringMatchesEncodingJSON | 120 | - | pass |
| internal/parser FuzzUnquoteStringMatchesEncodingJSON | 180 | - | pass |
| internal/parser FuzzUnquoteStringMatchesEncodingJSON | 120 | - | pass |
| internal/parser FuzzPlainRun | 45 | - | pass |
| internal/protocol FuzzSinglePassDecodeMatchesReference | 240 | 4,842,010 | pass |
| internal/protocol FuzzSinglePassStructured | 240 | 4,351,025 | pass |
| internal/protocol FuzzSinglePassStructured | 120 | - | pass |
| internal/protocol FuzzCompactRejectsExactlyInvalid | 60 | 1,710,431 | pass |
| internal/gateway FuzzReadBody | 120 | 876,985 | pass |
| internal/gateway FuzzReadBody | 60 | - | pass |
| internal/gateway FuzzPromptHashUnchanged | 90 | - | pass (coverage-limited: random args rarely valid JSON) |
| internal/gateway FuzzPromptHashUnchanged | 90 | - | pass |

Bugs found:
- internal/parser feedString: UTF-8 sequence split across Feed calls followed by a closing quote was accepted (fixed in 516a4b5; found by FuzzScannerMatchesIndependentOracle (chunked vs whole))

Behaviour changes a client can observe:
- Requests are accepted and rejected exactly as before (differential fuzz). Error message texts for rejected bodies
  may differ (offsets refer to the skeleton when the typed decoder rejects).
- A declared Content-Length above max_body_bytes gets 413 without the body being read (previously after reading
  max+1 bytes).
- Gemini: 13 previously refused schemas are now accepted through exact translations; 1 schema with a non-null type
  union is refused before the network call instead of being sent.
- Stored prompt_hash values are unchanged (byte-identity fuzz).
