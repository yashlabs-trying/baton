# Streaming protocol integrity

Date: 2026-11-30. Actual Baton wired into the independent harness.

## 1. Reproduced defect (W1)

Mock `ptool_noindex` stream: two tool calls (`call_a`, `call_b`) whose deltas
omit `index`. The first delta of each call carries the id; argument deltas carry
neither id nor index.

| Arm | Baseline | After fix |
|---|---|---|
| direct mock | 4 valid calls / 2 requests | unchanged |
| goref | 4 valid calls / 2 requests | unchanged |
| LiteLLM B | **2 calls, 0 valid** (one merged invalid JSON per request) | unchanged |
| Baton transparent | **HTTP 502, 0 calls** (merged slot, trailing_data) | **4 valid calls / 2 requests** |

Root cause in Baton: `ChatStream` defaulted a missing `index` to 0 for every
chunk. The gateway's call buffer then appended both argument streams to slot 0.

## 2. Fix

`internal/backend/openai.go` now assigns slots in this order:

1. explicit `index`
2. `id` mapping when present
3. last assigned slot only for a continuation with neither id nor index
4. a new slot otherwise

Slot indices are emitted to the gateway; the gateway's byte/validation contract
is unchanged. IDs are preserved and never replaced unless empty.

Tests:

- `TestIndexlessParallelToolCalls` (exact two-call reassembly).
- `TestIndexlessFragmentation`: **10,000 deterministic random fragmentations**
  of the index-less two-call stream, each requiring two distinct valid calls.
- Existing indexed, interleaved (indexed), fragmented, cancellation, and
  incomplete-stream tests remain.

## 3. Other stream cases after the change

| Upstream behaviour | Baton result | Correct? |
|---|---|---|
| Indexed parallel calls | 2 valid calls, finish tool_calls | yes |
| Index-less parallel calls | 2 valid calls | yes |
| Interleaved indexed calls | 2 valid | yes |
| Fragmented JSON | reassembled, validated | yes |
| Invalid JSON arguments | typed failure / R1 repair only if structural | yes |
| Truncated tool call | typed failure, no delivery | yes |
| EOF without finish/[DONE] | `backend_stream_incomplete` | yes (fixed in Phase 6) |
| Mid-stream reset | error event after delivered text, no retry | yes |
| Duplicate terminal events | writer stops at first terminal; no duplicated output | yes |
| Client cancel | upstream context cancelled | yes |

## 4. Byte preservation

Baton is **not** byte-preserving: it decodes requests to AgentIR and rebuilds SSE
from canonical events. Therefore:

- In validation mode it never forwards malformed tool arguments as repaired.
- It does not claim that malformed upstream bytes were "passed through"; it
  either repairs deterministically before delivery, rejects, or forwards content
  with an explicit error.
- The Go reference (`goref`) remains the byte-preserving floor and is faster on
  large bodies; Baton's measured CPU/request is 0.19 ms vs goref 0.15 ms at 1 KiB,
  and Baton is ~2x slower on 1–4 MiB bodies. This is the documented cost of
  validation.

## 5. Verdict

Streaming tool-call integrity: **GO for the tested corpus**. The LiteLLM merge
corruption is fixed in Baton, 10,000 fragmentations pass, and invalid/truncated
streams fail closed. Byte-preserving transparent proxying remains unimplemented
and is not claimed.
