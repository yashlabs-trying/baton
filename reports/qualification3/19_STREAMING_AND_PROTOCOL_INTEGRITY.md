# Streaming and protocol integrity

## Evidence

- 605 conformance cases: 0 mismatches; streaming fixtures across OpenAI,
  Anthropic, Gemini, Bedrock event-stream, Cohere SSE and Ollama NDJSON.
- 798 ProviderBench cases include streaming and streaming tools; 0 failures.
- Gateway/protocol tests: fragmented SSE, index-less tool calls, interleaved
  parallel calls, missing finish, duplicate keys, mid-stream reset.
- 127 targeted reliability/security tests pass; race clean.

## Observed guarantees

- Tool-call slots/ids are assigned deterministically.
- A stream without a terminal finish or `[DONE]` is an error, not success.
- Usage-only chunks are handled for accounting.
- Provider error events preserve typed class/status before delivery.
- SSH/binary event streams verify CRCs (Bedrock).

## Limits

- Q3 did not run a live streaming provider or GPU stream.
- SSE event latency is not model-token latency; no TTFT claim is made for Q3.
- Client backpressure and cancellation were tested locally, not under hosted
  network conditions.

## Verdict

Streaming integrity is locally strong; live/GPU streaming remains NOT TESTED.
