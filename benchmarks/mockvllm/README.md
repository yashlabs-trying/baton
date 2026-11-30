# Deterministic mock vLLM

Useful for exercising Baton without a GPU or model.

```bash
go run ./benchmarks/mockvllm -addr 127.0.0.1:9000 -mode valid -delay 5ms

# point a test config at it
BATON_TOKEN=dev go run ./cmd/gateway -config configs/baton.yaml -addr 127.0.0.1:8080
```

Modes:

- `valid` — content + one valid `edit` tool call
- `truncated` — incomplete arguments, still ends with `finish_reason=tool_calls`
- `duplicate` — duplicate JSON argument key
- `invalid-json` — plain text only
- `slow` — five content chunks with the configured delay

Expected Baton behavior:

- `valid` → committed tool call
- `truncated`/`duplicate` → HTTP 502 before delivery (`strict`/`strict_full` with no
  prior text) or a typed SSE error after text
- `invalid-json` → text delivered, no tool call
- `slow` → streaming text with measured TTFT

This server emits shapes similar to a vLLM OpenAI stream; it is not a vLLM emulator and
makes no claim about engine internals.
