# Phase 1.5 — Reliability Hardening

Date: 2026-11-29.

## 1. Parser change (measured, semantics-preserving)

The scanner previously unescaped and stored every JSON string value and unquoted every
key via `json.Unmarshal`. No caller uses string values; the envelope extracts name/args
by byte span and decodes them explicitly. Values are still fully validated (escapes,
control bytes, UTF-8, surrogate syntax) but are no longer materialized. Keys use a
small strict JSON unescaper instead of `json.Unmarshal`.

| Benchmark (8 tools, ~15 KB request) | Before | After |
|---|---:|---:|
| `DecodeOpenAIChatRequest` | 169 µs, 99 KB, 1,750 allocs | **84–93 µs, 55 KB, 699 allocs** |
| `ScanOnly` | 120 µs, 73 KB, 1,601 allocs | **43 µs, 29.5 KB, 550 allocs** |
| Scanner throughput | ~25 MB/s | **~70 MB/s** |
| `BenchmarkGatewayTools` end-to-end | 365–399 µs, 39.9–42.4 KB, 598–662 allocs | 395 µs, **31.4 KB, 413 allocs** |

The HTTP/SSE test harness dominates end-to-end latency, so the gateway-level latency
change is within noise; the allocation reduction is consistent. No duplicate-key,
truncation, UTF-8, escape, depth, or repair behavior changed.

Validation added: `TestScannerEscapedDuplicateKey` (`{"a":1,"\u0061":2}` must be
rejected). Existing duplicate-key, control-char, invalid-escape, split-UTF-8, nested,
and schema tests all pass.

## 2. Test and fuzz results after the change

- `go test ./...` passes.
- `go vet ./...` clean.
- Race tests pass for gateway/parser/reliability/schema/backend.
- Parser fuzz: 940,848 executions in 20 s, no panic/crash.
- Fixture corpus: 1,227 fixtures, 0 false-valid, chunk sizes 1–7; 10,000 randomized
  arrangements. (Phase 1 artifacts; the parser behavior is unchanged and the corpus
  test is part of the suite.)
- SSE adversarial tests and 67 malformed-request scenarios remain green.

## 3. Single-quote investigation

Captured native outputs (`debug_A_addfn.json`) have Python single-quoted strings inside
`arguments`. Deterministic replay (`CAUSAL_REPLAY.json`):

| Parser | Complete calls from the 10 captured outputs |
|---|---:|
| Pinned vLLM Hermes parser | 0/10 |
| Baton parser | 0/10 |

A research-only `ast.literal_eval` probe parses 10/10 as literal dicts with the right
tool name and a `content` key. That is evidence that the values are unambiguous
literals, **not** evidence that they should be auto-accepted.

Decision: **do not implement single-quote conversion in Phase 1.5.** Reasons:

1. The malformed call arrives on the native path as plain content, not as a tool call.
   Recovering it would require a new content-fallback pipeline that interprets prose as
   tool instructions, which changes delivery semantics and false-positive risk.
2. On the raw path, the parser already sees the tool envelope; a strict restricted
   grammar could be added later, but only one live failure (addfn-0) would be affected.
3. A safe implementation needs a full literal grammar, duplicate-key rejection,
   surrogate/control handling, fuzz tests, and explicit authorization. That is a new
   feature, not a Phase 1.5 hardening change.
4. The directive prohibits global quote substitution and any eval/execution of model
   text. No such code exists.

If condition B later shows that Baton's validation is the necessary intervention, the
restricted grammar should be designed as a separate, reviewed change with a sealed
false-positive corpus.

## 4. Transaction and recovery guarantees (revalidated)

- Commit precedes the first tool-call byte.
- No regeneration after text/tool delivery, commit, or uncertain delivery.
- Client cancellation cancels the backend context; no retry after cancellation.
- Failure before delivery returns a typed HTTP error; failure after delivery emits a
  typed SSE error and marks uncertain.
- `tool_choice=none`, named choice, and `parallel_tool_calls=false` are enforced; these
  violations do not trigger regeneration.
- Bounds: request body, JSON depth, tool count, per-call bytes, total buffer, SSE event
  size, concurrency, rate, retries.
- No unsafe repair was observed in tests or live runs. R1 remains structural-only.
- Live recovery: 10 R4 attempts, 1 R5, 0 invalid calls delivered. Non-stream recovery
  instrumentation was missing in Phase 1 and is now fixed (E_METRICS.txt).

## 5. Remaining reliability gaps

- Context length is not enforced by Baton; the backend rejects oversized prompts.
- Unknown schema assertion keywords warn rather than fail.
- No tokenizer-based truncation diagnosis.
- The native path cannot recover a malformed call that vLLM hides in content.
