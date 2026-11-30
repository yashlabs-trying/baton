# Phase 2 — Universal compatibility

Date: 2026-11-30. Scope: preserve the existing OpenAI Chat/Anthropic/Responses
boundaries and close gaps that affect transparent compatibility. No GPU or live
backend was started.

## 1. What already existed (preserved)

The Phase 2 snapshot already contained Anthropic Messages, OpenAI Responses
(stateless subset), OpenAI Chat, SGLang/OpenAI-compatible backend profiles, and
Qwen/Llama model profiles. Those files and their fixtures were not rewritten.

Existing verdict from `reports/phase2/FINAL_VERDICT.md`: **CONDITIONAL GO**. Only
OpenAI Chat/OpenCode/vLLM had live task evidence; SGLang, Claude Code, Codex, and a
second model family were blocked.

## 2. Changes made in this phase

| Change | Purpose | Evidence |
|---|---|---|
| Unified Chat admission through `admit`/`prepare` | One path for auth, rate limit, gate, body cap, trace, timeout, model/tool checks; removed duplicated Chat admission code | `internal/gateway/gateway.go`, `protocol_http.go`; net −100 lines in `gateway.go` |
| Cached stateless protocol adapters on the Gateway | Removes per-request closure allocations; same wire behavior | `internal/gateway/adapters.go`, `gateway.go` |
| Request timeout applied uniformly to all three protocols | Deadline covers Chat, Anthropic, and Responses | `protocol_http.go` |
| Terminal-stream detection | Missing finish reason and `[DONE]` is now a typed `backend_stream_incomplete` failure instead of an apparent success | `internal/backend/openai.go`; `TestIncompleteStreamIsRejected` |
| OpenAI SSE writer deadlock removal | `Emit` no longer re-locks when headers were not pre-written | `internal/protocol/stream.go`; `TestOpenAISSEWriterEmitWithoutWriteHeader` |

## 3. Protocol status after this phase

| Contract | Implemented | Local fixtures | Live |
|---|---|---|---|
| OpenAI Chat (stream/non-stream, tools, parallel, usage, finish) | yes | yes | vLLM/OpenCode evidence retained |
| Anthropic Messages (stream/non-stream, tools/input_json_delta) | yes | yes | not tested with Claude Code |
| OpenAI Responses (stateless, stream/non-stream) | yes | yes | not tested with Codex |
| Structured outputs | OpenAI Chat native path | yes | not re-run |
| Cancellation | context propagation, client-disconnect test | yes | preserved |
| Error propagation | typed OpenAI/Anthropic envelopes | yes | preserved |

Unsupported by design: stateful Responses references/hosted tools, Anthropic
thinking signatures, and token counting (`/v1/messages/count_tokens` returns 501).

## 4. Local verification

```bash
go test ./internal/gateway ./internal/protocol -count=1
python -m benchmarks.batonbench --profile local --conditions direct,baton,baton_recovery --suites protocol
```

BatonBench local protocol result: direct 7/7, Baton 7/7, Baton recovery 7/7.
Coverage: non-stream text, stream text, Unicode, single/parallel/fragmented tools,
structured JSON.

## 5. Verdict

**Conditional GO (unchanged).** The HTTP boundary is tested and the transparent
paths pass locally. SGLang live, Claude Code, Codex, and a second model family
remain unverified; no compatibility claim beyond OpenAI Chat is made.
